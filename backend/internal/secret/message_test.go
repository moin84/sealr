package secret

import (
	"testing"

	"github.com/moin84/sealr/backend/internal/domain"
)

func TestDefaultMessage(t *testing.T) {
	cur := state{"OLD": {}, "GONE": {}}
	cases := []struct {
		changes []Change
		want    string
	}{
		{[]Change{{Key: "NEW", Op: domain.OpSet}}, "Add NEW"},
		{[]Change{{Key: "OLD", Op: domain.OpSet}}, "Update OLD"},
		{[]Change{{Key: "GONE", Op: domain.OpDelete}}, "Delete GONE"},
		{[]Change{{Key: "A", Op: domain.OpSet}, {Key: "OLD", Op: domain.OpSet}, {Key: "GONE", Op: domain.OpDelete}}, "Change 3 keys (add 1, update 1, delete 1)"},
	}
	for _, c := range cases {
		if got := defaultMessage(c.changes, cur); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}

func TestDropNoops(t *testing.T) {
	cur := state{"SAME": {value: "1"}, "DIFF": {value: "1"}}
	got := dropNoops([]Change{
		{Key: "SAME", Op: domain.OpSet, Value: "1"},
		{Key: "DIFF", Op: domain.OpSet, Value: "2"},
		{Key: "MISSING", Op: domain.OpDelete},
		{Key: "ADD", Op: domain.OpSet, Value: "x"},
	}, cur)
	if len(got) != 2 || got[0].Key != "ADD" || got[1].Key != "DIFF" {
		t.Fatalf("unexpected changes: %+v", got)
	}
}
