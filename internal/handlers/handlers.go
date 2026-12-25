// Package handlers contains concrete ActionType handlers.
package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/tympollack/dartup-ref/internal/combat"
	"github.com/tympollack/dartup-ref/internal/dispatch"
	"github.com/tympollack/dartup-ref/pkg/types"
)

// FleetMovePayload is the payload for ACTION_FLEET_MOVE.
type FleetMovePayload struct {
	FleetID  string `json:"fleet_id"`
	DestX    int    `json:"dest_x"`
	DestY    int    `json:"dest_y"`
	SectorID string `json:"sector_id"`
}

// HandleFleetMove validates ownership and records a lazy move order event.
func HandleFleetMove(ctx context.Context, hc dispatch.HandlerContext) (json.RawMessage, []types.Event, error) {
	var p FleetMovePayload
	if err := json.Unmarshal(hc.Action.Payload, &p); err != nil {
		return nil, nil, fmt.Errorf("handlers: invalid FleetMove payload: %w", err)
	}

	fleet, err := hc.Loader.LoadFleet(ctx, p.FleetID)
	if err != nil {
		return nil, nil, fmt.Errorf("handlers: could not load fleet %q: %w", p.FleetID, err)
	}
	if fleet.OwnerID != hc.Action.PlayerID {
		return nil, nil, fmt.Errorf("handlers: player %s does not own fleet %s", hc.Action.PlayerID, p.FleetID)
	}

	now := time.Now().UTC()
	result := map[string]any{
		"fleet_id":    p.FleetID,
		"order":       "move",
		"destination": map[string]int{"x": p.DestX, "y": p.DestY},
		"departed_at": now,
	}
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return nil, nil, fmt.Errorf("handlers: failed to marshal move result: %w", err)
	}

	ev := types.Event{
		SectorID:   p.SectorID,
		FleetID:    p.FleetID,
		PlayerID:   hc.Action.PlayerID,
		ActionType: types.ActionFleetMove,
		Result:     resultJSON,
		OccurredAt: now,
	}

	return resultJSON, []types.Event{ev}, nil
}

// SpoolDrivePayload is the payload for ACTION_SPOOL_DRIVE.
type SpoolDrivePayload struct {
	FleetID      string `json:"fleet_id"`
	TargetSector string `json:"target_sector"`
	SectorID     string `json:"sector_id"`
}

// HandleSpoolDrive validates ownership and records an inter-sector spool jump event.
func HandleSpoolDrive(ctx context.Context, hc dispatch.HandlerContext) (json.RawMessage, []types.Event, error) {
	var p SpoolDrivePayload
	if err := json.Unmarshal(hc.Action.Payload, &p); err != nil {
		return nil, nil, fmt.Errorf("handlers: invalid SpoolDrive payload: %w", err)
	}

	fleet, err := hc.Loader.LoadFleet(ctx, p.FleetID)
	if err != nil {
		return nil, nil, fmt.Errorf("handlers: could not load fleet %q: %w", p.FleetID, err)
	}
	if fleet.OwnerID != hc.Action.PlayerID {
		return nil, nil, fmt.Errorf("handlers: player %s does not own fleet %s", hc.Action.PlayerID, p.FleetID)
	}

	now := time.Now().UTC()
	result := map[string]any{
		"fleet_id":      p.FleetID,
		"order":         "spool_jump",
		"target_sector": p.TargetSector,
		"jumped_at":     now,
	}
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return nil, nil, fmt.Errorf("handlers: failed to marshal spool result: %w", err)
	}

	ev := types.Event{
		SectorID:   p.SectorID,
		FleetID:    p.FleetID,
		PlayerID:   hc.Action.PlayerID,
		ActionType: types.ActionSpoolDrive,
		Result:     resultJSON,
		OccurredAt: now,
	}

	return resultJSON, []types.Event{ev}, nil
}

// AttackPayload identifies attacker and defender fleets for Lanchester combat.
type AttackPayload struct {
	AttackerFleetID string `json:"attacker_fleet_id"`
	DefenderFleetID string `json:"defender_fleet_id"`
	SectorID        string `json:"sector_id"`
}

// HandleAttack resolves combat in O(1) and emits events for both fleets.
func HandleAttack(ctx context.Context, hc dispatch.HandlerContext) (json.RawMessage, []types.Event, error) {
	var p AttackPayload
	if err := json.Unmarshal(hc.Action.Payload, &p); err != nil {
		return nil, nil, fmt.Errorf("handlers: invalid Attack payload: %w", err)
	}

	attacker, err := hc.Loader.LoadFleet(ctx, p.AttackerFleetID)
	if err != nil {
		return nil, nil, fmt.Errorf("handlers: could not load attacker fleet %q: %w", p.AttackerFleetID, err)
	}
	if attacker.OwnerID != hc.Action.PlayerID {
		return nil, nil, fmt.Errorf(
			"handlers: player %s does not own attacking fleet %s",
			hc.Action.PlayerID,
			p.AttackerFleetID,
		)
	}

	defender, err := hc.Loader.LoadFleet(ctx, p.DefenderFleetID)
	if err != nil {
		return nil, nil, fmt.Errorf("handlers: could not load defender fleet %q: %w", p.DefenderFleetID, err)
	}

	report, err := combat.CalculateCombat(attacker, defender)
	if err != nil {
		return nil, nil, fmt.Errorf("handlers: combat resolution failed: %w", err)
	}

	resultJSON, err := json.Marshal(report)
	if err != nil {
		return nil, nil, fmt.Errorf("handlers: failed to marshal battle report: %w", err)
	}

	attackerEvent := types.Event{
		SectorID:   p.SectorID,
		FleetID:    p.AttackerFleetID,
		PlayerID:   hc.Action.PlayerID,
		ActionType: types.ActionAttack,
		Result:     resultJSON,
		OccurredAt: report.ResolvedAt,
	}
	defenderEvent := types.Event{
		SectorID:   p.SectorID,
		FleetID:    p.DefenderFleetID,
		PlayerID:   defender.OwnerID,
		ActionType: types.ActionAttack,
		Result:     resultJSON,
		OccurredAt: report.ResolvedAt,
	}

	return resultJSON, []types.Event{attackerEvent, defenderEvent}, nil
}
