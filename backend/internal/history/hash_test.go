package history

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestHashIsDeterministicAndSensitive(t *testing.T) {
	base := Commit{
		ParentHash: "abc",
		ID:         uuid.New(),
		FileID:     uuid.New(),
		AuthorID:   uuid.New(),
		Message:    "update",
		CreatedAt:  time.Now(),
		Entries: []Entry{
			{Key: "B", Op: "set", ValueSealed: []byte{1, 2}},
			{Key: "A", Op: "delete"},
		},
	}
	h := Hash(base)
	require.Len(t, h, 64)

	// Entry order does not matter; sub-microsecond time does not matter.
	reordered := base
	reordered.Entries = []Entry{base.Entries[1], base.Entries[0]}
	reordered.CreatedAt = base.CreatedAt.Add(100 * time.Nanosecond).Truncate(time.Microsecond)
	if Timestamp(reordered.CreatedAt).Equal(Timestamp(base.CreatedAt)) {
		require.Equal(t, h, Hash(reordered))
	}

	revert := uuid.New()
	mutations := []func(*Commit){
		func(c *Commit) { c.ParentHash = "abd" },
		func(c *Commit) { c.ID = uuid.New() },
		func(c *Commit) { c.FileID = uuid.New() },
		func(c *Commit) { c.AuthorID = uuid.New() },
		func(c *Commit) { c.Message = "updatf" },
		func(c *Commit) { c.RevertOf = &revert },
		func(c *Commit) { c.CreatedAt = c.CreatedAt.Add(time.Second) },
		func(c *Commit) { c.Entries = []Entry{{Key: "B", Op: "set", ValueSealed: []byte{1, 3}}, c.Entries[1]} },
		func(c *Commit) { c.Entries = []Entry{{Key: "C", Op: "set", ValueSealed: []byte{1, 2}}, c.Entries[1]} },
		func(c *Commit) { c.Entries = c.Entries[:1] },
	}
	for i, m := range mutations {
		c := base
		c.Entries = append([]Entry(nil), base.Entries...)
		m(&c)
		require.NotEqual(t, h, Hash(c), "mutation %d must change the hash", i)
	}
}

func TestFieldBoundariesAreUnambiguous(t *testing.T) {
	a := Commit{ParentHash: "ab", Message: "c"}
	b := Commit{ParentHash: "a", Message: "bc"}
	require.NotEqual(t, Hash(a), Hash(b))
}
