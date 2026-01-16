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

func waitForCondition(deadline time.Time, check func() bool) bool {
	for time.Now().Before(deadline) {
		if check() {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return check()
}

func TestControllerMissingObjectCleansEndpoints(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	// Seed with a valid service and reconcile once.
	svc := &api.Service{
		Metadata: api.Metadata{Name: "api", Namespace: "default"},
		Spec:     &api.ServiceSpec{Selector: map[string]string{"app": "api"}},
	}
	key := svc.Key()
	st.Put(key, svc)
	c.Enqueue(key)
	if ok := waitForCondition(time.Now().Add(200*time.Millisecond), func() bool {
		eps := c.GetEndpoints(key)
		return len(eps) == 1 && eps[0] == "app=api"
	}); !ok {
		t.Fatalf("expected endpoints populated for %q", key)
	}

	// Simulate delete/tombstone: remove from store, enqueue again, expect cleanup.
	st.Delete(key)
	c.Enqueue(key)

	if ok := waitForCondition(time.Now().Add(200*time.Millisecond), func() bool {
		return c.GetEndpoints(key) == nil
	}); !ok {
		t.Fatalf("expected endpoints cleaned up for missing key %q", key)
	}
}

func TestControllerNilSpecClearsEndpoints(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	// Seed endpoints first to verify they get cleared.
	svc := &api.Service{
		Metadata: api.Metadata{Name: "web", Namespace: "default"},
		Spec:     &api.ServiceSpec{Selector: map[string]string{"app": "web"}},
	}
	key := svc.Key()
	st.Put(key, svc)
	c.Enqueue(key)
	if ok := waitForCondition(time.Now().Add(200*time.Millisecond), func() bool {
		eps := c.GetEndpoints(key)
		return len(eps) == 1 && eps[0] == "app=web"
	}); !ok {
		t.Fatalf("expected endpoints populated for %q", key)
	}

	// Now simulate a partial object with nil Spec.
	st.Put(key, &api.Service{Metadata: svc.Metadata, Spec: nil})
	c.Enqueue(key)

	if ok := waitForCondition(time.Now().Add(200*time.Millisecond), func() bool {
		return c.GetEndpoints(key) == nil
	}); !ok {
		t.Fatalf("expected endpoints cleared for nil Spec on key %q", key)
	}
}

func TestControllerNilSelectorProducesEmptyEndpoints(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	svc := &api.Service{
		Metadata: api.Metadata{Name: "noop", Namespace: "default"},
		Spec:     &api.ServiceSpec{Selector: nil}, // explicit nil selector
	}
	key := svc.Key()
	st.Put(key, svc)
	c.Enqueue(key)

	if ok := waitForCondition(time.Now().Add(200*time.Millisecond), func() bool {
		eps := c.GetEndpoints(key)
		return eps != nil && len(eps) == 0
	}); !ok {
		t.Fatalf("expected empty endpoints (not panic) for nil selector on %q", key)
	}
}

func TestControllerNilServicePointerInStoreDoesNotPanic(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	key := "default/nilsvc"
	st.Put(key, nil)
	c.Enqueue(key)

	if ok := waitForCondition(time.Now().Add(200*time.Millisecond), func() bool {
		return c.GetEndpoints(key) == nil
	}); !ok {
		t.Fatalf("expected no endpoints for nil service pointer %q", key)
	}
}

func TestControllerNilLabelsDoesNotPanic(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	svc := &api.Service{
		Metadata: api.Metadata{Name: "labelless", Namespace: "default", Labels: nil},
		Spec:     &api.ServiceSpec{Selector: map[string]string{"app": "labelless"}},
	}
	key := svc.Key()
	st.Put(key, svc)
	c.Enqueue(key)

	if ok := waitForCondition(time.Now().Add(200*time.Millisecond), func() bool {
		eps := c.GetEndpoints(key)
		return len(eps) == 1 && eps[0] == "app=labelless"
	}); !ok {
		t.Fatalf("expected endpoints for labelless service %q", key)
	}
}
