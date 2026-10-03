package client

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/moin84/sealr/cli/internal/api"
)

// Target identifies one env file: project slug, environment folder, file.
type Target struct {
	Project, Folder, File string
}

func (t Target) String() string { return fmt.Sprintf("%s/%s/%s", t.Project, t.Folder, t.File) }

// ResolveFile picks the file inside a folder. If the folder holds exactly one
// file, file may be empty.
func (c *Client) ResolveFile(ctx context.Context, project, folder, file string) (Target, error) {
	resp, err := c.ListFoldersWithResponse(ctx, project)
	if err := Check(resp, err, http.StatusOK); err != nil {
		return Target{}, err
	}
	var names []string
	for _, f := range resp.JSON200.Folders {
		names = append(names, f.Name)
		if f.Name == folder {
			return pickFile(project, f, file)
		}
	}
	return Target{}, fmt.Errorf("environment %q not found in project %q (environments: %s)", folder, project, listOrNone(names))
}

func pickFile(project string, f api.Folder, file string) (Target, error) {
	var files []string
	for _, ef := range f.Files {
		files = append(files, ef.Name)
		if ef.Name == file {
			return Target{project, f.Name, file}, nil
		}
	}
	switch {
	case file != "":
		return Target{}, fmt.Errorf("file %q not found in %s/%s (files: %s)", file, project, f.Name, listOrNone(files))
	case len(files) == 1:
		return Target{project, f.Name, files[0]}, nil
	case len(files) == 0:
		return Target{}, fmt.Errorf("%s/%s has no files yet; a project admin must create one", project, f.Name)
	default:
		return Target{}, fmt.Errorf("%s/%s has several files (%s); choose one with -n", project, f.Name, strings.Join(files, ", "))
	}
}

// ListSecrets fetches the decrypted secrets of a file.
func (c *Client) ListSecrets(ctx context.Context, t Target) (*api.SecretList, error) {
	resp, err := c.ListSecretsWithResponse(ctx, t.Project, t.Folder, t.File)
	if err := Check(resp, err, http.StatusOK); err != nil {
		return nil, err
	}
	return resp.JSON200, nil
}

func listOrNone(s []string) string {
	if len(s) == 0 {
		return "none"
	}
	return strings.Join(s, ", ")
}
