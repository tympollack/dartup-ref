# Architecture

*Dart Up! Referee* is an event-sourced Go server that avoids idle tick loops by folding state strictly on demand.

## Request & Event-Sourcing Pipeline

```text
  WS / HTTP Client
         |
         v
  internal/ws & internal/server    (transport only — zero game logic)
         |
         v
  internal/action.Queue            (bounded channel + atomic counters)
         |
         v
  internal/dispatch.Dispatcher     (worker pool idle until action arrives)
         |
         +---> SectorLoader.LoadFleet()   (lazy fold from event log)
         +---> internal/handlers          (pure validation & combat math)
         +---> EventAppender.Append()     (persist BEFORE publish)
         v
  internal/ws.Hub.Publish()        (route OutboundMessage to player socket)
```

## O(1) Swarm Combat (Lanchester's Square Law)

[internal/combat/lanchester.go](internal/combat/lanchester.go) resolves large swarm engagements in constant time without ticking individual units:

$$a \cdot A_0^2 - d \cdot D_0^2 = a \cdot A_{\text{final}}^2 - d \cdot D_{\text{final}}^2$$

Effective combat strength scales as `unitPower * techMod * unitCount^2`. The weaker side is destroyed and the winner retains the exact invariant survivor count.

## Mock Mode vs. Production Data Hygiene

- Demo fleets (`fleet-alpha`, `fleet-beta`) are seeded only when `DARTUP_MOCK_MODE=true`.
- When `DARTUP_MOCK_MODE` is false or unset, the server starts with an empty store and never injects synthetic players or fleets.

## Database Migration Law

All persistent database schemas, tables, RPCs, and Row-Level Security policies live exclusively in `sunshade-db-platform/supabase/migrations/`.

- Do **not** add `.sql` migration or schema files to this repository.
- Future persistent multiplayer tables (`planet_deltas`, `fleets`, `action_log`) belong under the `dart_up.*` schema linked to `auth.users` / `dart_up.pilots` — never as a standalone `users` table with `password_hash`.

## Founder-Only Off-Limits Paths

- `.github/workflows/*` — CI/CD pipelines and release automation.
- `internal/auth/*` — Authentication primitives and JWT verification boundaries.
- `supabase/migrations/*` (in `sunshade-db-platform`) — Central database authority.
