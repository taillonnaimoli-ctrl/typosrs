package ui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/taillonnaimoli-ctrl/typosrs/internal/audio"
	"github.com/taillonnaimoli-ctrl/typosrs/internal/core"
	"github.com/taillonnaimoli-ctrl/typosrs/internal/storage"
)

type screenState int

const (
	screenMenu screenState = iota
	screenStudy
	screenWeakHub
	screenMatch
	screenRush
	screenLeaderboard
	screenDashboard
	screenStudySummary
)

type tickMsg time.Time

func rushTickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7DD3FC"))
	accentStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C084FC"))
	dimStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#64748B"))
	greenStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#4ADE80"))
	redStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	cursorStyle  = lipgloss.NewStyle().Underline(true).Bold(true).Foreground(lipgloss.Color("#F8FAFC"))
	comboStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FBBF24"))
	meaningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#E2E8F0"))
	boxStyle     = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#334155")).Padding(1, 3)
)

var menuItems = []string{
	"1. 开始学习（先记后考：记忆 → 抹词写义 → 看义拼词）",
	"2. 错词急救本 & 复习汇总",
	"3. 词义连连看（5 组极速消消乐）",
	"4. 3 分钟冲榜挑战 & 双排行榜",
	"5. 记忆曲线 & 战报仪表盘",
}

// Model implements tea.Model (Elm / MVU state machine).
type Model struct {
	screen      screenState
	store       *storage.Store
	deckIdx     int
	menuIdx     int
	study       *core.StudySession
	matchGame   *core.MatchGame
	rush        *core.RushSession
	rushSaved   bool
	lastFlash   bool
	feedbackMsg string
	autoSpeak   bool
}

// NewModel creates the root TUI model.
func NewModel(store *storage.Store, initialDeck string) Model {
	deckIdx := 0
	for i, d := range storage.BuiltinDecks {
		if d.ID == initialDeck {
			deckIdx = i
			break
		}
	}
	return Model{
		screen:    screenMenu,
		store:     store,
		deckIdx:   deckIdx,
		autoSpeak: true,
	}
}

func (m Model) currentDeck() storage.DeckMeta {
	return storage.BuiltinDecks[m.deckIdx]
}

func (m *Model) startStudy(words []core.Word) {
	now := time.Now()
	if len(words) > 5 {
		words = words[:5]
	}
	m.study = core.NewStudySession(words, now)
	m.screen = screenStudy
	m.feedbackMsg = ""
	m.lastFlash = false
	if !m.study.Finished && m.autoSpeak {
		audio.Speak(m.study.CurrentWord().Text)
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		if m.screen == screenRush && m.rush != nil && !m.rush.Finished {
			if m.rush.Remaining(time.Time(msg)) <= 0 {
				m.finishRush()
				return m, nil
			}
			return m, rushTickCmd()
		}
		return m, nil

	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			_ = m.store.Save()
			return m, tea.Quit
		}
		switch m.screen {
		case screenMenu:
			return m.updateMenu(msg)
		case screenStudy:
			return m.updateStudy(msg)
		case screenWeakHub:
			return m.updateWeakHub(msg)
		case screenMatch:
			return m.updateMatch(msg)
		case screenRush:
			return m.updateRush(msg)
		case screenLeaderboard, screenDashboard, screenStudySummary:
			if msg.String() == "q" || msg.String() == "esc" || msg.String() == "enter" {
				m.screen = screenMenu
			}
			return m, nil
		}
	}
	return m, nil
}

func (m Model) updateMenu(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "q", "esc":
		return m, tea.Quit
	case "left", "h":
		m.deckIdx = (m.deckIdx - 1 + len(storage.BuiltinDecks)) % len(storage.BuiltinDecks)
	case "right", "l":
		m.deckIdx = (m.deckIdx + 1) % len(storage.BuiltinDecks)
	case "up", "k":
		if m.menuIdx > 0 {
			m.menuIdx--
		}
	case "down", "j":
		if m.menuIdx < len(menuItems)-1 {
			m.menuIdx++
		}
	case "1":
		m.menuIdx = 0
		return m.launchMenuSelection()
	case "2":
		m.menuIdx = 1
		return m.launchMenuSelection()
	case "3":
		m.menuIdx = 2
		return m.launchMenuSelection()
	case "4":
		m.menuIdx = 3
		return m.launchMenuSelection()
	case "5":
		m.menuIdx = 4
		return m.launchMenuSelection()
	case "enter", " ":
		return m.launchMenuSelection()
	}
	return m, nil
}

func (m Model) launchMenuSelection() (tea.Model, tea.Cmd) {
	words, _, err := storage.LoadDeck(m.currentDeck().ID)
	if err != nil {
		m.feedbackMsg = fmt.Sprintf("加载词库失败: %v", err)
		return m, nil
	}
	now := time.Now()
	switch m.menuIdx {
	case 0: // Learn -> Recall -> Spell
		queue := m.store.BuildQueue(words, now, 5)
		if len(queue) == 0 {
			queue = words
		}
		m.startStudy(queue)
	case 1: // Weak words hub
		m.screen = screenWeakHub
	case 2: // Match game
		m.matchGame = core.NewMatchGame(words, now.UnixNano(), now)
		m.feedbackMsg = "按数字 1-5 选左侧英文，再按字母 a-e 配对右侧中文"
		m.screen = screenMatch
	case 3: // 3-min rush + leaderboard
		m.rush = core.NewRushSession(words, 3*time.Minute, now.UnixNano(), now)
		m.rushSaved = false
		m.feedbackMsg = ""
		m.screen = screenRush
		return m, rushTickCmd()
	case 4: // Dashboard
		m.screen = screenDashboard
	}
	return m, nil
}

func (m Model) updateStudy(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	now := time.Now()
	if k.Type == tea.KeyEsc {
		_ = m.store.Save()
		m.screen = screenMenu
		return m, nil
	}
	if k.Type == tea.KeyTab {
		audio.Speak(m.study.CurrentWord().Text)
		return m, nil
	}

	switch m.study.Phase {
	case core.PhaseLearn:
		if k.Type == tea.KeyEnter || k.String() == " " {
			m.study.NextLearnCard(now)
			m.feedbackMsg = ""
			if m.autoSpeak && !m.study.Finished {
				audio.Speak(m.study.CurrentWord().Text)
			}
		}

	case core.PhaseRecallMeaning:
		if !m.study.WordErased {
			if k.String() == " " || k.Type == tea.KeyEnter {
				m.study.EraseCurrentWord()
				m.feedbackMsg = "单词已抹去！请输入对应的中文意思后按 Enter"
			}
			return m, nil
		}
		switch k.Type {
		case tea.KeyEnter:
			ok, nextPhase := m.study.SubmitMeaning(now)
			if ok {
				m.feedbackMsg = "✓ 回答正确！"
				if nextPhase {
					m.feedbackMsg = "进入阶段 3：现在只给中文意思，请盲拼英文单词！"
				}
			} else {
				m.feedbackMsg = "✗ 未匹配到核心释义，再试一次（或按 Ctrl+N 跳过）"
			}
		case tea.KeyBackspace:
			if len(m.study.MeaningInput) > 0 {
				m.study.MeaningInput = m.study.MeaningInput[:len(m.study.MeaningInput)-1]
			}
		case tea.KeyCtrlN:
			w := m.study.CurrentWord()
			m.study.SkipMeaning(now)
			m.feedbackMsg = fmt.Sprintf("参考释义: %s -> %s", w.Text, w.Meaning)
		case tea.KeyRunes:
			m.study.MeaningInput = append(m.study.MeaningInput, k.Runes...)
		}

	case core.PhaseSpellWord:
		switch k.Type {
		case tea.KeyBackspace:
			if len(m.study.Typed) > 0 {
				m.study.Typed = m.study.Typed[:len(m.study.Typed)-1]
			}
			m.lastFlash = false
		case tea.KeyCtrlN:
			res := m.study.SkipSpell(now)
			m.store.RecordReview(res.Word.ID, res.Rating, now)
			m.feedbackMsg = fmt.Sprintf("已跳过 %s（加入错词本）", res.Word.Text)
			if m.study.Finished {
				_ = m.store.Save()
				m.screen = screenStudySummary
			}
		case tea.KeyRunes:
			for _, r := range k.Runes {
				prevErr := m.study.WordErrors
				done, res := m.study.HandleSpellRune(r, now)
				m.lastFlash = m.study.WordErrors > prevErr && !done
				if done && res != nil {
					m.store.RecordReview(res.Word.ID, res.Rating, now)
					m.feedbackMsg = fmt.Sprintf("✓ %s · FSRS 评级: %s", res.Word.Text, res.Rating)
					if m.autoSpeak {
						audio.Speak(res.Word.Text)
					}
					if m.study.Finished {
						_ = m.store.Save()
						m.screen = screenStudySummary
					}
				}
			}
		}
	}
	return m, nil
}

func (m Model) updateWeakHub(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "q", "esc":
		m.screen = screenMenu
	case "enter", " ":
		weak := m.store.WeakWords(storage.LoadAllWords())
		if len(weak) > 0 {
			m.startStudy(weak)
		}
	}
	return m, nil
}

func (m Model) updateMatch(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	s := k.String()
	if s == "q" || s == "esc" {
		m.screen = screenMenu
		return m, nil
	}
	if m.matchGame.Finished {
		if s == "enter" || s == "r" {
			words, _, _ := storage.LoadDeck(m.currentDeck().ID)
			now := time.Now()
			m.matchGame = core.NewMatchGame(words, now.UnixNano(), now)
			m.feedbackMsg = "新一局开始！"
		}
		return m, nil
	}
	switch s {
	case "1", "2", "3", "4", "5":
		idx := int(s[0] - '1')
		m.matchGame.SelectLeft(idx)
	case "a", "b", "c", "d", "e":
		idx := int(s[0] - 'a')
		if m.matchGame.TryMatchRight(idx) {
			m.feedbackMsg = "✓ 配对成功！"
		} else {
			m.feedbackMsg = "✗ 配对不匹配，再试一次"
		}
	}
	return m, nil
}

func (m *Model) finishRush() {
	if m.rush == nil || m.rushSaved {
		return
	}
	m.rush.Finished = true
	m.rushSaved = true
	if m.rush.Score > 0 {
		m.store.AddRushScore(storage.RushRecord{
			Player:   m.store.Data.Player,
			Score:    m.rush.Score,
			Accuracy: m.rush.Accuracy(),
			Deck:     m.currentDeck().ID,
			At:       time.Now(),
		})
		_ = m.store.Save()
	}
	m.screen = screenLeaderboard
}

func (m Model) updateRush(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	now := time.Now()
	if k.Type == tea.KeyEsc {
		m.finishRush()
		return m, nil
	}
	if k.String() == "tab" {
		m.screen = screenLeaderboard
		return m, nil
	}
	if m.rush.Remaining(now) <= 0 {
		m.finishRush()
		return m, nil
	}
	switch k.Type {
	case tea.KeyBackspace:
		if len(m.rush.Typed) > 0 {
			m.rush.Typed = m.rush.Typed[:len(m.rush.Typed)-1]
		}
		m.lastFlash = false
	case tea.KeyCtrlN:
		m.rush.Skip()
		m.feedbackMsg = "已跳过，继续下一题！"
	case tea.KeyRunes:
		for _, r := range k.Runes {
			solved, wrong := m.rush.HandleRune(r, now)
			m.lastFlash = wrong
			if solved {
				m.feedbackMsg = fmt.Sprintf("✓ +1 分！当前 %d 题", m.rush.Score)
			}
		}
	}
	return m, nil
}
