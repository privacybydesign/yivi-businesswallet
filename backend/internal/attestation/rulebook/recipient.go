package rulebook

import (
	"strings"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/euid"
)

// Recipient is the issuing organization's address book entry for the
// organization a credential is issued to. Another tenant's own data is never
// read: anyone can add any address to their address book.
type Recipient struct {
	Name, LegalName, EUID string
}

// RecipientClaims are the claims the recipient's address book entry fills,
// nested as the credential holds them.
func (e *Entry) RecipientClaims(r Recipient) map[string]any {
	out := map[string]any{}
	name := strings.TrimSpace(r.LegalName)
	if name == "" {
		name = strings.TrimSpace(r.Name)
	}
	set := func(path []string, v string) {
		if v != "" {
			setPath(out, path, v)
		}
	}
	switch e.ID {
	case "eucc":
		set([]string{"legal_person_name"}, name)
		if parsed, err := euid.Parse(r.EUID); err == nil {
			set([]string{"legal_person_id"}, parsed.String())
			set([]string{"registration_member_state"}, parsed.Country)
		}
	case "vat-id":
		set([]string{"administrative_unit", "name"}, name)
		set([]string{"administrative_unit", "economic_operator", "legal_person", "legal_name"}, name)
	}
	return out
}
