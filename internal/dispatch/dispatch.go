// Package dispatch implements "The Referee"'s routing core: it drains
// action.Queue and routes each PlayerAction to its registered Handler.
package dispatch

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/tympollack/dartup-ref/internal/action"
	"github.com/tympollack/dartup-ref/pkg/types"
)

// Handler satisfies a single ActionType.
type Handler func(ctx context.Context, hc HandlerContext) (result json.RawMessage, events []types.Event, err error)

// HandlerContext bundles action input and lazy loader access for handlers.
type HandlerContext struct {
	Action types.PlayerAction
	Loader SectorLoader
}

// SectorLoader abstracts lazy event-fold reads.
type SectorLoader interface {
	LoadFleet(ctx context.Context, fleetID string) (types.FleetSnapshot, error)
}

// EventAppender abstracts durable append-only event writes.
type EventAppender interface {
	Append(ctx context.Context, events ...types.Event) error
}

// Dispatcher owns the handler registry and worker pool draining an action.Queue.
type Dispatcher struct {
	mu       sync.RWMutex
	handlers map[types.ActionType]Handler

	queue    *action.Queue
	loader   SectorLoader
	appender EventAppender
	publish  func(playerID string, result json.RawMessage, err error)
}

// NewDispatcher wires a Dispatcher with explicit injected collaborators.
func NewDispatcher(
	q *action.Queue,
	loader SectorLoader,
	appender EventAppender,
	publish func(string, json.RawMessage, error),
) *Dispatcher {
	return &Dispatcher{
		handlers: make(map[types.ActionType]Handler),
		queue:    q,
		loader:   loader,
		appender: appender,
		publish:  publish,
	}
}

// Register binds a Handler to an ActionType.
func (d *Dispatcher) Register(at types.ActionType, h Handler) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.handlers[at] = h
}

// Run starts numWorkers goroutines draining the queue until ctx is cancelled or closed.
func (d *Dispatcher) Run(ctx context.Context, numWorkers int) {
	if numWorkers <= 0 {
		numWorkers = 1
	}
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d.workerLoop(ctx)
		}()
	}
	wg.Wait()
}

func (d *Dispatcher) workerLoop(ctx context.Context) {
	for {
		pa, err := d.queue.Dequeue(ctx)
		if err != nil {
			return
		}
		d.process(ctx, pa)
	}
}

func (d *Dispatcher) process(ctx context.Context, pa types.PlayerAction) {
	d.mu.RLock()
	handler, ok := d.handlers[pa.ActionType]
	d.mu.RUnlock()

	if !ok {
		err := fmt.Errorf("dispatch: no handler registered for action type %q", pa.ActionType)
		d.publish(pa.PlayerID, nil, err)
		return
	}

	result, events, err := handler(ctx, HandlerContext{Action: pa, Loader: d.loader})
	if err != nil {
		d.publish(pa.PlayerID, nil, fmt.Errorf("dispatch: handler error: %w", err))
		return
	}

	// Persist events BEFORE publishing success so clients never observe unpersisted state.
	if len(events) > 0 {
		if err := d.appender.Append(ctx, events...); err != nil {
			log.Printf(
				"dispatch: CRITICAL — failed to append %d event(s) for player=%s action=%s: %v",
				len(events),
				pa.PlayerID,
				pa.ActionType,
				err,
			)
			d.publish(pa.PlayerID, nil, fmt.Errorf("dispatch: failed to persist result: %w", err))
			return
		}
	}

	d.publish(pa.PlayerID, result, nil)
}
