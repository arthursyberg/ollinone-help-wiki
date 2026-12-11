package main

import (
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type workflowDoc struct {
	Name string         `yaml:"name"`
	On   any            `yaml:"on"`
	Jobs map[string]any `yaml:"jobs"`
}

func TestReleaseWorkflowsValidYAML(t *testing.T) {
	paths := []string{
		".github/workflows/release.yml",
		".github/workflows/phone-release.yml",
	}

	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}

		var doc workflowDoc
		if err := yaml.Unmarshal(data, &doc); err != nil {
			t.Fatalf("parse %s YAML: %v", path, err)
		}
		if doc.Name == "" {
			t.Errorf("%s: missing workflow name", path)
		}
		if doc.On == nil {
			t.Errorf("%s: missing 'on' triggers", path)
		}
		if len(doc.Jobs) == 0 {
			t.Errorf("%s: expected at least one job", path)
		}
	}
}

func TestPackageManifestHasImagePlaceholderAndNoSisterApp(t *testing.T) {
	data, err := os.ReadFile("package/ollinone.yaml")
	if err != nil {
		t.Fatalf("read package/ollinone.yaml: %v", err)
	}

	var manifest struct {
		ID      string `yaml:"id"`
		Version string `yaml:"version"`
		Images  []struct {
			Name  string `yaml:"name"`
			Image string `yaml:"image"`
		} `yaml:"images"`
		SisterApp any `yaml:"sisterApp"`
	}
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("parse package/ollinone.yaml: %v", err)
	}

	if manifest.ID != "fyi.ollinone.helpwiki" {
		t.Errorf("id = %q, want fyi.ollinone.helpwiki", manifest.ID)
	}
	if len(manifest.Images) == 0 || !strings.Contains(manifest.Images[0].Image, "{{IMAGE}}") {
		t.Errorf("images[0].image must contain {{IMAGE}} placeholder")
	}
	// The Sister App comes in a later version: declaring it before both stores
	// list it would send Users to links that do not work.
	if manifest.SisterApp != nil {
		t.Errorf("sisterApp = %v, want none until both stores list the Sister App", manifest.SisterApp)
	}
}

func TestReleaseChecklistExists(t *testing.T) {
	data, err := os.ReadFile("docs/release-checklist.md")
	if err != nil {
		t.Fatalf("read docs/release-checklist.md: %v", err)
	}
	content := string(data)
	for _, required := range []string{
		"OLLINONE_COMMUNITY_SOURCE",
		"When something breaks",
		"User Deletion",
	} {
		if !strings.Contains(content, required) {
			t.Errorf("docs/release-checklist.md missing %q", required)
		}
	}
}
