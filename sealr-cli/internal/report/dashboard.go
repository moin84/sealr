// Package report renders private offline CLI reports.
package report

import (
	"bytes"
	_ "embed"
	"html/template"
	"slices"
	"strings"
	"time"
)

//go:embed dashboard.html
var source string
var page = template.Must(template.New("dashboard").Parse(source))

type entry struct {
	Hash, Author, Action, Target string
	Environments                 []string
}
type environment struct {
	Name, Revision string
	Updates        int
}
type member struct{ ID, Role string }
type model struct {
	Project, Head, Generated string
	Members                  []member
	History                  []entry
	Environments             []environment
}

func Welcome() ([]byte, error) { return render(model{}) }

// Revision contains only display metadata from a verified event.
type Revision struct {
	Hash, Author, Role, Target string
	Environments               []string
}

func Report(project, head string, members map[string]string, events []Revision) ([]byte, error) {
	m := model{Project: project, Head: head, Generated: time.Now().UTC().Format(time.RFC3339)}
	for id, role := range members {
		m.Members = append(m.Members, member{id, role})
	}
	roleOrder := map[string]int{"admin": 0, "owner": 1, "editor": 2, "viewer": 3, "reader": 4}
	slices.SortFunc(m.Members, func(a, b member) int {
		if c := roleOrder[a.Role] - roleOrder[b.Role]; c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	updates := map[string]int{}
	latest := map[string]string{}
	for i := len(events) - 1; i >= 0; i-- {
		e := events[i]
		row := entry{Hash: e.Hash, Author: e.Author, Target: e.Target, Environments: e.Environments}
		switch e.Role {
		case "":
			row.Action = "Updated " + strings.Join(e.Environments, ", ")
		case "owner":
			row.Action = "Created project"
		case "remove":
			row.Action = "Removed member"
		default:
			row.Action = "Granted " + e.Role
		}
		for _, name := range e.Environments {
			if latest[name] == "" {
				latest[name] = e.Hash
			}
			updates[name]++
		}
		m.History = append(m.History, row)
	}
	for _, name := range []string{"development", "staging", "production"} {
		m.Environments = append(m.Environments, environment{name, latest[name], updates[name]})
	}
	return render(m)
}

func render(data model) ([]byte, error) {
	var b bytes.Buffer
	err := page.Execute(&b, data)
	return b.Bytes(), err
}
