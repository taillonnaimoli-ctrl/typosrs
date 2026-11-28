package core

import (
	"testing"
	"time"
)

func TestScheduleAndForecast(t *testing.T) {
	now := time.Date(2026, 11, 27, 17, 0, 0, 0, time.UTC)

	againState := Schedule(CardState{WordID: "adapt"}, Again, now)
	if !againState.IsWeak() {
		t.Fatalf("expected lapsed card to be flagged as weak")
	}

	goodState := Schedule(CardState{WordID: "concise"}, Good, now)
	easyState := Schedule(CardState{WordID: "genuine"}, Easy, now)
	if !easyState.Due.After(goodState.Due) {
		t.Fatalf("expected Easy due (%v) after Good due (%v)", easyState.Due, goodState.Due)
	}

	cards := map[string]CardState{
		"adapt":   againState,
		"concise": goodState,
		"genuine": easyState,
	}
	fc := Forecast7Days(cards, now)
	if fc[0] < 1 {
		t.Fatalf("expected at least 1 card due today (lapsed), got %v", fc)
	}

	// Verify live retrievability decay & scaffolding progression
	rNow := Retrievability(goodState, now)
	rLater := Retrievability(goodState, now.Add(48*time.Hour))
	if rNow <= rLater || rLater <= 0 {
		t.Fatalf("expected retrievability to decay over time: now=%.3f later=%.3f", rNow, rLater)
	}
	if ScaffoldingLevel(CardState{}) != 1 {
		t.Fatalf("expected new card to start at scaffolding level 1")
	}
	if ScaffoldingLevel(CardState{Reps: 3, Stability: 12.0}) != 3 {
		t.Fatalf("expected high-stability card to reach scaffolding level 3")
	}
}

func TestMatchMeaning(t *testing.T) {
	w := Word{
		ID:       "abundant",
		Text:     "abundant",
		Meaning:  "adj. 丰富的；充裕的",
		Keywords: []string{"丰富", "充裕"},
		Synonyms: []string{"充足", "丰盛"},
	}
	if got := w.EvaluateMeaning("充裕"); got != MeaningExact {
		t.Fatalf("expected MeaningExact for 充裕, got %v", got)
	}
	if got := w.EvaluateMeaning("充足的"); got != MeaningNear {
		t.Fatalf("expected MeaningNear (Yellow) for synonym 充足的, got %v", got)
	}
	if got := w.EvaluateMeaning("苹果"); got != MeaningWrong {
		t.Fatalf("expected MeaningWrong for 苹果, got %v", got)
	}
}

func TestStudySessionThreePhases(t *testing.T) {
	now := time.Date(2026, 11, 27, 17, 0, 0, 0, time.UTC)
	words := []Word{
		{ID: "adapt", Text: "adapt", Meaning: "v. 适应", Keywords: []string{"适应"}},
	}
	s := NewStudySession(words, now)

	// Phase 1: Learn
	if s.Phase != PhaseLearn {
		t.Fatalf("expected PhaseLearn, got %v", s.Phase)
	}
	s.NextLearnCard(now.Add(2 * time.Second))

	// Phase 2: Erase word & recall meaning
	if s.Phase != PhaseRecallMeaning {
		t.Fatalf("expected PhaseRecallMeaning, got %v", s.Phase)
	}
	s.EraseCurrentWord()
	if !s.WordErased {
		t.Fatalf("expected WordErased=true")
	}
	s.MeaningInput = []rune("适应")
	ok, nextPhase := s.SubmitMeaning(now.Add(4 * time.Second))
	if !ok || !nextPhase || s.Phase != PhaseSpellWord {
		t.Fatalf("expected transition to PhaseSpellWord, ok=%v nextPhase=%v phase=%v", ok, nextPhase, s.Phase)
	}

	// Phase 3: Meaning -> Spell English word
	for i, ch := range "adapt" {
		done, res := s.HandleSpellRune(ch, now.Add(time.Duration(5+i)*time.Second))
		if i == 4 {
			if !done || res == nil || !s.Finished {
				t.Fatalf("expected study session finished on final char")
			}
		}
	}
}

func TestMatchGame(t *testing.T) {
	now := time.Now()
	words := []Word{
		{ID: "a", Text: "adapt", Meaning: "适应"},
		{ID: "b", Text: "concise", Meaning: "简洁"},
	}
	g := NewMatchGame(words, 42, now)
	for li, lw := range g.Left {
		g.SelectLeft(li)
		for ri, rw := range g.Right {
			if rw.ID == lw.ID {
				if !g.TryMatchRight(ri) {
					t.Fatalf("expected match for %s", lw.ID)
				}
				break
			}
		}
	}
	if !g.Finished {
		t.Fatalf("expected MatchGame finished after all pairs matched")
	}
}

func TestRushSession(t *testing.T) {
	now := time.Date(2026, 11, 27, 17, 0, 0, 0, time.UTC)
	words := []Word{{ID: "a", Text: "go", Meaning: "去"}}
	r := NewRushSession(words, 3*time.Minute, 1, now)
	r.HandleRune('g', now.Add(time.Second))
	solved, wrong := r.HandleRune('o', now.Add(2*time.Second))
	if !solved || wrong || r.Score != 1 {
		t.Fatalf("expected score=1, solved=%v wrong=%v score=%d", solved, wrong, r.Score)
	}
	if rem := r.Remaining(now.Add(4 * time.Minute)); rem != 0 || !r.Finished {
		t.Fatalf("expected rush finished after 3m, rem=%v finished=%v", rem, r.Finished)
	}
}
