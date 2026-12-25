// Package server holds plain HTTP (non-WebSocket) routes: standardized health
// checks and read-only lazy fleet queries.
package server

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/tympollack/dartup-ref/internal/action"
	"github.com/tympollack/dartup-ref/internal/dispatch"
)

// QueryHandler exposes read-only endpoints backed by a SectorLoader.
type QueryHandler struct {
	loader dispatch.SectorLoader
}

// NewQueryHandler creates a QueryHandler backed by loader.
func NewQueryHandler(loader dispatch.SectorLoader) *QueryHandler {
	return &QueryHandler{loader: loader}
}

// HandleFleetQuery handles GET /fleet?fleet_id=...
func (q *QueryHandler) HandleFleetQuery(w http.ResponseWriter, r *http.Request) {
	fleetID := r.URL.Query().Get("fleet_id")
	if fleetID == "" {
		http.Error(w, "missing fleet_id", http.StatusBadRequest)
		return
	}

	snap, err := q.loader.LoadFleet(r.Context(), fleetID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(snap)
}

// HealthPayload matches the standardized SunShade /api/health contract.
type HealthPayload struct {
	AppID       string `json:"appId"`
	DisplayName string `json:"displayName"`
	Status      string `json:"status"`
	Timestamp   string `json:"timestamp"`
	QueueDepth  int    `json:"queueDepth"`
}

// HandleAPIHealth returns a handler reporting standardized SunShade health JSON.
func HandleAPIHealth(queue *action.Queue) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		depth := 0
		if queue != nil {
			_, _, depth = queue.Stats()
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(HealthPayload{
			AppID:       "dartup-ref",
			DisplayName: "Dart Up! Referee",
			Status:      "ok",
			Timestamp:   time.Now().UTC().Format(time.RFC3339),
			QueueDepth:  depth,
		})
	}
}

// HandleHealth is a lightweight liveness probe.
func HandleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
