# Contributing to Dart Up! Referee

Thank you for contributing to *Dart Up! Referee*. Follow these standards before opening a pull request.

## 20-Hour Sovereign Baseline

All contributions follow an asynchronous, self-scheduled, **20-hour weekly cap**. Scope pull requests into focused, verifiable slices.

## Bounty Claim Lifecycle (`track.sunshade.icu`)

1. Browse open `bounty-candidate` items on `track.sunshade.icu`.
2. Claim an item before coding to lock its lease (**4 hours** for micro-chores, **24 hours** for standard tasks).
3. Branch off the latest `staging` branch using `feat/<TASK-REF-ID>` (or `fix/<TASK-REF-ID>`).
4. Target pull requests to `staging` — never commit directly to `main` or `staging`.
5. Include the task's `external_ref_id` in commit messages and the PR description.

## Engineering & Security Standards

- **No in-repo SQL migrations:** All schema, RPC, and RLS changes belong exclusively in `sunshade-db-platform/supabase/migrations/` under `dart_up.*`.
- **Zero fake data in production:** Gate demo seeds strictly behind `DARTUP_MOCK_MODE=true`.
- **Race safety:** Use `sync/atomic` or proper locks for all shared state; CI enforces `go test -race`.
- **Founder-only paths:** Do not modify `.github/workflows/*` or `internal/auth/*` without explicit founder approval.
- **No hardcoded local paths or secrets:** Never commit `.env` files, keys, or host-specific paths.

## Developer Certificate of Origin (DCO)

Sign off every commit:

```bash
git commit -s -m "feat(dartup-ref): [TASK-REF-ID] concise summary"
```

## Pre-PR Verification Checklist

```bash
go vet ./...
go test -race -cover ./...
go build ./cmd/referee
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for system design and [AGENTS.md](AGENTS.md) for automation guidelines.
