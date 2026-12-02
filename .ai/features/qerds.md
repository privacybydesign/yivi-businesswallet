# QERDS — Qualified Electronic Registered Delivery Service

**Status:** local/dev implementation (stub provider). Not production-qualified.
**Regulation:** COM(2025) 838 Art 5(1)(i), 5(1)(m), 5(1)(n), 5(3), 6(1)(d), 6(1)(i), 6(1)(j); eIDAS (EU 910/2014) Art 43–44.
**Source refs:** `regulation/FEATURE_LIST.md`, `regulation/COM_2025_838_act.md`, `regulation/COM_2025_838_annex.md`.

---

## 1. What this is

The European Business Wallet must let owners **transmit and receive documents/data through a
qualified electronic registered delivery service** with confidentiality and integrity
(Art 5(1)(i)), keep a **transaction log** (Art 5(1)(m)), and expose a **dashboard for accessing,
storing and verifying** those communications (Art 5(1)(n)).

We do **not** become the Qualified Trust Service Provider (QTSP). `FEATURE_LIST.md` flags QERDS as
the scarcest capability (only two qualified NL providers) and central to the B2G
submission/notification obligations. The regulation requires the wallet to **integrate and support**
a designated QERDS (Annex §1), not to *be* one. So we integrate with an external qualified provider.

### The seam this mirrors

This is the same shape already solved for authentication. With Yivi, the daemon is the trust
service and our backend is the **requestor** talking to it over HTTP via `internal/irmarequestor`.
QERDS is the identical seam one level up:

```
Yivi (auth):   backend ──requestor──▶ irma daemon        (trust service)
QERDS:         backend ──client─────▶ QERDS provider API  (qualified trust service)
```

Everything learned building `irmarequestor` transfers: a thin typed client, an authenticator
interface as a config-swappable seam, a one-shot boot `Ping`, and correlate-by-provider-token
(never by our request-id — it does not exist on the provider's side).

---

## 2. Regulatory constraints that shape the design

A QERDS is not "send a message." eIDAS Art 44 requires the service to guarantee, **with legal
effect**: identification of sender and recipient before delivery, integrity protection, a
**qualified electronic timestamp** on send and on receive, and **evidence** of sending and
receiving that is tamper-evident and admissible.

Two consequences:

1. **The evidence is the product, not a side-effect.** Delivery evidence (the CS-15 events below)
   is what gives a message its legal effect. It is stored
   **immutable / append-only** — first-class business data, not an ops log. (Same philosophy as
   `internal/audit`, different purpose.)
2. **Recipients are resolved through a directory, not free text.** Art 6(1)(j) assigns each owner
   ≥1 **unique digital address**; Art 6(1)(i) requires an interface to the European Digital
   Directory. Sending is address→address, brokered by the provider.

Interop standards the implementing act will point at (not yet frozen — an implementing act was
flagged upcoming Sept 2025): ETSI **EN 319 522** ERDS family (REM / eDelivery), **AS4 (ebMS3)**
transport over the eDelivery network, **SMP/SML** for address resolution. Annex §1(2) mandates
open, royalty-free standards, end-to-end encryption, and mandatory interoperability — i.e. no
vendor lock-in. That is exactly why the provider is behind an interface.

---

## 3. Backend architecture

Two new packages, mirroring the auth split.

### 3.1 `internal/qerdsprovider` — external client (the `irmarequestor` analogue)

No domain logic. Talks to the partner QERDS provider. Contains:

- `Client` with the provider operations:
  - `Send(ctx, OutboundMessage) (SendReceipt, error)` — submit; returns provider ref + submission evidence.
  - `Fetch(ctx) ([]InboundMessage, error)` — poll for new inbound (fallback path).
  - `Evidence(ctx, providerRef) ([]Evidence, error)` — pull evidence for a message.
  - `ResolveAddress(ctx, identifier) (Address, error)` — directory lookup.
  - `Status(ctx, providerRef) (DeliveryStatus, error)`.
- A `RequestAuthenticator`-style seam. Providers differ (mTLS + OAuth2 client-credentials for AS4
  gateways vs bearer tokens for REST). Keep auth swappable by config, same reasoning that made
  `irmarequestor.RequestAuthenticator.Authorize(req) (body, headers, err)` body-level rather than
  header-level.
- A boot `Ping(ctx)` — resolve our own digital address / provider capability call. **Fatal** on
  failure, same as the Yivi readiness gate. Catches "will the provider accept what we'll send"
  (creds valid, our address provisioned, scheme reachable), which `depends_on` cannot.
- **Local `StubProvider`** — an in-process implementation of the same interface used in dev/test.
  Deterministic, generates plausible ERDS-style evidence with timestamps so the whole flow is
  exercisable offline. This is the QERDS equivalent of the `--no-auth` empty-token dev
  authenticator. Selected by config (`QERDS_PROVIDER=stub`).

The provider dependency is expressed as a **consumer-defined interface** in `internal/qerds`
(accept interfaces, return structs) — the concrete client/stub is injected at boot.

### 3.2 `internal/qerds` — domain slice (org-scoped)

Follows the layout conventions. This slice **needs a service** (unlike pure-CRUD `organization`)
because a send orchestrates store + provider client + evidence persistence + audit, with
cross-cutting rules — this is the `auth`-style "with-service" template.

```
internal/qerds/
  handler.go          HTTP: parse, authz-in-context, status mapping, respond.*
  service.go          orchestration: send flow, inbound intake, evidence reconciliation
  message_store.go    pgx CRUD for messages
  evidence_store.go   append-only evidence records
  address_store.go    org ↔ digital address mapping
  webhook.go          inbound push endpoint (provider → us), out-of-band auth
  status.go           delivery state-machine constants
  qerds.go            domain types + package sentinel errors
```

Routes register via the `Registerer` interface (`Register(*http.ServeMux)`) like every other slice.
Org-scoped routes compose `auth.RequireUser` → `organization.Handler.Authorize` → optional
`organization.RequireOrgAdmin`, and read the org via `organization.OrgFromContext`. Identity stays
central and slug-free.

- Sending / reading messages: member-or-admin (`Authorize`).
- Managing the org's digital address: admin (`RequireOrgAdmin`).
- The **webhook** endpoint lives **outside** the org-slug/session middleware chain (like health
  probes) and is authenticated out-of-band (HMAC signature / mTLS) — it is machine-to-machine
  (Art 6(1)(d) "automated interaction"), never session-cookie authed.

---

## 4. Data model (Postgres, goose migrations, gen_random_uuid PKs)

One logical table per migration (convention). Timestamps `timestamptz`, `camelCase` JSON at the
edge.

- **`qerds_addresses`** — `(id, org_id FK, address unique, is_default, provider_ref, provisioned_at,
  created_at)`. Art 6(1)(j) allows ≥1 address per owner, modelled as a set, but an org holds
  one: its ebcore id (§4.1).
- **`qerds_messages`** — `(id, org_id FK, direction ['outbound'|'inbound'], sender_address,
  recipient_address, subject, provider_ref unique, status, submitted_at, delivered_at,
  qualified_timestamp_send, created_at, updated_at)`. `provider_ref` is the correlation key into
  the provider — our request-id never exists on their side.
- **`qerds_attachments`** — `(id, message_id FK, filename, content_type, content_hash, size_bytes,
  content, storage_ref)`. Content is large and possibly E2E-encrypted ciphertext we cannot read —
  the store is **content-opaque**; the row holds the hash + integrity metadata. **Current MVP: bytes
  live inline in the `content` BYTEA column** (blob-column). `storage_ref` is reserved for a later
  object-storage backend (bytes elsewhere, referenced by the column) — the swap stays a code change
  behind the store interface, not a schema break. Uploaded over multipart on `POST .../messages`,
  streamed back via `GET .../messages/{id}/attachments/{attachmentId}` (org-scoped by join). Per-file
  / per-message / count limits are enforced in the handler.
- **`qerds_evidence`** — **append-only**. `(id, message_id FK, evidence_type, provider_ref,
  qualified_timestamp, raw_evidence bytea, verified_at, created_at)`. Never updated, only inserted.
  Backs the Art 5(1)(n) "access, store and verify" dashboard. `evidence_type` is one of the 13
  WE BUILD CS-15 §15.2 events (`qerdsprovider/events.go`: `submission_accepted` …
  `acceptance_rejected`), each with its EN 319 522 `ERDSEventId` (`ERDSEventID`). An unknown type is
  stored and shown as received. Migration `20261202120000` relabelled the four types used before
  (the one update this table had; `raw_evidence` untouched). Verifying evidence signatures and
  timestamps (§15.5) and the consignment modes wait on a WMP driver (YIV-524/525).

### 4.1 One address per org: its ebcore id (WE BUILD)

WE BUILD (CS-15 §6.1, §6.3; the EDD ADR's single identifier model) knows a company by one
identifier, its company number as an ebcore party id, `ebcore:iso6523:<ICD>:<id>`:
`ebcore:iso6523:0106:<KVK number>` for a Dutch company (0106 is the KVK Handelsregister's ISO
6523 code, `euid.icds`; `qerds.EbcoreAddress`). It has no extra addresses.

- Every org holds that one address, set at registration from its EUID, and
  `organizations.digital_address` is the same id. Bootstrap deposits the KVK attestation to it;
  the seed gives every demo org its own (`ensureOrg`).
- There is no API to add, change the default of or delete an address. Global `address`
  uniqueness (`ErrAddressTaken`) guards the inserts that remain.
- Migration `20261130160000` gives every existing Dutch org its ebcore id and removes its old
  slug addresses; contacts at those move to the id first. The old addresses are gone, so
  `Down` gives nothing back, and a message still sent to one is not delivered.
- Nothing checks the KVK number with KVK yet (YIV-622): on prod's `declared` register an org
  gets the ebcore id of the number its requester typed.
- Compose and a credential request take it as a recipient (`isPlausibleAddress`, which also
  takes an e-mail-like address for parties outside WE BUILD); delivery within the deployment
  finds the org by the address (`OrgByAddress`).

### Delivery state machine (`status.go`)

Outbound: `draft → submitted → accepted → delivered → read` with terminal `failed` / `expired`.
`qerdsprovider.OutboundStatus` derives it from a receipt's evidence: `delivery_confirmed` →
`delivered`; `retrieval_confirmed`/`acceptance_confirmed` → `read`; `delivery_expired` → `expired`;
any rejection, `delivery_failed` or `retrieval_timeout` → `failed`; anything else stays `accepted`.
The furthest status wins whatever the order, a failure over any progress.
Inbound: `received → read`. Transitions are idempotent (webhooks retry; dedupe on `provider_ref`).

---

## 5. Flows

### 5.1 Outbound (send) — asynchronous

1. Handler validates + persists the message (`submitted`) and audits, in one transaction
   (`database.InTx` + `audit.Record` on the same `q`).
2. Service resolves the recipient via the provider directory (`ResolveAddress`).
3. Service calls `qerdsprovider.Send`; stores the returned `provider_ref` + submission evidence.
4. Returns `submitted` immediately. **Do not block on end-to-end delivery** — QERDS delivery can
   take minutes to days. Evidence arrives later (webhook or poll) and advances the state machine.

If the provider call fails after the DB commit, the message sits in a retryable state — not lost.

### 5.2 Inbound (receive) — webhook preferred, poll fallback

- **Webhook push (preferred):** provider POSTs to `webhook.go`, authenticated out-of-band
  (HMAC/mTLS). Records the inbound message + delivery evidence (that evidence itself has legal
  effect — it proves *we* received it). Idempotent on `provider_ref`. A provider that pushes
  credential offers should send `fromParty` (the ebMS3 `From` PartyId it authenticated); without
  it a configured `QERDS_TRUSTED_OFFER_PARTIES` cannot be satisfied, so pushed offers are stored
  but never queued for the org to accept.
- **Polling fallback:** a background worker pulls new messages by address (a `cmd/` binary or a
  ticker, consistent with the migrate/seed-as-separate-service pattern). Simpler, no inbound
  network exposure, higher latency.

---

## 6. Standalone-service mode (Art 5(3))

The regulation **mandates** offering QERDS as a standalone service to EUDI-wallet users (sole
traders) without a full Business Wallet. The architecture already leans this way: the `qerds` slice
depends only on an *org* + a *digital address*, not the rest of the wallet. Keep that dependency
thin so a lightweight single-user org is a valid QERDS-only tenant. The send path must not reach
into unrelated wallet features.

---

## 7. Frontend

`src/api/` resource client + query hooks; `src/routes/` for inbox/outbox list, message detail with
an **evidence panel** (the "verify" half of Art 5(1)(n) — show qualified timestamps + the receipt
chain, allow export/validate), a compose flow with directory-backed recipient lookup and an
attachment picker (multipart upload, client-side size/count limits mirroring the handler), an
attachment list on the detail view with credentialed download, and address management in org
settings.

Because inbound delivery is automatic on the backend (poll worker / webhook push), the inbox does
not depend on the manual "Check inbox" action to surface a new message: the messages query
re-fetches on an interval (paused while the tab is hidden), and inbound messages no member has
opened yet show an unread count on the Inbox tab, in the sidebar, and as a marker on the row.
Unread state is org-wide: opening an inbound message moves it from `received` to `read`.

---

## 8. Config & deploy

Env-driven like everything else (`internal/config`):

| Var | Meaning | Required |
|---|---|---|
| `QERDS_PROVIDER` | `stub` (dev) or the provider driver name | no (default `stub`) |
| `QERDS_PROVIDER_URL` | provider base URL | when not `stub` |
| `QERDS_AUTH_TOKEN` | bearer / creds material | when the driver needs it |
| `QERDS_WEBHOOK_SECRET` | HMAC secret for inbound webhook auth; unset disables the push endpoint (404), which the API says out loud at boot | when webhook enabled, and when the poll interval is `0` |
| `QERDS_TRUSTED_OFFER_PARTIES` | AS4 parties whose credential offers are queued for the org to accept | when peering with an external AS4 party |
| `QERDS_TRUSTED_OFFER_SENDERS` | sender addresses whose credential offers are queued for the org to accept | when peering with an external AS4 party |
| `QERDS_INBOUND_POLL_INTERVAL` | background inbound sweep interval (`0` disables; boot fails if the webhook is off too, so inbound delivery is never manual-only) | no (default `30s`) |

Boot `Ping` is **fatal** (matches the Yivi readiness gate). `/readyz` stays DB-only.

---

## 9. Local test bench

There is **no single "QERDS-in-a-box"**. The standard splits into two layers, each with a real
bench:

- **Transport (AS4 / eDelivery):** the EU **eDelivery Conformance Testing Service** (GITB testbed)
  + **Domibus**, the Commission's open-source AS4 access point (self-hostable, self-test mode). This
  is a real local fake for the *plumbing*.
- **Evidence (ERDS/REM):** ETSI **EN 319 522 / 532**, conformance per **TS 119 524**, exercised at
  periodic **ETSI Plugtests** — no permanent public sandbox. This is why we validate the qualified
  evidence layer against a **partner QTSP sandbox**, not a generic one.

### Tiered strategy

```
Dev/CI:   qerdsprovider StubProvider (in-process)   ← offline, deterministic, default
   ↕      Domibus in Compose (AS4, `domibus` profile) ← proves transport plumbing
Staging:  partner QTSP sandbox                        ← real ERDS evidence + qualified timestamps
Prod:     partner QTSP production
```

Same three-tier shape as `irma-demo.*` → `pbdf.*`.

**Caveat:** the Stub/Domibus loop proves plumbing, **not** compliance. A green local loop must not
read as "QERDS done" — the evidence store and qualified-timestamp capture are only truly exercised
against a real QTSP sandbox.

### Domibus AS4 bench (opt-in dev Compose)

`compose.override.yaml` defines `domibus` + `domibus-mysql` (the EC/FIWARE reference images,
Domibus 4.0) behind a `domibus` **profile** so the default `npm run dev` is unaffected. Bring it up
with:

```
docker compose --profile domibus up -d       # Tomcat is slow under arm64 emulation
```

Admin console: `http://localhost:8090/domibus` (`admin` / `123456`). Point the backend at it with:

```
QERDS_PROVIDER=domibus
QERDS_PROVIDER_URL=http://domibus:8080/domibus/services/backend
```

The `qerdsprovider.DomibusProvider` driver speaks the WS-plugin SOAP (submitMessage /
listPendingMessages / retrieveMessage) and boot-probes the endpoint's WSDL. Its ebMS3 addressing
(`QERDS_DOMIBUS_*`) defaults to the parties in `backend/internal/qerdsprovider/testdata/pmode.xml`
(`domibus-blue` → `domibus-red`, service `bdx:noprocess`, action `TC1Leg1`). A different Domibus
deployment needs those vars aligned to its PMode.

**The bench is self-provisioning.** A fresh Domibus has no PMode and answers `EBMS:0010 PMode could
not be found`, so the `domibus-provision` Compose service waits for the WS plugin to be healthy and
uploads `testdata/pmode.xml` via the admin REST API (idempotent — re-runs on every `up`). It also
persists a **message filter** routing inbound to the WS plugin (`backendWebservice`): the image
ships three backend plugins (WS + JMS + FS) and, with no persisted filter, a *received* message
matches no backend and is dropped to `notification.unknown` — `listPendingMessages` then stays empty
and the recipient's poll never sees it. The live integration test provisions the same two things
itself (CI's Domibus starts unprovisioned). The
bundled `blue_gw`/`red_gw` sample certs **expired 2025-12-01**, which breaks the AS4 self-send two
ways. First, Domibus's own send-side cert validation; the `domibus` service turns that off via
`JAVA_OPTS` `-D` overrides (the image's entrypoint appends to `JAVA_OPTS`, so it survives a
recreate). Second — and not covered by any Domibus flag — the receive side's WSS4J
`SignatureTrustValidator` rejects a message *signed* by an expired cert (`CertificateExpiredException`
→ `EBMS:0005`/`EBMS:0004`), so submission was accepted and logged but the send never reached `SENT`.
The fix: `docker/development/domibus/gateway_{keystore,truststore}.jks` hold freshly-generated
`blue_gw`/`red_gw` certs (same aliases/password as the image, so `domibus.properties` is unchanged),
mounted over the image's expired ones. With those, the loopback completes end to end — sending side
`ACKNOWLEDGED`, receiving side `RECEIVED`. This proves AS4 transport plumbing, **not** qualified
compliance — the certs are self-signed and real qualified delivery keeps cert validation on.

### Two-gateway bench: a remote party sending in (`verid` profile)

The `domibus` profile above is a **loopback**: one gateway sending to itself. It
proves the transport, but it structurally cannot prove the case that matters for
onboarding an external issuer like ver.id — a message arriving from a party that
is not us. A loopback signs with our own key, and Domibus will not let a WS-plugin
submission claim a `From` party that is not the submitting gateway's own, so it
cannot be faked either.

The `verid` profile therefore adds a **second, independent access point** with its
own key, PMode and database, standing in for ver.id:

```
ver.id's side (simulated)                     our side
domibus-verid  (party verid_gw) ──AS4──▶ domibus (party blue_gw) ──▶ backend
  key alias verid_gw                       key alias blue_gw
domibus-verid-mysql                        domibus-mysql
```

```sh
docker compose --profile domibus --profile verid up -d
```

Both profiles are required: `verid` adds ver.id's side only; it
does not bring up our gateway. ver.id's console is on
`http://localhost:8091/domibus` (`admin` / `123456`).

**Send-only is structural, not conventional.** `verid_gw` appears under
`<initiatorParties>` and never under `<responderParties>`, in *both* PModes, so
neither gateway will push toward ver.id. `replyPattern="response"` means the AS4
receipt travels back on the HTTP response to ver.id's own POST — which is why a
send-only partner needs no inbound endpoint, no MSH TLS certificate and no
firewall hole. Do not "tidy" that party-list asymmetry away.

Three things make the second gateway a genuinely separate party rather than a
copy of ours:

- **Its own signing key.** `verid_keystore.jks` holds alias `verid_gw`, and
  `-Ddomibus.security.key.private.alias=verid_gw` selects it. Without that
  override the image would sign as `blue_gw`.
- **Mutual truststores.** Our `gateway_truststore.jks` gained `verid_gw`;
  `verid_truststore.jks` holds our `blue_gw`/`red_gw`. This is the certificate
  exchange a real onboarding performs out of band.
- **A dedicated network per gateway/database pair.** The Domibus Tomcat image
  resolves its datasource host as `mysql`, and two services cannot share that
  alias on one network. `domibus-verid` is therefore deliberately **not** attached
  to `default` — it sits on `verid-internal` (its own database) plus `as4` (the
  gateway-to-gateway leg). Attaching it to `default` as well would make `mysql`
  ambiguous and is the single easiest way to break this bench.

**Our gateway runs exactly one PMode.** `testdata/pmode.xml` carries the loopback
*and* ver.id as an initiator-only party; `pmode-verid.xml` is ver.id's side. That
merge is deliberate. The two used to be separate files with their own
provisioners, which meant two PModes competed for one gateway: `go test
-tags=integration ./...` parallelises across packages, so
`domibus_integration_test.go`'s `provisionDomibus` could strip `verid_gw` while
the two-gateway test in `internal/qerds` was mid-flight — that test then failed on
a 180s timeout with no usable diagnostic. Carrying the party in the shared fixture
costs the loopback nothing: it is initiator-only, so its endpoint is never
dereferenced, and its certificate is already in the `gateway_truststore.jks` that
CI mounts. Verified on a single gateway with `domibus-verid` unresolvable.

Drive it with `cmd/as4offer`, which submits a real credential-offer envelope
through ver.id's gateway:

```sh
cd backend
go run ./cmd/as4offer -recipient <org-slug>@qerds.localhost   -name 'Bewijs van inschrijving' -offer 'openid-credential-offer://?credential_offer=%7B...%7D'
```

What to check, in order — each row fails differently, so the first failing row
tells you where to look:

| Check | Where |
|---|---|
| ver.id's gateway accepted the submission | `as4offer` prints a message id |
| The AS4 leg completed | ver.id's console: message `SENT`/`ACKNOWLEDGED`; ours: `RECEIVED` from party `verid-qerds` |
| The WS plugin routed a foreign sender | ours: `listPendingMessages(finalRecipient=<org address>)` returns it (the message filter must be persisted) |
| The right org was resolved | `qerds_messages` row, `direction=inbound`, expected `organization_id`, `sender_address=verid@ver.id` |
| The trust gate let it through | backend log: queued, not "offer from untrusted sender not queued" |
| The offer reached the org | `credential_offers` row, `status=pending`, `source_message_id` set |
| The credential landed | after an admin accepts: `held_attestations` row, `source=qerds`, `sourceMessageId` set |
| No operator was needed to *receive* it | everything up to the queued offer with no browser session open (the background poller). Holding it is deliberately a human decision — see `.ai/features/attestations.md` §9.6 |

Two backend behaviours exist specifically for this path.

The first is the offer trust gate, which decides whose offers are **put in front of
an org admin to accept** rather than merely stored. It is two allowlists, ANDed, because the two sender
identities on an inbound message are not equally trustworthy:

| Env | Matched against | Who controls it |
|---|---|---|
| `QERDS_TRUSTED_OFFER_PARTIES` | ebMS3 `From` PartyId (e.g. `verid-qerds`) | the receiving gateway: it only accepts a message whose party is in its PMode and whose signature chains to that party's certificate |
| `QERDS_TRUSTED_OFFER_SENDERS` | the `originalSender` property (`addr@domain`, `*@domain`, `ebcore:iso6523:<icd>:*`, `*`) | the **sending** side — any party the PMode admits can claim any address |

So `QERDS_TRUSTED_OFFER_PARTIES` is the one that bounds who may put an acceptable
offer in front of an org admin; `QERDS_TRUSTED_OFFER_SENDERS` refines the decision within a party but
cannot make it. Each is **empty-trusts-everyone**, safe only while every sender is
an org on this deployment, and the backend warns at boot for each one that is
unset. A deployment peering with an external AS4 party must set both.

The second is `QERDS_INBOUND_POLL_INTERVAL` (default `30s`), which drains inbound
for every provisioned address on a ticker; without it inbound only arrives when an
org console polls, i.e. when a human has a tab open, and a pushed offer's
pre-authorized code can expire first.

The wallet-side half is covered by
`internal/qerds/verid_inbound_integration_test.go` (`//go:build integration`,
skipped unless **both** `QERDS_TEST_DOMIBUS_URL` and
`QERDS_TEST_VERID_DOMIBUS_URL` are set): ver.id submits through its own gateway,
`PollAll` drains ours, and the offer is attributed, gated and redeemed. It asserts
the gate sees the *verified* `From` party a real Domibus put on the message — the
one thing an offline test cannot check — and covers the negative branch: an offer
from a sender outside `QERDS_TRUSTED_OFFER_SENDERS` is stored but **not** redeemed.
The party half of the gate is unit-tested in
`internal/attestation/offer_sender_policy_test.go`, including the case that
motivates it: an unlisted party claiming an allowlisted `originalSender`.

**Still not qualified.** Self-signed certs, no QTSP, no qualified timestamps. This
bench proves two-party AS4 plumbing and the wallet-side receive path — nothing more.
Note also that `compose.override.yaml` disables Domibus's certificate-validation
checks; an environment that actually peers with an external party must turn those
back on, or it accepts messages signed by anything.

The `payload`/`value` `elementFormDefault`-unqualified reset (WS-plugin `submitRequest`) that the
offline marshalling tests pin was a real bug shaken out here. Coverage: `domibus_test.go` unit-tests
envelope construction + response parsing offline (runs in the default `go test`), and
`domibus_integration_test.go` (`//go:build integration`, gated on `QERDS_TEST_DOMIBUS_URL`) runs the
real round-trip — upload PMode, `Ping`, `Send`, assert Domibus accepts and returns a provider ref.
CI's `go` status check now runs a Domibus + MySQL service pair so that test executes on
every push; the **stub remains the config default** provider for dev/CI unit runs.

### What this branch implements

- **Backend:** `qerdsprovider` interface + `StubProvider` + `DomibusProvider`, the `qerds` domain
  slice, migrations, org-scoped routes, boot `Ping`, and the inbound webhook.
- **Frontend:** inbox/outbox list, message detail with the delivery-evidence panel, compose flow,
  and digital-address management (`src/api/qerds*`, `src/routes/qerds*`).
- **Dev bench:** the Domibus `domibus`-profile Compose services above.

Attachments are implemented end-to-end (multipart upload, content-opaque blob-column storage,
org-scoped download; threaded through the provider seam — stub loopback + Domibus ebMS3 payloads).

Follow-ups: the partner QTSP driver + sandbox integration, object-storage backend for attachments
(behind the unchanged store interface), inbound Domibus multi-payload extraction, and the European
Digital Directory (SMP/SML) lookup.

---

## 10. Address resolution & the interim address book

The recipient's digital address is discovered, in the target state, via the **European
Digital Directory** (COM(2025) 838 Art 10) — a Commission-run registry keyed on the owner's
**EUID** (BRIS / Company Law Directive 2017/1132), resolved through eDelivery-style dynamic discovery
(SMP/SML). That directory does not exist yet (specs pending implementing acts), so `ResolveAddress`
stays an abstract seam and, in the meantime, the wallet uses:

- **A per-org address book (`qerds_contacts`)** — save recipients (name → digital address) and reuse
  them in Compose via a datalist picker. This is the interim stand-in for the directory.
  A contact's optional EUID goes through `euid.Parse` and is stored in the written form; a
  bad one is `400 invalid_euid` (see `.ai/features/wallet-bootstrap.md`).
- **The partner QTSP's own addressing + REM/eDelivery interoperability** for actual routing.

When the European Digital Directory arrives it becomes one more resolver behind `ResolveAddress`
(explicit address → contacts → directory), with no domain/UI churn. Reachability during the
transition is limited to recipients already on an interoperating registered-delivery network — the
UI must not imply EU-wide coverage that doesn't exist yet.

## 10a. Export

Messages, their evidence chain, attachments, addresses and contacts are one section of
the data-portability bundle (`GET /orgs/{slug}/export`, [`export.md`](./export.md)).
Two things there constrain this slice. Each message's evidence is packaged as an
**ASiC-E** container (ETSI EN 319 162) holding the raw blobs **byte-for-byte** plus an
index binding each to its qualified timestamp — re-encoding evidence destroys the
timestamps' effect, so `Evidence.Raw` must stay exactly what the QTSP returned, all the
way from `insertEvidence` to the container. Nothing in the export is dropped for its
size, evidence included. `ProviderRef` on messages, addresses and evidence is exported
deliberately: it is what lets a receiving system correlate with the QTSP's own records.

## 10b. WMP driver toward a QTSP (CS-15): spike decisions (YIV-524)

WE BUILD's four-corner model puts the wallet (C1) behind its own QTSP (C2) over CS-15: the
Wallet Messaging Protocol (WMP) with MLS end-to-end encryption. Only QTSPs speak AS4 to each
other (CS-16). Today the wallet is its own AS4 access point (C1 and C2 at once). Checked on
2026-12-02 against go-wmp v0.17.0 and the CS-15 spec.

**go-wmp** (`github.com/sirosfoundation/go-wmp`, BSD-2, Go 1.26, deps: gorilla/websocket and a
JSON-schema validator) is the WMP library to build on.

- `pkg/wmp/qerds.Send` is a complete **send**: session create (mTLS or the per-request proof),
  recipient and KeyPackage resolve, MLS group create, `wmp.message.deliver` with the content
  signature and the `x509_chain` identity assertion, then polling the evidence repository. Its
  evidence event types are the CS-15 names this slice stores (`qerdsprovider/events.go`).
- It has **no receive profile**. Taking messages in (a session with our own QTSP, publishing
  KeyPackages, joining from a Welcome, decrypting, `wmp.message.ack` → `retrieval_confirmed` /
  `acceptance_confirmed`) is ours to build on `pkg/wmp` and `pkg/wmp/mls`.
- It does **not verify evidence**. Checking the notification's JWS and `x5c` against the trusted
  list, the RFC 3161 token, the content hash and the record's JAdES seal (CS-15 §15.5) is ours.
  That is YIV-527 point 2.
- `pkg/wmp/evidence.go` still carries an older event list (`delivered`, `retrieved`, …) next to
  the CS-15 names its `qerds` package uses. Use the `qerds` package's names.

**MLS engine.** go-wmp brings none (`qerds.GroupProvider`; `mls.NoopMLSHandler` is passthrough,
not encryption). Candidate: `github.com/thomas-vilte/mls-go` (MIT, pure Go, RFC 9420, X.509
credentials, interop-tested against mlspp and OpenMLS). It is a one-person project, so pin it and
keep it behind `qerds.GroupProvider`, where another engine can replace it.

**Where the keys live.**
- The MLS **signature** key is the subscriber-certificate key (CS-15 §8.4: WSCA, QSCD or HSM).
  It only signs, so the WSCA can hold it, as it does the holder keys.
- The MLS **HPKE** keys (KeyPackage init keys, leaf encryption keys) and the group epoch secrets
  must decrypt, and the WSCA only signs. They live in the backend, encrypted at rest under the
  deployment KEK, like `internal/wsca/store.go` keeps the activation secret.

**Attachments and evidence.** The QTSP only sees ciphertext. The wallet decrypts on receipt and
stores attachments as today. What `qerds.Sent` returns (the outer `Content`, its `Signature` and
the `Plaintext`) must be kept as long as the evidence, since the content hash in every evidence
record is over that content object. Without it the evidence cannot be verified later.

**Domibus.** Stays, as a second driver behind the existing `QERDS_PROVIDER` switch: the ver.iD
exchange runs over it today, and the two-gateway bench (§9) is the only end-to-end test of the
QERDS slice. A `wmp` driver is added next to it, not instead of it.

**Which QTSP.** Not chosen yet (YIV-298, §11). Everything above holds for any CS-15 QTSP; the
driver needs only its endpoint and our subscriber certificate from it.

**QTSP sandbox.** None found. No public CS-15 endpoint is listed by WE BUILD (wp4-qtsp-group,
wp4-architecture) or SIROS (go-wmp's `relay` and examples carry no evidence). A CS-15 QTSP is
reached through WE BUILD (YIV-518). Until then a local stand-in on go-wmp's server side is the
only way to test, and SIROS' `wmp` repo has test vectors (`vectors/`) for the wire format.

**Follow-up work** (not yet issues):
1. `wmp` driver, send side, on `qerds.Send` with mls-go behind `GroupProvider`.
2. `wmp` driver, receive side: session, KeyPackages, Welcome, decrypt, ack.
3. Evidence verification (YIV-527 point 2), with the kept `Sent` content.
4. A local CS-15 QTSP stand-in for tests, until WE BUILD gives a sandbox.
5. Onboarding at the QTSP (YIV-525): CSR from the WSCA key, subscriber certificate.

## 11. Open questions / follow-ups

- Which NL QTSP to partner with (drives the concrete `qerdsprovider` driver + auth shape).
- Attachment storage backend: shipped as a blob column (MVP); revisit object storage (`storage_ref`)
  once real payloads / E2E ciphertext land and the inline-BYTEA footprint becomes a concern.
- European Digital Directory (SMP/SML) integration for cross-border address resolution (replaces the
  interim contacts address book as the primary resolver).
- Multi-replica inbound: webhook idempotency store vs the daemon-style single-replica assumption.
  `qerds.Service` serialises its own inbound drains, so the console `Poll` and the background
  `PollAll` cannot both consume one message id within a process; nothing serialises two replicas.
- Frontend evidence-verification UX (validate qualified timestamps client-side vs server-side).
