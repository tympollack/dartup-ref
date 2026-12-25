# Agent Guide — dartup-ref

Authoritative, event-sourced Go multiplayer referee server for *Dart Up!* (SunShade Entertainment).

## Non-Negotiables

- **Database Migration Law:** Never add `.sql` migration or schema files here. Persistent `dart_up.*` tables (`planet_deltas`, `fleets`, `action_log`) and RLS policies belong exclusively in `sunshade-db-platform/supabase/migrations/`.
- **Production Data Hygiene:** Never seed mock fleets, players, or fake stats unless `DARTUP_MOCK_MODE=true`.
- **Race Safety:** Shared counters and state must be race-free under `go test -race ./...`.
- **Git Hygiene:** Branch off `staging` (`feat/<REF-ID>` / `fix/<REF-ID>`), sign commits with `-s`, target PRs at `staging`, and never commit directly to `main` or `staging`.
- **Portability:** Never commit hardcoded local OS paths, `.env` files, or secrets.

## Verification

```bash
go vet ./...
go test -race -cover ./...
go build -o bin/referee ./cmd/referee
```
