package proofing

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/themesettings"
)

// AppBranding is how the Idem app dresses one request's session, so it looks
// like the requester's own app: its name, theme colours (#rrggbb, "" keeps the
// app's own), font and whether a logo is served.
type AppBranding struct {
	Name           string
	PrimaryColor   string
	SecondaryColor string
	TextColor      string
	SurfaceColor   string
	BorderColor    string
	LinkColor      string
	SuccessColor   string
	WarningColor   string
	ErrorColor     string
	HeaderColor    string
	FontFamily     string
	HasLogo        bool
}

// fromTheme is the org theme as app branding under name.
func fromTheme(name string, theme themesettings.Settings) AppBranding {
	return AppBranding{
		Name:           name,
		PrimaryColor:   theme.PrimaryColor,
		SecondaryColor: theme.AccentColor,
		TextColor:      theme.TextColor,
		SurfaceColor:   theme.SurfaceColor,
		BorderColor:    theme.BorderColor,
		LinkColor:      theme.LinkColor,
		SuccessColor:   theme.SuccessColor,
		WarningColor:   theme.WarningColor,
		ErrorColor:     theme.ErrorColor,
		HeaderColor:    theme.TopbarColor,
		FontFamily:     theme.FontFamily,
		HasLogo:        theme.HasLogo,
	}
}

// ErrNoAppLogo is AppBrandingResolver.Logo's answer for a request without one.
var ErrNoAppLogo = errors.New("proofing: no app branding logo")

type settingsGetter interface {
	Get(ctx context.Context, orgID uuid.UUID) (Settings, error)
}

type appBrandingBrands interface {
	Get(ctx context.Context, orgID, id uuid.UUID) (Brand, error)
	Logo(ctx context.Context, orgID, id uuid.UUID) (Logo, error)
}

type appBrandingThemes interface {
	GetSettings(ctx context.Context, orgID uuid.UUID) (themesettings.Settings, error)
	GetLogo(ctx context.Context, orgID uuid.UUID) (themesettings.Logo, error)
}

// AppBrandingResolver picks a request's branding from who it was sent to and
// the brand it wears, never from anything the app sends. The org's theme is the
// one look, for every request, unless the org turned it off
// (Branding.ShowTheme). A request to a member wears it under the org's name; a
// request to an external person under the name its proofing mail signs with,
// with the brand it wears over the theme. A brand shows even where the org
// turned its theme off.
type AppBrandingResolver struct {
	requests *RequestStore
	settings settingsGetter
	brands   appBrandingBrands
	themes   appBrandingThemes
}

func NewAppBrandingResolver(requests *RequestStore, settings settingsGetter, brands appBrandingBrands,
	themes appBrandingThemes,
) *AppBrandingResolver {
	return &AppBrandingResolver{requests: requests, settings: settings, brands: brands, themes: themes}
}

// Branding is the org's requestID's branding, nil when the org shows no theme
// or set none.
func (r *AppBrandingResolver) Branding(ctx context.Context, orgID, requestID uuid.UUID) (*AppBranding, error) {
	settings, brand, shown, err := r.resolve(ctx, orgID, requestID)
	if err != nil || !shown {
		return nil, err
	}
	theme, err := r.themes.GetSettings(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("proofing: app branding org theme: %w", err)
	}
	out := fromTheme(settings.SignedAs(), theme)
	out.PrimaryColor = cmp.Or(settings.Branding.PrimaryColor, out.PrimaryColor)
	if brand != nil {
		out = brand.themed(out)
	}
	if out == (AppBranding{Name: out.Name}) {
		return nil, nil
	}
	return &out, nil
}

// Logo is the logo Branding reported, or ErrNoAppLogo.
func (r *AppBrandingResolver) Logo(ctx context.Context, orgID, requestID uuid.UUID) (Logo, error) {
	_, brand, shown, err := r.resolve(ctx, orgID, requestID)
	switch {
	case err != nil:
		return Logo{}, err
	case !shown:
		return Logo{}, ErrNoAppLogo
	case brand != nil && brand.HasLogo:
		return r.brands.Logo(ctx, orgID, brand.ID)
	}
	logo, err := r.themes.GetLogo(ctx, orgID)
	if errors.Is(err, themesettings.ErrNoLogo) {
		return Logo{}, ErrNoAppLogo
	}
	if err != nil {
		return Logo{}, fmt.Errorf("proofing: app branding org logo: %w", err)
	}
	return Logo{Bytes: logo.Bytes, ContentType: logo.ContentType}, nil
}

// resolve is requestID's settings, an external person's with the brand it
// wears over the org's branding, that brand, and whether the request shows a
// theme: the org's switch, or a brand.
func (r *AppBrandingResolver) resolve(ctx context.Context, orgID, requestID uuid.UUID) (Settings, *Brand, bool, error) {
	kind, _, err := r.requests.SubjectKindOf(ctx, orgID, requestID)
	if err != nil {
		return Settings{}, nil, false, err
	}
	settings, err := r.settings.Get(ctx, orgID)
	if err != nil {
		return Settings{}, nil, false, fmt.Errorf("proofing: app branding settings: %w", err)
	}
	if kind != SubjectExternal {
		settings.Branding = Branding{ShowTheme: settings.Branding.ShowTheme}
		return settings, nil, settings.Branding.ShowTheme, nil
	}
	brand, err := r.requestBrand(ctx, orgID, requestID)
	if err != nil {
		return Settings{}, nil, false, err
	}
	return settings.wearing(brand), brand, settings.Branding.ShowTheme || brand != nil, nil
}

// requestBrand is the brand requestID wears, nil for none or one removed.
func (r *AppBrandingResolver) requestBrand(ctx context.Context, orgID, requestID uuid.UUID) (*Brand, error) {
	if r.brands == nil {
		return nil, nil
	}
	brandID, err := r.requests.BrandOf(ctx, orgID, requestID)
	if err != nil || brandID == nil {
		return nil, err
	}
	b, err := r.brands.Get(ctx, orgID, *brandID)
	if errors.Is(err, ErrBrandNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("proofing: app branding brand: %w", err)
	}
	return &b, nil
}
