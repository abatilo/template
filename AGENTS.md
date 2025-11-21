# Repository Checklist (for agents & humans)

Use this doc as a quick operational guide when editing or validating the template.

## Validate changes
- Always run `mise r bake` from repo root to verify: Go unit tests, Vite build, and Docker image assembly all pass together.
- For local iteration, you can still run `go test ./...` and `yarn workspace template build`, but a bake run is the end-to-end check.

## Patterns to follow
- Backend: Cobra + Viper config, chi router, gosundheit health checks, functional options (`cmd/AGENTS.md`).
- Frontend: Yarn 4 workspace, Vite + React 19 + Tailwind v4 (`web/AGENTS.md`).
- Static assets: served via `internal/route.ServeStaticAssets` (cache headers, SPA fallback, dev proxy support).

## When adding a service
- Copy `cmd/template` and `web/template` patterns; update `docker-bake.hcl` `app` arg and Vite `outDir`.
- Add SQL under `db/<service>`, update `sqlc.yaml`, and re-run `mise run generate`.

## Tooling pins
- See `.mise.toml` for Go/Node/Yarn/ctlptl/kind/kubectl/tilt/terraform versions.
- Yarn is vendored at `web/.yarn/releases/yarn-4.11.0.cjs`; use `yarn install --immutable --inline-builds`.

## House rules
- Keep docs self-contained (no external monorepo references).
- Favor structured logging and graceful shutdown.
- Cache headers for `/assets`, no-cache for HTML; keep SPA fallback intact.
