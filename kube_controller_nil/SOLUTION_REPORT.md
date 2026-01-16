# Solution Report

## What was wrong
- The controller assumed `Service.Spec` and `Service.Spec.Selector` were always non-nil. Partial objects from the store caused nil pointer dereferences in `computeEndpoints` during reconcile.

## Fixes made
- Added defensive checks in reconcile/`computeEndpoints` to tolerate nil services, specs, or selectors and clean up endpoints instead of panicking.
- Added regression tests covering missing objects, nil specs, and nil selectors to ensure reconcile remains safe.
- Documented that reconcile now handles partially populated objects without panicking.
