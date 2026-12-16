package proofing

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/email"
)

// fakeBrands holds an org's brands in memory.
type fakeBrands struct {
	byID  map[uuid.UUID]Brand
	logos map[uuid.UUID]Logo
}

func newFakeBrands() *fakeBrands {
	return &fakeBrands{byID: map[uuid.UUID]Brand{}, logos: map[uuid.UUID]Logo{}}
}

func (f *fakeBrands) List(context.Context, uuid.UUID) ([]Brand, error) {
	out := []Brand{}
	for _, b := range f.byID {
		out = append(out, b)
	}
	return out, nil
}

func (f *fakeBrands) Get(_ context.Context, _, id uuid.UUID) (Brand, error) {
	b, ok := f.byID[id]
	if !ok {
		return Brand{}, ErrBrandNotFound
	}
	return b, nil
}

func (f *fakeBrands) Create(_ context.Context, _ uuid.UUID, b Brand, logo LogoChange) (Brand, error) {
	b.ID = uuid.New()
	b.HasLogo = logo.Replace && len(logo.Logo.Bytes) > 0
	f.byID[b.ID] = b
	f.logos[b.ID] = logo.Logo
	return b, nil
}

func (f *fakeBrands) Update(_ context.Context, _ uuid.UUID, b Brand, _ LogoChange) (Brand, error) {
	if _, ok := f.byID[b.ID]; !ok {
		return Brand{}, ErrBrandNotFound
	}
	f.byID[b.ID] = b
	return b, nil
}

func (f *fakeBrands) Delete(_ context.Context, _, id uuid.UUID) error {
	if _, ok := f.byID[id]; !ok {
		return ErrBrandNotFound
	}
	delete(f.byID, id)
	return nil
}

func (f *fakeBrands) Logo(_ context.Context, _, id uuid.UUID) (Logo, error) {
	if !f.byID[id].HasLogo {
		return Logo{}, ErrNoLogo
	}
	return f.logos[id], nil
}

// fakeFlowBrands holds each flow's default brand in memory.
type fakeFlowBrands struct {
	byFlow map[string]uuid.UUID
}

func (f *fakeFlowBrands) Get(_ context.Context, _ uuid.UUID, flowID string) (*uuid.UUID, error) {
	id, ok := f.byFlow[flowID]
	if !ok {
		return nil, nil
	}
	return &id, nil
}

func (f *fakeFlowBrands) All(context.Context, uuid.UUID) (map[string]uuid.UUID, error) {
	return f.byFlow, nil
}

func (f *fakeFlowBrands) Save(_ context.Context, _ uuid.UUID, flowID string, brandID *uuid.UUID) error {
	if f.byFlow == nil {
		f.byFlow = map[string]uuid.UUID{}
	}
	if brandID == nil {
		delete(f.byFlow, flowID)
		return nil
	}
	f.byFlow[flowID] = *brandID
	return nil
}

const contentTypePNG = "image/png"

var brandLogo = Logo{Bytes: []byte("\x89PNG brand"), ContentType: contentTypePNG}

// brandFixture is a fixture whose org has a branding of its own, with a brand
// for a reseller's customer.
func brandFixture(t *testing.T) (fixture, Brand) {
	t.Helper()
	f := newFixture()
	f.svc.brands = newFakeBrands()
	f.svc.flowBrands = &fakeFlowBrands{}
	ctx := context.Background()
	if _, err := f.svc.SaveBranding(ctx, testOrg.ID, Branding{
		DisplayName:    "Acme Verzekeringen",
		SupportContact: "help@acme.example", PrivacyURL: "https://acme.example/privacy",
	}); err != nil {
		t.Fatalf("SaveBranding: %v", err)
	}
	b, err := f.svc.CreateBrand(ctx, testOrg, Brand{
		DisplayName: " Klant BV ", PrivacyURL: "https://klant.example/privacy",
		Theme: BrandTheme{PrimaryColor: "#0055AA", HeaderColor: "#FFCC00", LinkColor: "#123456", FontFamily: "Inter, sans-serif"},
	}, LogoChange{Replace: true, Logo: brandLogo})
	if err != nil {
		t.Fatalf("CreateBrand: %v", err)
	}
	return f, b
}

func TestCheckBrand(t *testing.T) {
	for name, b := range map[string]Brand{
		"no name":      {DisplayName: "  "},
		"bad colour":   {DisplayName: "Klant", Theme: BrandTheme{HeaderColor: "blue"}},
		"bad font":     {DisplayName: "Klant", Theme: BrandTheme{FontFamily: "Inter; color: red"}},
		"http privacy": {DisplayName: "Klant", PrivacyURL: "http://klant.example/privacy"},
	} {
		if _, err := checkBrand(b); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: err = %v, want ErrInvalidInput", name, err)
		}
	}
	got, err := checkBrand(Brand{DisplayName: " Klant ", Theme: BrandTheme{LinkColor: " #aa0000 "}})
	if err != nil || got.DisplayName != "Klant" || got.Theme.LinkColor != "#aa0000" {
		t.Errorf("checkBrand = %+v, %v; want it trimmed", got, err)
	}
}

// A brand's colours and font go over the app branding; what it leaves empty
// stays the theme's.
func TestBrandThemed(t *testing.T) {
	base := AppBranding{Name: "Acme", PrimaryColor: "#111111", SecondaryColor: "#222222", HeaderColor: "#333333", FontFamily: "Arial"}
	got := Brand{Theme: BrandTheme{PrimaryColor: "#0055aa", FontFamily: "Inter"}, HasLogo: true}.themed(base)
	want := base
	want.PrimaryColor, want.FontFamily, want.HasLogo = "#0055aa", "Inter", true
	if got != want {
		t.Errorf("themed = %+v, want %+v", got, want)
	}
}

// The mail of a request wearing a brand signs with its name and shows its
// colour and logo; the rest stays the org's.
func TestMailWearsBrand(t *testing.T) {
	f, brand := brandFixture(t)
	if _, err := f.svc.CreateRequest(context.Background(), testOrg, sam,
		NewRequest{SubjectEmail: "anna@example.org", FlowID: chipFlow.ID, BrandID: &brand.ID}); err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	m := f.mailer.sent[0].mail
	if m.OrgName != "Klant BV" || m.SupportContact != "help@acme.example" || m.PrivacyURL != "https://klant.example/privacy" ||
		m.Brand == nil || m.Brand.PrimaryColor != "#0055AA" || !bytes.Equal(m.Brand.Logo.Bytes, brandLogo.Bytes) {
		t.Errorf("mail = %+v; want the brand's name, colour, privacy link and logo, the org's contact", m)
	}
	if m.Brand != nil && (m.Brand.Seeds.LinkColor != "#123456" || m.Brand.Seeds.FontFamily != "Inter, sans-serif") {
		t.Errorf("mail seeds = %+v; want the brand's link colour and font", m.Brand.Seeds)
	}
}

// The hosted page of a request wearing a brand shows it and serves its logo;
// once the brand is removed, the org's branding shows again.
func TestHostedWearsBrand(t *testing.T) {
	f, brand := brandFixture(t)
	f.svc.SetHostedBaseURL(testHostedBase)
	ctx := context.Background()
	sent, err := f.svc.CreateRequest(ctx, testOrg, Requester{Name: "Portal key", APIKeyID: new(uuid.UUID)},
		NewRequest{Channel: ChannelHosted, FlowID: chipFlow.ID, BrandID: &brand.ID})
	if err != nil {
		t.Fatalf("CreateRequest(hosted): %v", err)
	}
	token := sent.HostedURL[len(testHostedBase):]

	hosted, err := f.svc.HostedRequest(ctx, token)
	if err != nil {
		t.Fatalf("HostedRequest: %v", err)
	}
	if hosted.Settings.SignedAs() != "Klant BV" || hosted.Settings.Branding.PrimaryColor != "#0055AA" {
		t.Errorf("hosted settings = %+v, want the brand's name and colour", hosted.Settings)
	}
	if logo, err := f.svc.HostedLogo(ctx, token); err != nil || !bytes.Equal(logo.Bytes, brandLogo.Bytes) {
		t.Errorf("HostedLogo = %q, %v; want the brand's", logo.Bytes, err)
	}

	if err := f.svc.DeleteBrand(ctx, testOrg, brand.ID); err != nil {
		t.Fatalf("DeleteBrand: %v", err)
	}
	hosted, err = f.svc.HostedRequest(ctx, token)
	if err != nil || hosted.Settings.SignedAs() != "Acme Verzekeringen" {
		t.Errorf("after removing the brand = %+v, %v; want the org's branding", hosted.Settings, err)
	}
	if _, err := f.svc.HostedLogo(ctx, token); !errors.Is(err, ErrNoLogo) {
		t.Errorf("HostedLogo after removing = %v; want ErrNoLogo (the theme's)", err)
	}
}

// A brand that is not one of the org's, or one on a member's request, is
// refused before anything is sent.
func TestSendRefusesBrand(t *testing.T) {
	f, brand := brandFixture(t)
	ctx := context.Background()
	unknown := uuid.New()
	if _, err := f.svc.CreateRequest(ctx, testOrg, sam,
		NewRequest{SubjectEmail: "anna@example.org", FlowID: chipFlow.ID, BrandID: &unknown}); !errors.Is(err, ErrBrandNotFound) {
		t.Errorf("unknown brand: err = %v, want ErrBrandNotFound", err)
	}
	if _, err := f.svc.CreateRequest(ctx, testOrg, sam,
		NewRequest{SubjectUserID: alex.UserID, FlowID: appFlow.ID, BrandID: &brand.ID}); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("member with a brand: err = %v, want ErrInvalidInput", err)
	}
	if len(f.mailer.sent) != 0 || len(f.requests.created) != 0 {
		t.Errorf("sent %d mails, stored %d requests; want none", len(f.mailer.sent), len(f.requests.created))
	}
}

// previewingMailer records the mail a preview renders.
type previewingMailer struct {
	*fakeMailer
	previewed []email.ProofingMail
}

func (m *previewingMailer) PreviewIdentityProofingRequested(_ context.Context, _ uuid.UUID, mail email.ProofingMail, _ *email.PreviewTheme) (email.Body, error) {
	m.previewed = append(m.previewed, mail)
	return email.Body{Subject: mail.OrgName}, nil
}

// A brand form's preview signs with the draft's name, and shows the saved
// brand's logo unless the form replaces or removes it.
func TestPreviewMailWithBrand(t *testing.T) {
	f, brand := brandFixture(t)
	mailer := &previewingMailer{fakeMailer: f.mailer}
	f.svc.mailer = mailer
	ctx := context.Background()
	preview := func(logo LogoChange) email.ProofingMail {
		t.Helper()
		if _, err := f.svc.PreviewMail(ctx, testOrg, MailPreviewInput{
			Brand: &Brand{DisplayName: "Klant Nieuw", Theme: BrandTheme{PrimaryColor: "#123456"}}, BrandID: &brand.ID, Logo: logo,
		}); err != nil {
			t.Fatalf("PreviewMail: %v", err)
		}
		return mailer.previewed[len(mailer.previewed)-1]
	}
	if m := preview(LogoChange{}); m.OrgName != "Klant Nieuw" || m.Brand.PrimaryColor != "#123456" ||
		!bytes.Equal(m.Brand.Logo.Bytes, brandLogo.Bytes) {
		t.Errorf("preview = %+v; want the draft's name and colour, the saved logo", m)
	}
	if m := preview(LogoChange{Replace: true}); len(m.Brand.Logo.Bytes) != 0 {
		t.Errorf("preview with the logo removed = %q, want none", m.Brand.Logo.Bytes)
	}
}

// A flow's default brand is what its external requests wear unless they name
// another; a member's request wears none. The flow's brand is one of the org's.
func TestFlowDefaultBrand(t *testing.T) {
	f, brand := brandFixture(t)
	ctx := context.Background()
	unknown := uuid.New()
	if err := f.svc.SaveFlowBrand(ctx, testOrg, chipFlow.ID, &unknown); !errors.Is(err, ErrBrandNotFound) {
		t.Errorf("SaveFlowBrand(unknown) = %v, want ErrBrandNotFound", err)
	}
	if err := f.svc.SaveFlowBrand(ctx, testOrg, chipFlow.ID, &brand.ID); err != nil {
		t.Fatalf("SaveFlowBrand: %v", err)
	}
	if got, err := f.svc.FlowBrand(ctx, testOrg, chipFlow.ID); err != nil || got == nil || *got != brand.ID {
		t.Errorf("FlowBrand = %v, %v; want %s", got, err, brand.ID)
	}

	f.sendExternal(t, "anna@example.org", "")
	if got := f.requests.created[0].BrandID; got == nil || *got != brand.ID {
		t.Errorf("request brand = %v, want the flow's", got)
	}
	if m := f.mailer.sent[0].mail; m.OrgName != "Klant BV" {
		t.Errorf("mail signs as %q, want the flow's brand", m.OrgName)
	}

	other, err := f.svc.CreateBrand(ctx, testOrg, Brand{DisplayName: "Andere Klant"}, LogoChange{})
	if err != nil {
		t.Fatalf("CreateBrand: %v", err)
	}
	if _, err := f.svc.CreateRequest(ctx, testOrg, sam,
		NewRequest{SubjectEmail: "bram@example.org", FlowID: chipFlow.ID, BrandID: &other.ID}); err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	if got := f.requests.created[1].BrandID; got == nil || *got != other.ID {
		t.Errorf("request brand = %v, want the one it named", got)
	}

	if err := f.svc.SaveFlowBrand(ctx, testOrg, appFlow.ID, &brand.ID); err != nil {
		t.Fatalf("SaveFlowBrand(appFlow): %v", err)
	}
	if _, err := f.svc.CreateRequest(ctx, testOrg, sam, NewRequest{SubjectUserID: alex.UserID, FlowID: appFlow.ID}); err != nil {
		t.Fatalf("CreateRequest(member): %v", err)
	}
	if got := f.requests.created[2].BrandID; got != nil {
		t.Errorf("member's request brand = %v, want none", got)
	}
}
