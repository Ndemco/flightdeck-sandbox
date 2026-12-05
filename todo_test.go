package todo

import (
	"errors"
	"testing"
)

func TestAddAndComplete(t *testing.T) {
	var l List
	a := l.Add("write tests")
	l.Add("ship it")

	if err := l.Complete(a.ID); err != nil {
		t.Fatalf("Complete(%d) = %v", a.ID, err)
	}

	items := l.Items()
	if len(items) != 2 || !items[0].Done || items[1].Done {
		t.Fatalf("Items() = %+v", items)
	}
}

func TestCompleteUnknownID(t *testing.T) {
	var l List
	if err := l.Complete(42); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Complete(42) = %v, want ErrNotFound", err)
	}
}
