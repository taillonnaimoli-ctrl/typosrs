package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/taillonnaimoli-ctrl/typosrs/internal/core"
	"github.com/taillonnaimoli-ctrl/typosrs/internal/storage"
)

func (m Model) View() string {
	switch m.screen {
	case screenMenu:
		return m.viewMenu()
	case screenStudy:
		return m.viewStudy()
	case screenWeakHub:
		return m.viewWeakHub()
	case screenMatch:
		return m.viewMatch()
	case screenRush:
		return m.viewRush()
	case screenLeaderboard:
		return m.viewLeaderboard()
	case screenDashboard:
		return m.viewDashboard()
	case screenStudySummary:
		return m.viewStudySummary()
	}
	return ""
}

func (m Model) viewMenu() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("typosrs v0.2 · 智能终端背单词与记忆训练器") + "\n\n")
	b.WriteString(fmt.Sprintf("当前词库: %s  %s\n\n",
		accentStyle.Render("◀ "+m.currentDeck().Title+" ▶"),
		dimStyle.Render("(←/→ 切换词库)")))

	for i, item := range menuItems {
		prefix := "  "
		line := item
		if i == m.menuIdx {
			prefix = greenStyle.Render("❯ ")
			line = titleStyle.Render(item)
		}
		b.WriteString(fmt.Sprintf("%s%s\n", prefix, line))
	}

	b.WriteString("\n" + renderHeatmap(m.store.Data.DailyHits) + "\n")
	b.WriteString(dimStyle.Render("操作：↑/↓ 或数字键 1-5 选择模式 · Enter 进入 · q 退出"))
	return boxStyle.Render(b.String()) + "\n"
}

func (m Model) viewStudy() string {
	w := m.study.CurrentWord()
	var b strings.Builder
	header := fmt.Sprintf("%s   进度 %d/%d   %s",
		accentStyle.Render(m.study.Phase.Label()),
		m.study.Index+1, len(m.study.Batch),
		comboStyle.Render(fmt.Sprintf("🔥 %d 连击", m.study.Combo)),
	)
	b.WriteString(header + "\n\n")

	switch m.study.Phase {
	case core.PhaseLearn:
		b.WriteString("  " + titleStyle.Render(w.Text) + "   " + dimStyle.Render(w.Phonetic) + "\n\n")
		b.WriteString("  释义：" + meaningStyle.Render(w.Meaning) + "\n")
		b.WriteString("  例句：" + dimStyle.Render(w.Example) + "\n\n")
		b.WriteString(dimStyle.Render("[Space/Enter] 记住了，下一个   [Tab] 重播发音   [Esc] 返回主菜单"))

	case core.PhaseRecallMeaning:
		if !m.study.WordErased {
			b.WriteString("  请快速记住这个词，按 Space 抹去单词并写出中文意思：\n\n")
			b.WriteString("        " + titleStyle.Render(w.Text) + "   " + dimStyle.Render(w.Phonetic) + "\n\n")
			b.WriteString(dimStyle.Render("[Space/Enter] 抹去单词开始默写   [Tab] 播发音   [Esc] 返回"))
		} else {
			b.WriteString("  单词已抹去：[ " + dimStyle.Render(strings.Repeat("█", len([]rune(w.Text)))) + " ]\n\n")
			b.WriteString("  请输入中文意思：" + greenStyle.Render(string(m.study.MeaningInput)) + cursorStyle.Render(" ") + "\n")
			if m.feedbackMsg != "" {
				b.WriteString("\n  " + dimStyle.Render(m.feedbackMsg) + "\n")
			}
			b.WriteString("\n" + dimStyle.Render("[Enter] 提交答案   [Ctrl+N] 忘了/跳过   [Esc] 返回"))
		}

	case core.PhaseSpellWord:
		target := []rune(w.Text)
		var wordDisplay strings.Builder
		for i, ch := range target {
			if i < len(m.study.Typed) {
				wordDisplay.WriteString(greenStyle.Render(string(ch)))
			} else if i == len(m.study.Typed) {
				if m.lastFlash {
					wordDisplay.WriteString(redStyle.Render("_"))
				} else {
					wordDisplay.WriteString(cursorStyle.Render("_"))
				}
			} else {
				wordDisplay.WriteString(dimStyle.Render("_"))
			}
			wordDisplay.WriteRune(' ')
		}
		b.WriteString("  只看中文意思，拼出对应英文单词：\n\n")
		b.WriteString("  " + meaningStyle.Render(w.Meaning) + "   " + dimStyle.Render(w.Phonetic) + "\n\n")
		b.WriteString("        " + wordDisplay.String() + "\n")
		if m.feedbackMsg != "" {
			b.WriteString("\n  " + dimStyle.Render(m.feedbackMsg) + "\n")
		}
		b.WriteString("\n" + dimStyle.Render("[Tab] 发音提示   [Ctrl+N] 跳过   [Esc] 返回"))
	}

	return boxStyle.Render(b.String()) + "\n"
}

func (m Model) viewWeakHub() string {
	weak := m.store.WeakWords(storage.LoadAllWords())
	var b strings.Builder
	b.WriteString(titleStyle.Render("错词急救本 & 薄弱词汇总") + "\n\n")
	if len(weak) == 0 {
		b.WriteString(greenStyle.Render("太稳了！目前没有需要急救的错词。") + "\n\n")
		b.WriteString(dimStyle.Render("按 Esc 返回主菜单"))
		return boxStyle.Render(b.String()) + "\n"
	}
	limit := len(weak)
	if limit > 8 {
		limit = 8
	}
	for i := 0; i < limit; i++ {
		w := weak[i]
		st := m.store.Data.Cards[w.ID]
		b.WriteString(fmt.Sprintf("  %d. %-14s %-22s %s\n",
			i+1,
			redStyle.Render(w.Text),
			w.Meaning,
			dimStyle.Render(fmt.Sprintf("遗忘 %d 次 · 难度 %.1f", st.Lapses, st.Difficulty)),
		))
	}
	b.WriteString("\n" + dimStyle.Render("[Enter/Space] 立即开始专攻错词   [Esc] 返回主菜单"))
	return boxStyle.Render(b.String()) + "\n"
}

func (m Model) viewMatch() string {
	g := m.matchGame
	var b strings.Builder
	b.WriteString(titleStyle.Render("词义连连看 · 5 组极速消消乐") + "\n\n")
	if g.Finished {
		elapsed := time.Since(g.Start).Seconds()
		b.WriteString(greenStyle.Render(fmt.Sprintf("🎉 全部消除！用时 %.1f 秒 · 失误 %d 次", elapsed, g.Mistakes)) + "\n\n")
		b.WriteString(dimStyle.Render("[Enter/r] 再来一局   [Esc] 返回主菜单"))
		return boxStyle.Render(b.String()) + "\n"
	}
	for i := 0; i < len(g.Left); i++ {
		lw := g.Left[i]
		rw := g.Right[i]
		leftTxt := fmt.Sprintf("[%d] %-14s", i+1, lw.Text)
		if g.Matched[lw.ID] {
			leftTxt = dimStyle.Render(fmt.Sprintf("[%d] %-14s", i+1, "✓ 已消除"))
		} else if g.SelLeft == i {
			leftTxt = greenStyle.Render("▶ " + leftTxt)
		} else {
			leftTxt = "  " + leftTxt
		}

		rightLabel := string(rune('a' + i))
		rightTxt := fmt.Sprintf("[%s] %s", rightLabel, rw.Meaning)
		if g.Matched[rw.ID] {
			rightTxt = dimStyle.Render(fmt.Sprintf("[%s] ✓ 已消除", rightLabel))
		}
		b.WriteString(fmt.Sprintf("%s    %s\n", leftTxt, rightTxt))
	}
	b.WriteString("\n  " + dimStyle.Render(m.feedbackMsg) + "\n")
	b.WriteString(dimStyle.Render("先按 1-5 选英文，再按 a-e 选中文 · [Esc] 返回"))
	return boxStyle.Render(b.String()) + "\n"
}

func (m Model) viewRush() string {
	now := time.Now()
	rem := m.rush.Remaining(now)
	mins := int(rem.Minutes())
	secs := int(rem.Seconds()) % 60
	w := m.rush.CurrentWord()

	var b strings.Builder
	b.WriteString(fmt.Sprintf("%s   ⏱ %s   得分 %s   %s\n\n",
		titleStyle.Render("3 分钟冲榜挑战"),
		redStyle.Render(fmt.Sprintf("%02d:%02d", mins, secs)),
		greenStyle.Render(fmt.Sprintf("%d 题", m.rush.Score)),
		comboStyle.Render(fmt.Sprintf("🔥 %d 连击", m.rush.Combo)),
	))

	target := []rune(w.Text)
	var wordDisplay strings.Builder
	for i, ch := range target {
		if i < len(m.rush.Typed) {
			wordDisplay.WriteString(greenStyle.Render(string(ch)))
		} else if i == len(m.rush.Typed) {
			if m.lastFlash {
				wordDisplay.WriteString(redStyle.Render("_"))
			} else {
				wordDisplay.WriteString(cursorStyle.Render("_"))
			}
		} else {
			wordDisplay.WriteString(dimStyle.Render("_"))
		}
		wordDisplay.WriteRune(' ')
	}
	b.WriteString("  " + meaningStyle.Render(w.Meaning) + "\n\n")
	b.WriteString("        " + wordDisplay.String() + "\n")
	if m.feedbackMsg != "" {
		b.WriteString("\n  " + dimStyle.Render(m.feedbackMsg) + "\n")
	}
	b.WriteString("\n" + dimStyle.Render("[Ctrl+N] 跳过   [Tab] 查看排行榜   [Esc] 提前交卷结算"))
	return boxStyle.Render(b.String()) + "\n"
}

func (m Model) viewLeaderboard() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("🏆 typosrs 双排行榜（本地存档 · 已预留云端同步接口）") + "\n\n")

	b.WriteString(accentStyle.Render("【榜一】3 分钟冲榜 Top 5（答对题数）") + "\n")
	topRush := m.store.TopRushScores(5)
	if len(topRush) == 0 {
		b.WriteString(dimStyle.Render("  暂无记录，快去打一局 3 分钟冲榜吧！") + "\n")
	} else {
		for i, r := range topRush {
			b.WriteString(fmt.Sprintf("  #%d  %-14s  %s  准确率 %.1f%%  (%s)\n",
				i+1, r.Player, greenStyle.Render(fmt.Sprintf("%2d 题", r.Score)), r.Accuracy, r.At.Format("01-02 15:04")))
		}
	}

	b.WriteString("\n" + accentStyle.Render("【榜二】累计记忆单词数 Top 5") + "\n")
	topMastery := m.store.TopMastery(5)
	if len(topMastery) == 0 {
		b.WriteString(dimStyle.Render("  暂无记录，完成任意学习轮次即可上榜。") + "\n")
	} else {
		for i, r := range topMastery {
			b.WriteString(fmt.Sprintf("  #%d  %-14s  %s\n",
				i+1, r.Player, comboStyle.Render(fmt.Sprintf("%d 词", r.Memorized))))
		}
	}

	b.WriteString("\n" + dimStyle.Render("按 Enter / Esc 返回主菜单"))
	return boxStyle.Render(b.String()) + "\n"
}

func (m Model) viewDashboard() string {
	now := time.Now()
	fc := core.Forecast7Days(m.store.Data.Cards, now)
	weak := m.store.WeakWords(storage.LoadAllWords())

	var b strings.Builder
	b.WriteString(titleStyle.Render("📊 记忆曲线 & 战报仪表盘") + "\n\n")
	b.WriteString(fmt.Sprintf("  累计学习词数: %s   薄弱词数: %s   今日待复习: %s\n\n",
		greenStyle.Render(fmt.Sprintf("%d", m.store.MemorizedCount())),
		redStyle.Render(fmt.Sprintf("%d", len(weak))),
		comboStyle.Render(fmt.Sprintf("%d", fc[0])),
	))

	b.WriteString(accentStyle.Render("未来 7 天 FSRS 到期复习量预测：") + "\n")
	labels := []string{"今天", "明天", "+2天", "+3天", "+4天", "+5天", "+6天"}
	for i, cnt := range fc {
		barLen := cnt
		if barLen > 24 {
			barLen = 24
		}
		bar := greenStyle.Render(strings.Repeat("█", barLen))
		if cnt == 0 {
			bar = dimStyle.Render("·")
		}
		b.WriteString(fmt.Sprintf("  %s │ %s %d\n", labels[i], bar, cnt))
	}

	b.WriteString("\n" + renderHeatmap(m.store.Data.DailyHits) + "\n\n")
	b.WriteString(dimStyle.Render("按 Enter / Esc 返回主菜单"))
	return boxStyle.Render(b.String()) + "\n"
}

func (m Model) viewStudySummary() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("🎉 本组学习完成（已写入 FSRS 记忆调度）") + "\n\n")
	b.WriteString(fmt.Sprintf("  完成词数: %s   最高连击: %s   拼写准确: %.1f%%\n\n",
		greenStyle.Render(fmt.Sprintf("%d", len(m.study.Results))),
		comboStyle.Render(fmt.Sprintf("%d", m.study.MaxCombo)),
		m.study.Accuracy(),
	))
	for _, r := range m.study.Results {
		b.WriteString(fmt.Sprintf("  • %-14s  FSRS 评级: %-5s  (累计失误 %d)\n", r.Word.Text, r.Rating, r.Mistakes))
	}
	b.WriteString("\n" + renderHeatmap(m.store.Data.DailyHits) + "\n\n")
	b.WriteString(dimStyle.Render("按 Enter / Esc 返回主菜单"))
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
