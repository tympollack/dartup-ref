// Package combat implements instant O(1) battle resolution using
// Lanchester's Square Law:
//
//	a * A0^2 - d * D0^2 = a * A_final^2 - d * D_final^2
package combat

import (
	"fmt"
	"math"
	"time"

	"github.com/tympollack/dartup-ref/pkg/types"
)

// BattleReport is the JSON result returned to clients and persisted as an Event result.
type BattleReport struct {
	AttackerID                string    `json:"attacker_id"`
	DefenderID                string    `json:"defender_id"`
	AttackerStartQty          float64   `json:"attacker_start_qty"`
	DefenderStartQty          float64   `json:"defender_start_qty"`
	AttackerEndQty            float64   `json:"attacker_end_qty"`
	DefenderEndQty            float64   `json:"defender_end_qty"`
	Winner                    string    `json:"winner"` // "attacker" | "defender" | "mutual_annihilation"
	AttackerLossPct           float64   `json:"attacker_loss_pct"`
	DefenderLossPct           float64   `json:"defender_loss_pct"`
	ResolvedAt                time.Time `json:"resolved_at"`
	AttackerEffectiveStrength float64   `json:"attacker_effective_strength"`
	DefenderEffectiveStrength float64   `json:"defender_effective_strength"`
}

func effectivePower(unitPower, techMod float64) float64 {
	return unitPower * techMod
}

// CalculateCombat resolves a swarm battle instantly using Lanchester's Square Law.
func CalculateCombat(attacker, defender types.FleetSnapshot) (BattleReport, error) {
	if attacker.UnitCount <= 0 || defender.UnitCount <= 0 {
		return BattleReport{}, fmt.Errorf(
			"combat: both fleets must have a positive unit count (attacker=%.0f, defender=%.0f)",
			attacker.UnitCount,
			defender.UnitCount,
		)
	}

	aPower := effectivePower(attacker.UnitPower, attacker.TechMod)
	dPower := effectivePower(defender.UnitPower, defender.TechMod)
	if aPower <= 0 || dPower <= 0 {
		return BattleReport{}, fmt.Errorf(
			"combat: both fleets must have positive effective power (attacker=%.4f, defender=%.4f)",
			aPower,
			dPower,
		)
	}

	aStrength := aPower * attacker.UnitCount * attacker.UnitCount
	dStrength := dPower * defender.UnitCount * defender.UnitCount

	report := BattleReport{
		AttackerID:                attacker.OwnerID,
		DefenderID:                defender.OwnerID,
		AttackerStartQty:          attacker.UnitCount,
		DefenderStartQty:          defender.UnitCount,
		ResolvedAt:                time.Now().UTC(),
		AttackerEffectiveStrength: aStrength,
		DefenderEffectiveStrength: dStrength,
	}

	const epsilon = 1e-9
	switch {
	case math.Abs(aStrength-dStrength) < epsilon:
		report.Winner = "mutual_annihilation"
		report.AttackerEndQty = 0
		report.DefenderEndQty = 0

	case aStrength > dStrength:
		report.Winner = "attacker"
		remainingStrength := aStrength - dStrength
		report.AttackerEndQty = math.Sqrt(remainingStrength / aPower)
		report.DefenderEndQty = 0

	default:
		report.Winner = "defender"
		remainingStrength := dStrength - aStrength
		report.DefenderEndQty = math.Sqrt(remainingStrength / dPower)
		report.AttackerEndQty = 0
	}

	report.AttackerLossPct = lossPercent(report.AttackerStartQty, report.AttackerEndQty)
	report.DefenderLossPct = lossPercent(report.DefenderStartQty, report.DefenderEndQty)

	return report, nil
}

func lossPercent(start, end float64) float64 {
	if start <= 0 {
		return 0
	}
	return math.Round((1-(end/start))*10000) / 100
}
