package tpm

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"
)

// FormatTable renders a crisp terminal capacity & quadratic multi-turn TPM report.
func FormatTable(r *CapacityReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "tpmknit — Zero-Dep LLM Rate-Limit & Multi-Turn Quadratic TPM Simulator\n")
	fmt.Fprintf(&b, "======================================================================\n")
	fmt.Fprintf(&b, "Workload     : %s (tier=%s | %.1f tasks/min x %d turns | burst=%.1fx)\n",
		r.Workload.Name, r.Quota.Name, r.Workload.TasksPerMin, r.Workload.TurnsPerTask, r.Workload.BurstMultiplier)
	fmt.Fprintf(&b, "Per-Task     : %d input tok (%.1f%% quadratic history) | %d output tok\n",
		r.TaskInputTokens, r.QuadraticHistoryP, r.TaskOutputTokens)
	fmt.Fprintf(&b, "Peak Util    : RPM=%.0f/%d (%.1f%%) | ITPM=%.0f/%d (%.1f%%)",
		r.PeakRPM, r.Quota.RPM, r.RPMUtilPct, r.PeakQuotaITPM, r.Quota.ITPM, r.ITPMUtilPct)
	if r.Quota.OTPM > 0 {
		fmt.Fprintf(&b, " | OTPM=%.0f/%d (%.1f%%)", r.PeakOTPM, r.Quota.OTPM, r.OTPMUtilPct)
	}
	b.WriteByte('\n')
	fmt.Fprintf(&b, "Spend & Tier : ~$%.2f/mo | Recommended Tier: %s\n", r.EstMonthlyCostUSD, r.RecommendedTier)
	fmt.Fprintf(&b, "Health Score : %d/100 (Grade %s) | HIGH=%d MEDIUM=%d LOW=%d\n",
		r.HealthScore, r.Grade, r.HighCount, r.MediumCount, r.LowCount)

	if len(r.Findings) == 0 {
		b.WriteString("\nPASS — RPM, ITPM/OTPM headroom, multi-turn growth, and cache leverage are launch-ready.\n")
		return b.String()
	}

	b.WriteString("\nFindings\n----------------------------------------------------------------------\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "  [%-6s] %-5s %-25s metric=%s\n", f.Severity, f.RuleID, f.Kind, f.Metric)
		fmt.Fprintf(&b, "          %s\n", f.Detail)
		fmt.Fprintf(&b, "          Fix: %s\n", f.Suggestion)
	}
	return b.String()
}

// FormatMarkdown renders a GitHub PR / RFC Markdown capacity plan summary.
func FormatMarkdown(r *CapacityReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## tpmknit Capacity Plan — `%s` (`%s`)\n\n", r.Workload.Name, r.Quota.Name)
	fmt.Fprintf(&b, "**Health Score:** `%d/100 (Grade %s)` | **Recommended Tier:** `%s` | **Est. Monthly Spend:** `$%.2f`\n\n",
		r.HealthScore, r.Grade, r.RecommendedTier, r.EstMonthlyCostUSD)
	fmt.Fprintf(&b, "| Dimension | Peak Demand | Tier Limit | Utilization |\n|---|---|---|---|\n")
	fmt.Fprintf(&b, "| RPM | %.0f | %d | %.1f%% |\n", r.PeakRPM, r.Quota.RPM, r.RPMUtilPct)
	fmt.Fprintf(&b, "| ITPM / TPM | %.0f | %d | %.1f%% |\n", r.PeakQuotaITPM, r.Quota.ITPM, r.ITPMUtilPct)
	if r.Quota.OTPM > 0 {
		fmt.Fprintf(&b, "| OTPM | %.0f | %d | %.1f%% |\n", r.PeakOTPM, r.Quota.OTPM, r.OTPMUtilPct)
	}
	b.WriteByte('\n')
	if len(r.Findings) == 0 {
		b.WriteString("> **PASS** — Launch capacity verified.\n")
		return b.String()
	}
	b.WriteString("| Rule | Severity | Metric | Detail |\n|---|---|---|---|\n")
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "| `%s` | **%s** | `%s` | %s |\n", f.RuleID, f.Severity, f.Metric, f.Detail)
	}
	return b.String()
}

// FormatHTML renders a zero-CDN inline SVG capacity & quadratic turn-growth dashboard.
func FormatHTML(r *CapacityReport) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="en"><head><meta charset="utf-8"><title>tpmknit Capacity Dashboard</title><style>`)
	b.WriteString(`body{font-family:system-ui,-apple-system,sans-serif;background:#0f172a;color:#e2e8f0;margin:0;padding:24px}`)
	b.WriteString(`.wrap{max-width:960px;margin:0 auto}.cards{display:grid;grid-template-columns:repeat(4,1fr);gap:12px;margin:16px 0}`)
	b.WriteString(`.card{background:#1e293b;border-radius:10px;padding:14px;border:1px solid #334155}.k{font-size:12px;color:#94a3b8;text-transform:uppercase}.v{font-size:20px;font-weight:700;margin-top:4px}`)
	b.WriteString(`.panel{background:#1e293b;border-radius:10px;padding:16px;margin-top:16px;border:1px solid #334155}table{width:100%;border-collapse:collapse;font-size:13px}th,td{padding:8px;border-bottom:1px solid #334155;text-align:left}`)
	b.WriteString(`</style></head><body><div class="wrap">`)
	fmt.Fprintf(&b, `<h1>tpmknit Capacity Plan — %s (%s)</h1>`, html.EscapeString(r.Workload.Name), html.EscapeString(r.Quota.Name))
	b.WriteString(`<div class="cards">`)
	fmt.Fprintf(&b, `<div class="card"><div class="k">Health Score</div><div class="v">%d/100 (%s)</div></div>`, r.HealthScore, html.EscapeString(r.Grade))
	fmt.Fprintf(&b, `<div class="card"><div class="k">Peak ITPM Util</div><div class="v">%.1f%%</div></div>`, r.ITPMUtilPct)
	fmt.Fprintf(&b, `<div class="card"><div class="k">Recommended Tier</div><div class="v">%s</div></div>`, html.EscapeString(r.RecommendedTier))
	fmt.Fprintf(&b, `<div class="card"><div class="k">Est. Spend/Mo</div><div class="v">$%.2f</div></div>`, r.EstMonthlyCostUSD)
	b.WriteString(`</div>`)

	maxIn := 1
	for _, pt := range r.PerTurnGrowth {
		if pt.InputTokens > maxIn {
			maxIn = pt.InputTokens
		}
	}
	barH := 28
	svgH := len(r.PerTurnGrowth)*barH + 40
	if svgH < 80 {
		svgH = 80
	}
	b.WriteString(`<div class="panel"><h2>Per-Turn Input Token Growth (Zero-CDN SVG)</h2>`)
	fmt.Fprintf(&b, `<svg viewBox="0 0 760 %d" width="100%%" role="img" aria-label="Per-turn token growth">`, svgH)
	for i, pt := range r.PerTurnGrowth {
		y := 16 + i*barH
		barW := int(float64(pt.InputTokens) / float64(maxIn) * 440.0)
		color := "#38bdf8"
		if i >= 4 {
			color = "#f59e0b"
		}
		if i >= 6 {
			color = "#ef4444"
		}
		fmt.Fprintf(&b, `<text x="8" y="%d" fill="#cbd5e1" font-size="12">Turn %d</text>`, y+14, pt.Turn)
		fmt.Fprintf(&b, `<rect x="90" y="%d" width="440" height="16" rx="4" fill="#0f172a"/>`, y)
		fmt.Fprintf(&b, `<rect x="90" y="%d" width="%d" height="16" rx="4" fill="%s"/>`, y, barW, color)
		fmt.Fprintf(&b, `<text x="542" y="%d" fill="#e2e8f0" font-size="12">%d in / %d out tok</text>`, y+14, pt.InputTokens, pt.OutputTokens)
	}
	b.WriteString(`</svg></div>`)

	b.WriteString(`<div class="panel"><h2>Findings</h2>`)
	if len(r.Findings) == 0 {
		b.WriteString(`<p>PASS — Launch capacity verified.</p>`)
	} else {
		b.WriteString(`<table><thead><tr><th>Rule</th><th>Severity</th><th>Metric</th><th>Detail</th></tr></thead><tbody>`)
		for _, f := range r.Findings {
			fmt.Fprintf(&b, `<tr><td><code>%s</code></td><td><strong>%s</strong></td><td><code>%s</code></td><td>%s</td></tr>`,
				html.EscapeString(f.RuleID), html.EscapeString(f.Severity), html.EscapeString(f.Metric), html.EscapeString(f.Detail))
		}
		b.WriteString(`</tbody></table>`)
	}
	b.WriteString(`</div></div></body></html>`)
	return b.String()
}

// FormatJSON marshals any struct to indented JSON.
func FormatJSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
