package redir

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/soulteary/flare/config/data"
	"github.com/soulteary/flare/config/define"
	"github.com/soulteary/flare/config/model"
	"github.com/stretchr/testify/require"
)

func TestHelperResolvesOnlyStoredNavigation(t *testing.T) {
	t.Chdir(t.TempDir())
	flags := define.AppFlags
	t.Cleanup(func() { define.AppFlags = flags })
	define.AppFlags.Visibility = "DEFAULT"
	const destination = "https://app.example/docs"
	require.True(t, data.SaveFavoriteBookmarks(model.Bookmarks{Items: []model.Bookmark{{Name: "Docs", URL: destination}}}))
	require.True(t, data.SaveNormalBookmarks(model.Bookmarks{}))
	require.True(t, data.MatchNavigationTargetFor(destination, false, nil))
	handle := data.OpaqueNavigationHandle(destination, nil)
	require.NotEmpty(t, handle)

	app := fiber.New()
	RegisterRouting(app)
	home, err := app.Test(httptest.NewRequest(http.MethodGet, define.MiscPages.RedirHome.Path, nil))
	require.NoError(t, err)
	require.NoError(t, home.Body.Close())
	require.Equal(t, http.StatusFound, home.StatusCode)
	require.Equal(t, define.RegularPages.Home.Path, home.Header.Get("Location"))

	for _, tc := range []struct {
		name   string
		query  url.Values
		status int
		target string
	}{
		{"opaque", url.Values{"id": {handle}, "from": {"/"}}, 302, destination},
		{"legacy", url.Values{"go": {data.Base64EncodeUrl(destination)}, "from": {"/"}}, 302, destination},
		{"missing", nil, 400, ""},
		{"malformed encoding", url.Values{"go": {"!"}}, 400, ""},
		{"ambiguous", url.Values{"id": {handle}, "go": {data.Base64EncodeUrl(destination)}}, 400, ""},
		{"unknown handle", url.Values{"id": {"unknown"}}, 404, ""},
		{"unknown destination", url.Values{"go": {data.Base64EncodeUrl("https://unknown.example/")}}, 404, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, requestErr := app.Test(httptest.NewRequest(http.MethodGet, define.MiscPages.RedirHelper.Path+"?"+tc.query.Encode(), nil))
			require.NoError(t, requestErr)
			require.NoError(t, res.Body.Close())
			require.Equal(t, tc.status, res.StatusCode)
			require.Equal(t, tc.target, res.Header.Get("Location"))
			require.Equal(t, "private, no-store", res.Header.Get("Cache-Control"))
			require.Equal(t, "no-referrer", res.Header.Get("Referrer-Policy"))
		})
	}
	define.AppFlags.Visibility = "PRIVATE"
	locked, err := app.Test(httptest.NewRequest(http.MethodGet, define.MiscPages.RedirHelper.Path, nil))
	require.NoError(t, err)
	require.NoError(t, locked.Body.Close())
	require.Equal(t, http.StatusFound, locked.StatusCode)
	require.Equal(t, define.SettingPages.Others.Path, locked.Header.Get("Location"))
}
