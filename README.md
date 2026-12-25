# Dart Up! Referee

*Dart Up! Referee* ("The Referee") is the authoritative, event-sourced, lazily-evaluated Go multiplayer server for *Dart Up!*.

It processes player actions through bounded queues, resolves swarm combat in `O(1)` using Lanchester's Square Law, and pushes authoritative outcomes over WebSockets with zero idle background ticks.

## Local Setup

Copy the example environment file and boot the server in offline mock mode:

```bash
cp .env.example .env
DARTUP_MOCK_MODE=true go run ./cmd/referee
```

Run tests with the race detector:

```bash
go test -race ./...
```

For PowerShell on Windows:

```powershell
Copy-Item .env.example .env
$env:DARTUP_MOCK_MODE = "true"; go run ./cmd/referee
```

## Endpoints

- `GET /api/health` — Standardized SunShade health JSON (`appId`, `displayName`, `status`, `timestamp`, `queueDepth`).
- `GET /health` — Simple JSON liveness probe.
- `GET /fleet?fleet_id=<id>` — Lazily folds event history and returns the derived `FleetSnapshot`.
- `GET /ws?player_id=<id>` — WebSocket endpoint accepting `PlayerAction` frames and pushing `OutboundMessage` results.

## Ecosystem Integration

- **`dart-up-client`:** Flutter/Flame client handling pure-Dart tactical simulation and rendering.
- **`sunshade-db-platform`:** Central migration authority owning all persistent `dart_up.*` Postgres tables and RLS policies.
- **`@digitalcanopy/*` packages:** Shared ecosystem health, logging, achievements, assets, cadence, and dramacast contracts.

## Documentation

- [ARCHITECTURE.md](ARCHITECTURE.md) — Event-sourcing pipeline, Lanchester combat model, database migration law, and founder-only boundaries.
- [CONTRIBUTING.md](CONTRIBUTING.md) — 20-hour sovereign baseline, bounty claim lifecycle, DCO sign-off, and pre-PR checks.
- [AGENTS.md](AGENTS.md) — Agent rules and verification commands for this repository.
