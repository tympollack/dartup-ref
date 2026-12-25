package handlers

import (
	"context"
	"encoding/json"
	"math"
	"sync"
	"testing"
	"time"

	"github.com/tympollack/dartup-ref/internal/action"
	"github.com/tympollack/dartup-ref/internal/dispatch"
	"github.com/tympollack/dartup-ref/internal/store"
	"github.com/tympollack/dartup-ref/pkg/types"
)

func seedTestStore() *store.MockEventStore {
	s := store.NewMockEventStore()
	s.SeedFleet(types.FleetSnapshot{
		FleetID:   "fleet-alpha",
		OwnerID:   "player-1",
		SectorID:  "sector-7",
		UnitCount: 100,
		UnitPower: 1.0,
		TechMod:   1.0,
		AsOf:      time.Now().UTC(),
	})
	s.SeedFleet(types.FleetSnapshot{
		FleetID:   "fleet-beta",
		OwnerID:   "player-2",
		SectorID:  "sector-7",
		UnitCount: 60,
		UnitPower: 1.0,
		TechMod:   1.0,
		AsOf:      time.Now().UTC(),
	})
	return s
}

func TestHandleFleetMoveAndOwnership(t *testing.T) {
	s := seedTestStore()
	payload, _ := json.Marshal(FleetMovePayload{
		FleetID:  "fleet-alpha",
		DestX:    42,
		DestY:    -10,
		SectorID: "sector-7",
	})

	// Reject non-owner
	_, _, err := HandleFleetMove(context.Background(), dispatch.HandlerContext{
		Action: types.PlayerAction{PlayerID: "player-2", ActionType: types.ActionFleetMove, Payload: payload},
		Loader: s,
	})
	if err == nil {
		t.Fatal("expected ownership error for player-2")
	}

	// Accept owner
	res, events, err := HandleFleetMove(context.Background(), dispatch.HandlerContext{
		Action: types.PlayerAction{PlayerID: "player-1", ActionType: types.ActionFleetMove, Payload: payload},
		Loader: s,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) == 0 || len(events) != 1 || events[0].ActionType != types.ActionFleetMove {
		t.Fatalf("unexpected move result/events: len(res)=%d len(events)=%d", len(res), len(events))
	}
}

func TestHandleSpoolDrive(t *testing.T) {
	s := seedTestStore()
	payload, _ := json.Marshal(SpoolDrivePayload{
		FleetID:      "fleet-alpha",
		TargetSector: "sector-9",
		SectorID:     "sector-7",
	})

	_, events, err := HandleSpoolDrive(context.Background(), dispatch.HandlerContext{
		Action: types.PlayerAction{PlayerID: "player-1", ActionType: types.ActionSpoolDrive, Payload: payload},
		Loader: s,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 1 || events[0].ActionType != types.ActionSpoolDrive {
		t.Fatalf("unexpected spool events: %+v", events)
	}
}

func TestDispatcherAttackEndToEndLazyFold(t *testing.T) {
	s := seedTestStore()
	q := action.NewQueue(8)
	done := make(chan error, 1)
	var mu sync.Mutex
	var gotErr error

	d := dispatch.NewDispatcher(q, s, s, func(_ string, _ json.RawMessage, err error) {
		mu.Lock()
		gotErr = err
		mu.Unlock()
		done <- err
	})
	d.Register(types.ActionAttack, HandleAttack)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go d.Run(ctx, 2)

	payload, _ := json.Marshal(AttackPayload{
		AttackerFleetID: "fleet-alpha",
		DefenderFleetID: "fleet-beta",
		SectorID:        "sector-7",
	})
	if err := q.Enqueue(types.PlayerAction{
		PlayerID:   "player-1",
		ActionType: types.ActionAttack,
		Payload:    payload,
	}); err != nil {
		t.Fatalf("enqueue failed: %v", err)
	}

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for dispatched attack")
	}

	mu.Lock()
	if gotErr != nil {
		t.Fatalf("unexpected publish error: %v", gotErr)
	}
	mu.Unlock()

	alpha, err := s.LoadFleet(context.Background(), "fleet-alpha")
	if err != nil {
		t.Fatalf("LoadFleet alpha failed: %v", err)
	}
	beta, err := s.LoadFleet(context.Background(), "fleet-beta")
	if err != nil {
		t.Fatalf("LoadFleet beta failed: %v", err)
	}

	if math.Abs(alpha.UnitCount-80) > 1e-6 {
		t.Fatalf("expected fleet-alpha to fold to 80 units, got %.4f", alpha.UnitCount)
	}
	if beta.UnitCount != 0 {
		t.Fatalf("expected fleet-beta to fold to 0 units, got %.4f", beta.UnitCount)
	}

	cancel()
	q.Close()
}
