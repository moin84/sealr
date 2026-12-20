package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"sealr/backend/internal/modules/audit/api"
	"sealr/backend/internal/modules/authentication/api"
	"sealr/backend/internal/modules/identity/api"
	"sealr/backend/internal/platform/database"
	"sealr/backend/internal/transport/httpapi"
	keys "sealr/backend/protocol/identity"
)

func Run(args []string, serve func(http.Handler, func(context.Context)) error) error {
	if len(args) == 0 {
		return errors.New("missing server command")
	}
	if args[0] == "opaque-setup" {
		setup, err := authentication.GenerateOpaqueSetup()
		if err != nil {
			return errors.New("could not generate OPAQUE server setup")
		}
		fmt.Println(setup)
		return nil
	}
	db, err := database.Open(os.Getenv("SEALR_DSN_FILE"))
	if err != nil {
		return err
	}
	defer db.Close()
	var opaque *authentication.OpaqueExchange
	if setup := os.Getenv("SEALR_OPAQUE_SERVER_SETUP"); setup != "" {
		opaque, err = authentication.NewOpaqueExchange(setup)
		if err != nil {
			return errors.New("invalid SEALR_OPAQUE_SERVER_SETUP")
		}
	}
	s := application{db: db, opaque: opaque}
	log := audit.NewRecorder(db, os.Stderr)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	switch args[0] {
	case "serve":
		retention, err := auditRetention()
		if err != nil {
			return err
		}
		var background func(context.Context)
		if retention > 0 {
			background = func(ctx context.Context) { log.Maintain(ctx, retention) }
		}
		return serve(httpapi.Handler(s, log), background)
	case "migrate":
		err = s.Migrate(ctx)
	case "allow", "disable":
		if len(args) != 2 {
			return errors.New("expected one public ID")
		}
		if _, _, err := keys.Parse(args[1]); err != nil {
			return err
		}
		enabled := args[0] == "allow"
		err = identity.SetEnabled(ctx, db, args[1], enabled)
		log.Enrollment(args[1], enabled, err == nil)
	default:
		return errors.New("unknown server command")
	}
	if err != nil {
		return errors.New("database operation failed, check configuration and public ID")
	}
	return nil
}

func auditRetention() (time.Duration, error) {
	raw := os.Getenv("SEALR_AUDIT_RETENTION")
	if raw == "" || raw == "0" {
		return 0, nil
	}
	retention, err := time.ParseDuration(raw)
	if err != nil || retention < 24*time.Hour {
		return 0, errors.New("SEALR_AUDIT_RETENTION must be 0 or at least 24h")
	}
	return retention, nil
}
