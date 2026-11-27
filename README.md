# typosrs

A modern, lightweight **FSRS** spaced-repetition vocabulary trainer with an Apple-inspired desktop GUI, tactile sound effects, and an optional terminal CLI — powered by a single decoupled Go core engine.

## Features

- **3-Stage Learn-Then-Test Flow**:
  1. **Learn**: Full card preview with phonetic, native pronunciation, meaning, and example sentence.
  2. **Erase & Recall Meaning**: Blur/erase the English word and type the Chinese meaning (fuzzy keyword matching).
  3. **Meaning to Spelling**: See only the Chinese meaning and spell the English word letter by letter.
- **Tactile Audio & Visual Feedback**: Zero-dependency Web Audio API mechanical key clicks, error thud + shake, and Face ID-style circular checkmark animation + crystalline chime.
- **Weak Words Hub**: Automatically tracks lapsed and high-difficulty words for focused drills.
- **Match Mini-Game**: 5-pair English–Chinese speed matching (mouse & keyboard `1-5` + `a-e`).
- **3-Minute Rush & Dual Leaderboards**: Ranked 3-minute speed challenge + cumulative memorized words leaderboard (extensible `LeaderboardProvider` interface).
- **FSRS Memory Dashboard**: 7-day due review forecast bar chart + 14-day GitHub-style activity heatmap.

## Architecture

```text
cmd/typosrs/        # Single binary entrypoint (Desktop GUI default, --tui for CLI)
internal/
  core/             # Pure FSRS scheduler, 3-phase study, match game, rush state machines
  storage/          # Embedded decks (daily, cet6, ielts) & ~/.typosrs/progress.json
  web/              # Embedded desktop GUI (HTML/CSS/JS + Web Audio SFX) & JSON API
  ui/               # Optional Bubble Tea terminal TUI
  audio/            # Non-blocking OS TTS wrapper
```

## Quick Start

```bash
# Launch Desktop GUI (default)
go run ./cmd/typosrs

# Or launch Terminal TUI
go run ./cmd/typosrs --tui

# Run all unit tests
go test -v ./...
```
