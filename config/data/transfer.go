package data

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/soulteary/flare/config/model"
	"github.com/soulteary/flare/internal/yamlutil"
)

// All in-process bookmark writers share this lock, including the legacy editor.
var bookmarkMu sync.RWMutex

// ErrBookmarkConflict indicates that a preview no longer matches the on-disk file.
var ErrBookmarkReadOnly = errors.New("configuration is read-only")

var ErrBookmarkConflict = errors.New("书签已发生变化，请重新预览")

const bookmarkBackupDir = ".flare-bookmark-backups"

// bookmarkCollectionPaths maps input to literal filenames before any filesystem access.
func bookmarkCollectionPaths(name string) (path, prefix string, err error) {
	switch name {
	case "bookmarks":
		return getConfigPath("bookmarks"), "bookmarks-", nil
	case "apps":
		return getConfigPath("apps"), "apps-", nil
	default:
		return "", "", fmt.Errorf("无效的数据类型")
	}
}
func bookmarkVersion(raw []byte) string { sum := sha256.Sum256(raw); return hex.EncodeToString(sum[:]) }

// BookmarkSnapshot reads disk rather than the display cache to detect external edits.
func BookmarkSnapshot(name string) (model.Bookmarks, string, error) {
	bookmarkMu.Lock()
	defer bookmarkMu.Unlock()
	path, _, err := bookmarkCollectionPaths(name)
	if err != nil {
		return model.Bookmarks{}, "", err
	}
	if !checkExists(path) {
		if _, initErr := initBookmarks(path, name == "apps"); initErr != nil {
			return model.Bookmarks{}, "", initErr
		}
	}
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return model.Bookmarks{}, "", err
	}
	var src model.Bookmarks
	if err = yamlutil.DecodeBookmarks(raw, &src, name == "apps"); err != nil {
		return src, "", err
	}
	if err = privateContentError(src); err != nil {
		return model.Bookmarks{}, "", err
	}
	return src, bookmarkVersion(raw), nil
}

// atomicBookmarkWrite stages in the destination directory, syncs and renames on the same filesystem.
func atomicBookmarkWrite(path string, raw []byte, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".flare-transfer-*")
	if err != nil {
		return err
	}
	temp := f.Name()
	defer func() { _ = os.Remove(temp) }()
	if err = f.Chmod(mode); err == nil {
		_, err = f.Write(raw)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(temp, path)
}

// CommitBookmarkImport backs up and atomically replaces one collection if unchanged.
func CommitBookmarkImport(name, version string, next model.Bookmarks) error {
	return CommitBookmarkImportChecked(name, version, next, nil)
}

func CommitBookmarkImportChecked(name, version string, next model.Bookmarks, check func() error) error {
	bookmarkMu.Lock()
	defer bookmarkMu.Unlock()
	path, prefix, err := bookmarkCollectionPaths(name)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return err
	}
	if bookmarkVersion(raw) != version {
		return ErrBookmarkConflict
	}
	out, err := yamlutil.MergeBookmarks(raw, next)
	if err != nil {
		return err
	}
	var target model.Bookmarks
	if err = yamlutil.DecodeBookmarks(out, &target, name == "apps"); err != nil {
		return err
	}
	if err = privateContentError(target); err != nil {
		return err
	}
	if err := saveBookmarkImportBackup(prefix, raw); err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Mode().Perm()&0222 == 0 {
		return fmt.Errorf("%w: %s", ErrBookmarkReadOnly, name)
	}
	if check != nil {
		if err = check(); err != nil {
			return err
		}
	}
	if err = atomicBookmarkWrite(path, out, info.Mode().Perm()); err != nil {
		return err
	}
	invalidateFileCache(name)
	return nil
}

func saveBookmarkImportBackup(prefix string, raw []byte) error {
	if err := os.MkdirAll(bookmarkBackupDir, 0700); err != nil {
		return fmt.Errorf("创建备份目录: %w", err)
	}
	// Reject symlinked backup directories; downloads only use server-generated names.
	info, err := os.Lstat(bookmarkBackupDir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("备份目录无效")
	}
	backup := filepath.Join(bookmarkBackupDir, prefix+time.Now().UTC().Format("20060102T150405.000000000")+"-"+GenerateRandomString(12)+".yml")
	if err := atomicBookmarkWrite(backup, raw, 0600); err != nil {
		return fmt.Errorf("保存导入前备份: %w", err)
	}
	return nil
}

// LatestBookmarkBackup returns the newest server-generated backup for a collection.
func LatestBookmarkBackup(name string) ([]byte, time.Time, error) {
	bookmarkMu.RLock()
	defer bookmarkMu.RUnlock()
	_, prefix, err := bookmarkCollectionPaths(name)
	if err != nil {
		return nil, time.Time{}, err
	}
	entries, err := os.ReadDir(bookmarkBackupDir)
	if err != nil {
		return nil, time.Time{}, err
	}
	var names []string
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.HasPrefix(entry.Name(), prefix) && strings.HasSuffix(entry.Name(), ".yml") {
			names = append(names, entry.Name())
		}
	}
	if len(names) == 0 {
		return nil, time.Time{}, os.ErrNotExist
	}
	sort.Strings(names)
	path := filepath.Join(bookmarkBackupDir, names[len(names)-1])
	info, err := os.Stat(path)
	if err != nil {
		return nil, time.Time{}, err
	}
	raw, err := os.ReadFile(filepath.Clean(path))
	// A backup predates the import that created it and may hold entries that
	// were private then. Without login it is released only when it can be
	// decoded and contains none.
	if err == nil && privateContentRequiresLogin.Load() {
		var value model.Bookmarks
		if err = yamlutil.DecodeBookmarks(raw, &value, name == "apps"); err != nil {
			return nil, time.Time{}, fmt.Errorf("backup cannot be inspected while login is disabled: %w", err)
		}
		if err = privateContentError(value); err != nil {
			return nil, time.Time{}, err
		}
	}
	return raw, info.ModTime(), err
}

// RawBookmarkSnapshot returns validated source bytes for lossless YAML export.
func RawBookmarkSnapshot(name string) ([]byte, error) {
	bookmarkMu.RLock()
	defer bookmarkMu.RUnlock()
	path, _, err := bookmarkCollectionPaths(name)
	if err != nil {
		return nil, err
	}
	// #nosec G304 -- bookmarkCollectionPaths accepts only the fixed apps/bookmarks collections.
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var value model.Bookmarks
	if err = yamlutil.DecodeBookmarks(raw, &value, name == "apps"); err != nil {
		return nil, err
	}
	if err = privateContentError(value); err != nil {
		return nil, err
	}
	return raw, nil
}
