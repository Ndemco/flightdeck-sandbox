package todo

import (
	"reflect"
	"testing"
)

func TestPendingAndDone(t *testing.T) {
	tests := []struct {
		name     string
		titles   []string
		complete []int
		pending  []string
		done     []string
	}{
		{name: "empty list", pending: []string{}, done: []string{}},
		{name: "all pending", titles: []string{"a", "b"}, pending: []string{"a", "b"}, done: []string{}},
		{name: "all done", titles: []string{"a", "b"}, complete: []int{2, 1}, pending: []string{}, done: []string{"a", "b"}},
		{name: "a done, b not", titles: []string{"a", "b"}, complete: []int{1}, pending: []string{"b"}, done: []string{"a"}},
		{
			name:     "mixed keeps order added",
			titles:   []string{"a", "b", "c", "d", "e"},
			complete: []int{4, 1, 3},
			pending:  []string{"b", "e"},
			done:     []string{"a", "c", "d"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var l List
			for _, title := range tt.titles {
				l.Add(title)
			}
			for _, id := range tt.complete {
				if err := l.Complete(id); err != nil {
					t.Fatalf("Complete(%d): %v", id, err)
				}
			}
			pending, done := l.Pending(), l.Done()
			if pending == nil || done == nil {
				t.Fatalf("got nil result: Pending=%v Done=%v", pending, done)
			}
			if got := titles(pending); !reflect.DeepEqual(got, tt.pending) {
				t.Errorf("Pending() = %v, want %v", got, tt.pending)
			}
			if got := titles(done); !reflect.DeepEqual(got, tt.done) {
				t.Errorf("Done() = %v, want %v", got, tt.done)
			}
			for _, it := range pending {
				if it.Done {
					t.Errorf("Pending() returned done item %+v", it)
				}
			}
			for _, it := range done {
				if !it.Done {
					t.Errorf("Done() returned pending item %+v", it)
				}
			}
		})
	}
}

func TestPendingAndDoneReturnCopies(t *testing.T) {
	var l List
	l.Add("a")
	l.Add("b")
	if err := l.Complete(2); err != nil {
		t.Fatal(err)
	}
	before := l.Items()

	pending := l.Pending()
	pending[0].Title = "changed"
	pending[0].Done = true
	done := l.Done()
	done[0].Title = "changed"
	done[0].Done = false
	_ = append(l.Pending(), Item{ID: 99, Title: "extra"})

	if got := l.Items(); !reflect.DeepEqual(got, before) {
		t.Errorf("list changed through returned slices: got %+v, want %+v", got, before)
	}
}

func titles(items []Item) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Title)
	}
	return out
}
