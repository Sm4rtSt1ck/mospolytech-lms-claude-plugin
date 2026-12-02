package main

// Заметки списком: поле notes предмета – массив пунктов
// {"text": …, "source": "tg|lms|lk", "chat": …, "ref": …, "timestamp": …}
// (поля источника – как в sources.go, без description). В окне предмета
// заметка – текст и под ним строка источника; правится текстом, по пункту на
// строку: «текст [источник | чат | ref | время | файл]».
// Метки read_until ({"telegram": дата, "lk": дата}) показываются одной строкой.

import (
	"fmt"
	"strings"
)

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

// noteLine – пункт в виде строки для редактора.
func noteLine(it *Node) string {
	s := sourceOf(it)
	text := s.Text
	if it.Kind != KObject {
		text = it.Text()
		s = Source{}
	}
	line := strings.TrimSpace(strings.ReplaceAll(text, "\n", " "))
	if tail := joinTail(s.Source, s.Chat, s.Ref, s.Timestamp, s.File); tail != "" {
		line += " " + tail
	}
	return line
}

// notesToText – весь список для редактора, по пункту на строку.
func notesToText(v *Node) string { return listToText(v, noteLine) }

// parseNoteLine – строка редактора → заметка.
func parseNoteLine(line string) (*Node, error) {
	head, parts, ok := splitTail(line)
	if !ok {
		head = strings.TrimSpace(line)
	}
	s := Source{Text: head, Source: strings.ToLower(part(parts, 0)), Chat: part(parts, 1),
		Ref: part(parts, 2), Timestamp: part(parts, 3), File: part(parts, 4)}
	if s.Text == "" {
		return nil, fmt.Errorf("пустой текст заметки: %q", line)
	}
	if s.Source == "" {
		s.Source = guessSource(s.Ref)
	}
	return newSourceNode(s, true), nil
}

// parseNotes – обратно в массив. Пустые строки пропускаются; неизменённые
// пункты остаются прежними объектами.
func parseNotes(txt string, old *Node) (*Node, error) {
	return parseList(txt, old, noteLine, parseNoteLine)
}

// noteBlock – заметка в окне предмета: текст и строка источника.
func (m *model) noteBlock(it *Node, resolve fileResolver, width int) []string {
	s := sourceOf(it)
	text := s.Text
	if it.Kind != KObject {
		text, s = it.Text(), Source{}
	}
	lines := wrapLines(text, width)
	if s.Source != "" || s.Ref != "" || s.Chat != "" || s.Timestamp != "" {
		lines = append(lines, m.sourceHead(s, width)...)
	}
	if s.File != "" {
		lines = append(lines, m.fileLine(s.File, resolve, width))
	}
	return lines
}

// fmtNotes – список заметок, между заметками – разделитель.
func (m *model) fmtNotes(v *Node, resolve fileResolver, width int) []string {
	if v == nil || v.Kind != KArray || len(v.Items) == 0 {
		return []string{m.st.dim.Render("—")}
	}
	var out []string
	for i, it := range v.Items {
		if i > 0 {
			out = append(out, m.st.dim.Render(strings.Repeat("─", min(width, 40))))
		}
		out = append(out, m.noteBlock(it, resolve, width)...)
	}
	return out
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
