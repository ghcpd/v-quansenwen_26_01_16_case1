package main

import (
	"fmt"
	"time"

	"kube_controller_nil/internal/api"
	"kube_controller_nil/internal/controller"
	"kube_controller_nil/internal/queue"
	"kube_controller_nil/internal/store"
)

func main() {
	st := store.New()
	q := queue.New(10)
	c := controller.New(st, q)

	stopCh := make(chan struct{})
	c.Run(1, stopCh)

	svc := &api.Service{
		Metadata: api.Metadata{
			Name:      "web",
			Namespace: "default",
			Labels: map[string]string{
				"team": "platform",
			},
		},
		Spec: &api.ServiceSpec{
			Selector: map[string]string{
				"app": "web",
			},
		},
	}

	key := svc.Key()
	st.Put(key, svc)
	c.Enqueue(key)

	time.Sleep(100 * time.Millisecond)
	fmt.Printf("endpoints for %s: %v\n", key, c.GetEndpoints(key))

	st.Put(key, &api.Service{Metadata: svc.Metadata, Spec: nil})
	c.Enqueue(key)

	time.Sleep(100 * time.Millisecond)
	fmt.Printf("endpoints after nil Spec for %s: %v\n", key, c.GetEndpoints(key))

	select {}
}
