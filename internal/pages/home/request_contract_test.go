package home

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/soulteary/flare/config/data"
	"github.com/soulteary/flare/config/define"
	"github.com/soulteary/flare/config/model"
	"github.com/soulteary/flare/internal/resources/mdi"
	"github.com/stretchr/testify/require"
)

type homeContractViews struct{}

func (homeContractViews) Load() error { return nil }

func (homeContractViews) Render(w io.Writer, _ string, binding any, _ ...string) error {
	values, _ := binding.(fiber.Map)
	if values == nil {
		values, _ = binding.(map[string]any)
	}
	return json.NewEncoder(w).Encode(map[string]any{
		"choice": values["ThemeChoice"],
		"safe":   values["ThemeSafeMode"],
		"style":  values["PageAppearance"],
	})
}

func newHomeContractApp(t *testing.T) *fiber.App {
	t.Helper()
	t.Chdir(t.TempDir())
	flags := define.AppFlags
	t.Cleanup(func() { define.AppFlags = flags })
	define.AppFlags.Visibility = "DEFAULT"
	define.AppFlags.DisableLoginMode = true
	define.AppFlags.EnableOfflineMode = true
	app := fiber.New(fiber.Config{Views: homeContractViews{}})
	RegisterRouting(app)
	return app
}

func postHomeContract(t *testing.T, app *fiber.App, path string, values url.Values) *http.Response {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := app.Test(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	return res
}

func TestSearchRoutesUseConfiguredTargetsAndStoredSuggestions(t *testing.T) {
	app := newHomeContractApp(t)
	options := &model.SearchOptions{Mode: "hybrid", DefaultTarget: "docs", Engines: []model.SearchEngine{
		{ID: "docs", Name: "Documentation", URLTemplate: "https://docs.example/?q={query}", Enabled: true},
	}}
	require.NoError(t, data.UpdateSearchOptions(true, true, options))
	settings, err := data.GetAllSettingsOptions()
	require.NoError(t, err)
	settings.ShowApps = true
	settings.OpenAppNewTab = true
	require.True(t, data.UpdateAppearance(settings))
	require.True(t, data.SaveFavoriteBookmarks(model.Bookmarks{Items: []model.Bookmark{{Name: "Local Docs", URL: "https://local.example/"}}}))

	external := postHomeContract(t, app, "/", url.Values{"search": {"api guide"}, "target": {"docs"}})
	require.Equal(t, http.StatusSeeOther, external.StatusCode)
	require.Equal(t, "no-referrer", external.Header.Get("Referrer-Policy"))
	require.Equal(t, "no-store", external.Header.Get("Cache-Control"))
	destination, err := url.Parse(external.Header.Get("Location"))
	require.NoError(t, err)
	require.Equal(t, "docs.example", destination.Host)
	require.Equal(t, "api guide", destination.Query().Get("q"))

	response := postHomeContract(t, app, SearchSuggestPath, url.Values{"search": {"docs"}})
	require.Equal(t, http.StatusOK, response.StatusCode)
	require.Equal(t, "no-store", response.Header.Get("Cache-Control"))
	require.Equal(t, "nosniff", response.Header.Get("X-Content-Type-Options"))
	var suggestions []searchSuggestion
	require.NoError(t, json.NewDecoder(response.Body).Decode(&suggestions))
	require.Equal(t, []searchSuggestion{{Name: "Local Docs", URL: "https://local.example/", NewTab: true}}, suggestions)
	empty := postHomeContract(t, app, SearchSuggestPath, nil)
	require.Equal(t, http.StatusBadRequest, empty.StatusCode)
	var noSuggestions []searchSuggestion
	require.NoError(t, json.NewDecoder(empty.Body).Decode(&noSuggestions))
	require.NotNil(t, noSuggestions)
	require.Empty(t, noSuggestions)
	require.Equal(t, http.StatusBadRequest, postHomeContract(t, app, SearchSuggestPath, url.Values{"search": {strings.Repeat("z", 513)}}).StatusCode)
	require.Equal(t, http.StatusOK, postHomeContract(t, app, "/", url.Values{"search": {"docs"}}).StatusCode)

	options.Mode = "select"
	require.NoError(t, data.UpdateSearchOptions(true, true, options))
	require.Equal(t, http.StatusNotFound, postHomeContract(t, app, SearchSuggestPath, url.Values{"search": {"docs"}}).StatusCode)
}

func TestThemeChoiceContract(t *testing.T) {
	app := newHomeContractApp(t)
	selected, _ := define.ThemeSnapshot()
	t.Cleanup(func() { define.SetTheme(selected) })
	define.SetTheme("blackboard")
	require.NoError(t, mdi.Init())
	require.NoError(t, os.WriteFile("config.yml", []byte("Theme: blackboard\nThemeChoices: [tron]\n"), 0600))

	chosen := postHomeContract(t, app, ThemeChoicePath, url.Values{"theme": {"tron"}, "back": {"/help"}})
	require.Equal(t, http.StatusSeeOther, chosen.StatusCode)
	require.Equal(t, "/help", chosen.Header.Get("Location"))
	require.Equal(t, "no-store", chosen.Header.Get("Cache-Control"))
	require.Len(t, chosen.Cookies(), 1)
	cookie := chosen.Cookies()[0]
	require.Equal(t, "tron", cookie.Value)
	require.True(t, cookie.HttpOnly)
	require.Equal(t, http.SameSiteLaxMode, cookie.SameSite)

	view := httptest.NewRequest(http.MethodGet, "/help", nil)
	view.AddCookie(cookie)
	res, err := app.Test(view)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Equal(t, "private", res.Header.Get("Cache-Control"))
	require.Contains(t, res.Header.Values("Vary"), "Cookie")
	var page struct {
		Choice themeChoiceForm
		Style  string
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&page))
	require.Len(t, page.Choice.Options, 2)
	require.Equal(t, "/help", page.Choice.Back)
	require.Equal(t, "tron", page.Choice.Options[1].Name)
	require.True(t, page.Choice.Options[1].Selected)
	require.Contains(t, page.Style, "#242B33")

	rejected := postHomeContract(t, app, ThemeChoicePath, url.Values{"theme": {"not-available"}})
	require.Equal(t, http.StatusBadRequest, rejected.StatusCode)
	require.Empty(t, rejected.Cookies())

	cleared := postHomeContract(t, app, ThemeChoicePath, url.Values{"theme": {"blackboard"}, "back": {"/elsewhere"}})
	require.Equal(t, http.StatusSeeOther, cleared.StatusCode)
	require.Equal(t, "/", cleared.Header.Get("Location"))
	require.Len(t, cleared.Cookies(), 1)
	require.Negative(t, cleared.Cookies()[0].MaxAge)
}
