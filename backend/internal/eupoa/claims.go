// Package eupoa issues a granted mandate as EU Power of Attorney attestations
// (WE BUILD rb-eu-poa) and revokes them when the mandate behind them ends.
package eupoa

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Powers are the six powers rb-eu-poa §4.4 allows, verbatim.
var Powers = []string{
	"The formation of companies",
	"Changes to the instrument of constitution of companies and the statutes if contained in a separate instrument",
	"Registration and closure of branches of the Company",
	"All legal transactions regarding cross-border conversions involving the Company",
	"All legal transactions regarding cross border mergers involving the Company",
	"All legal transactions regarding cross border divisions involving the Company",
}

const (
	SubstitutionAllowed    = "allowed"
	SubstitutionNotAllowed = "not_allowed"

	legalCategoryEAA = "EAA"
	issuingCountry   = "NL"
)

var (
	ErrUnknownPower = errors.New("eupoa: powers must be one or more distinct rulebook powers")
	ErrValidity     = errors.New("eupoa: valid until must be after valid from and within the mandate")
	ErrMissingField = errors.New("eupoa: a required claim is empty")
	ErrInvalidInput = errors.New("eupoa: invalid input")
)

// MissingFieldError names the empty claim.
type MissingFieldError struct{ Claim string }

func (e *MissingFieldError) Error() string { return "eupoa: " + e.Claim + " is required" }
func (e *MissingFieldError) Unwrap() error { return ErrMissingField }

type Person struct {
	FullName, DateOfBirth, PlaceOfBirth, DocumentKind, DocumentNumber, FullAddress string
}

type Company struct {
	EUID, StatutoryName, RegisterName, RegisterLocation, LegalForm, Jurisdiction, RegisteredOffice string
}

type Input struct {
	Principal, Attorney Person
	Company             Company
	Powers              []string
	Substitution        string
	ValidUntil          time.Time
	SigningPlace        string
	ApplicableLaw       string
}

// Mandate is the part of a mandate the validity period is clamped to.
type Mandate struct {
	ValidFrom  time.Time
	ValidUntil *time.Time
}

// BuildClaims returns one claims set per chosen power: mandate attestations are
// atomic (WE BUILD ADR "Atomic granularity"). Protocol claims, status and
// trust anchor are left to the issuance pipeline.
func BuildClaims(in Input, m Mandate, issuerName string, today time.Time) ([]map[string]any, error) {
	if err := checkPowers(in.Powers); err != nil {
		return nil, err
	}
	if in.Substitution != SubstitutionAllowed && in.Substitution != SubstitutionNotAllowed {
		return nil, fmt.Errorf("%w: substitution must be %q or %q", ErrInvalidInput, SubstitutionAllowed, SubstitutionNotAllowed)
	}

	todayDay := dateOf(today)
	validFrom := todayDay
	if start := dateOf(m.ValidFrom); start.After(todayDay) {
		validFrom = start
	}
	validUntil := dateOf(in.ValidUntil)
	if !validUntil.After(validFrom) || (m.ValidUntil != nil && validUntil.After(dateOf(*m.ValidUntil))) {
		return nil, ErrValidity
	}

	base := map[string]any{
		"attestation_legal_category":                    legalCategoryEAA,
		"issuing_authority":                             issuerName,
		"issuing_country":                               issuingCountry,
		"date_of_execution":                             todayDay.Format(time.DateOnly),
		"signing_date":                                  todayDay.Format(time.DateOnly),
		"validity_period_valid_from":                    validFrom.Format(time.DateOnly),
		"validity_period_valid_until":                   validUntil.Format(time.DateOnly),
		"scope_of_representation_power_of_substitution": in.Substitution,
	}
	fields := []struct{ claim, value string }{
		{"euid_reference", in.Company.EUID},
		{"company_statutory_full_name", in.Company.StatutoryName},
		{"company_business_register_name", in.Company.RegisterName},
		{"company_business_register_location", in.Company.RegisterLocation},
		{"company_kind_of_legal_entity", in.Company.LegalForm},
		{"company_jurisdiction", in.Company.Jurisdiction},
		{"company_registered_office", in.Company.RegisteredOffice},
		{"signing_place", in.SigningPlace},
		{"applicable_law_jurisdiction", in.ApplicableLaw},
	}
	fields = append(fields, personFields("principal", in.Principal)...)
	fields = append(fields, personFields("attorney", in.Attorney)...)
	for _, f := range fields {
		v := strings.TrimSpace(f.value)
		if v == "" {
			return nil, &MissingFieldError{Claim: f.claim}
		}
		base[f.claim] = v
	}

	out := make([]map[string]any, 0, len(in.Powers))
	for _, power := range in.Powers {
		claims := make(map[string]any, len(base)+1)
		for k, v := range base {
			claims[k] = v
		}
		claims["scope_of_representation_powers"] = []any{power}
		out = append(out, claims)
	}
	return out, nil
}

func personFields(role string, p Person) []struct{ claim, value string } {
	return []struct{ claim, value string }{
		{role + "_full_name", p.FullName},
		{role + "_date_of_birth", p.DateOfBirth},
		{role + "_place_of_birth", p.PlaceOfBirth},
		{role + "_identification_document_kind", p.DocumentKind},
		{role + "_identification_document_number", p.DocumentNumber},
		{role + "_full_address", p.FullAddress},
	}
}

func checkPowers(powers []string) error {
	if len(powers) == 0 {
		return ErrUnknownPower
	}
	seen := make(map[string]bool, len(powers))
	for _, p := range powers {
		if seen[p] || !slices.Contains(Powers, p) {
			return ErrUnknownPower
		}
		seen[p] = true
	}
	return nil
}

func dateOf(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
