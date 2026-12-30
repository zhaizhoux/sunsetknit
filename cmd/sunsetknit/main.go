package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/zhaizhoux/sunsetknit/internal/sunset"
)

const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	switch args[0] {
	case "scan", "audit":
		return runScan(args[1:], stdout, stderr)
	case "catalog":
		return runCatalog(stdout)
	case "demo":
		return runDemo(stdout, stderr)
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "sunsetknit v%s\n", version)
		return 0
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "sunsetknit: unknown subcommand %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `sunsetknit — Zero-dep codebase LLM model-ID sunset, unpinned-alias & cost-migration scanner

Usage:
  sunsetknit scan    <file-or-dir> [--format table|json|md|sarif] [--fail-on high|medium|low|none]
  sunsetknit catalog
  sunsetknit demo
  sunsetknit version
`)
}

func splitFlagsAndPositional(args []string, valueFlags map[string]bool) ([]string, []string) {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && len(a) > 1 {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && valueFlags[a] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			pos = append(pos, a)
		}
	}
	return flags, pos
}

func runScan(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	format := fs.String("format", "table", "output format: table, json, md, or sarif")
	failOn := fs.String("fail-on", "high", "exit non-zero threshold: high, medium, low, or none")

	flagArgs, posArgs := splitFlagsAndPositional(args, map[string]bool{
		"--format": true, "-format": true,
		"--fail-on": true, "-fail-on": true,
	})
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	target := "."
	if len(posArgs) > 0 {
		target = posArgs[0]
	}

	rep, err := sunset.ScanPath(target)
	if err != nil {
		fmt.Fprintf(stderr, "sunsetknit: %v\n", err)
		return 2
	}

	switch strings.ToLower(*format) {
	case "table":
		fmt.Fprint(stdout, sunset.FormatTable(rep))
	case "md", "markdown":
		fmt.Fprint(stdout, sunset.FormatMarkdown(rep))
	case "json":
		b, err := sunset.FormatJSON(rep)
		if err != nil {
			fmt.Fprintf(stderr, "sunsetknit: marshal json: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, string(b))
	case "sarif":
		b, err := sunset.FormatSARIF(rep)
		if err != nil {
			fmt.Fprintf(stderr, "sunsetknit: marshal sarif: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, string(b))
	default:
		fmt.Fprintf(stderr, "sunsetknit: unsupported format %q\n", *format)
		return 2
	}

	switch strings.ToLower(*failOn) {
	case "none":
		return 0
	case "high":
		if rep.HighCount > 0 {
			return 1
		}
	case "medium":
		if rep.HighCount > 0 || rep.MediumCount > 0 {
			return 1
		}
	case "low":
		if len(rep.Findings) > 0 {
			return 1
		}
	default:
		fmt.Fprintf(stderr, "sunsetknit: unsupported --fail-on %q\n", *failOn)
		return 2
	}
	return 0
}

func runCatalog(stdout io.Writer) int {
	fmt.Fprintf(stdout, "%-30s %-10s %-10s %-11s %s\n", "MODEL_ID", "PROVIDER", "KIND", "STATUS", "REPLACEMENT")
	for _, m := range sunset.Catalog() {
		rep := m.Replacement
		if rep == "" {
			rep = "-"
		}
		fmt.Fprintf(stdout, "%-30s %-10s %-10s %-11s %s\n", m.ID, m.Provider, m.Kind, m.Status, rep)
	}
	return 0
}

func runDemo(stdout, _ io.Writer) int {
	legacyFiles := map[string]string{
		"api/chat.py":      "MODEL = \"claude-2.1\"\nFALLBACK = \"gpt-4o\"\n",
		"api/summary.ts":   "export const model = \"gpt-3.5-turbo\";\n",
		"rag/ingest.py":    "EMBED_MODEL = \"text-embedding-ada-002\"\n",
		"rag/query.py":     "EMBED_MODEL = \"text-embedding-3-small\"\n",
		"ops/pricing.yaml": "default_model: gpt-4\n",
	}
	fmt.Fprintln(stdout, "=== 1) Scanning Legacy Repo with Sunset / Unpinned / Mixed-Embed Models ===")
	fmt.Fprintln(stdout, sunset.FormatTable(sunset.ScanFiles("demo/legacy-repo", legacyFiles)))

	cleanFiles := map[string]string{
		"config/models.json": "{\"chat\":\"gpt-4o-2024-11-20\",\"fast\":\"gpt-4o-mini-2024-07-18\",\"claude\":\"claude-sonnet-4-5-20250929\",\"embed\":\"text-embedding-3-small\"}\n",
	}
	fmt.Fprintln(stdout, "=== 2) Scanning Centralized Pinned Repo (`sunsetknit scan`) ===")
	fmt.Fprint(stdout, sunset.FormatTable(sunset.ScanFiles("demo/clean-repo", cleanFiles)))
	return 0
}
