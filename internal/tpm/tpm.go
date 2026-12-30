package tpm

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
)

// TierQuota describes a provider rate-limit tier (RPM, ITPM/TPM, OTPM, and pricing).
type TierQuota struct {
	Name                string  `json:"name"`
	Provider            string  `json:"provider"`
	RPM                 int     `json:"rpm"`
	ITPM                int     `json:"itpm"` // input or combined TPM limit
	OTPM                int     `json:"otpm"` // output TPM limit (0 = shares ITPM)
	CacheExemptFromITPM bool    `json:"cache_exempt_from_itpm"`
	InputPricePer1M     float64 `json:"input_price_per_1m"`
	OutputPricePer1M    float64 `json:"output_price_per_1m"`
	CacheDiscount       float64 `json:"cache_discount"`
}

// WorkloadSpec describes a production multi-turn AI agent or API workload.
type WorkloadSpec struct {
	Name               string  `json:"name"`
	Tier               string  `json:"tier"` // e.g. openai-tier1..5, anthropic-tier1..4, gemini-tier1
	TasksPerMin        float64 `json:"tasks_per_min"`
	TurnsPerTask       int     `json:"turns_per_task"`
	BaseSystemTokens   int     `json:"base_system_tokens"`
	TokensAddedPerTurn int     `json:"tokens_added_per_turn"`
	OutputTokensPerTrn int     `json:"output_tokens_per_turn"`
	BurstMultiplier    float64 `json:"burst_multiplier"` // peak/avg ratio (default 2.5)
	RetryRate          float64 `json:"retry_rate"`       // e.g. 0.05 (5% retries)
	CacheHitRate       float64 `json:"cache_hit_rate"`   // 0..1 prefix cache hit rate on repeated prefix
	CustomRPM          int     `json:"custom_rpm,omitempty"`
	CustomITPM         int     `json:"custom_itpm,omitempty"`
	CustomOTPM         int     `json:"custom_otpm,omitempty"`
}

// TurnTokenPoint models per-turn quadratic input-token growth in a single multi-turn agent task.
type TurnTokenPoint struct {
	Turn         int `json:"turn"`
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// Finding represents one capacity or launch-readiness issue (TP001-TP007).
type Finding struct {
	RuleID     string `json:"rule_id"`
	Kind       string `json:"kind"`
	Severity   string `json:"severity"` // HIGH, MEDIUM, LOW
	Metric     string `json:"metric"`
	Detail     string `json:"detail"`
	Suggestion string `json:"suggestion"`
}

// CapacityReport aggregates exact quadratic multi-turn TPM/RPM/OTPM utilization, tier recommendations, and TP001-TP007 findings.
type CapacityReport struct {
	Workload          WorkloadSpec     `json:"workload"`
	Quota             TierQuota        `json:"quota"`
	TaskInputTokens   int              `json:"task_input_tokens"`
	TaskOutputTokens  int              `json:"task_output_tokens"`
	QuadraticHistoryP float64          `json:"quadratic_history_pct"`
	PeakRPM           float64          `json:"peak_rpm"`
	PeakRawITPM       float64          `json:"peak_raw_itpm"`
	PeakQuotaITPM     float64          `json:"peak_quota_itpm"`
	PeakOTPM          float64          `json:"peak_otpm"`
	RPMUtilPct        float64          `json:"rpm_util_pct"`
	ITPMUtilPct       float64          `json:"itpm_util_pct"`
	OTPMUtilPct       float64          `json:"otpm_util_pct"`
	EstMonthlyCostUSD float64          `json:"est_monthly_cost_usd"`
	RecommendedTier   string           `json:"recommended_tier"`
	PerTurnGrowth     []TurnTokenPoint `json:"per_turn_growth"`
	HighCount         int              `json:"high_count"`
	MediumCount       int              `json:"medium_count"`
	LowCount          int              `json:"low_count"`
	HealthScore       int              `json:"health_score"`
	Grade             string           `json:"grade"`
	Findings          []Finding        `json:"findings"`
}

var builtinTiers = []TierQuota{
	{Name: "openai-tier1", Provider: "openai", RPM: 500, ITPM: 30_000, OTPM: 0, CacheExemptFromITPM: false, InputPricePer1M: 2.50, OutputPricePer1M: 10.00, CacheDiscount: 0.50},
	{Name: "openai-tier2", Provider: "openai", RPM: 5_000, ITPM: 450_000, OTPM: 0, CacheExemptFromITPM: false, InputPricePer1M: 2.50, OutputPricePer1M: 10.00, CacheDiscount: 0.50},
	{Name: "openai-tier3", Provider: "openai", RPM: 5_000, ITPM: 800_000, OTPM: 0, CacheExemptFromITPM: false, InputPricePer1M: 2.50, OutputPricePer1M: 10.00, CacheDiscount: 0.50},
	{Name: "openai-tier4", Provider: "openai", RPM: 10_000, ITPM: 2_000_000, OTPM: 0, CacheExemptFromITPM: false, InputPricePer1M: 2.50, OutputPricePer1M: 10.00, CacheDiscount: 0.50},
	{Name: "openai-tier5", Provider: "openai", RPM: 10_000, ITPM: 30_000_000, OTPM: 0, CacheExemptFromITPM: false, InputPricePer1M: 2.50, OutputPricePer1M: 10.00, CacheDiscount: 0.50},
	{Name: "anthropic-tier1", Provider: "anthropic", RPM: 50, ITPM: 30_000, OTPM: 8_000, CacheExemptFromITPM: true, InputPricePer1M: 3.00, OutputPricePer1M: 15.00, CacheDiscount: 0.90},
	{Name: "anthropic-tier2", Provider: "anthropic", RPM: 1_000, ITPM: 450_000, OTPM: 90_000, CacheExemptFromITPM: true, InputPricePer1M: 3.00, OutputPricePer1M: 15.00, CacheDiscount: 0.90},
	{Name: "anthropic-tier3", Provider: "anthropic", RPM: 2_000, ITPM: 800_000, OTPM: 160_000, CacheExemptFromITPM: true, InputPricePer1M: 3.00, OutputPricePer1M: 15.00, CacheDiscount: 0.90},
	{Name: "anthropic-tier4", Provider: "anthropic", RPM: 4_000, ITPM: 2_000_000, OTPM: 400_000, CacheExemptFromITPM: true, InputPricePer1M: 3.00, OutputPricePer1M: 15.00, CacheDiscount: 0.90},
	{Name: "gemini-tier1", Provider: "gemini", RPM: 1_000, ITPM: 1_000_000, OTPM: 0, CacheExemptFromITPM: false, InputPricePer1M: 1.25, OutputPricePer1M: 5.00, CacheDiscount: 0.75},
	{Name: "gemini-tier2", Provider: "gemini", RPM: 2_000, ITPM: 4_000_000, OTPM: 0, CacheExemptFromITPM: false, InputPricePer1M: 1.25, OutputPricePer1M: 5.00, CacheDiscount: 0.75},
}

// LookupTier returns a built-in TierQuota by name (defaults to openai-tier1 if unrecognized).
func LookupTier(name string) (TierQuota, bool) {
	low := strings.ToLower(strings.TrimSpace(name))
	for _, t := range builtinTiers {
		if t.Name == low {
			return t, true
		}
	}
	return builtinTiers[0], false
}

// ListTierNames returns all built-in tier preset names sorted.
func ListTierNames() []string {
	out := make([]string, len(builtinTiers))
	for i, t := range builtinTiers {
		out[i] = t.Name
	}
	sort.Strings(out)
	return out
}

// LoadWorkload reads a WorkloadSpec JSON file from disk.
func LoadWorkload(path string) (*WorkloadSpec, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read workload %s: %w", path, err)
	}
	var spec WorkloadSpec
	if err := json.Unmarshal(b, &spec); err != nil {
		return nil, fmt.Errorf("parse workload %s: %w", path, err)
	}
	return &spec, nil
}

// Simulate computes quadratic multi-turn TPM/RPM/OTPM utilization, recommends a safe tier, and evaluates TP001-TP007.
func Simulate(spec WorkloadSpec) *CapacityReport {
	if spec.Name == "" {
		spec.Name = "agent-workload"
	}
	if spec.TurnsPerTask <= 0 {
		spec.TurnsPerTask = 1
	}
	if spec.BurstMultiplier <= 0 {
		spec.BurstMultiplier = 2.5
	}
	if spec.CacheHitRate < 0 {
		spec.CacheHitRate = 0
	}
	if spec.CacheHitRate > 0.95 {
		spec.CacheHitRate = 0.95
	}
	if spec.RetryRate < 0 {
		spec.RetryRate = 0
	}

	quota, _ := LookupTier(spec.Tier)
	if spec.CustomRPM > 0 {
		quota.RPM = spec.CustomRPM
	}
	if spec.CustomITPM > 0 {
		quota.ITPM = spec.CustomITPM
	}
	if spec.CustomOTPM > 0 {
		quota.OTPM = spec.CustomOTPM
	}

	// Exact per-turn quadratic history growth
	points := make([]TurnTokenPoint, 0, spec.TurnsPerTask)
	taskInput := 0
	historyRepeated := 0
	for k := 0; k < spec.TurnsPerTask; k++ {
		hist := k * spec.TokensAddedPerTurn
		inTok := spec.BaseSystemTokens + hist
		taskInput += inTok
		historyRepeated += hist
		points = append(points, TurnTokenPoint{
			Turn:         k + 1,
			InputTokens:  inTok,
			OutputTokens: spec.OutputTokensPerTrn,
		})
	}
	taskOutput := spec.TurnsPerTask * spec.OutputTokensPerTrn
	quadPct := 0.0
	if taskInput > 0 {
		quadPct = float64(historyRepeated) * 100.0 / float64(taskInput)
	}

	// Peak demand with burst & retry amplification
	amp := spec.BurstMultiplier * (1.0 + spec.RetryRate)
	peakRPM := spec.TasksPerMin * float64(spec.TurnsPerTask) * amp
	peakRawITPM := spec.TasksPerMin * float64(taskInput) * amp
	peakOTPM := spec.TasksPerMin * float64(taskOutput) * amp

	// Quota ITPM: Anthropic exempts cache reads from ITPM; OpenAI counts combined TPM (input + output)
	peakQuotaITPM := peakRawITPM
	if quota.CacheExemptFromITPM {
		peakQuotaITPM = peakRawITPM * (1.0 - spec.CacheHitRate)
	}
	if quota.OTPM == 0 {
		// Combined TPM quota (OpenAI/Gemini) counts input + output tokens together
		peakQuotaITPM += peakOTPM
	}

	rpmUtil := pct(peakRPM, float64(quota.RPM))
	itpmUtil := pct(peakQuotaITPM, float64(quota.ITPM))
	otpmUtil := 0.0
	if quota.OTPM > 0 {
		otpmUtil = pct(peakOTPM, float64(quota.OTPM))
	}

	// Steady-state monthly cost (average traffic * 43,200 min/month * (1 + retryRate))
	monthlyTasks := spec.TasksPerMin * 43_200.0 * (1.0 + spec.RetryRate)
	effectiveInPrice := quota.InputPricePer1M * (1.0 - spec.CacheHitRate*quota.CacheDiscount)
	monthlyInCost := (monthlyTasks * float64(taskInput) / 1_000_000.0) * effectiveInPrice
	monthlyOutCost := (monthlyTasks * float64(taskOutput) / 1_000_000.0) * quota.OutputPricePer1M
	monthlyTotal := round2(monthlyInCost + monthlyOutCost)

	// Recommend minimum safe tier (<80% utilization across RPM, ITPM, OTPM) for same provider
	recTier := "provisioned-throughput / multi-key-sharding"
	for _, cand := range builtinTiers {
		if cand.Provider != quota.Provider {
			continue
		}
		candITPM := peakRawITPM
		if cand.CacheExemptFromITPM {
			candITPM = peakRawITPM * (1.0 - spec.CacheHitRate)
		}
		if cand.OTPM == 0 {
			candITPM += peakOTPM
		}
		rpmOK := pct(peakRPM, float64(cand.RPM)) <= 80.0
		itpmOK := pct(candITPM, float64(cand.ITPM)) <= 80.0
		otpmOK := cand.OTPM == 0 || pct(peakOTPM, float64(cand.OTPM)) <= 80.0
		if rpmOK && itpmOK && otpmOK {
			recTier = cand.Name
			break
		}
	}

	rep := &CapacityReport{
		Workload:          spec,
		Quota:             quota,
		TaskInputTokens:   taskInput,
		TaskOutputTokens:  taskOutput,
		QuadraticHistoryP: round1(quadPct),
		PeakRPM:           round1(peakRPM),
		PeakRawITPM:       round1(peakRawITPM),
		PeakQuotaITPM:     round1(peakQuotaITPM),
		PeakOTPM:          round1(peakOTPM),
		RPMUtilPct:        round1(rpmUtil),
		ITPMUtilPct:       round1(itpmUtil),
		OTPMUtilPct:       round1(otpmUtil),
		EstMonthlyCostUSD: monthlyTotal,
		RecommendedTier:   recTier,
		PerTurnGrowth:     points,
	}

	add := func(rule, kind, sev, metric, detail, sug string) {
		rep.Findings = append(rep.Findings, Finding{
			RuleID:     rule,
			Kind:       kind,
			Severity:   sev,
			Metric:     metric,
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

	// TP001: ITPM / TPM saturation (>100%)
	if rep.ITPMUtilPct > 100.0 {
		add("TP001", "TPM_SATURATION_429", "HIGH", "itpm",
			fmt.Sprintf("Peak quota TPM %.0f exceeds %s limit %d (%.1f%% utilization -> guaranteed HTTP 429s).",
				rep.PeakQuotaITPM, quota.Name, quota.ITPM, rep.ITPMUtilPct),
			fmt.Sprintf("Upgrade to %s, enable prompt caching, or compact multi-turn history.", recTier))
	}
	// TP002: RPM saturation (>100%)
	if rep.RPMUtilPct > 100.0 {
		add("TP002", "RPM_SATURATION_429", "HIGH", "rpm",
			fmt.Sprintf("Peak RPM %.0f exceeds %s limit %d (%.1f%% utilization -> guaranteed HTTP 429s).",
				rep.PeakRPM, quota.Name, quota.RPM, rep.RPMUtilPct),
			fmt.Sprintf("Upgrade to %s or shard across multiple API keys/regions.", recTier))
	}
	// TP003: OTPM saturation (>100%)
	if quota.OTPM > 0 && rep.OTPMUtilPct > 100.0 {
		add("TP003", "OTPM_SATURATION_429", "HIGH", "otpm",
			fmt.Sprintf("Peak output TPM %.0f exceeds %s OTPM limit %d (%.1f%% utilization).",
				rep.PeakOTPM, quota.Name, quota.OTPM, rep.OTPMUtilPct),
			fmt.Sprintf("Upgrade to %s or tighten max_tokens / output verbosity.", recTier))
	}

	// TP004: Tight headroom (80%-100%)
	maxUtil := math.Max(rep.RPMUtilPct, math.Max(rep.ITPMUtilPct, rep.OTPMUtilPct))
	if maxUtil >= 80.0 && maxUtil <= 100.0 {
		add("TP004", "HEADROOM_UNDER_20PCT", "MEDIUM", "headroom",
			fmt.Sprintf("Peak utilization reaches %.1f%% (<20%% safety margin for bursts/retries).", maxUtil),
			fmt.Sprintf("Pre-upgrade to %s or add client-side token-bucket smoothing.", recTier))
	}

	// TP005: Quadratic multi-turn history bloat
	if spec.TurnsPerTask >= 5 && rep.QuadraticHistoryP >= 55.0 {
		add("TP005", "QUADRATIC_HISTORY_BLOAT", "MEDIUM", "multi_turn_history",
			fmt.Sprintf("%d-turn loop repeats %.1f%% of input tokens as quadratic conversation history (%d tok/task).",
				spec.TurnsPerTask, rep.QuadraticHistoryP, rep.TaskInputTokens),
			"Summarize or fold older tool outputs between turns to turn O(T^2) history growth into O(T).")
	}

	// TP006: Retry thundering-herd amplification
	if spec.RetryRate >= 0.15 {
		add("TP006", "RETRY_THUNDERING_HERD", "MEDIUM", "retry_rate",
			fmt.Sprintf("Retry rate %.0f%% amplifies peak quota pressure during transient 429/503 waves.", spec.RetryRate*100),
			"Add exponential backoff with full jitter and a client-side circuit breaker.")
	}

	// TP007: Missing prompt-cache leverage on multi-turn long system prompts
	if spec.TurnsPerTask >= 3 && spec.BaseSystemTokens >= 1024 && spec.CacheHitRate < 0.30 {
		add("TP007", "MISSING_CACHE_LEVERAGE", "LOW", "cache_hit_rate",
			fmt.Sprintf("Cache hit rate is only %.0f%% on a %d-turn agent with %d-token system prefix.",
				spec.CacheHitRate*100, spec.TurnsPerTask, spec.BaseSystemTokens),
			"Stabilize static prefix / add cache_control breakpoints to slash ITPM usage and monthly spend.")
	}

	score := 100 - rep.HighCount*24 - rep.MediumCount*12 - rep.LowCount*5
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

func pct(v, lim float64) float64 {
	if lim <= 0 {
		return 0
	}
	return (v / lim) * 100.0
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }

// DemoWorkloads returns (1) a launch-day 429-prone agent on Anthropic Tier 1 and (2) an optimized Tier 3 deployment.
func DemoWorkloads() (overloaded, ready WorkloadSpec) {
	overloaded = WorkloadSpec{
		Name:               "support-agent-launch-tier1",
		Tier:               "anthropic-tier1",
		TasksPerMin:        12,
		TurnsPerTask:       8,
		BaseSystemTokens:   1500,
		TokensAddedPerTurn: 1200,
		OutputTokensPerTrn: 220,
		BurstMultiplier:    2.5,
		RetryRate:          0.20,
		CacheHitRate:       0.10,
	}
	ready = WorkloadSpec{
		Name:               "support-agent-hardened-tier3",
		Tier:               "anthropic-tier3",
		TasksPerMin:        12,
		TurnsPerTask:       4,
		BaseSystemTokens:   1500,
		TokensAddedPerTurn: 500,
		OutputTokensPerTrn: 220,
		BurstMultiplier:    2.5,
		RetryRate:          0.03,
		CacheHitRate:       0.80,
	}
	return overloaded, ready
}
