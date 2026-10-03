package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/moin84/sealr/backend/internal/app"
	"github.com/moin84/sealr/backend/internal/config"
	"github.com/moin84/sealr/backend/internal/crypto"
	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/store"
)

const shutdownTimeout = 15 * time.Second

func serveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Start the HTTP server (refuses to start with pending migrations)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return serve(ctx)
		},
	}
}

func serve(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))
	keys, err := crypto.NewKeyring(cfg.MasterKeyBytes)
	if err != nil {
		return err
	}
	pool, err := store.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := store.EnsureCurrent(ctx, pool); err != nil {
		return err
	}
	if err := app.CheckMasterKey(ctx, dbq.New(pool), keys); err != nil {
		return err
	}
	a, err := app.New(ctx, cfg, pool, keys, log)
	if err != nil {
		return err
	}
	go a.RunJanitor(ctx)

	srv := newHTTPServer(cfg.ListenAddr, a.Handler)
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	log.Info("sealr-server listening", "addr", cfg.ListenAddr, "version", version, "master_key_id", keys.ID())

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// newHTTPServer sets timeouts that protect against slow-client attacks.
func newHTTPServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}
}
