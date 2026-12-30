# tpmknit

> **Zero-dependency LLM rate-limit (RPM / ITPM / OTPM) & quadratic multi-turn history capacity simulator (`TP001`–`TP007`) — predict HTTP 429 saturation across OpenAI Tier 1–5, Anthropic Tier 1–4, and Gemini before launch day, with zero-CDN SVG growth charts.**

Single-turn math lies about multi-turn AI agents: an 8-turn agent loop replays conversation history quadratically ($\frac{T(T-1)}{2}$), turning 12 tasks/min into **1.48M peak ITPM** and instant launch-day HTTP 429 outages on Tier 1. `tpmknit` models exact per-turn quadratic history accumulation, burst multipliers, retry thundering-herd amplification, and provider cache-exemption semantics (e.g. Anthropic cache-read ITPM exemption vs OpenAI combined TPM), recommends the minimum safe provider tier, and exports Table, JSON, Markdown, and zero-CDN SVG HTML capacity charts.

---

## Why `tpmknit`?

| Launch-Day Blind Spot | Back-of-the-Envelope Single-Turn Math | `tpmknit` |
|---|---|---|
| Multi-turn agents replay growing history on every tool step | Underestimates real ITPM by **3x–8x** | **Exact per-turn quadratic input math + `TP005` bloat warning** |
| Tight Anthropic OTPM (output TPM) limits vs ITPM | Hidden bottleneck until 429s hit at peak | **Separate RPM, ITPM, and OTPM saturation checks (`TP001`–`TP003`)** |
| 2.5x–4x traffic bursts + 20% retry amplification | Average QPS looks fine while peak melts down | **Models burst + retry amplification + `<20%` headroom alert (`TP004`)** |
| Guessing which OpenAI / Anthropic / Gemini tier to request | Over-provisioning or painful mid-launch quota tickets | **Auto-recommends minimum safe tier + monthly spend + zero-CDN SVG chart** |

---

## Quick Start

### Install

```bash
go install github.com/zhaizhoux/tpmknit/cmd/tpmknit@latest
```

### Run Offline Demo

```bash
tpmknit demo
```

Real captured output:

```text
=== 1) Overloaded 8-Turn Agent Launch on Anthropic Tier 1 (`tpmknit plan`) ===
tpmknit — Zero-Dep LLM Rate-Limit & Multi-Turn Quadratic TPM Simulator
======================================================================
Workload     : support-agent-launch-tier1 (tier=anthropic-tier1 | 12.0 tasks/min x 8 turns | burst=2.5x)
Per-Task     : 45600 input tok (73.7% quadratic history) | 1760 output tok
Peak Util    : RPM=288/50 (576.0%) | ITPM=1477440/30000 (4924.8%) | OTPM=63360/8000 (792.0%)
Spend & Tier : ~$93864.41/mo | Recommended Tier: anthropic-tier4
Health Score : 0/100 (Grade F) | HIGH=3 MEDIUM=2 LOW=1

Findings
----------------------------------------------------------------------
  [HIGH  ] TP001 TPM_SATURATION_429        metric=itpm
          Peak quota TPM 1477440 exceeds anthropic-tier1 limit 30000 (4924.8% utilization -> guaranteed HTTP 429s).
          Fix: Upgrade to anthropic-tier4, enable prompt caching, or compact multi-turn history.
  [HIGH  ] TP002 RPM_SATURATION_429        metric=rpm
          Peak RPM 288 exceeds anthropic-tier1 limit 50 (576.0% utilization -> guaranteed HTTP 429s).
          Fix: Upgrade to anthropic-tier4 or shard across multiple API keys/regions.
  [HIGH  ] TP003 OTPM_SATURATION_429       metric=otpm
          Peak output TPM 63360 exceeds anthropic-tier1 OTPM limit 8000 (792.0% utilization).
          Fix: Upgrade to anthropic-tier4 or tighten max_tokens / output verbosity.
  [MEDIUM] TP005 QUADRATIC_HISTORY_BLOAT   metric=multi_turn_history
          8-turn loop repeats 73.7% of input tokens as quadratic conversation history (45600 tok/task).
          Fix: Summarize or fold older tool outputs between turns to turn O(T^2) history growth into O(T).
  [MEDIUM] TP006 RETRY_THUNDERING_HERD     metric=retry_rate
          Retry rate 20% amplifies peak quota pressure during transient 429/503 waves.
          Fix: Add exponential backoff with full jitter and a client-side circuit breaker.
  [LOW   ] TP007 MISSING_CACHE_LEVERAGE    metric=cache_hit_rate
          Cache hit rate is only 10% on a 8-turn agent with 1500-token system prefix.
          Fix: Stabilize static prefix / add cache_control breakpoints to slash ITPM usage and monthly spend.

=== 2) Hardened 4-Turn Agent with Caching on Anthropic Tier 3 (`tpmknit plan`) ===
tpmknit — Zero-Dep LLM Rate-Limit & Multi-Turn Quadratic TPM Simulator
======================================================================
Workload     : support-agent-hardened-tier3 (tier=anthropic-tier3 | 12.0 tasks/min x 4 turns | burst=2.5x)
Per-Task     : 9000 input tok (33.3% quadratic history) | 880 output tok
Peak Util    : RPM=124/2000 (6.2%) | ITPM=55620/800000 (7.0%) | OTPM=27192/160000 (17.0%)
Spend & Tier : ~$11084.84/mo | Recommended Tier: anthropic-tier2
Health Score : 100/100 (Grade A) | HIGH=0 MEDIUM=0 LOW=0

PASS — RPM, ITPM/OTPM headroom, multi-turn growth, and cache leverage are launch-ready.
```

---

## CLI Usage

```bash
# List all built-in OpenAI / Anthropic / Gemini rate-limit tier presets
tpmknit tiers

# Simulate from CLI flags
tpmknit plan --tier openai-tier2 --tasks-min 25 --turns 6 --sys-tok 2000 --turn-tok 900 --cache-hit 0.7

# Simulate from JSON workload spec + export zero-CDN SVG growth dashboard
tpmknit plan examples/workload.json --html capacity.html --format md --fail-on high
```

### Capacity Rules (`TP001`–`TP007`)

| Rule ID | Severity | Check |
|---|---|---|
| `TP001` | `HIGH` | Peak burst ITPM / combined TPM exceeds tier limit (`>100%`) |
| `TP002` | `HIGH` | Peak burst RPM exceeds tier limit (`>100%`) |
| `TP003` | `HIGH` | Peak burst OTPM (output TPM) exceeds provider limit (`>100%`) |
| `TP004` | `MEDIUM` | Peak utilization in `80%–100%` danger zone (`<20%` safety headroom) |
| `TP005` | `MEDIUM` | Multi-turn quadratic history accounts for `>=55%` of input tokens (`>=5` turns) |
| `TP006` | `MEDIUM` | Retry amplification `>=15%` risking 429 thundering-herd cascade |
| `TP007` | `LOW` | Multi-turn long-prefix agent with `<30%` prompt-cache leverage |

---

## License

MIT License — see [LICENSE](LICENSE).
