package proofing

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/proofingprovider"
)

// The export carries what the wallet shows an admin: every request, and an
// external person's result while it is held, each read audited as in the
// wallet. A member's request carries no identity: the wallet shows a
// colleague's identity nowhere.
func TestExportRequests(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	sent, err := f.svc.CreateRequest(ctx, testOrg, sam,
		NewRequest{SubjectEmail: "a@example.org", FlowID: chipFlow.ID})
	if err != nil {
		t.Fatalf("CreateRequest: %v", err)
	}
	f.requests.stored.Status = StatusApproved
	f.ips.result = proofingprovider.Result{Status: proofingprovider.StatusApproved}

	f.svc.diplomas = &fakeDiplomas{held: map[uuid.UUID][]Diploma{sent.Request.ID: {{ID: uuid.New(), Institution: "Radboud"}}}}

	type exported struct {
		request     map[string]any
		result      map[string]any
		unavailable bool
	}
	run := func() []exported {
		var out []exported
		err := f.svc.ExportRequests(ctx, testOrg.ID, func(_ uuid.UUID, request, result []byte, unavailable bool) error {
			e := exported{unavailable: unavailable}
			if err := json.Unmarshal(request, &e.request); err != nil {
				t.Fatalf("request JSON: %v", err)
			}
			if result != nil {
				if err := json.Unmarshal(result, &e.result); err != nil {
					t.Fatalf("result JSON: %v", err)
				}
			}
			out = append(out, e)
			return nil
		})
		if err != nil {
			t.Fatalf("ExportRequests: %v", err)
		}
		return out
	}

	got := run()
	if len(got) != 1 || got[0].result == nil || f.requests.resultReads != 1 {
		t.Fatalf("export = %+v (%d audited reads), want the request with its result, audited once", got, f.requests.resultReads)
	}
	if id, _ := got[0].request["id"].(string); id != sent.Request.ID.String() {
		t.Errorf("request id = %v, want %s", got[0].request["id"], sent.Request.ID)
	}
	if diplomas, _ := got[0].request["diplomas"].([]any); len(diplomas) != 1 {
		t.Errorf("request diplomas = %v, want the one it holds", got[0].request["diplomas"])
	}

	// What the org supplied is held sealed; the export opens it while it is kept.
	f.requests.stored.expectedBirthDate = "1990-01-02"
	f.requests.created[len(f.requests.created)-1].ReferencePhoto = &proofingprovider.Image{MimeType: "image/jpeg", Base64: "cGhvdG8="}
	f.requests.registeredAddress = &Address{Street: "Kerkstraat", HouseNumber: "1", PostalCode: "1234 AB", City: "Nijmegen", Country: "NL"}
	got = run()
	photo, _ := got[0].request["referencePhoto"].(map[string]any)
	address, _ := got[0].request["registeredAddress"].(map[string]any)
	if got[0].request["expectedBirthDate"] != "1990-01-02" || photo["base64"] != "cGhvdG8=" || address["street"] != "Kerkstraat" {
		t.Errorf("request = %v, want the expected birth date, reference photo and registered address", got[0].request)
	}

	// The engine away for one result fails that result, not the whole export.
	f.ips.resultErr = errors.New("ips down")
	got = run()
	if len(got) != 1 || got[0].result != nil || !got[0].unavailable {
		t.Errorf("export with the engine down = %+v, want the request with its result marked unavailable", got)
	}
	f.ips.resultErr = nil

	f.requests.stored.SubjectKind = SubjectMember
	reads := f.requests.resultReads
	got = run()
	if len(got) != 1 || got[0].result != nil || f.requests.resultReads != reads {
		t.Errorf("member export = %+v (%d reads), want the request without a result, nothing read", got, f.requests.resultReads)
	}
}
