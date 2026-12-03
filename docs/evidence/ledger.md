# Evidence Ledger

Every claim OpsGrid makes must link to proof: code, a test, a trace, a benchmark, a diagram or a document. A row is **done** only when its evidence link points at something that runs or can be inspected. Rows are filled gate by gate. `make proofs` regenerates [`proofs-report.md`](proofs-report.md) with pass/fail results and measured numbers.

Status legend: ⬜ not started · 🟨 in progress · ✅ proven

## Definition-of-Done matrix

| Property | Required proof | Gate | Status | Evidence |
|---|---|---|---|---|
| API contract conformance | Every API test response validated against `api/openapi.yaml`; generated code current | G0+ | 🟨 | [`apitest`](../../internal/api/apitest/contract.go) with [drift-rejection test](../../internal/api/apitest/contract_test.go); `make check-generated` |
| Tenant confidentiality | Automated cross-tenant access matrix passes for every tenant route | G1 | 🟨 | Org probe: [`TestGetOrganizationMembershipGate`](../../internal/tenancy/tenancy_integration_test.go) (cross-tenant → TENANT_NOT_FOUND). `/v1/me` only own memberships: [`TestGetMeReturnsOnlyOwnMemberships`](../../internal/identity/identity_integration_test.go). Route wiring: [`tenant_routing_test.go`](../../internal/api/tenant_routing_test.go) (member org → handler with that org's principal; non-member → `TENANT_NOT_FOUND`), and every domain service re-checks the principal's org via [`tenancy.PrincipalForOrg`](../../internal/tenancy/http.go). Full per-route cross-tenant HTTP matrix carried forward to G3. |
| Tenant relational integrity | Composite FK tests reject cross-org references | G1–G2 | 🟨 | G2 schema + composite FK probes: [`g2_schema_integration_test.go`](../../internal/platform/database/g2_schema_integration_test.go). Full HTTP matrix still open. |
| RLS fail-closed | Missing tenant context yields zero rows / rejected writes | G1 | ✅ | Probe table: [`TestRLSPolicyTemplateFailsClosed`](../../internal/platform/database/database_integration_test.go), [`TestTenantContextIsTransactionLocal`](../../internal/platform/database/database_integration_test.go). Real tables: [`TestOrganizationsRLSFailsClosed`](../../internal/platform/database/tenancy_integration_test.go), [`TestMembershipsVisibleInUserTx`](../../internal/platform/database/tenancy_integration_test.go). |
| Runtime role hardening | Schema test: runtime role is not owner and has no BYPASSRLS; every tenant table has RLS enabled + forced | G1 | ✅ | Role attributes and no runtime DDL: [`TestRuntimeRolesAreHardened`](../../internal/platform/database/database_integration_test.go). Ownership is not a back door (FORCE RLS denies the table owner): [`TestRLSPolicyTemplateFailsClosed`](../../internal/platform/database/database_integration_test.go). Per-table RLS + org-leading unique: [`TestSchemaTenantTablesHaveRLS`](../../internal/platform/database/tenancy_integration_test.go) (organizations, plus every table with an `organization_id` column). |
| Scheduling integrity | 100 concurrent conflicting assignments: 0 overlapping rows | G3 | ⬜ | |
| State-machine correctness | Exhaustive transition table + property tests | G2 | 🟨 | Unit coverage: [`domain_test.go`](../../internal/workorders/domain_test.go). HTTP transition + audit integration proofs carried forward to G3. |
| Stale-write safety | Old versions rejected with 412; two-browser E2E | G4 | ⬜ | |
| API retry safety | 50 concurrent same-key requests produce 1 business operation | G4 | ⬜ | |
| Event durability | Committed event survives relay/worker outage | G6 | ⬜ | |
| Consumer replay safety | Duplicate stream delivery produces 1 business effect | G6 | ⬜ | |
| Worker recovery | Crash/restart recovers pending work (crash points A–D) | G6 | ⬜ | |
| Realtime convergence | Disconnected client reconnects to correct state | G5 | ⬜ | |
| Realtime backpressure | Slow consumer is disconnected at the bound; memory stays flat | G5 | ⬜ | |
| Authorization | Role × permission × object matrix tests | G1–G2 | 🟨 | Static map + `Can`: [`internal/platform/authz`](../../internal/platform/authz); matrix: [`docs/security/permission-matrix.md`](../security/permission-matrix.md); unit tests in `authz_test.go`. Object-level `*_assigned` loaders carried forward to G3 (they need technician assignments). Removed-member re-read: [`TestGetOrganizationMembershipGate`](../../internal/tenancy/tenancy_integration_test.go). |
| BFF session authn | OIDC code+PKCE login; hashed session cookie; logout + back-channel; ID rotation | G1 | ✅ | Handlers + store: [`internal/platform/authn`](../../internal/platform/authn); RequireAuth: [`require.go`](../../internal/platform/authn/require.go) + [`require_test.go`](../../internal/platform/authn/require_test.go); lifecycle + ID rotation: [`store_integration_test.go`](../../internal/platform/authn/store_integration_test.go). Playwright Keycloak login green in CI E2E: [`smoke.spec.ts`](../../apps/web/e2e/smoke.spec.ts) ([81a74ee](https://github.com/Tony5897/opsgrid/actions/runs/38982631226)). |
| Auditability | Every command writes actor, entity, org, request and before/after | G2 | 🟨 | `audit.Record` helper + mutations call it ([`record.go`](../../internal/audit/record.go)). Outbox deferred to G6 (migration 00012 placeholder). Per-command integration assertion carried forward to G3. |
| Traceability | HTTP → DB → outbox → worker correlation shown in Tempo | G8 | ⬜ | |
| Reproducibility | Clean clone boots with one documented command | G0 | ✅ | Verified locally (`make reset && make dev`). Hosted CI `e2e` job boots the same Compose stack on `ubuntu-24.04` (green on `main`, e.g. [224f27c](https://github.com/Tony5897/opsgrid/actions/runs/38969773197)). Guide: [development.md](../development.md). |
| Migration safety | Build from empty + upgrade from the previous release snapshot; squawk clean | G0+ | 🟨 | Empty→head on every integration run; squawk clean through `00013` (G2 schema + audit/idempotency; `00009`/`00012` placeholders); [migration file guards](../../db/db_test.go). Snapshot upgrade starts at the first release. |
| Security | Applicable ASVS 5.0.0 controls have implementation/test evidence | G9 | ⬜ | |
| Accessibility | WCAG 2.2 AA: automated axe + recorded manual keyboard/screen-reader pass | G2+ | 🟨 | Token contrast measured in both themes ([`tokens.test.ts`](../../apps/web/src/design/tokens.test.ts)); shell axe + focus tests ([`shell.test.tsx`](../../apps/web/src/app/shell.test.tsx)); keyboard-only ⌘K/Ctrl+K page jumper (unit + E2E); E2E axe on the signed-in console ([`smoke.spec.ts`](../../apps/web/e2e/smoke.spec.ts)). Manual screen-reader pass pending. |
| Performance | Benchmark report with methodology, hardware and percentiles | G10 | ⬜ | |
| Operational readiness | Dashboards, alert rules and runbooks for each alert | G8 | ⬜ | |
| Supply chain | Signed images, SBOM, provenance attestation | G0+ | 🟨 | [`release.yml`](../../.github/workflows/release.yml): cosign keyless signing, SPDX SBOM attestation, SLSA provenance; SHA-pinned actions; pnpm 24 h release-age gate; OSV, govulncheck, Trivy, gitleaks in [`ci.yml`](../../.github/workflows/ci.yml). Required check **CI passed** on `main`. |

## Gate log

| Gate | Closed | Tag | Notes |
|---|---|---|---|
| G0 Foundation | 2026-10-02 | `gate-0-foundation` | One-command boot, health endpoints, PostgreSQL/Redis reachable, migrations, telemetry reaching Tempo/Prometheus, spikes accepted (ADR-011, ADR-017). The Keycloak login round-trip and the first hosted CI run were carried forward and closed in G1. |
| G1 Identity & tenancy | 2026-10-16 | `gate-1-identity-tenancy` | Closed on [`81a74ee`](https://github.com/Tony5897/opsgrid/actions/runs/38982631226) (full CI incl. E2E + **CI passed**). Authz map, demo seed, `/v1/me`, org membership gate (cross-tenant → TENANT_NOT_FOUND), BFF sessions + Keycloak E2E, SPA shell. Object-level `*_assigned` and full per-route tenant matrix continue in G2. |
| G2 Core domain | 2026-11-24 | `gate-2-core-domain` | Closed on [`8e75b4b`](https://github.com/Tony5897/opsgrid/actions/runs/45356469906) (full CI incl. integration, E2E, **CI passed**). Migrations `00005`–`00013`, domain APIs, audit + thin idempotency, seed, SPA lists/detail/⌘K. Outbox deferred to G6 (`00012` placeholder). Carried forward to G3: per-command audit integration assertion, HTTP transition proofs, full per-route tenant matrix. After the tag, the tenant-route middleware was found to run before route matching (tenant routes answered 401 for signed-in users); it was fixed with a wiring regression test and a signed-in E2E that asserts tenant data loads. |
