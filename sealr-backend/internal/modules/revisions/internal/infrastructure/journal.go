// Package revisions owns the ordered, append-only history of encrypted project events.
package revisions

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"sealr/backend/protocol/projects"
)

type Journal struct{ tx *sql.Tx }

func In(tx *sql.Tx) Journal { return Journal{tx: tx} }

// Load locks even an empty stream so competing project creations serialize.
func (j Journal) Load(ctx context.Context, name string) ([]projects.Event, error) {
	if _, err := j.tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", name); err != nil {
		return nil, err
	}
	rows, err := j.tx.QueryContext(ctx, "SELECT seq,body FROM events WHERE project=$1 ORDER BY seq", name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []projects.Event
	for rows.Next() {
		var seq int
		var data []byte

		if err = rows.Scan(&seq, &data); err != nil {
			return nil, err
		}
		e, err := decode(seq, len(events)+1, data)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (j Journal) Append(ctx context.Context, seq int, e projects.Event) error {
	_, err := j.tx.ExecContext(ctx, "INSERT INTO events(project,seq,body) VALUES($1,$2,$3)", e.Project, seq, projects.Encode(e))
	return err
}

func decode(seq, expected int, data []byte) (projects.Event, error) {
	var e projects.Event
	if seq != expected {
		return e, errors.New("discontinuous project history")
	}
	err := json.Unmarshal(data, &e)
	return e, err
}
