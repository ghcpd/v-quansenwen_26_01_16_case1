# SOLUTION_REPORT

## What went wrong
- `reconcile` called `computeEndpoints` which dereferenced `svc.Spec.Selector` without nil checks.
- When the cache/store held a partially populated `Service` (`Spec` nil) or a nil service pointer, `computeEndpoints` panicked (nil pointer dereference).
- Nil selectors and nil label maps were not explicitly handled, risking crashes in realistic watch/tombstone edge cases.

## What changed
- Added `computeEndpointsSafe` to defensively guard `svc`, `Spec`, and `Selector`; returns cleanup vs empty endpoints and logs nil-spec cases.
- `reconcile` now uses the safe helper and deletes endpoints on missing/nil service or nil `Spec`; empty selector yields an empty endpoints slice (no panic).
- Added regression tests covering: missing object (`store.Get` nil), nil `Spec`, nil `Selector`, and nil service pointers in the store.
- README updated to note safe handling of partial objects.
