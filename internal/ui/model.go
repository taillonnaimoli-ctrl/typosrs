package ui

import (
	"fmt"
	"strings"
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
	screenTyping
	screenSummary
)

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7DD3FC"))
	dimStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#64748B"))
	greenStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#4ADE80"))
	redStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F87171"))
	cursorStyle  = lipgloss.NewStyle().Underline(true).Bold(true).Foreground(lipgloss.Color("#F8FAFC"))
	comboStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FBBF24"))
	meaningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#E2E8F0"))
	boxStyle     = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#334155")).Padding(1, 3)
)

// Model implements tea.Model (Elm / MVU state machine).
type Model struct {
	screen    screenState
	store     *storage.Store
	menuIdx   int
	deckMeta  storage.DeckMeta
	session   *core.Session
	blindMode bool
	lastFlash bool // Briefly highlights wrong keystroke
	lastNote  string
	autoSpeak bool
}

// NewModel creates the root TUI model.
func NewModel(store *storage.Store, initialDeck string) Model {
	m := Model{
		screen:    screenMenu,
		store:     store,
		autoSpeak: true,
	}
	if initialDeck != "" {
		m.startDeck(initialDeck)
	}
	return m
}

func (m *Model) startDeck(deckID string) {
	words, meta, err := storage.LoadDeck(deckID)
	if err != nil {
		m.lastNote = fmt.Sprintf("加载词库失败: %v", err)
		return
	}
	now := time.Now()
	queue := m.store.BuildQueue(words, now, 15)
	m.deckMeta = meta
	m.session = core.NewSession(queue, now)
	m.screen = screenTyping
	m.lastFlash = false
	m.lastNote = ""
	if len(queue) == 0 {
		m.screen = screenSummary
		return
	}
	if m.autoSpeak {
		audio.Speak(m.session.CurrentWord().Text)
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	if keyMsg.Type == tea.KeyCtrlC {
		_ = m.store.Save()
		return m, tea.Quit
	}

	switch m.screen {
	case screenMenu:
		return m.updateMenu(keyMsg)
	case screenTyping:
		return m.updateTyping(keyMsg)
	case screenSummary:
		return m.updateSummary(keyMsg)
	}
	return m, nil
}

func (m Model) updateMenu(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "q", "esc":
		return m, tea.Quit
	case "up", "k":
		if m.menuIdx > 0 {
			m.menuIdx--
		}
	case "down", "j":
		if m.menuIdx < len(storage.BuiltinDecks)-1 {
			m.menuIdx++
		}
	case "enter", " ":
		m.startDeck(storage.BuiltinDecks[m.menuIdx].ID)
	}
	return m, nil
}

func (m Model) updateTyping(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	now := time.Now()
	switch k.Type {
	case tea.KeyEsc:
		_ = m.store.Save()
		m.screen = screenSummary
		return m, nil
	case tea.KeyTab:
		audio.Speak(m.session.CurrentWord().Text)
		return m, nil
	case tea.KeyCtrlB:
		m.blindMode = !m.blindMode
		return m, nil
	case tea.KeyCtrlN:
		res := m.session.SkipWord(now)
		m.store.RecordReview(res.Word.ID, res.Rating, now)
		m.lastNote = fmt.Sprintf("已跳过 %s -> FSRS: %s", res.Word.Text, res.Rating)
		m.lastFlash = false
		if m.session.Finished {
			_ = m.store.Save()
			m.screen = screenSummary
		} else if m.autoSpeak {
			audio.Speak(m.session.CurrentWord().Text)
		}
		return m, nil
	case tea.KeyBackspace:
		m.session.HandleBackspace()
		m.lastFlash = false
		return m, nil
	case tea.KeyRunes:
		for _, r := range k.Runes {
			prevErrors := m.session.WordErrors
			done, res := m.session.HandleRune(r, now)
			m.lastFlash = m.session.WordErrors > prevErrors && !done
			if done && res != nil {
				m.store.RecordReview(res.Word.ID, res.Rating, now)
				m.lastNote = fmt.Sprintf("✓ %s · FSRS 评级: %s (错 %d 次)", res.Word.Text, res.Rating, res.Mistakes)
				if m.session.Finished {
					_ = m.store.Save()
					m.screen = screenSummary
				} else if m.autoSpeak {
					audio.Speak(m.session.CurrentWord().Text)
				}
			}
		}
	}
	return m, nil
}

func (m Model) updateSummary(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "q", "esc":
		return m, tea.Quit
	case "enter", "r":
		m.screen = screenMenu
	}
	return m, nil
}

func (m Model) View() string {
	switch m.screen {
	case screenMenu:
		return m.viewMenu()
	case screenTyping:
		return m.viewTyping()
	case screenSummary:
		return m.viewSummary()
	}
	return ""
}

func (m Model) viewMenu() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("typosrs · 极客终端拼写记忆训练器 (FSRS)") + "\n\n")
	b.WriteString(dimStyle.Render("选择今天要刷的词库（↑/↓ 移动，Enter 开始，q 退出）：") + "\n\n")
	for i, d := range storage.BuiltinDecks {
		prefix := "  "
		line := d.Title
		if i == m.menuIdx {
			prefix = greenStyle.Render("❯ ")
			line = titleStyle.Render(d.Title)
		}
		b.WriteString(fmt.Sprintf("%s%s\n", prefix, line))
	}
	b.WriteString("\n" + renderHeatmap(m.store.Data.DailyHits))
	return boxStyle.Render(b.String()) + "\n"
}

func (m Model) viewTyping() string {
	now := time.Now()
	w := m.session.CurrentWord()

	header := fmt.Sprintf(
		"%s   进度 %d/%d   %s   ⚡ %.0f WPM   🎯 %.1f%%",
		titleStyle.Render(m.deckMeta.Title),
		m.session.Index+1, len(m.session.Queue),
		comboStyle.Render(fmt.Sprintf("🔥 %d 连击", m.session.Combo)),
		m.session.WPM(now),
		m.session.Accuracy(),
	)

	// Render per-character typing feedback
	target := []rune(w.Text)
	var wordDisplay strings.Builder
	for i, ch := range target {
		if i < len(m.session.Typed) {
			wordDisplay.WriteString(greenStyle.Render(string(ch)))
		} else if i == len(m.session.Typed) {
			if m.lastFlash {
				wordDisplay.WriteString(redStyle.Render(string(ch)))
			} else {
				wordDisplay.WriteString(cursorStyle.Render(string(ch)))
			}
		} else {
			wordDisplay.WriteString(dimStyle.Render("_"))
		}
		wordDisplay.WriteRune(' ')
	}

	meaning := meaningStyle.Render(w.Meaning)
	example := dimStyle.Render("\"" + w.Example + "\"")
	if m.blindMode {
		meaning = dimStyle.Render("[盲拼模式已开启 · 按 Ctrl+B 显示释义]")
		example = ""
	}

	var b strings.Builder
	b.WriteString(header + "\n\n")
	b.WriteString("        " + wordDisplay.String() + "\n")
	b.WriteString("        " + dimStyle.Render(w.Phonetic) + "\n\n")
	b.WriteString("  " + meaning + "\n")
	if example != "" {
		b.WriteString("  " + example + "\n")
	}
	if m.lastNote != "" {
		b.WriteString("\n  " + dimStyle.Render(m.lastNote) + "\n")
	}
	b.WriteString("\n" + dimStyle.Render("[Tab] 播发音  [Ctrl+B] 盲拼切换  [Ctrl+N] 跳过  [Esc] 结算退出"))
	return boxStyle.Render(b.String()) + "\n"
}

func (m Model) viewSummary() string {
	now := time.Now()
	var b strings.Builder
	b.WriteString(titleStyle.Render("本次训练结算") + "\n\n")
	b.WriteString(fmt.Sprintf("  完成词数: %s\n", greenStyle.Render(fmt.Sprintf("%d", len(m.session.Results)))))
	b.WriteString(fmt.Sprintf("  最高连击: %s\n", comboStyle.Render(fmt.Sprintf("%d", m.session.MaxCombo))))
	b.WriteString(fmt.Sprintf("  平均速度: %.0f WPM\n", m.session.WPM(now)))
	b.WriteString(fmt.Sprintf("  击键准确: %.1f%%\n", m.session.Accuracy()))
	b.WriteString("\n" + renderHeatmap(m.store.Data.DailyHits) + "\n")
	b.WriteString(dimStyle.Render("按 Enter 返回词库菜单，按 q 退出"))
	return boxStyle.Render(b.String()) + "\n"
}

func renderHeatmap(hits map[string]int) string {
	today := time.Now()
	const days = 14
	var cells strings.Builder
	for i := days - 1; i >= 0; i-- {
		key := today.AddDate(0, 0, -i).Format("2006-01-02")
		c := hits[key]
		switch {
		case c == 0:
			cells.WriteString(dimStyle.Render("▢ "))
		case c < 5:
			cells.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#166534")).Render("■ "))
		case c < 15:
			cells.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#22C55E")).Render("■ "))
		default:
			cells.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#4ADE80")).Render("■ "))
		}
	}
	return dimStyle.Render("近 14 天打卡热力图: ") + cells.String()
}
