package relyingparty

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ETSI TS 119 472-2 OIDFVP-HAIP_COMMON_RO_REQ-22: the RO's protected header carries iat.
func TestSignRequestObjectPutsIatInProtectedHeader(t *testing.T) {
	ca, err := NewCA("test CA")
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ca.IssueOrganization("Org", "ebcore:iso6523:0106:12345678", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	jar, err := SignRequestObject(signer, Request{DCQLQuery: []byte(`{"credentials":[]}`)})
	if err != nil {
		t.Fatal(err)
	}

	tok, _, err := jwt.NewParser().ParseUnverified(jar, jwt.MapClaims{})
	if err != nil {
		t.Fatal(err)
	}
	iat, ok := tok.Header["iat"].(float64)
	if !ok {
		t.Fatalf("protected header iat = %v, want a number", tok.Header["iat"])
	}
	if body := tok.Claims.(jwt.MapClaims)["iat"]; body != iat {
		t.Errorf("header iat %v differs from body iat %v", iat, body)
	}
}
