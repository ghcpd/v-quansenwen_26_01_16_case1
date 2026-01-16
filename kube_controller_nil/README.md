# kube_controller_nil

This project is a minimal, runnable example of a controller-style loop that watches objects, enqueues keys, and reconciles desired state into an endpoints map. Reconcile defensively handles partially populated objects (nil store entries, nil specs/selectors) without panicking.

## How it works

- A watch-like stream produces keys and events
- Keys are added to a work queue
- Worker goroutines call reconcile on each key
- Reconcile reads from a cache/store and updates desired endpoints

## Run

- Run tests: `go test ./...`
- Run the simulation: `go run ./cmd/controller`
