# Web Workspace Guide

This folder is a Yarn 4 workspace containing a single React + Vite app. Use this as the front-end for the `template` service.

## What’s here
- `web/template` – React 19 + TypeScript + Tailwind v4 starter. Builds to `../../out/template/dist` so Docker can copy assets.
- Shared lint rules: `eslint.config.shared.mjs` (TypeScript + React Hooks + React Refresh).
- Yarn configuration: `.yarnrc.yml` pins Yarn 4.11.0, `nodeLinker: node-modules`, global cache.

## Daily commands (run from `web/`)
- Install deps: `yarn install --immutable --inline-builds`
- Lint: `yarn workspace template lint`
- Build (prod): `yarn workspace template build` → outputs to `out/template/dist`

## Dev workflow
1) Start backend (from repo root): `go run ./cmd/template --static-assets-path http://localhost:5173` (static path should match your Vite dev server or built output).
2) Start frontend: `cd web && yarn workspace template dev --host`
3) Build + Docker: `mise run bake` (bundles backend + frontend in one image).

## Adding another app (optional)
- Copy `web/template` → `web/<newapp>` and add `<newapp>` to `workspaces` in `web/package.json`.
- Set its Vite `outDir` to `../../out/<newapp>/dist` so Docker can pick it up.
- Keep using the shared ESLint config and Yarn settings.

Everything needed for the web layer lives in this directory—no external repositories or configs are required.
