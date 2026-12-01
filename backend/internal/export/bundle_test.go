package export

import (
	"os"
	"path/filepath"
	"testing"
)

func stagedSection(t *testing.T) (*SectionBundle, string) {
	t.Helper()
	dir := t.TempDir()
	return newBundle(dir).section(SectionQerds, sectionDirs[SectionQerds]), dir
}

func TestSectionBundleRejectsUnsafePaths(t *testing.T) {
	names := map[string]string{
		"traversal":        "../../etc/passwd",
		"nested traversal": "attachments/../../escape",
		"absolute":         "/etc/passwd",
		"backslash":        `attachments\evil`,
		"empty segment":    "attachments//blank",
		"empty":            "",
		"non-ascii":        "attachments/naïve",
	}
	for label, name := range names {
		t.Run(label, func(t *testing.T) {
			section, dir := stagedSection(t)
			if err := section.AddBytes(name, "application/octet-stream", []byte("x")); err == nil {
				t.Fatalf("AddBytes(%q) = nil, want a rejected path", name)
			}
			if len(section.files) != 0 {
				t.Errorf("a rejected path still produced %d manifest entries", len(section.files))
			}
			if entries, err := os.ReadDir(dir); err == nil && len(entries) != 0 {
				t.Errorf("a rejected path wrote %d entries into the staging directory", len(entries))
			}
		})
	}
}

func TestSectionBundleStagesNestedPaths(t *testing.T) {
	section, dir := stagedSection(t)

	const name = "attachments/0b9c/a7f2"
	payload := []byte("attachment bytes")
	if err := section.AddBytes(name, "application/octet-stream", payload); err != nil {
		t.Fatalf("AddBytes() = %v, want nil", err)
	}

	staged := filepath.Join(dir, "qerds", "attachments", "0b9c", "a7f2")
	got, err := os.ReadFile(staged)
	if err != nil {
		t.Fatalf("reading staged file: %v", err)
	}
	if string(got) != string(payload) {
		t.Errorf("staged %q, want %q", got, payload)
	}
	if len(section.files) != 1 || section.files[0].Path != "qerds/"+name {
		t.Errorf("manifest entry = %+v, want the section-prefixed path", section.files)
	}
}

func TestSectionManifestNormalisesEmptyLists(t *testing.T) {
	section, _ := stagedSection(t)

	got := section.manifest()
	if got.Files == nil || got.Omitted == nil {
		t.Errorf("manifest = %+v, want empty slices rather than nulls", got)
	}
	if got.Counts == nil {
		t.Error("counts is nil, want an empty object")
	}
}
