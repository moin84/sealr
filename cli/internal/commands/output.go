package commands

import (
	"fmt"

	"github.com/moin84/sealr/cli/internal/api"
	"github.com/moin84/sealr/cli/internal/envfile"
	"github.com/moin84/sealr/cli/internal/ui"
)

func printCommit(r *api.CommitResult) {
	if !r.Changed || r.Commit == nil {
		fmt.Println("No changes.")
		return
	}
	fmt.Printf("%s %s %s\n", ui.Check(), r.Commit.Message, ui.Dim.Render("("+ui.ShortHash(r.Commit.Hash)+")"))
}

func toPairs(secrets []api.Secret) []envfile.Pair {
	out := make([]envfile.Pair, len(secrets))
	for i, s := range secrets {
		out[i] = envfile.Pair{Key: s.Key, Value: s.Value}
	}
	return out
}
