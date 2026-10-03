package web

import (
	"io/fs"
	"strings"
)

// encodings records which precompressed copies exist for one file.
type encodings struct{ br, gzip bool }

var encodingExt = map[string]string{"br": ".br", "gzip": ".gz"}

func isVariant(p string) bool { return strings.HasSuffix(p, ".br") || strings.HasSuffix(p, ".gz") }

// findEncodings indexes the .br and .gz copies written by the frontend build.
func findEncodings(root fs.FS) map[string]encodings {
	out := map[string]encodings{}
	_ = fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		switch {
		case strings.HasSuffix(p, ".br"):
			e := out[strings.TrimSuffix(p, ".br")]
			e.br = true
			out[strings.TrimSuffix(p, ".br")] = e
		case strings.HasSuffix(p, ".gz"):
			e := out[strings.TrimSuffix(p, ".gz")]
			e.gzip = true
			out[strings.TrimSuffix(p, ".gz")] = e
		}
		return nil
	})
	return out
}

// pick chooses the best encoding the client accepts and we have: Brotli
// (smallest), then gzip, else "" for the original bytes.
func pick(acceptEncoding string, have encodings) string {
	var br, gzip bool
	for _, part := range strings.Split(acceptEncoding, ",") {
		name, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if refused(params) {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "br":
			br = true
		case "gzip":
			gzip = true
		}
	}
	switch {
	case br && have.br:
		return "br"
	case gzip && have.gzip:
		return "gzip"
	}
	return ""
}

// refused reports a q=0 parameter ("not acceptable").
func refused(params string) bool {
	q, ok := strings.CutPrefix(strings.ReplaceAll(strings.TrimSpace(params), " ", ""), "q=")
	return ok && strings.Trim(q, "0.") == ""
}
