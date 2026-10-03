package envfile

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	in := `# comment
export A=plain value   # trailing comment
B='single $NOT_EXPANDED # kept'
C="line1\nline2 \"q\" \$HOME"
D="multi
line"
EMPTY=
URL=postgres://u:p@h/db?x=1#frag
PASS=pa$$word
A=override
`
	got, err := Parse(in)
	require.NoError(t, err)
	require.Equal(t, []Pair{
		{"A", "override"},
		{"B", "single $NOT_EXPANDED # kept"},
		{"C", "line1\nline2 \"q\" $HOME"},
		{"D", "multi\nline"},
		{"EMPTY", ""},
		{"URL", "postgres://u:p@h/db?x=1#frag"},
		{"PASS", "pa$$word"},
	}, got)
}

func TestParseErrors(t *testing.T) {
	for _, in := range []string{"NOEQUALS", "1BAD=x", `A="unterminated`, "A='open"} {
		_, err := Parse(in)
		require.Error(t, err, in)
	}
}

func TestRoundTrip(t *testing.T) {
	pairs := []Pair{
		{"A", "tricky \"quotes\" and \\ backslash"},
		{"B", "$VAR and ${OTHER} and `cmd`"},
		{"C", "multi\nline\r\nvalue"},
		{"D", "  spaces  "},
		{"E", "#notacomment"},
		{"F", "it's"},
		{"G", ""},
	}
	out := Marshal(pairs)
	back, err := Parse(out)
	require.NoError(t, err)
	require.ElementsMatch(t, pairs, back)
}
