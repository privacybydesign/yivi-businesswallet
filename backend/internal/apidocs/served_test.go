package apidocs

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"gopkg.in/yaml.v3"
)

// The served docs show only the public API: the routes an organisation's own
// software calls with its API key, every one of them, and no route of the
// wallet's frontend, the Idem app or the issuer.
func TestServedDocsShowOnlyThePublicAPI(t *testing.T) {
	full, err := openapi3.NewLoader().LoadFromData(Spec())
	if err != nil {
		t.Fatalf("load the spec: %v", err)
	}
	doc, err := openapi3.NewLoader().LoadFromData(served)
	if err != nil {
		t.Fatalf("load the served docs: %v", err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		t.Fatalf("the served docs are not a valid OpenAPI 3 document: %v", err)
	}
	checkServedTags(t, doc)
	checkServedLogins(t, doc)
	checkServedOperations(t, doc)
	checkEveryAPIKeyRouteServed(t, full, doc)
	if _, ok := doc.Extensions["x-webhooks"]; !ok {
		t.Error("the webhook is missing")
	}
	for _, internal := range []string{"ybw_session", "/api/v1/app/", "/api/v1/orgs/"} {
		if strings.Contains(string(served), internal) {
			t.Errorf("the served docs still name %s, which is not the public API", internal)
		}
	}
}

// checkServedTags holds doc to exactly the public tags.
func checkServedTags(t *testing.T, doc *openapi3.T) {
	t.Helper()
	var tags []string
	for _, tag := range doc.Tags {
		tags = append(tags, tag.Name)
	}
	slices.Sort(tags)
	if want := slices.Sorted(slices.Values(publicTags)); !slices.Equal(tags, want) {
		t.Errorf("served tags %v, want %v", tags, publicTags)
	}
}

// checkServedLogins holds doc to the API key alone: no default login, and no
// other scheme.
func checkServedLogins(t *testing.T, doc *openapi3.T) {
	t.Helper()
	if len(doc.Security) != 0 {
		t.Errorf("served default security %v, want none: every public route names its own", doc.Security)
	}
	for name := range doc.Components.SecuritySchemes {
		if name != publicScheme {
			t.Errorf("served security scheme %s, which no public route takes", name)
		}
	}
}

// checkServedOperations holds every operation in doc to the API key, and the
// identity proofing tab to the public proofing paths.
func checkServedOperations(t *testing.T, doc *openapi3.T) {
	t.Helper()
	operations := 0
	for path, item := range doc.Paths.Map() {
		for method, op := range item.Operations() {
			operations++
			if !takesOnlyAPIKey(op) {
				t.Errorf("%s %s is served but does not take the API key alone", method, path)
			}
			if slices.Contains(op.Tags, "identity-proofing") && !strings.HasPrefix(path, "/api/v1/proofing/") {
				t.Errorf("%s %s is in the identity proofing tab but not the public API", method, path)
			}
		}
	}
	if operations == 0 {
		t.Error("the served docs hold no route")
	}
}

// checkEveryAPIKeyRouteServed holds doc to every operation of full that takes
// the API key.
func checkEveryAPIKeyRouteServed(t *testing.T, full, doc *openapi3.T) {
	t.Helper()
	for path, item := range full.Paths.Map() {
		for method, op := range item.Operations() {
			if !takesOnlyAPIKey(op) {
				continue
			}
			if kept := doc.Paths.Value(path); kept == nil || kept.GetOperation(method) == nil {
				t.Errorf("%s %s takes the API key but is not served", method, path)
			}
		}
	}
}

// takesOnlyAPIKey is an operation whose one login is the organisation's API key.
func takesOnlyAPIKey(op *openapi3.Operation) bool {
	if op.Security == nil || len(*op.Security) == 0 {
		return false
	}
	for _, req := range *op.Security {
		if _, ok := req[publicScheme]; !ok || len(req) != 1 {
			return false
		}
	}
	return true
}

// The served docs hold no route of the wallet's operator, and do not name its
// role: a user is an admin or a member of their organisation.
func TestServedDocsLeaveOutPlatformAdmin(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromData(served)
	if err != nil {
		t.Fatalf("load the served docs: %v", err)
	}
	for path, item := range doc.Paths.Map() {
		for method, op := range item.Operations() {
			if slices.Contains(op.Tags, "platform-admin") || strings.HasPrefix(path, "/api/v1/admin/") {
				t.Errorf("%s %s is a route of the wallet's operator", method, path)
			}
		}
	}
	if text := strings.ToLower(string(served)); strings.Contains(text, "platform admin") {
		t.Error("the served docs name a platform admin")
	}
}

// Every text the served docs keep reads as in openapi.yaml.
func TestServedDocsKeepEveryText(t *testing.T) {
	var full, kept any
	if err := yaml.Unmarshal(Spec(), &full); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	if err := yaml.Unmarshal(served, &kept); err != nil {
		t.Fatalf("decode the served docs: %v", err)
	}
	compareTexts(t, "", kept, full)
}

// compareTexts reports every string in kept that differs from the one at the
// same place in full.
func compareTexts(t *testing.T, at string, kept, full any) {
	t.Helper()
	switch k := kept.(type) {
	case map[string]any:
		f, _ := full.(map[string]any)
		for key, v := range k {
			compareTexts(t, at+"/"+key, v, f[key])
		}
	case []any:
		f, _ := full.([]any)
		for i, v := range k {
			// A kept list may leave items out, so a named item is matched by name.
			if match, ok := namedItem(v, f); ok {
				compareTexts(t, fmt.Sprintf("%s/%d", at, i), v, match)
			} else if i < len(f) {
				compareTexts(t, fmt.Sprintf("%s/%d", at, i), v, f[i])
			}
		}
	case string:
		if k != full {
			t.Errorf("%s: served %q, openapi.yaml %q", at, k, full)
		}
	}
}

// namedItem is the item of full with the same name as v, when v has one.
func namedItem(v any, full []any) (any, bool) {
	m, ok := v.(map[string]any)
	if !ok {
		return nil, false
	}
	name, ok := m["name"].(string)
	if !ok {
		return nil, false
	}
	for _, item := range full {
		if fm, ok := item.(map[string]any); ok && fm["name"] == name {
			return item, true
		}
	}
	return nil, false
}
