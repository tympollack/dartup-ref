// Package action contains the bounded ingestion queue that sits between
// the transport layer (HTTP/WebSocket) and the Dispatcher.
package action

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/tympollack/dartup-ref/pkg/types"
)

var (
	ErrQueueFull   = errors.New("action queue: buffer full, action rejected")
	ErrQueueClosed = errors.New("action queue: queue is closed")
)

// Queue is a bounded, thread-safe buffer of incoming PlayerActions.
type Queue struct {
	ch     chan types.PlayerAction
	mu     sync.RWMutex
	closed bool

	enqueued atomic.Uint64
	dropped  atomic.Uint64
}

// NewQueue builds a Queue with the given buffer capacity.
func NewQueue(capacity int) *Queue {
	if capacity <= 0 {
		capacity = 1
	}
	return &Queue{
		ch: make(chan types.PlayerAction, capacity),
	}
}

// Enqueue is called by transport handlers (HTTP POST, WS read loop).
// It is non-blocking: if the buffer is full the action is rejected immediately.
func (q *Queue) Enqueue(pa types.PlayerAction) error {
	q.mu.RLock()
	defer q.mu.RUnlock()

	if q.closed {
		return ErrQueueClosed
	}

	select {
	case q.ch <- pa:
		q.enqueued.Add(1)
		return nil
	default:
		q.dropped.Add(1)
		return fmt.Errorf("%w (player=%s, action=%s)", ErrQueueFull, pa.PlayerID, pa.ActionType)
	}
}

// Dequeue blocks until an action is available or ctx is cancelled.
func (q *Queue) Dequeue(ctx context.Context) (types.PlayerAction, error) {
	select {
	case pa, ok := <-q.ch:
		if !ok {
			return types.PlayerAction{}, ErrQueueClosed
		}
		return pa, nil
	case <-ctx.Done():
		return types.PlayerAction{}, ctx.Err()
	}
}

// Close stops new enqueues. Safe to call multiple times.
func (q *Queue) Close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	if !q.closed {
		q.closed = true
		close(q.ch)
	}
}

// Stats returns a race-free snapshot for health and metrics endpoints.
func (q *Queue) Stats() (enqueued, dropped uint64, depth int) {
	return q.enqueued.Load(), q.dropped.Load(), len(q.ch)
}
