// Package types holds the wire-format and domain types shared across
// the Referee. Keeping these in their own package (rather than in
// "internal") allows extracting a client SDK without dragging server internals.
package types

import (
	"encoding/json"
	"time"
)

// ActionType is a string enum identifying what a player wants to do.
// Strings are used on the wire so event logs remain human-readable during replays.
type ActionType string

const (
	ActionFleetMove  ActionType = "ACTION_FLEET_MOVE"
	ActionSpoolDrive ActionType = "ACTION_SPOOL_DRIVE"
	ActionAttack     ActionType = "ACTION_ATTACK"
	ActionScanSector ActionType = "ACTION_SCAN_SECTOR"
)

// PlayerAction is the raw envelope every incoming WebSocket/HTTP message
// is unmarshalled into. Payload stays as json.RawMessage so each handler
// decodes its own concrete shape.
type PlayerAction struct {
	PlayerID   string          `json:"player_id"`
	ActionType ActionType      `json:"action_type"`
	Payload    json.RawMessage `json:"payload"`
	Timestamp  time.Time       `json:"timestamp"`

	// SubmittedAt is stamped server-side on receipt, independent of the
	// untrusted client-reported Timestamp.
	SubmittedAt time.Time `json:"-"`
}

// Event is appended to the event store once an action has been validated and resolved.
type Event struct {
	SectorID   string          `json:"sector_id"`
	FleetID    string          `json:"fleet_id,omitempty"`
	PlayerID   string          `json:"player_id"`
	ActionType ActionType      `json:"action_type"`
	Result     json.RawMessage `json:"result"`
	OccurredAt time.Time       `json:"occurred_at"`
	SeqNum     uint64          `json:"seq_num"`
}

// FleetSnapshot is a derived projection produced lazily by folding events.
type FleetSnapshot struct {
	FleetID   string    `json:"fleet_id"`
	OwnerID   string    `json:"owner_id"`
	SectorID  string    `json:"sector_id"`
	UnitCount float64   `json:"unit_count"`
	UnitPower float64   `json:"unit_power"`
	TechMod   float64   `json:"tech_mod"`
	LastEvent uint64    `json:"last_seq_num"`
	AsOf      time.Time `json:"as_of"`
}
