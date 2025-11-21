# Template Scaffold

Single Go service plus a single React/Vite frontend, wired together with Yarn 4, sqlc, mise, and a one-target `docker-bake.hcl`. Everything needed to build and ship this repo lives here—no external monorepo references required.

## Layout
- `cmd/` – Go entrypoints (binary name should match `app` arg in Docker builds). Currently: `cmd/template`.
- `internal/` – Shared Go code and generated DB packages (sqlc output under `internal/db/<service>`).
- `db/<service>/migrations` – SQL migrations copied into the runtime image.
- `db/<service>/queries` – sqlc query files mapped via `sqlc.yaml`.
- `hack/` – helpers; `hack/generate.sh` runs `sqlc generate`.
- `web/` – Yarn 4 workspace root; apps live under `web/<service>` and build to `out/<service>/dist`.
- `.mise.toml` – toolchain pins and tasks (`generate`, `bake`, `dev`, `up`, `down`, `tf`).
- `docker-bake.hcl` – single target `template` that builds backend + frontend together.
- `Dockerfile` – multi-stage build: Yarn -> Go -> distroless runtime (binary + migrations + static assets).
- `ctlptl.yaml` / `Tiltfile` – optional local K8s stack with Postgres.
- `ops/` – optional Terraform placeholder; safe to delete if unused.
- `deploy/` – optional Kustomize placeholder; safe to delete if unused.

## Quickstart
1) Install tools: `mise install` (Go 1.25.4, Node 24.11.1, Yarn bootstrap 1.22.19, plus ctlptl/kind/kubectl/tilt/terraform).
2) Frontend deps: `cd web && yarn install --immutable --inline-builds` (Yarn 4.11.0 is already pinned via `.yarn/releases`).
3) Generate sqlc (if SQL changed): `mise run generate` or `./hack/generate.sh`.
4) Run backend: `go run ./cmd/template --db-endpoint localhost --db-username postgres --db-password local_password --static-assets-path http://localhost:5173`.
5) Run frontend dev: `cd web && yarn workspace template dev --host`.
6) Full container build (backend + frontend): `mise run bake`.
7) Local cluster (optional): `mise run up` to create kind+registry via ctlptl; `mise run down` to tear it down; `tilt up` for live reload.

## Docker build
- `node-builder`: yarn install/lint/build all workspaces with cache mounts.
- `go-builder`: `go test ./...` then builds every `cmd/...` binary with `CGO_ENABLED=0`.
- `with-frontend`: copies the Go binary, `db/<app>/migrations`, and the built `dist/` assets to `/static` in the distroless image.
- `docker-bake.hcl` target `template` sets `app = "template"` and tags `ghcr.io/abatilo/template:${GITHUB_SHA}` (defaults to `latest`).

## Backend patterns (quick view)
- Prefer Cobra + Viper for flag/env config; bind every flag once and set an env prefix (see `cmd/AGENTS.md`).
- Use functional options to build the server (`server.WithLogger`, `server.WithStaticAssetsPath`, etc.) and satisfy the `ListenAndServe`/`Shutdown` interface used by `internal/shutdown`.
- Centralize routing in `server/routes.go` with chi: global middleware, `/api/v1` grouping, health endpoints, then static assets last.
- Serve prebuilt frontend from `out/<app>/dist` via `--static-assets-path`; static assets are served with cache headers (`/assets` immutable, everything else no-cache) and SPA fallback, matching MentallyAnimated patterns.

### Sample API routes in `cmd/template`
- `GET /api/v1/readyz` → 204 No Content readiness.
- `GET /api/v1/livez` → JSON with status + uptime.
- `GET /api/v1/echo?message=hi` → simple echo payload.
- `GET/POST /api/v1/todos` and `PATCH /api/v1/todos/{id}/toggle` → in-memory demo resource.

## Yarn workspace
- Root config: `web/package.json` (workspaces) + `.yarnrc.yml` (`nodeLinker: node-modules`, global cache, Yarn 4.11.0).
- Shared ESLint rules: `web/eslint.config.shared.mjs`; each app re-exports via `eslint.config.mjs`.
- App build output: `out/<app>/dist`. Vite config lives per app (e.g., `web/template/vite.config.ts`).

## Adding another service
1) Copy `cmd/template` → `cmd/newsvc`; adjust imports/flags; keep binary name in sync with `app` argument.
2) Add `db/newsvc/migrations` and `db/newsvc/queries`; update `sqlc.yaml` for the new service; run generators.
3) Copy `web/template` → `web/newsvc`; add to `web/package.json` workspaces; set `outDir` in its Vite config to `../../out/newsvc/dist`.
4) Update `docker-bake.hcl` to set `app = "newsvc"` (or add another target if you want multiple images).

## Cloning notes
- Update module path in `go.mod` from `github.com/abatilo/template`, then `go mod tidy`.
- Refresh names in `.mise.toml`, `ctlptl.yaml`, `docker-bake.hcl`, and `Dockerfile` tags/args to match your service name.
- Remove `ops/` or `deploy/` if you won't use Terraform/Kustomize.
