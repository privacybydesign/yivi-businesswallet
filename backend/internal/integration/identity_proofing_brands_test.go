//go:build integration

package integration

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
)

type brandView struct {
	ID           string `json:"id"`
	DisplayName  string `json:"displayName"`
	PrimaryColor string `json:"primaryColor"`
	HeaderColor  string `json:"headerColor"`
	LogoURI      string `json:"logoUri"`
}

// sendBrandForm sends a brand's multipart form to path, as the logged-in user,
// or with key as its API key when key is set.
func (e *testEnv) sendBrandForm(method, path, key string, fields map[string]string, logo []byte) *http.Response {
	e.t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for name, value := range fields {
		if err := form.WriteField(name, value); err != nil {
			e.t.Fatalf("write form field %q: %v", name, err)
		}
	}
	if logo != nil {
		part, err := form.CreateFormFile("logo", "logo.png")
		if err != nil {
			e.t.Fatalf("create logo part: %v", err)
		}
		if _, err := part.Write(logo); err != nil {
			e.t.Fatalf("write logo part: %v", err)
		}
	}
	if err := form.Close(); err != nil {
		e.t.Fatalf("close form: %v", err)
	}
	req, err := http.NewRequest(method, e.server.URL+path, &body)
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	req.Header.Set(headerContentType, form.FormDataContentType())
	client := e.client
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	return resp
}

// An admin keeps the org's brands in the wallet and its software through the
// API; a hosted session made with a brand wears its name, colours and logo,
// and falls back to the org's once the brand is removed. Every change is
// audited.
func TestBrandsHTTPFlow(t *testing.T) {
	env := setup(t)
	orgID := env.createOrg("Acme", "acme")
	me := env.login("admin@acme.test")
	env.addMembership(me.ID, orgID, organization.RoleAdmin)
	env.proofingDefaultFlow("acme")
	key := env.proofingKey("acme", "Portal")
	wallet := "/api/v1/orgs/acme/identity-proofing/brands"
	api := "/api/v1/proofing/brands"
	logo := testLogoPNG(t)

	wantProofingError(t, "a brand without a name", env.sendBrandForm(http.MethodPost, wallet, "", map[string]string{"primaryColor": "#0055aa"}, nil),
		http.StatusBadRequest, "invalid_input")
	wantProofingError(t, "a bad colour", env.sendBrandForm(http.MethodPost, wallet, "", map[string]string{"displayName": "Klant", "headerColor": "blue"}, nil),
		http.StatusBadRequest, "invalid_input")

	resp := env.sendBrandForm(http.MethodPost, wallet, "", map[string]string{
		"displayName": "Klant BV", "primaryColor": "#0055AA", "headerColor": "#FFCC00",
	}, logo)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create brand = %d, want 201", resp.StatusCode)
	}
	brand := decodeJSON[brandView](t, resp)
	if brand.DisplayName != "Klant BV" || !strings.HasPrefix(brand.LogoURI, wallet+"/"+brand.ID+"/logo?v=") {
		t.Fatalf("created = %+v, want named Klant BV with its logo on the wallet's path", brand)
	}
	wantLogo(t, "brand logo", env.do(http.MethodGet, brand.LogoURI, nil), logo)

	resp = env.sendBrandForm(http.MethodPut, wallet+"/"+brand.ID, "", map[string]string{
		"displayName": "Klant BV", "primaryColor": "#0055AA", "headerColor": "#112233",
	}, nil)
	if got := decodeJSON[brandView](t, resp); got.HeaderColor != "#112233" || got.LogoURI == "" {
		t.Errorf("updated = %+v, want the new header colour and the logo kept", got)
	}

	// The API sees the same brands, its logo on the API's path.
	list := decodeJSON[struct {
		Brands []brandView `json:"brands"`
	}](t, env.apiCall(http.MethodGet, api, key.Secret, nil))
	if len(list.Brands) != 1 || list.Brands[0].ID != brand.ID || !strings.HasPrefix(list.Brands[0].LogoURI, api+"/") {
		t.Fatalf("API brands = %+v, want the one brand with its logo on the API's path", list.Brands)
	}

	wantProofingError(t, "an unknown brand",
		env.apiCall(http.MethodPost, "/api/v1/proofing/sessions", key.Secret, map[string]any{
			"hosted": true, "brandId": "3b7c2a6e-1f4d-4e8a-9c21-5d6f7a8b9c0d",
		}), http.StatusUnprocessableEntity, "brand_not_found")

	resp = env.apiCall(http.MethodPost, "/api/v1/proofing/sessions", key.Secret, map[string]any{"hosted": true, "brandId": brand.ID})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create hosted with a brand = %d, want 201", resp.StatusCode)
	}
	created := decodeJSON[struct {
		ID        string `json:"id"`
		HostedURL string `json:"hostedUrl"`
		BrandID   string `json:"brandId"`
	}](t, resp)
	if created.BrandID != brand.ID {
		t.Errorf("session brandId = %q, want %q", created.BrandID, brand.ID)
	}
	_, token, _ := strings.Cut(created.HostedURL, "/p/")
	hostedPath := "/api/v1/proof/" + token

	wantBrandedPage(t, decodeJSON[flowHostedPage](t, env.apiCall(http.MethodGet, hostedPath, "", nil)), hostedPath)
	wantLogo(t, "hosted logo", env.apiCall(http.MethodGet, hostedPath+"/logo", "", nil), logo)

	// Removed, the session falls back to the org's branding.
	if resp := env.apiCall(http.MethodDelete, api+"/"+brand.ID, key.Secret, nil); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("remove brand = %d, want 204", resp.StatusCode)
	}
	page := decodeJSON[flowHostedPage](t, env.apiCall(http.MethodGet, hostedPath, "", nil))
	if page.Organization.Name != "Acme" || page.Organization.Branding.LogoURI != "" {
		t.Errorf("hosted page after removal = %+v, want the org's name and no logo", page.Organization)
	}
	session := decodeJSON[struct {
		BrandID string `json:"brandId"`
	}](t, env.apiCall(http.MethodGet, "/api/v1/proofing/sessions/"+created.ID, key.Secret, nil))
	if session.BrandID != "" {
		t.Errorf("session brandId after removal = %q, want none", session.BrandID)
	}
	wantProofingError(t, "a removed brand", env.do(http.MethodGet, wallet+"/"+brand.ID, nil),
		http.StatusUnprocessableEntity, "brand_not_found")

	wantAudits(t, env, orgID, "identity_proofing.brand_created", "identity_proofing.brand_updated",
		"identity_proofing.brand_removed")
}

// wantLogo checks that resp serves logo.
func wantLogo(t *testing.T, what string, resp *http.Response, logo []byte) {
	t.Helper()
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !bytes.Equal(body, logo) {
		t.Errorf("%s = %d, want 200 with the uploaded PNG", what, resp.StatusCode)
	}
}

// wantBrandedPage checks that the hosted page at hostedPath wears the brand
// of TestBrandsHTTPFlow: its name, colours and logo.
func wantBrandedPage(t *testing.T, page flowHostedPage, hostedPath string) {
	t.Helper()
	org, theme := page.Organization, page.Theme
	if org.Name != "Klant BV" || org.Branding.PrimaryColor != "#0055AA" ||
		!strings.HasPrefix(org.Branding.LogoURI, hostedPath+"/logo") {
		t.Errorf("hosted page = %+v; want the brand's name, colour and logo", org)
	}
	if theme == nil || theme.PrimaryColor != "#0055AA" || theme.HeaderColor != "#112233" {
		t.Errorf("hosted theme = %+v; want the brand's colours", theme)
	}
}

// wantAudits checks that each action was audited once in the org.
func wantAudits(t *testing.T, env *testEnv, orgID uuid.UUID, actions ...string) {
	t.Helper()
	for _, action := range actions {
		if got := env.auditCount(orgID, action); got != 1 {
			t.Errorf("audit %s = %d, want 1", action, got)
		}
	}
}

// A brand is the org's own: another org's key and admins neither read it nor
// send with it.
func TestBrandsStayInOrg(t *testing.T) {
	env := setup(t)
	acmeID := env.createOrg("Acme", "acme")
	otherID := env.createOrg("Other", "other")
	me := env.login("admin@acme.test")
	env.addMembership(me.ID, acmeID, organization.RoleAdmin)
	env.addMembership(me.ID, otherID, organization.RoleAdmin)
	env.proofingDefaultFlow("other")
	otherKey := env.proofingKey("other", "Portal")

	resp := env.sendBrandForm(http.MethodPost, "/api/v1/orgs/acme/identity-proofing/brands", "", map[string]string{"displayName": "Klant BV"}, nil)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create brand = %d, want 201", resp.StatusCode)
	}
	brand := decodeJSON[brandView](t, resp)

	wantProofingError(t, "another org's brand read by key",
		env.apiCall(http.MethodGet, "/api/v1/proofing/brands/"+brand.ID, otherKey.Secret, nil),
		http.StatusUnprocessableEntity, "brand_not_found")
	wantProofingError(t, "another org's brand read in the wallet",
		env.do(http.MethodGet, "/api/v1/orgs/other/identity-proofing/brands/"+brand.ID, nil),
		http.StatusUnprocessableEntity, "brand_not_found")
	wantProofingError(t, "a session with another org's brand",
		env.apiCall(http.MethodPost, "/api/v1/proofing/sessions", otherKey.Secret, map[string]any{"hosted": true, "brandId": brand.ID}),
		http.StatusUnprocessableEntity, "brand_not_found")
}
