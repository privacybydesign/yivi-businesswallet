# Backend Conventions – Go (stdlib net/http)

Load when editing `backend/`. General rules (magic values, formatter, scoped changes, no silent error swallowing) live in `AGENTS.md`.

Layout: entry points in `cmd/api` + `cmd/migrate` + `cmd/seed`, packages under `internal/`. Two domain templates: `internal/organization` is the no-orchestration example (handler → store), `internal/auth` is the with-service example (handler → service → stores/client) — anchor new domains on whichever fits (see Layering). `internal/respond` provides JSON response helpers, `HandlerFunc` adapter, and `ApiError`. `internal/seed` populates dev data (runs via the Compose `seed` service) — it seeds through the real stores (so seeded writes are audited like production) and uses `gofakeit` with a fixed seed for deterministic randomized data; CSPRNG is reserved for secrets, never demo data.

## Toolchain

- `go tool golangci-lint fmt --diff` must print nothing — CI's `golangci-lint run` (the `go` status check) reports the same findings. It applies `gofumpt` + `goimports` (local prefix `.../backend`), the same pair the root pre-commit hook writes with, so plain `gofmt` is not enough.
- `go vet ./...` and `go tool golangci-lint run ./...` pass clean.
- Dev tools (`air`, `golangci-lint`) are pinned `tool` directives in `go.mod` — `go tool <name>`, never a global install.
- **`go mod tidy` does not work in `backend/`, and that is pre-existing rather than something your change broke.** `tidy` resolves imports across *all* build configurations, so it reaches the `wsca`-gated import of `github.com/privacybydesign/wallet-provider/...` in `internal/eudiholder`. No `require` block mentions that module — a Go workspace supplies it, over a deploy-key clone in the `go-wsca` job and a bind mount in `docker/development/wsca.work` — so a plain checkout cannot fetch it and tidy exits 1 with `repository not found`. `go build` / `go vet` / `go test` skip that build config and are unaffected. Bump a dependency with `go get <mod>@<version>` — it updates `go.mod` and `go.sum` on its own — and never "fix" the result with tidy. If `go vet` then reports `missing go.sum entry` for a *new* transitive module of what you bumped, re-run `go get` on the direct dependency that pulled it in; that adds the entry without tidy.
- A **new direct** dependency therefore needs a manual `go.mod` edit. `go get <mod>` writes it into the indirect `require` block with an `// indirect` comment, and only tidy would promote it once your code imports it. Move the line into the first `require` block, drop the comment, then `go build ./...` to confirm.
- `sloglint` (bundled with `golangci-lint`) enforces consistent `slog` usage — use typed `slog.Attr` helpers (`slog.String`, `slog.Int`, `slog.Any`, etc.), not bare key-value pairs.

## Routing & HTTP

- stdlib `net/http.ServeMux` (Go 1.22+ pattern routing with `{param}` path values). No framework.
- Router assembled in `internal/server`; each domain exposes `Register(*http.ServeMux)` via the `Registerer` interface.
- Version under `/api/v1/` prefix via sub-mux + `http.StripPrefix`; health probes `/livez` and `/readyz` sit outside the prefix.
- **Root-mux documents.** A feature that must also serve something outside `/api/v1` — a well-known document fetched by software, which has no API version, must be real JSON, and must not fall through to the SPA's `index.html` — implements `server.RootRegisterer` (`RegisterRoot(*http.ServeMux)`) next to `Register`; `server.New` mounts it on the root mux, where the more specific pattern beats the SPA fallback. Build that pattern from a path constant (`http.MethodGet+" "+WellKnownPath`), not a string literal: `internal/apidocs`'s coverage test scans every literal `Handle("METHOD /path", …)` and would demand an `/api/v1` spec entry for it. `openid4vppresenter.MetadataHandler` is the instance.
- Cross-cutting concerns are middleware via plain `func(http.Handler) http.Handler` wrappers, composed in `internal/server/middleware.go`. Order: `requestID` (outermost) → `recoverer` → `requestLogger`.
- Handlers: set `Content-Type` explicitly; check + log the error from `w.Write`.
- JSON field names are `camelCase` (`json:"createdAt"`) — explicit tags, not Go's exported-field default.

## Server Lifecycle

- `cmd/api/main.go` owns it: builds the `*http.Server`, serves, and shuts down gracefully (traps `SIGINT`/`SIGTERM`, `Shutdown(ctx)` with timeout).
- Startup, shutdown start, and shutdown completion are all logged.
- **External-provider seam (uniform shape):** every external trust/service dependency is a thin typed client behind a consumer-defined interface, chosen by config with an in-process **stub** as the dev/CI default — except where the stub would pass a real check (the VOG, DUO diploma and UWV validators): there the real provider is the default, and `config.requireProductionSettings` refuses the stub outside `DEV_MODE` — and a **fatal boot `Ping`** at startup (a misconfigured provider fails the deploy, not the first user action). `main.go` has a `new<Provider>` switch per dependency. Instances: `openid4vpverifier` (verify), `openid4vciissuer` (issue — `VeramoIssuer`/`StubIssuer`), `eudiholder` (holder wallet engine — `Engine` (irmago EUDI, Postgres, one schema per org) / `StubHolder`), `qerdsprovider` (QERDS), `registryprovider` (KVK). `/readyz` stays DB-only — provider health is a boot gate, not a readiness component.

## Structured Logging & Request Correlation

- `log/slog` via the stdlib. Configured centrally in `internal/logging` — call `logging.Setup(level, format, source)` once at startup.
- **Format/level/source configurable via env:** `LOG_LEVEL` (debug/info/warn/error, default info), `LOG_FORMAT` (text/json, default text), `LOG_SOURCE` (true/false, default true).
- Output goes to **stdout** (12-factor); never stderr for application logs.
- **Context-aware handler** (`internal/logging/handler.go`): wraps the base handler to read contextual attributes (e.g. request ID) from `context.Context` and inject them into every log record. This is the Go-team-endorsed idiom — attributes in context, not the logger instance.
- **Request IDs:** middleware generates/propagates `X-Request-Id`, stores it via `logging.ContextWithRequestID`. Use `slog.InfoContext(ctx, ...)` / `slog.ErrorContext(ctx, ...)` in handlers/stores so every log line for a request is correlatable.
- **Typed attrs only:** use `slog.String("key", val)`, `slog.Int("key", val)`, `slog.Any("key", val)` — never bare `"key", val` alternating pairs. `sloglint` enforces this.
- **Invariant:** contextual request attributes are added at top level. Do not call `WithGroup` before `InfoContext`/`ErrorContext` in request-handling code, or `request_id` will nest inside the group.

## Layering

Top-down only:
```
handler → service → store / client      (flow orchestrates 2+ stores/clients or carries cross-domain rules)
handler → store / client                (pure CRUD — no service)
```

- A service is required only when a flow orchestrates 2+ stores/clients or carries cross-domain business rules; pure-CRUD slices skip it. `auth.Service` owns the disclosure→user→session login flow and its idempotency key; the auth handler stays HTTP-only (parse, cookies, status mapping). `organization` has no service — the handler calls the store directly.
- The service is additive, not a replacement: per-entity logic stays in the store (validation, slug derivation, sentinel-error translation). The service only coordinates collaborators and holds the cross-domain rules; the handler parses/validates the request, calls a service (or store, for CRUD), and uses `internal/respond` to write JSON or error responses.
- A facade above services is admitted when coordination across services is needed later — not built yet.
- Inject dependencies; no package-level globals for state.
- Accept interfaces, return structs: constructors return concrete (`func NewStore(...) *Store`); define interfaces in the consumer, listing only the methods it uses.
- Translate storage errors to package sentinels (`organization.ErrNotFound`, `ErrSlugTaken`) so handlers branch without importing the database driver. Use `%w` wrapping to preserve `errors.Is` matching.
- Accepted cross-domain seam: `session.Lookup` runs one `sessions JOIN users` query and returns `user.User`. Keep this single-query seam; do not split it behind the service.
- **Tenant access seam:** org-scoped routes (`/orgs/{slug}/...`) compose `auth.RequireUser` → `organization.Handler.Authorize` (resolves the org, platform-admin-or-member check, stashes org + role in context) → optional `organization.RequireOrgAdmin`. New org-scoped slices read the org via `organization.OrgFromContext` and register their routes the same way; identity (users/sessions) stays central and slug-free.
- **The RBAC and consent *implementations* are not in `main`, only their design.** PR #128 (`RequirePermission(resource, action)`, the role→permission matrix, the extra roles) and PR #129 (the consent & approval layer) both report "Merged" on GitHub, but they were a stacked pair: #128 merged into `feat/rbac-model-design` and #129 into `feat/rbac-model-impl`, neither of which ever reached `main` after #117 landed the design doc. So `.ai/plans/rbac-model.md` is in `main` and the code it specifies is not — `git merge-base --is-ancestor <merge-sha> main` says `NO` for both. Before building on `RequirePermission`, the finer roles or the consent layer, grep for them; if the tenant access seam above still has only `Authorize` / `RequireOrgAdmin`, nothing of #128 is there. `internal/organization/mandate.go` is written against the seams that *are* in `main` for this reason.

## Auditing

Mutations that change organization-visible state are recorded as audit events through the `internal/audit` seam.

- **Write inside the same transaction as the mutation.** Wrap the change in `database.InTx(ctx, s.db, func(q database.Querier) error { ... })` and call `s.audit.Record(ctx, q, action, target, metadata)` on the same `q` — the event and the change commit or roll back together. Stores hold an `audit.Recorder` (inject `audit.NewDBRecorder()`; tests use `audit.NopRecorder`).
- **Action + target are typed constants** in `audit.go` (`audit.MembershipInvited`, `audit.TargetMembership`, …). Add a constant rather than a string literal; keep distinct actions distinct (`membership.invite_revoked` ≠ `membership.revoked`).
- **Metadata is a uniform `{before, after}` envelope** built with `audit.Created(after)` / `audit.Updated(before, after)` / `audit.Deleted(before)`. The frontend renders any event generically from this shape (a create/delete shows the snapshot, an update diffs changed fields) — don't invent per-action shapes.
- **Store readable values, not ids.** Resolve a department to its name, a role to its label, etc. in the same query (e.g. a `RETURNING (SELECT name …)` subquery) so the log is meaningful without joins. Use `camelCase` keys (they reach the frontend as JSON).
- **Don't audit security internals** (token hashes, session material). The actor comes from `audit.ContextWithActor` and the request id from the logging context — never put them in metadata.
- The read side (`audit.Reader`, `audit.NewReader(pool)`) backs the audit-log API; it projects events for display (`EventActor`), separate from the write-side `Actor`.

## Migrations

- **Author via the goose CLI**, `go tool goose -dir internal/migrate/migrations create <name> sql`. Files are embedded and applied by `cmd/migrate` (and the Compose `migrate` service) — never on API startup.
- **One logical table per migration.** Don't pile multiple `CREATE TABLE`s into one file; don't split a single table's columns across files.
- **Never edit a migration that has been applied anywhere.** Goose records version numbers, not file contents: an in-place rewrite is silently skipped on every database that already ran the original (dev volumes, staging) while fresh databases and CI get the new shape, so the schema drifts and only a real environment notices. `20260716150000_add_member_identity.sql` was rewritten in place and needed `20260914084007_repair_member_identity_verified_at.sql` to make staging whole again. Stack a new `ALTER` migration instead. A repair migration must be a no-op on both histories: `IF [NOT] EXISTS` for columns, and a `DO $$` block around any statement that names a column only one history has (PL/pgSQL parses a statement when it first runs, so a guarded statement never compiles where its column is missing). Prove it with a test like `internal/migrate/repair_integration_test.go`: `testdb.Bare` plus `migrate.UpTo` rebuilds the legacy shape, then `migrate.Up` must converge it.
- PKs are `gen_random_uuid()` (UUIDv4, core built-in since Postgres 13). The target DB is Postgres 17, so we do **not** use `uuidv7()` (Postgres 18+ only). Always include `down` so `goose down` works.

## Errors & Logging

- Wrap with context: `fmt.Errorf("doing X: %w", err)`. Don't discard errors.
- Wrap once, at the layer that adds context: the store wraps storage errors; handlers map them to a status code, never re-wrap.
- Return errors up the stack; only the handler decides the HTTP response.
- Always log 5xx errors in the handler using `slog.ErrorContext(r.Context(), ...)` before writing the error response. Never silently swallow internal errors.
- Use `slog.ErrorContext` / `slog.InfoContext` (context-aware variants) so request_id is included automatically.

## Config

- **Outgoing HTTP:** a URL from outside the server (an org admin, an issuer, a verifier) goes through `safehttp.NewClient` or `NewCheckedClient`. A service the deployment configures, which may be internal, uses `safehttp.NewTrustedClient`: a bare `http.Client` cannot reach a private address outside `DEV_MODE` (`cmd/api/egress.go`).
- A switch that weakens a check is refused in `requireProductionSettings` / `requireStrictWallet`. A setting that must be *present* belongs in `Config.CheckServing`: `cmd/migrate` and `cmd/seed` call `Load` without it.
- Read config/secrets from the environment via `internal/config`: `DATABASE_URL` is required (startup errors if unset); `LOG_LEVEL`, `LOG_FORMAT`, `LOG_SOURCE` are optional with defaults. Never hardcode ports, hosts, regions.
- Group packages by domain as the codebase grows.

## Testing

- `testing/slogtest.Run` validates custom `slog.Handler` implementations against the stdlib conformance suite.
- `net/http/httptest` for middleware and handler tests.
- `go test ./...` from `backend/`.
- **Integration tests** are tagged `//go:build integration` and need a real Postgres via `TEST_DATABASE_URL`; they `t.Skip` when it is unset, so the default `go test ./...` stays DB-free and green. They run against the real schema (`migrate.Up`) and the assembled router (`server.New`), faking only the IRMA daemon (the `auth.irmaRequestor` seam). `internal/testdb.Fresh(t)` provisions an isolated, migrated database per test (dropped on cleanup). It copies it from a template migrated once (`ybw_test_tmpl_<hash>`, named after `migrate.Fingerprint`), so a changed migration builds a new template and old ones stay on a local server until you drop them. Store-level tests live beside each store; full HTTP-flow tests live in `internal/integration`. Run them with `go test -tags=integration -race ./...`; for a local DB: `docker run --rm -e POSTGRES_PASSWORD=postgres -p 5432:5432 postgres:17-alpine` then `TEST_DATABASE_URL=postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable`. CI runs this as the tests of the `go` status check, with a Postgres container. Note these tagged files are not linted by the default `golangci-lint run` (which doesn't pass the tag).
- **`internal/integration`'s `env.login` cannot switch the authenticated caller.** Every call claims the one shared `disclosureToken`, and a session's idempotency key is that token, so `session.Store.Mint`'s `ON CONFLICT (idempotency_key) DO UPDATE` rotates the *first* user's session token and never touches its `user_id`. The `/claim` response body reports the second user (it is computed from the disclosure) while the cookie keeps resolving to the first, so the test silently keeps acting as whoever logged in first — it does not fail, it passes as the wrong caller. To swap callers, claim on a presentation id of that caller's own: `seedPresentation(t, pool, "presentation-"+email)` then `POST /api/v1/auth/session/<that id>/claim`. `internal/integration/mandate_test.go`'s `loginAs` is the helper.
- **No container runtime is not a reason to skip the integration job.** The zonky.io embedded-Postgres jars are a plain tarball of server binaries, so a sandbox without Docker can still get `initdb`/`pg_ctl`/`postgres`: `curl -sL -o pg.jar https://repo1.maven.org/maven2/io/zonky/test/postgres/embedded-postgres-binaries-linux-amd64/17.9.0/embedded-postgres-binaries-linux-amd64-17.9.0.jar && unzip -q pg.jar && mkdir -p pgdist && tar -xf postgres-linux-x86_64.txz -C pgdist` (swap `amd64`/`x86_64` for `arm64v8`/`arm_64` on ARM). Then `initdb -D pgdata -U postgres --auth=trust`, `pg_ctl -D pgdata -o "-p 55432" start`, and `TEST_DATABASE_URL=postgres://postgres@127.0.0.1:55432/postgres?sslmode=disable`. Worth the two minutes for any migration, because the bullet below is what a real server catches and `go test ./...` cannot.
- **Migration versions must be unique.** `goose.NewProvider` (`internal/migrate/migrate.go`) rejects a duplicate version while it collects the embedded FS, so it fails before any database round trip: `cmd/migrate` stops at once, and every integration test dies in `testdb.Fresh` before its body runs — the job goes red across packages your change never touched, each failure repeating the same `testdb: migrate ...` error. Out-of-order versions are fine (`WithAllowOutofOrder`); duplicates are not, and the `YYYYMMDDHHMMSS` prefix makes a collision easy when two branches land the same day and both reach for a round hour. Check it before reading test output: `ls internal/migrate/migrations/ | cut -d_ -f1 | sort | uniq -d`.
