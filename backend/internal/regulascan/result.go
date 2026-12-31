package regulascan

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"

	// The formats DocReader crops a page in.
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"slices"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/idscan"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/redact"
)

// The document types a scan answers, as ID Scan names them: the proofing
// service maps those to the engine's kinds.
const (
	typePassport        = "passport"
	typeIdentityCard    = "identity_card"
	typeResidencePermit = "residence_permit"
	typeDrivingLicence  = "driving_license"
)

// documentTypes are DocReader's document types (DocumentType) a flow can
// accept, as ID Scan's types. A passport of any holder (diplomatic, service,
// emergency, aliens, temporary) is a passport; any other type has none.
var documentTypes = map[int]string{
	11:  typePassport,        // PASSPORT
	13:  typePassport,        // DIPLOMATIC_PASSPORT
	14:  typePassport,        // SERVICE_PASSPORT
	26:  typePassport,        // EMERGENCY_PASSPORT
	27:  typePassport,        // ALIENS_PASSPORT
	179: typePassport,        // TEMPORARY_PASSPORT
	12:  typeIdentityCard,    // IDENTITY_CARD
	20:  typeIdentityCard,    // NATIONAL_IDENTITY_CARD
	16:  typeResidencePermit, // IDENTITY_CARD_FOR_RESIDENCE
	24:  typeResidencePermit, // RESIDENCE_PERMIT_IDENTITY_CARD
	215: typeResidencePermit, // RESIDENCE_PERMIT
	49:  typeDrivingLicence,  // DRIVING_LICENSE
}

// The fields a scan compares between the MRZ and the printed text, as ID
// Scan names them: the wallet's review page reads those names.
var zoneFields = []struct {
	fieldType int
	name      string
}{
	{fieldSurname, "surname"},
	{fieldGivenNames, "given_names"},
	{fieldDocumentNumber, "document_number"},
	{fieldDateOfBirth, "date_of_birth"},
	{fieldDateOfExpiry, "date_of_expiry"},
	{fieldSex, "sex"},
	{fieldNationalityCode, "nationality_code"},
	{fieldIssuingStateCode, "issuing_state_code"},
	{fieldPersonalNumber, zonePersonalNumber},
}

// zonePersonalNumber is the personal number among the compared fields: named
// when its zones differ, its values never shown.
const zonePersonalNumber = "personal_number"

// dutchIssuingState is the issuing state of a Dutch document, whose passport
// prints the BSN on another page than its data page.
const dutchIssuingState = "NLD"

// errNoDocument is a photo DocReader found no document in.
var errNoDocument = errors.New("regulascan: no document in the photo")

// scanType is the document's type as ID Scan names it; empty when DocReader
// recognised none a flow accepts.
func (r reading) scanType() string { return documentTypes[r.documentType] }

// readable reports whether DocReader found a document in the first photo
// and read something off it.
func (r reading) readable() bool {
	if r.page(0) == "" {
		return false
	}
	return r.docType == checkPassed || r.text(fieldDocumentNumber) != "" || r.text(fieldSurname) != ""
}

// needsOtherSide reports whether a reading of one photo lacks the document's
// other side: the back of any document but a passport, and for a scan that
// keeps the personal number the page a Dutch passport prints its BSN on.
func (r reading) needsOtherSide(opts idscan.ScanOptions) bool {
	switch r.scanType() {
	case "":
		return false
	case typePassport:
		return opts.PersonalNumber && r.text(fieldIssuingStateCode) == dutchIssuingState && r.text(fieldPersonalNumber) == ""
	}
	return true
}

// result is the reading of pages photos as a completed scan, its photos
// redacted as opts asks.
func (r reading) result(pages int, opts idscan.ScanOptions) (idscan.Result, error) {
	front, err := r.photo(0, opts)
	if err != nil {
		return idscan.Result{}, err
	}
	res := idscan.Result{
		Completed: true, Authenticity: r.authenticity(), FieldsValid: r.fieldsValid(), Front: front,
		Document: idscan.Document{
			Type: r.scanType(), IssuingState: r.text(fieldIssuingStateCode), Nationality: r.text(fieldNationalityCode),
			Number: r.text(fieldDocumentNumber), Surname: r.text(fieldSurname), GivenNames: r.text(fieldGivenNames),
			DateOfBirth: r.text(fieldDateOfBirth), DateOfExpiry: r.text(fieldDateOfExpiry), Sex: r.text(fieldSex),
			PersonalNumber: r.text(fieldPersonalNumber),
		},
	}
	res.ZonesMatch, res.ZonesMismatch, res.ZoneDiffs = r.zones()
	res.FieldsInvalid = r.fieldsInvalid()
	for _, name := range res.FieldsInvalid {
		if name != zonePersonalNumber && !slices.Contains(res.ZonesMismatch, name) {
			res.ZoneDiffs = append(res.ZoneDiffs, r.zoneDiff(name))
		}
	}
	if pages > 1 {
		back, err := r.photo(1, opts)
		if err != nil {
			return idscan.Result{}, err
		}
		res.Back = &back
	}
	return res, nil
}

// authenticity is DocReader's verdict: genuine for a document it knows whose
// security features passed, fake when one failed, and doubtful when it
// checked none (a document it does not know, or a licence without the
// authenticity checks).
func (r reading) authenticity() idscan.Authenticity {
	switch {
	case r.security == checkFailed:
		return idscan.Fake
	case r.security == checkPassed && r.docType == checkPassed:
		return idscan.Authentic
	}
	return idscan.Doubtful
}

// fieldsValid is whether every field DocReader validated (check digits,
// dates, formats) was valid; nil when it validated none.
func (r reading) fieldsValid() *bool {
	var valid *bool
	for _, f := range r.fields {
		switch check(f.ValidityStatus) {
		case checkFailed:
			no := false
			return &no
		case checkPassed:
			yes := true
			valid = &yes
		}
	}
	return valid
}

// fieldsInvalid names the fields DocReader found invalid; nil when one has no
// name here, such as a specimen's document status, so the engine rejects it.
func (r reading) fieldsInvalid() []string {
	var names []string
	for _, f := range r.fields {
		if check(f.ValidityStatus) != checkFailed {
			continue
		}
		name := zoneFieldName(f.FieldType)
		if name == "" {
			return nil
		}
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

func zoneFieldName(fieldType int) string {
	for _, zf := range zoneFields {
		if zf.fieldType == fieldType {
			return zf.name
		}
	}
	return ""
}

// zoneDiff is what each zone read of the zoneFields field name.
func (r reading) zoneDiff(name string) idscan.ZoneDiff {
	d := idscan.ZoneDiff{Field: name}
	for _, zf := range zoneFields {
		if f := r.field(zf.fieldType); zf.name == name && f != nil {
			d.MRZ, d.Printed = f.from(sourceMRZ), f.from(sourceVisual)
		}
	}
	return d
}

// zones is whether every field read from both the MRZ and the printed text
// read the same (nil when none was), the fields that did not, and what each
// zone read of them, the personal number left out.
func (r reading) zones() (match *bool, mismatch []string, diffs []idscan.ZoneDiff) {
	compared := false
	for _, zf := range zoneFields {
		f := r.field(zf.fieldType)
		if f == nil {
			continue
		}
		for _, c := range f.ComparisonList {
			if !comparesZones(c) {
				continue
			}
			compared = true
			if check(c.Status) == checkPassed {
				continue
			}
			mismatch = append(mismatch, zf.name)
			if zf.name != zonePersonalNumber {
				diffs = append(diffs, r.zoneDiff(zf.name))
			}
		}
	}
	if !compared {
		return nil, nil, nil
	}
	ok := len(mismatch) == 0
	return &ok, mismatch, diffs
}

// comparesZones reports whether c compared the MRZ with the printed text.
func comparesZones(c comparison) bool {
	if check(c.Status) == checkNotDone {
		return false
	}
	return (c.SourceLeft == sourceMRZ && c.SourceRight == sourceVisual) || (c.SourceLeft == sourceVisual && c.SourceRight == sourceMRZ)
}

// photo is the cropped page index with what opts covers blacked out: the
// personal number, the MRZ and the signature for RedactBSN, the portrait and
// its ghost copy for RedactPortrait.
func (r reading) photo(index int, opts idscan.ScanOptions) (idscan.Image, error) {
	encoded := r.page(index)
	if encoded == "" {
		return idscan.Image{}, errNoDocument
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return idscan.Image{}, fmt.Errorf("regulascan: page %d: %w", index, err)
	}
	mimeType := http.DetectContentType(raw)
	var covered []rect
	if opts.RedactBSN {
		covered = append(covered, r.textRects(fieldPersonalNumber, index)...)
		covered = append(covered, r.textRects(fieldMRZStrings, index)...)
		covered = append(covered, r.graphicRects(graphicSignature, index)...)
	}
	if opts.RedactPortrait {
		covered = append(covered, r.graphicRects(graphicPortrait, index)...)
		covered = append(covered, r.graphicRects(graphicGhostPortrait, index)...)
	}
	if len(covered) == 0 {
		return idscan.Image{MimeType: mimeType, Data: raw}, nil
	}
	size, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return idscan.Image{}, fmt.Errorf("regulascan: page %d: %w", index, err)
	}
	for _, c := range covered {
		encoded, mimeType, err = redact.Region(encoded, mimeType, relative(c, size.Width, size.Height))
		if err != nil {
			return idscan.Image{}, fmt.Errorf("regulascan: redact page %d: %w", index, err)
		}
	}
	if raw, err = base64.StdEncoding.DecodeString(encoded); err != nil {
		return idscan.Image{}, fmt.Errorf("regulascan: page %d: %w", index, err)
	}
	return idscan.Image{MimeType: mimeType, Data: raw}, nil
}

// redactionMargin widens a covered region on every side, as a share of the
// page's height: DocReader boxes the text it read tightly, and the tops of
// tall characters stand out above the box.
const redactionMargin = 0.02

// relative is c, in the pixels of a page width by height, widened by
// redactionMargin, as the share of the page redact.Region takes (which clamps
// it to the page).
func relative(c rect, width, height int) redact.Rect {
	w, h := float64(width), float64(height)
	margin := redactionMargin * h
	return redact.Rect{
		X: (float64(c.Left) - margin) / w, Y: (float64(c.Top) - margin) / h,
		W: (float64(c.Right-c.Left) + 2*margin) / w, H: (float64(c.Bottom-c.Top) + 2*margin) / h,
	}
}
