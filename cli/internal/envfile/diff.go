package envfile

// Changes lists the keys that differ between two versions of a file.
type Changes struct {
	Added, Updated, Removed []string
}

func (c Changes) Empty() bool { return len(c.Added)+len(c.Updated)+len(c.Removed) == 0 }

// Diff compares current to next by key.
func Diff(current, next []Pair) Changes {
	cur := make(map[string]string, len(current))
	for _, p := range current {
		cur[p.Key] = p.Value
	}
	var c Changes
	seen := make(map[string]bool, len(next))
	for _, p := range next {
		seen[p.Key] = true
		if old, ok := cur[p.Key]; !ok {
			c.Added = append(c.Added, p.Key)
		} else if old != p.Value {
			c.Updated = append(c.Updated, p.Key)
		}
	}
	for k := range cur {
		if !seen[k] {
			c.Removed = append(c.Removed, k)
		}
	}
	return c
}
