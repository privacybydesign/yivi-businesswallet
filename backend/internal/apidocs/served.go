package apidocs

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// publicTags are the API an organisation's own software calls with its API key.
// The docs show only these: every other route belongs to the wallet's own
// frontend, the Idem app or the issuer, and an API key cannot call it.
var publicTags = []string{"identity-proofing", "signing-api"}

// publicScheme is the one login the public routes take.
const publicScheme = "apiKey"

// served is the document the docs page reads: spec with only the operations
// tagged with one of publicTags.
var served = mustServed(spec)

func mustServed(full []byte) []byte {
	out, err := publicOnly(full)
	if err != nil {
		panic(fmt.Sprintf("apidocs: served spec: %v", err))
	}
	return out
}

// publicOnly is the document full with only the operations and tags in
// publicTags, and only the login they take.
func publicOnly(full []byte) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(full, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("not a mapping document")
	}
	root := doc.Content[0]
	if paths := mapValue(root, "paths"); paths != nil {
		keepOperations(paths)
	}
	if tags := mapValue(root, "tags"); tags != nil {
		tags.Content = slices.DeleteFunc(tags.Content, func(t *yaml.Node) bool {
			name := mapValue(t, "name")
			return name == nil || !slices.Contains(publicTags, name.Value)
		})
	}
	// The default login is the wallet's cookie; every public route names its own.
	deleteKey(root, "security")
	if schemes := mapValue(mapValue(root, "components"), "securitySchemes"); schemes != nil {
		for i := 0; i+1 < len(schemes.Content); {
			if schemes.Content[i].Value != publicScheme {
				schemes.Content = slices.Delete(schemes.Content, i, i+2)
				continue
			}
			i += 2
		}
	}
	if components := mapValue(root, "components"); components != nil {
		keepReferenced(root, components)
	}
	foldedAsLiteral(&doc)
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// foldedAsLiteral re-styles every folded block scalar under n as a literal
// one: yaml.v3 encodes a folded scalar with a blank line before each
// more-indented line, which changes its text, and a literal keeps it.
func foldedAsLiteral(n *yaml.Node) {
	if n.Kind == yaml.ScalarNode && n.Style&yaml.FoldedStyle != 0 {
		n.Style = yaml.LiteralStyle
	}
	for _, c := range n.Content {
		foldedAsLiteral(c)
	}
}

// keepOperations keeps in paths only the operations tagged with one of
// publicTags, and drops every path left without an operation.
func keepOperations(paths *yaml.Node) {
	var kept []*yaml.Node
	for i := 0; i+1 < len(paths.Content); i += 2 {
		item := paths.Content[i+1]
		var fields []*yaml.Node
		operations := 0
		for j := 0; j+1 < len(item.Content); j += 2 {
			key, value := item.Content[j], item.Content[j+1]
			if !isOperation(key.Value) {
				fields = append(fields, key, value)
				continue
			}
			tags := mapValue(value, "tags")
			if tags == nil || !slices.ContainsFunc(tags.Content, func(t *yaml.Node) bool { return slices.Contains(publicTags, t.Value) }) {
				continue
			}
			operations++
			fields = append(fields, key, value)
		}
		if operations > 0 {
			item.Content = fields
			kept = append(kept, paths.Content[i], item)
		}
	}
	paths.Content = kept
}

func isOperation(key string) bool {
	return slices.Contains([]string{"get", "put", "post", "delete", "options", "head", "patch", "trace"}, key)
}

func mapValue(m *yaml.Node, key string) *yaml.Node {
	if m == nil {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func deleteKey(m *yaml.Node, key string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content = slices.Delete(m.Content, i, i+2)
			return
		}
	}
}

// componentsRef is the prefix of a $ref to a component.
const componentsRef = "#/components/"

// keepReferenced drops every component (schema, response, parameter, ...)
// that nothing outside components references, directly or through another
// kept component, so the internal routes' definitions leave with them.
func keepReferenced(root, components *yaml.Node) {
	used := map[string]bool{}
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value != "components" {
			collectRefs(root.Content[i+1], components, used)
		}
	}
	for i := 0; i+1 < len(components.Content); i += 2 {
		if kind := components.Content[i].Value; kind != "securitySchemes" {
			dropUnused(components.Content[i+1], componentsRef+kind+"/", used)
		}
	}
}

// collectRefs adds to used every $ref under n, and the refs of the components
// those name.
func collectRefs(n, components *yaml.Node, used map[string]bool) {
	for i, c := range n.Content {
		if n.Kind == yaml.MappingNode && i%2 == 0 && c.Value == "$ref" && i+1 < len(n.Content) {
			ref := n.Content[i+1].Value
			if target := component(components, ref); !used[ref] && target != nil {
				used[ref] = true
				collectRefs(target, components, used)
			}
			used[ref] = true
		}
		collectRefs(c, components, used)
	}
}

// dropUnused removes from entries every component whose ref (prefix plus its
// name) is not in used.
func dropUnused(entries *yaml.Node, prefix string, used map[string]bool) {
	for j := 0; j+1 < len(entries.Content); {
		if !used[prefix+entries.Content[j].Value] {
			entries.Content = slices.Delete(entries.Content, j, j+2)
			continue
		}
		j += 2
	}
}

// component is the component ref names, nil when it is none.
func component(components *yaml.Node, ref string) *yaml.Node {
	rest, ok := strings.CutPrefix(ref, componentsRef)
	if !ok {
		return nil
	}
	kind, name, ok := strings.Cut(rest, "/")
	if !ok {
		return nil
	}
	return mapValue(mapValue(components, kind), name)
}
