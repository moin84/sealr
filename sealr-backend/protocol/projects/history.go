// Package projects implements the signed project log shared by clients and server.
package projects

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"

	"sealr/backend/protocol/identity"
)

const (
	Owner      = "owner"
	Admin      = "admin"
	Editor     = "editor"
	Reader     = "reader"
	Viewer     = "viewer"
	Remove     = "remove"
	MaxFile    = 128 << 10
	MaxHistory = 16 << 20
	MaxEvents  = 4096
)

var (
	ErrInvalid      = errors.New("invalid project event")
	ErrDenied       = errors.New("access denied")
	ErrConflict     = errors.New("project changed, review again")
	Name            = regexp.MustCompile("^[a-z][a-z0-9-]{0,62}$")
	EnvironmentName = regexp.MustCompile("^[a-z][a-z0-9-]{0,31}$")
)

func Environment(s string) bool { return s == "development" || s == "staging" || s == "production" }

func EnvironmentV2(s string) bool { return EnvironmentName.MatchString(s) }

// Signer allows clients to sign protocol records without exposing private keys.
type Signer interface {
	ID() string
	Sign([]byte) []byte
}

type Event struct {
	Project, Parent, Author string
	Target, Role            string
	Files                   map[string][]byte
	Signature               []byte
	Version                 int        `json:",omitempty"`
	Time                    int64      `json:",omitempty"`
	Kind                    string     `json:",omitempty"`
	Environment             string     `json:",omitempty"`
	KeyGrants               []KeyGrant `json:",omitempty"`
}

type KeyGrant struct {
	Member   string
	Envelope []byte
}

// Only fixed Go types and ASCII keys participate in this versioned wire format.
func Encode(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func (e Event) payload() []byte {
	e.Signature = nil
	domain := "sealr/event/v1\n"
	if e.Version == 2 {
		domain = "sealr/event/v2\n"
	}
	return append([]byte(domain), Encode(e)...)
}

func (e *Event) Sign(k Signer) { e.Author = k.ID(); e.Signature = k.Sign(e.payload()) }

func (e Event) ID() string { h := sha256.Sum256(Encode(e)); return hex.EncodeToString(h[:]) }

type State struct {
	Project, Head string
	Members       map[string]string
	Files         map[string][]byte
	KeyGrants     map[string][]byte
}

func New(name string) *State {
	return &State{Project: name, Members: map[string]string{}, Files: map[string][]byte{}, KeyGrants: map[string][]byte{}}
}

func (s *State) Apply(e Event) error {
	if e.Project != s.Project || !Name.MatchString(e.Project) || !identity.Verify(e.Author, e.payload(), e.Signature) {
		return ErrInvalid
	}
	if e.Parent != s.Head {
		return ErrConflict
	}
	if e.Version == 2 {
		return s.applyV2(e)
	}
	if e.Version != 0 {
		return ErrInvalid
	}
	if err := s.authorize(e); err != nil {
		return err
	}
	if err := checkSnapshots(e.Files); err != nil {
		return err
	}
	if e.Role == Remove {
		delete(s.Members, e.Target)
	} else if e.Role != "" {
		s.Members[e.Target] = e.Role
	}
	for env, data := range e.Files {
		s.Files[env] = data
	}
	s.Head = e.ID()
	return nil
}

func Replay(name string, events []Event, checkpoint string) (*State, error) {
	s := New(name)
	found := false
	for _, e := range events {
		if err := s.Apply(e); err != nil {
			return nil, err
		}
		if s.Head == checkpoint {
			found = true
		}
	}
	if checkpoint != "" && !found {
		return nil, errors.New("trusted checkpoint missing")
	}
	return s, nil
}
