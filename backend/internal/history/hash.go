// Package history computes the tamper-evident hash chain over commits.
//
// Each commit hash covers its parent's hash, its metadata, and the SHA-256 of
// every sealed value it wrote. Changing, inserting or removing any historical
// commit or entry in the database breaks every hash after it.
package history

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash"
	"sort"
	"time"

	"github.com/google/uuid"
)

type Entry struct {
	Key         string
	Op          string
	ValueSealed []byte
}

type Commit struct {
	ParentHash string
	ID         uuid.UUID
	FileID     uuid.UUID
	AuthorID   uuid.UUID
	Message    string
	RevertOf   *uuid.UUID
	CreatedAt  time.Time
	Entries    []Entry
}

// Timestamp normalizes a time to what Postgres timestamptz stores (UTC,
// microsecond precision) so hashes recompute identically after a round trip.
func Timestamp(t time.Time) time.Time { return t.UTC().Truncate(time.Microsecond) }

// Hash returns the hex SHA-256 commit hash.
func Hash(c Commit) string {
	h := sha256.New()
	field(h, []byte("sealr/commit/v1"))
	field(h, []byte(c.ParentHash))
	field(h, c.ID[:])
	field(h, c.FileID[:])
	field(h, c.AuthorID[:])
	field(h, []byte(c.Message))
	if c.RevertOf != nil {
		field(h, c.RevertOf[:])
	} else {
		field(h, nil)
	}
	field(h, []byte(Timestamp(c.CreatedAt).Format(time.RFC3339Nano)))

	entries := append([]Entry(nil), c.Entries...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].Key < entries[j].Key })
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(len(entries)))
	h.Write(n[:])
	for _, e := range entries {
		field(h, []byte(e.Key))
		field(h, []byte(e.Op))
		if e.ValueSealed != nil {
			v := sha256.Sum256(e.ValueSealed)
			field(h, v[:])
		} else {
			field(h, nil)
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// field writes a length-prefixed value so field boundaries are unambiguous.
func field(h hash.Hash, b []byte) {
	var n [4]byte
	binary.BigEndian.PutUint32(n[:], uint32(len(b)))
	h.Write(n[:])
	h.Write(b)
}
