package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tympollack/dartup-ref/internal/action"
	"github.com/tympollack/dartup-ref/internal/store"
	"github.com/tympollack/dartup-ref/pkg/types"
)

func TestHandleAPIHealthAndHealth(t *testing.T) {
	q := action.NewQueue(4)
	_ = q.Enqueue(types.PlayerAction{PlayerID: "p1", ActionType: types.ActionFleetMove})

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	HandleAPIHealth(q).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var payload HealthPayload
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid health JSON: %v", err)
	}
	if payload.AppID != "dartup-ref" || payload.Status != "ok" || payload.QueueDepth != 1 {
		t.Fatalf("unexpected health payload: %+v", payload)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec2 := httptest.NewRecorder()
	HandleHealth(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 from /health, got %d", rec2.Code)
	}
}

func TestHandleFleetQuery(t *testing.T) {
	s := store.NewMockEventStore()
	s.SeedFleet(types.FleetSnapshot{
		FleetID:   "fleet-1",
		OwnerID:   "player-1",
		SectorID:  "sector-1",
		UnitCount: 250,
		UnitPower: 1.0,
		TechMod:   1.0,
	})
	qh := NewQueryHandler(s)

	// Missing fleet_id -> 400
	recMissing := httptest.NewRecorder()
	qh.HandleFleetQuery(recMissing, httptest.NewRequest(http.MethodGet, "/fleet", nil))
	if recMissing.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recMissing.Code)
	}

	// Unknown fleet -> 404
	recNotFound := httptest.NewRecorder()
	qh.HandleFleetQuery(recNotFound, httptest.NewRequest(http.MethodGet, "/fleet?fleet_id=missing", nil))
	if recNotFound.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", recNotFound.Code)
	}

	// Seeded fleet -> 200
	recOK := httptest.NewRecorder()
	qh.HandleFleetQuery(recOK, httptest.NewRequest(http.MethodGet, "/fleet?fleet_id=fleet-1", nil))
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recOK.Code)
	}
	var snap types.FleetSnapshot
	if err := json.Unmarshal(recOK.Body.Bytes(), &snap); err != nil {
		t.Fatalf("invalid snapshot JSON: %v", err)
	}
	if snap.FleetID != "fleet-1" || snap.UnitCount != 250 {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}
}
