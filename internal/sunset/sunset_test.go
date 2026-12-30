package sunset

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanLegacyAndCleanCodebases(t *testing.T) {
	// 1) Legacy codebase triggering SN001-SN006
	legacyFiles := map[string]string{
		"api/chat.py":      `MODEL = "claude-2.1"` + "\n" + `FALLBACK = "gpt-4o"`,
		"api/summary.ts":   `export const model = "gpt-3.5-turbo";`,
		"rag/ingest.py":    `EMBED = "text-embedding-ada-002"`,
		"rag/query.py":     `EMBED = "text-embedding-3-small"`,
		"ops/pricing.yaml": `default_model: gpt-4`,
	}
	repBad := ScanFiles("demo/legacy-repo", legacyFiles)
	got := map[string]bool{}
	for _, f := range repBad.Findings {
		got[f.RuleID] = true
	}
	for _, want := range []string{"SN001", "SN002", "SN003", "SN004", "SN005", "SN006"} {
		if !got[want] {
			t.Errorf("expected rule %s to trigger, findings=%+v", want, repBad.Findings)
		}
	}
	if repBad.Grade != "F" {
		t.Errorf("expected Grade F, got %s (%d)", repBad.Grade, repBad.HealthScore)
	}
	if !strings.Contains(FormatTable(repBad), "claude-2.1") || !strings.Contains(FormatMarkdown(repBad), "`SN006`") {
		t.Errorf("missing expected markers")
	}
	sarif, err := FormatSARIF(repBad)
	if err != nil || !strings.Contains(string(sarif), `"SN001"`) {
		t.Errorf("unexpected SARIF: err=%v", err)
	}
	if js, err := FormatJSON(repBad); err != nil || !strings.Contains(string(js), `"SN004"`) {
		t.Errorf("unexpected JSON: err=%v", err)
	}

	// 2) Clean centralized pinned config scores 100/100 Grade A (longest-match ensures gpt-4o-2024-11-20 is NOT flagged as gpt-4o!)
	cleanFiles := map[string]string{
		"config/models.json": `{"chat":"gpt-4o-2024-11-20","fast":"gpt-4o-mini-2024-07-18","claude":"claude-sonnet-4-5-20250929","embed":"text-embedding-3-small"}`,
	}
	repGood := ScanFiles("demo/clean-repo", cleanFiles)
	if len(repGood.Findings) != 0 || repGood.HealthScore != 100 || repGood.Grade != "A" || repGood.ReferencesFound != 4 {
		t.Fatalf("expected 100/100 Grade A + 4 pinned refs, got score=%d refs=%d findings=%+v",
			repGood.HealthScore, repGood.ReferencesFound, repGood.Findings)
	}
	if !strings.Contains(FormatTable(repGood), "PASS") || !strings.Contains(FormatMarkdown(repGood), "**PASS**") {
		t.Errorf("expected PASS across renderers")
	}
}

func TestScanDirectoryAndCatalog(t *testing.T) {
	if len(Catalog()) < 30 {
		t.Errorf("expected >=30 models in catalog")
	}
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "app.go"), []byte(`const m = "gpt-4o-2024-11-20"`), 0o644)
	_ = os.MkdirAll(filepath.Join(dir, "node_modules"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "node_modules", "ignored.js"), []byte(`const m = "text-davinci-003"`), 0o644)

	rep, err := ScanPath(dir)
	if err != nil {
		t.Fatalf("ScanPath: %v", err)
	}
	if rep.FilesScanned != 1 || rep.HealthScore != 100 {
		t.Fatalf("expected 1 scanned file & 100/100, got scanned=%d score=%d", rep.FilesScanned, rep.HealthScore)
	}
	if _, err := ScanPath("/nonexistent/repo"); err == nil {
		t.Error("expected missing path error")
	}
}
