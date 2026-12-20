// Package audit exposes only metadata fields to the audit sink.
package audit

import (
	"io"
	"log"
)

type Log struct{ out *log.Logger }

func New(w io.Writer) Log { return Log{log.New(w, "", log.LstdFlags|log.LUTC)} }

func (l Log) Access(actor, project string, write bool, status int) {
	l.out.Printf("actor=%q project=%q write=%t status=%d", actor, project, write, status)
}

func (l Log) Enrollment(id string, enabled, success bool) {
	l.out.Printf("operator=local target=%q enabled=%t success=%t", id, enabled, success)
}

func (l Log) StorageError() {
	l.out.Printf("audit storage unavailable")
}
