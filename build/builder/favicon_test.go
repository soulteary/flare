package builder

import (
	"bytes"
	"encoding/binary"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/soulteary/flare/config/define"
	"github.com/stretchr/testify/require"
)

func TestBuildThemeFavicons(t *testing.T) {
	raw, err := os.ReadFile("../../embed/assets/favicon.ico")
	require.NoError(t, err)
	icon, err := colorFavicon(raw)
	require.NoError(t, err)
	require.EqualValues(t, 3, binary.LittleEndian.Uint16(icon[4:6]))
	for i, size := range []int{16, 32, 48} {
		entry := icon[6+i*16 : 6+(i+1)*16]
		require.EqualValues(t, size, entry[0])
		start := binary.LittleEndian.Uint32(entry[12:16])
		length := binary.LittleEndian.Uint32(entry[8:12])
		img, err := png.Decode(bytes.NewReader(icon[start : start+length]))
		require.NoError(t, err)
		require.Equal(t, size, img.Bounds().Dx())
		_, _, _, alpha := img.At(0, 0).RGBA()
		require.Zero(t, alpha, "outer corners must stay transparent")
		sourceEntry := raw[6+i*16 : 6+(i+1)*16]
		sourceStart := binary.LittleEndian.Uint32(sourceEntry[12:16])
		sourceLength := binary.LittleEndian.Uint32(sourceEntry[8:12])
		source, err := png.Decode(bytes.NewReader(raw[sourceStart : sourceStart+sourceLength]))
		require.NoError(t, err)
		found := false
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				_, _, _, originalAlpha := source.At(x, y).RGBA()
				_, _, _, actualAlpha := img.At(x, y).RGBA()
				require.Equal(t, originalAlpha, actualAlpha, "artwork transparency must be preserved")
				require.Equal(t,
					color.NRGBAModel.Convert(source.At(x, y)),
					color.NRGBAModel.Convert(img.At(x, y)),
					"original artwork colors must be preserved")
				if originalAlpha > 0 {
					found = true
				}
			}
		}
		require.True(t, found, "foreground must retain the original artwork")
	}
	dir := t.TempDir()
	dest := filepath.Join(dir, "favicon.ico")
	require.NoError(t, buildFavicons("../../embed/assets/favicon.ico", dest))
	first, err := os.ReadFile(filepath.Join(dir, "favicon_generated.go"))
	require.NoError(t, err)
	require.NoError(t, buildFavicons("../../embed/assets/favicon.ico", dest))
	second, err := os.ReadFile(filepath.Join(dir, "favicon_generated.go"))
	require.NoError(t, err)
	require.Equal(t, first, second)
	files, err := filepath.Glob(filepath.Join(dir, "favicons", "*.ico"))
	require.NoError(t, err)
	require.Len(t, files, len(define.ThemePalettes))
}

func TestFaviconOutputCannotEscapeDirectory(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	require.NoError(t, os.Symlink(outside, filepath.Join(dir, "favicons")))
	require.Error(t, buildFavicons("../../embed/assets/favicon.ico", filepath.Join(dir, "favicon.ico")))
	entries, err := os.ReadDir(outside)
	require.NoError(t, err)
	require.Empty(t, entries)
}

func TestICOIntegerBounds(t *testing.T) {
	got, err := icoUint32(4294967295)
	require.NoError(t, err)
	require.EqualValues(t, 4294967295, got)
	_, err = icoUint32(4294967296)
	require.Error(t, err)
}
