package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/zhaizhoux/tpmknit/internal/tpm"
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
	case "plan", "sim", "audit":
		return runPlan(args[1:], stdout, stderr)
	case "tiers":
		fmt.Fprintln(stdout, strings.Join(tpm.ListTierNames(), "\n"))
		return 0
	case "demo":
		return runDemo(stdout, stderr)
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "tpmknit v%s\n", version)
		return 0
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "tpmknit: unknown subcommand %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `tpmknit — Zero-dep LLM rate-limit (RPM/ITPM/OTPM) & quadratic multi-turn capacity simulator

Usage:
  tpmknit plan  [<workload.json>] [flags]
  tpmknit tiers
  tpmknit demo
  tpmknit version

Flags for plan:
  --tier        provider tier preset (e.g. openai-tier1..5, anthropic-tier1..4, gemini-tier1..2)
  --tasks-min   average tasks/min (default: 10)
  --turns       LLM turns per agent task (default: 4)
  --sys-tok     base system prompt tokens (default: 1500)
  --turn-tok    tokens added to history each turn (default: 600)
  --out-tok     output tokens per turn (default: 200)
  --burst       peak burst multiplier (default: 2.5)
  --cache-hit   prompt-cache hit rate 0..0.95 (default: 0.50)
  --format      table | json | md (default: table)
  --html        optional path to write a zero-CDN SVG capacity dashboard
  --fail-on     high | medium | low | none (default: high)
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

func runPlan(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("plan", flag.ContinueOnError)
	fs.SetOutput(stderr)
	tier := fs.String("tier", "openai-tier2", "provider tier preset")
	tasksMin := fs.Float64("tasks-min", 10.0, "average tasks per minute")
	turns := fs.Int("turns", 4, "LLM turns per task")
	sysTok := fs.Int("sys-tok", 1500, "base system prompt tokens")
	turnTok := fs.Int("turn-tok", 600, "tokens added per turn")
	outTok := fs.Int("out-tok", 200, "output tokens per turn")
	burst := fs.Float64("burst", 2.5, "peak burst multiplier")
	cacheHit := fs.Float64("cache-hit", 0.50, "prompt-cache hit rate 0..0.95")
	format := fs.String("format", "table", "output format: table, json, or md")
	htmlPath := fs.String("html", "", "optional path to write zero-CDN SVG HTML dashboard")
	failOn := fs.String("fail-on", "high", "exit non-zero threshold: high, medium, low, or none")

	flagArgs, posArgs := splitFlagsAndPositional(args, map[string]bool{
		"--tier": true, "-tier": true,
		"--tasks-min": true, "-tasks-min": true,
		"--turns": true, "-turns": true,
		"--sys-tok": true, "-sys-tok": true,
		"--turn-tok": true, "-turn-tok": true,
		"--out-tok": true, "-out-tok": true,
		"--burst": true, "-burst": true,
		"--cache-hit": true, "-cache-hit": true,
		"--format": true, "-format": true,
		"--html": true, "-html": true,
		"--fail-on": true, "-fail-on": true,
	})
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}

	var spec tpm.WorkloadSpec
	if len(posArgs) > 0 {
		loaded, err := tpm.LoadWorkload(posArgs[0])
		if err != nil {
			fmt.Fprintf(stderr, "tpmknit: %v\n", err)
			return 2
		}
		spec = *loaded
	} else {
		spec = tpm.WorkloadSpec{
			Name:               "cli-workload",
			Tier:               *tier,
			TasksPerMin:        *tasksMin,
			TurnsPerTask:       *turns,
			BaseSystemTokens:   *sysTok,
			TokensAddedPerTurn: *turnTok,
			OutputTokensPerTrn: *outTok,
			BurstMultiplier:    *burst,
			CacheHitRate:       *cacheHit,
		}
	}

	rep := tpm.Simulate(spec)
	if *htmlPath != "" {
		if err := os.WriteFile(*htmlPath, []byte(tpm.FormatHTML(rep)), 0o644); err != nil {
			fmt.Fprintf(stderr, "tpmknit: write html %s: %v\n", *htmlPath, err)
			return 2
		}
	}

	switch strings.ToLower(*format) {
	case "table":
		fmt.Fprint(stdout, tpm.FormatTable(rep))
	case "md", "markdown":
		fmt.Fprint(stdout, tpm.FormatMarkdown(rep))
	case "json":
		b, err := tpm.FormatJSON(rep)
		if err != nil {
			fmt.Fprintf(stderr, "tpmknit: marshal json: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, string(b))
	default:
		fmt.Fprintf(stderr, "tpmknit: unsupported format %q\n", *format)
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
		fmt.Fprintf(stderr, "tpmknit: unsupported --fail-on %q\n", *failOn)
		return 2
	}
	return 0
}

func runDemo(stdout, _ io.Writer) int {
	overloaded, ready := tpm.DemoWorkloads()

	fmt.Fprintln(stdout, "=== 1) Overloaded 8-Turn Agent Launch on Anthropic Tier 1 (`tpmknit plan`) ===")
	fmt.Fprintln(stdout, tpm.FormatTable(tpm.Simulate(overloaded)))

	fmt.Fprintln(stdout, "=== 2) Hardened 4-Turn Agent with Caching on Anthropic Tier 3 (`tpmknit plan`) ===")
	fmt.Fprint(stdout, tpm.FormatTable(tpm.Simulate(ready)))
	return 0
}
