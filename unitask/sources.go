package main

// Источники: объекты {"source": "tg|lms|lk|result", "chat": …, "ref": …,
// "timestamp": "ГГГГ-ММ-ДД-чч-мм", "description": …, "file": …} в поле
// sources записи и предмета; те же поля (без description, с text) – у
// заметок предмета (см. notes.go).
//
// В карточке источник – блок строк:
//
//	ТГ 14.10 12:30 – 123-456, 123-457: https://t.me/c/1234567890/4567
//	перенос сдачи лаб 3–4 на 4 декабря
//	📎 materials/ЛР3-4.pdf
//
// В редакторе – по строке на источник: «ref описание [tg | чат | время | file]».

import (
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Source – поля источника. Node – исходный объект (нужен, чтобы сохранять
// неизвестные поля и находить файл).
type Source struct {
	Source, Chat, Ref, Timestamp, Description, File, Text string
}

var sourceKeys = []string{"sources"}

// sourceOf читает источник из объекта (строку считает цитатой без метки).
func sourceOf(n *Node) Source {
	if n == nil {
		return Source{}
	}
	if n.Kind != KObject {
		return Source{Ref: n.Text()}
	}
	g := func(k string) string {
		v := n.Get(k)
		if v == nil || v.Kind == KNull {
			return ""
		}
		return v.Text()
	}
	return Source{Source: g("source"), Chat: g("chat"), Ref: g("ref"), Timestamp: g("timestamp"),
		Description: g("description"), File: g("file"), Text: g("text")}
}

// isSourceList: поле – список источников (массив) или пустое поле sources.
func isSourceList(k string, v *Node) bool {
	if !inKeys(k, sourceKeys) {
		return false
	}
	return v == nil || v.Kind == KArray || v.Kind == KNull
}

func isURL(s string) bool {
	l := strings.ToLower(s)
	return strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://") || strings.HasPrefix(l, "tg://")
}

// sourceLabel – метка источника и её цвет.
func (m *model) sourceLabel(s string) string {
	switch strings.ToLower(s) {
	case "tg":
		return lipgloss.NewStyle().Foreground(m.theme.Todo).Bold(true).Render("ТГ")
	case "lms":
		return lipgloss.NewStyle().Foreground(m.theme.Done).Bold(true).Render("СДО")
	case "lk":
		return lipgloss.NewStyle().Foreground(m.theme.Progress).Bold(true).Render("ЛК")
	case "result":
		return lipgloss.NewStyle().Foreground(m.theme.Info).Bold(true).Render("ИТОГ")
	case "":
		return m.st.dim.Render("?")
	}
	return m.st.dim.Bold(true).Render(strings.ToUpper(s))
}

func plainLabel(s string) string {
	switch strings.ToLower(s) {
	case "tg":
		return "ТГ"
	case "lms":
		return "СДО"
	case "lk":
		return "ЛК"
	case "result":
		return "ИТОГ"
	case "":
		return "?"
	}
	return strings.ToUpper(s)
}

var tsRe = regexp.MustCompile(`^(\d{4})-(\d{2})-(\d{2})(?:[-T ](\d{2})[-:](\d{2}))?`)

// fmtTimestamp: «2026-10-14-12-30» → «14.10 12:30», «2026-10-14» → «14.10».
func fmtTimestamp(ts string) string {
	mm := tsRe.FindStringSubmatch(strings.TrimSpace(ts))
	if mm == nil {
		return strings.TrimSpace(ts)
	}
	s := mm[3] + "." + mm[2]
	if mm[4] != "" {
		s += " " + mm[4] + ":" + mm[5]
	}
	return s
}

// osc8 – кликабельная ссылка терминала (OSC 8). Ширину считают только по text.
func osc8(target, text string) string {
	return "\x1b]8;;" + target + "\x1b\\" + text + "\x1b]8;;\x1b\\"
}

// quoteRef – цитата для показа: «пару переносят на 14:30…».
func quoteRef(ref string) string {
	return "«" + strings.TrimSuffix(bareQuote(ref), "…") + "…»"
}

// quotePairs – кавычки, которыми цитату в ref иногда обрамляют при записи.
var quotePairs = [][2]string{{"«", "»"}, {"\"", "\""}, {"“", "”"}, {"„", "“"}, {"'", "'"}}

// bareQuote – цитата без внешних кавычек: ref пишется без них, но если они
// есть («…» или "…"), кавычки не удваиваются.
func bareQuote(ref string) string {
	ref = strings.TrimSpace(ref)
	for changed := true; changed; {
		changed = false
		for _, q := range quotePairs {
			inner := strings.TrimSuffix(ref, "…")
			if len(inner) <= len(q[0])+len(q[1]) || !strings.HasPrefix(inner, q[0]) || !strings.HasSuffix(inner, q[1]) {
				continue
			}
			body := inner[len(q[0]) : len(inner)-len(q[1])]
			// «начало» и «конец» – не одна цитата в кавычках
			if q[0] != q[1] && (strings.Contains(body, q[1]) && !strings.HasPrefix(body, q[0])) {
				continue
			}
			ref, changed = strings.TrimSpace(body), true
		}
	}
	return ref
}

// sourceHead – первая строка источника шириной не больше width: метка, дата,
// чат и ref (ссылка – OSC 8, текст ссылки укорачивается, сам адрес – нет).
func (m *model) sourceHead(s Source, width int) []string {
	head := m.sourceLabel(s.Source)
	if ts := fmtTimestamp(s.Timestamp); ts != "" {
		head += " " + m.st.dim.Render(ts)
	}
	if s.Chat != "" {
		head += m.st.dim.Render(" – ") + m.st.accent.Render(s.Chat) + m.st.dim.Render(":")
	}
	ref := strings.TrimSpace(s.Ref)
	if ref == "" {
		return []string{ansi.Truncate(head, width, "…")}
	}
	avail := width - lipgloss.Width(head) - 1
	lines := []string{}
	if avail < 12 { // мало места – ref на своей строке
		lines = append(lines, ansi.Truncate(head, width, "…"))
		avail = width
		head = ""
	} else {
		head += " "
	}
	var r string
	if isURL(ref) {
		r = osc8(ref, lipgloss.NewStyle().Foreground(m.theme.Info).Underline(true).
			Render(ansi.Truncate(ref, max(4, avail), "…")))
	} else {
		// цитату можно скопировать (y, o): подсвечена, но не подчёркнута, как ссылка
		r = lipgloss.NewStyle().Foreground(m.theme.Info).Italic(true).
			Render(ansi.Truncate(quoteRef(ref), max(4, avail), "…»"))
	}
	return append(lines, head+r)
}

// fileTarget – абсолютный путь файла источника (пусто, если папка предмета
// не найдена) и есть ли он на диске.
type fileResolver func(rel string) (abs string, ok bool)

// fileLine – строка «📎 materials/x.pdf» (ссылка file://) или приглушённо
// с пометкой «нет на диске».
func (m *model) fileLine(rel string, resolve fileResolver, width int) string {
	abs, ok := "", false
	if resolve != nil {
		abs, ok = resolve(rel)
	}
	text := "📎 " + rel
	if !ok {
		return m.st.dim.Render(ansi.Truncate(text+" – нет на диске", width, "…"))
	}
	return osc8(fileURL(abs), ansi.Truncate(text, width, "…"))
}

func fileURL(abs string) string {
	p := filepath.ToSlash(abs)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p // C:/… → /C:/…
	}
	return (&url.URL{Scheme: "file", Path: p}).String()
}

// sourceBlock – источник целиком: строка ref, описание, файл.
func (m *model) sourceBlock(s Source, resolve fileResolver, width int) []string {
	lines := m.sourceHead(s, width)
	if s.Description != "" {
		lines = append(lines, strings.Split(lipgloss.NewStyle().Width(width).Render(s.Description), "\n")...)
	}
	if s.File != "" {
		lines = append(lines, m.fileLine(s.File, resolve, width))
	}
	return lines
}

// fmtSources – список источников для карточки.
func (m *model) fmtSources(v *Node, resolve fileResolver, width int) []string {
	if v == nil || v.Kind != KArray || len(v.Items) == 0 {
		return []string{m.st.dim.Render("—")}
	}
	var out []string
	for i, it := range v.Items {
		if i > 0 {
			out = append(out, "")
		}
		out = append(out, m.sourceBlock(sourceOf(it), resolve, width)...)
	}
	return out
}

// sourcePickLabel – источник одной строкой без оформления (для списка выбора).
func sourcePickLabel(s Source) string {
	parts := []string{plainLabel(s.Source)}
	if ts := fmtTimestamp(s.Timestamp); ts != "" {
		parts = append(parts, ts)
	}
	what := s.Description
	if what == "" {
		what = s.Text
	}
	if what == "" {
		what = s.Chat
	}
	if what != "" {
		parts = append(parts, "– "+what)
	}
	return strings.Join(parts, " ")
}

// ---------- редактор ----------
//
// Хвост строки в квадратных скобках – поля через « | » по местам:
//   заметка:  текст [источник | чат | ref | время | файл]
//   источник: ref описание [источник | чат | время | файл]
// Пустые места в конце можно не писать. Внутри скобок символы \ | [ ]
// экранируются обратной косой чертой. ref-цитата в строке источника – в
// «ёлочках», ссылка – как есть.

func escTail(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `|`, `\|`, `[`, `\[`, `]`, `\]`, "\n", " ")
	return r.Replace(s)
}

// joinTail – «[a | b | c]» без пустых мест в конце; пустая строка, если всё пусто.
func joinTail(parts ...string) string {
	n := len(parts)
	for n > 0 && strings.TrimSpace(parts[n-1]) == "" {
		n--
	}
	if n == 0 {
		return ""
	}
	out := make([]string, n)
	for i := 0; i < n; i++ {
		out[i] = escTail(strings.TrimSpace(parts[i]))
	}
	return "[" + strings.Join(out, " | ") + "]"
}

// splitTail отделяет хвост «[…]» в конце строки. ok=false – хвоста нет.
func splitTail(line string) (head string, parts []string, ok bool) {
	line = strings.TrimRight(line, " \t")
	if !strings.HasSuffix(line, "]") || strings.HasSuffix(line, `\]`) && !strings.HasSuffix(line, `\\]`) {
		return line, nil, false
	}
	// ищем с конца первую неэкранированную «[»
	start := -1
	for i := len(line) - 2; i >= 0; i-- {
		if line[i] != '[' {
			continue
		}
		bs := 0
		for j := i - 1; j >= 0 && line[j] == '\\'; j-- {
			bs++
		}
		if bs%2 == 0 {
			start = i
			break
		}
	}
	if start < 0 {
		return line, nil, false
	}
	inner := line[start+1 : len(line)-1]
	var cur strings.Builder
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		switch {
		case c == '\\' && i+1 < len(inner):
			i++
			cur.WriteByte(inner[i])
		case c == '|':
			parts = append(parts, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	parts = append(parts, strings.TrimSpace(cur.String()))
	return strings.TrimSpace(line[:start]), parts, true
}

func part(parts []string, i int) string {
	if i < len(parts) {
		return parts[i]
	}
	return ""
}

// guessSource – метка по адресу ссылки, если её не указали.
func guessSource(ref string) string {
	l := strings.ToLower(ref)
	switch {
	case strings.Contains(l, "t.me/") || strings.HasPrefix(l, "tg://"):
		return "tg"
	case strings.Contains(l, "online.mospolytech.ru"):
		return "lms"
	case strings.Contains(l, "e.mospolytech.ru"):
		return "lk"
	}
	return ""
}

// sourceLine – источник строкой для редактора.
func sourceLine(it *Node) string {
	s := sourceOf(it)
	ref := strings.TrimSpace(s.Ref)
	if ref == "" {
		ref = noRef // keeps the description from being read back as the ref
	} else if !isURL(ref) {
		ref = "«" + bareQuote(ref) + "»"
	}
	line := strings.TrimSpace(strings.ReplaceAll(ref+" "+s.Description, "\n", " "))
	if tail := joinTail(s.Source, s.Chat, s.Timestamp, s.File); tail != "" {
		line += " " + tail
	}
	return line
}

// splitRef – ref в начале строки источника: «цитата» или ссылка/слово до пробела.
func splitRef(head string) (ref, rest string) {
	head = strings.TrimSpace(head)
	if strings.HasPrefix(head, "«") {
		body := head[len("«"):]
		// конец цитаты – «»», за которой пробел или конец строки
		for i := 0; i < len(body); {
			j := strings.Index(body[i:], "»")
			if j < 0 {
				break
			}
			end := i + j + len("»")
			if end == len(body) || body[end] == ' ' {
				return body[:i+j], strings.TrimSpace(body[end:])
			}
			i = end
		}
		return strings.TrimSpace(body), ""
	}
	if i := strings.IndexAny(head, " \t"); i >= 0 {
		return head[:i], strings.TrimSpace(head[i:])
	}
	return head, ""
}

// newSourceNode собирает объект источника в каноническом порядке полей;
// необязательные пустые поля не пишутся.
func newSourceNode(s Source, note bool) *Node {
	n := &Node{Kind: KObject}
	set := func(k, v string, always bool) {
		if v != "" || always {
			n.Set(k, NewString(v))
		}
	}
	if note {
		set("text", s.Text, true)
	}
	set("source", s.Source, true)
	set("chat", s.Chat, false)
	set("ref", s.Ref, true)
	set("timestamp", s.Timestamp, false)
	if !note {
		set("description", s.Description, true)
	}
	set("file", s.File, false)
	return n
}

// noRef – место ref в строке редактора у источника без ссылки (результат работы).
const noRef = "—"

// parseSourceLine – строка редактора → источник.
func parseSourceLine(line string) (Source, error) {
	head, parts, _ := splitTail(line)
	ref, desc := splitRef(head)
	s := Source{Ref: ref, Description: desc, Source: strings.ToLower(part(parts, 0)), Chat: part(parts, 1),
		Timestamp: part(parts, 2), File: part(parts, 3)}
	if s.Ref == noRef {
		s.Ref = ""
	}
	if s.Source == "" {
		s.Source = guessSource(s.Ref)
	}
	if s.Source == "" && s.Ref == "" && s.File != "" {
		s.Source = "result"
	}
	// a result (the finished work's file) needs no link
	if s.Ref == "" && !(s.Source == "result" && s.File != "") {
		return s, fmt.Errorf("нет ссылки или цитаты: %q", line)
	}
	if s.Source == "" {
		return s, fmt.Errorf("укажите источник (tg, lms, lk или result) в скобках: %q", line)
	}
	return s, nil
}

func sourcesToText(v *Node) string { return listToText(v, sourceLine) }

func parseSources(txt string, old *Node) (*Node, error) {
	return parseList(txt, old, sourceLine, func(line string) (*Node, error) {
		s, err := parseSourceLine(line)
		if err != nil {
			return nil, err
		}
		return newSourceNode(s, false), nil
	})
}

// listToText – список по строке на элемент.
func listToText(v *Node, lineOf func(*Node) string) string {
	if v == nil || v.Kind != KArray {
		return ""
	}
	var lines []string
	for _, it := range v.Items {
		lines = append(lines, strings.ReplaceAll(lineOf(it), "\n", " "))
	}
	return strings.Join(lines, "\n")
}

// parseList – строки редактора → массив. Пустая строка удаляет элемент.
// Строка, совпавшая со строкой старого элемента, оставляет сам старый объект –
// с его неизвестными полями и порядком полей.
func parseList(txt string, old *Node, lineOf func(*Node) string, build func(string) (*Node, error)) (*Node, error) {
	unused := map[string][]*Node{}
	if old != nil && old.Kind == KArray {
		for _, it := range old.Items {
			l := strings.TrimSpace(strings.ReplaceAll(lineOf(it), "\n", " "))
			unused[l] = append(unused[l], it)
		}
	}
	out := &Node{Kind: KArray}
	for _, line := range strings.Split(txt, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if q := unused[line]; len(q) > 0 {
			out.Items = append(out.Items, q[0])
			unused[line] = q[1:]
			continue
		}
		n, err := build(line)
		if err != nil {
			return nil, err
		}
		out.Items = append(out.Items, n)
	}
	return out, nil
}
