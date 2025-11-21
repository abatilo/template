# Multi-stage build copied from the reference repos
FROM node:24.11.1-alpine AS node-builder
WORKDIR /app/web

# Build all Yarn workspaces (frontend bundles) with cache + immutable installs
RUN \
  --mount=type=cache,target=/root/.yarn/berry/cache \
  --mount=type=bind,source=./web,target=/app/web,rw \
  <<'EOF'
  yarn install --immutable --inline-builds
  yarn workspaces foreach --all --parallel run lint
  yarn workspaces foreach --all --parallel run build
EOF

FROM golang:1.25.4 AS go-builder
ARG TARGETOS TARGETARCH
WORKDIR /app

# Compile all Go cmd binaries with module + build cache mounts
RUN \
  --mount=type=cache,target=/root/.cache \
  --mount=type=cache,target=/go/pkg/mod \
  --mount=type=bind,source=./go.mod,target=/app/go.mod \
  --mount=type=bind,source=./go.sum,target=/app/go.sum \
  --mount=type=bind,source=./internal,target=/app/internal \
  --mount=type=bind,source=./cmd,target=/app/cmd \
  <<'EOF'
  go mod download -x
  go test -v ./...
  CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go install -ldflags="-w -s" ./cmd/...
EOF

##################
# Runtime image  #
##################

FROM gcr.io/distroless/static:nonroot AS with-frontend
ARG app
COPY --link --from=go-builder /go/bin/${app} /usr/local/bin/${app}
COPY --link ./db/${app}/migrations /db/${app}/migrations
COPY --link --from=node-builder /app/out/${app}/dist /static
