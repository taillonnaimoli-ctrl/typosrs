package core

import (
	"time"
	"unicode"
)

// Word represents a single vocabulary entry.
type Word struct {
	ID       string `json:"id"`
	Text     string `json:"text"`
	Phonetic string `json:"phonetic"`
	Meaning  string `json:"meaning"`
	Example  string `json:"example"`
}

// CompletedWord records the outcome of typing one word.
type CompletedWord struct {
	Word     Word
	Rating   Rating
	Mistakes int
	Elapsed  time.Duration
}

// Session is a pure state machine for a typing + FSRS review session.
// It has zero dependency on any terminal or UI library.
type Session struct {
	Queue      []Word
	Index      int
	Typed      []rune
	WordErrors int // Mistakes made on the current word
	TotalKeys  int
	GoodKeys   int
	Combo      int
	MaxCombo   int
	StartTime  time.Time
	WordStart  time.Time
	Results    []CompletedWord
	Finished   bool
}

// NewSession initializes a typing session for the given word queue.
func NewSession(words []Word, now time.Time) *Session {
	return &Session{
		Queue:     words,
		StartTime: now,
		WordStart: now,
		Finished:  len(words) == 0,
	}
}

// CurrentWord returns the active word, or an empty Word if finished.
func (s *Session) CurrentWord() Word {
	if s.Finished || s.Index >= len(s.Queue) {
		return Word{}
	}
	return s.Queue[s.Index]
}

// HandleRune processes a single typed character and returns (wordCompleted, lastResult).
func (s *Session) HandleRune(r rune, now time.Time) (bool, *CompletedWord) {
	if s.Finished {
		return false, nil
	}
	target := []rune(s.CurrentWord().Text)
	if len(s.Typed) >= len(target) {
		return false, nil
	}

	s.TotalKeys++
	expected := target[len(s.Typed)]
	if unicode.ToLower(r) == unicode.ToLower(expected) {
		s.GoodKeys++
		s.Combo++
		if s.Combo > s.MaxCombo {
			s.MaxCombo = s.Combo
		}
		s.Typed = append(s.Typed, expected)
	} else {
		s.WordErrors++
		s.Combo = 0
		return false, nil
	}

	// Check if word is now complete
	if len(s.Typed) == len(target) {
		elapsed := now.Sub(s.WordStart)
		rating := AutoGrade(s.WordErrors, elapsed, len(target))
		res := CompletedWord{
			Word:     s.CurrentWord(),
			Rating:   rating,
			Mistakes: s.WordErrors,
			Elapsed:  elapsed,
		}
		s.Results = append(s.Results, res)
		s.advance(now)
		return true, &res
	}
	return false, nil
}

// HandleBackspace removes the last correctly typed character.
func (s *Session) HandleBackspace() {
	if s.Finished || len(s.Typed) == 0 {
		return
	}
	s.Typed = s.Typed[:len(s.Typed)-1]
}

// SkipWord marks the current word as Again and moves to the next word.
func (s *Session) SkipWord(now time.Time) CompletedWord {
	res := CompletedWord{
		Word:     s.CurrentWord(),
		Rating:   Again,
		Mistakes: s.WordErrors + 1,
		Elapsed:  now.Sub(s.WordStart),
	}
	s.Combo = 0
	s.Results = append(s.Results, res)
	s.advance(now)
	return res
}

func (s *Session) advance(now time.Time) {
	s.Index++
	s.Typed = nil
	s.WordErrors = 0
	s.WordStart = now
	if s.Index >= len(s.Queue) {
		s.Finished = true
	}
}

// Accuracy returns keystroke accuracy percentage [0, 100].
func (s *Session) Accuracy() float64 {
	if s.TotalKeys == 0 {
		return 100.0
	}
	return float64(s.GoodKeys) / float64(s.TotalKeys) * 100.0
}

// WPM returns typing speed in words-per-minute (standard 5 chars = 1 word).
func (s *Session) WPM(now time.Time) float64 {
	mins := now.Sub(s.StartTime).Minutes()
	if mins < 0.01 {
		return 0
	}
	return (float64(s.GoodKeys) / 5.0) / mins
}
