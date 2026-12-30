package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIDemoPlanTiersAndHTML(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"version"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "tpmknit v") {
		t.Fatalf("version failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"--help"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "tpmknit plan") {
		t.Fatalf("help failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"tiers"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "anthropic-tier3") {
		t.Fatalf("tiers failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"demo"}, &out, &errBuf); code != 0 {
		t.Fatalf("demo failed: code=%d err=%q", code, errBuf.String())
	}
	for _, want := range []string{"TP001", "TP002", "TP003", "TP005", "anthropic-tier3", "100/100 (Grade A)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("demo missing %q:\n%s", want, out.String())
		}
	}

	dir := t.TempDir()
	htmlP := filepath.Join(dir, "cap.html")
	out.Reset()
	if code := run([]string{"plan", "--tier", "openai-tier1", "--tasks-min", "20", "--turns", "6", "--html", htmlP, "--fail-on", "high"}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on overloaded tier1, got %d", code)
	}
	hb, err := os.ReadFile(htmlP)
	if err != nil || !strings.Contains(string(hb), "<svg") {
		t.Fatalf("expected SVG capacity chart, err=%v", err)
	}

	wFile := filepath.Join(dir, "w.json")
	if err := os.WriteFile(wFile, []byte(`{"name":"ok","tier":"openai-tier3","tasks_per_min":5,"turns_per_task":3,"base_system_tokens":1200,"tokens_added_per_turn":300,"output_tokens_per_turn":150,"burst_multiplier":2.0,"cache_hit_rate":0.6}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := run([]string{"sim", wFile, "--format", "json", "--fail-on", "low"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), `"health_score": 100`) {
		t.Fatalf("expected clean json pass, code=%d out=%s", code, out.String())
	}
	out.Reset()
	if code := run([]string{"audit", wFile, "--format", "md", "--fail-on", "none"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "## tpmknit Capacity Plan") {
		t.Fatalf("expected md pass, code=%d", code)
	}

	// Error codes
	if code := run(nil, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on empty args, got %d", code)
	}
	if code := run([]string{"unknown"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on unknown command, got %d", code)
	}
	if code := run([]string{"plan", wFile, "--format", "xml"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on bad format, got %d", code)
	}
	if code := run([]string{"plan", wFile, "--fail-on", "bogus"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on bad fail-on, got %d", code)
	}
}
