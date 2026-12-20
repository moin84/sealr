package cli

import (
	"bytes"
	"errors"

	"sealr/backend/protocol/projects"
)

func (s *session) file(op, env, arg string) error {
	var current, next []byte
	var err error
	if cipher, ok := s.state.Files[env]; ok {
		current, err = s.decryptSnapshot(env, cipher)
		if err != nil {
			return err
		}
	} else if op == "pull" || op == "rollback" {
		return errors.New("environment has no revisions")
	}
	switch op {
	case "pull":
		return pull(arg, current)
	case "rollback":
		next, err = s.rollback(env, arg)
	default:
		next, err = read(arg, projects.MaxFile)
	}
	if err != nil {
		return err
	}
	if err = preview(current, next); err != nil {
		return err
	}
	if op == "diff" || bytes.Equal(current, next) && s.state.Files[env] != nil {
		return nil
	}
	if s.state.Members[s.k.ID()] == projects.Reader || s.state.Members[s.k.ID()] == projects.Viewer {
		return projects.ErrDenied
	}
	if err = confirm(); err != nil {
		return err
	}
	cipher, err := s.encryptSnapshot(env, next)
	if err != nil {
		return err
	}
	event := projects.Event{Files: map[string][]byte{env: cipher}}
	if s.v2 {
		event.Kind = projects.SnapshotKind
		event.Environment = env
	}
	return s.publish(event)
}

func (s *session) rollback(env, id string) ([]byte, error) {
	var prev []byte
	for i, e := range s.log {
		cipher := e.Files[env]
		if cipher == nil {
			continue
		}
		if e.ID() != id {
			prev = cipher
			continue
		}
		if e.Role != "" {
			return nil, errors.New("cannot undo membership as a file change")
		}
		var before []byte
		var err error
		if prev != nil {
			before, err = s.decryptSnapshot(env, prev)
			if err != nil {
				return nil, err
			}
		}
		after, err := s.decryptSnapshot(env, cipher)
		if err != nil {
			return nil, err
		}
		var later [][]byte
		for _, entry := range s.log[i+1:] {
			if data := entry.Files[env]; data != nil {
				plain, err := s.decryptSnapshot(env, data)
				if err != nil {
					return nil, err
				}
				later = append(later, plain)
			}
		}
		return undo(before, after, later)
	}
	return nil, errors.New("revision not found")
}
