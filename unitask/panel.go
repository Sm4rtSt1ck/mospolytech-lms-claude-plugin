package main

// Окно предмета – модальное окно поверх доски (отступ от краёв терминала –
// panelMarginX/panelMarginY). Сверху сведения о предмете (название,
// преподаватель, псевдонимы, курс СДО, read_until), основную часть занимают
// заметки с источниками, ниже – источники предмета. Окно прокручивается.
// Пока оно открыто, клавиши идут в него (те же, что в карточке задачи).

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	panelMarginX = 3
	panelMarginY = 1
)

func (m *model) openPanel(g *Group) tea.Cmd {
	if g == nil {
		return nil
	}
	if g.Owner == nil {
		m.setMsg("у этого списка нет своего объекта – редактировать нечего", true)
		return nil
	}
	cp := *g
	m.detail, m.detailGroup, m.dField = g.Owner, &cp, 0
	m.panel, m.panelScroll, m.panelSeen = true, 0, -2
	return nil
}

func (m *model) closePanel() {
	if !m.panel {
		return
	}
	m.editing = false
	m.editor.Blur()
	m.panel = false
	if m.detailGroup != nil && m.scr == scrBoard {
		m.detail, m.detailGroup = nil, nil
	}
}

// fieldRank – порядок полей в окне предмета: сведения, заметки, источники.
func (m *model) fieldRank(k string, v *Node) int {
	switch {
	case m.isNoteList(k, v, true):
		return 1
	case isSourceList(k, v):
		return 2
	}
	return 0
}

// subjectValue – оформление сведений о предмете в окне.
func (m *model) subjectValue(k string, v *Node, width int) string {
	switch strings.ToLower(k) {
	case "lms_course_id":
		switch {
		case v.Kind == KNumber:
			label := "курс " + v.Text()
			if u := m.lmsCourseURL(v); u != "" {
				return osc8(u, lipgloss.NewStyle().Foreground(m.theme.Info).Underline(true).Render(label)) +
					m.st.dim.Render("  "+ansi.Truncate(u, max(4, width-lipgloss.Width(label)-2), "…"))
			}
			return label
		case v.Kind == KString && strings.EqualFold(v.Str, "none"):
			return m.st.dim.Render("нет курса")
		case v.Kind == KNull:
			return m.st.dim.Render("не привязан")
		}
	case "aliases":
		if v.Kind == KArray {
			var xs []string
			for _, it := range v.Items {
				xs = append(xs, it.Text())
			}
			if len(xs) == 0 {
				return m.st.dim.Render("—")
			}
			return lipgloss.NewStyle().Width(width).Render(strings.Join(xs, ", "))
		}
	}
	return m.fmtField(k, v, "", width)
}

// panelBlocks – строки окна предмета по полям (блок на поле).
func (m *model) panelBlocks(w int) [][]string {
	n := m.detail
	vis := m.detailFields()
	resolve := m.resolverFor(m.groupNow())
	keyW := 6
	for _, fi := range vis {
		f := n.Fields[fi]
		if m.fieldRank(f.Key, f.Val) == 0 {
			keyW = max(keyW, lipgloss.Width(f.Key))
		}
	}
	keyW = min(keyW, 20)
	valW := max(10, w-keyW-5)
	var blocks [][]string
	prevRank := 0
	for i, fi := range vis {
		f := n.Fields[fi]
		sel := i == m.dField
		mark, ks := "  ", m.st.dim
		if sel {
			mark = m.st.accent.Render("▸ ")
			ks = lipgloss.NewStyle().Foreground(m.theme.Accent).Bold(true)
		}
		rank := m.fieldRank(f.Key, f.Val)
		var bl []string
		if rank > 0 {
			if len(blocks) > 0 || prevRank != rank {
				bl = append(bl, "")
			}
			title, count := "Заметки", 0
			if rank == 2 {
				title = "Источники"
			}
			if f.Val != nil && f.Val.Kind == KArray {
				count = len(f.Val.Items)
			}
			bl = append(bl, mark+ks.Render(title)+m.st.dim.Render(fmt.Sprintf(" (%d) · %s", count, f.Key)))
			var body []string
			if rank == 1 {
				body = m.fmtNotes(f.Val, resolve, w-4)
			} else {
				body = m.fmtSources(f.Val, resolve, w-4)
			}
			for _, l := range body {
				bl = append(bl, "    "+l)
			}
		} else {
			keyCell := ks.Render(ansi.Truncate(f.Key, keyW, "…"))
			keyCell += strings.Repeat(" ", max(0, keyW-lipgloss.Width(keyCell)))
			for j, l := range strings.Split(m.subjectValue(f.Key, f.Val, valW), "\n") {
				if j == 0 {
					bl = append(bl, mark+keyCell+"  "+l)
				} else {
					bl = append(bl, strings.Repeat(" ", keyW+4)+l)
				}
			}
		}
		prevRank = rank
		blocks = append(blocks, bl)
	}
	return blocks
}

// viewPanel рисует окно предмета размером w×h.
func (m *model) viewPanel(w, h int) string {
	g := m.groupNow()
	if g == nil || m.detail == nil {
		return ""
	}
	inner := w - 4 // рамка и поля
	var counts []string
	total := 0
	for ci, name := range m.columns {
		c := len(m.cellTasks(g.List, ci))
		total += c
		counts = append(counts, lipgloss.NewStyle().Foreground(m.theme.statusColor(name)).Render(fmt.Sprintf("● %d", c)))
	}
	head := []string{
		ansi.Truncate(m.st.bold.Render(g.Name), inner, "…"),
		ansi.Truncate(m.st.dim.Render(fmt.Sprintf("предмет · записей: %d  ", total))+strings.Join(counts, " "), inner, "…"),
		m.st.dim.Render(strings.Repeat("─", inner)),
	}
	editBox := m.editBoxView(inner + 2)
	avail := h - 2 - len(head)
	if editBox != "" {
		avail -= lipgloss.Height(editBox)
	}
	avail = max(1, avail)

	blocks := m.panelBlocks(inner)
	var lines []string
	start, end := 0, 0
	for i, b := range blocks {
		if i == m.dField {
			start, end = len(lines), len(lines)+len(b)
		}
		lines = append(lines, b...)
	}
	// прокрутка: при смене поля – так, чтобы оно было видно
	if m.dField != m.panelSeen {
		m.panelSeen = m.dField
		if start < m.panelScroll {
			m.panelScroll = start
		}
		if end > m.panelScroll+avail {
			m.panelScroll = max(start, end-avail)
		}
	}
	m.panelScroll = min(max(0, m.panelScroll), max(0, len(lines)-avail))
	m.panelAvail = avail
	view := lines[m.panelScroll:min(len(lines), m.panelScroll+avail)]
	if m.panelScroll > 0 && len(view) > 0 {
		view[0] = m.st.dim.Render(fmt.Sprintf("  ↑ ещё %d строк", m.panelScroll))
	}
	if rest := len(lines) - m.panelScroll - avail; rest > 0 && len(view) > 0 {
		view[len(view)-1] = m.st.dim.Render(fmt.Sprintf("  ↓ ещё %d строк (PgDn)", rest+1))
	}
	body := append(head, view...)
	for len(body) < len(head)+avail {
		body = append(body, "")
	}
	if editBox != "" {
		body = append(body, editBox)
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(m.theme.Accent).
		Padding(0, 1).Width(w - 2).Render(strings.Join(body, "\n"))
}

// scrollPanel прокручивает окно предмета на d строк.
func (m *model) scrollPanel(d int) {
	m.panelScroll += d
	if m.panelScroll < 0 {
		m.panelScroll = 0
	}
}
