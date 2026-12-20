package audit

import (
	"context"
	"database/sql"
	"io"
	"time"
)

// Recorder keeps the single-line stderr trail and appends durable metadata
// records. It never receives secret values, bodies, headers, or keys.
type Recorder struct {
	db  *sql.DB
	log Log
}

func NewRecorder(db *sql.DB, w io.Writer) Recorder {
	return Recorder{db: db, log: New(w)}
}

func (r Recorder) Access(actor, project string, write bool, status int) {
	r.log.Access(actor, project, write, status)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := r.db.ExecContext(ctx,
		"INSERT INTO audit_log(actor,project,write,status) VALUES($1,$2,$3,$4)",
		actor, project, write, status); err != nil {
		// Auditing must not break the operation being audited.
		r.log.StorageError()
	}
}

func (r Recorder) Enrollment(id string, enabled, success bool) {
	r.log.Enrollment(id, enabled, success)
}

// Prune deletes entries older than the retention window. Commit history is
// never pruned because verification needs the complete signed chain.
func (r Recorder) Prune(ctx context.Context, before time.Time) (int64, error) {
	result, err := r.db.ExecContext(ctx, "DELETE FROM audit_log WHERE created_at < $1", before)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Maintain periodically applies audit retention until ctx is done.
func (r Recorder) Maintain(ctx context.Context, retention time.Duration) {
	if retention <= 0 {
		return
	}
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		prune, cancel := context.WithTimeout(ctx, 15*time.Second)
		if _, err := r.Prune(prune, time.Now().Add(-retention)); err != nil && ctx.Err() == nil {
			r.log.StorageError()
		}
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
