package eupoa

import (
	"errors"
	"testing"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/attestation/rulebook"
)

func day(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		panic(err)
	}
	return t
}

func validInput() Input {
	person := func(name string) Person {
		return Person{
			FullName: name, DateOfBirth: "1980-03-22", PlaceOfBirth: "Utrecht",
			DocumentKind: "passport", DocumentNumber: "NZ1234567", FullAddress: "Herengracht 100, Amsterdam",
		}
	}
	return Input{
		Principal: person("Sacha Novak"),
		Attorney:  person("Maria Schmidt"),
		Company: Company{
			EUID: "NLNHR.12345678", StatutoryName: "FictiveCo B.V.", RegisterName: "Kamer van Koophandel",
			RegisterLocation: "Utrecht", LegalForm: "B.V.", Jurisdiction: "NL", RegisteredOffice: "Keizersgracht 200, Amsterdam",
		},
		Powers:        []string{Powers[0], Powers[2]},
		Substitution:  "not_allowed",
		ValidUntil:    day("2027-06-01"),
		SigningPlace:  "Amsterdam",
		ApplicableLaw: "NL",
	}
}

var today = day("2026-12-02")

func TestBuildClaimsOnePerPowerAndSchemaValid(t *testing.T) {
	in := validInput()
	got, err := BuildClaims(in, Mandate{ValidFrom: day("2026-11-01")}, "FictiveCo B.V.", today)
	if err != nil {
		t.Fatalf("BuildClaims: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d claim sets, want 2", len(got))
	}
	entry, _ := rulebook.Get("eu-poa")
	for i, claims := range got {
		powers, _ := claims["scope_of_representation_powers"].([]any)
		if len(powers) != 1 || powers[0] != in.Powers[i] {
			t.Errorf("set %d powers = %v, want [%s]", i, powers, in.Powers[i])
		}
		if err := entry.ValidateClaims(claims); err != nil {
			t.Errorf("set %d does not match the rulebook schema: %v", i, err)
		}
		for key, want := range map[string]any{
			"attestation_legal_category": "EAA", "issuing_authority": "FictiveCo B.V.", "issuing_country": "NL",
			"date_of_execution": "2026-12-02", "signing_date": "2026-12-02",
			"validity_period_valid_from": "2026-12-02", "validity_period_valid_until": "2027-06-01",
			"attorney_full_name": "Maria Schmidt", "principal_full_name": "Sacha Novak",
			"scope_of_representation_power_of_substitution": "not_allowed",
		} {
			if claims[key] != want {
				t.Errorf("set %d %s = %v, want %v", i, key, claims[key], want)
			}
		}
	}
	if got[0]["attorney_full_name"] != got[1]["attorney_full_name"] {
		t.Error("claims other than the power differ between sets")
	}
}

func TestBuildClaimsValidFromIsMandateStartWhenLater(t *testing.T) {
	got, err := BuildClaims(validInput(), Mandate{ValidFrom: day("2027-01-10")}, "X", today)
	if err != nil {
		t.Fatalf("BuildClaims: %v", err)
	}
	if got[0]["validity_period_valid_from"] != "2027-01-10" {
		t.Fatalf("valid_from = %v, want the mandate start", got[0]["validity_period_valid_from"])
	}
}

func TestBuildClaimsValidity(t *testing.T) {
	end := day("2027-03-01")
	cases := []struct {
		name       string
		validUntil time.Time
		mandate    Mandate
		wantErr    error
	}{
		{"after the mandate end", day("2027-03-02"), Mandate{ValidFrom: today, ValidUntil: &end}, ErrValidity},
		{"equal to the mandate end", end, Mandate{ValidFrom: today, ValidUntil: &end}, nil},
		{"equal to valid_from", today, Mandate{ValidFrom: today}, ErrValidity},
		{"open-ended mandate, far future", day("2040-01-01"), Mandate{ValidFrom: today}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := validInput()
			in.ValidUntil = tc.validUntil
			_, err := BuildClaims(in, tc.mandate, "X", today)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestBuildClaimsRejectsBadPowers(t *testing.T) {
	for name, powers := range map[string][]string{
		"none":      nil,
		"unknown":   {"Signing everything"},
		"duplicate": {Powers[1], Powers[1]},
	} {
		t.Run(name, func(t *testing.T) {
			in := validInput()
			in.Powers = powers
			if _, err := BuildClaims(in, Mandate{ValidFrom: today}, "X", today); !errors.Is(err, ErrUnknownPower) {
				t.Fatalf("err = %v, want ErrUnknownPower", err)
			}
		})
	}
}

func TestBuildClaimsRejectsMissingField(t *testing.T) {
	in := validInput()
	in.Attorney.DocumentNumber = " "
	_, err := BuildClaims(in, Mandate{ValidFrom: today}, "X", today)
	if !errors.Is(err, ErrMissingField) {
		t.Fatalf("err = %v, want ErrMissingField", err)
	}
	var mf *MissingFieldError
	if !errors.As(err, &mf) || mf.Claim != "attorney_identification_document_number" {
		t.Fatalf("err = %v, want it to name attorney_identification_document_number", err)
	}
}

func TestBuildClaimsRejectsBadSubstitution(t *testing.T) {
	in := validInput()
	in.Substitution = "limited"
	if _, err := BuildClaims(in, Mandate{ValidFrom: today}, "X", today); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("err = %v, want ErrInvalidInput", err)
	}
}
