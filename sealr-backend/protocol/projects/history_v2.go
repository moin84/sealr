package projects

import (
	"bytes"
	"errors"

	"sealr/backend/protocol/identity"
)

const (
	SnapshotKind = "snapshot"
	CreateKind   = "create"
	GrantKind    = "grant"
	RoleKind     = "role"
	RemoveKind   = "remove"
)

func validProjectRole(role string) bool {
	return role == Admin || role == Editor || role == Viewer
}

func validV2KeyGrant(grant KeyGrant) bool {
	if _, _, err := identity.Parse(grant.Member); err != nil {
		return false
	}
	return len(grant.Envelope) > len(agePrefix) && len(grant.Envelope) <= maxKeyEnvelope && bytes.HasPrefix(grant.Envelope, agePrefix)
}

func grantsByMember(grants []KeyGrant) (map[string][]byte, bool) {
	byMember := make(map[string][]byte, len(grants))
	for _, grant := range grants {
		if !validV2KeyGrant(grant) {
			return nil, false
		}
		if _, exists := byMember[grant.Member]; exists {
			return nil, false
		}
		byMember[grant.Member] = grant.Envelope
	}
	return byMember, true
}

func (s *State) applyV2(e Event) error {
	if e.Time <= 0 {
		return ErrInvalid
	}
	grants, ok := grantsByMember(e.KeyGrants)
	if !ok {
		return ErrInvalid
	}
	if err := checkV2Snapshots(e.Files); err != nil {
		return err
	}
	switch e.Kind {
	case CreateKind:
		return s.createV2(e, grants)
	case SnapshotKind:
		return s.snapshotV2(e)
	case GrantKind:
		return s.grantV2(e, grants)
	case RoleKind:
		return s.roleV2(e)
	case RemoveKind:
		return s.removeV2(e, grants)
	default:
		return ErrInvalid
	}
}

func (s *State) createV2(e Event, grants map[string][]byte) error {
	if s.Head != "" || e.Parent != "" || e.Author != e.Target || e.Role != Admin ||
		len(e.Files) != 0 || len(grants) != 1 || len(grants[e.Author]) == 0 {
		return ErrDenied
	}
	s.Members[e.Author] = Admin
	s.KeyGrants = grants
	s.Head = e.ID()
	return nil
}

func (s *State) snapshotV2(e Event) error {
	if s.Head == "" || (s.Members[e.Author] != Admin && s.Members[e.Author] != Editor) ||
		e.Target != "" || e.Role != "" || !EnvironmentV2(e.Environment) ||
		len(e.Files) != 1 || len(e.Files[e.Environment]) == 0 || len(e.KeyGrants) != 0 {
		return ErrDenied
	}
	s.Files[e.Environment] = e.Files[e.Environment]
	s.Head = e.ID()
	return nil
}

func (s *State) grantV2(e Event, grants map[string][]byte) error {
	if s.Head == "" || s.Members[e.Author] != Admin || e.Target == "" ||
		!validProjectRole(e.Role) || s.Members[e.Target] != "" || len(e.Files) != 0 ||
		len(grants) != 1 || len(grants[e.Target]) == 0 {
		return ErrDenied
	}
	if _, _, err := identity.Parse(e.Target); err != nil {
		return ErrInvalid
	}
	s.Members[e.Target] = e.Role
	s.KeyGrants[e.Target] = grants[e.Target]
	s.Head = e.ID()
	return nil
}

func (s *State) roleV2(e Event) error {
	if s.Head == "" || s.Members[e.Author] != Admin || e.Target == "" ||
		!validProjectRole(e.Role) || s.Members[e.Target] == "" || len(e.Files) != 0 ||
		len(e.KeyGrants) != 0 {
		return ErrDenied
	}
	if s.Members[e.Target] == Admin && e.Role != Admin && activeAdmins(s.Members) == 1 {
		return ErrDenied
	}
	s.Members[e.Target] = e.Role
	s.Head = e.ID()
	return nil
}

func (s *State) removeV2(e Event, grants map[string][]byte) error {
	if s.Head == "" || s.Members[e.Author] != Admin || e.Target == "" ||
		s.Members[e.Target] == "" || e.Role != Remove || e.Environment != "" {
		return ErrDenied
	}
	if s.Members[e.Target] == Admin && activeAdmins(s.Members) == 1 {
		return ErrDenied
	}
	remaining := make(map[string]string, len(s.Members)-1)
	for member, role := range s.Members {
		if member != e.Target {
			remaining[member] = role
		}
	}
	if len(grants) != len(remaining) || len(e.Files) != len(s.Files) {
		return ErrInvalid
	}
	for member := range remaining {
		if len(grants[member]) == 0 {
			return ErrInvalid
		}
	}
	if err := checkReencryptedSnapshots(s.Files, e.Files); err != nil {
		return err
	}
	delete(s.Members, e.Target)
	s.Files = e.Files
	s.KeyGrants = grants
	s.Head = e.ID()
	return nil
}

func activeAdmins(members map[string]string) int {
	count := 0
	for _, role := range members {
		if role == Admin {
			count++
		}
	}
	return count
}

func checkReencryptedSnapshots(old, next map[string][]byte) error {
	for environment, previous := range old {
		current, exists := next[environment]
		if !exists || len(current) == 0 || bytes.Equal(previous, current) {
			return ErrInvalid
		}
	}
	for environment := range next {
		if _, exists := old[environment]; !exists {
			return errors.New("key rotation changed the environment set")
		}
	}
	return nil
}
