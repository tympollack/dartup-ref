// Command referee is the entrypoint for "The Referee" — Dart Up!'s
// authoritative, event-sourced, lazily-evaluated multiplayer game server.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/tympollack/dartup-ref/internal/action"
	"github.com/tympollack/dartup-ref/internal/dispatch"
	"github.com/tympollack/dartup-ref/internal/handlers"
	"github.com/tympollack/dartup-ref/internal/server"
	"github.com/tympollack/dartup-ref/internal/store"
	"github.com/tympollack/dartup-ref/internal/ws"
	"github.com/tympollack/dartup-ref/pkg/types"
)

func envInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return fallback
	}
	return v
}

func resolveAddr() string {
	if addr := os.Getenv("REFEREE_ADDR"); addr != "" {
		return addr
	}
	if port := os.Getenv("PORT"); port != "" {
		if port[0] == ':' {
			return port
		}
		return ":" + port
	}
	return ":8080"
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 1. Event store (in-memory placeholder until Postgres dart_up.* adapter is wired).
	eventStore := store.NewMockEventStore()

	// Strictly gate synthetic demo fleets behind DARTUP_MOCK_MODE=true.
	if os.Getenv("DARTUP_MOCK_MODE") == "true" {
		log.Println("DARTUP_MOCK_MODE=true: seeding deterministic demo fleets")
		eventStore.SeedFleet(types.FleetSnapshot{
			FleetID:   "fleet-alpha",
			OwnerID:   "player-1",
			SectorID:  "sector-7",
			UnitCount: 6000,
			UnitPower: 1.0,
			TechMod:   1.15,
			AsOf:      time.Now().UTC(),
		})
		eventStore.SeedFleet(types.FleetSnapshot{
			FleetID:   "fleet-beta",
			OwnerID:   "player-2",
			SectorID:  "sector-7",
			UnitCount: 4000,
			UnitPower: 1.0,
			TechMod:   1.0,
			AsOf:      time.Now().UTC(),
		})
	}

	// 2. Bounded action queue & connection hub.
	queueCapacity := envInt("REFEREE_QUEUE_CAPACITY", 4096)
	workerCount := envInt("REFEREE_WORKERS", 16)

	actionQueue := action.NewQueue(queueCapacity)
	hub := ws.NewHub()

	// 3. Dispatcher and action handlers.
	d := dispatch.NewDispatcher(actionQueue, eventStore, eventStore, hub.Publish)
	d.Register(types.ActionFleetMove, handlers.HandleFleetMove)
	d.Register(types.ActionSpoolDrive, handlers.HandleSpoolDrive)
	d.Register(types.ActionAttack, handlers.HandleAttack)

	go d.Run(ctx, workerCount)

	// 4. HTTP/WS server.
	wsServer := ws.NewServer(hub, actionQueue)
	queryHandler := server.NewQueryHandler(eventStore)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", server.HandleAPIHealth(actionQueue))
	mux.HandleFunc("/health", server.HandleHealth)
	mux.HandleFunc("/ws", wsServer.HandleWS)
	mux.HandleFunc("/fleet", queryHandler.HandleFleetQuery)

	addr := resolveAddr()
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("The Referee listening on %s (workers=%d, queue=%d)", addr, workerCount, queueCapacity)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
	actionQueue.Close()
}
