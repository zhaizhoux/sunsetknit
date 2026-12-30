package sunset

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ModelInfo describes lifecycle status, pricing tier, and upgrade guidance for a known LLM model ID.
type ModelInfo struct {
	ID            string `json:"id"`
	Provider      string `json:"provider"`
	Kind          string `json:"kind"`   // chat, embedding
	Status        string `json:"status"` // retired, deprecated, rolling, pinned
	Replacement   string `json:"replacement,omitempty"`
	LegacyOverpay bool   `json:"legacy_overpay,omitempty"`
	CostSavings   string `json:"cost_savings,omitempty"`
	Note          string `json:"note,omitempty"`
}

// Reference records one occurrence of a model ID in a codebase.
type Reference struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Model  string `json:"model"`
	Status string `json:"status"`
}

// Finding represents one codebase LLM model-lifecycle or cost issue (SN001-SN006).
type Finding struct {
	RuleID     string `json:"rule_id"`
	Kind       string `json:"kind"`
	Severity   string `json:"severity"` // HIGH, MEDIUM, LOW
	File       string `json:"file"`
	Line       int    `json:"line"`
	Model      string `json:"model"`
	Detail     string `json:"detail"`
	Suggestion string `json:"suggestion"`
}

// ScanReport aggregates discovered LLM model references and SN001-SN006 findings.
type ScanReport struct {
	Target          string      `json:"target"`
	FilesScanned    int         `json:"files_scanned"`
	FilesWithModels int         `json:"files_with_models"`
	ReferencesFound int         `json:"references_found"`
	UniqueModels    []string    `json:"unique_models"`
	References      []Reference `json:"references,omitempty"`
	HighCount       int         `json:"high_count"`
	MediumCount     int         `json:"medium_count"`
	LowCount        int         `json:"low_count"`
	HealthScore     int         `json:"health_score"`
	Grade           string      `json:"grade"`
	Findings        []Finding   `json:"findings"`
}

var catalog = []ModelInfo{
	// Retired models (guaranteed 404 / shut down)
	{ID: "text-davinci-003", Provider: "openai", Kind: "chat", Status: "retired", Replacement: "gpt-4o-mini-2024-07-18", CostSavings: "~99% cheaper"},
	{ID: "text-davinci-002", Provider: "openai", Kind: "chat", Status: "retired", Replacement: "gpt-4o-mini-2024-07-18", CostSavings: "~99% cheaper"},
	{ID: "code-davinci-002", Provider: "openai", Kind: "chat", Status: "retired", Replacement: "gpt-4o-2024-11-20"},
	{ID: "gpt-4-0314", Provider: "openai", Kind: "chat", Status: "retired", Replacement: "gpt-4o-2024-11-20", LegacyOverpay: true, CostSavings: "~91% cheaper"},
	{ID: "gpt-4-32k", Provider: "openai", Kind: "chat", Status: "retired", Replacement: "gpt-4o-2024-11-20", LegacyOverpay: true, CostSavings: "~95% cheaper"},
	{ID: "gpt-4-vision-preview", Provider: "openai", Kind: "chat", Status: "retired", Replacement: "gpt-4o-2024-11-20", LegacyOverpay: true, CostSavings: "~75% cheaper"},
	{ID: "gpt-3.5-turbo-0301", Provider: "openai", Kind: "chat", Status: "retired", Replacement: "gpt-4o-mini-2024-07-18", CostSavings: "~90% cheaper"},
	{ID: "gpt-3.5-turbo-0613", Provider: "openai", Kind: "chat", Status: "retired", Replacement: "gpt-4o-mini-2024-07-18", CostSavings: "~90% cheaper"},
	{ID: "claude-2.1", Provider: "anthropic", Kind: "chat", Status: "retired", Replacement: "claude-sonnet-4-5-20250929", CostSavings: "~62% cheaper"},
	{ID: "claude-2.0", Provider: "anthropic", Kind: "chat", Status: "retired", Replacement: "claude-sonnet-4-5-20250929", CostSavings: "~62% cheaper"},
	{ID: "claude-instant-1.2", Provider: "anthropic", Kind: "chat", Status: "retired", Replacement: "claude-haiku-4-5-20251001"},
	{ID: "claude-3-sonnet-20240229", Provider: "anthropic", Kind: "chat", Status: "retired", Replacement: "claude-sonnet-4-5-20250929"},
	{ID: "gemini-1.0-pro", Provider: "google", Kind: "chat", Status: "retired", Replacement: "gemini-2.5-flash"},
	{ID: "gemini-pro-vision", Provider: "google", Kind: "chat", Status: "retired", Replacement: "gemini-2.5-flash"},

	// Deprecated / legacy models
	{ID: "gpt-3.5-turbo-16k", Provider: "openai", Kind: "chat", Status: "deprecated", Replacement: "gpt-4o-mini-2024-07-18", LegacyOverpay: true, CostSavings: "~95% cheaper"},
	{ID: "gpt-3.5-turbo", Provider: "openai", Kind: "chat", Status: "deprecated", Replacement: "gpt-4o-mini-2024-07-18", CostSavings: "~70% cheaper"},
	{ID: "gpt-4-turbo-preview", Provider: "openai", Kind: "chat", Status: "deprecated", Replacement: "gpt-4o-2024-11-20", LegacyOverpay: true, CostSavings: "~75% cheaper"},
	{ID: "gpt-4-0125-preview", Provider: "openai", Kind: "chat", Status: "deprecated", Replacement: "gpt-4o-2024-11-20", LegacyOverpay: true, CostSavings: "~75% cheaper"},
	{ID: "gpt-4-1106-preview", Provider: "openai", Kind: "chat", Status: "deprecated", Replacement: "gpt-4o-2024-11-20", LegacyOverpay: true, CostSavings: "~75% cheaper"},
	{ID: "claude-3-opus-20240229", Provider: "anthropic", Kind: "chat", Status: "deprecated", Replacement: "claude-sonnet-4-5-20250929", LegacyOverpay: true, CostSavings: "~80% cheaper"},
	{ID: "claude-3-5-sonnet-20240620", Provider: "anthropic", Kind: "chat", Status: "deprecated", Replacement: "claude-sonnet-4-5-20250929"},
	{ID: "claude-3-haiku-20240307", Provider: "anthropic", Kind: "chat", Status: "deprecated", Replacement: "claude-haiku-4-5-20251001"},
	{ID: "gemini-1.5-pro", Provider: "google", Kind: "chat", Status: "deprecated", Replacement: "gemini-2.5-pro-preview-05-06"},
	{ID: "gemini-1.5-flash", Provider: "google", Kind: "chat", Status: "deprecated", Replacement: "gemini-2.5-flash-preview-05-20"},
	{ID: "text-embedding-ada-002", Provider: "openai", Kind: "embedding", Status: "deprecated", Replacement: "text-embedding-3-small", LegacyOverpay: true, CostSavings: "80% cheaper ($0.10 -> $0.02/1M)"},

	// Unpinned rolling aliases (risk silent behavioral drift)
	{ID: "gpt-4o-mini", Provider: "openai", Kind: "chat", Status: "rolling", Replacement: "gpt-4o-mini-2024-07-18"},
	{ID: "gpt-4o", Provider: "openai", Kind: "chat", Status: "rolling", Replacement: "gpt-4o-2024-11-20"},
	{ID: "gpt-4-turbo", Provider: "openai", Kind: "chat", Status: "rolling", Replacement: "gpt-4o-2024-11-20", LegacyOverpay: true, CostSavings: "~75% cheaper"},
	{ID: "gpt-4", Provider: "openai", Kind: "chat", Status: "rolling", Replacement: "gpt-4o-2024-11-20", LegacyOverpay: true, CostSavings: "~91% cheaper ($30 -> $2.50/1M)"},
	{ID: "claude-3-5-sonnet-latest", Provider: "anthropic", Kind: "chat", Status: "rolling", Replacement: "claude-sonnet-4-5-20250929"},
	{ID: "claude-3-5-haiku-latest", Provider: "anthropic", Kind: "chat", Status: "rolling", Replacement: "claude-haiku-4-5-20251001"},
	{ID: "claude-sonnet-4-latest", Provider: "anthropic", Kind: "chat", Status: "rolling", Replacement: "claude-sonnet-4-5-20250929"},
	{ID: "gemini-2.0-flash", Provider: "google", Kind: "chat", Status: "rolling", Replacement: "gemini-2.5-flash-preview-05-20"},

	// Clean pinned / current models
	{ID: "gpt-4o-2024-11-20", Provider: "openai", Kind: "chat", Status: "pinned"},
	{ID: "gpt-4o-mini-2024-07-18", Provider: "openai", Kind: "chat", Status: "pinned"},
	{ID: "gpt-4.1-2025-04-14", Provider: "openai", Kind: "chat", Status: "pinned"},
	{ID: "claude-sonnet-4-5-20250929", Provider: "anthropic", Kind: "chat", Status: "pinned"},
	{ID: "claude-haiku-4-5-20251001", Provider: "anthropic", Kind: "chat", Status: "pinned"},
	{ID: "text-embedding-3-small", Provider: "openai", Kind: "embedding", Status: "pinned"},
	{ID: "text-embedding-3-large", Provider: "openai", Kind: "embedding", Status: "pinned"},
}

var (
	catalogByID    map[string]ModelInfo
	reModelScanner *regexp.Regexp
)

func init() {
	catalogByID = make(map[string]ModelInfo, len(catalog))
	ids := make([]string, 0, len(catalog))
	for _, m := range catalog {
		catalogByID[m.ID] = m
		ids = append(ids, m.ID)
	}
	// Longest-first alternation so pinned IDs (e.g. gpt-4o-2024-11-20) win over rolling prefixes (gpt-4o)
	sort.Slice(ids, func(i, j int) bool {
		if len(ids[i]) != len(ids[j]) {
			return len(ids[i]) > len(ids[j])
		}
		return ids[i] < ids[j]
	})
	quoted := make([]string, len(ids))
	for i, id := range ids {
		quoted[i] = regexp.QuoteMeta(id)
	}
	// Ensure model ID isn't immediately surrounded by identifier/hyphen/digit/dot chars
	reModelScanner = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.-])(` + strings.Join(quoted, "|") + `)(?:$|[^A-Za-z0-9_.-])`)
}

// Catalog returns a copy of the built-in LLM lifecycle catalog.
func Catalog() []ModelInfo {
	out := make([]ModelInfo, len(catalog))
	copy(out, catalog)
	return out
}

var scanExts = map[string]bool{
	".go": true, ".py": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true,
	".rs": true, ".java": true, ".rb": true, ".yaml": true, ".yml": true,
	".json": true, ".toml": true, ".env": true, ".example": true,
}

// ScanPath recursively scans a file or repository for hardcoded LLM model IDs and runs SN001-SN006.
func ScanPath(target string) (*ScanReport, error) {
	info, err := os.Stat(target)
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", target, err)
	}
	var files []string
	if !info.IsDir() {
		files = []string{target}
	} else {
		err = filepath.WalkDir(target, func(p string, d fs.DirEntry, werr error) error {
			if werr != nil {
				return werr
			}
			if d.IsDir() {
				name := d.Name()
				if name == ".git" || name == "node_modules" || name == "vendor" || name == "dist" || name == "build" {
					return filepath.SkipDir
				}
				return nil
			}
			ext := strings.ToLower(filepath.Ext(p))
			base := strings.ToLower(filepath.Base(p))
			if scanExts[ext] || strings.HasPrefix(base, ".env") {
				files = append(files, p)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("walk %s: %w", target, err)
		}
		sort.Strings(files)
	}

	contents := make(map[string]string, len(files))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", f, err)
		}
		rel := f
		if info.IsDir() {
			if r, err := filepath.Rel(target, f); err == nil {
				rel = r
			}
		}
		contents[rel] = string(b)
	}
	return ScanFiles(target, contents), nil
}

// ScanFiles audits an in-memory map of filename -> content against SN001-SN006.
func ScanFiles(target string, files map[string]string) *ScanReport {
	fnames := make([]string, 0, len(files))
	for k := range files {
		fnames = append(fnames, k)
	}
	sort.Strings(fnames)

	rep := &ScanReport{
		Target:       target,
		FilesScanned: len(fnames),
	}
	uniqueModels := map[string]bool{}
	filesWithModels := map[string]bool{}
	embeddingModels := map[string]bool{}

	add := func(rule, kind, sev, file string, line int, model, detail, sug string) {
		rep.Findings = append(rep.Findings, Finding{
			RuleID:     rule,
			Kind:       kind,
			Severity:   sev,
			File:       file,
			Line:       line,
			Model:      model,
			Detail:     detail,
			Suggestion: sug,
		})
		switch sev {
		case "HIGH":
			rep.HighCount++
		case "MEDIUM":
			rep.MediumCount++
		case "LOW":
			rep.LowCount++
		}
	}

	for _, fname := range fnames {
		lines := strings.Split(files[fname], "\n")
		for idx, line := range lines {
			lineNo := idx + 1
			// Scan sequentially using submatch indices to find all models on a line
			rest := line
			for {
				loc := reModelScanner.FindStringSubmatchIndex(rest)
				if loc == nil {
					break
				}
				modelID := rest[loc[2]:loc[3]]
				info := catalogByID[modelID]
				uniqueModels[modelID] = true
				filesWithModels[fname] = true
				if info.Kind == "embedding" {
					embeddingModels[modelID] = true
				}
				rep.References = append(rep.References, Reference{
					File:   fname,
					Line:   lineNo,
					Model:  modelID,
					Status: info.Status,
				})

				switch info.Status {
				case "retired":
					sug := fmt.Sprintf("Replace %q with %q immediately.", modelID, info.Replacement)
					if info.CostSavings != "" {
						sug += " (" + info.CostSavings + ")"
					}
					add("SN001", "RETIRED_MODEL_ID", "HIGH", fname, lineNo, modelID,
						fmt.Sprintf("Model %q is retired/shut down (guaranteed HTTP 404 failure in production).", modelID), sug)
				case "deprecated":
					sug := fmt.Sprintf("Migrate %q to %q before sunset cutoff.", modelID, info.Replacement)
					if info.CostSavings != "" {
						sug += " (" + info.CostSavings + ")"
					}
					add("SN002", "DEPRECATED_MODEL_ID", "HIGH", fname, lineNo, modelID,
						fmt.Sprintf("Model %q is deprecated / scheduled for sunset.", modelID), sug)
				case "rolling":
					add("SN003", "UNPINNED_ROLLING_ALIAS", "MEDIUM", fname, lineNo, modelID,
						fmt.Sprintf("Unpinned rolling alias %q risks silent prompt/JSON regressions when provider updates snapshots.", modelID),
						fmt.Sprintf("Pin an immutable dated snapshot such as %q.", info.Replacement))
				}

				if info.LegacyOverpay {
					add("SN004", "LEGACY_COST_OVERPAY", "MEDIUM", fname, lineNo, modelID,
						fmt.Sprintf("Legacy model %q incurs high overpay (%s vs %q).", modelID, info.CostSavings, info.Replacement),
						fmt.Sprintf("Benchmark and migrate to %q to capture immediate API cost reduction.", info.Replacement))
				}

				rest = rest[loc[3]:]
			}
		}
	}

	rep.FilesWithModels = len(filesWithModels)
	rep.ReferencesFound = len(rep.References)
	for m := range uniqueModels {
		rep.UniqueModels = append(rep.UniqueModels, m)
	}
	sort.Strings(rep.UniqueModels)

	// SN006: Mixed incompatible embedding models in same repo
	if len(embeddingModels) >= 2 {
		var embs []string
		for e := range embeddingModels {
			embs = append(embs, e)
		}
		sort.Strings(embs)
		add("SN006", "MIXED_EMBEDDING_MODELS", "HIGH", target, 1, strings.Join(embs, ","),
			fmt.Sprintf("Codebase references %d incompatible embedding spaces (%s) — mixing vectors corrupts cosine retrieval.",
				len(embs), strings.Join(embs, ", ")),
			"Standardize on one embedding model (e.g. `text-embedding-3-small`) and re-index all stored vectors together.")
	}

	// SN005: Scattered hardcoded model IDs across >=4 files
	if rep.FilesWithModels >= 4 {
		add("SN005", "SCATTERED_HARDCODED_MODELS", "LOW", target, 1, "__repo__",
			fmt.Sprintf("LLM model IDs are hardcoded across %d separate files (%d references).", rep.FilesWithModels, rep.ReferencesFound),
			"Centralize model selection into one config file or environment variable for one-line upgrades.")
	}

	score := 100 - rep.HighCount*20 - rep.MediumCount*10 - rep.LowCount*5
	if score < 0 {
		score = 0
	}
	rep.HealthScore = score
	switch {
	case score >= 90:
		rep.Grade = "A"
	case score >= 80:
		rep.Grade = "B"
	case score >= 70:
		rep.Grade = "C"
	case score >= 55:
		rep.Grade = "D"
	default:
		rep.Grade = "F"
	}
	return rep
}
