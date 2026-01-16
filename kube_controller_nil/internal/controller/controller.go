package controller

import (
	"fmt"
	"sync"

	"kube_controller_nil/internal/api"
	"kube_controller_nil/internal/queue"
	"kube_controller_nil/internal/store"
)

// Controller simulates a watch/queue/reconcile loop.
type Controller struct {
	store     *store.Store
	queue     *queue.Queue
	endpoints map[string][]string
	mu        sync.RWMutex
}

// New creates a new controller.
func New(s *store.Store, q *queue.Queue) *Controller {
	return &Controller{
		store:     s,
		queue:     q,
		endpoints: make(map[string][]string),
	}
}

// Run starts worker goroutines until stopCh is closed.
func (c *Controller) Run(workers int, stopCh <-chan struct{}) {
	for i := 0; i < workers; i++ {
		go c.worker(stopCh)
	}
}

// Enqueue adds a key to the queue.
func (c *Controller) Enqueue(key string) {
	c.queue.Add(key)
}

// GetEndpoints returns a copy of endpoints for a key.
func (c *Controller) GetEndpoints(key string) []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	list := c.endpoints[key]
	if list == nil {
		return nil
	}
	out := make([]string, len(list))
	copy(out, list)
	return out
}

func (c *Controller) worker(stopCh <-chan struct{}) {
	for {
		select {
		case <-stopCh:
			return
		default:
			key, ok := c.queue.Get()
			if !ok {
				return
			}
			c.reconcile(key)
		}
	}
}

func (c *Controller) reconcile(key string) {
	svc := c.store.Get(key)
	if svc == nil {
		c.mu.Lock()
		delete(c.endpoints, key)
		c.mu.Unlock()
		return
	}

	endpoints := computeEndpoints(svc)
	c.mu.Lock()
	c.endpoints[key] = endpoints
	c.mu.Unlock()
}

func computeEndpoints(svc *api.Service) []string {
	selector := getSelectorSafely(svc)
	if selector == nil {
		return nil
	}
	endpoints := make([]string, 0, len(selector))
	for k, v := range selector {
		endpoints = append(endpoints, fmt.Sprintf("%s=%s", k, v))
	}
	return endpoints
}

// getSelectorSafely returns the selector map if svc, svc.Spec, and svc.Spec.Selector are non-nil.
func getSelectorSafely(svc *api.Service) map[string]string {
	if svc == nil {
		return nil
	}
	if svc.Spec == nil {
		return nil
	}
	return svc.Spec.Selector
}
