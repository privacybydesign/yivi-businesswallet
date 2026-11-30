package proofing

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
)

// brandResponse is a brand as the wallet and the API show it. LogoURI is ""
// without a logo and carries a version so a replaced logo is fetched again.
type brandResponse struct {
	ID             uuid.UUID `json:"id"`
	DisplayName    string    `json:"displayName"`
	SupportContact string    `json:"supportContact"`
	PrivacyURL     string    `json:"privacyUrl"`
	PrimaryColor   string    `json:"primaryColor"`
	HeaderColor    string    `json:"headerColor"`
	TextColor      string    `json:"textColor"`
	SurfaceColor   string    `json:"surfaceColor"`
	LinkColor      string    `json:"linkColor"`
	FontFamily     string    `json:"fontFamily"`
	LogoURI        string    `json:"logoUri"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// newBrandResponse is b as the caller at r reads it: the logo on the wallet's
// path (with the org's slug) or the API's.
func newBrandResponse(r *http.Request, b Brand) brandResponse {
	t := b.Theme
	out := brandResponse{
		ID: b.ID, DisplayName: b.DisplayName, SupportContact: b.SupportContact, PrivacyURL: b.PrivacyURL,
		PrimaryColor: t.PrimaryColor, HeaderColor: t.HeaderColor, TextColor: t.TextColor,
		SurfaceColor: t.SurfaceColor, LinkColor: t.LinkColor, FontFamily: t.FontFamily,
		CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt,
	}
	if !b.HasLogo {
		return out
	}
	base := "/api/v1/proofing/brands/"
	if slug := r.PathValue("slug"); slug != "" {
		base = "/api/v1/orgs/" + url.PathEscape(slug) + "/identity-proofing/brands/"
	}
	out.LogoURI = fmt.Sprintf("%s%s/logo?v=%d", base, b.ID, b.UpdatedAt.Unix())
	return out
}

type brandListResponse struct {
	Brands []brandResponse `json:"brands"`
}

func brandID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue("brandID"))
	if err != nil {
		return uuid.Nil, ErrBrandNotFound
	}
	return id, nil
}

func (h *Handler) listBrands(w http.ResponseWriter, r *http.Request) error {
	brands, err := h.service.Brands(r.Context(), orgFromRequest(r))
	if err != nil {
		return mapError(err)
	}
	out := brandListResponse{Brands: make([]brandResponse, 0, len(brands))}
	for _, b := range brands {
		out.Brands = append(out.Brands, newBrandResponse(r, b))
	}
	respond.JSON(w, r, http.StatusOK, out)
	return nil
}

func (h *Handler) getBrand(w http.ResponseWriter, r *http.Request) error {
	id, err := brandID(r)
	if err != nil {
		return mapError(err)
	}
	b, err := h.service.Brand(r.Context(), orgFromRequest(r), id)
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, newBrandResponse(r, b))
	return nil
}

// brandForm reads a brand's multipart form: its fields, and a logo file or
// removeLogo=true.
func brandForm(w http.ResponseWriter, r *http.Request) (Brand, LogoChange, error) {
	if err := parseBrandingForm(w, r); err != nil {
		return Brand{}, LogoChange{}, err
	}
	logo, err := parseLogo(r)
	if err != nil {
		return Brand{}, LogoChange{}, err
	}
	return Brand{
		DisplayName:    r.FormValue("displayName"),
		SupportContact: r.FormValue("supportContact"),
		PrivacyURL:     r.FormValue("privacyUrl"),
		Theme: BrandTheme{
			PrimaryColor: r.FormValue("primaryColor"), HeaderColor: r.FormValue("headerColor"),
			TextColor: r.FormValue("textColor"), SurfaceColor: r.FormValue("surfaceColor"),
			LinkColor: r.FormValue("linkColor"), FontFamily: r.FormValue("fontFamily"),
		},
	}, logo, nil
}

func (h *Handler) createBrand(w http.ResponseWriter, r *http.Request) error {
	b, logo, err := brandForm(w, r)
	if err != nil {
		return err
	}
	saved, err := h.service.CreateBrand(r.Context(), orgFromRequest(r), b, logo)
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusCreated, newBrandResponse(r, saved))
	return nil
}

func (h *Handler) updateBrand(w http.ResponseWriter, r *http.Request) error {
	id, err := brandID(r)
	if err != nil {
		return mapError(err)
	}
	b, logo, err := brandForm(w, r)
	if err != nil {
		return err
	}
	b.ID = id
	saved, err := h.service.UpdateBrand(r.Context(), orgFromRequest(r), b, logo)
	if err != nil {
		return mapError(err)
	}
	respond.JSON(w, r, http.StatusOK, newBrandResponse(r, saved))
	return nil
}

func (h *Handler) deleteBrand(w http.ResponseWriter, r *http.Request) error {
	id, err := brandID(r)
	if err != nil {
		return mapError(err)
	}
	if err := h.service.DeleteBrand(r.Context(), orgFromRequest(r), id); err != nil {
		return mapError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handler) serveBrandLogo(w http.ResponseWriter, r *http.Request) error {
	id, err := brandID(r)
	if err != nil {
		return mapError(err)
	}
	logo, err := h.service.BrandLogo(r.Context(), orgFromRequest(r), id)
	if err != nil {
		return mapError(err)
	}
	writeLogo(w, r, logo)
	return nil
}
