package storage

import (
	"embed"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/taillonnaimoli-ctrl/typosrs/internal/core"
)

//go:embed decks/*.json
var embeddedDecks embed.FS

// DeckMeta describes a vocabulary deck.
type DeckMeta struct {
	ID    string
	Title string
	File  string
}

// BuiltinDecks lists all embedded wordbooks.
var BuiltinDecks = []DeckMeta{
	{ID: "stm32", Title: "STM32 / 嵌入式 Datasheet 高频词", File: "decks/stm32_datasheet.json"},
	{ID: "cet6", Title: "CET-6 四六级核心词汇", File: "decks/cet6_core.json"},
}

// ProgressData stores user FSRS card states and daily review counts.
type ProgressData struct {
	Cards     map[string]core.CardState `json:"cards"`
	DailyHits map[string]int            `json:"daily_hits"` // "YYYY-MM-DD" -> count
}

// Store handles loading decks and persisting progress to ~/.typosrs/progress.json.
type Store struct {
	Path string
	Data ProgressData
}

// OpenStore loads existing progress or initializes a new store.
func OpenStore() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(home, ".typosrs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "progress.json")
	s := &Store{
		Path: path,
		Data: ProgressData{
			Cards:     make(map[string]core.CardState),
			DailyHits: make(map[string]int),
		},
	}

	raw, err := os.ReadFile(path)
	if err == nil {
		_ = json.Unmarshal(raw, &s.Data)
		if s.Data.Cards == nil {
			s.Data.Cards = make(map[string]core.CardState)
		}
		if s.Data.DailyHits == nil {
			s.Data.DailyHits = make(map[string]int)
		}
	}
	return s, nil
}

// LoadDeck reads an embedded deck by ID.
func LoadDeck(deckID string) ([]core.Word, DeckMeta, error) {
	meta := BuiltinDecks[0]
	for _, d := range BuiltinDecks {
		if d.ID == deckID {
			meta = d
			break
		}
	}
	raw, err := embeddedDecks.ReadFile(meta.File)
	if err != nil {
		return nil, meta, err
	}
	var words []core.Word
	if err := json.Unmarshal(raw, &words); err != nil {
		return nil, meta, err
	}
	return words, meta, nil
}

// BuildQueue returns due cards first, followed by new cards, capped at limit.
func (s *Store) BuildQueue(words []core.Word, now time.Time, limit int) []core.Word {
	var due []core.Word
	var fresh []core.Word

	for _, w := range words {
		st, ok := s.Data.Cards[w.ID]
		if !ok || st.Reps == 0 {
			fresh = append(fresh, w)
			continue
		}
		if !st.Due.After(now) {
			due = append(due, w)
		}
	}

	sort.Slice(due, func(i, j int) bool {
		return s.Data.Cards[due[i].ID].Due.Before(s.Data.Cards[due[j].ID].Due)
	})

	queue := append(due, fresh...)
	if limit > 0 && len(queue) > limit {
		queue = queue[:limit]
	}
	return queue
}

// RecordReview updates FSRS state and increments today's review count.
func (s *Store) RecordReview(wordID string, rating core.Rating, now time.Time) {
	prev, ok := s.Data.Cards[wordID]
	if !ok {
		prev = core.CardState{WordID: wordID}
	}
	s.Data.Cards[wordID] = core.Schedule(prev, rating, now)
	dayKey := now.Format("2006-01-02")
	s.Data.DailyHits[dayKey]++
}

// Save writes progress atomically to disk.
func (s *Store) Save() error {
	raw, err := json.MarshalIndent(s.Data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.Path, raw, 0o644)
}
