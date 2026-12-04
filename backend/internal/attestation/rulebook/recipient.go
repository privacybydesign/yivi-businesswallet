package rulebook

import (
	"strings"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/euid"
)

// Recipient is what the business wallet knows about the organization a
// credential is issued to: the register's data when the organization is on
// this platform (Confirmed), else its address book entry.
type Recipient struct {
	Name, LegalName, EUID string
	// Confirmed: the KVK register confirmed the name, EUID and representatives.
	Confirmed       bool
	Active          bool
	Representatives []Representative
}

// Representative is a board member as the register lists them; Authority is
// the register's "sole" or "jointly".
type Representative struct {
	FullName, DateOfBirth, Authority string
}

// signatoryRules maps the register's authority onto EUCC's signatory_rule; a
// representative with any other authority is no legal representative.
var signatoryRules = map[string]string{"sole": "alone", "jointly": "joint"}

// registerNames names the business registers by their EUID register code.
var registerNames = map[string]string{"NHR": "Kamer van Koophandel"}

// RecipientClaims are the claims the recipient's known data fills, nested as
// the credential holds them. Register facts (status, representatives,
// authentic source) come only from a confirmed register entry.
func (e *Entry) RecipientClaims(r Recipient) map[string]any {
	out := map[string]any{}
	name := strings.TrimSpace(r.LegalName)
	if name == "" {
		name = strings.TrimSpace(r.Name)
	}
	parsed, err := euid.Parse(r.EUID)
	hasEUID := err == nil
	set := func(path []string, v string) {
		if v != "" {
			setPath(out, path, v)
		}
	}
	switch e.ID {
	case "eucc":
		set([]string{"legal_person_name"}, name)
		if hasEUID {
			set([]string{"legal_person_id"}, parsed.String())
			set([]string{"registration_member_state"}, parsed.Country)
		}
		if !r.Confirmed {
			return out
		}
		if hasEUID {
			set([]string{"authentic_source_id"}, parsed.Country+parsed.Register)
			set([]string{"authentic_source_name"}, registerNames[parsed.Register])
		}
		if r.Active {
			set([]string{"legal_person_status"}, "active")
		}
		if reps := representatives(r.Representatives); len(reps) > 0 {
			out["legal_representative"] = reps
		}
	case "vat-id":
		set([]string{"administrative_unit", "name"}, name)
		set([]string{"administrative_unit", "economic_operator", "legal_person", "legal_name"}, name)
	}
	return out
}

func representatives(in []Representative) []any {
	var out []any
	for _, r := range in {
		rule, ok := signatoryRules[r.Authority]
		if !ok || strings.TrimSpace(r.FullName) == "" {
			continue
		}
		rep := map[string]any{"full_name": strings.TrimSpace(r.FullName), "signatory_rule": rule}
		if r.DateOfBirth != "" {
			rep["date_of_birth"] = r.DateOfBirth
		}
		out = append(out, rep)
	}
	return out
}
