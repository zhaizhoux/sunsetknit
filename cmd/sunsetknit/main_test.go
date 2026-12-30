package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIDemoScanCatalogAndSARIF(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"version"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "sunsetknit v") {
		t.Fatalf("version failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"--help"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "sunsetknit scan") {
		t.Fatalf("help failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"catalog"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "text-embedding-ada-002") {
		t.Fatalf("catalog failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"demo"}, &out, &errBuf); code != 0 {
		t.Fatalf("demo failed: code=%d err=%q", code, errBuf.String())
	}
	for _, want := range []string{"SN001", "SN002", "SN003", "SN004", "SN005", "SN006", "100/100 (Grade A)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("demo missing %q:\n%s", want, out.String())
		}
	}

	dir := t.TempDir()
	badFile := filepath.Join(dir, "app.py")
	_ = os.WriteFile(badFile, []byte("MODEL = \"claude-2.1\"\n"), 0o644)
	goodFile := filepath.Join(dir, "clean.json")
	_ = os.WriteFile(goodFile, []byte(`{"model":"gpt-4o-2024-11-20"}`), 0o644)

	out.Reset()
	if code := run([]string{"scan", badFile, "--format", "sarif", "--fail-on", "high"}, &out, &errBuf); code != 1 || !strings.Contains(out.String(), `"SN001"`) {
		t.Fatalf("expected sarif exit 1, code=%d out=%s", code, out.String())
	}
	out.Reset()
	if code := run([]string{"audit", goodFile, "--format", "json", "--fail-on", "low"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), `"health_score": 100`) {
		t.Fatalf("expected clean json pass, code=%d out=%s", code, out.String())
	}
	out.Reset()
	if code := run([]string{"scan", badFile, "--format", "md", "--fail-on", "none"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "## sunsetknit Model-Lifecycle Report") {
		t.Fatalf("expected md pass, code=%d", code)
	}

	// Error codes
	if code := run(nil, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on empty args, got %d", code)
	}
	if code := run([]string{"unknown"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on unknown command, got %d", code)
	}
	if code := run([]string{"scan", goodFile, "--format", "xml"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on bad format, got %d", code)
	}
	if code := run([]string{"scan", goodFile, "--fail-on", "bogus"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on bad fail-on, got %d", code)
	}
}
