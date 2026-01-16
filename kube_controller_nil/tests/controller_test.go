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
