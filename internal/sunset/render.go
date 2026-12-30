package sunset

import (
	"encoding/json"
	"fmt"
	"strings"
)

// FormatTable renders a crisp terminal LLM model-lifecycle scan summary.
func FormatTable(r *ScanReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "sunsetknit — Zero-Dep Codebase LLM Model-ID Sunset & Cost-Migration Scanner\n")
	fmt.Fprintf(&b, "===========================================================================\n")
	fmt.Fprintf(&b, "Target       : %s (%d files scanned | %d model files | %d refs)\n",
		r.Target, r.FilesScanned, r.FilesWithModels, r.ReferencesFound)
	if len(r.UniqueModels) > 0 {
		fmt.Fprintf(&b, "Models Found : %s\n", strings.Join(r.UniqueModels, ", "))
	}
	fmt.Fprintf(&b, "Health Score : %d/100 (Grade %s) | HIGH=%d MEDIUM=%d LOW=%d\n",
		r.HealthScore, r.Grade, r.HighCount, r.MediumCount, r.LowCount)

	if len(r.Findings) == 0 {
		b.WriteString("\nPASS — all discovered LLM model IDs are pinned, current, and vector-space consistent.\n")
		return b.String()
	}

	b.WriteString("\nFindings\n---------------------------------------------------------------------------\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "  [%-6s] %-5s %-27s %s:%d (%s)\n", f.Severity, f.RuleID, f.Kind, f.File, f.Line, f.Model)
		fmt.Fprintf(&b, "          %s\n", f.Detail)
		fmt.Fprintf(&b, "          Fix: %s\n", f.Suggestion)
	}
	return b.String()
}

// FormatMarkdown renders a GitHub PR comment-ready model-lifecycle report.
func FormatMarkdown(r *ScanReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## sunsetknit Model-Lifecycle Report — `%s`\n\n", r.Target)
	fmt.Fprintf(&b, "**Health Score:** `%d/100 (Grade %s)` | **Files Scanned:** `%d` | **Model Refs:** `%d`\n\n",
		r.HealthScore, r.Grade, r.FilesScanned, r.ReferencesFound)
	if len(r.Findings) == 0 {
		b.WriteString("> **PASS** — No retired, deprecated, or unpinned LLM model IDs found.\n")
		return b.String()
	}
	b.WriteString("| Rule | Severity | Location | Model | Detail |\n|---|---|---|---|---|\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "| `%s` | **%s** | `%s:%d` | `%s` | %s |\n", f.RuleID, f.Severity, f.File, f.Line, f.Model, f.Detail)
	}
	return b.String()
}

// FormatSARIF emits SARIF 2.1.0 JSON for GitHub Code Scanning.
func FormatSARIF(r *ScanReport) ([]byte, error) {
	results := make([]map[string]any, 0, len(r.Findings))
	for _, f := range r.Findings {
		level := "note"
		switch f.Severity {
		case "HIGH":
			level = "error"
		case "MEDIUM":
			level = "warning"
		}
		line := f.Line
		if line <= 0 {
			line = 1
		}
		results = append(results, map[string]any{
			"ruleId":  f.RuleID,
			"level":   level,
			"message": map[string]any{"text": fmt.Sprintf("[%s] %s Fix: %s", f.Kind, f.Detail, f.Suggestion)},
			"locations": []map[string]any{{
				"physicalLocation": map[string]any{
					"artifactLocation": map[string]any{"uri": f.File},
					"region":           map[string]any{"startLine": line},
				},
			}},
		})
	}
	sarif := map[string]any{
		"$schema": "https://json.schemastore.org/sarif-2.1.0.json",
		"version": "2.1.0",
		"runs": []map[string]any{{
			"tool": map[string]any{
				"driver": map[string]any{
					"name":    "sunsetknit",
					"version": "0.1.0",
				},
			},
			"results": results,
		}},
	}
	return json.MarshalIndent(sarif, "", "  ")
}

// FormatJSON marshals any struct to indented JSON.
func FormatJSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
