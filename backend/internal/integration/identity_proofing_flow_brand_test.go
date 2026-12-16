//go:build integration

package integration

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/audit"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/themesettings"
)

// A flow's default brand is set by an admin or through the API, and a hosted
// session on the flow wears it on its page (its name, its colour as the page's
// theme, its logo; the org's white-label and contact for the rest) unless it
// names another brand. Without one the page wears the org's branding again.
func TestFlowBrandHTTPFlow(t *testing.T) {
	env := setup(t)
	orgID := env.createOrg("Acme", "acme")
	me := env.login("admin@acme.test")
	env.addMembership(me.ID, orgID, organization.RoleAdmin)

	flow := env.proofingDefaultFlow("acme")
	key := env.proofingKey("acme", "Portal")
	path := "/api/v1/orgs/acme/identity-proofing/flows/" + flow.ID + "/brand"
	logo := testLogoPNG(t)
	var orgLogo bytes.Buffer
	if err := png.Encode(&orgLogo, image.NewGray(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatalf("encode org logo: %v", err)
	}

	type flowBrand struct {
		BrandID *string `json:"brandId"`
	}
	if got := decodeJSON[flowBrand](t, env.do(http.MethodGet, path, nil)); got.BrandID != nil {
		t.Errorf("a flow never set = %v, want no brand", *got.BrandID)
	}

	// The org's branding and theme are what a field a brand leaves empty falls
	// back to.
	if _, err := themesettings.NewStore(env.pool, audit.NopRecorder{}).Save(context.Background(), orgID,
		themesettings.SettingsInput{PrimaryColor: "#1F5B4A", AccentColor: "#112233"},
		themesettings.LogoUpdate{Replace: true, Logo: themesettings.Logo{Bytes: orgLogo.Bytes(), ContentType: contentTypePNG}}); err != nil {
		t.Fatalf("save org theme: %v", err)
	}
	resp := env.putBranding("acme", map[string]string{
		"displayName": "Acme Identity", "supportContact": "help@acme.example",
	}, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("save org branding = %d, want 200", resp.StatusCode)
	}
	_ = resp.Body.Close()

	resp = env.sendBrandForm(http.MethodPost, "/api/v1/orgs/acme/identity-proofing/brands", "",
		map[string]string{"displayName": "Acme Reizen", "primaryColor": "#22337A"}, logo)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create brand = %d, want 201", resp.StatusCode)
	}
	reizen := decodeJSON[brandView](t, resp)

	wantProofingError(t, "an unknown brand",
		env.putJSON(path, map[string]any{"brandId": "3b7c2a6e-1f4d-4e8a-9c21-5d6f7a8b9c0d"}),
		http.StatusUnprocessableEntity, "brand_not_found")
	wantProofingError(t, "an unknown flow",
		env.putJSON("/api/v1/orgs/acme/identity-proofing/flows/nope/brand", map[string]any{"brandId": reizen.ID}),
		http.StatusUnprocessableEntity, "flow_not_found")

	// Set through the API, read in the wallet.
	resp = env.apiCall(http.MethodPut, "/api/v1/proofing/flows/"+flow.ID+"/brand", key.Secret, map[string]any{"brandId": reizen.ID})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("set flow brand = %d, want 200", resp.StatusCode)
	}
	_ = resp.Body.Close()
	if got := decodeJSON[flowBrand](t, env.do(http.MethodGet, path, nil)); got.BrandID == nil || *got.BrandID != reizen.ID {
		t.Errorf("flow brand = %v, want %s", got.BrandID, reizen.ID)
	}

	hostedPage := func() string {
		t.Helper()
		resp := env.apiCall(http.MethodPost, "/api/v1/proofing/sessions", key.Secret, map[string]any{"hosted": true})
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("create hosted = %d, want 201", resp.StatusCode)
		}
		_, token, _ := strings.Cut(decodeJSON[struct {
			HostedURL string `json:"hostedUrl"`
		}](t, resp).HostedURL, "/p/")
		return "/api/v1/proof/" + token
	}
	wantHostedPageBranding(t, env, hostedPage(), "flow brand",
		hostedPageLook{name: "Acme Reizen", own: "#22337A", color: "#22337A", logo: logo})

	// Back to none: a new session wears the org's name and theme.
	resp = env.putJSON(path, map[string]any{"brandId": nil})
	if got := decodeJSON[flowBrand](t, resp); got.BrandID != nil {
		t.Errorf("after clearing = %v, want no brand", *got.BrandID)
	}
	wantHostedPageBranding(t, env, hostedPage(), "the org's",
		hostedPageLook{name: "Acme Identity", color: "#1F5B4A", logo: orgLogo.Bytes()})
	if got := env.auditCount(orgID, "identity_proofing.flow_brand_configured"); got != 2 {
		t.Errorf("flow brand audits = %d, want 2", got)
	}
}

// flowHostedPage is the hosted page of a session as it wears a branding: the
// org's name and branding, and the theme it takes from them.
type flowHostedPage struct {
	Organization struct {
		Name     string         `json:"name"`
		Branding hostedBranding `json:"branding"`
	} `json:"organization"`
	Theme *struct {
		PrimaryColor   string `json:"primaryColor"`
		SecondaryColor string `json:"secondaryColor"`
		HeaderColor    string `json:"headerColor"`
	} `json:"theme"`
}

// hostedPageLook is what a hosted page should wear: its name, the branding's
// own colour, the theme's colour, and the logo's bytes.
type hostedPageLook struct {
	name, own, color string
	logo             []byte
}

// wantHostedPageBranding checks that the hosted page at hostedPath wears want,
// over the org's contact and the theme's second colour.
func wantHostedPageBranding(t *testing.T, env *testEnv, hostedPath, when string, want hostedPageLook) {
	t.Helper()
	name, own, color, logo := want.name, want.own, want.color, want.logo
	page := decodeJSON[flowHostedPage](t, env.apiCall(http.MethodGet, hostedPath, "", nil))
	b := page.Organization.Branding
	if page.Organization.Name != name || b.DisplayName != name || b.PrimaryColor != own ||
		b.SupportContact != "help@acme.example" || !strings.HasPrefix(b.LogoURI, hostedPath+"/logo") {
		t.Errorf("%s: hosted page = %+v; want %s in %q with a logo, over the org's contact", when, page, name, own)
	}
	if page.Theme == nil || page.Theme.PrimaryColor != color || page.Theme.SecondaryColor != "#112233" {
		t.Errorf("%s: hosted theme = %+v; want %s over the theme's second colour", when, page.Theme, color)
	}
	served := env.apiCall(http.MethodGet, hostedPath+"/logo", "", nil)
	if body, _ := io.ReadAll(served.Body); served.StatusCode != http.StatusOK || !bytes.Equal(body, logo) {
		t.Errorf("%s: hosted logo = %d, want 200 with the right logo", when, served.StatusCode)
	}
	_ = served.Body.Close()
}
