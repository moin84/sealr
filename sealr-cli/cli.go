// Package cli keeps private keys and plaintext on the developer's machine.
package cli

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"golang.org/x/sys/unix"

	"sealr/backend/protocol/projects"
	"sealr/cli/internal/identity"
	"sealr/cli/internal/report"
)

var Usage = errors.New(`usage:
 sealr init | login EMAIL | id | version
 sealr create PROJECT
 sealr trust PROJECT CHECKPOINT
	sealr grant PROJECT PUBLIC_ID admin|editor|viewer
 sealr remove PROJECT PUBLIC_ID
 sealr verify PROJECT
 sealr dashboard PROJECT OUTPUT.html
 sealr history PROJECT ENV
 sealr keys PROJECT ENV
 sealr get PROJECT ENV KEY
 sealr set PROJECT ENV KEY [VALUE|-]
 sealr unset PROJECT ENV KEY
 sealr diff|push|pull PROJECT ENV FILE
 sealr rollback PROJECT ENV REVISION
`)

type session struct {
	k          *identity.Keys
	path       string
	state      *projects.State
	log        []projects.Event
	v2         bool
	projectKey []byte
}

func Run(args []string) error {
	arity := map[string]int{"dashboard": 3, "init": 1, "login": 2, "id": 1, "create": 2, "trust": 3, "grant": 4, "remove": 3, "verify": 2, "history": 3, "keys": 3, "get": 4, "unset": 4, "diff": 4, "push": 4, "pull": 4, "rollback": 4}
	validArity := len(args) > 0 && arity[args[0]] == len(args)
	if len(args) > 0 && args[0] == "set" {
		validArity = len(args) == 4 || len(args) == 5
	}
	if !validArity {
		return Usage
	}
	home := os.Getenv("SEALR_HOME")
	if home == "" {
		dir, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		home = filepath.Join(dir, ".sealr")
	}
	if err := os.MkdirAll(home, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(home)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return errors.New("SEALR_HOME must be a private directory (0700)")
	}
	lock, err := os.Open(home)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return errors.New("client directory locked")
	}
	op := args[0]
	if op == "login" {
		password, err := loginPassword()
		if err != nil {
			return err
		}
		return Login(home, args[1], password)
	}
	k, err := keys(home, op == "init")
	if err != nil {
		return err
	}
	if len(args) == 1 {
		fmt.Println(k.ID())
		return nil
	}
	return runProject(home, k, args)
}

func runProject(home string, k *identity.Keys, args []string) error {
	op, name := args[0], args[1]
	if !projects.Name.MatchString(name) {
		return Usage
	}
	s := session{k: k, path: filepath.Join(home, name+".head"), state: projects.New(name)}
	saved, err := read(s.path, 64)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if op == "create" {
		if err == nil {
			return errors.New("checkpoint already exists")
		}
		return s.createV2()
	}
	if op == "trust" {
		if err == nil {
			return errors.New("already trusted")
		}
		saved = []byte(args[2])
	}
	if len(saved) != 64 {
		return errors.New("first verify a checkpoint independently and use trust")
	}
	if err = s.sync(nil, string(saved)); err != nil {
		return err
	}
	if s.v2 && s.projectKey == nil {
		return errors.New("this account has no project key grant")
	}
	return s.command(args)
}

func (s *session) command(args []string) error {
	op := args[0]
	if op == "pull" {
		base := filepath.Base(args[3])
		if base == "identity.age" || filepath.Ext(base) == ".head" {
			return errors.New("refusing to overwrite identity or checkpoint")
		}
	}
	switch op {
	case "dashboard":
		if filepath.Ext(args[2]) != ".html" {
			return Usage
		}
		report, err := s.report()
		if err != nil {
			return err
		}
		if _, err := os.Lstat(args[2]); !os.IsNotExist(err) {
			return errors.New("choose a new HTML file")
		}
		return replace(args[2], report)
	case "trust":
		fmt.Println(s.state.Head)
		return nil
	case "grant":
		if args[3] != projects.Admin && args[3] != projects.Editor && args[3] != projects.Viewer {
			return Usage
		}
		return s.membership(args[2], args[3])
	case "remove":
		return s.membership(args[2], projects.Remove)
	case "verify":
		fmt.Printf("verified %d revisions\ncheckpoint %s\n", len(s.log), s.state.Head)
		return nil
	}
	env := args[2]
	if !projects.Environment(env) {
		return Usage
	}
	if op == "history" {
		for _, e := range s.log {
			if e.Role != "" {
				fmt.Println(e.ID(), e.Author, e.Role, e.Target)
			} else if e.Files[env] != nil {
				fmt.Println(e.ID(), e.Author, env)
			}
		}
		fmt.Println("checkpoint", s.state.Head)
		return nil
	}
	switch op {
	case "keys", "get", "set", "unset":
		return s.keyCommand(op, env, args[3:])
	}
	return s.file(op, env, args[3])
}

// Pass only the metadata needed by the renderer across the UI boundary.
func (s *session) report() ([]byte, error) {
	entries := make([]report.Revision, len(s.log))
	for i, e := range s.log {
		entries[i] = report.Revision{Hash: e.ID(), Author: e.Author, Role: e.Role, Target: e.Target, Environments: slices.Sorted(maps.Keys(e.Files))}
	}
	return report.Report(s.state.Project, s.state.Head, s.state.Members, entries)
}
