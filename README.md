# Grocery Deal Analyzer

A Go-based tool to scrape and analyze weekly grocery deals from major Toronto supermarkets. Includes Google Maps lookup for the nearest flyer and optional AI summarization using OpenAI, Gemini, or Claude.

一个用于抓取和分析多伦多主要超市每周优惠的 Go 工具，支持 Google Maps 最近门店查询，并可通过 OpenAI、Gemini、Claude 生成 AI 总结。

## Features 功能

- Scrape weekly flyers for Loblaws, No Frills, Metro, Walmart (Flipp data)
- Compare prices and spot best deals
- Generate weekly markdown report
- Find the nearest flyer by address (Google Maps Geocoding API)
- Optional AI deal summaries (OpenAI, Gemini, Claude)

- 抓取 Loblaws、No Frills、Metro、Walmart 的周优惠（Flipp 数据）
- 价格对比与最佳优惠发现
- 生成每周 Markdown 报告
- 通过地址找到最近的 Flyer（Google Maps Geocoding API）
- 可选 AI 优惠总结（OpenAI、Gemini、Claude）

## Quick Start 快速开始

```bash
make build
./bin/analyzer -scrape -report -output weekly_report.md
```

## Configuration 配置

Update `configs/config.yaml` with store details and selectors. Add API keys in environment variables:

更新 `configs/config.yaml` 的门店信息与选择器，并配置环境变量：

- OpenAI: `OPENAI_API_KEY`
- Gemini: `GOOGLE_API_KEY` (fallbacks: `GEMINI_API_KEY`, `GOOGLE_GENERATIVE_AI_API_KEY`)
- Claude: `ANTHROPIC_API_KEY`
- Google Maps: `GOOGLE_MAPS_API_KEY`
- Flipp SID (optional): `FLIPP_SID`

Flipp uses the postal code in `configs/config.yaml` (default Toronto `M5V2T6`).

Flipp 使用 `configs/config.yaml` 中的邮编（默认多伦多 `M5V2T6`）。

## Commands 命令

```bash
# Scrape all stores
./bin/analyzer -scrape -store all

# Generate report
./bin/analyzer -scrape -report -output weekly_report.md

# Find nearest flyer
./bin/analyzer -scrape -nearest "1 Yonge St, Toronto, ON"

# AI summary
./bin/analyzer -scrape -ai

# Start web server (default port 8080)
./bin/analyzer -serve -port 8080
```

## Web UI 网页界面

Open http://localhost:8080 after running `-serve`.

运行 `-serve` 后访问 http://localhost:8080。

## Deploy to Render 部署到 Render

1. Create a new Web Service from this repo.
2. Render auto-detects `render.yaml`.
3. Set env vars if needed: `GOOGLE_MAPS_API_KEY`, `OPENAI_API_KEY`, `GOOGLE_API_KEY`, `ANTHROPIC_API_KEY`, `FLIPP_SID`.

1. 在 Render 创建新的 Web Service。
2. Render 会自动识别 `render.yaml`。
3. 需要时设置环境变量：`GOOGLE_MAPS_API_KEY`、`OPENAI_API_KEY`、`GOOGLE_API_KEY`、`ANTHROPIC_API_KEY`、`FLIPP_SID`。

## Testing 测试

```bash
make test
```
