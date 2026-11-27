package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"time"

	"github.com/taillonnaimoli-ctrl/typosrs/internal/audio"
	"github.com/taillonnaimoli-ctrl/typosrs/internal/core"
	"github.com/taillonnaimoli-ctrl/typosrs/internal/storage"
)

//go:embed static/*
var staticFiles embed.FS

// Server serves the desktop GUI and JSON API backed by internal/core + internal/storage.
type Server struct {
	store *storage.Store
}

// NewServer creates a desktop web server instance.
func NewServer(store *storage.Store) *Server {
	return &Server{store: store}
}

// Start launches the local HTTP server and opens the GUI window.
func (s *Server) Start(addr string, openBrowser bool) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/bootstrap", s.handleBootstrap)
	mux.HandleFunc("/api/deck", s.handleDeck)
	mux.HandleFunc("/api/review", s.handleReview)
	mux.HandleFunc("/api/rush", s.handleRush)
	mux.HandleFunc("/api/speak", s.handleSpeak)

	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		return err
	}
	mux.Handle("/", http.FileServer(http.FS(sub)))

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		// Fallback to any available local port
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
	}

	url := fmt.Sprintf("http://%s", ln.Addr().String())
	fmt.Printf("typosrs desktop UI running at %s (press Ctrl+C to quit)\n", url)

	if openBrowser {
		go openAppWindow(url)
	}
	return http.Serve(ln, mux)
}

func openAppWindow(url string) {
	time.Sleep(250 * time.Millisecond)
	switch runtime.GOOS {
	case "darwin":
		_ = exec.Command("open", url).Run()
	case "linux":
		_ = exec.Command("xdg-open", url).Run()
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Server) handleBootstrap(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	allWords := storage.LoadAllWords()
	weak := s.store.WeakWords(allWords)
	fc := core.Forecast7Days(s.store.Data.Cards, now)

	type weakItem struct {
		Word       core.Word `json:"word"`
		Lapses     int       `json:"lapses"`
		Difficulty float64   `json:"difficulty"`
	}
	weakList := make([]weakItem, 0, len(weak))
	for _, wd := range weak {
		st := s.store.Data.Cards[wd.ID]
		weakList = append(weakList, weakItem{
			Word:       wd,
			Lapses:     st.Lapses,
			Difficulty: st.Difficulty,
		})
	}

	type deckInfo struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	decks := make([]deckInfo, 0, len(storage.BuiltinDecks))
	for _, d := range storage.BuiltinDecks {
		decks = append(decks, deckInfo{ID: d.ID, Title: d.Title})
	}

	// Build 14-day heatmap array
	type heatCell struct {
		Date  string `json:"date"`
		Count int    `json:"count"`
	}
	heatmap := make([]heatCell, 0, 14)
	for i := 13; i >= 0; i-- {
		day := now.AddDate(0, 0, -i).Format("2006-01-02")
		heatmap = append(heatmap, heatCell{Date: day, Count: s.store.Data.DailyHits[day]})
	}

	writeJSON(w, map[string]any{
		"player":        s.store.Data.Player,
		"decks":         decks,
		"memorized":     s.store.MemorizedCount(),
		"weak_words":    weakList,
		"forecast_7d":   fc,
		"heatmap_14d":   heatmap,
		"rush_board":    s.store.TopRushScores(10),
		"mastery_board": s.store.TopMastery(10),
	})
}

func (s *Server) handleDeck(w http.ResponseWriter, r *http.Request) {
	deckID := r.URL.Query().Get("id")
	if deckID == "" {
		deckID = "daily"
	}
	words, meta, err := storage.LoadDeck(deckID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	queue := s.store.BuildQueue(words, time.Now(), 5)
	if len(queue) == 0 {
		queue = words
		if len(queue) > 5 {
			queue = queue[:5]
		}
	}
	writeJSON(w, map[string]any{
		"meta":  meta,
		"words": words,
		"queue": queue,
	})
}

func (s *Server) handleReview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		WordID    string `json:"word_id"`
		Mistakes  int    `json:"mistakes"`
		ElapsedMs int64  `json:"elapsed_ms"`
		WordLen   int    `json:"word_len"`
		Skipped   bool   `json:"skipped"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	now := time.Now()
	rating := core.Again
	if !req.Skipped {
		rating = core.AutoGrade(req.Mistakes, time.Duration(req.ElapsedMs)*time.Millisecond, req.WordLen)
	}
	s.store.RecordReview(req.WordID, rating, now)
	_ = s.store.Save()

	st := s.store.Data.Cards[req.WordID]
	writeJSON(w, map[string]any{
		"rating":    rating.String(),
		"next_due":  st.Due.Format("2006-01-02 15:04"),
		"memorized": s.store.MemorizedCount(),
	})
}

func (s *Server) handleRush(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Score    int     `json:"score"`
		Accuracy float64 `json:"accuracy"`
		Deck     string  `json:"deck"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if req.Score > 0 {
		s.store.AddRushScore(storage.RushRecord{
			Player:   s.store.Data.Player,
			Score:    req.Score,
			Accuracy: req.Accuracy,
			Deck:     req.Deck,
			At:       time.Now(),
		})
		_ = s.store.Save()
	}
	writeJSON(w, map[string]any{
		"rush_board":    s.store.TopRushScores(10),
		"mastery_board": s.store.TopMastery(10),
	})
}

func (s *Server) handleSpeak(w http.ResponseWriter, r *http.Request) {
	word := r.URL.Query().Get("word")
	audio.Speak(word)
	writeJSON(w, map[string]string{"status": "ok"})
}
