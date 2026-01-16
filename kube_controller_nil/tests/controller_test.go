package tests

import (
	"reflect"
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

func TestControllerMissingObjectRemovesEndpoints(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	svc := &api.Service{
		Metadata: api.Metadata{Name: "api", Namespace: "default"},
		Spec:     &api.ServiceSpec{Selector: map[string]string{"app": "api"}},
	}

	key := svc.Key()
	st.Put(key, svc)
	c.Enqueue(key)

	if !waitForEndpoints(c, key, []string{"app=api"}) {
		t.Fatalf("expected endpoints to be set before delete for key %q", key)
	}

	st.Delete(key)
	c.Enqueue(key)

	if !waitForEndpoints(c, key, nil) {
		t.Fatalf("expected endpoints to be removed after delete for key %q", key)
	}
}

func TestControllerNilSpecCleansEndpoints(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	svc := &api.Service{
		Metadata: api.Metadata{Name: "api", Namespace: "default"},
		Spec:     &api.ServiceSpec{Selector: map[string]string{"app": "api"}},
	}

	key := svc.Key()
	st.Put(key, svc)
	c.Enqueue(key)

	if !waitForEndpoints(c, key, []string{"app=api"}) {
		t.Fatalf("expected endpoints to be set before nil spec for key %q", key)
	}

	st.Put(key, &api.Service{Metadata: svc.Metadata, Spec: nil})
	c.Enqueue(key)

	if !waitForEndpoints(c, key, nil) {
		t.Fatalf("expected endpoints to be cleaned after nil spec for key %q", key)
	}
}

func TestControllerNilSelectorCleansEndpoints(t *testing.T) {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	defer close(stopCh)
	c.Run(1, stopCh)

	svc := &api.Service{
		Metadata: api.Metadata{Name: "api", Namespace: "default"},
		Spec:     &api.ServiceSpec{Selector: map[string]string{"app": "api"}},
	}

	key := svc.Key()
	st.Put(key, svc)
	c.Enqueue(key)

	if !waitForEndpoints(c, key, []string{"app=api"}) {
		t.Fatalf("expected endpoints to be set before nil selector for key %q", key)
	}

	st.Put(key, &api.Service{Metadata: svc.Metadata, Spec: &api.ServiceSpec{Selector: nil}})
	c.Enqueue(key)

	if !waitForEndpoints(c, key, nil) {
		t.Fatalf("expected endpoints to be cleaned after nil selector for key %q", key)
	}
}

func waitForEndpoints(c *controller.Controller, key string, want []string) bool {
	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) {
		if reflect.DeepEqual(c.GetEndpoints(key), want) {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}
