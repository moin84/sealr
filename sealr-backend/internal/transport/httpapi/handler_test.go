package httpapi

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRejectMalformed(t *testing.T) {
	handler := Handler(nil, nil)
	for _, body := range []string{"{", "{}{}", "{\"unknown\":true}", strings.Repeat(" ", 1<<20) + "{}"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("POST", "/v1/project", strings.NewReader(body)))
		if rec.Code != 400 {
			t.Fatalf("unexpected status %d", rec.Code)
		}
	}
}

func TestRequestLogUsesRouteTemplateAndOmitsQuery(t *testing.T) {
	var output bytes.Buffer
	mux := http.NewServeMux()
	mux.HandleFunc("POST /invite/{code}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})
	handler := requestLog(mux, log.New(&output, "", 0))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest("POST", "/invite/private-code?secret=query-value", nil))
	line := output.String()
	if !strings.Contains(line, `route="POST /invite/{code}"`) || !strings.Contains(line, "status=201") {
		t.Fatalf("request log omitted safe route metadata: %q", line)
	}
	if strings.Contains(line, "private-code") || strings.Contains(line, "query-value") {
		t.Fatalf("request log exposed request data: %q", line)
	}
}
