# OpsGrid

[![CI](https://github.com/Tony5897/opsgrid/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/Tony5897/opsgrid/actions/workflows/ci.yml)
[![CodeQL](https://github.com/Tony5897/opsgrid/actions/workflows/codeql.yml/badge.svg?branch=main)](https://github.com/Tony5897/opsgrid/actions/workflows/codeql.yml)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/Tony5897/opsgrid/badge)](https://scorecard.dev/viewer/?uri=github.com/Tony5897/opsgrid)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A multi-tenant field-service operations platform, built to explore relational isolation, transactional correctness, asynchronous delivery, realtime synchronization, observability, and production failure handling.

> **Status:** Gates 0–2 are closed, with named carry-forwards: foundation, identity and tenancy, and the core domain (customers, sites, assets, work orders with a lifecycle state machine, audit log, and the operations console). Gates 3–10 are planned. The [evidence ledger](docs/evidence/ledger.md) is the authority for what is proven and what is still open.

![OpsGrid local development walkthrough: sign-in, overview, work orders, lifecycle action, page jumper and audit log](docs/images/demo.gif)

_Walkthrough recorded against seeded local development data._

![Operations console overview](docs/images/overview.png)

| Work orders | Work-order detail | Keyboard page jumper |
|---|---|---|
| ![Work-order list](docs/images/work-orders.png) | ![Work-order detail with lifecycle actions](docs/images/work-order-detail.png) | ![Ctrl/⌘+K page jumper](docs/images/page-jumper.png) |

## What it does

Today, a dispatcher signs in through the organization's identity provider, picks an organization, creates and moves work orders, and looks up the customers, sites, and assets they belong to; owners and admins maintain those records. Each work order moves through a validated lifecycle, and every change is written to an audit log. Each organization's data is isolated at three layers: application authorization, composite tenant foreign keys, and PostgreSQL Row-Level Security.

Where it is heading: dispatchers will drag work orders onto technicians' schedules on a live board. The database will prove the technician is free and commit the change atomically with its audit record and outbound event. Every other connected session will update without a refresh, and background workers will handle notifications and reports.

## Engineering highlights

| Capability | Mechanism | Gate | Status |
|---|---|---|---|
| Tenant isolation (database) | Forced Row-Level Security; non-owner runtime role without `BYPASSRLS` | G1 | ✅ proven |
| Tenant isolation (API) | Membership resolved per route; every service re-checks the org | G1–G2 | 🟨 built (per-route cross-tenant matrix in G3) |
| Tenant relational integrity | Composite `(organization_id, id)` foreign keys | G2 | 🟨 built (full probe matrix in G3) |
| Work-order integrity | Domain state machine, per-command audit, org-scoped numbering | G2 | 🟨 built (HTTP-level proofs in G3) |
| No double-booking | PostgreSQL exclusion constraint on `tstzrange` | G3 | planned |
| Safe concurrent edits | Versioned aggregates, `ETag` / `If-Match`, 412 + diff UI | G4 | planned |
| Safe retries | `Idempotency-Key` claimed inside the business transaction | G4 | 🟨 claimed on create and transition commands (concurrency proof in G4) |
| Live updates | Authorized WebSocket topics, bounded queues, reconnect convergence | G5 | planned |
| Reliable events | Transactional outbox → Redis Streams, idempotent consumers, DLQ | G6 | planned |
| Direct uploads | Tenant-authorized presigned object-storage URLs | G7 | planned |
| End-to-end tracing | OpenTelemetry across HTTP, SQL, outbox, and workers | G8 | planned |
| Verified security | Threat model + OWASP ASVS 5.0.0 mapping | G9 | planned |
| Measured performance | k6 scenarios, failure injection, published results | G10 | planned |

## Architecture

```mermaid
flowchart LR
    browser["Browser<br/>React SPA"] -->|"session cookie"| api["Go API<br/>(serves the SPA, OIDC BFF)"]
    api -->|"OIDC code + PKCE"| kc["Keycloak"]
    api -->|"tenant tx + RLS"| pg[("PostgreSQL")]
    worker["Worker / relay<br/>(outbox, G6)"] -.-> pg
    worker -.-> redis[("Redis Streams")]
    api -.->|"presigned URLs (G7)"| s3[("Object storage")]
```

One Go modular monolith (API, worker, relay, migrate, seed, and a healthcheck probe ship as separate binaries in one image) behind a backend-for-frontend session, so the browser never holds tokens. Dashed edges are planned. See the [architecture overview](docs/architecture/overview.md) and the [ADRs](docs/adr/README.md).

## What to look at in five minutes

- **RLS fails closed:** [`TestOrganizationsRLSFailsClosed`](internal/platform/database/tenancy_integration_test.go) and [`TestRuntimeRolesAreHardened`](internal/platform/database/database_integration_test.go). With no tenant context, queries see zero rows, and the runtime role cannot bypass RLS.
- **Tenant routing:** [`tenant_routing_test.go`](internal/api/tenant_routing_test.go). Membership is resolved after route matching, and every domain service re-checks the principal's organization via [`tenancy.PrincipalForOrg`](internal/tenancy/http.go).
- **Lifecycle state machine:** [`domain_test.go`](internal/workorders/domain_test.go), an exhaustive transition table plus randomized sequence properties.
- **Contract-first API:** [`api/openapi.yaml`](api/openapi.yaml) generates the server and client, and `make check-generated` fails on stale code. A test harness validates responses against the spec ([drift-rejection test](internal/api/apitest/contract_test.go)); it covers `/v1/meta` today and widens to every route as the gates add HTTP-level proofs.
- **Sessions:** hashed server-side sessions with ID rotation on login ([`store_integration_test.go`](internal/platform/authn/store_integration_test.go), [`callback_integration_test.go`](internal/platform/authn/callback_integration_test.go)).
- **Authorization:** one Go role × permission map generates the [permission matrix](docs/security/permission-matrix.md) and the web client's permission list ([`genmatrix`](internal/platform/authz/cmd/genmatrix/main.go)).
- **Supply chain:** every `main` build publishes a keyless-signed image with an SBOM attestation ([`release.yml`](.github/workflows/release.yml)), and every third-party action is pinned by commit SHA.

## Stack

Go 1.27 · PostgreSQL 18 · Redis 8 · Keycloak (OIDC, BFF sessions) · Garage/R2 (S3) · React 19 + TypeScript · TanStack Router/Query · Tailwind CSS v4 · OpenAPI 3.1 · OpenTelemetry · Prometheus · Tempo · Loki · Grafana · Docker Compose · GitHub Actions

## Local setup

Requirements: a Docker runtime (OrbStack, Docker Desktop, or Colima), Go 1.27.4+, Node 24 LTS, and pnpm 12. Run `make doctor` to check your machine.

```bash
git clone https://github.com/Tony5897/opsgrid.git && cd opsgrid
make setup   # toolchain, dependencies, browsers
make dev     # build and start the stack; waits until healthy
make health  # sign in as a demo user and read tenant data end to end
```

Open http://localhost:8080 and sign in with a demo account. Every demo account uses the password `opsgrid-dev-password`. (On plain-http localhost the session cookie drops the `__Host-` prefix and `Secure` flag, so other local apps on `localhost` can see it; any other origin gets `__Host-` + `Secure`.)

| User | Role | What you'll see |
|---|---|---|
| `dana` | Dispatcher at Cascade Facilities | Work orders, customers, sites, assets |
| `owen` | Owner | Every area, including the audit log (it fills as you make changes) |
| `alex` | Member of two organizations | The organization switcher |
| `maria` | Technician | Navigation narrowed to what the role can open |

| Also running | URL |
|---|---|
| Hot-reload UI (`make web-dev`) | http://localhost:5173 |
| Component workbench (`make storybook`) | http://localhost:6006 |
| Grafana (`make dev-obs`) | http://localhost:3000 |
| Keycloak | http://localhost:8180 |
| Mailpit | http://localhost:8025 |

`make check` runs everything CI runs before E2E: linters and type checks, Go tests with the race detector, database integration tests, web unit and component tests, and Storybook story tests. `make test-e2e` runs the Playwright suite against the running stack. The [developer guide](docs/development.md) covers every service, credential, command, test layer, and troubleshooting step.

## Documentation

- [Developer guide](docs/development.md)
- [Implementation plan](IMPLEMENTATION_PLAN.md)
- [Architecture overview](docs/architecture/overview.md)
- [Architecture decision records](docs/adr/README.md)
- [Evidence ledger](docs/evidence/ledger.md)
- [Permission matrix](docs/security/permission-matrix.md)
- [Contributing](docs/CONTRIBUTING.md)
- [Security policy](SECURITY.md)

## Tradeoffs

OpsGrid is intentionally a modular monolith, runs on Docker Compose rather than Kubernetes, and uses Redis Streams rather than Kafka. Each choice and its "revisit if" conditions are recorded in the [ADRs](docs/adr/README.md).

## License

[MIT](LICENSE)
