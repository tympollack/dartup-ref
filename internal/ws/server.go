// Package ws manages WebSocket connections and pushes dispatcher results back to clients.
package ws

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/tympollack/dartup-ref/internal/action"
	"github.com/tympollack/dartup-ref/pkg/types"
)

// OutboundMessage is the JSON envelope pushed back to clients.
type OutboundMessage struct {
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  string          `json:"error,omitempty"`
}

// Hub tracks active WebSocket connections keyed by PlayerID.
type Hub struct {
	mu    sync.RWMutex
	conns map[string]*websocket.Conn
}

// NewHub creates an empty connection registry.
func NewHub() *Hub {
	return &Hub{conns: make(map[string]*websocket.Conn)}
}

// Register associates a playerID with an active connection.
func (h *Hub) Register(playerID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.conns[playerID] = conn
}

// Unregister removes a player's connection.
func (h *Hub) Unregister(playerID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.conns, playerID)
}

// Publish routes an action result or error to the player's active WebSocket.
func (h *Hub) Publish(playerID string, result json.RawMessage, err error) {
	h.mu.RLock()
	conn, ok := h.conns[playerID]
	h.mu.RUnlock()

	if !ok {
		log.Printf("ws: no active connection for player %s, dropping push", playerID)
		return
	}

	out := OutboundMessage{OK: err == nil, Result: result}
	if err != nil {
		out.Error = err.Error()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if writeErr := wsjson.Write(ctx, conn, out); writeErr != nil {
		log.Printf("ws: failed to write to player %s: %v", playerID, writeErr)
	}
}

// Server wraps HTTP WebSocket upgrades and enqueues incoming PlayerActions.
type Server struct {
	hub   *Hub
	queue *action.Queue
}

// NewServer creates a WS transport server wired to hub and queue.
func NewServer(hub *Hub, queue *action.Queue) *Server {
	return &Server{hub: hub, queue: queue}
}

// HandleWS handles GET /ws?player_id=...
func (s *Server) HandleWS(w http.ResponseWriter, r *http.Request) {
	playerID := r.URL.Query().Get("player_id")
	if playerID == "" {
		http.Error(w, "missing player_id", http.StatusBadRequest)
		return
	}

	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		log.Printf("ws: accept failed for player %s: %v", playerID, err)
		return
	}
	defer conn.CloseNow()

	s.hub.Register(playerID, conn)
	defer s.hub.Unregister(playerID)

	ctx := r.Context()
	for {
		var raw json.RawMessage
		if err := wsjson.Read(ctx, conn, &raw); err != nil {
			log.Printf("ws: read loop ending for player %s: %v", playerID, err)
			return
		}

		var pa types.PlayerAction
		if err := json.Unmarshal(raw, &pa); err != nil {
			s.hub.Publish(playerID, nil, err)
			continue
		}
		pa.PlayerID = playerID
		pa.SubmittedAt = time.Now().UTC()

		if err := s.queue.Enqueue(pa); err != nil {
			s.hub.Publish(playerID, nil, err)
		}
	}
}
