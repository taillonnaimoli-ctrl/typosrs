package core

import (
	"math"
	"strings"
	"time"
)

// Rating represents the user's recall quality for a word (1=Again .. 4=Easy).
type Rating int

const (
	Again Rating = 1
	Hard  Rating = 2
	Good  Rating = 3
	Easy  Rating = 4
)

func (r Rating) String() string {
	switch r {
	case Again:
		return "Again"
	case Hard:
		return "Hard"
	case Good:
		return "Good"
	case Easy:
		return "Easy"
	default:
		return "Unknown"
	}
}

// Word represents a single vocabulary entry.
type Word struct {
	ID       string   `json:"id"`
	Text     string   `json:"text"`
	Phonetic string   `json:"phonetic"`
	Meaning  string   `json:"meaning"`
	Keywords []string `json:"keywords,omitempty"` // Chinese keywords accepted in recall-meaning test
	Example  string   `json:"example"`
}

// MatchMeaning checks whether user's Chinese input matches any accepted keyword or meaning substring.
func (w Word) MatchMeaning(input string) bool {
	trimmed := strings.TrimSpace(input)
	if len([]rune(trimmed)) < 1 {
		return false
	}
	for _, kw := range w.Keywords {
		if kw != "" && (strings.Contains(trimmed, kw) || strings.Contains(kw, trimmed)) && len([]rune(trimmed)) >= 2 {
			return true
		}
	}
	// Fallback: accept 2+ rune Chinese substring of Meaning
	if len([]rune(trimmed)) >= 2 && strings.Contains(w.Meaning, trimmed) {
		return true
	}
	return false
}

// CardState holds FSRS memory parameters for a single vocabulary card.
type CardState struct {
	WordID     string    `json:"word_id"`
	Stability  float64   `json:"stability"`  // Days until retrievability drops to 90%
	Difficulty float64   `json:"difficulty"` // [1.0, 10.0]
	Due        time.Time `json:"due"`
	LastReview time.Time `json:"last_review"`
	Reps       int       `json:"reps"`
	Lapses     int       `json:"lapses"`
}

// IsWeak reports whether a card belongs in the "错词急救本" (weak words hub).
func (c CardState) IsWeak() bool {
	return c.Lapses > 0 || (c.Reps > 0 && c.Difficulty >= 6.5)
}

// Retrievability computes the live FSRS memory retention probability in [0, 1] at time now.
func Retrievability(c CardState, now time.Time) float64 {
	if c.Reps == 0 || c.Stability <= 0 {
		return 0
	}
	elapsedDays := math.Max(0, now.Sub(c.LastReview).Hours()/24.0)
	return clamp(forgettingCurve(elapsedDays, c.Stability), 0.0, 1.0)
}

// ScaffoldingLevel maps FSRS stability to a progressive hint level (Desirable Difficulty):
// 1 = First encounter (first & last letter hints)
// 2 = Familiar (first letter hint only)
// 3 = Mastered (pure blind recall, zero letter hints)
func ScaffoldingLevel(c CardState) int {
	if c.Reps == 0 || c.Stability < 2.0 {
		return 1
	}
	if c.Stability < 8.0 {
		return 2
	}
	return 3
}

// Forecast7Days predicts how many reviewed cards become due on each of the next 7 days.
// Index 0 = today (including overdue), 1 = tomorrow, ..., 6 = +6 days.
func Forecast7Days(cards map[string]CardState, now time.Time) [7]int {
	var buckets [7]int
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	for _, c := range cards {
		if c.Reps == 0 {
			continue
		}
		dayDiff := int(math.Floor(c.Due.Sub(todayStart).Hours() / 24.0))
		if dayDiff <= 0 {
			buckets[0]++
		} else if dayDiff < 7 {
			buckets[dayDiff]++
		}
	}
	return buckets
}

// Default FSRS-4.5 parameters (17 weights) and target retention.
var defaultWeights = [17]float64{
	0.4, 0.6, 2.4, 5.8, 4.93, 0.94, 0.86, 0.01,
	1.49, 0.14, 0.94, 2.18, 0.05, 0.34, 1.26, 0.29, 2.61,
}

const (
	desiredRetention = 0.90
	fsrsFactor       = 19.0 / 81.0
	fsrsDecay        = -0.5
)

// Schedule updates a CardState given a review Rating at time now.
func Schedule(prev CardState, rating Rating, now time.Time) CardState {
	next := prev
	next.LastReview = now
	next.Reps++

	if prev.Reps == 0 {
		next.Stability = initStability(rating)
		next.Difficulty = initDifficulty(rating)
		if rating == Again {
			next.Lapses++
			next.Due = now.Add(5 * time.Minute)
			return next
		}
		intervalDays := nextInterval(next.Stability)
		next.Due = now.Add(time.Duration(intervalDays*24) * time.Hour)
		return next
	}

	elapsedDays := math.Max(0, now.Sub(prev.LastReview).Hours()/24.0)
	retrievability := forgettingCurve(elapsedDays, prev.Stability)
	next.Difficulty = nextDifficulty(prev.Difficulty, rating)

	if rating == Again {
		next.Lapses++
		next.Stability = nextForgetStability(prev.Difficulty, prev.Stability, retrievability)
		next.Due = now.Add(5 * time.Minute)
		return next
	}

	next.Stability = nextRecallStability(next.Difficulty, prev.Stability, retrievability, rating)
	intervalDays := nextInterval(next.Stability)
	next.Due = now.Add(time.Duration(intervalDays*24) * time.Hour)
	return next
}

// AutoGrade converts typing performance into an FSRS Rating.
func AutoGrade(mistakes int, elapsed time.Duration, wordLen int) Rating {
	if wordLen <= 0 {
		wordLen = 1
	}
	if mistakes >= 3 {
		return Again
	}
	fluentBudget := time.Duration(wordLen)*250*time.Millisecond + 1200*time.Millisecond
	if mistakes == 0 && elapsed <= fluentBudget {
		return Easy
	}
	if mistakes <= 1 && elapsed <= fluentBudget*2 {
		return Good
	}
	return Hard
}

func initStability(r Rating) float64 {
	idx := int(r) - 1
	if idx < 0 {
		idx = 0
	}
	if idx > 3 {
		idx = 3
	}
	return math.Max(0.1, defaultWeights[idx])
}

func initDifficulty(r Rating) float64 {
	d := defaultWeights[4] - float64(r-3)*defaultWeights[5]
	return clamp(d, 1.0, 10.0)
}

func nextDifficulty(d float64, r Rating) float64 {
	nextD := d - defaultWeights[6]*float64(r-3)
	reverted := defaultWeights[7]*initDifficulty(Easy) + (1.0-defaultWeights[7])*nextD
	return clamp(reverted, 1.0, 10.0)
}

func forgettingCurve(elapsedDays, stability float64) float64 {
	if stability <= 0 {
		return 0
	}
	return math.Pow(1.0+fsrsFactor*elapsedDays/stability, fsrsDecay)
}

func nextRecallStability(d, s, r float64, rating Rating) float64 {
	hardPenalty := 1.0
	if rating == Hard {
		hardPenalty = defaultWeights[15]
	}
	easyBonus := 1.0
	if rating == Easy {
		easyBonus = defaultWeights[16]
	}
	growth := math.Exp(defaultWeights[8]) *
		(11.0 - d) *
		math.Pow(s, -defaultWeights[9]) *
		(math.Exp((1.0-r)*defaultWeights[10]) - 1.0) *
		hardPenalty *
		easyBonus
	return math.Max(0.1, s*(1.0+growth))
}

func nextForgetStability(d, s, r float64) float64 {
	newS := defaultWeights[11] *
		math.Pow(d, -defaultWeights[12]) *
		(math.Pow(s+1.0, defaultWeights[13]) - 1.0) *
		math.Exp((1.0-r)*defaultWeights[14])
	return math.Max(0.1, math.Min(s, newS))
}

func nextInterval(stability float64) float64 {
	interval := (stability / fsrsFactor) * (math.Pow(desiredRetention, 1.0/fsrsDecay) - 1.0)
	return math.Max(1.0, math.Round(interval))
}

func clamp(v, minVal, maxVal float64) float64 {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}
