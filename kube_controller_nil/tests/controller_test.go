package tests

import (
	"testing"
	"time"

	"kube_controller_nil/internal/api"
	"kube_controller_nil/internal/controller"
	"kube_controller_nil/internal/queue"
	"kube_controller_nil/internal/store"
)

func TestControllerHappyPath(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	svc := &api.Service{
		Metadata: api.Metadata{
			Name:      "api",
			Namespace: "default",
		},
		Spec: &api.ServiceSpec{
			Selector: map[string]string{
				"app": "api",
			},
		},
	}

	key := svc.Key()
	st.Put(key, svc)
	c.Enqueue(key)

	deadline := time.Now().Add(200 * time.Millisecond)
	for time.Now().Before(deadline) {
		endpoints := c.GetEndpoints(key)
		if len(endpoints) == 1 && endpoints[0] == "app=api" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}

	t.Fatalf("expected endpoints for key %q", key)
}

// TestReconcileObjectMissing verifies reconcile handles a missing object (nil from store)
// by cleaning up endpoints without panic.
func TestReconcileObjectMissing(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	// Enqueue a key that does not exist in the store
	key := "default/missing"
	c.Enqueue(key)

	time.Sleep(50 * time.Millisecond)

	// Should not panic, endpoints should be nil/empty
	endpoints := c.GetEndpoints(key)
	if endpoints != nil {
		t.Fatalf("expected nil endpoints for missing key, got %v", endpoints)
	}
}

// TestReconcileSpecNil verifies reconcile handles object.Spec == nil without panic.
func TestReconcileSpecNil(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	svc := &api.Service{
		Metadata: api.Metadata{
			Name:      "nilspec",
			Namespace: "default",
		},
		Spec: nil, // partial object with nil Spec
	}

	key := svc.Key()
	st.Put(key, svc)
	c.Enqueue(key)

	time.Sleep(50 * time.Millisecond)

	// Should not panic, endpoints should be nil (no selector)
	endpoints := c.GetEndpoints(key)
	if endpoints != nil {
		t.Fatalf("expected nil endpoints for nil Spec, got %v", endpoints)
	}
}

// TestReconcileSelectorNil verifies reconcile handles object.Spec.Selector == nil without panic.
func TestReconcileSelectorNil(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	svc := &api.Service{
		Metadata: api.Metadata{
			Name:      "nilselector",
			Namespace: "default",
		},
		Spec: &api.ServiceSpec{
			Selector: nil, // valid Spec but nil Selector
		},
	}

	key := svc.Key()
	st.Put(key, svc)
	c.Enqueue(key)

	time.Sleep(50 * time.Millisecond)

	// Should not panic, endpoints should be nil (no selector entries)
	endpoints := c.GetEndpoints(key)
	if endpoints != nil {
		t.Fatalf("expected nil endpoints for nil Selector, got %v", endpoints)
	}
}

// TestReconcileDeleteCleansUpEndpoints verifies that when an object is deleted,
// endpoints are properly cleaned up.
func TestReconcileDeleteCleansUpEndpoints(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	svc := &api.Service{
		Metadata: api.Metadata{
			Name:      "tobedeleted",
			Namespace: "default",
		},
		Spec: &api.ServiceSpec{
			Selector: map[string]string{"app": "test"},
		},
	}

	key := svc.Key()
	st.Put(key, svc)
	c.Enqueue(key)

	// Wait for endpoints to be created
	deadline := time.Now().Add(200 * time.Millisecond)
	for time.Now().Before(deadline) {
		if c.GetEndpoints(key) != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Delete from store and re-enqueue
	st.Delete(key)
	c.Enqueue(key)

	time.Sleep(50 * time.Millisecond)

	// Endpoints should be cleaned up
	endpoints := c.GetEndpoints(key)
	if endpoints != nil {
		t.Fatalf("expected nil endpoints after delete, got %v", endpoints)
	}
}
