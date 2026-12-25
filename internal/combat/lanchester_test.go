package combat

import (
	"math"
	"testing"

	"github.com/tympollack/dartup-ref/pkg/types"
)

func TestCalculateCombatAttackerWins(t *testing.T) {
	attacker := types.FleetSnapshot{OwnerID: "p1", UnitCount: 100, UnitPower: 1.0, TechMod: 1.0}
	defender := types.FleetSnapshot{OwnerID: "p2", UnitCount: 60, UnitPower: 1.0, TechMod: 1.0}

	report, err := CalculateCombat(attacker, defender)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if report.Winner != "attacker" {
		t.Fatalf("expected attacker win, got %q", report.Winner)
	}
	// sqrt(100^2 - 60^2) = 80
	if math.Abs(report.AttackerEndQty-80) > 1e-6 {
		t.Fatalf("expected 80 survivors, got %.6f", report.AttackerEndQty)
	}
	if report.DefenderEndQty != 0 {
		t.Fatalf("expected 0 defenders, got %.6f", report.DefenderEndQty)
	}
}

func TestCalculateCombatDefenderWinsWithTechMod(t *testing.T) {
	attacker := types.FleetSnapshot{OwnerID: "p1", UnitCount: 50, UnitPower: 1.0, TechMod: 1.0}
	defender := types.FleetSnapshot{OwnerID: "p2", UnitCount: 50, UnitPower: 1.0, TechMod: 2.0}

	report, err := CalculateCombat(attacker, defender)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if report.Winner != "defender" {
		t.Fatalf("expected defender win, got %q", report.Winner)
	}
	expected := math.Sqrt((2*50*50 - 50*50) / 2.0)
	if math.Abs(report.DefenderEndQty-expected) > 1e-6 {
		t.Fatalf("expected %.6f survivors, got %.6f", expected, report.DefenderEndQty)
	}
}

func TestCalculateCombatMutualAnnihilation(t *testing.T) {
	a := types.FleetSnapshot{OwnerID: "p1", UnitCount: 100, UnitPower: 1.0, TechMod: 1.0}
	b := types.FleetSnapshot{OwnerID: "p2", UnitCount: 100, UnitPower: 1.0, TechMod: 1.0}

	report, err := CalculateCombat(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if report.Winner != "mutual_annihilation" {
		t.Fatalf("expected mutual_annihilation, got %q", report.Winner)
	}
	if report.AttackerEndQty != 0 || report.DefenderEndQty != 0 {
		t.Fatalf("expected 0 survivors on both sides, got %.2f / %.2f", report.AttackerEndQty, report.DefenderEndQty)
	}
}

func TestCalculateCombatRejectsInvalidInputs(t *testing.T) {
	valid := types.FleetSnapshot{OwnerID: "p1", UnitCount: 10, UnitPower: 1.0, TechMod: 1.0}
	zeroUnits := types.FleetSnapshot{OwnerID: "p2", UnitCount: 0, UnitPower: 1.0, TechMod: 1.0}
	zeroPower := types.FleetSnapshot{OwnerID: "p2", UnitCount: 10, UnitPower: 0, TechMod: 1.0}

	if _, err := CalculateCombat(valid, zeroUnits); err == nil {
		t.Fatal("expected error for zero unit count")
	}
	if _, err := CalculateCombat(valid, zeroPower); err == nil {
		t.Fatal("expected error for zero effective power")
	}
}
