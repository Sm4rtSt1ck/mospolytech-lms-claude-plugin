package main

// Заметки списком: поле notes предмета – массив пунктов
// {"text": …, "source": …, "date": "ГГГГ-ММ-ДД"}. В карточке показываются
// как список, правятся текстом – по пункту на строку: «текст [источник, дата]».
// Метки read_until ({"telegram": дата, "lk": дата}) показываются одной строкой.

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var noteTailRe = regexp.MustCompile(`^(.*?)\s*\[([^\[\]]*)\]\s*$`)
var fullDateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// isNoteList: поле – список заметок (массив) или пустые заметки предмета,
// которые станут списком.
func (m *model) isNoteList(k string, v *Node, group bool) bool {
	if !inKeys(k, noteKeys) {
		return false
	}
	if v != nil && v.Kind == KArray {
		return true
	}
	return group && (v == nil || v.Kind == KNull)
}

// noteParts – текст, источник и дата пункта (пункт может быть и строкой).
func noteParts(it *Node) (text, source, date string) {
	if it.Kind != KObject {
		return it.Text(), "", ""
	}
	return it.Get("text").Text(), it.Get("source").Text(), it.Get("date").Text()
}

// noteLine – пункт в виде строки для редактора.
func noteLine(it *Node) string {
	text, source, date := noteParts(it)
	var tail []string
	if source != "" {
		tail = append(tail, source)
	}
	if date != "" {
		tail = append(tail, date)
	}
	if len(tail) == 0 {
		return text
	}
	return text + " [" + strings.Join(tail, ", ") + "]"
}

// notesToText – весь список для редактора, по пункту на строку.
func notesToText(v *Node) string {
	if v == nil || v.Kind != KArray {
		return ""
	}
	var lines []string
	for _, it := range v.Items {
		lines = append(lines, strings.ReplaceAll(noteLine(it), "\n", " "))
	}
	return strings.Join(lines, "\n")
}

// parseNotes – обратно в массив. Пустые строки пропускаются. В скобках в
// конце строки – источник и дата (дата – последней, через запятую).
func parseNotes(txt string) *Node {
	out := &Node{Kind: KArray}
	for _, line := range strings.Split(txt, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		text, source, date := line, "", ""
		if mm := noteTailRe.FindStringSubmatch(line); mm != nil && mm[1] != "" {
			text = mm[1]
			parts := strings.Split(mm[2], ",")
			last := strings.TrimSpace(parts[len(parts)-1])
			if fullDateRe.MatchString(last) {
				date = last
				parts = parts[:len(parts)-1]
			}
			source = strings.TrimSpace(strings.Join(parts, ","))
		}
		it := &Node{Kind: KObject}
		it.Set("text", NewString(text))
		it.Set("source", NewString(source))
		if date != "" {
			it.Set("date", NewString(date))
		} else {
			it.Set("date", NewNull())
		}
		out.Items = append(out.Items, it)
	}
	return out
}

// fmtNotes – список заметок для карточки.
func (m *model) fmtNotes(v *Node, width int) string {
	if v == nil || v.Kind != KArray || len(v.Items) == 0 {
		return m.st.dim.Render("—")
	}
	body := lipgloss.NewStyle().Width(max(4, width-2))
	var out []string
	for _, it := range v.Items {
		text, source, date := noteParts(it)
		var tail []string
		if source != "" {
			tail = append(tail, source)
		}
		if date != "" {
			tail = append(tail, date)
		}
		s := text
		if len(tail) > 0 {
			s += m.st.dim.Render("  — " + strings.Join(tail, ", "))
		}
		lines := strings.Split(body.Render(s), "\n")
		for i, l := range lines {
			if i == 0 {
				out = append(out, "• "+l)
			} else {
				out = append(out, "  "+l)
			}
		}
	}
	return strings.Join(out, "\n")
}

// fmtReadUntil – «telegram 2026-11-30 · lk 2026-11-28».
func (m *model) fmtReadUntil(v *Node) string {
	if v == nil || v.Kind != KObject || len(v.Fields) == 0 {
		return m.st.dim.Render("—")
	}
	var parts []string
	for _, f := range v.Fields {
		val := f.Val.Text()
		if val == "" {
			val = "—"
		}
		parts = append(parts, f.Key+" "+m.st.accent.Render(val))
	}
	return strings.Join(parts, m.st.dim.Render(" · "))
}
