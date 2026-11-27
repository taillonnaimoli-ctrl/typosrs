package core

import (
	"math/rand"
	"time"
	"unicode"
)

// StudyPhase defines the 3-step learning flow: Learn -> Erase-word Recall Meaning -> Meaning-to-Spell.
type StudyPhase int

const (
	PhaseLearn         StudyPhase = iota // 1. 记忆阶段：展示单词、音标、释义、例句
	PhaseRecallMeaning                   // 2. 抹词写义：先看单词，按 Space 抹去单词后输入中文意思
	PhaseSpellWord                       // 3. 看义拼词：只给中文释义，拼出英文单词
)

func (p StudyPhase) Label() string {
	switch p {
	case PhaseLearn:
		return "阶段 1/3 · 记忆单词"
	case PhaseRecallMeaning:
		return "阶段 2/3 · 抹词写义"
	case PhaseSpellWord:
		return "阶段 3/3 · 看义拼词"
	default:
		return ""
	}
}

// CompletedWord records the final FSRS outcome of a word after finishing the full study flow.
type CompletedWord struct {
	Word     Word
	Rating   Rating
	Mistakes int
	Elapsed  time.Duration
}

// StudySession is a pure state machine for the 3-phase Learn -> RecallMeaning -> SpellWord flow.
type StudySession struct {
	Batch          []Word
	Phase          StudyPhase
	Index          int
	WordErased     bool   // In PhaseRecallMeaning: true once the English word is hidden
	MeaningInput   []rune // Chinese text typed in PhaseRecallMeaning
	RecallMistakes map[string]int

	Typed      []rune // English chars typed in PhaseSpellWord
	WordErrors int
	TotalKeys  int
	GoodKeys   int
	Combo      int
	MaxCombo   int
	StartTime  time.Time
	WordStart  time.Time
	Results    []CompletedWord
	Finished   bool
}

// NewStudySession creates a new 3-phase study session for a batch of words (e.g. 5 words per round).
func NewStudySession(words []Word, now time.Time) *StudySession {
	return &StudySession{
		Batch:          words,
		Phase:          PhaseLearn,
		RecallMistakes: make(map[string]int),
		StartTime:      now,
		WordStart:      now,
		Finished:       len(words) == 0,
	}
}

// CurrentWord returns the active word.
func (s *StudySession) CurrentWord() Word {
	if s.Finished || s.Index >= len(s.Batch) {
		return Word{}
	}
	return s.Batch[s.Index]
}

// NextLearnCard advances in PhaseLearn; transitions to PhaseRecallMeaning after the last card.
func (s *StudySession) NextLearnCard(now time.Time) {
	if s.Finished || s.Phase != PhaseLearn {
		return
	}
	s.Index++
	if s.Index >= len(s.Batch) {
		s.Phase = PhaseRecallMeaning
		s.Index = 0
		s.WordErased = false
		s.MeaningInput = nil
		s.WordStart = now
	}
}

// EraseCurrentWord hides the English word in PhaseRecallMeaning so the user recalls its Chinese meaning.
func (s *StudySession) EraseCurrentWord() {
	if s.Phase == PhaseRecallMeaning {
		s.WordErased = true
	}
}

// SubmitMeaning checks the user's Chinese answer in PhaseRecallMeaning.
// Returns (correct, advancedToNextPhase).
func (s *StudySession) SubmitMeaning(now time.Time) (bool, bool) {
	if s.Finished || s.Phase != PhaseRecallMeaning {
		return false, false
	}
	w := s.CurrentWord()
	ok := w.MatchMeaning(string(s.MeaningInput))
	if !ok {
		s.RecallMistakes[w.ID]++
		s.Combo = 0
		s.MeaningInput = nil
		return false, false
	}
	s.Combo++
	if s.Combo > s.MaxCombo {
		s.MaxCombo = s.Combo
	}
	return true, s.advanceRecall(now)
}

// SkipMeaning marks a recall mistake and moves on in PhaseRecallMeaning.
func (s *StudySession) SkipMeaning(now time.Time) bool {
	if s.Finished || s.Phase != PhaseRecallMeaning {
		return false
	}
	w := s.CurrentWord()
	s.RecallMistakes[w.ID] += 2
	s.Combo = 0
	return s.advanceRecall(now)
}

func (s *StudySession) advanceRecall(now time.Time) bool {
	s.Index++
	s.WordErased = false
	s.MeaningInput = nil
	if s.Index >= len(s.Batch) {
		s.Phase = PhaseSpellWord
		s.Index = 0
		s.Typed = nil
		s.WordErrors = 0
		s.WordStart = now
		return true
	}
	return false
}

// HandleSpellRune processes a single character in PhaseSpellWord (only Chinese meaning shown).
func (s *StudySession) HandleSpellRune(r rune, now time.Time) (bool, *CompletedWord) {
	if s.Finished || s.Phase != PhaseSpellWord {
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

	if len(s.Typed) == len(target) {
		w := s.CurrentWord()
		totalErrs := s.WordErrors + s.RecallMistakes[w.ID]
		elapsed := now.Sub(s.WordStart)
		rating := AutoGrade(totalErrs, elapsed, len(target))
		res := CompletedWord{
			Word:     w,
			Rating:   rating,
			Mistakes: totalErrs,
			Elapsed:  elapsed,
		}
		s.Results = append(s.Results, res)
		s.advanceSpell(now)
		return true, &res
	}
	return false, nil
}

// SkipSpell marks the word as Again and advances in PhaseSpellWord.
func (s *StudySession) SkipSpell(now time.Time) CompletedWord {
	w := s.CurrentWord()
	res := CompletedWord{
		Word:     w,
		Rating:   Again,
		Mistakes: s.WordErrors + s.RecallMistakes[w.ID] + 2,
		Elapsed:  now.Sub(s.WordStart),
	}
	s.Combo = 0
	s.Results = append(s.Results, res)
	s.advanceSpell(now)
	return res
}

func (s *StudySession) advanceSpell(now time.Time) {
	s.Index++
	s.Typed = nil
	s.WordErrors = 0
	s.WordStart = now
	if s.Index >= len(s.Batch) {
		s.Finished = true
	}
}

// Accuracy returns keystroke accuracy percentage [0, 100].
func (s *StudySession) Accuracy() float64 {
	if s.TotalKeys == 0 {
		return 100.0
	}
	return float64(s.GoodKeys) / float64(s.TotalKeys) * 100.0
}

// MatchGame implements the 5-pair English-Chinese matching mini-game (词义连连看).
type MatchGame struct {
	Left     []Word
	Right    []Word // Shuffled order
	Matched  map[string]bool
	SelLeft  int // -1 if none
	Mistakes int
	Start    time.Time
	Finished bool
}

// NewMatchGame creates a matching board of up to 5 words.
func NewMatchGame(words []Word, seed int64, now time.Time) *MatchGame {
	n := len(words)
	if n > 5 {
		n = 5
	}
	left := make([]Word, n)
	right := make([]Word, n)
	copy(left, words[:n])
	copy(right, words[:n])
	rng := rand.New(rand.NewSource(seed))
	rng.Shuffle(len(right), func(i, j int) { right[i], right[j] = right[j], right[i] })

	return &MatchGame{
		Left:     left,
		Right:    right,
		Matched:  make(map[string]bool),
		SelLeft:  -1,
		Start:    now,
		Finished: n == 0,
	}
}

// SelectLeft picks a left-column word index (0..len-1).
func (g *MatchGame) SelectLeft(idx int) {
	if idx < 0 || idx >= len(g.Left) || g.Matched[g.Left[idx].ID] {
		return
	}
	g.SelLeft = idx
}

// TryMatchRight attempts to match the currently selected left word with right-column index.
func (g *MatchGame) TryMatchRight(rightIdx int) bool {
	if g.SelLeft < 0 || rightIdx < 0 || rightIdx >= len(g.Right) {
		return false
	}
	lw := g.Left[g.SelLeft]
	rw := g.Right[rightIdx]
	if g.Matched[rw.ID] {
		return false
	}
	if lw.ID == rw.ID {
		g.Matched[lw.ID] = true
		g.SelLeft = -1
		if len(g.Matched) == len(g.Left) {
			g.Finished = true
		}
		return true
	}
	g.Mistakes++
	g.SelLeft = -1
	return false
}

// RushSession implements the 3-minute ranked speed challenge (3 分钟冲榜).
type RushSession struct {
	Pool      []Word
	Index     int
	Typed     []rune
	Score     int
	Combo     int
	MaxCombo  int
	TotalKeys int
	GoodKeys  int
	Duration  time.Duration
	Start     time.Time
	Finished  bool
}

// NewRushSession starts a 3-minute speed challenge over a shuffled pool.
func NewRushSession(pool []Word, duration time.Duration, seed int64, now time.Time) *RushSession {
	shuffled := make([]Word, len(pool))
	copy(shuffled, pool)
	rng := rand.New(rand.NewSource(seed))
	rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
	return &RushSession{
		Pool:     shuffled,
		Duration: duration,
		Start:    now,
		Finished: len(shuffled) == 0,
	}
}

// Remaining returns time left in the challenge.
func (r *RushSession) Remaining(now time.Time) time.Duration {
	rem := r.Duration - now.Sub(r.Start)
	if rem <= 0 {
		r.Finished = true
		return 0
	}
	return rem
}

// CurrentWord returns the current target word (loops shuffled pool if exhausted).
func (r *RushSession) CurrentWord() Word {
	if len(r.Pool) == 0 {
		return Word{}
	}
	return r.Pool[r.Index%len(r.Pool)]
}

// HandleRune processes a typed letter in the 3-minute challenge. Returns (wordSolved, wrongKey).
func (r *RushSession) HandleRune(ch rune, now time.Time) (bool, bool) {
	if r.Remaining(now) <= 0 || r.Finished {
		return false, false
	}
	target := []rune(r.CurrentWord().Text)
	r.TotalKeys++
	expected := target[len(r.Typed)]
	if unicode.ToLower(ch) == unicode.ToLower(expected) {
		r.GoodKeys++
		r.Combo++
		if r.Combo > r.MaxCombo {
			r.MaxCombo = r.Combo
		}
		r.Typed = append(r.Typed, expected)
		if len(r.Typed) == len(target) {
			r.Score++
			r.Index++
			r.Typed = nil
			return true, false
		}
		return false, false
	}
	r.Combo = 0
	return false, true
}

// Skip skips the current rush word without scoring.
func (r *RushSession) Skip() {
	r.Combo = 0
	r.Index++
	r.Typed = nil
}

// Accuracy returns keystroke accuracy percentage.
func (r *RushSession) Accuracy() float64 {
	if r.TotalKeys == 0 {
		return 100.0
	}
	return float64(r.GoodKeys) / float64(r.TotalKeys) * 100.0
}
