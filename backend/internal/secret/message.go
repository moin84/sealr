package secret

import (
	"fmt"
	"strings"

	"github.com/moin84/sealr/backend/internal/domain"
)

// defaultMessage describes a commit when the author gave no message, e.g.
// "Update API_KEY" or "Change 3 keys (add 2, delete 1)".
func defaultMessage(changes []Change, cur state) string {
	verb := func(ch Change) string {
		if ch.Op == domain.OpDelete {
			return "Delete"
		}
		if _, ok := cur[ch.Key]; ok {
			return "Update"
		}
		return "Add"
	}
	if len(changes) == 1 {
		return verb(changes[0]) + " " + changes[0].Key
	}
	counts := map[string]int{}
	for _, ch := range changes {
		counts[verb(ch)]++
	}
	var parts []string
	for _, v := range []string{"Add", "Update", "Delete"} {
		if counts[v] > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", strings.ToLower(v), counts[v]))
		}
	}
	return fmt.Sprintf("Change %d keys (%s)", len(changes), strings.Join(parts, ", "))
}
