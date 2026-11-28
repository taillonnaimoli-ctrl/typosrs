# typosrs

> A lightweight, Apple-inspired **FSRS** spaced-repetition vocabulary trainer featuring **3-tier semantic grading**, **live memory decay bars**, **progressive scaffolding**, and **interleaved re-queue** — powered by a single decoupled Go engine driving both a native desktop GUI and a terminal CLI.

[![CI](https://github.com/taillonnaimoli-ctrl/typosrs/actions/workflows/ci.yml/badge.svg)](https://github.com/taillonnaimoli-ctrl/typosrs/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-green)

![typosrs Desktop Preview](./docs/preview.png)

## Highlights / 核心亮点

- **3-Stage Learn-Then-Test Flow（先记后考闭环）**
  1. **Learn（记忆卡片）**: Word, phonetic, native pronunciation, meaning, and real context example.
  2. **Erase & Recall Meaning（抹词写义）**: Gaussian-blur word masking + **3-tier semantic grading**:
     - 🟢 **Exact（精准匹配）**: Hits core meaning keywords.
     - 🟡 **Near / Synonym（词义相近 · 需精准把握）**: Detects close synonyms (e.g. `abundant` → `充足的`) or shared key characters, highlights in Apple Amber, and archives into a dedicated column in the Weak Words Hub.
     - 🔴 **Wrong（未命中）**: Triggers immediate reference reveal and interleaved re-queue.
  3. **Meaning to Spelling（看义拼词）**: Always displays the original meaning with **Progressive Scaffolding** and full post-answer comparison.
- **Cognitive Science Engine（认知科学差异化）**
  - **Live Memory Decay Bar（实时留存率血条）**: Computes real-time retention $R(t) = (1 + \frac{19}{81}\frac{t}{S})^{-0.5}$ for every reviewed word.
  - **Progressive Scaffolding（渐进式脚手架消隐）**: FSRS stability dynamically controls spelling hints (`Lv.1` first+last letter → `Lv.2` first letter → `Lv.3` pure blind recall).
  - **Interleaved Re-queue（穿插回炉机制）**: Missed words are re-inserted 2–3 cards later rather than repeated immediately, preventing short-term working-memory cheating.
- **Apple HIG Desktop Aesthetic & Tactile SFX**
  - macOS Dark/Light mode, SF Symbols-style crisp SVG icons, Dynamic Island-style Face ID success animation, and zero-dependency Web Audio API mechanical key clicks + crystalline success chimes.
- **Games, Dual Leaderboards & Analytics**
  - **Weak Words Hub**: Dual-column triage (`拼写/遗忘急救` + `词义相近·需精准把握`).
  - **Match Game**: 5-pair English–Chinese speed matching (mouse & keyboard `1–5` + `a–e`).
  - **3-Minute Rush & Dual Leaderboards**: 3-minute ranked score board + cumulative memorized words board (extensible `LeaderboardProvider` interface).
  - **FSRS Dashboard**: Live memory decay list, 7-day due forecast bar chart, and 14-day activity heatmap.

## Architecture / 架构设计

```text
cmd/typosrs/        # Single binary entrypoint (Desktop GUI default, --tui for CLI)
internal/
  core/             # Pure FSRS scheduler, 3-tier meaning evaluator, study/match/rush state machines (zero UI deps)
  storage/          # Embedded decks (daily, cet6, ielts), ~/.typosrs/progress.json, LeaderboardProvider interface
  web/              # Embedded Apple-style desktop GUI (HTML/CSS/JS + Web Audio SFX) & JSON REST API
  ui/               # Optional Bubble Tea (Elm/MVU) terminal TUI
  audio/            # Non-blocking OS TTS wrapper (macOS say / Linux espeak)
```

## Quick Start / 快速开始

```bash
# 1. Run Desktop GUI (default, auto-opens in browser)
go run ./cmd/typosrs

# 2. Or build single binary (~11 MB, zero runtime dependencies)
go build -o bin/typosrs ./cmd/typosrs
./bin/typosrs

# 3. Optional Terminal TUI mode
./bin/typosrs --tui

# 4. Run unit tests
go test -v ./...
```

## License

[MIT](./LICENSE)
