// Package store provides an in-memory event log satisfying both
// dispatch.SectorLoader and dispatch.EventAppender for local development and tests.
package store

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/tympollack/dartup-ref/pkg/types"
)

// MockEventStore is a thread-safe, in-memory stand-in for a durable event store.
type MockEventStore struct {
	mu         sync.RWMutex
	events     map[string][]types.Event
	seed       map[string]types.FleetSnapshot
	seqCounter uint64
}

// NewMockEventStore builds an empty in-memory event store.
func NewMockEventStore() *MockEventStore {
	return &MockEventStore{
		events: make(map[string][]types.Event),
		seed:   make(map[string]types.FleetSnapshot),
	}
}

// SeedFleet registers a fleet's baseline snapshot checkpoint.
func (s *MockEventStore) SeedFleet(snap types.FleetSnapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seed[snap.FleetID] = snap
}

// LoadFleet lazily folds every recorded event on top of the fleet's baseline seed.
func (s *MockEventStore) LoadFleet(_ context.Context, fleetID string) (types.FleetSnapshot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	snap, ok := s.seed[fleetID]
	if !ok {
		return types.FleetSnapshot{}, fmt.Errorf("store: no seed/checkpoint found for fleet %q", fleetID)
	}

	for _, ev := range s.events[fleetID] {
		switch ev.ActionType {
		case types.ActionAttack:
			var report struct {
				AttackerEndQty float64 `json:"attacker_end_qty"`
				DefenderEndQty float64 `json:"defender_end_qty"`
				AttackerID     string  `json:"attacker_id"`
				DefenderID     string  `json:"defender_id"`
			}
			if err := json.Unmarshal(ev.Result, &report); err != nil {
				continue
			}
			if ev.FleetID == fleetID {
				if snap.OwnerID == report.AttackerID {
					snap.UnitCount = report.AttackerEndQty
				} else {
					snap.UnitCount = report.DefenderEndQty
				}
			}
		}
		snap.LastEvent = ev.SeqNum
		snap.AsOf = ev.OccurredAt
	}

	return snap, nil
}

// Append assigns monotonic sequence numbers and appends events keyed by FleetID.
func (s *MockEventStore) Append(_ context.Context, events ...types.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range events {
		s.seqCounter++
		events[i].SeqNum = s.seqCounter
		if events[i].FleetID == "" {
			continue
		}
		s.events[events[i].FleetID] = append(s.events[events[i].FleetID], events[i])
	}
	return nil
}
