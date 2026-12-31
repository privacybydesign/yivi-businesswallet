package proofing

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/documentcopy"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/email"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/flow"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/respond"
)

// ErrNoDocumentCopy is a check with no photo of its document to copy: one not
// approved, one whose flow took no photo, or one whose photo the engine no
// longer holds.
var ErrNoDocumentCopy = errors.New("proofing: no photo of the document to copy")

// DocumentCopy is the copy of an identity document as a PDF, with the name
// it is downloaded under.
type DocumentCopy struct {
	PDF      []byte
	Filename string
}

// DocumentCopy is the document an approved external check photographed,
// front and back as taken, on one PDF page under the person's name, for a
// client that asks for a copy of the identity document. It is read as
// AdminRequestResult reads the result, and audited the same way.
func (s *Service) DocumentCopy(ctx context.Context, orgID, id uuid.UUID, scope ReviewScope, locale email.Locale) (DocumentCopy, error) {
	req, identity, err := s.AdminRequestResult(ctx, orgID, id, scope)
	if err != nil {
		return DocumentCopy{}, err
	}
	if req.Status != StatusApproved || identity.Status != proofingprovider.StatusApproved || identity.DocumentImage == nil {
		return DocumentCopy{}, ErrNoDocumentCopy
	}
	return renderDocumentCopy(identity, locale)
}

// renderDocumentCopy is identity's document copy, labelled in locale.
func renderDocumentCopy(identity proofingprovider.Identity, locale email.Locale) (DocumentCopy, error) {
	labels := documentCopyLabelsFor(locale)
	images := make([][]byte, 0, 2)
	for _, img := range []*proofingprovider.Image{identity.DocumentImage, identity.DocumentImageBack} {
		if img == nil {
			continue
		}
		raw, err := decodeImage(img)
		if err != nil {
			return DocumentCopy{}, fmt.Errorf("proofing: document copy image: %w", err)
		}
		images = append(images, raw)
	}

	given, family := copyName(identity)
	lines := []string{labels.name + ": " + strings.TrimSpace(given+" "+family)}
	if identity.BirthDate != "" {
		lines = append(lines, labels.birthDate+": "+identity.BirthDate)
	}
	if ev := identity.Evidence; ev != nil {
		if document := labels.document(ev); document != "" {
			lines = append(lines, labels.documentLabel+": "+document)
		}
		if ev.ExpiryDate != "" {
			lines = append(lines, labels.expiry+": "+ev.ExpiryDate)
		}
	}
	if identity.CompletedAt != nil {
		lines = append(lines, labels.checked+": "+identity.CompletedAt.UTC().Format(time.DateOnly))
	}

	pdf, err := documentcopy.Render(documentcopy.Page{Title: labels.title, Lines: lines, Images: images})
	if err != nil {
		return DocumentCopy{}, fmt.Errorf("proofing: document copy: %w", err)
	}
	return DocumentCopy{PDF: pdf, Filename: copyFilename(labels.filePrefix, given, family)}, nil
}

// decodeImage is img's bytes.
func decodeImage(img *proofingprovider.Image) ([]byte, error) {
	return base64.StdEncoding.DecodeString(img.Base64)
}

// copyName is the name the copy is under: the chip's full name when it has
// one, else the MRZ's, which may be cut off.
func copyName(identity proofingprovider.Identity) (given, family string) {
	if identity.FullFamilyName != "" {
		return identity.FullGivenName, identity.FullFamilyName
	}
	return identity.GivenName, identity.FamilyName
}

// copyFilename is prefix and the person's name as a file name of plain
// lower-case letters, digits and dashes: a mail client or the client's
// portal takes it as it is.
func copyFilename(prefix, given, family string) string {
	folded, _, err := transform.String(transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn))), family+" "+given)
	if err != nil {
		folded = ""
	}
	var b strings.Builder
	b.WriteString(prefix)
	dash := true
	for _, r := range strings.ToLower(folded) {
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			if dash {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
			continue
		}
		dash = true
	}
	return b.String() + ".pdf"
}

// documentCopyLabels are the copy's words in one language.
type documentCopyLabels struct {
	title, filePrefix                               string
	name, birthDate, documentLabel, expiry, checked string
	kinds                                           map[string]string
}

// document names the document ev rests on: its kind in words, then the state
// that issued it.
func (l documentCopyLabels) document(ev *proofingprovider.Evidence) string {
	kind := l.kinds[ev.DocumentKind]
	if kind == "" {
		kind = ev.DocumentType
	}
	return strings.TrimSpace(strings.Join(strings.Fields(kind+" "+ev.IssuingState), " "))
}

var documentCopyLabelsByLocale = map[email.Locale]documentCopyLabels{
	email.LocaleNL: {
		title: "Kopie identiteitsbewijs", filePrefix: "kopie-identiteitsbewijs",
		name: "Naam", birthDate: "Geboortedatum", documentLabel: "Document", expiry: "Geldig tot",
		checked: "Gecontroleerd op",
		kinds: map[string]string{
			flow.DocumentKindPassport: "Paspoort", flow.DocumentKindIdentityCard: "Identiteitskaart",
			flow.DocumentKindResidencePermit: "Verblijfsvergunning",
		},
	},
	email.LocaleEN: {
		title: "Copy of identity document", filePrefix: "copy-identity-document",
		name: "Name", birthDate: "Date of birth", documentLabel: "Document", expiry: "Expiry date",
		checked: "Checked on",
		kinds: map[string]string{
			flow.DocumentKindPassport: "Passport", flow.DocumentKindIdentityCard: "Identity card",
			flow.DocumentKindResidencePermit: "Residence permit",
		},
	},
}

// documentCopyLabelsFor is locale's labels, the default locale's for one
// without its own.
func documentCopyLabelsFor(locale email.Locale) documentCopyLabels {
	if labels, ok := documentCopyLabelsByLocale[locale]; ok {
		return labels
	}
	return documentCopyLabelsByLocale[email.DefaultLocale]
}

// documentCopy downloads an approved check's document copy as a PDF, in the
// language the wallet shows (?locale=).
func (h *Handler) documentCopy(w http.ResponseWriter, r *http.Request) error {
	id, err := parseRequestID(r.PathValue("requestID"))
	if err != nil {
		return &respond.APIError{Status: http.StatusBadRequest, Code: "invalid_id", Message: "invalid request id"}
	}
	locale, ok := email.ParseLocale(r.URL.Query().Get("locale"))
	if !ok {
		locale = email.DefaultLocale
	}
	out, err := h.service.DocumentCopy(r.Context(), orgFromRequest(r).ID, id, reviewScope(r.Context()), locale)
	if err != nil {
		return mapError(err)
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", out.Filename))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out.PDF)
	return nil
}
