# typosrs

A terminal-first, geek-friendly typing & spaced-repetition vocabulary trainer powered by **FSRS** and **Bubble Tea**.

## Features

- **Zero-friction TUI**: Instant launch in your terminal, full keyboard workflow, no browser bloat.
- **Auto-graded FSRS Scheduling**: Automatically grades recall quality (`Again` / `Hard` / `Good` / `Easy`) from typing mistakes and response latency, then schedules reviews using the FSRS forgetting curve.
- **Engineering & Exam Decks**: Built-in `stm32` (embedded datasheet vocabulary) and `cet6` decks.
- **Instant Feedback**: Per-character green/red highlighting, live WPM, accuracy, combo counter, native macOS pronunciation (`say`), blind-spelling mode (`Ctrl+B`), and a 14-day contribution heatmap.

## Architecture

```text
cmd/typosrs/        # CLI entrypoint & flags
internal/
  core/             # Pure FSRS scheduler & typing state machine (zero UI deps)
  storage/          # Embedded decks & ~/.typosrs/progress.json persistence
  audio/            # Non-blocking OS TTS wrapper
  ui/               # Bubble Tea (Elm/MVU) TUI rendering & key handling
```

## Quick Start

```bash
go run ./cmd/typosrs
# Or jump directly into a deck:
go run ./cmd/typosrs --deck stm32
```

## Run Tests

```bash
go test -v ./...
```
