## KNOWN_ISSUE

To reproduce the issue, run:

- `go run ./cmd/controller`

The simulation seeds a normal object, processes a few events, and then emits a follow-up event that causes an unexpected termination during reconcile.