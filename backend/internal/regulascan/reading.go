package regulascan

import "strings"

// DocReader's check results (CheckResult).
const (
	checkFailed  = 0
	checkPassed  = 1
	checkNotDone = 2
)

// The sources a text field's value was read from.
const (
	sourceMRZ    = "MRZ"
	sourceVisual = "VISUAL"
)

// lcidLatin is the language id of a field in its Latin, machine-readable
// form; a field read in the document's own language carries another.
const lcidLatin = 0

// DocReader's text field types (TextFieldType) the scan reads.
const (
	fieldIssuingStateCode = 1
	fieldDocumentNumber   = 2
	fieldDateOfExpiry     = 3
	fieldDateOfBirth      = 5
	fieldPersonalNumber   = 7
	fieldSurname          = 8
	fieldGivenNames       = 9
	fieldSex              = 12
	fieldNationalityCode  = 26
	fieldMRZStrings       = 51
)

// DocReader's graphic field types (GraphicFieldType) the scan uses.
const (
	graphicPortrait      = 201
	graphicSignature     = 204
	graphicDocumentFront = 207
	graphicGhostPortrait = 210
)

// processResponse is the part of DocReader's answer the scan reads: each
// container holds one kind of result, named by the key it carries.
type processResponse struct {
	ContainerList struct {
		List []container `json:"List"`
	} `json:"ContainerList"`
}

type container struct {
	Text         *textResult   `json:"Text"`
	Images       *imagesResult `json:"Images"`
	OneCandidate *candidate    `json:"OneCandidate"`
	Status       *status       `json:"Status"`
}

type textResult struct {
	FieldList []textField `json:"fieldList"`
}

type textField struct {
	FieldType      int          `json:"fieldType"`
	LCID           int          `json:"lcid"`
	Value          string       `json:"value"`
	ValidityStatus *int         `json:"validityStatus"`
	ValueList      []textValue  `json:"valueList"`
	ComparisonList []comparison `json:"comparisonList"`
}

type textValue struct {
	Source    string `json:"source"`
	Value     string `json:"value"`
	PageIndex int    `json:"pageIndex"`
	FieldRect *rect  `json:"fieldRect"`
}

type comparison struct {
	SourceLeft  string `json:"sourceLeft"`
	SourceRight string `json:"sourceRight"`
	Status      *int   `json:"status"`
}

// rect is a region of a cropped page, in its pixels.
type rect struct {
	Left   int `json:"left"`
	Top    int `json:"top"`
	Right  int `json:"right"`
	Bottom int `json:"bottom"`
}

type imagesResult struct {
	FieldList []imageField `json:"fieldList"`
}

type imageField struct {
	FieldType int          `json:"fieldType"`
	ValueList []imageValue `json:"valueList"`
}

type imageValue struct {
	Value     string `json:"value"`
	PageIndex int    `json:"pageIndex"`
	FieldRect *rect  `json:"fieldRect"`
}

type candidate struct {
	FDSIDList *struct {
		DocumentType int `json:"dType"`
	} `json:"FDSIDList"`
}

type status struct {
	DetailsOptical struct {
		DocType  *int `json:"docType"`
		Security *int `json:"security"`
	} `json:"detailsOptical"`
}

// reading is what DocReader made of a document's photos.
type reading struct {
	fields []textField
	images []imageField
	// documentType is DocReader's type of the document (DocumentType); 0 when
	// it recognised none.
	documentType int
	// docType and security are DocReader's verdicts on the document being one
	// it knows and on its security features; checkNotDone when it gave none.
	docType  int
	security int
}

func (r processResponse) reading() reading {
	out := reading{docType: checkNotDone, security: checkNotDone}
	for _, c := range r.ContainerList.List {
		if c.Text != nil {
			out.fields = append(out.fields, c.Text.FieldList...)
		}
		if c.Images != nil {
			out.images = append(out.images, c.Images.FieldList...)
		}
		if c.OneCandidate != nil && c.OneCandidate.FDSIDList != nil && out.documentType == 0 {
			out.documentType = c.OneCandidate.FDSIDList.DocumentType
		}
		if c.Status != nil {
			out.docType, out.security = check(c.Status.DetailsOptical.DocType), check(c.Status.DetailsOptical.Security)
		}
	}
	return out
}

// check is a check result DocReader gave; one it left out was not done, and
// never failed.
func check(result *int) int {
	if result == nil {
		return checkNotDone
	}
	return *result
}

// field is the text field of fieldType in its Latin form, else in the
// document's own language; nil when DocReader read none.
func (r reading) field(fieldType int) *textField {
	var local *textField
	for i := range r.fields {
		f := &r.fields[i]
		if f.FieldType != fieldType {
			continue
		}
		if f.LCID == lcidLatin {
			return f
		}
		if local == nil {
			local = f
		}
	}
	return local
}

// text is the value of the text field fieldType; empty when unread.
func (r reading) text(fieldType int) string {
	if f := r.field(fieldType); f != nil {
		return strings.TrimSpace(f.Value)
	}
	return ""
}

// from is what f read from source; empty when it read nothing there.
func (f textField) from(source string) string {
	for _, v := range f.ValueList {
		if v.Source == source {
			return strings.TrimSpace(v.Value)
		}
	}
	return ""
}

// page is the cropped photo of the document's page index, as DocReader's
// Base64; empty when it found no document in that photo.
func (r reading) page(index int) string {
	for _, f := range r.images {
		if f.FieldType != graphicDocumentFront {
			continue
		}
		for _, v := range f.ValueList {
			if v.PageIndex == index && v.Value != "" {
				return v.Value
			}
		}
	}
	return ""
}

// textRects are where the text fields of fieldType stand on the page index,
// in any language and from any source.
func (r reading) textRects(fieldType, index int) []rect {
	var out []rect
	for _, f := range r.fields {
		if f.FieldType != fieldType {
			continue
		}
		for _, v := range f.ValueList {
			if v.PageIndex == index && v.FieldRect != nil {
				out = append(out, *v.FieldRect)
			}
		}
	}
	return out
}

// graphicRects are where the graphic fields of fieldType stand on the page
// index.
func (r reading) graphicRects(fieldType, index int) []rect {
	var out []rect
	for _, f := range r.images {
		if f.FieldType != fieldType {
			continue
		}
		for _, v := range f.ValueList {
			if v.PageIndex == index && v.FieldRect != nil {
				out = append(out, *v.FieldRect)
			}
		}
	}
	return out
}
