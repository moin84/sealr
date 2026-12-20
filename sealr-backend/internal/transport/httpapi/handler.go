package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"sealr/backend/internal/modules/authentication/api"
	projectservice "sealr/backend/internal/modules/projects/api"
	"sealr/backend/protocol/projects"
)

type Application interface {
	Ready(context.Context) error
	Execute(context.Context, projects.Request) ([]projects.Event, error)
}

type Auditor interface {
	Access(actor, project string, write bool, status int)
}

func Handler(s Application, audit Auditor) http.Handler {
	mux := http.NewServeMux()
	registerWeb(mux, s)
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := s.Ready(ctx); err != nil {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(200)
	})
	slots := make(chan struct{}, 8)
	mux.HandleFunc("POST /v1/project", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			w.WriteHeader(429)
			return
		}
		var req projects.Request
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		d.DisallowUnknownFields()
		if d.Decode(&req) != nil || d.Decode(new(any)) != io.EOF {
			w.WriteHeader(400)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		events, err := s.Execute(ctx, req)
		status := 200
		switch {
		case errors.Is(err, projects.ErrDenied), errors.Is(err, authentication.ErrUnverified):
			status = 403
		case errors.Is(err, projects.ErrConflict):
			status = 409
		case errors.Is(err, projects.ErrInvalid):
			status = 400
		case errors.Is(err, projectservice.ErrFull):
			status = 413
		case err != nil:
			status = 503
		}
		if !errors.Is(err, authentication.ErrUnverified) {
			audit.Access(req.Actor, req.Project, req.Append != nil, status)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if status == 200 {
			_ = json.NewEncoder(w).Encode(events)
		}
	})
	return requestLog(mux, log.New(os.Stdout, "", log.LstdFlags|log.LUTC))
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func requestLog(next http.Handler, logger *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		tracked := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(tracked, r)
		status := tracked.status
		if status == 0 {
			status = http.StatusOK
		}
		route := r.Pattern
		if route == "" {
			route = "unmatched"
		}
		logger.Printf("service=backend method=%s route=%q status=%d duration_ms=%d", r.Method, route, status, time.Since(started).Milliseconds())
	})
}
