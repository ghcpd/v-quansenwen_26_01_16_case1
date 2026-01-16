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
		// Object no longer exists - clean up endpoints
		c.mu.Lock()
		delete(c.endpoints, key)
		c.mu.Unlock()
		return
	}

	// Validate service has required fields
	selector := getSelectorSafely(svc)
	if selector == nil {
		// Partial object (nil Spec or Selector) - treat as deletion/cleanup
		c.mu.Lock()
		delete(c.endpoints, key)
		c.mu.Unlock()
		return
	}

	endpoints := computeEndpoints(selector)
	c.mu.Lock()
	c.endpoints[key] = endpoints
	c.mu.Unlock()
}

// getSelectorSafely extracts selector from service, returning nil if Spec or Selector is nil
func getSelectorSafely(svc *api.Service) map[string]string {
	if svc == nil || svc.Spec == nil {
		return nil
	}
	return svc.Spec.Selector
}

func computeEndpoints(selector map[string]string) []string {
	endpoints := make([]string, 0, len(selector))
	for k, v := range selector {
		endpoints = append(endpoints, fmt.Sprintf("%s=%s", k, v))
	}
	return endpoints
}
