package core

import (
	"testing"
	"time"
)

func TestScheduleFirstReview(t *testing.T) {
	now := time.Date(2026, 11, 27, 17, 0, 0, 0, time.UTC)

	againState := Schedule(CardState{WordID: "oscillator"}, Again, now)
	if againState.Lapses != 1 || againState.Reps != 1 {
		t.Fatalf("expected 1 lapse and 1 rep, got lapses=%d reps=%d", againState.Lapses, againState.Reps)
	}
	if againState.Due.Sub(now) != 5*time.Minute {
		t.Fatalf("expected Again due in 5m, got %v", againState.Due.Sub(now))
	}

	goodState := Schedule(CardState{WordID: "oscillator"}, Good, now)
	easyState := Schedule(CardState{WordID: "oscillator"}, Easy, now)
	if !easyState.Due.After(goodState.Due) {
		t.Fatalf("expected Easy due (%v) after Good due (%v)", easyState.Due, goodState.Due)
	}
}

func TestAutoGrade(t *testing.T) {
	if got := AutoGrade(0, 1500*time.Millisecond, 5); got != Easy {
		t.Fatalf("expected Easy for fast clean typing, got %v", got)
	}
	if got := AutoGrade(1, 3000*time.Millisecond, 5); got != Good {
		t.Fatalf("expected Good for 1 mistake within budget, got %v", got)
	}
	if got := AutoGrade(3, 2000*time.Millisecond, 5); got != Again {
		t.Fatalf("expected Again for 3+ mistakes, got %v", got)
	}
}

func TestSessionTypingStateMachine(t *testing.T) {
	now := time.Date(2026, 11, 27, 17, 0, 0, 0, time.UTC)
	words := []Word{
		{ID: "1", Text: "gpio", Meaning: "通用输入输出"},
		{ID: "2", Text: "uart", Meaning: "串口"},
	}
	sess := NewSession(words, now)

	// Type wrong key 'x'
	done, _ := sess.HandleRune('x', now.Add(100*time.Millisecond))
	if done || sess.WordErrors != 1 || sess.Combo != 0 {
		t.Fatalf("expected error tracked and combo reset, errors=%d combo=%d", sess.WordErrors, sess.Combo)
	}

	// Type "gpio"
	for i, ch := range "gpio" {
		ts := now.Add(time.Duration(200+i*100) * time.Millisecond)
		done, res := sess.HandleRune(ch, ts)
		if i < 3 && done {
			t.Fatalf("word completed too early at index %d", i)
		}
		if i == 3 {
			if !done || res == nil {
				t.Fatalf("expected word completion on last char")
			}
			if res.Word.ID != "1" {
				t.Fatalf("expected word ID 1, got %s", res.Word.ID)
			}
		}
	}

	if sess.Index != 1 || sess.CurrentWord().ID != "2" {
		t.Fatalf("expected session to advance to word 2, got index=%d", sess.Index)
	}
	if sess.MaxCombo != 4 {
		t.Fatalf("expected MaxCombo=4, got %d", sess.MaxCombo)
	}
}
