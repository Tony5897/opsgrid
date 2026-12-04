# syntax=docker/dockerfile:1

# One image, six binaries (api, worker, relay, migrate, seed, healthcheck).
# Compose and deployments select the binary with `command`.

ARG GO_VERSION=1.27.4
ARG NODE_VERSION=24

# ---- web: build the SPA ------------------------------------------------------
FROM --platform=$BUILDPLATFORM node:${NODE_VERSION}-alpine@sha256:da569d43a16b0fb87cfd57abdbf55e8bf7175a19683ebca4328bbddb68061a4c AS web
WORKDIR /src
RUN corepack enable
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml .npmrc ./
COPY apps/web/package.json apps/web/
COPY packages/api-client/package.json packages/api-client/
COPY tools/openapi-gen/package.json tools/openapi-gen/
RUN --mount=type=cache,id=pnpm,target=/root/.local/share/pnpm/store \
    pnpm install --frozen-lockfile
COPY apps/web apps/web
COPY packages packages
RUN pnpm --filter @opsgrid/web build

# ---- go: compile all binaries with the SPA embedded ---------------------------
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-trixie@sha256:0265811751813d84b20ece57dc7af6c2f9832595c5e8dc3d138f05aca9f9bf28 AS go
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local GOFLAGS=-mod=readonly
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY cmd cmd
COPY db db
COPY internal internal
COPY --from=web /src/apps/web/dist internal/platform/webui/dist
ARG TARGETOS TARGETARCH
ARG VERSION=dev
ARG COMMIT=unknown
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
      -ldflags "-s -w \
        -X github.com/Tony5897/opsgrid/internal/platform/buildinfo.Version=${VERSION} \
        -X github.com/Tony5897/opsgrid/internal/platform/buildinfo.Commit=${COMMIT}" \
      -o /out/ ./cmd/api ./cmd/worker ./cmd/relay ./cmd/migrate ./cmd/seed ./cmd/healthcheck

# ---- runtime -------------------------------------------------------------------
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
LABEL org.opencontainers.image.source="https://github.com/Tony5897/opsgrid" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.title="opsgrid"
COPY --from=go /out/ /usr/local/bin/
USER nonroot:nonroot
EXPOSE 8080 9090
HEALTHCHECK --interval=10s --timeout=4s --start-period=10s --retries=3 \
  CMD ["/usr/local/bin/healthcheck", "http://127.0.0.1:9090/readyz"]
ENTRYPOINT ["/usr/local/bin/api"]
