// Package todo is a tiny in-memory to-do list.
package todo

import "errors"

// ErrNotFound is returned for an ID that isn't in the list.
var ErrNotFound = errors.New("todo: not found")

// Item is one entry in a List.
type Item struct {
	ID    int
	Title string
	Done  bool
}

// List holds items in the order they were added.
type List struct {
	items  []Item
	nextID int
}

// Add appends an item with the given title and returns it.
func (l *List) Add(title string) Item {
	l.nextID++
	item := Item{ID: l.nextID, Title: title}
	l.items = append(l.items, item)
	return item
}

// Complete marks the item with the given ID as done.
func (l *List) Complete(id int) error {
	for i := range l.items {
		if l.items[i].ID == id {
			l.items[i].Done = true
			return nil
		}
	}
	return ErrNotFound
}

// Items returns a copy of every item, in order.
func (l *List) Items() []Item {
	return append([]Item(nil), l.items...)
}
