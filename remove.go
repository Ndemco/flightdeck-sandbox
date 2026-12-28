package todo

import "slices"

// Remove deletes the item with the given ID, keeping the others in order.
// IDs of removed items are never reused.
func (l *List) Remove(id int) error {
	i := slices.IndexFunc(l.items, func(it Item) bool { return it.ID == id })
	if i < 0 {
		return ErrNotFound
	}
	l.items = slices.Delete(l.items, i, i+1)
	return nil
}
