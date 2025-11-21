# Backend Patterns (cmd/)

Use this as the playbook for building Go services in this repo. It distills the patterns proven in production: Cobra + Viper for configuration, chi for routing, functional options for server wiring, health checks, and graceful shutdown.

## Directory shape
```
cmd/<service>/
├── main.go          # Cobra/Viper setup, dependency wiring, server start
├── config.go        # Flag/env key constants or typed config
└── server/
    ├── server.go    # Server struct + constructor (functional options)
    ├── routes.go    # Route tree + middleware
    └── config.go    # Server option helpers
```

## Configuration (Cobra + Viper)
- Set an env prefix (e.g., `SERVICE_NAME`) and replace `-` with `_` for env vars.
- Define flags on the Cobra command; bind every flag to Viper once.
- Favor explicit flags for everything the service needs: `--static-assets-path`, `--cookie-secure`, `--db-endpoint`, `--stripe-secret-key`, etc.
- Example skeleton:
```go
viper.SetEnvPrefix("TEMPLATE")
viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
viper.AutomaticEnv()

cmd := &cobra.Command{Use: "template", Run: run}
cmd.PersistentFlags().String(FlagStaticAssetsPath, "http://localhost:5173", "Where to load static assets")
cmd.PersistentFlags().Bool(FlagVerbose, false, "Enable verbose logging")
cmd.PersistentFlags().String(FlagDBEndpoint, "", "host:port for Postgres")

cmd.PersistentFlags().VisitAll(func(f *pflag.Flag) { viper.BindPFlag(f.Name, f) })
cmd.Execute()
```

## Server construction (functional options)
- `server.NewServer(opts...)` should accept options like `WithLogger`, `WithStaticAssetsPath`, `WithPool`, `WithSessionManager`, `WithHealthChecker`.
- Keep default values inside the constructor; only override via options.
- Ensure the server satisfies the interface used by `shutdown.Gracefully`:
```go
type Graceful interface {
    ListenAndServe() error
    Shutdown(context.Context) error
}
```

## Routing (chi)
- Centralize the tree in `routes.go`.
- Apply global middleware: request ID, real IP, logger, recoverer, timeout. Add session middleware if you use `scs`.
- Group API routes under `/api/v1`; scope middleware (e.g., auth) per group.
- Keep health endpoints `/api/v1/readyz` (204) and `/api/v1/livez` (JSON) always available.
- Serve built frontend last: `r.Handle(route.ServeStaticAssets(staticAssetsPath))`. If you need auth-aware redirects (login/app), wrap that handler as shown in the Guest Camera Roll pattern.

## Session & auth (when needed)
- Use `scs` with `pgxstore` for cookie-backed sessions.
- Load/save middleware globally; set `SameSite=Lax`, `HttpOnly=true`; toggle `Secure` via flag/env.
- Store simple keys (`authenticated`, `account_id`) and branch in handlers accordingly.

## Health checks
- Use `go-sundheit` to register DB or external service checks; see `internal/health` for the helper.
- Expose readiness/liveness on the main router or a small admin mux (`/api/v1/readyz`, `/api/v1/livez`).

## Observability (optional but recommended)
- Structured logging with `slog` and a `LevelVar` toggled by `--verbose`.
- Add OTEL/Honeycomb middleware (e.g., `otelchi`) if you need traces.

## Graceful shutdown
- Run the server with `shutdown.RunWithGracefulShutdown(ctx, log, srv)`.
- Make sure long-running dependencies (queues, NATS, workers) have `Start`/`Stop` hooks wired into the shutdown flow.

## Static assets
- Frontend builds land in `out/<app>/dist` (see `web/` docs). Pass that path via `--static-assets-path` so the server can serve `/` and deep links.

## Adding another service
1) Copy `cmd/template` → `cmd/<newsvc>`; rename flags/constants; set the Cobra env prefix.
2) Add DB migrations/queries under `db/<newsvc>`; wire sqlc output under `internal/db/<newsvc>`.
3) Keep the router, options, and health checks consistent with this guide.
4) Use the `template` service as a live example: it ships with `/api/v1/readyz`, `/api/v1/livez`, `/api/v1/echo`, and an in-memory `/api/v1/todos` resource that demonstrates handlers, routing, and JSON responses.
