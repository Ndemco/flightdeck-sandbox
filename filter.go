package todo

// Pending returns a copy of the items that are not done, in the order they were added.
func (l *List) Pending() []Item {
	return l.filter(false)
}

// Done returns a copy of the items that are done, in the order they were added.
func (l *List) Done() []Item {
	return l.filter(true)
}

func (l *List) filter(done bool) []Item {
	out := []Item{}
	for _, it := range l.items {
		if it.Done == done {
			out = append(out, it)
		}
	}
	return out
}
