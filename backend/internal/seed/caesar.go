package seed

import (
	"maps"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/organization"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/flow"
	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/privacy"
)

// The Caesar Groep's proofs of concept, as the scope pages of YIV-602 and
// YIV-842 set them out:
//
//   - Caesar Overheid places externals (self-employed people and suppliers'
//     staff) at its clients. Every external needs a Verklaring ID; Defensie
//     also wants a copy of the passport, front and back with nothing blacked
//     out; BZK and DICTU want a checked VOG. One office manager checks each
//     candidate and signs for it, so every check goes to her review.
//   - Caesar ViaNova is the group's HR. A new employee's identity is checked
//     once at onboarding; their VOG is the members' screening
//     (member-screening-vog.md), not a proofing flow.
//
// What the wallet cannot do for them yet is on YIV-842: the VOG of an external
// (no member) and the per-client output (the Verklaring ID, the passport copy
// as a PDF) are not built, so the BZK and DICTU flows check the identity only.

// Caesar's flow names; the Defensie flow is Caesar Overheid's default, as its
// first candidates are externals at Defensie whose assignment is extended.
const (
	flowCaesarDefensie    = "Defensie: identiteit en kopie paspoort"
	flowCaesarBZK         = "BZK: identiteit"
	flowCaesarDICTU       = "DICTU: identiteit"
	flowVianovaOnboarding = "Indiensttreding: identiteit"
)

// caesarRetentionDays is how long Caesar's flows keep a session: the 90 days
// after the request proposed in YIV-602, to be confirmed by Caesar's HR, who
// is responsible for the data.
const caesarRetentionDays = 90

// vianovaVogRecheckMonths is how often an employee hands in a new VOG: every
// three years, HR's plan of 4 December.
const vianovaVogRecheckMonths = 36

// caesarOverheidPurpose and vianovaPurpose are why each org checks a person.
const (
	caesarOverheidPurpose = "Identificatie van een externe voor inzet bij een opdrachtgever (Verklaring ID)"
	vianovaPurpose        = "Identificatie van een nieuwe medewerker bij indiensttreding"
)

// caesarCopyReason is what an external reads under the document's pictures on
// the Defensie flow.
var caesarCopyReason = map[string]string{
	"en": "To send a copy of your passport, front and back, to Defensie, as Defensie requires.",
	"nl": "Om een kopie van je paspoort, voor- en achterkant, naar Defensie te sturen, zoals Defensie eist.",
}

// caesarIdentity is an eIDAS substantial check of an external for Caesar
// Overheid: the chip read and a live face in the Idem app, sent to the office
// manager's review before it is approved.
func caesarIdentity(name string) flow.FlowDefinition {
	fd := chipAndFace(name, privacy.LegalBasisLegitimateInterests, caesarOverheidPurpose)
	fd.AlwaysReview = true
	return fd
}

// caesarDefensie is caesarIdentity with a photo of the document's front and
// back in the browser after the app's part. Defensie wants the copy as it is:
// the BSN and the portrait are not blacked out, and the face photos are kept
// for the review.
func caesarDefensie() flow.FlowDefinition {
	fd := caesarIdentity(flowCaesarDefensie)
	fd.Steps = append(fd.Steps, flow.StepDocumentPhoto)
	fd.BlurBSN = new(false)
	fd.KeepFacePhotos = new(true)
	fd.AttributeReasons["document_image"] = maps.Clone(caesarCopyReason)
	return fd
}

// vianovaOnboarding is the one identity check of a new employee.
func vianovaOnboarding() flow.FlowDefinition {
	return chipAndFace(flowVianovaOnboarding, privacy.LegalBasisLegalObligation, vianovaPurpose)
}

var (
	caesarOverheidProofing = demoProofingOrg{
		slug: caesarOverheidSlug, defaultFlow: flowCaesarDefensie, retentionDays: caesarRetentionDays,
		flows: []demoProofingFlow{
			{def: caesarDefensie()},
			{def: caesarIdentity(flowCaesarBZK)},
			{def: caesarIdentity(flowCaesarDICTU)},
		},
	}
	vianovaProofing = demoProofingOrg{
		slug: vianovaSlug, defaultFlow: flowVianovaOnboarding, retentionDays: caesarRetentionDays,
		flows:     []demoProofingFlow{{def: vianovaOnboarding()}},
		screening: &demoScreening{requiredFor: organization.ScreeningRequiredForEmployees, employeeRecheckIntervalMonths: vianovaVogRecheckMonths},
	}
)
