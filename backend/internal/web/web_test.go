package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

func testFS() fstest.MapFS {
	return fstest.MapFS{
		"index.html":         {Data: []byte("<html>app</html>")},
		"index.html.gz":      {Data: []byte("gz-index")},
		"assets/app-1.js":    {Data: []byte("console.log(1)")},
		"assets/app-1.js.br": {Data: []byte("br-js")},
		"assets/app-1.js.gz": {Data: []byte("gz-js")},
		"assets/font.woff2":  {Data: []byte("font")},
	}
}

func get(t *testing.T, path, acceptEncoding string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if acceptEncoding != "" {
		req.Header.Set("Accept-Encoding", acceptEncoding)
	}
	rec := httptest.NewRecorder()
	handlerFor(testFS()).ServeHTTP(rec, req)
	return rec
}

func TestServesBestPrecompressedCopy(t *testing.T) {
	cases := []struct{ accept, encoding, body string }{
		{"gzip, deflate, br", "br", "br-js"},
		{"gzip", "gzip", "gz-js"},
		{"br;q=0, gzip", "gzip", "gz-js"},
		{"", "", "console.log(1)"},
	}
	for _, c := range cases {
		rec := get(t, "/assets/app-1.js", c.accept)
		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, c.encoding, rec.Header().Get("Content-Encoding"), c.accept)
		require.Equal(t, c.body, rec.Body.String(), c.accept)
		require.Contains(t, rec.Header().Get("Content-Type"), "javascript")
		require.Equal(t, "Accept-Encoding", rec.Header().Get("Vary"))
		require.Equal(t, immutable, rec.Header().Get("Cache-Control"))
	}
}

func TestUncompressedAssetsServedAsIs(t *testing.T) {
	rec := get(t, "/assets/font.woff2", "br, gzip")
	require.Empty(t, rec.Header().Get("Content-Encoding"))
	require.Empty(t, rec.Header().Get("Vary"))
	require.Equal(t, "font", rec.Body.String())
}

func TestSPAFallback(t *testing.T) {
	for _, p := range []string{"/", "/projects/app", "/assets/app-1.js.br", "/../etc/passwd"} {
		rec := get(t, p, "gzip")
		require.Equal(t, http.StatusOK, rec.Code, p)
		require.Equal(t, "gz-index", rec.Body.String(), p)
		require.Equal(t, revalidate, rec.Header().Get("Cache-Control"), p)
		require.Contains(t, rec.Header().Get("Content-Type"), "text/html", p)
	}
}
