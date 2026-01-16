# Solution Report

## Bug Description

The controller crashed with a nil pointer dereference in `computeEndpoints()` when processing services with incomplete or partially-populated objects.

**Root Cause:**
- In `main.go`, a Service object with `Spec: nil` was enqueued after normal processing
- The `computeEndpoints()` function accessed `svc.Spec.Selector` without checking if `Spec` was nil
- This caused a panic: `invalid memory address or nil pointer dereference`

## Changes Made

### 1. Fixed `internal/controller/controller.go`

- Modified `reconcile()` to validate service completeness before computing endpoints
- Added `getSelectorSafely()` helper function to safely extract selector with nil checks
- Changed `computeEndpoints()` signature to accept `map[string]string` instead of `*api.Service`
- When Spec or Selector is nil, endpoints are cleaned up (treated as deletion)

**Behavior:**
- If `store.Get(key)` returns nil → clean up endpoints (object deleted)
- If `svc.Spec` is nil → clean up endpoints (partial object)
- If `svc.Spec.Selector` is nil → clean up endpoints (incomplete spec)
- If selector is empty map → create empty endpoints list (valid state)

### 2. Added Regression Tests in `tests/controller_test.go`

Added 4 new tests:
- `TestControllerNilObjectFromStore` - verifies cleanup when object is deleted from store
- `TestControllerNilSpec` - verifies cleanup when Spec is nil
- `TestControllerNilSelector` - verifies cleanup when Selector is nil
- `TestControllerEmptySelector` - verifies empty (non-nil) selector creates empty endpoints

### 3. Updated `README.md`

Added note that controller handles partial objects safely.

## Verification

All tests pass including new regression tests. The simulation in `main.go` no longer crashes.
