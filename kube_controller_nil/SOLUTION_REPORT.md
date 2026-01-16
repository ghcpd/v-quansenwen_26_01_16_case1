# Solution Report

## Why the Bug Happened

The controller crashed with a nil pointer dereference in `computeEndpoints()` when processing a service object with `Spec == nil`.

In `main.go`, the simulation puts a partially populated object into the store:
```go
st.Put(key, &api.Service{Metadata: svc.Metadata, Spec: nil})
```

When reconcile called `computeEndpoints(svc)`, the function attempted to access `svc.Spec.Selector` without first checking if `svc.Spec` was nil.

## What Was Changed

1. **controller.go** - Added defensive nil checks via `getSelectorSafely()` helper:
   - Returns nil if `svc == nil`
   - Returns nil if `svc.Spec == nil`
   - Returns the selector map only when safe to access
   - `computeEndpoints()` now returns nil for partial/invalid objects (safe no-op)

2. **controller_test.go** - Added regression tests:
   - `TestReconcileObjectMissing`: object not in store
   - `TestReconcileSpecNil`: object with nil Spec
   - `TestReconcileSelectorNil`: object with nil Selector
   - `TestReconcileDeleteCleansUpEndpoints`: delete flow cleans up endpoints

3. **README.md** - Added note about safe handling of partial objects.
