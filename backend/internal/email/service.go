package email

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/mailer"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/mailoauth"
)

// sendConfig is everything one send needs: the SMTP wire config, plus the app
// registration an XOAUTH2 org mints its bearer token from. The two are kept
// apart because the token is resolved per send and never stored — internal/mailer
// only ever sees the token, never the credentials behind it.
type sendConfig struct {
	Mailer mailer.Config
	OAuth  mailoauth.Credentials
}

// config is the settings surface the service needs (implemented by *Store).
type config interface {
	configFor(ctx context.Context, orgID uuid.UUID) (sendConfig, bool, error)
	// enabled reports whether the org has SMTP settings and they are switched on,
	// without opening the secrets a send needs.
	enabled(ctx context.Context, orgID uuid.UUID) (bool, error)
}

// tokenSource mints the OAuth2 bearer token an XOAUTH2 send authenticates with
// (implemented by *mailoauth.Microsoft). It is resolved here rather than in
// internal/mailer because net/smtp takes no context: a token fetch inside Send
// could not be bounded by the caller's deadline.
type tokenSource interface {
	Token(ctx context.Context, creds mailoauth.Credentials) (string, error)
}

// brandSource resolves an organization's presentational branding seeds (its theme
// palette and font) so mail carries the same look as the app. A failure here must
// never block a send: mail without the tenant's palette is a cosmetic loss, mail
// not sent is a broken flow.
type brandSource interface {
	MailBrandSeeds(ctx context.Context, orgID uuid.UUID) (Seeds, error)
	// MailLogo resolves the org's uploaded logo image, or an empty Logo when none is
	// set. Like the palette, a failure here is cosmetic and must not block a send.
	MailLogo(ctx context.Context, orgID uuid.UUID) (Logo, error)
}

// templateSource resolves the template a send uses: the organization's own edit
// when it has one, the shipped default otherwise (implemented by *Store). Like
// branding, a lookup failure falls back to the shipped copy rather than dropping
// the message.
type templateSource interface {
	ResolveTemplate(ctx context.Context, orgID uuid.UUID, kind Kind, locale Locale) (Template, error)
}

// Service sends transactional e-mail using an org's resolved SMTP config. It owns
// no message copy: every body comes from the template catalogue (catalog.go),
// rendered into the branded, mail-client-safe shell (shell.go).
type Service struct {
	settings  config
	sender    mailer.Sender
	tokens    tokenSource
	brand     brandSource
	templates templateSource
	// defaultLocale is the deployment's fallback mail language, used when the
	// recipient's own preference is unknown.
	defaultLocale Locale
	// platform is Yivi's own SMTP server, nil when the deployment has none.
	platform *mailer.Config
}

// YiviFromName is the sender name of the mail Yivi itself sends.
const YiviFromName = "Yivi Business Wallet"

// UsePlatformSMTP sets the SMTP server Yivi itself sends from.
func (s *Service) UsePlatformSMTP(cfg mailer.Config) { s.platform = &cfg }

// NewService builds the mail service. brand may be nil, in which case every
// message renders in the default Yivi palette. tokens may be nil, in which case
// an org configured for XOAUTH2 cannot send — a deployment that leaves it out has
// no OAuth path at all, and failing the send says so rather than falling back to
// a password the tenant does not have. The settings store doubles as the template
// source, so a tenant's edited copy is what a send renders.
func NewService(settings *Store, sender mailer.Sender, tokens tokenSource, brand brandSource, defaultLocale Locale) *Service {
	return &Service{settings: settings, sender: sender, tokens: tokens, brand: brand, templates: settings, defaultLocale: defaultLocale}
}

// Configured reports whether the organization can send mail: it has SMTP settings
// and they are enabled. It is for a flow that has to know before it starts
// something only a mail can finish. It reads no secret, so settings whose stored
// password cannot be opened still count: that is a failing send, not an
// organization that never set mail up.
func (s *Service) Configured(ctx context.Context, orgID uuid.UUID) (bool, error) {
	return s.settings.enabled(ctx, orgID)
}

// SendCredentialOffer notifies a natural-person recipient that a credential is
// ready, linking to the claim page. Returns ErrNotConfigured when the org has no
// usable SMTP settings.
func (s *Service) SendCredentialOffer(ctx context.Context, orgID uuid.UUID, to, orgName, credentialName, claimURL, txCode string) error {
	return s.send(ctx, orgID, KindCredentialOffer, []string{to}, map[string]string{
		varOrgName:        orgName,
		varCredentialName: credentialName,
		varClaimURL:       claimURL,
		varTxCode:         txCode,
	})
}

// SendCredentialRevoked tells a natural-person holder that orgName revoked a
// credential it issued them, and why. Returns ErrNotConfigured when the org has
// no usable SMTP settings.
func (s *Service) SendCredentialRevoked(ctx context.Context, orgID uuid.UUID, to, orgName, credentialName, reason string) error {
	return s.send(ctx, orgID, KindCredentialRevoked, []string{to}, map[string]string{
		varOrgName:        orgName,
		varCredentialName: credentialName,
		varReason:         reason,
	})
}

// SendInvitation notifies an invited person that they can join an organization,
// linking to the accept page. Returns ErrNotConfigured when the org has no
// usable SMTP settings.
func (s *Service) SendInvitation(ctx context.Context, orgID uuid.UUID, to, orgName, acceptURL string) error {
	return s.send(ctx, orgID, KindInvitation, []string{to}, map[string]string{
		varOrgName:   orgName,
		varAcceptURL: acceptURL,
	})
}

// SendPostguardNotification notifies each recipient that an organization has sent
// them an encrypted file via PostGuard, linking to the sealed package. Used for
// the PostGuard "own SMTP" delivery path, where the backend mails recipients
// itself instead of PostGuard's hosted service. Returns ErrNotConfigured when the
// org has no usable SMTP settings; on a per-recipient send failure it stops and
// returns that error.
func (s *Service) SendPostguardNotification(ctx context.Context, orgID uuid.UUID, recipients []string, orgName, message, downloadURL string) error {
	return s.send(ctx, orgID, KindPostguardFile, recipients, map[string]string{
		varOrgName:     orgName,
		varMessage:     message,
		varDownloadURL: downloadURL,
	})
}

// EventNotification is one recorded wallet event as the notification mail renders
// it. Action is the audit action, which the catalogue turns into the deployment's
// locale (EventLabel); Details is the already-summarised description of what
// changed, one "field: value" per line, and may be empty, in which case the
// template's details paragraph drops out.
type EventNotification struct {
	Action     string
	Details    string
	OccurredAt time.Time
	// AuditURL links to the organization's audit log, where the full record is.
	AuditURL string
}

// eventTimeLayout stamps the moment an event was recorded. It is UTC and
// numeric-only on purpose: a notification goes to an organization's admins, who
// may not share a locale, and this package's rule is that no copy lives in Go.
const eventTimeLayout = "2006-01-02 15:04 UTC"

// SendEventNotification tells an organization's admins about one event they
// subscribed to. Every admin is attempted even when one of them fails, and the
// failures come back joined: the dispatcher claims an event off the outbox before
// delivering it and never re-queues it, so one permanently rejecting mailbox would
// otherwise cost the notification for every admin after it (sendToEach).
//
// The mail renders in the deployment's locale, the same one for every admin of the
// org: neither a per-org nor a per-recipient language preference is stored yet.
// Returns ErrNotConfigured when the org has no usable SMTP settings, and an error
// when the catalogue has no name for the action — a notification that names the raw
// audit action would be worse than a logged gap.
func (s *Service) SendEventNotification(ctx context.Context, orgID uuid.UUID, recipients []string, orgName string, n EventNotification) error {
	locale := s.locale("")
	name, ok := EventLabel(n.Action, locale)
	if !ok {
		return fmt.Errorf("email: no %s name for event %q", locale, n.Action)
	}
	return s.sendToEach(ctx, orgID, KindEventNotification, locale, recipients, map[string]string{
		varOrgName:      orgName,
		varEventName:    name,
		varEventDetails: n.Details,
		varEventTime:    n.OccurredAt.UTC().Format(eventTimeLayout),
		varAuditURL:     n.AuditURL,
	})
}

// SendSignedDocument delivers a completed co-signed document to its recipient as a
// PDF attachment, with the org's cover message. Returns ErrNotConfigured when the
// org has no usable SMTP settings.
func (s *Service) SendSignedDocument(ctx context.Context, orgID uuid.UUID, to, orgName, message, filename string, pdf []byte) error {
	cfg, msg, err := s.compose(ctx, orgID, KindSignedDocument, s.locale(""), map[string]string{
		varOrgName: orgName,
		varMessage: message,
	})
	if err != nil {
		return err
	}
	msg.To = to
	msg.Attachments = []mailer.Attachment{{Filename: filename, ContentType: "application/pdf", Bytes: pdf}}
	return s.sender.Send(cfg, msg)
}

// SendSignatureRequested tells a selected member that a document is waiting for
// their signature, linking to the signing page. Returns ErrNotConfigured when the
// org has no usable SMTP settings.
func (s *Service) SendSignatureRequested(ctx context.Context, orgID uuid.UUID, to, orgName, documentName, signingURL string) error {
	return s.sendLocalized(ctx, orgID, KindSignatureRequested, s.locale(""), []string{to}, map[string]string{
		varOrgName:      orgName,
		varDocumentName: documentName,
		varSigningURL:   signingURL,
	})
}

// SendMandateGranted tells a member they were granted a mandate, linking to the
// wallet where it is listed. Returns ErrNotConfigured when the org has no usable
// SMTP settings.
func (s *Service) SendMandateGranted(ctx context.Context, orgID uuid.UUID, to, orgName, walletURL string) error {
	return s.send(ctx, orgID, KindMandateGranted, []string{to}, map[string]string{
		varOrgName:   orgName,
		varWalletURL: walletURL,
	})
}

// SendMandateRevoked tells a member a mandate of theirs was revoked. reason may
// be empty, in which case the template's reason paragraph drops out. Returns
// ErrNotConfigured when the org has no usable SMTP settings.
func (s *Service) SendMandateRevoked(ctx context.Context, orgID uuid.UUID, to, orgName, reason, walletURL string) error {
	return s.send(ctx, orgID, KindMandateRevoked, []string{to}, map[string]string{
		varOrgName:   orgName,
		varReason:    reason,
		varWalletURL: walletURL,
	})
}

// SendSignatureDeclined tells the request's creator that a selected signer
// refused to sign, linking back to the signing page. reason may be empty, in
// which case the template's reason paragraph drops out. Returns
// ErrNotConfigured when the org has no usable SMTP settings.
func (s *Service) SendSignatureDeclined(ctx context.Context, orgID uuid.UUID, to, orgName, documentName, signerName, reason, signingURL string) error {
	return s.send(ctx, orgID, KindSignatureDeclined, []string{to}, map[string]string{
		varOrgName:      orgName,
		varDocumentName: documentName,
		varSignerName:   signerName,
		varReason:       reason,
		varSigningURL:   signingURL,
	})
}

// SendIdentityReminder tells a member their re-identification is due soon,
// linking to the re-identification flow. Returns ErrNotConfigured when the org
// has no usable SMTP settings.
func (s *Service) SendIdentityReminder(ctx context.Context, orgID uuid.UUID, to, orgName, reidentifyURL, dueDate string) error {
	return s.send(ctx, orgID, KindIdentityReminder, []string{to}, map[string]string{
		varOrgName:       orgName,
		varReidentifyURL: reidentifyURL,
		varDueDate:       dueDate,
	})
}

// SendIdentityOverdue tells a member their re-identification is overdue, linking
// to the re-identification flow. Returns ErrNotConfigured when the org has no
// usable SMTP settings.
func (s *Service) SendIdentityOverdue(ctx context.Context, orgID uuid.UUID, to, orgName, reidentifyURL, dueDate string) error {
	return s.send(ctx, orgID, KindIdentityOverdue, []string{to}, map[string]string{
		varOrgName:       orgName,
		varReidentifyURL: reidentifyURL,
		varDueDate:       dueDate,
	})
}

// SendIdentityRequested tells a member an admin has requested they re-confirm
// their identity now, linking to the re-identification flow. reason may be
// empty, in which case the template's reason paragraph drops out. Returns
// ErrNotConfigured when the org has no usable SMTP settings.
func (s *Service) SendIdentityRequested(ctx context.Context, orgID uuid.UUID, to, orgName, reidentifyURL, reason string) error {
	return s.send(ctx, orgID, KindIdentityRequested, []string{to}, map[string]string{
		varOrgName:       orgName,
		varReidentifyURL: reidentifyURL,
		varReason:        reason,
	})
}

// SendVogRequested tells a member an admin has requested their VOG screening,
// linking into the app (a member being screened already has an account, unlike
// an invitee, so this is not a bearer-token link). reason may be empty, in
// which case the template's reason paragraph drops out. Returns
// ErrNotConfigured when the org has no usable SMTP settings.
func (s *Service) SendVogRequested(ctx context.Context, orgID uuid.UUID, to, orgName, vogURL, reason string) error {
	return s.send(ctx, orgID, KindVogRequested, []string{to}, map[string]string{
		varOrgName: orgName,
		varVogURL:  vogURL,
		varReason:  reason,
	})
}

// ProofingMail is one identity proofing request's mail: the vcmrtd deep link
// of an IPS session, which runs for ValidFor from the send. OrgName is who asks
// (the org, or the display name its proofing branding signs with);
// SupportContact and PrivacyURL are the branding's, and their paragraphs are
// left out when empty. Brand, when set, is the proofing branding's look in
// place of the org's theme.
type ProofingMail struct {
	To             string
	OrgName        string
	RequesterName  string
	DeepLink       string
	ValidFor       time.Duration
	SupportContact string
	PrivacyURL     string
	Brand          *ProofingBrand
	// Locale is the mail's language; empty is the deployment default.
	Locale Locale
}

// ProofingBrand is the proofing mail's look: its primary colour ("" is the
// org's) and its logo (none is the org's, as the Idem app and hosted page show).
type ProofingBrand struct {
	PrimaryColor string
	// Seeds are a brand's own text, background, border and link colours and
	// font; each one empty keeps the org theme's.
	Seeds Seeds
	Logo  Logo
}

// over is seeds with c's colours and font where set.
func (c ProofingBrand) over(seeds Seeds) Seeds {
	seeds.PrimaryColor = cmp.Or(c.PrimaryColor, seeds.PrimaryColor)
	seeds.TextColor = cmp.Or(c.Seeds.TextColor, seeds.TextColor)
	seeds.SurfaceColor = cmp.Or(c.Seeds.SurfaceColor, seeds.SurfaceColor)
	seeds.BorderColor = cmp.Or(c.Seeds.BorderColor, seeds.BorderColor)
	seeds.LinkColor = cmp.Or(c.Seeds.LinkColor, seeds.LinkColor)
	seeds.FontFamily = cmp.Or(c.Seeds.FontFamily, seeds.FontFamily)
	return seeds
}

// SendIdentityProofingRequested asks a person to prove their identity: a QR code
// and a button for the same vcmrtd deep link. Returns ErrNotConfigured when the
// org has no usable SMTP settings.
func (s *Service) SendIdentityProofingRequested(ctx context.Context, orgID uuid.UUID, m ProofingMail) error {
	cfg, msg, err := s.composeBranded(ctx, orgID, KindIdentityProofingRequested, s.locale(m.Locale), proofingVars(m), m.Brand)
	if err != nil {
		return err
	}
	msg.To = m.To
	return s.sender.Send(cfg, msg)
}

// PreviewTheme is an unsaved org theme a preview renders with in place of the
// saved one: its seeds and its logo (none shows the name as the wordmark), or
// with KeepLogo the saved logo.
type PreviewTheme struct {
	Seeds    Seeds
	Logo     Logo
	KeepLogo bool
}

// PreviewIdentityProofingRequested renders m as SendIdentityProofingRequested
// would send it, with the kind's sample deep link and validity, and its images
// inline for a sandboxed frame; with theme, in that theme instead of the saved
// one. Needs no SMTP configuration.
func (s *Service) PreviewIdentityProofingRequested(ctx context.Context, orgID uuid.UUID, m ProofingMail, theme *PreviewTheme) (Body, error) {
	locale := s.locale(m.Locale)
	vars, _ := SampleVariables(KindIdentityProofingRequested, locale, m.OrgName)
	vars[varRequesterName] = m.RequesterName
	vars[varSupportContact] = m.SupportContact
	vars[varPrivacyURL] = m.PrivacyURL
	tpl, err := s.templateFor(ctx, orgID, KindIdentityProofingRequested, locale)
	if err != nil {
		return Body{}, err
	}
	var brand Brand
	switch {
	case theme == nil && m.Brand == nil:
		brand = s.brandWithLogo(ctx, orgID, tpl)
	case theme == nil:
		brand = s.proofingBrand(ctx, orgID, tpl, *m.Brand)
	default:
		draft := *theme
		if draft.KeepLogo && templateHasLogoBlock(tpl) {
			draft.Logo = s.logoFor(ctx, orgID)
		}
		brand = previewBrand(tpl, draft, m.Brand)
	}
	body, err := Render(KindIdentityProofingRequested, locale, tpl, brand, vars)
	if err != nil {
		return Body{}, fmt.Errorf("email: render proofing mail preview: %w", err)
	}
	return inlinePreviewLogo(body), nil
}

// previewBrand is proofingBrand over an unsaved theme.
func previewBrand(tpl Template, theme PreviewTheme, proofing *ProofingBrand) Brand {
	seeds := theme.Seeds
	if proofing != nil {
		seeds = proofing.over(seeds)
	}
	brand := resolveBrand(seeds)
	if templateHasLogoBlock(tpl) {
		brand.Logo = theme.Logo
		if proofing != nil && proofing.Logo.present() {
			brand.Logo = proofing.Logo
		}
	}
	return brand
}

func proofingVars(m ProofingMail) map[string]string {
	return map[string]string{
		varOrgName:        m.OrgName,
		varRequesterName:  m.RequesterName,
		varProofingURL:    m.DeepLink,
		varValidMinutes:   strconv.Itoa(int(m.ValidFor / time.Minute)),
		varSupportContact: m.SupportContact,
		varPrivacyURL:     m.PrivacyURL,
	}
}

// SendVogReminder tells a member their VOG is expiring soon, linking into the
// app. Returns ErrNotConfigured when the org has no usable SMTP settings.
func (s *Service) SendVogReminder(ctx context.Context, orgID uuid.UUID, to, orgName, vogURL, dueDate string) error {
	return s.send(ctx, orgID, KindVogReminder, []string{to}, map[string]string{
		varOrgName: orgName,
		varVogURL:  vogURL,
		varDueDate: dueDate,
	})
}

// SendVogExpired tells a member their VOG has expired, linking into the app.
// Returns ErrNotConfigured when the org has no usable SMTP settings.
func (s *Service) SendVogExpired(ctx context.Context, orgID uuid.UUID, to, orgName, vogURL, dueDate string) error {
	return s.send(ctx, orgID, KindVogExpired, []string{to}, map[string]string{
		varOrgName: orgName,
		varVogURL:  vogURL,
		varDueDate: dueDate,
	})
}

// SendProviderDelisted tells an org's admins its wallet unit was revoked because
// we as provider are off the trusted list. It goes through Yivi's own SMTP server
// when there is one, so it reaches orgs without SMTP settings of their own. One
// failing mailbox does not cost the rest. Returns ErrNotConfigured when neither
// can send.
func (s *Service) SendProviderDelisted(ctx context.Context, orgID uuid.UUID, recipients []string, n ProviderNotice) error {
	return s.sendProviderNotice(ctx, orgID, KindProviderDelisted, recipients, n)
}

// SendProviderRelisted tells an org's admins its wallet is active again because
// we are back on the trusted list. Like SendProviderDelisted.
func (s *Service) SendProviderRelisted(ctx context.Context, orgID uuid.UUID, recipients []string, n ProviderNotice) error {
	return s.sendProviderNotice(ctx, orgID, KindProviderRelisted, recipients, n)
}

// ProviderNotice is what a Yivi notice to an org's admins names. PolicyURL may be
// empty until the revocation policy is published: its paragraph is then left out.
type ProviderNotice struct {
	OrgName   string
	WalletURL string
	PolicyURL string
}

// sendProviderNotice sends our notice in our wording and look, never the org's,
// through our own SMTP server or else the org's.
func (s *Service) sendProviderNotice(ctx context.Context, orgID uuid.UUID, kind Kind, recipients []string, n ProviderNotice) error {
	cfg, err := s.providerNoticeConfig(ctx, orgID)
	if err != nil {
		return err
	}
	locale := s.locale("")
	tpl, ok := DefaultTemplate(kind, locale)
	if !ok {
		return fmt.Errorf("email: no template for kind %q", kind)
	}
	brand := resolveBrand(Seeds{})
	brand.Logo = Logo{Bytes: yiviLogo, ContentType: "image/png"}
	brand.Wordmark = yiviWordmark
	body, err := Render(kind, locale, tpl, brand, map[string]string{
		varOrgName: n.OrgName, varWalletURL: n.WalletURL, varPolicyURL: n.PolicyURL,
	})
	if err != nil {
		return err
	}
	return s.deliverEach(cfg, messageOf(body), recipients)
}

func (s *Service) providerNoticeConfig(ctx context.Context, orgID uuid.UUID) (mailer.Config, error) {
	if s.platform != nil {
		return *s.platform, nil
	}
	resolved, ok, err := s.settings.configFor(ctx, orgID)
	if err != nil {
		return mailer.Config{}, err
	}
	if !ok {
		return mailer.Config{}, ErrNotConfigured
	}
	cfg, err := s.authenticate(ctx, resolved)
	cfg.FromName = YiviFromName
	return cfg, err
}

// SendPlatformText mails a plain-text message from Yivi's own SMTP server.
// Returns ErrNotConfigured when the deployment has none.
func (s *Service) SendPlatformText(recipients []string, subject, text string) error {
	if s.platform == nil {
		return ErrNotConfigured
	}
	htmlBody := "<p>" + strings.ReplaceAll(html.EscapeString(text), "\n", "<br>") + "</p>"
	return s.deliverEach(*s.platform, mailer.Message{Subject: subject, TextBody: text, HTMLBody: htmlBody}, recipients)
}

func (s *Service) deliverEach(cfg mailer.Config, msg mailer.Message, recipients []string) error {
	var failures []error
	var failed []string
	for _, to := range recipients {
		msg.To = to
		if err := s.sender.Send(cfg, msg); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", to, err))
			failed = append(failed, to)
		}
	}
	err := errors.Join(failures...)
	if err != nil && len(failed) < len(recipients) {
		return &PartialDeliveryError{Failed: failed, Err: err}
	}
	return err
}

// PartialDeliveryError is a send that reached some recipients but not Failed, so
// a caller that retries knows the others already have it.
type PartialDeliveryError struct {
	Failed []string
	Err    error
}

func (e *PartialDeliveryError) Error() string { return e.Err.Error() }

func (e *PartialDeliveryError) Unwrap() error { return e.Err }

// SendWalletCeased tells an org's admins its wallet was revoked because its
// activity ended. Like SendProviderDelisted.
func (s *Service) SendWalletCeased(ctx context.Context, orgID uuid.UUID, recipients []string, n ProviderNotice) error {
	return s.sendProviderNotice(ctx, orgID, KindWalletCeased, recipients, n)
}

// SendSpecimen sends a sample of one kind to a single address, rendered from the
// org's own template (or the shipped default) with the kind's sample variables, so
// an admin can check a real, fully branded message of that cause against their own
// inbox rather than against a browser preview. KindSMTPTest is the SMTP self-test.
// An empty locale means the deployment default. Returns ErrNotConfigured when the
// org has no usable SMTP settings.
func (s *Service) SendSpecimen(ctx context.Context, orgID uuid.UUID, kind Kind, locale Locale, to, orgName string) error {
	resolved := s.locale(locale)
	vars, ok := SampleVariables(kind, resolved, orgName)
	if !ok {
		return fmt.Errorf("email: unknown mail kind %q", kind)
	}
	return s.sendLocalized(ctx, orgID, kind, resolved, []string{to}, vars)
}

// Preview renders one message without sending it, from the template the caller
// supplies (a tenant's unsaved draft) or the org's stored one when tpl is nil, so
// the editor's preview and a delivered message come out of the same renderer.
// Needs no SMTP configuration: an org previews its copy before it has a server.
func (s *Service) Preview(ctx context.Context, orgID uuid.UUID, kind Kind, locale Locale, tpl *Template, orgName string) (Body, error) {
	locale = s.locale(locale)
	vars, ok := SampleVariables(kind, locale, orgName)
	if !ok {
		return Body{}, fmt.Errorf("email: unknown mail kind %q", kind)
	}
	var resolved Template
	if tpl != nil {
		resolved = *tpl
	} else {
		stored, err := s.templateFor(ctx, orgID, kind, locale)
		if err != nil {
			return Body{}, err
		}
		resolved = stored
	}
	body, err := Render(kind, locale, resolved, s.brandWithLogo(ctx, orgID, resolved), vars)
	if err != nil {
		return Body{}, &InvalidTemplateError{Reason: err}
	}
	// The preview iframe cannot resolve cid:, so the logo rides inline as a data:
	// URI instead — the same image, shown the way a sandboxed frame can render it.
	return inlinePreviewLogo(body), nil
}

// send resolves the org's SMTP config, locale, template and branding, renders the
// message once and delivers it to every recipient.
func (s *Service) send(ctx context.Context, orgID uuid.UUID, kind Kind, recipients []string, vars map[string]string) error {
	return s.sendLocalized(ctx, orgID, kind, s.locale(""), recipients, vars)
}

// locale resolves an explicit preference against the deployment default. Empty
// means "no preference". Per-recipient and per-org language preferences are not
// stored yet, so the deployment default is the only other preference there is;
// ResolveLocale already takes them in recipient -> org -> en order for when they
// are (see .ai/features/email-templates.md).
func (s *Service) locale(preference Locale) Locale {
	return ResolveLocale(string(preference), string(s.defaultLocale))
}

// sendLocalized renders the message once and delivers it to every recipient,
// stopping at the first failure: the flows that use it act on that error (a
// credential offer, a PostGuard package) and the send is retried by retrying the
// flow.
func (s *Service) sendLocalized(ctx context.Context, orgID uuid.UUID, kind Kind, locale Locale, recipients []string, vars map[string]string) error {
	cfg, msg, err := s.compose(ctx, orgID, kind, locale, vars)
	if err != nil {
		return err
	}
	for _, to := range recipients {
		msg.To = to
		if err := s.sender.Send(cfg, msg); err != nil {
			return err
		}
	}
	return nil
}

// sendToEach delivers to every recipient even when one of them fails, and returns
// the failures joined, each naming the address it belongs to. It is for a message
// with no second chance: there one rejecting mailbox has to cost its own recipient
// and not the rest of the list, which is the opposite trade-off from sendLocalized.
func (s *Service) sendToEach(ctx context.Context, orgID uuid.UUID, kind Kind, locale Locale, recipients []string, vars map[string]string) error {
	cfg, msg, err := s.compose(ctx, orgID, kind, locale, vars)
	if err != nil {
		return err
	}
	return s.deliverEach(cfg, msg, recipients)
}

// compose resolves the org's SMTP config, template and branding and renders the
// message, ready to hand to the sender once per recipient. The returned message
// carries no To: the caller sets it per recipient, so the body is rendered once
// however many addresses it goes to.
func (s *Service) compose(ctx context.Context, orgID uuid.UUID, kind Kind, locale Locale, vars map[string]string) (mailer.Config, mailer.Message, error) {
	return s.composeBranded(ctx, orgID, kind, locale, vars, nil)
}

// composeBranded is compose with the proofing branding's look, when set, in
// place of the org's theme.
func (s *Service) composeBranded(ctx context.Context, orgID uuid.UUID, kind Kind, locale Locale, vars map[string]string, proofing *ProofingBrand) (mailer.Config, mailer.Message, error) {
	resolved, ok, err := s.settings.configFor(ctx, orgID)
	if err != nil {
		return mailer.Config{}, mailer.Message{}, err
	}
	if !ok {
		return mailer.Config{}, mailer.Message{}, ErrNotConfigured
	}
	cfg, err := s.authenticate(ctx, resolved)
	if err != nil {
		return mailer.Config{}, mailer.Message{}, err
	}

	tpl, err := s.templateFor(ctx, orgID, kind, locale)
	if err != nil {
		return mailer.Config{}, mailer.Message{}, err
	}

	brand := s.brandWithLogo(ctx, orgID, tpl)
	if proofing != nil {
		brand = s.proofingBrand(ctx, orgID, tpl, *proofing)
	}
	body, err := Render(kind, locale, tpl, brand, vars)
	if err != nil {
		return mailer.Config{}, mailer.Message{}, err
	}

	return cfg, messageOf(body), nil
}

func messageOf(body Body) mailer.Message {
	var inline []mailer.InlineImage
	if body.InlineLogo != nil {
		inline = append(inline, mailer.InlineImage{
			ContentID:   body.InlineLogo.ContentID,
			ContentType: body.InlineLogo.ContentType,
			Bytes:       body.InlineLogo.Bytes,
		})
	}
	for _, img := range body.InlineQR {
		inline = append(inline, mailer.InlineImage{ContentID: img.ContentID, ContentType: img.ContentType, Bytes: img.Bytes})
	}
	return mailer.Message{
		Subject:  body.Subject,
		TextBody: body.TextBody,
		HTMLBody: body.HTMLBody,
		Inline:   inline,
	}
}

// authenticate completes the wire config with the credential the send presents.
// For a password org that is already done; for an XOAUTH2 org it mints the
// bearer token, which is short-lived and so belongs to the send rather than to
// the settings row.
func (s *Service) authenticate(ctx context.Context, resolved sendConfig) (mailer.Config, error) {
	cfg := resolved.Mailer
	if cfg.AuthMechanism != mailer.AuthXOAuth2 {
		return cfg, nil
	}
	if s.tokens == nil {
		return mailer.Config{}, fmt.Errorf("email: %s is configured but this deployment has no token source", mailer.AuthXOAuth2)
	}
	token, err := s.tokens.Token(ctx, resolved.OAuth)
	if err != nil {
		return mailer.Config{}, fmt.Errorf("email: acquiring the smtp access token: %w", err)
	}
	cfg.AccessToken = token
	return cfg, nil
}

// templateFor resolves the template to render: the org's own edit when it has
// one, the shipped default otherwise. A lookup failure logs and falls back to the
// shipped copy for the same reason branding does — a message in the default
// wording still delivers, a message not sent breaks the flow it belongs to.
func (s *Service) templateFor(ctx context.Context, orgID uuid.UUID, kind Kind, locale Locale) (Template, error) {
	if s.templates != nil {
		tpl, err := s.templates.ResolveTemplate(ctx, orgID, kind, locale)
		if err == nil {
			return tpl, nil
		}
		slog.WarnContext(ctx, "resolving the organization's mail template failed, sending the shipped default",
			"org_id", orgID, "kind", kind, "locale", locale, "error", err)
	}
	tpl, ok := DefaultTemplate(kind, locale)
	if !ok {
		return Template{}, fmt.Errorf("email: no template for kind %q", kind)
	}
	return tpl, nil
}

// proofingBrand is the org's palette and logo with the proofing branding's
// primary colour and logo over them, the logo only when the layout has a logo
// block.
func (s *Service) proofingBrand(ctx context.Context, orgID uuid.UUID, tpl Template, c ProofingBrand) Brand {
	brand := resolveBrand(c.over(s.seedsFor(ctx, orgID)))
	if templateHasLogoBlock(tpl) {
		brand.Logo = c.Logo
		if !brand.Logo.present() {
			brand.Logo = s.logoFor(ctx, orgID)
		}
	}
	return brand
}

// brandFor resolves the org's palette, falling back to the default Yivi look when
// there is no brand source or it errors: an unbranded mail still delivers.
func (s *Service) brandFor(ctx context.Context, orgID uuid.UUID) Brand {
	return resolveBrand(s.seedsFor(ctx, orgID))
}

// seedsFor is the org's theme seeds, or none (the default Yivi look) when there
// is no brand source or it errors.
func (s *Service) seedsFor(ctx context.Context, orgID uuid.UUID) Seeds {
	if s.brand == nil {
		return Seeds{}
	}
	seeds, err := s.brand.MailBrandSeeds(ctx, orgID)
	if err != nil {
		slog.WarnContext(ctx, "resolving mail branding failed, sending with the default palette",
			"org_id", orgID, "error", err)
		return Seeds{}
	}
	return seeds
}

// brandWithLogo resolves the palette and, only when the layout actually has a logo
// block, the org's logo image — so a template without one never triggers a logo
// read. A logo fetch failure is cosmetic (the block falls back to the wordmark) and
// never blocks the send.
func (s *Service) brandWithLogo(ctx context.Context, orgID uuid.UUID, tpl Template) Brand {
	brand := s.brandFor(ctx, orgID)
	if templateHasLogoBlock(tpl) {
		brand.Logo = s.logoFor(ctx, orgID)
	}
	return brand
}

// logoFor resolves the org's logo image, returning an empty Logo (the wordmark
// fallback) when there is no brand source, none is set, or the lookup fails.
func (s *Service) logoFor(ctx context.Context, orgID uuid.UUID) Logo {
	if s.brand == nil {
		return Logo{}
	}
	logo, err := s.brand.MailLogo(ctx, orgID)
	if err != nil {
		slog.WarnContext(ctx, "resolving the mail logo failed, sending without the logo image",
			"org_id", orgID, "error", err)
		return Logo{}
	}
	return logo
}
