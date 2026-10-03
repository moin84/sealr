package secret

import (
	"time"

	"github.com/google/uuid"

	"github.com/moin84/sealr/backend/internal/db/dbq"
	"github.com/moin84/sealr/backend/internal/domain"
)

// FileRef addresses one env file: project slug, folder (environment), file.
type FileRef struct {
	Slug, Folder, File string
}

type Author struct {
	ID   uuid.UUID
	Name string
}

type Folder struct {
	dbq.Folder
	Files []dbq.ListFilesForProjectRow
}

type Secret struct {
	Key       string
	Value     string
	CommitID  uuid.UUID
	UpdatedAt time.Time
	UpdatedBy Author
}

type SecretList struct {
	Head    *uuid.UUID
	Secrets []Secret
}

// Change is one requested modification to a key.
type Change struct {
	Key   string
	Op    domain.ChangeOp
	Value string
}

type KeyValue struct {
	Key, Value string
}

type CommitInput struct {
	Base    *uuid.UUID // reject with a conflict if the file's head moved on
	Message string
	Changes []Change
}

type ReplaceInput struct {
	Base    *uuid.UUID
	Message string
	Secrets []KeyValue
}

type CommitMeta struct {
	ID        uuid.UUID
	ParentID  *uuid.UUID
	Author    Author
	Message   string
	CreatedAt time.Time
	Hash      string
}

type ChangeSummary struct {
	Key string
	Op  domain.ChangeOp
}

type CommitSummary struct {
	CommitMeta
	Changes []ChangeSummary
}

// CommitResult is nil-Commit when the request matched the current state.
type CommitResult struct {
	Changed bool
	Commit  *CommitSummary
}

type ChangeDetail struct {
	Key      string
	Op       domain.ChangeOp
	OldValue *string
	NewValue *string
}

type CommitDetail struct {
	CommitMeta
	Changes []ChangeDetail
}

type KeyHistoryEntry struct {
	CommitID  uuid.UUID
	Author    Author
	Message   string
	CreatedAt time.Time
	Op        domain.ChangeOp
	Value     *string
}

type VerifyResult struct {
	Valid          bool
	CommitsChecked int
	BrokenAt       *uuid.UUID
}
