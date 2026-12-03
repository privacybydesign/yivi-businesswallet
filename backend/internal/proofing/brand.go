package proofing

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/database"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/email"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/themesettings"
)

// ErrBrandNotFound is a brand that is not one of the org's.
var ErrBrandNotFound = errors.New("proofing: brand not found")

// ErrTooManyBrands is a brand over maxBrands.
var ErrTooManyBrands = errors.New("proofing: too many brands")

// maxBrands bounds an org's brands: one per customer it white-labels for.
const maxBrands = 1000

// BrandTheme is a brand's look: the colours a person sees in the mail, on the
// hosted page and in the Idem app (#rrggbb), and the font, "" falling back to
// the org's theme. The theme's other colours stay the org's: they barely
// show, or only on the result screens.
type BrandTheme struct {
	PrimaryColor string
	HeaderColor  string
	TextColor    string
	SurfaceColor string
	LinkColor    string
	FontFamily   string
}

// Brand is one of an org's brands, for a customer it white-labels for: what
// a person checked in a session wearing it sees, over the org's branding and
// theme. "Powered by" stays the org's.
type Brand struct {
	ID             uuid.UUID
	DisplayName    string
	SupportContact string
	PrivacyURL     string
	Theme          BrandTheme
	HasLogo        bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (t *BrandTheme) colors() []*string {
	return []*string{
		&t.PrimaryColor, &t.HeaderColor, &t.TextColor, &t.SurfaceColor, &t.LinkColor,
	}
}

func (b Brand) auditFields() map[string]any {
	t := b.Theme
	return map[string]any{
		"displayName": b.DisplayName, "supportContact": b.SupportContact, "privacyUrl": b.PrivacyURL,
		"primaryColor": t.PrimaryColor, "headerColor": t.HeaderColor, "textColor": t.TextColor,
		"surfaceColor": t.SurfaceColor, "linkColor": t.LinkColor, "fontFamily": t.FontFamily,
		"hasLogo": b.HasLogo,
	}
}

// sameContent is whether a and b hold the same fields, logo flag included.
func (b Brand) sameContent(other Brand) bool {
	return b.DisplayName == other.DisplayName && b.SupportContact == other.SupportContact &&
		b.PrivacyURL == other.PrivacyURL && b.Theme == other.Theme && b.HasLogo == other.HasLogo
}

// checkBrand trims b and refuses what the branding checks refuse, a brand
// without a name, a colour that is not #rrggbb or a font that is not a
// font-family list.
func checkBrand(b Brand) (Brand, error) {
	branding, err := checkBranding(Branding{
		DisplayName: b.DisplayName, PrimaryColor: b.Theme.PrimaryColor,
		SupportContact: b.SupportContact, PrivacyURL: b.PrivacyURL,
	})
	if err != nil {
		return Brand{}, err
	}
	if branding.DisplayName == "" {
		return Brand{}, fmt.Errorf("%w: a brand needs a name", ErrInvalidInput)
	}
	b.DisplayName, b.SupportContact, b.PrivacyURL = branding.DisplayName, branding.SupportContact, branding.PrivacyURL
	for _, c := range b.Theme.colors() {
		*c = strings.TrimSpace(*c)
		if *c != "" && !hexColor.MatchString(*c) {
			return Brand{}, fmt.Errorf("%w: a colour must be a hex colour like #1f5b4a", ErrInvalidInput)
		}
	}
	b.Theme.FontFamily = strings.TrimSpace(b.Theme.FontFamily)
	if b.Theme.FontFamily != "" && !themesettings.ValidFontFamily(b.Theme.FontFamily) {
		return Brand{}, fmt.Errorf("%w: the font must be a comma-separated font-family list", ErrInvalidInput)
	}
	return b, nil
}

// over is base with the brand's name, colour, contact, privacy link and logo
// where set. "Powered by" and the theme switch stay base's.
func (b Brand) over(base Branding) Branding {
	out := base
	out.DisplayName = cmp.Or(b.DisplayName, base.DisplayName)
	out.PrimaryColor = cmp.Or(b.Theme.PrimaryColor, base.PrimaryColor)
	out.SupportContact = cmp.Or(b.SupportContact, base.SupportContact)
	out.PrivacyURL = cmp.Or(b.PrivacyURL, base.PrivacyURL)
	out.HasLogo = b.HasLogo || base.HasLogo
	return out
}

// wearing is s with brand over its branding; nil leaves s as it is. UpdatedAt,
// the version of the logo's address, becomes the brand's when its logo shows.
func (s Settings) wearing(brand *Brand) Settings {
	if brand == nil {
		return s
	}
	s.Branding = brand.over(s.Branding)
	if brand.HasLogo {
		s.UpdatedAt = brand.UpdatedAt
	}
	return s
}

// mailSeeds is the brand's colours and font the proofing mail takes over the
// org theme's; its main colour goes as ProofingBrand.PrimaryColor.
func (b Brand) mailSeeds() email.Seeds {
	t := b.Theme
	return email.Seeds{
		TextColor: t.TextColor, SurfaceColor: t.SurfaceColor, LinkColor: t.LinkColor, FontFamily: t.FontFamily,
	}
}

// themed is a over the app branding a, the brand's colours and font where set.
func (b Brand) themed(a AppBranding) AppBranding {
	t := b.Theme
	a.PrimaryColor = cmp.Or(t.PrimaryColor, a.PrimaryColor)
	a.HeaderColor = cmp.Or(t.HeaderColor, a.HeaderColor)
	a.TextColor = cmp.Or(t.TextColor, a.TextColor)
	a.SurfaceColor = cmp.Or(t.SurfaceColor, a.SurfaceColor)
	a.LinkColor = cmp.Or(t.LinkColor, a.LinkColor)
	a.FontFamily = cmp.Or(t.FontFamily, a.FontFamily)
	a.HasLogo = a.HasLogo || b.HasLogo
	return a
}

// BrandStore persists an org's brands.
type BrandStore struct {
	db    database.DB
	audit audit.Recorder
}

func NewBrandStore(db database.DB, recorder audit.Recorder) *BrandStore {
	return &BrandStore{db: db, audit: recorder}
}

const brandColumns = `id, display_name, COALESCE(support_contact, ''), COALESCE(privacy_url, ''),
	COALESCE(primary_color, ''), COALESCE(header_color, ''), COALESCE(text_color, ''),
	COALESCE(surface_color, ''), COALESCE(link_color, ''), COALESCE(font_family, ''),
	logo_bytes IS NOT NULL, created_at, updated_at`

func scanBrand(row pgx.Row) (Brand, error) {
	var b Brand
	t := &b.Theme
	err := row.Scan(&b.ID, &b.DisplayName, &b.SupportContact, &b.PrivacyURL,
		&t.PrimaryColor, &t.HeaderColor, &t.TextColor, &t.SurfaceColor, &t.LinkColor, &t.FontFamily,
		&b.HasLogo, &b.CreatedAt, &b.UpdatedAt)
	return b, err
}

// List returns the org's brands by name.
func (s *BrandStore) List(ctx context.Context, orgID uuid.UUID) ([]Brand, error) {
	rows, err := s.db.Query(ctx, `SELECT `+brandColumns+` FROM identity_proofing_brands
		WHERE organization_id = $1 ORDER BY lower(display_name), id`, orgID)
	if err != nil {
		return nil, fmt.Errorf("proofing: list brands org %s: %w", orgID, err)
	}
	defer rows.Close()
	out := []Brand{}
	for rows.Next() {
		b, err := scanBrand(rows)
		if err != nil {
			return nil, fmt.Errorf("proofing: scan brand: %w", err)
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("proofing: list brands org %s: %w", orgID, err)
	}
	return out, nil
}

// Get returns one of the org's brands, or ErrBrandNotFound.
func (s *BrandStore) Get(ctx context.Context, orgID, id uuid.UUID) (Brand, error) {
	return getBrand(ctx, s.db, orgID, id)
}

func getBrand(ctx context.Context, q database.Querier, orgID, id uuid.UUID) (Brand, error) {
	b, err := scanBrand(q.QueryRow(ctx, `SELECT `+brandColumns+` FROM identity_proofing_brands
		WHERE id = $1 AND organization_id = $2`, id, orgID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Brand{}, ErrBrandNotFound
	}
	if err != nil {
		return Brand{}, fmt.Errorf("proofing: read brand %s: %w", id, err)
	}
	return b, nil
}

// Create stores a new brand with its logo, if any, and audits
// identity_proofing.brand_created. An org at maxBrands is ErrTooManyBrands.
func (s *BrandStore) Create(ctx context.Context, orgID uuid.UUID, b Brand, logo LogoChange) (Brand, error) {
	b.ID = uuid.New()
	b.HasLogo = logo.Replace && len(logo.Logo.Bytes) > 0
	err := database.InTx(ctx, s.db, func(q database.Querier) error {
		// One brand count per org at a time, so two creates cannot both pass it.
		if _, err := q.Exec(ctx, `SELECT 1 FROM organizations WHERE id = $1 FOR UPDATE`, orgID); err != nil {
			return fmt.Errorf("proofing: lock org %s for brands: %w", orgID, err)
		}
		var count int
		if err := q.QueryRow(ctx, `SELECT count(*) FROM identity_proofing_brands WHERE organization_id = $1`, orgID).
			Scan(&count); err != nil {
			return fmt.Errorf("proofing: count brands org %s: %w", orgID, err)
		}
		if count >= maxBrands {
			return ErrTooManyBrands
		}
		if err := writeBrand(ctx, q, orgID, b, logo, true); err != nil {
			return err
		}
		return s.audit.Record(ctx, q, audit.IdentityProofingBrandCreated,
			audit.Target{Type: audit.TargetIdentityProofingBrand, ID: b.ID.String(), OrgID: &orgID},
			audit.Created(b.auditFields()))
	})
	if err != nil {
		return Brand{}, err
	}
	return s.Get(ctx, orgID, b.ID)
}

// Update replaces one of the org's brands, and its logo as logo says, and
// audits identity_proofing.brand_updated with before and after. Saving what
// it already holds changes and audits nothing.
func (s *BrandStore) Update(ctx context.Context, orgID uuid.UUID, b Brand, logo LogoChange) (Brand, error) {
	err := database.InTx(ctx, s.db, func(q database.Querier) error {
		before, err := getBrand(ctx, q, orgID, b.ID)
		if err != nil {
			return err
		}
		b.HasLogo = before.HasLogo
		if logo.Replace {
			b.HasLogo = len(logo.Logo.Bytes) > 0
		}
		// A new logo is a change even over an old one: only its bytes differ.
		replaced := logo.Replace && len(logo.Logo.Bytes) > 0
		if b.sameContent(before) && !replaced {
			return nil
		}
		if err := writeBrand(ctx, q, orgID, b, logo, false); err != nil {
			return err
		}
		return s.audit.Record(ctx, q, audit.IdentityProofingBrandUpdated,
			audit.Target{Type: audit.TargetIdentityProofingBrand, ID: b.ID.String(), OrgID: &orgID},
			audit.Updated(before.auditFields(), b.auditFields()))
	})
	if err != nil {
		return Brand{}, err
	}
	return s.Get(ctx, orgID, b.ID)
}

func writeBrand(ctx context.Context, q database.Querier, orgID uuid.UUID, b Brand, logo LogoChange, create bool) error {
	t := b.Theme
	args := []any{
		b.ID, orgID, b.DisplayName, b.SupportContact, b.PrivacyURL,
		t.PrimaryColor, t.HeaderColor, t.TextColor, t.SurfaceColor, t.LinkColor, t.FontFamily,
		logo.Replace, nilIfEmpty(logo.Logo.Bytes), logo.Logo.ContentType,
	}
	const values = `$3, NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, ''), NULLIF($8, ''),
		NULLIF($9, ''), NULLIF($10, ''), NULLIF($11, '')`
	if create {
		if _, err := q.Exec(ctx, `INSERT INTO identity_proofing_brands
				(id, organization_id, display_name, support_contact, privacy_url, primary_color, header_color,
				 text_color, surface_color, link_color, font_family, logo_bytes, logo_content_type)
			VALUES ($1, $2, `+values+`,
				CASE WHEN $12::boolean THEN $13::bytea END, CASE WHEN $12 THEN NULLIF($14::text, '') END)`,
			args...); err != nil {
			return fmt.Errorf("proofing: create brand org %s: %w", orgID, err)
		}
		return nil
	}
	tag, err := q.Exec(ctx, `UPDATE identity_proofing_brands SET
			(display_name, support_contact, privacy_url, primary_color, header_color, text_color,
			 surface_color, link_color, font_family) = (`+values+`),
			logo_bytes = CASE WHEN $12::boolean THEN $13::bytea ELSE logo_bytes END,
			logo_content_type = CASE WHEN $12 THEN NULLIF($14::text, '') ELSE logo_content_type END,
			updated_at = now()
		WHERE id = $1 AND organization_id = $2`, args...)
	if err != nil {
		return fmt.Errorf("proofing: update brand %s: %w", b.ID, err)
	}
	if tag.RowsAffected() == 0 {
		return ErrBrandNotFound
	}
	return nil
}

// Delete removes one of the org's brands and audits
// identity_proofing.brand_removed. Requests that wore it fall back to the
// org's branding, and flows that had it as their default lose it.
func (s *BrandStore) Delete(ctx context.Context, orgID, id uuid.UUID) error {
	return database.InTx(ctx, s.db, func(q database.Querier) error {
		before, err := getBrand(ctx, q, orgID, id)
		if err != nil {
			return err
		}
		if _, err := q.Exec(ctx, `DELETE FROM identity_proofing_brands WHERE id = $1 AND organization_id = $2`,
			id, orgID); err != nil {
			return fmt.Errorf("proofing: remove brand %s: %w", id, err)
		}
		return s.audit.Record(ctx, q, audit.IdentityProofingBrandRemoved,
			audit.Target{Type: audit.TargetIdentityProofingBrand, ID: id.String(), OrgID: &orgID},
			audit.Deleted(before.auditFields()))
	})
}

// Logo returns the brand's logo, or ErrNoLogo.
func (s *BrandStore) Logo(ctx context.Context, orgID, id uuid.UUID) (Logo, error) {
	var logo Logo
	var contentType *string
	err := s.db.QueryRow(ctx, `SELECT logo_bytes, logo_content_type FROM identity_proofing_brands
		WHERE id = $1 AND organization_id = $2`, id, orgID).Scan(&logo.Bytes, &contentType)
	if errors.Is(err, pgx.ErrNoRows) {
		return Logo{}, ErrBrandNotFound
	}
	if err != nil {
		return Logo{}, fmt.Errorf("proofing: read logo brand %s: %w", id, err)
	}
	if contentType == nil {
		return Logo{}, ErrNoLogo
	}
	logo.ContentType = *contentType
	return logo, nil
}

type brandStore interface {
	List(ctx context.Context, orgID uuid.UUID) ([]Brand, error)
	Get(ctx context.Context, orgID, id uuid.UUID) (Brand, error)
	Create(ctx context.Context, orgID uuid.UUID, b Brand, logo LogoChange) (Brand, error)
	Update(ctx context.Context, orgID uuid.UUID, b Brand, logo LogoChange) (Brand, error)
	Delete(ctx context.Context, orgID, id uuid.UUID) error
	Logo(ctx context.Context, orgID, id uuid.UUID) (Logo, error)
}

var errNoBrandStore = errors.New("proofing: no brand store configured")

// Brands lists the org's brands; a service without a store has none.
func (s *Service) Brands(ctx context.Context, org Org) ([]Brand, error) {
	if s.brands == nil {
		return []Brand{}, nil
	}
	return s.brands.List(ctx, org.ID)
}

// Brand returns one of the org's brands, or ErrBrandNotFound.
func (s *Service) Brand(ctx context.Context, org Org, id uuid.UUID) (Brand, error) {
	if s.brands == nil {
		return Brand{}, ErrBrandNotFound
	}
	return s.brands.Get(ctx, org.ID, id)
}

// CreateBrand checks and stores a new brand of the org.
func (s *Service) CreateBrand(ctx context.Context, org Org, b Brand, logo LogoChange) (Brand, error) {
	if s.brands == nil {
		return Brand{}, errNoBrandStore
	}
	b, err := checkBrand(b)
	if err != nil {
		return Brand{}, err
	}
	return s.brands.Create(ctx, org.ID, b, logo)
}

// UpdateBrand checks and replaces one of the org's brands.
func (s *Service) UpdateBrand(ctx context.Context, org Org, b Brand, logo LogoChange) (Brand, error) {
	if s.brands == nil {
		return Brand{}, errNoBrandStore
	}
	b, err := checkBrand(b)
	if err != nil {
		return Brand{}, err
	}
	return s.brands.Update(ctx, org.ID, b, logo)
}

// DeleteBrand removes one of the org's brands.
func (s *Service) DeleteBrand(ctx context.Context, org Org, id uuid.UUID) error {
	if s.brands == nil {
		return ErrBrandNotFound
	}
	return s.brands.Delete(ctx, org.ID, id)
}

// BrandLogo returns one of the org's brands' logo, or ErrNoLogo.
func (s *Service) BrandLogo(ctx context.Context, org Org, id uuid.UUID) (Logo, error) {
	if s.brands == nil {
		return Logo{}, ErrBrandNotFound
	}
	return s.brands.Logo(ctx, org.ID, id)
}

// requestBrand is the brand a request wears, nil for none. A brand removed
// since is none: the request falls back.
func (s *Service) requestBrand(ctx context.Context, orgID uuid.UUID, brandID *uuid.UUID) (*Brand, error) {
	if brandID == nil || s.brands == nil {
		return nil, nil
	}
	b, err := s.brands.Get(ctx, orgID, *brandID)
	if errors.Is(err, ErrBrandNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

// sendBrand checks the brand a new request names is one of the org's.
func (s *Service) sendBrand(ctx context.Context, org Org, brandID *uuid.UUID) error {
	if brandID == nil {
		return nil
	}
	if s.brands == nil {
		return ErrBrandNotFound
	}
	_, err := s.brands.Get(ctx, org.ID, *brandID)
	return err
}

// brandedLogo is the logo a request wearing brand shows: the brand's, else
// ErrNoLogo (the org's theme logo).
func (s *Service) brandedLogo(ctx context.Context, orgID uuid.UUID, brand *Brand) (Logo, error) {
	if brand == nil || !brand.HasLogo {
		return Logo{}, ErrNoLogo
	}
	return s.brands.Logo(ctx, orgID, brand.ID)
}
