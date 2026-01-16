package queue

import "sync"

// Queue is a simple blocking work queue.
type Queue struct {
	ch     chan string
	closed chan struct{}
	once   sync.Once
}

// New creates a new queue.
func New(buffer int) *Queue {
	return &Queue{ch: make(chan string, buffer), closed: make(chan struct{})}
}

// Add enqueues a key.
func (q *Queue) Add(key string) {
	select {
	case q.ch <- key:
	case <-q.closed:
	}
}

// Get returns the next key and a boolean indicating if the queue is open.
func (q *Queue) Get() (string, bool) {
	select {
	case key := <-q.ch:
		return key, true
	case <-q.closed:
		return "", false
	}
}

// ShutDown closes the queue.
func (q *Queue) ShutDown() {
	q.once.Do(func() { close(q.closed) })
}
