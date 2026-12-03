package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestParseSourceLines(t *testing.T) {
	cases := []struct {
		line string
		want Source
	}{
		{"https://t.me/c/1234567890/4567 перенос сдачи лаб 3–4 на 4 декабря [tg | 123-456, 123-457 | 2026-10-14-12-30]",
			Source{Source: "tg", Chat: "123-456, 123-457", Ref: "https://t.me/c/1234567890/4567", Timestamp: "2026-10-14-12-30", Description: "перенос сдачи лаб 3–4 на 4 декабря"}},
		{"«пару переносят на 14:30» время пары, со слов старосты [tg | 123-456/Важное | 2026-10-14]",
			Source{Source: "tg", Chat: "123-456/Важное", Ref: "пару переносят на 14:30", Timestamp: "2026-10-14", Description: "время пары, со слов старосты"}},
		{"https://online.mospolytech.ru/mod/assign/view.php?id=5001 задание в СДО [lms | веб | | lab-2 — REST API/materials/2. REST API.pdf]",
			Source{Source: "lms", Chat: "веб", Ref: "https://online.mospolytech.ru/mod/assign/view.php?id=5001", Description: "задание в СДО", File: "lab-2 — REST API/materials/2. REST API.pdf"}},
		// метка по адресу, если её нет
		{"https://online.mospolytech.ru/course/view.php?id=1001 курс",
			Source{Source: "lms", Ref: "https://online.mospolytech.ru/course/view.php?id=1001", Description: "курс"}},
		// результат работы: ссылки нет, только файл
		{"— отчёт [result | | 2026-12-03 | lab-2 — REST API/Отчёт.pdf]",
			Source{Source: "result", Timestamp: "2026-12-03", Description: "отчёт", File: "lab-2 — REST API/Отчёт.pdf"}},
		{"— отчёт [ | | | lab-2 — REST API/Отчёт.pdf]",
			Source{Source: "result", Description: "отчёт", File: "lab-2 — REST API/Отчёт.pdf"}},
		{"https://online.mospolytech.ru/mod/assign/view.php?id=5001 отправлено в СДО [result | веб | 2026-12-03 | lab-2 — REST API/Отчёт.pdf]",
			Source{Source: "result", Chat: "веб", Ref: "https://online.mospolytech.ru/mod/assign/view.php?id=5001", Timestamp: "2026-12-03", Description: "отправлено в СДО", File: "lab-2 — REST API/Отчёт.pdf"}},
	}
	for _, c := range cases {
		got, err := parseSourceLine(c.line)
		if err != nil {
			t.Errorf("%q: %v", c.line, err)
			continue
		}
		if got != c.want {
			t.Errorf("%q:\n got %+v\nwant %+v", c.line, got, c.want)
		}
	}
	if _, err := parseSourceLine("«цитата» без метки"); err == nil {
		t.Error("без метки и не по адресу – ошибка")
	}
	if _, err := parseSourceLine("— отчёт [tg]"); err == nil {
		t.Error("без ссылки можно только результат с файлом")
	}
	if _, err := parseSourceLine("— отчёт [result]"); err == nil {
		t.Error("результат без ссылки – только с файлом")
	}
}

func TestSourcesRoundTrip(t *testing.T) {
	src := `[{"source":"tg","chat":"123-456, 123-457","ref":"https://t.me/c/1/2","timestamp":"2026-10-14-12-30","description":"перенос, срочно","extra":1},` +
		`{"source":"lk","chat":"Иванов И. И.","ref":"сдать до пятницы, обязательно","description":"срок [устно]","file":"materials/x | y.pdf"},` +
		`{"source":"lms","ref":"https://online.mospolytech.ru/course/view.php?id=1","description":""},` +
		`{"source":"result","ref":"","timestamp":"2026-12-03","description":"отчёт и исходник","file":"lab-2 — REST API/Отчёт.pdf"}]`
	v, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	txt := sourcesToText(v)
	fresh, err := parseSources(txt, nil)
	if err != nil {
		t.Fatalf("%v\n%s", err, txt)
	}
	for i := range v.Items {
		if a, b := sourceOf(v.Items[i]), sourceOf(fresh.Items[i]); a != b {
			t.Errorf("%d: %+v != %+v\nline: %s", i, a, b, strings.Split(txt, "\n")[i])
		}
	}
	kept, _ := parseSources(txt, v)
	if kept.Items[0] != v.Items[0] {
		t.Error("неизменённый источник должен остаться прежним объектом (поле extra)")
	}
	if fresh.Items[0].Get("extra") != nil {
		t.Error("новый объект не знает про extra")
	}
	// порядок полей нового объекта
	want := `{"source": "tg", "chat": "123-456, 123-457", "ref": "https://t.me/c/1/2", "timestamp": "2026-10-14-12-30", "description": "перенос, срочно"}`
	if fresh.Items[0].Compact() != want {
		t.Errorf("got %s", fresh.Items[0].Compact())
	}
}

func TestFmtTimestamp(t *testing.T) {
	for in, want := range map[string]string{"2026-10-14-12-30": "14.10 12:30", "2026-10-14": "14.10", "": "", "2026-10-14T09:05": "14.10 09:05"} {
		if got := fmtTimestamp(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func testModel(t *testing.T) *model {
	m := newModel(defaultConfig(), filepath.Join(t.TempDir(), "c.json"), false, "")
	return m
}

func TestSourceBlock(t *testing.T) {
	m := testModel(t)
	s := Source{Source: "tg", Chat: "123-456, 123-457", Ref: "https://t.me/c/1234567890/4567", Timestamp: "2026-10-14-12-30", Description: "перенос сдачи лаб 3–4 на 4 декабря", File: "materials/ЛР3-4.pdf"}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "ЛР3-4.pdf"), []byte("x"), 0o644)
	resolve := func(rel string) (string, bool) {
		p := filepath.Join(dir, filepath.Base(rel))
		_, err := os.Stat(p)
		return p, err == nil
	}
	lines := m.sourceBlock(s, resolve, 80)
	plain := make([]string, len(lines))
	for i, l := range lines {
		plain[i] = ansi.Strip(l)
	}
	want := []string{
		"ТГ 14.10 12:30 – 123-456, 123-457: https://t.me/c/1234567890/4567",
		"перенос сдачи лаб 3–4 на 4 декабря",
		"📎 materials/ЛР3-4.pdf",
	}
	for i, w := range want {
		if i >= len(plain) || strings.TrimRight(plain[i], " ") != w {
			t.Errorf("%d: %q, want %q", i, plain[i], w)
		}
	}
	if !strings.Contains(lines[0], "\x1b]8;;https://t.me/c/1234567890/4567\x1b\\") {
		t.Error("ссылка должна быть OSC 8")
	}
	if !strings.Contains(lines[2], "\x1b]8;;file://") {
		t.Error("файл – ссылка file://")
	}
	// без чата и даты, цитата, файла нет на диске
	q := m.sourceBlock(Source{Source: "lk", Ref: "пару переносят на 14:30", File: "materials/нет.pdf"}, resolve, 80)
	if got := ansi.Strip(q[0]); got != "ЛК «пару переносят на 14:30…»" {
		t.Errorf("цитата: %q", got)
	}
	if got := ansi.Strip(q[1]); !strings.Contains(got, "нет на диске") {
		t.Errorf("файл: %q", got)
	}
}

// Ширина строк с OSC 8 считается по видимому тексту, длинная ссылка
// укорачивается, а адрес остаётся целым.
func TestOSC8Width(t *testing.T) {
	m := testModel(t)
	long := "https://online.mospolytech.ru/mod/assign/view.php?id=5001&very=long&query=string&more=1"
	for _, w := range []int{30, 50, 120} {
		lines := m.sourceHead(Source{Source: "lms", Chat: "Веб-разработка", Ref: long}, w)
		for _, l := range lines {
			if lw := lipgloss.Width(l); lw > w {
				t.Errorf("w=%d: ширина %d: %q", w, lw, ansi.Strip(l))
			}
			if ansi.StringWidth(l) != lipgloss.Width(l) {
				t.Errorf("ansi и lipgloss считают по-разному")
			}
		}
		if !strings.Contains(strings.Join(lines, ""), "\x1b]8;;"+long+"\x1b\\") {
			t.Errorf("w=%d: адрес ссылки укорочен", w)
		}
	}
	// рамка lipgloss не ломает строку со ссылкой
	l := m.sourceHead(Source{Source: "tg", Ref: "https://t.me/c/1/2"}, 40)[0]
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Width(44).Render(l)
	for _, row := range strings.Split(box, "\n") {
		if lipgloss.Width(row) != 46 {
			t.Errorf("строка рамки шириной %d: %q", lipgloss.Width(row), ansi.Strip(row))
		}
	}
}

func TestBareQuote(t *testing.T) {
	for in, want := range map[string]string{
		"В СДО 6 лаб":        "В СДО 6 лаб",
		"«В СДО 6 лаб»":      "В СДО 6 лаб",
		" «В СДО 6 лаб…» ":   "В СДО 6 лаб…",
		"\"пара в 14:30\"":   "пара в 14:30",
		"„цитата“":           "цитата",
		"««двойные»»":        "двойные",
		"«начало» и «конец»": "«начало» и «конец»",
		"«»":                 "«»",
	} {
		if got := bareQuote(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	if got := quoteRef("«В СДО 6 лаб За раз 3 можно сдать»"); got != "«В СДО 6 лаб За раз 3 можно сдать…»" {
		t.Errorf("quoteRef: %q", got)
	}
}
