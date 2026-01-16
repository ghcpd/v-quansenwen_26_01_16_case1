# kube_controller_nil

This project is a minimal, runnable example of a controller-style loop that watches objects, enqueues keys, and reconciles desired state into an endpoints map.

## How it works

- A watch-like stream produces keys and events
- Keys are added to a work queue
- Worker goroutines call reconcile on each key
- Reconcile reads from a cache/store and updates desired endpoints
- Controller handles partial/incomplete objects safely (nil Spec, nil Selector, missing objects)

## Run

- Run tests: `go test ./...`
- Run the simulation: `go run ./cmd/controller`
