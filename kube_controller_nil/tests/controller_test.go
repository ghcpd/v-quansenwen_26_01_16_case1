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

// TestControllerNilObjectFromStore verifies reconcile handles missing objects (nil from store.Get)
func TestControllerNilObjectFromStore(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	key := "default/missing"

	// First create endpoints for the key
	svc := &api.Service{
		Metadata: api.Metadata{Name: "missing", Namespace: "default"},
		Spec:     &api.ServiceSpec{Selector: map[string]string{"app": "test"}},
	}
	st.Put(key, svc)
	c.Enqueue(key)
	time.Sleep(50 * time.Millisecond)

	// Now delete from store and reconcile - should clean up endpoints
	st.Delete(key)
	c.Enqueue(key)
	time.Sleep(50 * time.Millisecond)

	endpoints := c.GetEndpoints(key)
	if endpoints != nil {
		t.Errorf("expected nil endpoints after object deletion, got %v", endpoints)
	}
}

// TestControllerNilSpec verifies reconcile handles objects with nil Spec
func TestControllerNilSpec(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	key := "default/partial-spec"

	// First create valid service
	svc := &api.Service{
		Metadata: api.Metadata{Name: "partial-spec", Namespace: "default"},
		Spec:     &api.ServiceSpec{Selector: map[string]string{"app": "test"}},
	}
	st.Put(key, svc)
	c.Enqueue(key)
	time.Sleep(50 * time.Millisecond)

	// Update to nil Spec - should clean up endpoints
	partialSvc := &api.Service{
		Metadata: api.Metadata{Name: "partial-spec", Namespace: "default"},
		Spec:     nil,
	}
	st.Put(key, partialSvc)
	c.Enqueue(key)
	time.Sleep(50 * time.Millisecond)

	endpoints := c.GetEndpoints(key)
	if endpoints != nil {
		t.Errorf("expected nil endpoints for nil Spec, got %v", endpoints)
	}
}

// TestControllerNilSelector verifies reconcile handles objects with nil Selector
func TestControllerNilSelector(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	key := "default/no-selector"

	// Service with nil Selector
	svc := &api.Service{
		Metadata: api.Metadata{Name: "no-selector", Namespace: "default"},
		Spec:     &api.ServiceSpec{Selector: nil},
	}
	st.Put(key, svc)
	c.Enqueue(key)
	time.Sleep(50 * time.Millisecond)

	endpoints := c.GetEndpoints(key)
	if endpoints != nil {
		t.Errorf("expected nil endpoints for nil Selector, got %v", endpoints)
	}
}

// TestControllerEmptySelector verifies reconcile handles objects with empty (but not nil) Selector
func TestControllerEmptySelector(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	key := "default/empty-selector"

	// Service with empty Selector map
	svc := &api.Service{
		Metadata: api.Metadata{Name: "empty-selector", Namespace: "default"},
		Spec:     &api.ServiceSpec{Selector: map[string]string{}},
	}
	st.Put(key, svc)
	c.Enqueue(key)
	time.Sleep(50 * time.Millisecond)

	endpoints := c.GetEndpoints(key)
	if endpoints == nil {
		t.Error("expected non-nil endpoints for empty selector")
	}
	if len(endpoints) != 0 {
		t.Errorf("expected 0 endpoints for empty selector, got %v", endpoints)
	}
}

