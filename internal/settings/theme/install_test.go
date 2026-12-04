package theme

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/soulteary/flare/config/define"
	"github.com/soulteary/flare/internal/themefetch"
	"github.com/stretchr/testify/require"
)

func TestDownloadAndInstallRequireMatchingPreview(t *testing.T) {
	t.Chdir(t.TempDir())
	originalFlags, originalFetcher := define.AppFlags, themefetch.Default
	t.Cleanup(func() { define.AppFlags, themefetch.Default = originalFlags, originalFetcher })
	define.AppFlags.DisableLoginMode = true
	define.AppFlags.EnableOfflineMode = false

	const themeSource = "contract: 1\ntokens:\n  background: '#202030'\n  primary: '#ffffff'\n  accent: '#88ddaa'\n"
	var requests atomic.Int32
	host := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/local-test.yml" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(themeSource))
	}))
	defer host.Close()
	pool := x509.NewCertPool()
	pool.AddCert(host.Certificate())
	themefetch.Default = &themefetch.Fetcher{AnyHost: true, RootCAs: pool, Allow: func(ip netip.Addr) bool { return ip == netip.MustParseAddr("127.0.0.1") }}

	app := fiber.New(fiber.Config{Views: themeTestViews{}})
	app.Post("/fetch", fetchTheme)
	app.Post("/install", installTheme)
	post := func(path, address, checksum string) int {
		t.Helper()
		form := url.Values{installAddress: {address}, installHash: {checksum}}
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		res, err := app.Test(req)
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		return res.StatusCode
	}
	address := host.URL + "/local-test.yml"
	file := filepath.Join(define.UserThemeDirectory, "local-test.yml")
	define.AppFlags.EnableOfflineMode = true
	require.Equal(t, http.StatusConflict, post("/fetch", address, ""))
	require.Zero(t, requests.Load())
	define.AppFlags.EnableOfflineMode = false
	require.Equal(t, http.StatusBadRequest, post("/fetch", strings.Repeat("x", maximumInstallAddress+1), ""))
	require.Equal(t, http.StatusBadGateway, post("/fetch", host.URL+"/missing.yml", ""))
	require.Equal(t, http.StatusOK, post("/fetch", address, ""))
	require.NoFileExists(t, file)
	require.Equal(t, http.StatusConflict, post("/install", address, strings.Repeat("0", 64)))
	require.NoFileExists(t, file)

	sum := sha256.Sum256([]byte(themeSource))
	require.Equal(t, http.StatusOK, post("/install", address, hex.EncodeToString(sum[:])))
	content, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Equal(t, themeSource, string(content))
	require.Equal(t, http.StatusConflict, post("/install", address, hex.EncodeToString(sum[:])))
}
