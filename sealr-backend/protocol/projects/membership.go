package projects

import "sealr/backend/protocol/identity"

// authorize validates the transition against the membership at the parent revision.
func (s *State) authorize(e Event) error {
	if s.Head == "" {
		if e.Target != e.Author || e.Role != Owner || len(e.Files) != 0 {
			return ErrDenied
		}
		return nil
	}
	role := s.Members[e.Author]
	if role != Owner && role != Editor {
		return ErrDenied
	}
	if e.Role == "" {
		if e.Target != "" || len(e.Files) != 1 {
			return ErrInvalid
		}
		return nil
	}
	if role != Owner || s.Members[e.Target] == Owner {
		return ErrDenied
	}
	if _, _, err := identity.Parse(e.Target); err != nil {
		return ErrInvalid
	}
	switch e.Role {
	case Reader, Editor:
		if s.Members[e.Target] == e.Role || (len(s.Members) >= 32 && s.Members[e.Target] == "") {
			return ErrInvalid
		}
	case Remove:
		if s.Members[e.Target] == "" {
			return ErrInvalid
		}
	default:
		return ErrInvalid
	}
	return s.checkReplacements(e.Files)
}
