package controller

import (
	"fmt"
	"log"
	"sort"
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

	endpoints, ok, err := computeEndpointsSafe(svc)
	if err != nil {
		log.Printf("reconcile: key=%q: %v", key, err)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if !ok {
		delete(c.endpoints, key)
		return
	}
	c.endpoints[key] = endpoints
}

// computeEndpointsSafe builds endpoint strings defensively.
// Returns ok=false to signal cleanup/delete.
func computeEndpointsSafe(svc *api.Service) ([]string, bool, error) {
	if svc == nil {
		return nil, false, nil
	}

	spec := svc.Spec
	if spec == nil {
		return nil, false, fmt.Errorf("spec is nil")
	}

	selector := spec.Selector
	if selector == nil {
		// A nil selector is a valid state (no endpoints).
		return []string{}, true, nil
	}

	endpoints := make([]string, 0, len(selector))
	for k, v := range selector {
		endpoints = append(endpoints, fmt.Sprintf("%s=%s", k, v))
	}

	// Ensure deterministic ordering for tests/logging.
	sort.Strings(endpoints)
	return endpoints, true, nil
}
