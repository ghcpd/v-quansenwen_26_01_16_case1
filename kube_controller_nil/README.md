# kube_controller_nil

This project is a minimal, runnable example of a controller-style loop that watches objects, enqueues keys, and reconciles desired state into an endpoints map.

## How it works

- A watch-like stream produces keys and events
- Keys are added to a work queue
- Worker goroutines call reconcile on each key
- Reconcile reads from a cache/store and updates desired endpoints
- Reconcile is defensive: missing objects or partially populated fields (`Spec`, `Selector`, `Labels`) are handled safely (cleanup or empty endpoints, no panics)

## Run

- Run tests: `go test ./...`
- Run the simulation: `go run ./cmd/controller`
