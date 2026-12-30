package tpm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSimulateOverloadedAndReadyWorkloads(t *testing.T) {
	overloaded, ready := DemoWorkloads()

	// 1) Overloaded launch triggers TP001, TP002, TP003, TP005, TP006, TP007
	repBad := Simulate(overloaded)
	got := map[string]bool{}
	for _, f := range repBad.Findings {
		got[f.RuleID] = true
	}
	for _, want := range []string{"TP001", "TP002", "TP003", "TP005", "TP006", "TP007"} {
		if !got[want] {
			t.Errorf("expected rule %s to trigger, findings=%+v", want, repBad.Findings)
		}
	}
	if repBad.Grade != "F" || repBad.RecommendedTier != "anthropic-tier4" {
		t.Errorf("expected Grade F + anthropic-tier4, got grade=%s rec=%s", repBad.Grade, repBad.RecommendedTier)
	}
	if !strings.Contains(FormatTable(repBad), "TP001") || !strings.Contains(FormatMarkdown(repBad), "`TP003`") {
		t.Errorf("missing expected output markers")
	}
	htmlOut := FormatHTML(repBad)
	if !strings.Contains(htmlOut, "<svg") || strings.Contains(htmlOut, "http://") || strings.Contains(htmlOut, "https://") {
		t.Errorf("HTML must include zero-CDN inline SVG")
	}

	// 2) Ready deployment passes 100/100 Grade A
	repGood := Simulate(ready)
	if len(repGood.Findings) != 0 || repGood.HealthScore != 100 || repGood.Grade != "A" {
		t.Fatalf("expected 100/100 Grade A, got score=%d findings=%+v", repGood.HealthScore, repGood.Findings)
	}
	if !strings.Contains(FormatTable(repGood), "PASS") || !strings.Contains(FormatMarkdown(repGood), "**PASS**") || !strings.Contains(FormatHTML(repGood), "PASS") {
		t.Errorf("expected PASS across renderers")
	}

	// 3) Tight headroom (80-100%) triggers TP004 on OpenAI Tier 1
	tight := WorkloadSpec{
		Name:               "tight-openai",
		Tier:               "openai-tier1",
		TasksPerMin:        10,
		TurnsPerTask:       1,
		BaseSystemTokens:   900,
		OutputTokensPerTrn: 150,
		BurstMultiplier:    2.5, // 10 * 1050 * 2.5 = 26,250 / 30,000 = 87.5%
	}
	repTight := Simulate(tight)
	foundTP004 := false
	for _, f := range repTight.Findings {
		if f.RuleID == "TP004" {
			foundTP004 = true
		}
	}
	if !foundTP004 {
		t.Errorf("expected TP004 for 87.5%% util, got %+v", repTight.Findings)
	}
}

func TestLoadWorkloadAndTiers(t *testing.T) {
	if len(ListTierNames()) < 10 {
		t.Errorf("expected >=10 built-in tiers")
	}
	if _, ok := LookupTier("openai-tier4"); !ok {
		t.Error("expected openai-tier4 lookup to succeed")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "w.json")
	if err := os.WriteFile(p, []byte(`{"name":"api","tier":"gemini-tier1","tasks_per_min":20,"turns_per_task":2,"base_system_tokens":500,"output_tokens_per_turn":100}`), 0o644); err != nil {
		t.Fatal(err)
	}
	spec, err := LoadWorkload(p)
	if err != nil || spec.Tier != "gemini-tier1" {
		t.Fatalf("LoadWorkload unexpected: spec=%+v err=%v", spec, err)
	}
	if js, err := FormatJSON(Simulate(*spec)); err != nil || !strings.Contains(string(js), `"gemini-tier1"`) {
		t.Errorf("FormatJSON error: %v", err)
	}
	if _, err := LoadWorkload("/nonexistent/w.json"); err == nil {
		t.Error("expected missing file error")
	}
}
