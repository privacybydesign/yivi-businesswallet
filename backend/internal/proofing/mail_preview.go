package proofing

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/email"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/themesettings"
)

// ErrNoMailPreview is PreviewMail's answer on a deployment whose mailer
// cannot render one.
var ErrNoMailPreview = errors.New("proofing: the mailer renders no preview")

type mailPreviewer interface {
	PreviewIdentityProofingRequested(ctx context.Context, orgID uuid.UUID, m email.ProofingMail, theme *email.PreviewTheme) (email.Body, error)
}

// MailPreviewInput is an unsaved branding form: the org's (its name, support
// contact and privacy link), or with Brand a brand's (BrandID the saved one,
// for its logo), with what the form does to the logo, and Theme the unsaved
// wallet theme (nil is the saved one).
type MailPreviewInput struct {
	Brand    *Brand
	BrandID  *uuid.UUID
	Branding Branding
	Logo     LogoChange
	Theme    *email.PreviewTheme
	Locale   email.Locale
}

// PreviewMail renders the proofing mail an external person would get with
// in's branding over what is saved, as proofingMail styles a real one.
func (s *Service) PreviewMail(ctx context.Context, org Org, in MailPreviewInput) (email.Body, error) {
	previewer, ok := s.mailer.(mailPreviewer)
	if !ok {
		return email.Body{}, ErrNoMailPreview
	}
	draft, err := checkBranding(in.Branding)
	if err != nil {
		return email.Body{}, err
	}
	settings, err := s.orgSettings.Get(ctx, org.ID)
	if err != nil {
		return email.Body{}, err
	}
	if settings.OrgName == "" {
		settings.OrgName = org.Name
	}
	var logo Logo
	switch {
	case in.Brand != nil:
		settings, logo, err = s.previewBrand(ctx, org, settings, in)
		if err != nil {
			return email.Body{}, err
		}
	default:
		settings.Branding.DisplayName = draft.DisplayName
		settings.Branding.SupportContact = draft.SupportContact
		settings.Branding.PrivacyURL = draft.PrivacyURL
	}
	b := settings.Branding
	mailBrand := &email.ProofingBrand{PrimaryColor: b.PrimaryColor, Logo: email.Logo{Bytes: logo.Bytes, ContentType: logo.ContentType}}
	if in.Brand != nil {
		mailBrand.Seeds = in.Brand.mailSeeds()
	}
	body, err := previewer.PreviewIdentityProofingRequested(ctx, org.ID, email.ProofingMail{
		OrgName: settings.SignedAs(), RequesterName: settings.SignedAs(),
		SupportContact: b.SupportContact, PrivacyURL: b.PrivacyURL, Locale: in.Locale,
		Brand: mailBrand,
	}, in.Theme)
	if err != nil {
		return email.Body{}, fmt.Errorf("proofing: mail preview: %w", err)
	}
	return body, nil
}

// previewBrand is the brand form over the org's branding, and its logo: a
// picked file, else the saved brand's unless removed, else none (the theme's
// shows). A form without a name yet signs with the org's.
func (s *Service) previewBrand(ctx context.Context, org Org, settings Settings, in MailPreviewInput) (Settings, Logo, error) {
	draft := *in.Brand
	if strings.TrimSpace(draft.DisplayName) == "" {
		draft.DisplayName = settings.SignedAs()
	}
	draft, err := checkBrand(draft)
	if err != nil {
		return Settings{}, Logo{}, err
	}
	draft.HasLogo = false
	settings = settings.wearing(&draft)
	switch {
	case in.Logo.Replace:
		return settings, in.Logo.Logo, nil
	case in.BrandID == nil:
		return settings, Logo{}, nil
	}
	logo, err := s.BrandLogo(ctx, org, *in.BrandID)
	if errors.Is(err, ErrNoLogo) {
		return settings, Logo{}, nil
	}
	return settings, logo, err
}

type mailPreviewResponse struct {
	Subject string `json:"subject"`
	HTML    string `json:"html"`
}

// mailPreviewFormBytes allows a brand logo and a theme logo in one form.
const mailPreviewFormBytes = 2*themesettings.MaxLogoBytes + brandingBodySlack

// previewBrandingMail takes a branding form (displayName, supportContact,
// privacyUrl; with brand=true a brand's, plus primaryColor, a logo or
// removeLogo, and brandId for a saved one), the unsaved theme when theme=true (themePrimaryColor,
// themeTextColor, themeSurfaceColor, themeBorderColor, themeLinkColor,
// themeFontFamily, and a themeLogo file, themeRemoveLogo=true, or neither to
// keep the saved logo) and locale, and answers the proofing mail it gives.
func (h *Handler) previewBrandingMail(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, mailPreviewFormBytes)
	if err := r.ParseMultipartForm(brandingFormMemory); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return &respond.APIError{Status: http.StatusRequestEntityTooLarge, Code: "payload_too_large", Message: "the logo is too large"}
		}
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_body", Message: "invalid multipart form"}
	}
	logo, err := parseLogo(r)
	if err != nil {
		return err
	}
	theme, err := parsePreviewTheme(r)
	if err != nil {
		return err
	}
	// An unknown locale is the deployment default.
	locale, _ := email.ParseLocale(r.FormValue("locale"))
	brand, savedBrand, err := previewBrandForm(r)
	if err != nil {
		return err
	}
	body, err := h.service.PreviewMail(r.Context(), orgFromRequest(r), MailPreviewInput{
		Brand: brand, BrandID: savedBrand,
		Branding: Branding{
			DisplayName:    r.FormValue("displayName"),
			PrimaryColor:   r.FormValue("primaryColor"),
			SupportContact: r.FormValue("supportContact"),
			PrivacyURL:     r.FormValue("privacyUrl"),
		},
		Logo:   logo,
		Theme:  theme,
		Locale: locale,
	})
	if errors.Is(err, ErrNoMailPreview) {
		return &respond.APIError{Status: http.StatusNotImplemented, Code: "no_mail_preview", Message: "this deployment renders no mail preview"}
	}
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, mailPreviewResponse{Subject: body.Subject, HTML: body.HTMLBody})
	return nil
}

// previewBrandForm reads a brand form of a mail preview (brand=true, the brand's
// fields and brandId for a saved one), nil without brand=true.
func previewBrandForm(r *http.Request) (*Brand, *uuid.UUID, error) {
	if r.FormValue("brand") != "true" {
		return nil, nil, nil
	}
	b := &Brand{
		DisplayName: r.FormValue("displayName"), SupportContact: r.FormValue("supportContact"),
		PrivacyURL: r.FormValue("privacyUrl"), Theme: BrandTheme{
			PrimaryColor: r.FormValue("primaryColor"), TextColor: r.FormValue("textColor"),
			SurfaceColor: r.FormValue("surfaceColor"), LinkColor: r.FormValue("linkColor"),
			FontFamily: r.FormValue("fontFamily"),
		},
	}
	raw := r.FormValue("brandId")
	if raw == "" {
		return b, nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, nil, mapError(ErrBrandNotFound)
	}
	return b, &id, nil
}

// parsePreviewTheme reads the unsaved theme of a mail preview form, nil
// without theme=true.
func parsePreviewTheme(r *http.Request) (*email.PreviewTheme, error) {
	if r.FormValue("theme") != "true" {
		return nil, nil
	}
	seeds := email.Seeds{
		PrimaryColor: strings.TrimSpace(r.FormValue("themePrimaryColor")),
		TextColor:    strings.TrimSpace(r.FormValue("themeTextColor")),
		SurfaceColor: strings.TrimSpace(r.FormValue("themeSurfaceColor")),
		BorderColor:  strings.TrimSpace(r.FormValue("themeBorderColor")),
		LinkColor:    strings.TrimSpace(r.FormValue("themeLinkColor")),
		FontFamily:   strings.TrimSpace(r.FormValue("themeFontFamily")),
	}
	for _, c := range []string{seeds.PrimaryColor, seeds.TextColor, seeds.SurfaceColor, seeds.BorderColor, seeds.LinkColor} {
		if c != "" && !hexColor.MatchString(c) {
			return nil, &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_input", Message: "a theme colour must be a hex colour like #1f5b4a"}
		}
	}
	if seeds.FontFamily != "" && !themesettings.ValidFontFamily(seeds.FontFamily) {
		return nil, &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_input", Message: "the theme font must be a comma-separated font-family list"}
	}
	theme := &email.PreviewTheme{Seeds: seeds}
	file, _, err := r.FormFile("themeLogo")
	switch {
	case errors.Is(err, http.ErrMissingFile):
		theme.KeepLogo = r.FormValue("themeRemoveLogo") != "true"
		return theme, nil
	case err != nil:
		return nil, &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_body", Message: "invalid theme logo upload"}
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, themesettings.MaxLogoBytes+1))
	if err != nil {
		return nil, fmt.Errorf("proofing: read previewed theme logo: %w", err)
	}
	contentType, ok := themesettings.DetectLogoType(data)
	if !ok || len(data) > themesettings.MaxLogoBytes {
		return nil, &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_input", Message: "the theme logo must be a PNG, JPEG, GIF, WebP or SVG image of at most 512 KiB"}
	}
	theme.Logo = email.Logo{Bytes: data, ContentType: contentType}
	return theme, nil
}
