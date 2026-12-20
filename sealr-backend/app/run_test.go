package app

import (
	"testing"
	"time"
)

func TestAuditRetention(t *testing.T) {
	for _, bad := range []string{"soon", "1h", "-24h"} {
		t.Setenv("SEALR_AUDIT_RETENTION", bad)
		if _, err := auditRetention(); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	t.Setenv("SEALR_AUDIT_RETENTION", "")
	if d, err := auditRetention(); err != nil || d != 0 {
		t.Fatalf("default %v %v", d, err)
	}
	t.Setenv("SEALR_AUDIT_RETENTION", "720h")
	if d, err := auditRetention(); err != nil || d != 720*time.Hour {
		t.Fatalf("valid %v %v", d, err)
	}
}
