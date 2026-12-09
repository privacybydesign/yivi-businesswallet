package seed

import (
	"slices"
	"testing"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingengine/flow"
)

// Every check of an external goes to Caesar Overheid's review: the office
// manager signs for each candidate.
func TestCaesarOverheidFlowsAlwaysReview(t *testing.T) {
	for _, f := range caesarOverheidProofing.flows {
		if !f.def.AlwaysReview {
			t.Errorf("flow %q does not always go to review", f.def.Name)
		}
	}
}

// Defensie gets the passport as it is: front and back photographed, with the
// BSN and the portrait left visible.
func TestCaesarDefensieKeepsTheWholeCopy(t *testing.T) {
	fd := caesarDefensie()
	if !slices.Contains(fd.Steps, flow.StepDocumentPhoto) {
		t.Errorf("steps = %v, want the document photo", fd.Steps)
	}
	if fd.BlurBSN == nil || *fd.BlurBSN {
		t.Errorf("BlurBSN = %v, want false", fd.BlurBSN)
	}
	if fd.KeepFacePhotos == nil || !*fd.KeepFacePhotos {
		t.Errorf("KeepFacePhotos = %v, want true", fd.KeepFacePhotos)
	}
	if fd.AttributeReasons["document_image"]["nl"] != caesarCopyReason["nl"] {
		t.Errorf("document image reason = %q, want Defensie's", fd.AttributeReasons["document_image"]["nl"])
	}
}

// Caesar's flows keep a session for the retention proposed to its HR.
func TestCaesarFlowsKeepTheirRetention(t *testing.T) {
	want := time.Duration(caesarRetentionDays) * day
	for _, o := range []demoProofingOrg{caesarOverheidProofing, vianovaProofing} {
		for _, f := range o.seededFlows() {
			if f.def.RetentionOverride != want {
				t.Errorf("%s flow %q retention = %v, want %v", o.slug, f.def.Name, f.def.RetentionOverride, want)
			}
		}
	}
}
