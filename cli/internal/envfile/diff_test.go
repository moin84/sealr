package envfile

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDiff(t *testing.T) {
	cur := []Pair{{"KEEP", "1"}, {"CHANGE", "1"}, {"DROP", "1"}}
	next := []Pair{{"KEEP", "1"}, {"CHANGE", "2"}, {"NEW", "1"}}
	d := Diff(cur, next)
	require.Equal(t, []string{"NEW"}, d.Added)
	require.Equal(t, []string{"CHANGE"}, d.Updated)
	require.Equal(t, []string{"DROP"}, d.Removed)
	require.False(t, d.Empty())
	require.True(t, Diff(cur, cur).Empty())
}
