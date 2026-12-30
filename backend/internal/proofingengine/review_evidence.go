package proofingengine

import (
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/session"
	pp "github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
)

// addReviewEvidence adds the document's photos and what the scan read to out
// while sess waits for a reviewer, whatever its flow releases. They come from
// the stored step, so the decision ends it, and the printed BSN is covered as
// it was at submit (redactStoredDocumentPhoto).
func addReviewEvidence(out *pp.Identity, sess session.Session) {
	p := sess.Steps.DocumentPhoto
	if sess.Status != session.StatusNeedsReview || p == nil {
		return
	}
	out.ReviewImage = (&imageView{ImageBase64: p.Front.Image, MimeType: p.Front.MimeType}).image()
	if p.Back != nil {
		out.ReviewImageBack = (&imageView{ImageBase64: p.Back.Image, MimeType: p.Back.MimeType}).image()
	}
	if p.Check == nil {
		return
	}
	out.ZoneDiffs = nil
	for _, d := range p.Check.ZoneDiffs {
		out.ZoneDiffs = append(out.ZoneDiffs, pp.ZoneDiff(d))
	}
}

// holderDiffs is what the scan read and what info disclosed of each field
// sess's review reasons compare. An age check withholds the date of birth.
func holderDiffs(sess session.Session, info disclosureInfo) []pp.HolderDiff {
	p := sess.Steps.DocumentPhoto
	if p == nil || p.Check == nil {
		return nil
	}
	scanned, shared := p.Check.Document, documentFromDisclosure(info)
	withholdsBirth := len(sess.RequestedAttributes) > 0 && attrRequested(sess, attrAgeOver)
	var out []pp.HolderDiff
	for _, reason := range sess.ReviewReasons {
		if reason.ComparedWith == "" {
			continue
		}
		for _, field := range reason.Fields {
			d := pp.HolderDiff{Field: field, ComparedWith: reason.ComparedWith}
			switch {
			case field == fieldSurname:
				d.Document, d.Compared = scanned.Surname, shared.LastName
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
