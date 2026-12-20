package audit

import (
	"bytes"
	"strings"
	"testing"
)

func TestSingleLineRecords(t *testing.T) {
	var b bytes.Buffer
	l := New(&b)
	l.Access("actor", "attempt\nforgery", true, 403)
	l.Enrollment("id", false, true)
	if strings.Count(b.String(), "\n") != 2 || !strings.Contains(b.String(), "status=403") || !strings.Contains(b.String(), "enabled=false") {
		t.Fatal("unexpected audit output")
	}
}
