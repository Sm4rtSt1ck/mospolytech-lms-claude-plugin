package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

const progressSample = `{
  "updated": "2026-12-01",
  "semester": "2026-autumn",
  "subjects": {
    "web": {
      "name": "Веб-разработка",
      "aliases": ["веб", "web"],
      "teacher": "Иванов И.",
      "lms_course_id": 1001,
      "notes": [
        {"text": "Зачёт – только после всех ЛР", "source": "tg", "chat": "123-456/Важное", "ref": "https://t.me/c/1/2/3", "timestamp": "2026-10-07-12-00"},
        {"text": "Пара с 14:30", "source": "tg", "chat": "123-456/Важное", "ref": "пару перенесли на 14:30", "timestamp": "2026-10-14"}
      ],
      "sources": [
        {"source": "lms", "chat": "веб", "ref": "https://online.mospolytech.ru/course/view.php?id=1001", "description": "курс в СДО"}
      ],
      "read_until": {"lk": "2026-12-02"},
      "tasks": [
        {"id": "lab-2", "title": "ЛР 2 REST API", "type": "lab", "kind": "task", "deadline": null, "status": "to-do", "done_at": null, "notes": "",
         "sources": [
           {"source": "lms", "chat": "веб", "ref": "https://online.mospolytech.ru/mod/assign/view.php?id=5001", "description": "задание", "file": "lab-2 — REST API/materials/2. REST API.pdf"},
           {"source": "tg", "ref": "сдать до пятницы", "description": "срок, со слов старосты"}
         ]}
      ]
    },
    "physics": {"name": "Физика", "lms_course_id": "none", "notes": [], "tasks": [
      {"id": "t", "title": "Темы", "status": "to-do"}]}
  }
}`

func subjectModel(t *testing.T) (*model, string) {
	dir := t.TempDir()
	p := filepath.Join(dir, "progress.json")
	os.WriteFile(p, []byte(progressSample), 0o644)
	docs := filepath.Join(dir, "documents")
	mat := filepath.Join(docs, "web — Веб-разработка", "lab-2 — REST API", "materials")
	os.MkdirAll(mat, 0o755)
	os.WriteFile(filepath.Join(mat, "2. REST API.pdf"), []byte("%PDF"), 0o644)
	cfg := defaultConfig()
	cfg.DocumentsDir = docs
	m := newModel(cfg, filepath.Join(dir, "c.json"), false, p)
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 40})
	return m, docs
}

func TestSubjectWindowContent(t *testing.T) {
	m, _ := subjectModel(t)
	m.openPanel(&m.groups[0])
	v := ansi.Strip(m.View())
	t.Log("\n" + v)
	for _, want := range []string{"Веб-разработка", "веб, web", "курс 1001",
		"Заметки (2)", "Зачёт – только после всех ЛР", "ТГ 07.10 12:00 – 123-456/Важное: https://t.me/c/1/2/3",
		"«пару перенесли на 14:30…»", "Источники (1)", "курс в СДО", "lk 2026-12-02"} {
		if !strings.Contains(v, want) {
			t.Errorf("нет %q", want)
		}
	}
	if strings.Index(v, "Заметки") > strings.Index(v, "Источники (1)") || strings.Index(v, "teacher") > strings.Index(v, "Заметки") {
		t.Error("порядок: сведения, заметки, источники")
	}
	if !strings.Contains(m.View(), "\x1b]8;;https://online.mospolytech.ru/course/view.php?id=1001\x1b\\") {
		t.Error("курс СДО – ссылка")
	}
	m.closePanel()
	m.openPanel(&m.groups[1])
	if v := ansi.Strip(m.View()); !strings.Contains(v, "нет курса") {
		t.Errorf("«none» → нет курса:\n%s", v)
	}
}

func TestSubjectWindowScroll(t *testing.T) {
	m, _ := subjectModel(t)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 14})
	m.openPanel(&m.groups[0])
	v := ansi.Strip(m.View())
	if !strings.Contains(v, "↓ ещё") {
		t.Fatalf("должна быть прокрутка:\n%s", v)
	}
	press(m, "end") // не ломает ничего
	for i := 0; i < 20; i++ {
		press(m, "down")
		m.View()
	}
	if v := ansi.Strip(m.View()); !strings.Contains(v, "курс в СДО") {
		t.Errorf("прокрутка до конца должна показать источники:\n%s", v)
	}
}

func TestOpenKeys(t *testing.T) {
	m, docs := subjectModel(t)
	var calls [][]string
	old := startDetached
	startDetached = func(name string, args ...string) error {
		calls = append(calls, append([]string{name}, args...))
		return nil
	}
	defer func() { startDetached = old }()
	oldWin := winPath
	winPath = func(p string) string { return p }
	defer func() { winPath = oldWin }()
	oldPlat := currentPlatform
	currentPlatform = func() platform {
		return platform{goos: "linux", lookPath: func(n string) (string, error) { return "/usr/bin/" + n, nil }}
	}
	defer func() { currentPlatform = oldPlat }()

	m.openDetail(m.tasks[0].Node)
	press(m, "o")
	if m.picker == nil || len(m.picker.items) != 2 {
		t.Fatalf("две ссылки – выбор из списка: %+v", m.picker)
	}
	press(m, "enter")
	if len(calls) != 1 || calls[0][len(calls[0])-1] != "https://online.mospolytech.ru/mod/assign/view.php?id=5001" {
		t.Fatalf("calls: %v", calls)
	}
	var copied []string
	oldCopy := copyToClipboard
	copyToClipboard = func(s string) { copied = append(copied, s) }
	defer func() { copyToClipboard = oldCopy }()
	press(m, "o", "down", "enter")
	if len(calls) != 1 || len(copied) != 1 || strings.ContainsAny(copied[0], "«»") || !strings.Contains(m.msg, "цитата скопирована") {
		t.Errorf("цитата копируется, а не открывается: %q %q", copied, m.msg)
	}
	press(m, "y", "enter") // y – выбор из двух, первая – ссылка
	if len(copied) != 2 || copied[1] != "https://online.mospolytech.ru/mod/assign/view.php?id=5001" || len(calls) != 1 {
		t.Errorf("y копирует ссылку, не открывая: %q %v", copied, calls)
	}
	press(m, "f") // один файл – сразу
	want := filepath.Join(docs, "web — Веб-разработка", "lab-2 — REST API", "materials", "2. REST API.pdf")
	if len(calls) != 2 || calls[1][len(calls[1])-1] != want {
		t.Fatalf("файл: %v", calls)
	}
	v := ansi.Strip(m.View())
	if !strings.Contains(v, "Источники (2)") || !strings.Contains(v, "📎 lab-2 — REST API/materials/2. REST API.pdf") {
		t.Errorf("раздел «Источники» в карточке:\n%s", v)
	}
}

// A long file path (macOS temp folders, deep workspaces) gives way to the semester and subject
// labels and keeps its end, the file name.
func TestHeaderLongPath(t *testing.T) {
	m, _ := subjectModel(t)
	m.filePath = "/var/folders/" + strings.Repeat("x", 200) + "/progress.json"
	m.groupFilter = "Веб-разработка"
	h := ansi.Strip(m.header())
	for _, want := range []string{"осень 2026", "предмет: Веб-разработка", "…", "/progress.json"} {
		if !strings.Contains(h, want) {
			t.Errorf("header without %q: %s", want, h)
		}
	}
	if w := ansi.StringWidth(h); w > 110 {
		t.Errorf("header is %d cells wide in a 110-cell terminal", w)
	}
}
