package proofingengine

import (
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/session"
	pp "github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
)

// addReviewEvidence adds the document's photos, what the scan read and what it
// was compared with to out while sess waits for a reviewer, whatever its flow
// releases. A photo comes only with its BSN blacked out by the scan service:
// one stored before that was asked for every flow may show it.
func addReviewEvidence(out *pp.Identity, sess session.Session) {
	if sess.Status != session.StatusNeedsReview {
		return
	}
	for _, d := range sess.HolderDiffs {
		out.HolderDiffs = append(out.HolderDiffs, pp.HolderDiff(d))
	}
	p := sess.Steps.DocumentPhoto
	if p == nil {
		return
	}
	out.ReviewImage = reviewImage(p.Front)
	if p.Back != nil {
		out.ReviewImageBack = reviewImage(*p.Back)
	}
	if p.Check == nil {
		return
	}
	out.ZoneDiffs = nil
	for _, d := range p.Check.ZoneDiffs {
		out.ZoneDiffs = append(out.ZoneDiffs, pp.ZoneDiff(d))
	}
}

// readOffPhoto is whether sess's document is the photographed one: no chip, MRZ
// or Yivi document gave it. Personal data shared from the Yivi app is no
// document, so the photo's stays (personalDataDocument).
func readOffPhoto(sess session.Session, sharedDocument bool) bool {
	p := sess.Steps.DocumentPhoto
	return p != nil && p.Check != nil && sess.Steps.Document == nil && !sharedDocument
}

func reviewImage(side session.DocumentPhotoSide) *pp.Image {
	if !side.BSNRedacted {
		return nil
	}
	return (&imageView{ImageBase64: side.Image, MimeType: side.MimeType}).image()
}

// dropReviewEvidence drops what sess kept for its review alone; what its flow
// releases is in the result.
func dropReviewEvidence(sess *session.Session) {
	sess.HolderDiffs = nil
	p := sess.Steps.DocumentPhoto
	if p == nil {
		return
	}
	photo := *p
	if !attrRequested(*sess, attrDocumentImage) {
		photo.Front = session.DocumentPhotoSide{}
		photo.Back = nil
	}
	if p.Check != nil && !attrRequested(*sess, attrDocument) {
		check := *p.Check
		check.ZoneDiffs, check.Document = nil, session.ScannedDocument{}
		photo.Check = &check
	}
	sess.Steps.DocumentPhoto = &photo
}

// holderDiffs is what the scan read and what info disclosed of each field
// sess's review reasons compare. An age check withholds the date of birth.
func holderDiffs(sess session.Session, info disclosureInfo) []session.HolderDiff {
	p := sess.Steps.DocumentPhoto
	if p == nil || p.Check == nil {
		return nil
	}
	scanned, shared := p.Check.Document, documentFromDisclosure(info)
	withholdsBirth := len(sess.RequestedAttributes) > 0 && attrRequested(sess, attrAgeOver)
	var out []session.HolderDiff
	for _, reason := range sess.ReviewReasons {
		if reason.ComparedWith == "" {
			continue
		}
		for _, field := range reason.Fields {
			d := session.HolderDiff{Field: field, ComparedWith: reason.ComparedWith}
			switch {
			case field == fieldSurname:
				d.Document, d.Compared = scanned.Surname, shared.LastName
			case field == fieldGivenNames:
				d.Document, d.Compared = scanned.GivenNames, shared.FirstName
			case field == fieldDateOfBirth && !withholdsBirth:
				d.Document, d.Compared = scanned.DateOfBirth, shared.DateOfBirth
			default:
				continue
			}
			out = append(out, d)
		}
	}
	return out
}
