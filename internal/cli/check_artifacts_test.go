package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/johnwangggg/assay/internal/hygiene"
)

func TestCheckArtifactsJSON(t *testing.T) {
	snapDir := t.TempDir()
	rulesJSON := `{
  "rules": [
    {
      "id": "demo-port-leak",
      "title": "Check localhost:6152 before reload",
      "body": "Always verify src/app.css uses #FF6B6B and localhost:6152 is listening.",
      "scope": "space",
      "status": "active",
      "tags": ["ui"]
    },
    {
      "id": "clean-global",
      "title": "Prefer concise technical answers",
      "body": "Keep identifiers verbatim.",
      "scope": "global",
      "status": "active",
      "tags": ["communication"]
    }
  ]
}`
	crystalsJSON := `{
  "backpack": [
    {"id": "cry_1", "name": "github", "stage": "candidate", "dormant": 0, "checklist": "{}"}
  ],
  "formal": []
}`
	if err := os.WriteFile(filepath.Join(snapDir, "nmem-rules-before.json"), []byte(rulesJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(snapDir, "alma-crystals-before.json"), []byte(crystalsJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	cmd := NewRootCmd()
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetArgs([]string{"check", "--artifacts", "--snapshot-dir", snapDir, "--json"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("assay check --artifacts --json failed: %v\n%s", err, buf.String())
	}

	var rep hygiene.Report
	if err := json.Unmarshal(buf.Bytes(), &rep); err != nil {
		t.Fatalf("invalid JSON contract output: %v\n%s", err, buf.String())
	}
	if rep.Summary.TotalScanned != 3 {
		t.Fatalf("expected 3 scanned artifacts, got %d", rep.Summary.TotalScanned)
	}
	if rep.Summary.ByCategory[string(hygiene.CategoryGlobalScopeLeak)] != 1 {
		t.Fatalf("expected 1 global_scope_leak finding, got %+v", rep.Summary.ByCategory)
	}
	if rep.Summary.ByCategory[string(hygiene.CategoryFrequencyTemplateNoise)] != 1 {
		t.Fatalf("expected 1 frequency_template_noise finding, got %+v", rep.Summary.ByCategory)
	}
	if strings.Contains(buf.String(), snapDir) {
		t.Fatalf("raw snapshot path leaked into JSON output")
	}
}
