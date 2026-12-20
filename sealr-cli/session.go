package cli

import (
	"crypto/rand"
	"fmt"
	"maps"
	"time"

	"filippo.io/age"

	public "sealr/backend/protocol/identity"
	"sealr/backend/protocol/projects"
	"sealr/cli/internal/identity"
)

func (s *session) sync(e *projects.Event, checkpoint string) error {
	request := projects.Signed(s.k, s.state.Project, e)
	if s.v2 {
		request = projects.SignedV2(s.k, s.state.Project, e)
	}
	events, err := exchange(request)
	if err != nil {
		return err
	}
	state, err := projects.Replay(s.state.Project, events, checkpoint)
	if err != nil {
		return err
	}
	if state.Members[s.k.ID()] == "" {
		return projects.ErrDenied
	}
	if e != nil && state.Head != e.ID() {
		return projects.ErrConflict
	}
	newV2 := len(events) > 0 && events[0].Version == 2
	for _, event := range events {
		if (event.Version == 2) != newV2 {
			return projects.ErrInvalid
		}
	}
	var newProjectKey []byte
	if newV2 {
		envelope := state.KeyGrants[s.k.ID()]
		if len(envelope) == 0 {
			return projects.ErrDenied
		}
		newProjectKey, err = s.k.UnwrapProjectKey(s.state.Project, envelope)
		if err != nil {
			return projects.ErrDenied
		}
	}
	if err = replace(s.path, []byte(state.Head)); err != nil {
		return err
	}
	s.state, s.log = state, events
	s.v2, s.projectKey = newV2, newProjectKey
	return nil
}

func (s *session) publish(e projects.Event) error {
	e.Project = s.state.Project
	e.Parent = s.state.Head
	if s.v2 {
		e.Version = 2
		e.Time = time.Now().Unix()
	}
	e.Sign(s.k)
	trial := *s.state
	trial.Members = maps.Clone(s.state.Members)
	trial.Files = maps.Clone(s.state.Files)
	trial.KeyGrants = maps.Clone(s.state.KeyGrants)
	if err := trial.Apply(e); err != nil {
		return err
	}
	fmt.Println("proposed revision", e.ID())
	if err := s.sync(&e, e.Parent); err != nil {
		return err
	}
	fmt.Println("checkpoint", s.state.Head)
	return nil
}

func (s *session) createV2() error {
	key := make([]byte, projects.ProjectKeySize)
	if _, err := rand.Read(key); err != nil {
		return err
	}
	envelope, err := s.k.WrapProjectKey(s.state.Project, key)
	if err != nil {
		return err
	}
	s.v2, s.projectKey = true, key
	return s.publish(projects.Event{Kind: projects.CreateKind, Target: s.k.ID(), Role: projects.Admin,
		Files: map[string][]byte{}, KeyGrants: []projects.KeyGrant{{Member: s.k.ID(), Envelope: envelope}}})
}

func (s *session) decryptSnapshot(environment string, ciphertext []byte) ([]byte, error) {
	if s.v2 {
		return projects.DecryptSnapshot(s.projectKey, s.state.Project, environment, ciphertext)
	}
	return s.k.Decrypt(ciphertext, projects.MaxFile)
}

func (s *session) encryptSnapshot(environment string, plaintext []byte) ([]byte, error) {
	if s.v2 {
		return projects.EncryptSnapshot(s.projectKey, s.state.Project, environment, plaintext)
	}
	return seal(plaintext, s.state.Members)
}

func seal(data []byte, members map[string]string) ([]byte, error) {
	var recipients []age.Recipient
	for id := range members {
		_, r, err := public.Parse(id)
		if err != nil {
			return nil, err
		}
		recipients = append(recipients, r)
	}
	return identity.Encrypt(data, recipients...)
}

func (s *session) membership(target, role string) error {
	if s.v2 {
		return s.membershipV2(target, role)
	}
	if s.state.Members[s.k.ID()] != projects.Owner {
		return projects.ErrDenied
	}
	if _, _, err := public.Parse(target); err != nil {
		return err
	}
	next := maps.Clone(s.state.Members)
	if role == projects.Remove {
		delete(next, target)
	} else {
		next[target] = role
	}
	fmt.Println(role, target, "in", s.state.Project, "for ALL environments")
	if err := confirm(); err != nil {
		return err
	}
	files := map[string][]byte{}
	for env, cipher := range s.state.Files {
		data, err := s.k.Decrypt(cipher, projects.MaxFile)
		if err != nil {
			return err
		}
		files[env], err = seal(data, next)
		if err != nil {
			return err
		}
	}
	return s.publish(projects.Event{Target: target, Role: role, Files: files})
}

func (s *session) membershipV2(target, role string) error {
	if s.state.Members[s.k.ID()] != projects.Admin {
		return projects.ErrDenied
	}
	if _, _, err := public.Parse(target); err != nil {
		return err
	}
	if role != projects.Admin && role != projects.Editor && role != projects.Viewer && role != projects.Remove {
		return projects.ErrInvalid
	}
	if err := confirm(); err != nil {
		return err
	}
	switch role {
	case projects.Admin, projects.Editor, projects.Viewer:
		if role == s.state.Members[target] {
			return projects.ErrInvalid
		}
		envelope, err := s.k.WrapProjectKey(s.state.Project, s.projectKey)
		if err != nil {
			return err
		}
		return s.publish(projects.Event{Kind: projects.GrantKind, Target: target, Role: role,
			Files: map[string][]byte{}, KeyGrants: []projects.KeyGrant{{Member: target, Envelope: envelope}}})
	case projects.Remove:
		if s.state.Members[target] == "" {
			return projects.ErrInvalid
		}
		newKey := make([]byte, projects.ProjectKeySize)
		if _, err := rand.Read(newKey); err != nil {
			return err
		}
		files := make(map[string][]byte, len(s.state.Files))
		for environment, ciphertext := range s.state.Files {
			plain, err := s.decryptSnapshot(environment, ciphertext)
			if err != nil {
				return err
			}
			files[environment], err = projects.EncryptSnapshot(newKey, s.state.Project, environment, plain)
			if err != nil {
				return err
			}
		}
		grants := make([]projects.KeyGrant, 0, len(s.state.Members)-1)
		for member := range s.state.Members {
			if member == target {
				continue
			}
			envelope, err := s.k.WrapProjectKey(s.state.Project, newKey)
			if err != nil {
				return err
			}
			grants = append(grants, projects.KeyGrant{Member: member, Envelope: envelope})
		}
		s.projectKey = newKey
		return s.publish(projects.Event{Kind: projects.RemoveKind, Target: target, Role: projects.Remove,
			Files: files, KeyGrants: grants})
	}
	return projects.ErrInvalid
}
