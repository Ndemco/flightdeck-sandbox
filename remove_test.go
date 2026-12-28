package todo

import (
	"errors"
	"slices"
	"testing"
)

func newABC() *List {
	var l List
	l.Add("a")
	l.Add("b")
	l.Add("c")
	return &l
}

func TestRemove(t *testing.T) {
	tests := []struct {
		name string
		id   int
		want []Item
	}{
		{"first", 1, []Item{{ID: 2, Title: "b"}, {ID: 3, Title: "c"}}},
		{"middle", 2, []Item{{ID: 1, Title: "a"}, {ID: 3, Title: "c"}}},
		{"last", 3, []Item{{ID: 1, Title: "a"}, {ID: 2, Title: "b"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := newABC()
			if err := l.Remove(tt.id); err != nil {
				t.Fatalf("Remove(%d) = %v, want nil", tt.id, err)
			}
			if got := l.Items(); !slices.Equal(got, tt.want) {
				t.Errorf("Items() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRemoveUnknownID(t *testing.T) {
	tests := []struct {
		name          string
		id            int
		removeFirstly bool
	}{
		{"never added", 99, false},
		{"zero", 0, false},
		{"already removed", 2, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := newABC()
			if tt.removeFirstly {
				if err := l.Remove(tt.id); err != nil {
					t.Fatal(err)
				}
			}
			before := l.Items()
			if err := l.Remove(tt.id); !errors.Is(err, ErrNotFound) {
				t.Fatalf("Remove(%d) = %v, want ErrNotFound", tt.id, err)
			}
			if got := l.Items(); !slices.Equal(got, before) {
				t.Errorf("Items() = %v, want unchanged %v", got, before)
			}
		})
	}
}

func TestRemoveEmptyList(t *testing.T) {
	var l List
	if err := l.Remove(1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Remove(1) on empty list = %v, want ErrNotFound", err)
	}
	if got := l.Items(); len(got) != 0 {
		t.Errorf("Items() = %v, want empty", got)
	}
}

func TestRemoveDoesNotReuseIDs(t *testing.T) {
	tests := []struct {
		name string
		id   int
	}{
		{"middle", 2},
		{"last", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := newABC()
			if err := l.Remove(tt.id); err != nil {
				t.Fatal(err)
			}
			d := l.Add("d")
			if d.ID <= 3 {
				t.Errorf("new item ID = %d, want an ID no earlier item had (> 3)", d.ID)
			}
		})
	}
}

func TestRemoveKeepsDoneState(t *testing.T) {
	l := newABC()
	if err := l.Complete(3); err != nil {
		t.Fatal(err)
	}
	if err := l.Remove(1); err != nil {
		t.Fatal(err)
	}
	want := []Item{{ID: 2, Title: "b"}, {ID: 3, Title: "c", Done: true}}
	if got := l.Items(); !slices.Equal(got, want) {
		t.Errorf("Items() = %v, want %v", got, want)
	}
}
