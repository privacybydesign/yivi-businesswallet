package qerds

import (
	"errors"
	"testing"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/euid"
)

func TestEbcoreAddress(t *testing.T) {
	kvk, err := euid.Parse("NLNHR.12345678.00001")
	if err != nil {
		t.Fatal(err)
	}
	got, err := EbcoreAddress(kvk)
	if err != nil || got != "ebcore:iso6523:0106:12345678" {
		t.Fatalf("EbcoreAddress = %q, %v; want the KVK number under 0106", got, err)
	}
	if _, err := EbcoreAddress(euid.EUID{Country: "DE", Register: "HRB", Number: "1"}); !errors.Is(err, euid.ErrNoICD) {
		t.Errorf("a register without an ISO 6523 code: %v, want ErrNoICD", err)
	}
}
