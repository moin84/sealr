// Package web serves the compiled frontend embedded in the server binary.
// Build it with `npm run build` in frontend/, which writes into dist/ along
// with precompressed .br and .gz copies of each text asset.
package web

import (
	"embed"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"
)

//go:embed all:dist
var dist embed.FS

const (
	immutable  = "public, max-age=31536000, immutable"
	revalidate = "no-cache"
)

// Handler serves files straight from the embedded FS (no per-request copy or
// compression) and falls back to index.html for client-side routes.
func Handler() http.Handler {
	root, _ := fs.Sub(dist, "dist")
	return handlerFor(root)
}

func handlerFor(root fs.FS) http.Handler {
	enc := findEncodings(root)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		cache := revalidate
		if isAsset(root, p) {
			if strings.HasPrefix(p, "assets/") {
				// Vite emits content-hashed asset names.
				cache = immutable
			}
		} else {
			// SPA fallback: every other path renders the app shell.
			p = "index.html"
		}
		w.Header().Set("Cache-Control", cache)
		serve(w, r, root, p, enc[p])
	})
}

// isAsset reports whether p names a servable file. Precompressed copies are
// only reachable through content negotiation.
func isAsset(root fs.FS, p string) bool {
	if p == "" || p == "index.html" || isVariant(p) {
		return false
	}
	st, err := fs.Stat(root, p)
	return err == nil && !st.IsDir()
}

func serve(w http.ResponseWriter, r *http.Request, root fs.FS, p string, have encodings) {
	name, encoding := p, pick(r.Header.Get("Accept-Encoding"), have)
	if encoding != "" {
		name = p + encodingExt[encoding]
		w.Header().Set("Content-Encoding", encoding)
	}
	if have != (encodings{}) {
		w.Header().Add("Vary", "Accept-Encoding")
	}
	f, err := root.Open(name)
	if err != nil {
		http.Error(w, "frontend not built: run `npm run build` in frontend/", http.StatusNotFound)
		return
	}
	defer f.Close()
	ctype := mime.TypeByExtension(path.Ext(p))
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ctype)
	// Embedded files support seeking, so ServeContent handles HEAD and ranges.
	http.ServeContent(w, r, p, time.Time{}, f.(io.ReadSeeker))
}
