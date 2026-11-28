package storage

import (
	"embed"
	"encoding/json"
	"os"
	"os/user"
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

// BuiltinDecks lists all general-audience embedded wordbooks.
var BuiltinDecks = []DeckMeta{
	{ID: "daily", Title: "日常高频核心词 (Daily Core)", File: "decks/daily_core.json"},
	{ID: "cet6", Title: "大学四六级核心词 (CET-6)", File: "decks/cet6_core.json"},
	{ID: "ielts", Title: "雅思 / 考研进阶词 (IELTS)", File: "decks/ielts_core.json"},
}

// RushRecord is one entry on the 3-minute speed challenge leaderboard.
type RushRecord struct {
	Player   string    `json:"player"`
	Score    int       `json:"score"`
	Accuracy float64   `json:"accuracy"`
	Deck     string    `json:"deck"`
	At       time.Time `json:"at"`
}

// MasteryRecord is one entry on the cumulative memorized words leaderboard.
type MasteryRecord struct {
	Player    string    `json:"player"`
	Memorized int       `json:"memorized"`
	UpdatedAt time.Time `json:"updated_at"`
}

// LeaderboardProvider defines an extensible interface so a future cloud backend
// (e.g. HTTP API / Supabase) can replace or sync with the local JSON store.
type LeaderboardProvider interface {
	AddRushScore(rec RushRecord)
	TopRushScores(limit int) []RushRecord
	UpdateMastery(player string, memorized int, now time.Time)
	TopMastery(limit int) []MasteryRecord
}

// ProgressData stores user FSRS states, daily hits, and dual leaderboards.
type ProgressData struct {
	Player        string                    `json:"player"`
	Cards         map[string]core.CardState `json:"cards"`
	DailyHits     map[string]int            `json:"daily_hits"`
	RushBoard     []RushRecord              `json:"rush_board"`
	MasteryBoard  []MasteryRecord           `json:"mastery_board"`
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

	defaultPlayer := "Player"
	if u, err := user.Current(); err == nil && u.Username != "" {
		defaultPlayer = u.Username
	}

	s := &Store{
		Path: path,
		Data: ProgressData{
			Player:    defaultPlayer,
			Cards:     make(map[string]core.CardState),
			DailyHits: make(map[string]int),
		},
	}

	raw, err := os.ReadFile(path)
	if err == nil {
		_ = json.Unmarshal(raw, &s.Data)
		if s.Data.Player == "" {
			s.Data.Player = defaultPlayer
		}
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

// LoadAllWords loads every word across all built-in decks.
func LoadAllWords() []core.Word {
	seen := make(map[string]bool)
	var all []core.Word
	for _, d := range BuiltinDecks {
		words, _, err := LoadDeck(d.ID)
		if err != nil {
			continue
		}
		for _, w := range words {
			if !seen[w.ID] {
				seen[w.ID] = true
				all = append(all, w)
			}
		}
	}
	return all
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

// WeakWords returns words flagged as weak (lapses > 0 or high difficulty), sorted by risk.
func (s *Store) WeakWords(allWords []core.Word) []core.Word {
	var weak []core.Word
	for _, w := range allWords {
		if st, ok := s.Data.Cards[w.ID]; ok && st.IsWeak() {
			weak = append(weak, w)
		}
	}
	sort.Slice(weak, func(i, j int) bool {
		si := s.Data.Cards[weak[i].ID]
		sj := s.Data.Cards[weak[j].ID]
		if si.Lapses != sj.Lapses {
			return si.Lapses > sj.Lapses
		}
		return si.Difficulty > sj.Difficulty
	})
	return weak
}

// ImpreciseWords returns words where the user gave near-synonym answers (Yellow), sorted by count.
func (s *Store) ImpreciseWords(allWords []core.Word) []core.Word {
	var list []core.Word
	for _, w := range allWords {
		if st, ok := s.Data.Cards[w.ID]; ok && st.IsImprecise() {
			list = append(list, w)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return s.Data.Cards[list[i].ID].ImpreciseCount > s.Data.Cards[list[j].ID].ImpreciseCount
	})
	return list
}

// RecordImprecise increments the imprecise-meaning counter for a word (Yellow grading).
func (s *Store) RecordImprecise(wordID string) {
	prev, ok := s.Data.Cards[wordID]
	if !ok {
		prev = core.CardState{WordID: wordID}
	}
	prev.ImpreciseCount++
	s.Data.Cards[wordID] = prev
}

// MemorizedCount counts how many unique words have been reviewed at least once.
func (s *Store) MemorizedCount() int {
	count := 0
	for _, c := range s.Data.Cards {
		if c.Reps > 0 {
			count++
		}
	}
	return count
}

// RecordReview updates FSRS state, increments today's review count, and syncs mastery board.
func (s *Store) RecordReview(wordID string, rating core.Rating, now time.Time) {
	prev, ok := s.Data.Cards[wordID]
	if !ok {
		prev = core.CardState{WordID: wordID}
	}
	s.Data.Cards[wordID] = core.Schedule(prev, rating, now)
	dayKey := now.Format("2006-01-02")
	s.Data.DailyHits[dayKey]++
	s.UpdateMastery(s.Data.Player, s.MemorizedCount(), now)
}

// AddRushScore appends a 3-minute rush result and keeps the board sorted descending.
func (s *Store) AddRushScore(rec RushRecord) {
	s.Data.RushBoard = append(s.Data.RushBoard, rec)
	sort.Slice(s.Data.RushBoard, func(i, j int) bool {
		if s.Data.RushBoard[i].Score != s.Data.RushBoard[j].Score {
			return s.Data.RushBoard[i].Score > s.Data.RushBoard[j].Score
		}
		return s.Data.RushBoard[i].Accuracy > s.Data.RushBoard[j].Accuracy
	})
	if len(s.Data.RushBoard) > 20 {
		s.Data.RushBoard = s.Data.RushBoard[:20]
	}
}

// TopRushScores returns top N 3-minute rush scores.
func (s *Store) TopRushScores(limit int) []RushRecord {
	if limit <= 0 || limit > len(s.Data.RushBoard) {
		limit = len(s.Data.RushBoard)
	}
	return s.Data.RushBoard[:limit]
}

// UpdateMastery updates the cumulative memorized words leaderboard for a player.
func (s *Store) UpdateMastery(player string, memorized int, now time.Time) {
	updated := false
	for i := range s.Data.MasteryBoard {
		if s.Data.MasteryBoard[i].Player == player {
			s.Data.MasteryBoard[i].Memorized = memorized
			s.Data.MasteryBoard[i].UpdatedAt = now
			updated = true
			break
		}
	}
	if !updated {
		s.Data.MasteryBoard = append(s.Data.MasteryBoard, MasteryRecord{
			Player:    player,
			Memorized: memorized,
			UpdatedAt: now,
		})
	}
	sort.Slice(s.Data.MasteryBoard, func(i, j int) bool {
		return s.Data.MasteryBoard[i].Memorized > s.Data.MasteryBoard[j].Memorized
	})
}

// TopMastery returns top N cumulative mastery records.
func (s *Store) TopMastery(limit int) []MasteryRecord {
	if limit <= 0 || limit > len(s.Data.MasteryBoard) {
		limit = len(s.Data.MasteryBoard)
	}
	return s.Data.MasteryBoard[:limit]
}

// Save writes progress to disk.
func (s *Store) Save() error {
	raw, err := json.MarshalIndent(s.Data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.Path, raw, 0o644)
}
