# Qualified-signing ceremony (RP-centric SCA over CSC + OID4VP)

Status: **implemented** (backend + gated frontend). Builds on the CSC provider settings
(`internal/csc`, `.ai/features/qtsp-signing-demo.md`). The business wallet acts as the
**RP-centric Signature Creation Application (SCA)** driving a remote QTSP's CSC API v2 to
create a qualified electronic signature over a PDF (PAdES).

> **The default provider is now the wallet itself.** An organisation that connected nothing
> signs with the built-in signing service, whose authorization is a Yivi disclosure
> (`.ai/features/yivi-signing.md`, which also covers the signing API). This document describes
> the ceremony as the client of any CSC provider; where it says the wallet step needs an EUDI
> reference wallet, that is the reference QTSP behind `--profile signer` only.

## Who does what

The QTSP reference implementation is **backend-only** and owns the wallet ceremony: on
`/oauth2/authorize` its authorization_server starts an **OID4VP** presentation at a verifier
and renders the QR the wallet scans. We are the **client**: we compute the document hash,
launch the browser at the QTSP's authorize URL, catch the redirect back, exchange the code,
call `signHash`, and assemble the signed PDF. We never talk to the verifier directly and the
QTSP never sees the document — only its hash.

## The two-ceremony model (a hard constraint, not a choice)

PAdES SignedAttributes embed a hash of the **signing certificate** (ESS `signingCertificate`),
so the document hash depends on the cert — which must therefore be known **before** the
hash-bound `authorize`. But fetching the cert (`credentials/info`) needs a token, which needs
a ceremony. So signing is split:

1. **Link credential** (once, `POST /orgs/{slug}/signing/credential/link`): a `scope=service`
   ceremony → `credentials/list` (auto-issues if none) → `credentials/info` → cache the
   credential id + certificate + chain per (org, user) in `signing_credentials`.
   The row records the provider it was linked at (`provider_base_url`): after the org
   changes provider the old credential no longer counts and the signer links again.

A signee reads the document on the page they sign it from, not in another tab: the
external signing page shows it beside the buttons, and a member's "To sign" entry opens
it in a viewer whose footer holds Sign and Decline (`routes/signing-document-viewer`,
pdf.js). Members read it from `GET /orgs/{slug}/signing/requests/{id}/preview`, external
signees from `GET /signing/external/{token}/document`; both serve the document as it
stands, with the signatures made so far.
2. **Sign a document** (per doc, `POST /orgs/{slug}/signing/requests`): prepare the PDF against
   the cached cert to get the hash → `scope=credential` `authorize` binding that hash (SCAL2)
   → token → `signHash` → embed. One wallet scan per document.

## SCAL2 = the OAuth authorize (no separate `credentials/authorize`)

This reference impl folds the SCAL2 credential authorization into `/oauth2/authorize`
(`scope=credential` + `hashes`/`hashAlgorithmOID`/`credentialID`/`numSignatures`, **PKCE
S256 mandatory**). The resulting access-token **JWT is the SAD** — `signHash` re-validates the
request against its claims. There is no `credentials/authorize` call and no separate SAD.

## PAdES: single parked-goroutine pass (`internal/signing/pades.go`)

The signature is produced remotely *after* a minutes-long wallet ceremony, so it cannot be a
synchronous `crypto.Signer.Sign` callback. Instead `StartSign` runs **one** `digitorus/pdfsign`
pass in a goroutine whose `crypto.Signer.Sign` **publishes the ByteRange digest** (which we bind
into `authorize`) and then **blocks** until the QTSP signature arrives via the callback, at
which point the pass completes and embeds it. Because there is exactly one pdfsign pass, `pkcs7`
stamps the CMS `signingTime` once — so **no library patch/vendor is needed** (an early
alternative, a deterministic-time double-run, would have required patching `pkcs7`). Proven by
`TestPAdESExternalSigningProducesVerifiablePDF` (`ValidSignature=true`). Scope: **PAdES-B/B-T**;
B-LT/B-LTA (validation data, archival timestamp) need a separate DSS augmentation seam.

## Packages & routes

- `internal/signingprovider` (leaf): CSC-v2 + OAuth2 client + a `StubProvider` (local EC key +
  self-signed cert) that makes the whole ceremony testable with no network/wallet. Errors are
  redaction-safe (status code only; never URL/token/body).
- `internal/signing` (org slice): the link + sign flows, an **in-memory session manager**
  (parked goroutine + prepared PDF, bounded by `SessionTTL`), the store (`signing_credentials`,
  `signing_requests`), and the handlers.
- Routes: `GET …/signing/availability` (member-safe: CSC configured&&enabled), `GET …/signing/credential`,
  `POST …/signing/credential/link`, `POST …/signing/requests`, `GET …/signing/requests/{id}`,
  `GET …/signing/requests/{id}/document`; plus the **central** `GET /api/v1/signing/callback`
  (the fixed OAuth redirect target, correlated by an unguessable `state`, no session).
- Audit: `signing.credential_linked` / `.requested` / `.completed` / `.failed` — kept **out** of
  the notifications catalogue (metadata is document-related).
- Frontend: the `/{slug}/signing` page (link + upload → authorize QR handoff → poll → download),
  surfaced as a "Sign documents" sidebar plugin gated on `signing/availability`.

## Constraints & limitations (accepted for this capability)

- **Wallet/verifier:** the QTSP authorize step requests an **mdoc PID** (`eu.europa.ec.eudi.pid.1`)
  via the **public EUDI verifier** (`verifier-backend.eudiw.dev`) — it does **not** reuse our
  Yivi/SD-JWT login wallet. Exercising the ceremony end to end needs an **EUDI reference wallet
  with a dev PID** and the `--profile signer` stack running.
- **In-memory sessions:** an in-flight signing session (goroutine + prepared PDF) lives in memory
  — it does not survive a backend restart and assumes a single API instance. Fine for a demo;
  a durable/multi-instance version would persist the prepared state and reconcile the callback.
- **`DefaultRedirectURI`** (`http://localhost:8080/api/v1/signing/callback`, matching the AS
  client registration) is the fallback used when `SIGNING_REDIRECT_URI` is unset; a deployment
  behind another host sets that variable to its own public callback (validated as an absolute
  http(s) URL at boot, like `APP_BASE_URL`).
- Sign algorithm is ECDSA-P256 / SHA-256 only (the reference QTSP's supported set).

## Running it locally (verified end to end against a real EUDI wallet)

1. `docker compose --profile signer up --build` — brings up the app plus the QTSP resource
   server (`:8085`) and authorization server (`:8084`). First run only: if `qtsp-authz` fails
   with "table doesn't exist", `docker compose --profile signer down -v` once and up again (the
   Spring OAuth schema loads only on a fresh `signer-mysql` volume).
2. `.env` needs `CSC_ENCRYPTION_KEY` (`openssl rand -hex 32`) or the org can't save the client
   secret.
3. In **Settings → Signing**, use the sample preset and set:
   - **base URL `http://qtsp-signer:8085`** (NOT `localhost:8085` — the backend calls it
     server-side from its container),
   - client id `yivi-business-wallet`, client secret `yivi-business-wallet-demo-secret`, enable.
4. Install the **EUDI reference wallet**, get a dev **PID**. Add the EUDI verifier's RP trust
   anchor to the wallet if prompted (`certificate_of_issuers/PIDIssuerCA02-EU.cacert.pem` from
   the reference repo). **Yivi does not work here** — it rejects that CA's mdoc EKU and lacks an
   mdoc PID.
5. **Sign documents** page → link the credential (one scan) → upload a PDF → scan → download the
   signed PDF.

### Local-Docker gotchas baked into the compose (each was a real failure while bringing this up)

- **Plain http and private addresses** work only with `DEV_MODE`: elsewhere a provider an org
  connects is called over https at a public address. `SIGNING_OAUTH_ISSUER_INTERNAL` is exempt.
- **CSC base URL** must be the container name `qtsp-signer:8085`, not `localhost` (backend calls
  it server-side).
- **`VERIFIER-DOMAIN` / `WALLET-SCHEME` / `INTENDED-USE-ID`** are passed to `qtsp-authz` as
  **Spring command-line args**, not `environment:` — Docker Compose silently drops env var
  names containing hyphens.
- **`INTENDED-USE-ID` is mandatory** (`TEST-01` on the public verifier): the EUDI verifier
  rejects an `InitTransaction` naming no registration certificate with `400
  MissingRegistrationCertificate`, which the AS surfaces only as `[Error 400] ... Invalid
  error message content` (its sanitiser drops the JSON body) and the user sees as "Unable to
  reach the authentication service". Needs the authz image built from upstream `4f9b14d`+.
- **OAuth issuer host split**: the browser reaches the AS at `localhost:8084` (the authorize
  URL) but the backend reaches it at `qtsp-authz:8084` (the server-side token exchange), so
  `SIGNING_OAUTH_ISSUER_INTERNAL` overrides only the backend's token-exchange host. Empty in
  production, where the QTSP is one URL for both.
- **`client_id` in the token body**: the reference token endpoint requires `client_id` as a form
  field even with `client_secret_basic`; `signingprovider.ExchangeToken` sends it in both.
- **Authorize `hashes` are base64url**, `signHash` hashes are standard base64 (the token claim
  the AS re-encodes to). Same digest, two encodings — mixing them 500s the AS.

## Verifying a signed PDF

The produced PDF is a detached CMS/PAdES signature (`/Type /Sig`, `/ByteRange`,
`/SubFilter /adbe.pkcs7.detached`). To check one:

- **`pdfsig file.pdf`** (poppler): shows the signer (the PID identity), signing time, SHA-256,
  and "Signature is Valid".
- **Adobe Acrobat** Signatures panel — valid signature, but "signer's identity is unknown".
- **`digitorus/pdfsign/verify`** — the programmatic check `pades_test.go` uses.

**Expected: "certificate issuer is unknown" / "not trusted".** The demo QTSP self-signs the cert
(the EJBCA-free path), so it is not a qualified cert in the EU Trusted Lists / Adobe AATL — this
is the "plumbing, not qualified compliance" line made concrete. A real production QTSP issues a
cert that chains to an EU trust list, and the same signature would validate as trusted/qualified.

### Follow-ups
- The signature subfilter is `adbe.pkcs7.detached` (a widely-accepted CMS detached signature).
  For strict PAdES-baseline badging, switch pdfsign to the `ETSI.CAdES.detached` subfilter.
- A hosted deployment sets `SIGNING_REDIRECT_URI` to its own public callback (the QTSP must have
  that URL registered). `SIGNING_OAUTH_ISSUER_INTERNAL` stays a local-Docker convenience — needed
  only when the browser-facing issuer and the backend's server-side token-exchange host differ;
  a deployment where the QTSP is one URL for both leaves it empty.

See also `.ai/features/qtsp-signing-demo.md` (the hosted QTSP + `--profile signer`, incl. the
authorization_server) and `internal/csc` (per-org provider settings).

## Co-signing (multiple signers + recipient delivery)

The single-signer ceremony above is the building block; a **request** is now an org-level
co-signing object.

- **Model.** `signing_requests` carries `created_by`, the `original_document`, an accumulating
  `signed_document`, a `signing_mode` (`parallel`/`sequential`), a recipient
  (`recipient_channel` none/qerds/email + address/name/message) and a `delivery_status`.
  `signing_request_signers` holds one row per selected member (`sign_order`, per-signer `status`).
  Each member signs with **their own** linked credential — the PK on `signing_credentials` is
  still `(org, user)` — so the finished PDF carries **N qualified signatures**, applied
  incrementally (`pades_multisig_test.go` proves two incremental signatures both verify).
- **Order.** *Parallel* = any order; *sequential* = ascending `sign_order`, and a signer's turn
  is only offered once every lower-order signer has signed (`ListPendingForUser` /
  `Service.checkTurn`). **"Parallel" is not simultaneous:** incremental PAdES appends to a specific
  base document and cannot merge concurrent signatures, so an in-memory **per-request in-flight
  lock** (`Service.acquire`/`release`) serialises the actual signing passes either way.
- **Flow.** `POST /requests` (member) creates the request (validates signers against the member
  directory, stores the PDF); `POST /requests/{id}/sign` (member, must be a pending signer whose
  turn it is) runs *that signer's* ceremony over `GetLatestDocument` (signed ?? original);
  `finishSign` writes the new bytes + marks the signer signed, and when all have signed marks the
  request completed and **delivers** it.
- **Delivery.** On completion the finished PDF goes to the recipient over the chosen channel:
  `email` reuses `email.Service.SendSignedDocument` (a new `signed_document` mail Kind + the new
  `mailer` attachment support — `multipart/mixed`); `qerds` reuses `qerds.Service.Send` with the
  PDF as an attachment from the org's default QERDS address. Delivery is best-effort — a failure
  leaves the request `completed` with `delivery_status=failed`, surfaced in the history, not fatal.
  A fourth channel, `signers`, names no recipient: `deliverToSigners` mails the PDF to every
  signer, once per address (a member's address comes from the member directory, so one who has
  left the organisation gets no copy). One failed send fails the delivery as a whole. It is the
  wizard's default; the API's and the form's default stays `none`.
  The `signing` slice stays decoupled via consumer interfaces (`memberDirectory`,
  `documentDeliverer`) implemented by adapters in `cmd/api` (`signing_adapters.go`).
- **UI.** The Sign page is tabbed: **To sign** (documents awaiting me → run my ceremony),
  **New request** (upload + member multi-select + order + recipient), **My credential** (the
  once-off link, moved out of the per-document flow). The **History** tab (styled like the
  settings tabs) lists requests, cursor-paginated, with per-signer + delivery status: the org's
  for an admin, their own for anyone else (see "The requester's side" below).
- **Signer notifications.** Each selected signer is e-mailed that a document awaits their signature
  (`email` Kind `signature_requested`, linking to the signing page) via the `signerNotifier` seam
  (adapter in `cmd/api`). Parallel mode notifies every signer at create time; sequential mode
  notifies only the first, then the next signer as each turn completes (`finishSign`). Best-effort:
  a mail failure never blocks create or advance.
- **Audit + subscriptions.** Adds `signing.signed` and `signing.delivered` alongside
  `signing.requested`/`.completed`/`.failed`. The lifecycle events `signing.requested` /
  `.completed` / `.failed` are a subscribable **`signing` group** in the notifications catalog
  (`internal/notifications`), so admins can also be notified over their configured channels — safe
  because that metadata is the org's own filename/mode/status, never a disclosed identity.
- **Still in-memory/single-instance:** the active ceremony (parked pass + reservation) lives in
  memory; only the between-signers document is persisted. An abandoned ceremony frees its lock at
  `SessionTTL` without failing the request, and a signer can reclaim their own stale slot at once.

## External signees (a signer who is not an org member)

A signer no longer has to be someone in the organisation. Per signer, the requester picks
**internal member** or **external signee** (name + e-mail), and one request may mix both.
An external signee signs with **their own EUDI wallet**, through the same two ceremonies a
member runs — so the finished PDF carries one incremental PAdES signature per signer
regardless of kind.

- **Model.** Both signing tables lost the "a signer is a row in `users`" assumption
  (`20260810120000_signing_external_signees.sql`). `signing_request_signers` has a surrogate
  `id` primary key and a **nullable** `user_id`, plus `external_email` / `external_name` and
  the *hash* of the signee's invitation token; a `CHECK` keeps a row to exactly one kind, and
  two partial unique indexes keep the old "one row per member per request" guarantee while
  adding "one row per address per request". `signing_credentials` is re-keyed the same way, so
  an external signee's linked credential lives under `(org, lower(external_email))` — the
  `subject` type in the store is what names either kind, and it is deliberately unexported so a
  caller cannot address a credential row without going through a signer.
- **The signer row id is what addresses a signer.** `checkTurn`, `reserveSign`,
  `RecordSignature` and `FailRequest` all key on it rather than on a user id, which is what
  makes the parallel/sequential turn logic and the per-request in-flight lock work unchanged
  for a mixed set of signers. `ListPendingForUser` still joins on `user_id` (a member's "to
  sign" list), and its lower-order check counts external signers too, so a member queues behind
  a pending external signee exactly as behind another member.
- **The way in is a tokenised link, no session.** `IssueExternalToken` mints a 32-byte token
  (only its SHA-256 is stored, same construction as an org invitation) with an
  `ExternalInviteTTL` (30 days) expiry, and it is issued **when the signee is actually asked** —
  at create time in parallel mode, when their turn comes in sequential mode — so a third-in-line
  signee has no live link until it is their turn. The unauthenticated routes
  `GET|POST /api/v1/signing/external/{token}[/document|/credential/link|/sign]` each resolve
  that token to one signer row and read nothing else from the caller (the same posture as
  `GET /invite/{token}`). Signing does **not** delete the token: the ceremony returns the signee
  to that link and it is where they see their signature landed and can re-read what they signed.
  Replay is stopped by their signer status (`ErrAlreadySigned`), and re-linking a credential is
  refused once they have signed, so a stale link cannot swap the certificate that subject would
  sign a later request with.
- **Data minimisation.** `ExternalView` is deliberately narrower than `Request`: the signee is
  outside the organisation, so they get who is asking, the document name, their own status and a
  signed/total count — never the other signers' names or addresses.
- **Notification.** The invitation reuses the existing `signature_requested` mail Kind; only the
  `signingUrl` differs (their `/sign/{token}` page instead of the org's signing page), so there
  is no new mail copy to translate. Best-effort, like the member notification.
- **UI.** The create form's signer picker is an **ordered list** (that order is the sequential
  signing order) fed by a per-signer *internal member / external signee* choice. The external
  signee's own page is the public route `/sign/:token`: review the document, link a certificate
  once, then sign.

## Signature & paraph placement (where a signer's marks land)

Every signature above is **invisible** — a `/Rect [0 0 0 0]` widget, cryptographically complete
and visually absent. A real document usually wants a signature block per signee at a fixed spot
and their initials (a *paraph*) on each page. Per signer, the requester now places both, and the
signing pass renders them.

- **Model.** `signing_signer_placements` (`20260810140000_…`) holds one rectangle per row:
  `(signer_id, kind, page, x, y, width, height)`. `kind` is `signature` (**at most one per
  signer** — a partial unique index says so, because a PAdES signature dictionary carries exactly
  one appearance) or `paraph` (**at most one per page per signer**). "A paraph on every page" is
  expanded by the requester into one row per page, so the table stays flat and nothing downstream
  has to interpret a shorthand. The rectangle is in **PDF user-space points, origin bottom-left** —
  the space pdfsign's appearance rectangle is in, so the conversion from viewer coordinates happens
  exactly once, in the browser, which is the only place that knows the zoom, the page rotation and
  the crop box.
- **Validation, at create time.** `readGeometry` (`placement.go`) replaces the old `validatePDF`:
  it parses the upload, reports every page's visible box (CropBox else MediaBox, inherited through
  the page tree — digitorus/pdf ships that walk commented out) and doubles as the upload check.
  Being the upload check is what bounds it: what it refuses is what cannot be uploaded at all, so
  it refuses a page with **no area** and not merely a small one. Whether a mark fits is a question
  about the mark, and refusing the document would reject it over a page nobody is placing anything
  on. `validatePlacements`
  then refuses a page the document does not have, a rectangle outside the page, one below
  `minPlacementSize` (8 pt), a second signature block or a second paraph on a page. Nothing
  constrains the *sign* of a rectangle, in Go or in the table: a page whose crop box starts below
  the origin puts every rectangle on it in negative coordinates, and containment in the page box
  is the whole rule. A
  placement is **refused, not clamped**: it is where a person pointed at a rendering of *this*
  document, so a value off the page means the two disagree, and quietly moving the signature
  somewhere else is the one outcome nobody asked for. Placement stays optional as a whole — no
  placements means the invisible signature that every signature was before this existed.
- **Both marks are our own stamps; the signature stays invisible.** A signer's signature block and
  their paraphs are all drawn by `stamp.go` as printable, locked `/Stamp` annotations in one
  incremental revision appended **immediately before** that signer's pdfsign pass. Being inside the
  ByteRange their signature covers is what makes both attributable: editing one invalidates that
  signature (`TestStampedParaphIsCoveredByTheSignature`, `TestSignaturePlacementBecomesAVisibleStamp`).
  The PAdES signature itself is left **invisible** — `sign.Appearance` at its zero value, so the
  widget is `/Rect [0 0 0 0]` — while `Info.Name` still carries the certificate common name into the
  signature dictionary's `/Name`. The signature block draws three lines (`signatureLines`):
  `Electronically signed by:`, the common name reordered to `Surname, given names` (`reorderName`, a
  last-space heuristic that leaves a one-word name alone), and `at date: <server-local time>`. A
  paraph draws the initials (`paraphText`). Both use Times-Roman in ballpoint blue so every mark on a
  page reads as one hand.
- **The appended section has to match the document's own.** `appendRevision` writes a classic
  cross-reference table for a table-indexed document and a cross-reference **stream** for a
  stream-indexed one (`rdr.XrefInformation.Type`): a table appended to an xref-stream file would
  leave a reader that found it first with no way into the object streams the previous section
  indexes. `TestParaphStampMatchesTheDocumentsXrefKind` covers both.
- **Why the signature is invisible: pdfsign's visible-appearance path has an unsafe page rewrite.**
  pdfsign rewrites the signature's page only when `Appearance.Visible` (`createIncPageUpdate`,
  reached from `sign/sign.go`), and that rewrite runs every page entry through `pdf.Value.String()` —
  a debug formatter that renders a stream as `<<…>>@offset` and a PDF string through `strconv.Quote`,
  and that writes every reference (and the page object) at generation `0`. So a page carrying
  `/Metadata`, `/Thumb`, the `/LastModified` + `/PieceInfo` pair InDesign writes, or an object at a
  reused (higher-generation) number would come back unparseable, blank, or gone from the tree — *with
  a signature that still verifies*. Keeping the signature invisible means pdfsign never touches a
  page, so all of that is unreachable, and the normalisation machinery this once needed (droppable
  page entries, generation-0 refusals, `pageNeedsNormalising`) is gone.
- **Our own page rewrite carries every page.** `stamp.go` rebuilds a page dictionary key by key
  (digitorus/pdf resolves as it reads and hands back no raw object) with `writeValue`, which emits
  only valid PDF and never `Value.String()`: it tells a reference from a direct value the one way
  digitorus/pdf allows — comparing the resolved value's `GetPtr()` with its container's — and writes
  the reference rather than what it points at. `rewritePage` keeps the page's own object number and
  generation (`incrObject` carries it, `pdfRef` preserves each reference), so a producer that reuses
  object numbers is preserved exactly. The upshot is that a page which used to be refused now simply
  **signs** (`stamp_test.go`: `TestSignatureBlockKeepsAnAwkwardPageReadable`,
  `TestSignaturePageEntryPdfsignCouldNotEmitSurvives`, `TestSignaturePageWithAReusedObjectNumberSigns`,
  `TestParaphOnlyPageKeepsItsEntries`, `TestDirectAnnotationOnTheSignaturePageSurvives`,
  `TestReusedAnnotationOnTheSignaturePageSurvives`; `testpdf_test.go`'s `objectGens` builds the
  reused-number cases).
- **The paraph's font states its encoding.** Times-Roman with no `/Encoding` reads the content
  stream's bytes in Adobe StandardEncoding, where the UTF-8 of `Ünal` draws as a macron plus a
  notdef. The font declares `/WinAnsiEncoding` and `winAnsi` transcodes to it, with `?` for a
  character it has no place for; the box is measured in the bytes that are drawn, not the runes
  they came from. The annotation's `/Contents` is a PDF *text* string, a different encoding again,
  so it is written UTF-16BE (`pdfTextString`) and carries a name in any script.
- **Accepted cost, stated plainly.** A signer with paraphs adds **two** revisions instead of one,
  and the extra one is not itself a signing operation. Earlier co-signatures stay cryptographically
  valid (the revision is appended after their ByteRange, `TestCoSigningWithPlacementsKeepsBothSignaturesValid`),
  but a viewer that lists changes since a signature will name it. Getting a paraph into the *same*
  revision as the signature would mean patching pdfsign, whose `SignContext.addObject` is
  unexported — the one thing this capability has so far avoided. This is also the answer to the
  design question the issue left open: a paraph is **attributable** (inside that signer's signed
  bytes) rather than being a second cryptographic signature of its own.
- **UI.** `routes/signing-placement.tsx` renders the uploaded PDF with pdf.js, one page at a time,
  and overlays each signee's marks colour-coded from the house accents (there is no "signee colour"
  in the design system; every mark also carries the signer's name, so colour is never the only cue).
  Click the page to place or move the selected mark; drag one to fine-tune; **place in the middle of
  this page**, the arrow keys (Shift for larger steps) and the width/height fields are the paths that
  need no dragging at all (WCAG 2.2 §2.5.7). The geometry is pure and unit-tested
  (`lib/placement.ts` + `.test.ts`), and `placement-viewport.test.ts` pins the one assumption the
  whole feature rests on — that a rectangle converted through the pdf.js viewport and back is the
  same rectangle — against a real document at four rotations and two zooms. Paging is the primary
  flow here (a paraph on every page), and pdf.js refuses a second `render()` on a canvas a live
  task still holds, so the render lifecycle is `lib/pdf-page-render.ts`: one task at a time,
  cancelled before the next starts, with a cancelled render reported rather than thrown.
- **pdf.js is a chunk of its own.** It is larger than the rest of the app put together, so the
  editor is a `React.lazy` import: the main bundle is unchanged for everyone who is not placing a
  signature.

### Follow-ups
- A paraph is drawn as initials from the certificate's common name, and the signature block draws
  the "electronically signed by" lines. A hand-drawn or uploaded signature image would go in the
  same rectangle as an image XObject inside the stamp (both marks are our own stamps now, not
  pdfsign's appearance) and is the obvious next step.
- Placement is defined once, by the requester. Letting a signee adjust their own block before
  signing is a separate decision — it would have to be bounded, since the request is what they are
  agreeing to.
- Rotation is handled through the viewport in the browser; nothing on the backend reads `/Rotate`,
  because it never has to convert a coordinate.

## Declining (a signer refuses)

A pending signer — member or external signee — can refuse a request outright instead of the only
prior outcome being to eventually sign it (#262).

- **Terminal for the whole request, not just that signer.** New per-signer status `declined`
  (alongside `pending`/`signed`/`failed`) and a matching request status `declined`
  (`20260924100000_signing_decline.sql` extends the signer-status CHECK; the request-status column
  carries no CHECK to extend). Incremental PAdES cannot produce a document one selected signer
  refused, so `Store.DeclineSigner` marks the signer and ends the request in one transaction — a
  sequential request's later signers are never notified and never see the document, and a parallel
  request's other pending signers simply stop being offered it. Signatures already applied stay on
  the stored document.
- **No turn check.** Unlike `StartSign`, decline does not run `checkTurn`: refusing up front is
  more useful than being forced to wait for a turn a signer already intends to reject. The guards
  it does reuse are `ErrNotSigner`, `ErrAlreadySigned`, `ErrInvalidRequest` (the request is no
  longer `awaiting_signatures` — including a race against another decline) and `ErrSignInProgress`
  (a ceremony currently holds the per-request in-flight lock, so a decline cannot race the parked
  pdfsign pass — see `Service.isActive`).
- **The reason is free text a person wrote, and stays out of publishable metadata.** An optional
  reason (`decline_reason`, capped at 500 characters like the mandate-revocation reason) is stored
  on the signer row and shown in the app (anyone who can already see the request) and in the mail
  to the requester — but the audit event (`signing.declined`) only ever records the signer id and
  the status change, mirroring the data-minimisation rule the rest of `internal/notifications`
  follows. `signing.declined` is still in the subscribable `signing` catalog group precisely
  because its metadata carries no more than `signing.requested`/`.completed`/`.failed` already do.
- **Routes**: `POST …/signing/requests/{id}/decline` (member) and
  `POST /api/v1/signing/external/{token}/decline` (external signee), both accepting an optional
  JSON body `{reason}` and answering 204.
- **Notifying the requester.** A new `signerNotifier.NotifyRequesterDeclined` seam (best-effort,
  like every other notification here) mails the request's creator — a new `email` Kind
  (`signature_declined`) with a `reason` placeholder that drops its paragraph when empty, same as
  `identity_requested`/`vog_requested`. The adapter (`cmd/api/signing_adapters.go`) resolves the
  org's slug itself from the org id (`organization.Store.GetByID`) rather than needing one threaded
  through, because a decline reaching this from the external-signee route has no org-slug context
  to pass down.
- **UI.** The "To sign" tab and the external signee's own page both get a **Decline** button next
  to Sign, opening a shared `DeclineDialog` (an optional reason, a destructive confirm) — offered
  whenever the signer is still pending, independent of whether they have linked a credential or it
  is their turn. History and the active-request card show who declined, when, and the reason.

### Follow-ups
- Cancel by the requester (withdrawing a request nobody has refused yet) is the mirror image and
  does not exist — noted in #262 as deliberately out of scope, with the status model already
  shaped to leave room for it.

## The requester's side (history, reminders, mail)

A member may make a request they do not sign. Until this was added that member had nowhere to
look: "To sign" lists what awaits *them*, and History was admin-only.

- **History is every member's, scoped.** `GET …/signing/requests` is member-gated. An admin gets
  the org's requests; any other member the ones they made or are a signer of
  (`Store.ListRequestsInvolving`). That is exactly `GetRequest`'s access rule (`involves`), so the
  list never names a request its reader could not open. After a create the wizard lands on
  History, unless the requester is one of the signers, in which case it lands on To sign.
- **Reminders.** `POST …/signing/requests/{id}/remind` (`remind.go`) is for the request's creator
  or an admin; a signer who did not make it gets 403 `not_requester`, anyone else 404. It mails
  the signers the request is *waiting on* (`awaitedSigners`): everyone unsigned in parallel mode,
  only the one whose turn it is in sequential mode, because a later signer has not been asked yet
  and an external one has no link. It is the `signature_requested` mail again, not a new Kind.
  - **Not best-effort.** The create-time notice swallows a mail failure; a reminder is a button a
    person pressed, so it answers `{sent, failed}` and fails outright when nothing could be sent
    (502 `reminder_failed`) or the org has no SMTP (409 `mail_not_configured`).
  - **Cooldown.** `signing_request_signers.last_reminded_at` + `ReminderCooldown` (15 minutes): a
    signer reminded inside it is skipped, and when that is all of them the answer is 409
    `reminded_recently`. The mail can go to someone outside the organisation.
  - **An external signee's reminder replaces their link.** Only the token's hash is stored, so the
    old link cannot be mailed again: `IssueExternalToken` mints a new one and the earlier mail's
    link stops working. If that mail cannot be sent, `sendSignerNotice` puts the earlier
    invitation back, so a failed reminder does not cost the signee the link they have. For that reason a reminder that includes an external signee is refused
    (409 `sign_in_progress`) while a ceremony holds the request's in-flight lock: the browser
    would come back to a link that no longer exists.
  - A request made over the API with `sendMail` false is never remindable: its caller hands out
    the links (`IssueSignerLink`).
  - `Request.CanRemind` is computed per reader by the service, so the UI does not re-derive whose
    turn it is. Audit: `signing.reminded` carries the number of signers, not who.
- **Mail is a precondition, not a hope.** `Service.RequireMail` (wired in `cmd/api` to
  `email.Service.Configured`, which reads only the `enabled` switch and opens no secret) makes `createRequest` answer `ErrMailNotConfigured` (409
  `mail_not_configured`) when the request depends on mail (`needsMail`: its signers are notified,
  or the document is delivered over `email`/`signers`) and the org has no enabled SMTP settings.
  An API request with `sendMail` false and no mailed delivery is unaffected. `GET
  …/signing/availability` reports `mailConfigured` next to `available`, so the New request tab
  shows what is missing (and, for an admin, a link to `settings?tab=email`) before the wizard
  starts; saving the e-mail settings invalidates it.

## Signing date placement

A third kind of mark next to the signature block and the paraph: the moment the signer signed,
written where the requester put it. (The signature block already carries an "at date" line; this
is for a document that has its own "Date: ____" field.)

- **Kinds** `date` (`2026-08-11`) and `datetime` (`2026-08-11 14:32 CET`, the signature block's
  layout). A signer has at most one of the two, anywhere in the document: validated in
  `validatePlacements` and held by a partial unique index
  (`20261215195116_add_signing_signer_placements_date_kinds.sql`).
- **It is the signature's own time.** `stampSignerMarks` draws it from the same `signedAt` the
  signature dictionary records, in the revision appended before that signer's pass, so their
  signature covers it. It is a `textMark` like the signature block, through the same appearance
  code; in the server's local zone, like that block.
- **Independent of the signature block.** A date alone does not make the editor ask every signer
  for a block (`placementsIncomplete` ignores date kinds).
- **UI.** The editor's kind control gained **Date**; an "include the time" checkbox switches the
  kind (`withDateKind`), widening the box to the new text only if the requester never resized it.
