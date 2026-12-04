package editor

import (
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/soulteary/flare/internal/resources/assets"
	"github.com/stretchr/testify/require"
)

func TestEditorClientVersionMatchesServedBundles(t *testing.T) {
	app := fiber.New()
	assets.RegisterRouting(app)
	registerEditorClient(app)
	version, err := editorAssetVersion()
	require.NoError(t, err)
	digest, err := hex.DecodeString(version)
	require.NoError(t, err)
	require.Len(t, digest, 32)

	for _, filename := range []string{"app.js", "batch.js"} {
		asset, err := clientAssets.ReadFile("client/" + filename)
		require.NoError(t, err)
		for _, test := range []struct{ value, cache string }{
			{version, "public, max-age=31536000, immutable"},
			{"obsolete", "public, max-age=0, must-revalidate"},
		} {
			res, err := app.Test(httptest.NewRequest(http.MethodGet, "/assets/editor-ui/"+filename+"?v="+test.value, nil))
			require.NoError(t, err)
			body, err := io.ReadAll(res.Body)
			require.NoError(t, res.Body.Close())
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, res.StatusCode)
			require.Equal(t, asset, body)
			require.Equal(t, test.cache, res.Header.Get("Cache-Control"), filename)
		}
	}
}
