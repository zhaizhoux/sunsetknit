# sunsetknit

> **Zero-dependency codebase LLM model-ID sunset, unpinned-alias & cost-migration scanner (`SN001`–`SN006`) — finds retired 404 models, deprecated snapshots, unpinned rolling aliases, legacy overpay, scattered hardcoding, and incompatible mixed embedding models across your repository with SARIF 2.1.0 support.**

Production AI repositories silently accumulate hardcoded OpenAI, Anthropic, and Google Gemini model strings across Python, TypeScript, Go, YAML, JSON, and `.env` files. When providers retire old snapshots (`claude-2.1`, `gpt-4-0314`, `gemini-1.0-pro`) or teams accidentally mix `text-embedding-ada-002` with `text-embedding-3-small`, outages and silent retrieval corruption hit without warning. `sunsetknit` scans your entire repo offline in milliseconds, maps 40+ model IDs to exact drop-in replacements with cost-savings estimates, and outputs Table, JSON, PR Markdown, and **SARIF 2.1.0**.

---

## Why `sunsetknit`?

| Production Risk | `grep` Across Monorepos | `sunsetknit` |
|---|---|---|
| Retired models (`claude-2.1`, `text-davinci-003`, `gemini-1.0-pro`) | Must remember 40+ deprecation tables manually | **`SN001` / `SN002` flags every retired & deprecated `file:line` + replacement** |
| Unpinned rolling aliases (`gpt-4o`, `claude-sonnet-4-latest`) | Easy to miss while pinned snapshots get false-flagged | **Longest-match scanner flags rolling aliases (`SN003`) without flagging pinned snapshots** |
| Legacy overpay (`gpt-4` at $30/1M, `text-embedding-ada-002` 5x costlier) | Burns budget silently for months | **`SN004` highlights exact drop-in cost savings (62%–99%)** |
| Ingest uses `ada-002` while query uses `embedding-3-small` | Silently destroys vector similarity scores | **`SN006` catches incompatible mixed embedding spaces + SARIF 2.1.0** |

---

## Quick Start

### Install

```bash
go install github.com/zhaizhoux/sunsetknit/cmd/sunsetknit@latest
```

### Run Offline Demo

```bash
sunsetknit demo
```

Real captured output:

```text
=== 1) Scanning Legacy Repo with Sunset / Unpinned / Mixed-Embed Models ===
sunsetknit — Zero-Dep Codebase LLM Model-ID Sunset & Cost-Migration Scanner
===========================================================================
Target       : demo/legacy-repo (5 files scanned | 5 model files | 6 refs)
Models Found : claude-2.1, gpt-3.5-turbo, gpt-4, gpt-4o, text-embedding-3-small, text-embedding-ada-002
Health Score : 0/100 (Grade F) | HIGH=4 MEDIUM=4 LOW=1

Findings
---------------------------------------------------------------------------
  [HIGH  ] SN001 RETIRED_MODEL_ID            api/chat.py:1 (claude-2.1)
          Model "claude-2.1" is retired/shut down (guaranteed HTTP 404 failure in production).
          Fix: Replace "claude-2.1" with "claude-sonnet-4-5-20250929" immediately. (~62% cheaper)
  [MEDIUM] SN003 UNPINNED_ROLLING_ALIAS      api/chat.py:2 (gpt-4o)
          Unpinned rolling alias "gpt-4o" risks silent prompt/JSON regressions when provider updates snapshots.
          Fix: Pin an immutable dated snapshot such as "gpt-4o-2024-11-20".
  [HIGH  ] SN002 DEPRECATED_MODEL_ID         api/summary.ts:1 (gpt-3.5-turbo)
          Model "gpt-3.5-turbo" is deprecated / scheduled for sunset.
          Fix: Migrate "gpt-3.5-turbo" to "gpt-4o-mini-2024-07-18" before sunset cutoff. (~70% cheaper)
  [MEDIUM] SN003 UNPINNED_ROLLING_ALIAS      ops/pricing.yaml:1 (gpt-4)
          Unpinned rolling alias "gpt-4" risks silent prompt/JSON regressions when provider updates snapshots.
          Fix: Pin an immutable dated snapshot such as "gpt-4o-2024-11-20".
  [MEDIUM] SN004 LEGACY_COST_OVERPAY         ops/pricing.yaml:1 (gpt-4)
          Legacy model "gpt-4" incurs high overpay (~91% cheaper ($30 -> $2.50/1M) vs "gpt-4o-2024-11-20").
          Fix: Benchmark and migrate to "gpt-4o-2024-11-20" to capture immediate API cost reduction.
  [HIGH  ] SN002 DEPRECATED_MODEL_ID         rag/ingest.py:1 (text-embedding-ada-002)
          Model "text-embedding-ada-002" is deprecated / scheduled for sunset.
          Fix: Migrate "text-embedding-ada-002" to "text-embedding-3-small" before sunset cutoff. (80% cheaper ($0.10 -> $0.02/1M))
  [MEDIUM] SN004 LEGACY_COST_OVERPAY         rag/ingest.py:1 (text-embedding-ada-002)
          Legacy model "text-embedding-ada-002" incurs high overpay (80% cheaper ($0.10 -> $0.02/1M) vs "text-embedding-3-small").
          Fix: Benchmark and migrate to "text-embedding-3-small" to capture immediate API cost reduction.
  [HIGH  ] SN006 MIXED_EMBEDDING_MODELS      demo/legacy-repo:1 (text-embedding-3-small,text-embedding-ada-002)
          Codebase references 2 incompatible embedding spaces (text-embedding-3-small, text-embedding-ada-002) — mixing vectors corrupts cosine retrieval.
          Fix: Standardize on one embedding model (e.g. `text-embedding-3-small`) and re-index all stored vectors together.
  [LOW   ] SN005 SCATTERED_HARDCODED_MODELS  demo/legacy-repo:1 (__repo__)
          LLM model IDs are hardcoded across 5 separate files (6 references).
          Fix: Centralize model selection into one config file or environment variable for one-line upgrades.

=== 2) Scanning Centralized Pinned Repo (`sunsetknit scan`) ===
sunsetknit — Zero-Dep Codebase LLM Model-ID Sunset & Cost-Migration Scanner
===========================================================================
Target       : demo/clean-repo (1 files scanned | 1 model files | 4 refs)
Models Found : claude-sonnet-4-5-20250929, gpt-4o-2024-11-20, gpt-4o-mini-2024-07-18, text-embedding-3-small
Health Score : 100/100 (Grade A) | HIGH=0 MEDIUM=0 LOW=0

PASS — all discovered LLM model IDs are pinned, current, and vector-space consistent.
```

---

## CLI Usage

```bash
# Scan a repository and block CI on retired/deprecated/mixed-embedding models
sunsetknit scan . --fail-on high

# Emit SARIF 2.1.0 for GitHub Code Scanning or Markdown for PR comments
sunsetknit scan . --format sarif > sunsetknit.sarif
sunsetknit scan . --format md --fail-on none

# Print the full built-in lifecycle & replacement catalog
sunsetknit catalog
```

### Audit Rules (`SN001`–`SN006`)

| Rule ID | Severity | Check |
|---|---|---|
| `SN001` | `HIGH` | Retired / shut-down model ID (guaranteed HTTP 404 failure) |
| `SN002` | `HIGH` | Deprecated / sunset-scheduled model ID with drop-in replacement |
| `SN003` | `MEDIUM` | Unpinned rolling alias (`gpt-4o`, `claude-sonnet-4-latest`) risking silent drift |
| `SN004` | `MEDIUM` | Legacy high-cost model (`gpt-4`, `claude-3-opus`, `ada-002`) with 60%–95% cheaper upgrade |
| `SN005` | `LOW` | Hardcoded model IDs scattered across `>=4` separate source files |
| `SN006` | `HIGH` | Multiple incompatible embedding models referenced in the same repo (corrupts vector search) |

---

## License

MIT License — see [LICENSE](LICENSE).
