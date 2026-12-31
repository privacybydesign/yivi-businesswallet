package eudiholder

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/privacybydesign/irmago/eudi"
	irmastorage "github.com/privacybydesign/irmago/eudi/storage"
	"github.com/privacybydesign/irmago/eudi/storage/db/models"
	"github.com/privacybydesign/irmago/eudi/storage/filesystem"
	"github.com/sirupsen/logrus"
	"gorm.io/datatypes"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/safehttp"
)

// whereID selects a row by its primary key.
const whereID = "id = ?"

const (
	// schemaPrefix namespaces each organization's irmago holder tables in its own
	// Postgres schema. irmago's holder models carry no tenant column, so isolation
	// is per-schema, not per-row (see .ai/features/attestations.md §6.5).
	schemaPrefix = "holder_"
	// probeSchema is a reserved schema the boot Ping opens and migrates to prove
	// the whole path (schema create + connect + AutoMigrate) before serving.
	probeSchema = schemaPrefix + "probe"
	// engineMaxOpenConns bounds each per-org engine's pool so many orgs don't
	// exhaust Postgres connections (the per-org-engine isolation trade-off).
	engineMaxOpenConns = 4
	// engineConnMaxIdleTime closes a per-org engine's idle connections. Engines
	// stay cached for the life of the process, and the held status sweep opens
	// one for every holder org, so without it each would keep its idle
	// connections open until shutdown.
	engineConnMaxIdleTime = time.Minute
	// fsKeyLabel domain-separates the per-org filesystem key derivation.
	fsKeyLabel = "ybw-eudiholder-fs-key-v1:"
	// emptyJSONPayload is the not-null default for a credential with no processed
	// payload yet (the seed uses it; real receive supplies the verified payload).
	emptyJSONPayload = "{}"
)

// Engine is the irmago-backed holder engine (ATTESTATION_HOLDER=irmago). It
// instantiates one irmago EUDI storage engine per organization, each isolated in
// its own Postgres schema (holder_<orghex>) on the shared database, opened
// lazily and cached.
//
// At-rest encryption: sqlcipher's per-field encryption of the raw credential is
// not available on Postgres, and irmago owns the write path, so the raw
// credential rests under the database's own posture (volume / TDE) — documented
// and accepted, not silently dropped (§6.5). Per-org app-level envelope
// encryption is deferred. The per-org filesystem key below protects irmago's
// on-disk trust material (logos/certs), which this phase does not yet write.
type Engine struct {
	dsn        string
	storageDir string
	masterKey  [32]byte

	// mu guards engines + opening. It is only ever held for map operations, never
	// across an open(), so a cold open of one org can't block the cached fast path
	// (Store/Delete) of any other org.
	mu      sync.Mutex
	engines map[uuid.UUID]irmastorage.Storage
	// opening holds a per-org lock that serializes concurrent cold opens of the
	// same org (so two callers don't both AutoMigrate it). One entry per org ever
	// seen — bounded by org count, pruned only by DropOrganization.
	opening map[uuid.UUID]*sync.Mutex

	// redeem configures the OpenID4VCI holder-redemption path (QERDS receive).
	redeem RedeemConfig
	// httpClient is the client the holder uses to reach the issuer's token and
	// credential endpoints. The offer names them, so it is held to redeem's
	// safehttp policy too.
	httpClient *http.Client
	// statusClient fetches Token Status Lists: their URIs come from the
	// credentials, so it is held to redeem's safehttp policy.
	statusClient *http.Client
	// sessionCounter yields a unique session id per redemption.
	sessionCounter atomic.Uint64
	// wsca, when set, backs holder binding keys with the wallet-provider WSCA/HSM
	// instead of software keys (see engine_wsca.go). nil = software keys.
	wsca *WSCAConfig
}

// RedeemConfig configures the OpenID4VCI holder-redemption path (the QERDS
// receive flow, see .ai/features/oid4vci-over-qerds.md). The zero value verifies
// received credentials against irmago's built-in production trust anchors only
// and requires HTTPS issuer endpoints.
type RedeemConfig struct {
	// TrustChainPEM, when set, holds extra trusted-issuer CAs received credentials
	// may chain to — the holder analogue of the verifier's EUDI_ISSUER_CHAIN, used
	// to trust a partner issuer such as ver.iD. It is *added* to irmago's built-in
	// trust model rather than replacing it, so the anchors below keep working
	// alongside it. Concatenate to trust several partners; each self-signed
	// certificate is taken as a root and everything else as an intermediate, so
	// order does not matter (see mergeTrustChain).
	TrustChainPEM []byte
	// StagingTrustAnchors adds irmago's staging trust anchors, for dev/staging
	// issuers (e.g. the Yivi staging Veramo issuer).
	StagingTrustAnchors bool
	// AllowInsecureHTTP permits http:// issuer endpoints; tests / local dev only.
	AllowInsecureHTTP bool
}

// NewEngine builds the irmago-backed holder. dsn is the shared-database URL
// (search_path is set per org), storageDir is the base directory for irmago's
// per-org filesystem storage, masterKey seeds per-org key derivation, and redeem
// configures the receive/redemption trust posture.
func NewEngine(dsn, storageDir string, masterKey [32]byte, redeem RedeemConfig) *Engine {
	// irmago's eudi package logs via a package-level *logrus.Logger that defaults
	// to common.Logger — nil unless the full irma client sets it. We drive eudi
	// directly, so NewConfiguration copies that nil into every TrustModel.logger
	// and Reload's trust-anchor/CRL path panics on it during Redeem. Initialize it
	// once here (before any Redeem), so every later NewConfiguration captures a
	// usable logger.
	if eudi.Logger == nil {
		eudi.Logger = logrus.New()
	}
	return &Engine{
		dsn:          dsn,
		storageDir:   storageDir,
		masterKey:    masterKey,
		engines:      make(map[uuid.UUID]irmastorage.Storage),
		opening:      make(map[uuid.UUID]*sync.Mutex),
		redeem:       redeem,
		httpClient:   newOfferClient(safehttp.Policy{AllowInsecureHTTP: redeem.AllowInsecureHTTP}),
		statusClient: newStatusClient(safehttp.Policy{AllowInsecureHTTP: redeem.AllowInsecureHTTP}),
	}
}

// Ping opens and migrates the reserved probe schema, then closes it, proving the
// per-org open path works at boot. Fatal on failure at startup.
func (e *Engine) Ping(ctx context.Context) error {
	st, err := e.open(ctx, probeSchema, e.deriveKey([]byte(probeSchema)))
	if err != nil {
		return fmt.Errorf("eudiholder: ping: %w", err)
	}
	return st.Close()
}

// Store persists the credential as a single-instance CredentialBatch in the
// org's holder engine and returns the created instance id.
func (e *Engine) Store(ctx context.Context, orgID uuid.UUID, cred Credential) (string, error) {
	eng, err := e.engineFor(ctx, orgID)
	if err != nil {
		return "", err
	}

	payload := cred.ProcessedPayload
	if len(payload) == 0 {
		payload = []byte(emptyJSONPayload)
	}
	batch := &models.CredentialBatch{
		IssuerURL:                cred.IssuerURL,
		VerifiableCredentialType: cred.VCT,
		Format:                   models.CredentialFormatSdJwtVc,
		Hash:                     cred.Hash,
		ProcessedSdJwtPayload:    datatypes.JSON(payload),
		IssuedAt:                 datatypes.NewNull(cred.IssuedAt),
		BatchSize:                1,
		RemainingCount:           1,
		CredentialIssuer:         cred.CredentialIssuer,
		Instances:                []models.IssuedCredentialInstance{{RawCredential: cred.RawToken}},
	}
	if cred.ExpiresAt != nil {
		batch.ExpiresAt = datatypes.NewNull(*cred.ExpiresAt)
	}
	if cred.Status != nil {
		uri, idx := cred.Status.URI, cred.Status.Index
		batch.Instances[0].StatusListURI = &uri
		batch.Instances[0].StatusListIdx = &idx
	}

	if err := eng.Db().WithContext(ctx).Create(batch).Error; err != nil {
		return "", fmt.Errorf("eudiholder: store credential org %s: %w", orgID, err)
	}
	return batch.Instances[0].ID.String(), nil
}

// Delete erases the credential from the org's engine. ref is an instance id, but
// Store persists one single-instance CredentialBatch per credential and irmago's
// cascade is declared parent→child (batch→instances/metadata/display). Deleting
// the instance alone would orphan the batch, which still holds the decoded
// SD-JWT claims (ProcessedSdJwtPayload) plus issuer metadata/display — leaving a
// removed credential's personal data at rest. So resolve the batch from the
// instance and delete the batch, letting the DB-level ON DELETE CASCADE remove
// instance + metadata + display in one statement. A ref that is not a valid
// instance id, or that matches no row, is a no-op (the index owns the audit
// trail; the engine holds the live material).
func (e *Engine) Delete(ctx context.Context, orgID uuid.UUID, ref string) error {
	id, err := uuid.Parse(ref)
	if err != nil {
		return nil
	}
	eng, err := e.engineFor(ctx, orgID)
	if err != nil {
		return err
	}
	base := eng.Db()
	batchID := base.WithContext(ctx).
		Model(&models.IssuedCredentialInstance{}).
		Select("credential_batch_id").
		Where(whereID, id)
	if err := base.WithContext(ctx).
		Where("id = (?)", batchID).Delete(&models.CredentialBatch{}).Error; err != nil {
		return fmt.Errorf("eudiholder: delete credential %s org %s: %w", ref, orgID, err)
	}
	return nil
}

// Claims builds a held credential's disclosed attributes into a display-ordered,
// labelled list: values from its verified SD-JWT payload (ProcessedSdJwtPayload),
// labels from its stored issuer claim metadata. It resolves the batch by the
// instance ref when that parses and matches, else falls back to the vct — but only
// when the vct identifies exactly one held credential (see claimsBatch). A ref+vct
// that resolves to no batch yields an empty slice (the held index owns existence).
func (e *Engine) Claims(ctx context.Context, orgID uuid.UUID, ref, vct, lang string) (HeldCredential, error) {
	batch, ok, err := e.claimsBatch(ctx, orgID, ref, vct)
	if err != nil {
		return HeldCredential{}, err
	}
	if !ok {
		return HeldCredential{Attributes: []HeldAttribute{}}, nil
	}
	labels, order := claimLabels(batch.CredentialMetadata, lang)
	attributes, err := assembleAttributes(batch.ProcessedSdJwtPayload, labels, order)
	if err != nil {
		return HeldCredential{}, err
	}
	nested := nestedClaimLabels(batch.CredentialMetadata, lang)
	for i := range attributes {
		attributes[i].NestedLabels = nested[attributes[i].Key]
	}
	name, logoURI := credentialDisplay(batch.CredentialMetadata, lang)
	// The logo is the credential type's own image, not the issuer's. An issuer may
	// have added it to newer batches only, so when this credential's own batch
	// carries none, resolve it across the org's other batches of the same type rather
	// than falling back to the issuer logo.
	if logoURI == "" {
		logoURI, err = e.credentialLogoForVCT(ctx, orgID, batch.VerifiableCredentialType, lang)
		if err != nil {
			return HeldCredential{}, err
		}
	}
	return HeldCredential{
		IssuerName:  issuerDisplayName(batch.IssuerDisplay, lang),
		DisplayName: name,
		LogoURI:     logoURI,
		Attributes:  attributes,
	}, nil
}

// Raw reads the instance's stored SD-JWT VC. It resolves by instance id only:
// the bytes are what the issuer signed, so a sibling of the same type is not an
// acceptable substitute the way it is for a display view.
func (e *Engine) Raw(ctx context.Context, orgID uuid.UUID, ref string) ([]byte, error) {
	id, err := uuid.Parse(ref)
	if err != nil {
		return nil, ErrCredentialNotFound
	}
	eng, err := e.engineFor(ctx, orgID)
	if err != nil {
		return nil, err
	}
	var instance models.IssuedCredentialInstance
	err = eng.Db().WithContext(ctx).Where(whereID, id).First(&instance).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCredentialNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("eudiholder: raw credential %s org %s: %w", ref, orgID, err)
	}
	if len(instance.RawCredential) == 0 {
		return nil, ErrCredentialNotFound
	}
	return instance.RawCredential, nil
}

// Displays resolves, for every credential an organization holds, its localized
// type-metadata title, logo and issuer name keyed by verifiable-credential type —
// the held-list view's source for per-row titles, logos and issuers, so the table
// does not need a per-row claims fetch. Credentials of the same vct share one display
// (it is a property of the type), so the map is keyed by vct. The logo is the
// credential type's own image, never the issuer's. An org that holds nothing yields
// an empty (non-nil) map.
//
// Metadata is merged across every batch of a type rather than taken from the first
// one seen: an issuer enriches its metadata over time, so of two batches of the same
// vct one may carry a logo (or issuer name) the other lacks. First-non-empty-wins
// means a type reliably shows whatever any of its batches carries — matching the
// detail view, which resolves the type's logo the same way.
func (e *Engine) Displays(ctx context.Context, orgID uuid.UUID, lang string) (map[string]HeldDisplay, error) {
	eng, err := e.engineFor(ctx, orgID)
	if err != nil {
		return nil, err
	}
	var batches []models.CredentialBatch
	if err := eng.Db().WithContext(ctx).
		Preload("CredentialMetadata.Display").
		Preload("IssuerDisplay").
		Find(&batches).Error; err != nil {
		return nil, fmt.Errorf("eudiholder: displays org %s: %w", orgID, err)
	}
	displays := make(map[string]HeldDisplay, len(batches))
	for i := range batches {
		vct := batches[i].VerifiableCredentialType
		if vct == "" {
			continue
		}
		name, logoURI := credentialDisplay(batches[i].CredentialMetadata, lang)
		d := displays[vct]
		if d.DisplayName == "" {
			d.DisplayName = name
		}
		if d.LogoURI == "" {
			d.LogoURI = logoURI
		}
		if d.IssuerName == "" {
			d.IssuerName = issuerDisplayName(batches[i].IssuerDisplay, lang)
		}
		displays[vct] = d
	}
	return displays, nil
}

// Validities resolves each held credential's expiry and last known revocation
// state, keyed by the engine credential-instance id (the ref the held index points
// at), so the held view can badge every credential without a per-row fetch. Both
// facts are read from the org's own schema: the batch carries the credential's exp
// claim, the instance its last observed status-list bit. Nothing is fetched over
// the network, so a credential revoked after it was received keeps reading as not
// revoked until a status refresh writes the new bit back (see HeldValidity).
func (e *Engine) Validities(ctx context.Context, orgID uuid.UUID) (map[string]HeldValidity, error) {
	eng, err := e.engineFor(ctx, orgID)
	if err != nil {
		return nil, err
	}
	// One row per credential instance: its own id (the ref), its batch, its status
	// reference and bit, plus its batch's claims. A status refresh writes back only
	// one representative instance per batch (irmago's RevocationService), so the
	// status facts are aggregated per batch below: a batch is revoked together.
	// irmago picks that representative from an unordered query, so a later sweep
	// may write a different instance than the one an earlier sweep marked
	// suspended; the most recently checked instance is therefore the batch's
	// status, and an OR over every instance only applies while none was checked.
	var rows []struct {
		ID                datatypes.UUID
		CredentialBatchID datatypes.UUID
		ExpiresAt         datatypes.NullTime
		IssuedAt          datatypes.NullTime
		Format            string
		HasStatusList     bool
		LastKnownStatus   uint8
		LastStatusCheckAt *time.Time
	}
	if err := eng.Db().WithContext(ctx).
		Model(&models.IssuedCredentialInstance{}).
		Select(`issued_credential_instances.id,
			issued_credential_instances.credential_batch_id,
			credential_batches.expires_at,
			credential_batches.issued_at,
			credential_batches.format,
			issued_credential_instances.status_list_uri IS NOT NULL AS has_status_list,
			issued_credential_instances.last_known_status,
			issued_credential_instances.last_status_check_at`).
		Joins(`JOIN credential_batches
			ON credential_batches.id = issued_credential_instances.credential_batch_id`).
		Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("eudiholder: validities org %s: %w", orgID, err)
	}
	type batchStatus struct {
		revoked, hasStatusList bool
		// uncheckedRevoked is the OR over instances never checked, the fallback
		// while no sweep has written any instance of the batch.
		uncheckedRevoked bool
		checkedAt        *time.Time
	}
	batches := map[datatypes.UUID]batchStatus{}
	for _, row := range rows {
		b := batches[row.CredentialBatchID]
		b.hasStatusList = b.hasStatusList || row.HasStatusList
		rowRevoked := statusRevoked(row.LastKnownStatus)
		switch {
		case row.LastStatusCheckAt == nil:
			b.uncheckedRevoked = b.uncheckedRevoked || rowRevoked
		case b.checkedAt == nil || row.LastStatusCheckAt.After(*b.checkedAt):
			b.checkedAt = row.LastStatusCheckAt
			b.revoked = rowRevoked
		case row.LastStatusCheckAt.Equal(*b.checkedAt):
			b.revoked = b.revoked || rowRevoked
		}
		batches[row.CredentialBatchID] = b
	}
	for id, b := range batches {
		if b.checkedAt == nil {
			b.revoked = b.uncheckedRevoked
			batches[id] = b
		}
	}
	validities := make(map[string]HeldValidity, len(rows))
	for _, row := range rows {
		b := batches[row.CredentialBatchID]
		validity := HeldValidity{
			Format: row.Format, Revoked: b.revoked, HasStatusList: b.hasStatusList, StatusCheckedAt: b.checkedAt,
		}
		if row.ExpiresAt.Valid {
			expiresAt := row.ExpiresAt.V
			validity.ExpiresAt = &expiresAt
		}
		if row.IssuedAt.Valid {
			issuedAt := row.IssuedAt.V
			validity.IssuedAt = &issuedAt
		}
		validities[row.ID.String()] = validity
	}
	return validities, nil
}

// claimsBatch loads the credential batch for a held credential, with its claim
// metadata preloaded for labelling. It prefers the instance ref — the only
// per-credential discriminator the held index carries — and falls back to the vct
// only when that names exactly one of the org's credentials, so a row whose ref is
// missing can still recover its claims without ever borrowing another
// credential's. Returns (_, false, nil) when neither resolves, which the caller
// renders as "no attributes": an org that holds several credentials of one vct and
// a row with no usable ref cannot be told apart, and showing an arbitrary sibling's
// attributes under this credential's name would be worse than showing none.
func (e *Engine) claimsBatch(ctx context.Context, orgID uuid.UUID, ref, vct string) (models.CredentialBatch, bool, error) {
	if id, perr := uuid.Parse(ref); perr == nil {
		eng, err := e.engineFor(ctx, orgID)
		if err != nil {
			return models.CredentialBatch{}, false, err
		}
		base := eng.Db()
		batchID := base.WithContext(ctx).
			Model(&models.IssuedCredentialInstance{}).
			Select("credential_batch_id").
			Where(whereID, id)
		var batch models.CredentialBatch
		err = base.WithContext(ctx).
			Preload("CredentialMetadata.Display").
			Preload("CredentialMetadata.Claims.Display").
			Preload("IssuerDisplay").
			Where("id = (?)", batchID).First(&batch).Error
		if err == nil {
			return batch, true, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return models.CredentialBatch{}, false, fmt.Errorf("eudiholder: claims %s org %s: %w", ref, orgID, err)
		}
	}
	return e.batchByUniqueVCT(ctx, orgID, vct)
}

// batchByUniqueVCT loads an org's stored credential batch (with its claim metadata)
// for a verifiable-credential type, but only when the type names exactly one of the
// org's credentials — then the vct is a discriminator and it recovers the batch for
// a held row whose instance ref is missing (see claimsBatch). When the org holds
// two or more credentials of that vct the type says nothing about which row was
// asked for, so it reports no match rather than an arbitrary sibling. Also
// (batch, false, nil) when vct is empty or nothing matches.
func (e *Engine) batchByUniqueVCT(ctx context.Context, orgID uuid.UUID, vct string) (models.CredentialBatch, bool, error) {
	if vct == "" {
		return models.CredentialBatch{}, false, nil
	}
	eng, err := e.engineFor(ctx, orgID)
	if err != nil {
		return models.CredentialBatch{}, false, err
	}
	// Limit(2) is enough to tell "exactly one" from "several" without loading every
	// credential of the type.
	var batches []models.CredentialBatch
	err = eng.Db().WithContext(ctx).
		Preload("CredentialMetadata.Display").
		Preload("CredentialMetadata.Claims.Display").
		Preload("IssuerDisplay").
		Where("verifiable_credential_type = ?", vct).Limit(2).Find(&batches).Error
	if err != nil {
		return models.CredentialBatch{}, false, fmt.Errorf("eudiholder: batch by vct %q org %s: %w", vct, orgID, err)
	}
	if len(batches) != 1 {
		if len(batches) > 1 {
			// The held row lost its ref (received before the ref was captured at store
			// time), so its claims cannot be recovered. Logged because the detail view
			// renders it as an empty attribute list, which otherwise looks like a
			// credential that discloses nothing.
			slog.WarnContext(ctx, "eudiholder: held credential ref missing and vct is ambiguous",
				slog.String("orgId", orgID.String()), slog.String("vct", vct))
		}
		return models.CredentialBatch{}, false, nil
	}
	return batches[0], true, nil
}

// claimLabels extracts, from a credential's stored issuer metadata, a map of
// top-level payload key → display label and the metadata's claim order. It handles
// single-segment claim paths (the flat top-level attributes the detail view shows);
// nestedClaimLabels handles the longer ones.
// Returns empty results when meta is nil (the credential carried no metadata).
// Labels are resolved in the requested language (see pickLocaleName).
func claimLabels(meta *models.CredentialMetadata, lang string) (map[string]string, []string) {
	labels := map[string]string{}
	order := []string{}
	if meta == nil {
		return labels, order
	}
	for _, claim := range meta.Claims {
		var path []any
		if err := json.Unmarshal(claim.Path, &path); err != nil || len(path) != 1 {
			continue
		}
		key, ok := path[0].(string)
		if !ok || key == "" {
			continue
		}
		if _, seen := labels[key]; seen {
			continue
		}
		order = append(order, key)
		names := make([]localeName, len(claim.Display))
		for i, d := range claim.Display {
			names[i] = localeName{name: d.Name, locale: d.Locale}
		}
		labels[key] = pickLocaleName(names, lang)
	}
	return labels, order
}

// nestedClaimLabels maps each top-level key to the labels of the claims below it,
// keyed by the rest of the path joined with "." and "[]" for an array element.
func nestedClaimLabels(meta *models.CredentialMetadata, lang string) map[string]map[string]string {
	out := map[string]map[string]string{}
	if meta == nil {
		return out
	}
	for _, claim := range meta.Claims {
		key, sub, ok := nestedClaimPath(claim.Path)
		if !ok {
			continue
		}
		label := claimDisplayName(claim.Display, lang)
		if label == "" {
			continue
		}
		if out[key] == nil {
			out[key] = map[string]string{}
		}
		out[key][sub] = label
	}
	return out
}

// nestedClaimPath splits a claim path of two or more segments into its top-level
// key and the rest, with "[]" for an array element.
func nestedClaimPath(raw []byte) (key, sub string, ok bool) {
	var path []any
	if err := json.Unmarshal(raw, &path); err != nil || len(path) < 2 {
		return "", "", false
	}
	key, ok = path[0].(string)
	if !ok || key == "" {
		return "", "", false
	}
	segments := make([]string, 0, len(path)-1)
	for _, seg := range path[1:] {
		switch v := seg.(type) {
		case nil, float64:
			segments = append(segments, "[]")
		case string:
			segments = append(segments, v)
		}
	}
	return key, strings.Join(segments, "."), true
}

func claimDisplayName(displays []models.ClaimDisplay, lang string) string {
	names := make([]localeName, len(displays))
	for i, d := range displays {
		names[i] = localeName{name: d.Name, locale: d.Locale}
	}
	return pickLocaleName(names, lang)
}

// issuerDisplayName resolves a credential's issuer metadata display name in the
// requested language, empty when the credential carried no issuer display (the
// caller falls back to the issuer identifier).
func issuerDisplayName(displays []models.IssuerMetadataDisplay, lang string) string {
	names := make([]localeName, len(displays))
	for i, d := range displays {
		names[i] = localeName{name: d.Name, locale: d.Locale}
	}
	return pickLocaleName(names, lang)
}

// credentialLogoForVCT resolves the credential type's own logo for a vct across
// every batch of that type the org holds, empty when none carries one. The logo is
// a property of the type, but an issuer may have added it to newer batches only, so
// a credential whose own batch predates the logo still shows it. This is the
// detail-view fallback when the resolved batch carries no logo of its own; the
// list view merges the same way inside Displays.
func (e *Engine) credentialLogoForVCT(ctx context.Context, orgID uuid.UUID, vct, lang string) (string, error) {
	if vct == "" {
		return "", nil
	}
	eng, err := e.engineFor(ctx, orgID)
	if err != nil {
		return "", err
	}
	var batches []models.CredentialBatch
	if err := eng.Db().WithContext(ctx).
		Preload("CredentialMetadata.Display").
		Where("verifiable_credential_type = ?", vct).Find(&batches).Error; err != nil {
		return "", fmt.Errorf("eudiholder: credential logo for vct %q org %s: %w", vct, orgID, err)
	}
	for i := range batches {
		if _, logoURI := credentialDisplay(batches[i].CredentialMetadata, lang); logoURI != "" {
			return logoURI, nil
		}
	}
	return "", nil
}

// credentialDisplay resolves a credential's type-metadata title and logo URI for
// the requested language from its CredentialMetadata.Display rows. Name and logo
// are picked independently (the logo is taken from the same display entry as the
// chosen name, falling back to the first entry that carries a logo), so a name-only
// localized entry still yields a logo when another entry provides one. Both are
// empty when meta is nil or carries no display rows (the caller then falls back to
// the VCT-derived name and shows no logo).
func credentialDisplay(meta *models.CredentialMetadata, lang string) (name, logoURI string) {
	if meta == nil {
		return "", ""
	}
	names := make([]localeName, len(meta.Display))
	for i, d := range meta.Display {
		names[i] = localeName{name: d.Name, locale: d.Locale}
	}
	name = pickLocaleName(names, lang)
	chosen := pickLocaleIndex(names, lang)
	if chosen >= 0 && meta.Display[chosen].LogoURI != "" {
		return name, meta.Display[chosen].LogoURI
	}
	for _, d := range meta.Display {
		if d.LogoURI != "" {
			return name, d.LogoURI
		}
	}
	return name, ""
}

// localeName is a display name paired with its (optional) locale, the common shape
// of irmago's per-locale display models (claim / issuer / credential).
type localeName struct {
	name   string
	locale datatypes.NullString
}

// pickLocaleName chooses a display name for the requested language. Returns ""
// when there are no entries. See pickLocaleIndex for the selection order.
func pickLocaleName(names []localeName, lang string) string {
	i := pickLocaleIndex(names, lang)
	if i < 0 {
		return ""
	}
	return names[i].name
}

// pickLocaleIndex chooses the index of the display entry to render for the
// requested language, preferring (in order): an entry whose locale matches the
// requested language's base tag (so "nl" matches "nl" and "nl-NL"), then an English
// locale, then a locale-less entry, else the first entry. Returns -1 when there are
// no entries. lang is a BCP-47 tag or base tag ("en", "nl", "nl-NL"); an empty lang
// falls straight through to the English/locale-less/first order (preserving the
// pre-localization behaviour).
func pickLocaleIndex(names []localeName, lang string) int {
	base := strings.ToLower(lang)
	if i := strings.IndexByte(base, '-'); i >= 0 {
		base = base[:i]
	}
	english, unlocalized, first := -1, -1, -1
	for i, n := range names {
		if first < 0 {
			first = i
		}
		if !n.locale.Valid || n.locale.V == "" {
			if unlocalized < 0 {
				unlocalized = i
			}
			continue
		}
		loc := strings.ToLower(n.locale.V)
		if base != "" && (loc == base || strings.HasPrefix(loc, base+"-")) {
			return i
		}
		if english < 0 && strings.HasPrefix(loc, "en") {
			english = i
		}
	}
	switch {
	case english >= 0:
		return english
	case unlocalized >= 0:
		return unlocalized
	default:
		return first
	}
}

// Close releases every per-org engine.
func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	var errs []error
	for orgID, st := range e.engines {
		if err := st.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close engine org %s: %w", orgID, err))
		}
	}
	e.engines = make(map[uuid.UUID]irmastorage.Storage)
	if len(errs) > 0 {
		return fmt.Errorf("eudiholder: close: %w", errs[0])
	}
	return nil
}

func (e *Engine) engineFor(ctx context.Context, orgID uuid.UUID) (irmastorage.Storage, error) {
	// Fast path: a cache hit only holds e.mu for the map lookup, so it never waits
	// on another org's in-progress cold open.
	e.mu.Lock()
	if st, ok := e.engines[orgID]; ok {
		e.mu.Unlock()
		return st, nil
	}
	lock := e.openLock(orgID)
	e.mu.Unlock()

	// Serialize cold opens per org (not globally). Re-check under the per-org lock:
	// another goroutine may have opened this org while we waited for it.
	lock.Lock()
	defer lock.Unlock()
	e.mu.Lock()
	st, ok := e.engines[orgID]
	e.mu.Unlock()
	if ok {
		return st, nil
	}

	st, err := e.open(ctx, e.schemaFor(orgID), e.deriveKey(orgID[:]))
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	e.engines[orgID] = st
	e.mu.Unlock()
	return st, nil
}

// DropOrganization closes and evicts the org's cached engine, then drops its
// schema and its filesystem storage.
func (e *Engine) DropOrganization(ctx context.Context, orgID uuid.UUID) error {
	e.mu.Lock()
	lock := e.openLock(orgID)
	e.mu.Unlock()
	lock.Lock()
	defer lock.Unlock()

	e.mu.Lock()
	st, ok := e.engines[orgID]
	delete(e.engines, orgID)
	e.mu.Unlock()
	if ok {
		if err := st.Close(); err != nil {
			return fmt.Errorf("eudiholder: close engine org %s: %w", orgID, err)
		}
	}
	schema := e.schemaFor(orgID)
	if err := e.execOnDefault(ctx, `DROP SCHEMA IF EXISTS "`+schema+`" CASCADE`); err != nil {
		return fmt.Errorf("eudiholder: drop schema %s: %w", schema, err)
	}
	if err := os.RemoveAll(filepath.Join(e.storageDir, schema)); err != nil {
		return fmt.Errorf("eudiholder: remove storage org %s: %w", orgID, err)
	}
	e.mu.Lock()
	delete(e.opening, orgID)
	e.mu.Unlock()
	return nil
}

// openLock returns the per-org open lock, creating it on first use. The caller
// must hold e.mu.
func (e *Engine) openLock(orgID uuid.UUID) *sync.Mutex {
	lock, ok := e.opening[orgID]
	if !ok {
		lock = &sync.Mutex{}
		e.opening[orgID] = lock
	}
	return lock
}

// open ensures the org's schema exists, then opens the irmago engine bound to it
// (AutoMigrate creates irmago's tables inside that schema).
func (e *Engine) open(ctx context.Context, schema string, key [32]byte) (irmastorage.Storage, error) {
	if err := e.ensureSchema(ctx, schema); err != nil {
		return nil, err
	}
	dsn, err := dsnWithSearchPath(e.dsn, schema)
	if err != nil {
		return nil, err
	}
	fs := filesystem.NewFileSystemStorage(key, filepath.Join(e.storageDir, schema))
	st, err := irmastorage.NewStorageWithDialector(postgres.Open(dsn), fs)
	if err != nil {
		return nil, fmt.Errorf("eudiholder: open engine schema %s: %w", schema, err)
	}
	if sqlDB, err := st.Db().DB(); err == nil {
		sqlDB.SetMaxOpenConns(engineMaxOpenConns)
		sqlDB.SetConnMaxIdleTime(engineConnMaxIdleTime)
	}
	return st, nil
}

// ensureSchema creates the org's Postgres schema on a short-lived connection to
// the default schema (irmago's AutoMigrate can only create tables in a schema
// that already exists).
func (e *Engine) ensureSchema(ctx context.Context, schema string) error {
	if err := e.execOnDefault(ctx, `CREATE SCHEMA IF NOT EXISTS "`+schema+`"`); err != nil {
		return fmt.Errorf("eudiholder: create schema %s: %w", schema, err)
	}
	return nil
}

// execOnDefault runs one statement on a short-lived connection to the default schema.
func (e *Engine) execOnDefault(ctx context.Context, stmt string) error {
	db, err := gorm.Open(postgres.Open(e.dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("eudiholder: open default schema: %w", err)
	}
	defer func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}()
	return db.WithContext(ctx).Exec(stmt).Error
}

// schemaFor is the per-org schema name: holder_<orgid-hex-without-hyphens>, a
// valid unquoted identifier.
func (e *Engine) schemaFor(orgID uuid.UUID) string {
	return schemaPrefix + hex.EncodeToString(orgID[:])
}

// deriveKey derives a per-label 32-byte key from the master key (HMAC-SHA256),
// so each org's filesystem storage uses a distinct key.
func (e *Engine) deriveKey(label []byte) [32]byte {
	mac := hmac.New(sha256.New, e.masterKey[:])
	mac.Write([]byte(fsKeyLabel))
	mac.Write(label)
	var key [32]byte
	copy(key[:], mac.Sum(nil))
	return key
}

// dsnWithSearchPath returns the base URL DSN with search_path set to schema; pgx
// forwards it as a startup runtime parameter, applied per pooled connection.
func dsnWithSearchPath(base, schema string) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", fmt.Errorf("eudiholder: parse dsn: %w", err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// ParseMasterKey decodes a hex-encoded 32-byte holder master key.
func ParseMasterKey(s string) ([32]byte, error) {
	var key [32]byte
	raw, err := hex.DecodeString(strings.TrimSpace(s))
	if err != nil {
		return key, fmt.Errorf("eudiholder: master key must be hex: %w", err)
	}
	if len(raw) != len(key) {
		return key, fmt.Errorf("eudiholder: master key must be %d bytes (%d hex chars), got %d", len(key), 2*len(key), len(raw))
	}
	copy(key[:], raw)
	return key, nil
}
