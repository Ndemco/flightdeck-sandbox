# To-do List Maintenance — Engineering Design

## Overview
The `todo` package (`todo.go`) holds items in a slice on `List`, with `Add`, `Complete` and `Items`. This design adds removal and two filtered views. It changes no existing behavior.

## Approach
- **Removal** is a new method `Remove(id int) error` on `List`. It deletes the item with that ID from the slice, preserving the order of the others, and returns `ErrNotFound` when no item has that ID. IDs are never reused: `nextID` is not decremented.
- **Filtering** adds two methods on `List`: `Pending() []Item` returns the items that are not done, and `Done() []Item` returns the items that are done. Both return a copy, in the order the items were added, and never nil-versus-empty sensitive: callers may range over the result.
- Each change goes in its own new file (`remove.go` and `filter.go`) with its own test file, so the two can be built independently. `todo.go` is not edited.

## Components and Interfaces
- `func (l *List) Remove(id int) error`
- `func (l *List) Pending() []Item`
- `func (l *List) Done() []Item`

## Error Handling
- `Remove` of an unknown ID returns the existing `ErrNotFound`.

## Testing Strategy
- Table-driven unit tests next to each file, run with `go test ./...`; the repository's CI workflow runs the same command on every pull request.
- Tests cover: removing the first, middle and last item; removing an unknown ID; IDs not being reused after a removal; filtering an empty list; filtering a mixed list; the order of filtered results.

## Constraints
- Standard library only; no new dependencies.
- `go.mod` is not changed.
