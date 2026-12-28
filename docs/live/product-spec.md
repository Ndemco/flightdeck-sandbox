# To-do List Maintenance — Product Specification

## Summary
The sandbox `todo` package is a small in-memory to-do list. People who use it can add items and mark them done, but cannot take an item off the list, and cannot ask which items are still open. This initiative adds both.

## Problem and Goals
- A mistaken or obsolete item stays on the list forever, because nothing removes it.
- Callers who want only open items, or only finished items, have to filter the whole list themselves.
- Goals: a caller can remove an item, and a caller can get the open items or the finished items directly.

## Users and Scenarios
- A developer using the `todo` package removes an item they added by mistake.
- A developer using the package shows only the items still to be done.
- A developer using the package reviews what has been finished.

## Functional Requirements
- Removing an item by ID takes it off the list; the remaining items keep their order and their IDs.
- Removing an ID that is not on the list reports the same "not found" error that completing an unknown ID reports.
- A caller can get the items that are not done, in the order they were added.
- A caller can get the items that are done, in the order they were added.
- Existing behavior (adding, completing, listing all items) does not change.

## Non-Goals
- Persistence, concurrency safety, or editing an item's title.
- Reusing the ID of a removed item for a new one.

## Open Questions
None.
