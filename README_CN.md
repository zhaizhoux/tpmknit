# tpmknit

> **零依赖 LLM 限流容量（RPM / ITPM / OTPM）与多轮对话平方级历史膨胀仿真器（`TP001`–`TP007`）— 在上线前预测 OpenAI Tier 1–5 / Anthropic Tier 1–4 / Gemini 429 击穿风险，自动推荐安全档位并生成零 CDN SVG 增长图表。**

单轮估算往往严重低估多轮 Agent 的真实 Token 消耗：8 轮循环会因历史上下文平方级重放导致 ITPM 暴涨 5 倍以上，上线首日即触发 HTTP 429 雪崩。`tpmknit` 离线精算每轮输入增长、突发峰值倍率、重试放大与各厂商缓存豁免口径，一键输出月费估算与安全档位建议。

## 核心特性

- **11 档内置厂商限流预设**：内置 `openai-tier1..5`、`anthropic-tier1..4`（精确区分 OTPM 与缓存读免计 ITPM）与 `gemini-tier1..2`。
- **7 项上线容量门禁（`TP001`–`TP007`）**：拦截 TPM / RPM / OTPM 击穿、安全余量不足 20%、平方级历史膨胀、重试雪崩与低缓存利用率。
- **自动安全档位推荐与可视化**：输出 Table / JSON / PR Markdown 及 `--html capacity.html` 零外链 SVG 每轮增长图。
- **零外部依赖**：纯 Go 1.22+ 标准库实现，自带 `tpmknit demo` 离线对比演示。

## 快速开始

```bash
go install github.com/zhaizhoux/tpmknit/cmd/tpmknit@latest

# 运行内置离线演示（8 轮过载上线 vs 4 轮缓存加固）
tpmknit demo

# 查看全部内置限流档位并仿真自定义工作负载
tpmknit tiers
tpmknit plan examples/workload.json --html capacity.html
```

## 开源协议

MIT License，详见 [LICENSE](LICENSE)。
