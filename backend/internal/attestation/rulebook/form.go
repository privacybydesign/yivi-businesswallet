package rulebook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/privacybydesign/yivi-businesswallet/backend/internal/euid"
)

// TypeDateTime is a date-time claim; claimType reports it as a string.
const TypeDateTime = "datetime"

// issuerSetClaims are data claims about the issuing itself. The issue form hides
// them and the claims validation does not require them; Complete sets the ones it can.
var issuerSetClaims = map[string]struct{}{
	"trust_anchor": {}, "trust_anchor_url": {}, "schema_version": {}, "issuance_date": {},
}

const issuanceDateClaim = "issuance_date"

// Field is one claim of the issue form, built from the rulebook's JSON schema.
type Field struct {
	Key       string   `json:"key"`
	Label     string   `json:"label"`
	Type      string   `json:"type"`
	Required  bool     `json:"required,omitempty"`
	Enum      []string `json:"enum,omitempty"`
	Pattern   string   `json:"pattern,omitempty"`
	Format    string   `json:"format,omitempty"`
	MinLength int      `json:"minLength,omitempty"`
	Minimum   *float64 `json:"minimum,omitempty"`
	Maximum   *float64 `json:"maximum,omitempty"`
	MinItems  int      `json:"minItems,omitempty"`
	// Fields of an object; Variants are its oneOf/anyOf alternatives, of which one applies.
	Fields   []Field   `json:"fields,omitempty"`
	Variants []Variant `json:"variants,omitempty"`
	// Item is an array's element.
	Item *Field `json:"item,omitempty"`
}

type Variant struct {
	Key    string  `json:"key"`
	Fields []Field `json:"fields"`
}

// formFormats are the string formats the form checks itself; date and date-time
// become their own field types.
var formFormats = map[string]bool{"email": true, "uri": true}

// Form lists the claims a person issuing fills in: every data claim but the
// protocol and issuer-set ones, in schema order.
func (e *Entry) Form() []Field {
	b := formBuilder{doc: e.compiled.doc, order: e.compiled.order}
	required := requiredSet(b.doc)
	out := []Field{}
	for _, key := range orderedKeys(e.schemaFile, b.doc) {
		if _, protocol := protocolClaims[key]; protocol {
			continue
		}
		if _, set := issuerSetClaims[key]; set {
			continue
		}
		out = append(out, b.field(key, properties(b.doc)[key], required[key], 0))
	}
	return out
}

type formBuilder struct {
	doc   map[string]any
	order map[string][]string
}

func (b formBuilder) field(key string, node any, required bool, depth int) Field {
	n := resolve(b.doc, node)
	f := Field{Key: key, Label: label(key, n), Type: formType(n), Required: required}
	if depth > maxClaimDepth {
		return f
	}
	for _, v := range listOf(n["enum"]) {
		if s, ok := v.(string); ok {
			f.Enum = append(f.Enum, s)
		}
	}
	f.Pattern, _ = n["pattern"].(string)
	if format, _ := n["format"].(string); formFormats[format] {
		f.Format = format
	}
	f.MinLength = intOf(n["minLength"])
	f.MinItems = intOf(n["minItems"])
	f.Minimum, f.Maximum = floatOf(n["minimum"]), floatOf(n["maximum"])
	switch f.Type {
	case TypeArray:
		item := b.field("", n["items"], true, depth+1)
		f.Item = &item
	case TypeObject:
		f.Fields, f.Variants = b.object(n, depth)
	}
	return f
}

// object splits a node into the fields that always apply and its oneOf/anyOf
// variants: a branch with properties of its own, or one that requires some of
// the node's properties (those then belong to that variant only).
func (b formBuilder) object(n map[string]any, depth int) ([]Field, []Variant) {
	props, required := b.allOfMerged(n)
	variants, inVariant := b.variants(n, props, depth)
	fields := []Field{}
	for _, k := range b.keys(props) {
		if !inVariant[k] {
			fields = append(fields, b.field(k, props[k], required[k], depth+1))
		}
	}
	return fields, variants
}

// allOfMerged returns a node's properties and required set with those of its
// allOf branches added.
func (b formBuilder) allOfMerged(n map[string]any) (map[string]any, map[string]bool) {
	props := map[string]any{}
	maps.Copy(props, properties(n))
	required := requiredSet(n)
	for _, branch := range listOf(n["allOf"]) {
		r := resolve(b.doc, branch)
		for k, v := range properties(r) {
			if _, ok := props[k]; !ok {
				props[k] = v
			}
		}
		maps.Copy(required, requiredSet(r))
	}
	return props, required
}

func (b formBuilder) variants(n, props map[string]any, depth int) ([]Variant, map[string]bool) {
	var out []Variant
	inVariant := map[string]bool{}
	for _, kw := range []string{"oneOf", "anyOf"} {
		for i, raw := range listOf(n[kw]) {
			if v, ok := b.variant(raw, i, props, inVariant, depth); ok {
				out = append(out, v)
			}
		}
	}
	return out, inVariant
}

func (b formBuilder) variant(raw any, i int, props map[string]any, inVariant map[string]bool, depth int) (Variant, bool) {
	branch := resolve(b.doc, raw)
	if len(properties(branch)) > 0 {
		fields, _ := b.object(branch, depth+1)
		return Variant{Key: variantKey(raw, i), Fields: fields}, true
	}
	var fields []Field
	for _, k := range listOf(branch["required"]) {
		key, _ := k.(string)
		if prop, ok := props[key]; ok {
			inVariant[key] = true
			fields = append(fields, b.field(key, prop, true, depth+1))
		}
	}
	if len(fields) == 0 {
		return Variant{}, false
	}
	return Variant{Key: fields[0].Key, Fields: fields}, true
}

// keys returns property names in the order the schema file lists them.
func (b formBuilder) keys(props map[string]any) []string {
	sorted := sortedKeys(props)
	if order, ok := b.order[strings.Join(sorted, "\x00")]; ok {
		return order
	}
	return sorted
}

// variantKey names a branch after its $ref: "#/$defs/legal_representative.natural_person"
// becomes "natural_person".
func variantKey(raw any, i int) string {
	m, _ := raw.(map[string]any)
	ref, _ := m["$ref"].(string)
	if ref == "" {
		return fmt.Sprintf("option_%d", i+1)
	}
	return ref[strings.LastIndexAny(ref, "./")+1:]
}

func formType(n map[string]any) string {
	if f, _ := n["format"].(string); f == "date-time" {
		return TypeDateTime
	}
	if _, ok := n["items"]; ok {
		return TypeArray
	}
	return claimType(n)
}

func listOf(v any) []any {
	l, _ := v.([]any)
	return l
}

func intOf(v any) int {
	f, _ := v.(float64)
	return int(f)
}

func floatOf(v any) *float64 {
	f, ok := v.(float64)
	if !ok {
		return nil
	}
	return &f
}

// propertyOrders maps each "properties" object in a schema, keyed by its sorted
// key names, to its keys in file order: a decoded map loses that order.
func propertyOrders(raw []byte) map[string][]string {
	out := map[string][]string{}
	collectOrders(raw, out)
	return out
}

func collectOrders(raw json.RawMessage, out map[string][]string) {
	keys, values, ok := objectEntries(raw)
	if !ok {
		var list []json.RawMessage
		if json.Unmarshal(raw, &list) == nil {
			for _, v := range list {
				collectOrders(v, out)
			}
		}
		return
	}
	for i, k := range keys {
		if k == "properties" {
			if propKeys, _, ok := objectEntries(values[i]); ok {
				sorted := slices.Clone(propKeys)
				sort.Strings(sorted)
				out[strings.Join(sorted, "\x00")] = propKeys
			}
		}
		collectOrders(values[i], out)
	}
}

func objectEntries(raw json.RawMessage) ([]string, []json.RawMessage, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, nil, false
	}
	var keys []string
	var values []json.RawMessage
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, nil, false
		}
		key, _ := tok.(string)
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, nil, false
		}
		keys = append(keys, key)
		values = append(values, v)
	}
	return keys, values, true
}

// IssuerOrg is the organization issuing, as the issuer claims describe it.
type IssuerOrg struct {
	Name string
	EUID string
}

// issuerPaths say which claims describe the issuer, per rulebook, and which
// IssuerOrg value fills each.
var issuerPaths = map[string][]struct {
	path  []string
	value func(name, euid, country string) string
}{
	"eucc": {
		{[]string{"attestation_legal_category"}, legalCategoryEAA},
		{[]string{"issuing_authority"}, func(name, _, _ string) string { return name }},
		{[]string{"issuing_authority_id"}, func(_, id, _ string) string { return id }},
		{[]string{"issuing_country"}, func(_, _, country string) string { return country }},
	},
	"vat-id": {
		{[]string{"issuer", "authentic_source_country"}, func(_, _, country string) string { return country }},
		{[]string{"issuer", "vat_id_authentic_source"}, func(name, _, _ string) string { return name }},
	},
	"lei": {
		{[]string{"attestation_legal_category"}, legalCategoryEAA},
		{[]string{"issuing_country"}, func(_, _, country string) string { return country }},
	},
	"ubo": {
		{[]string{"attestation_legal_category"}, legalCategoryEAA},
	},
}

// legalCategoryEAA: the business wallet is neither a QTSP nor a public body, so
// what it issues is a plain EAA. VAT-ID allows only QEAA and PuB-EAA, so it is
// left to the person issuing there.
func legalCategoryEAA(_, _, _ string) string { return "EAA" }

// IssuerClaims are the claims the issuing organization fills, nested as the
// credential holds them. A value the organization lacks is left out.
func (e *Entry) IssuerClaims(org IssuerOrg) map[string]any {
	name, id, country := strings.TrimSpace(org.Name), "", ""
	if parsed, err := euid.Parse(org.EUID); err == nil {
		id, country = parsed.String(), parsed.Country
	}
	out := map[string]any{}
	for _, p := range issuerPaths[e.ID] {
		if v := p.value(name, id, country); v != "" {
			setPath(out, p.path, v)
		}
	}
	return out
}

// Complete returns a copy of the claims a person issuing supplied, with the
// protocol and issuer-set claims removed and the issuer's own claims set.
func (e *Entry) Complete(claims map[string]any, org IssuerOrg, now time.Time) map[string]any {
	out, _ := deepCopy(claims).(map[string]any)
	if out == nil {
		out = map[string]any{}
	}
	for k := range out {
		_, protocol := protocolClaims[k]
		_, set := issuerSetClaims[k]
		if protocol || set {
			delete(out, k)
		}
	}
	mergeInto(out, e.IssuerClaims(org))
	if _, declared := properties(e.compiled.doc)[issuanceDateClaim]; declared {
		out[issuanceDateClaim] = now.UTC().Format(time.RFC3339)
	}
	return out
}

func setPath(m map[string]any, path []string, v any) {
	for _, seg := range path[:len(path)-1] {
		next, ok := m[seg].(map[string]any)
		if !ok {
			next = map[string]any{}
			m[seg] = next
		}
		m = next
	}
	m[path[len(path)-1]] = v
}

func mergeInto(dst, src map[string]any) {
	for k, v := range src {
		sub, isMap := v.(map[string]any)
		existing, hasMap := dst[k].(map[string]any)
		if isMap && hasMap {
			mergeInto(existing, sub)
			continue
		}
		dst[k] = v
	}
}
