package main

// Открытие ссылок и файлов источников программой по умолчанию (клавиши o и f)
// и поиск папки предмета в папке документов.

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// subjectDirSep – разделитель «ключ — название» в именах папок.
const subjectDirSep = " — "

var errNoDir = errors.New("папка не найдена")

// findKeyDir ищет в parent папку с ключом key: «<key> — …» или ровно «<key>».
// Несколько папок под одним ключом – ошибка.
func findKeyDir(parent, key string) (string, error) {
	if parent == "" || key == "" {
		return "", errNoDir
	}
	entries, err := os.ReadDir(parent)
	if err != nil {
		return "", errNoDir
	}
	var found []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if name == key || strings.HasPrefix(name, key+subjectDirSep) {
			found = append(found, name)
		}
	}
	switch len(found) {
	case 0:
		return "", errNoDir
	case 1:
		return filepath.Join(parent, found[0]), nil
	}
	return "", fmt.Errorf("несколько папок с ключом %q: %s", key, strings.Join(found, ", "))
}

// groupKey – ключ предмета в subjects (предпоследний элемент пути к списку задач).
func groupKey(g *Group) string {
	if g == nil || len(g.Path) < 2 {
		return ""
	}
	return g.Path[len(g.Path)-2]
}

// resolverFor – как найти файлы источников предмета.
func (m *model) resolverFor(g *Group) fileResolver {
	docs := expandPath(m.cfg.DocumentsDir)
	key := groupKey(g)
	return func(rel string) (string, bool) {
		if rel == "" {
			return "", false
		}
		if filepath.IsAbs(rel) {
			_, err := os.Stat(rel)
			return rel, err == nil
		}
		dir, err := findKeyDir(docs, key)
		if err != nil {
			return "", false
		}
		abs := filepath.Join(dir, filepath.FromSlash(rel))
		_, err = os.Stat(abs)
		return abs, err == nil
	}
}

// lmsCourseURL – страница курса СДО или пусто.
func (m *model) lmsCourseURL(id *Node) string {
	if id == nil || id.Kind != KNumber || m.cfg.LmsURL == "" {
		return ""
	}
	return strings.TrimRight(m.cfg.LmsURL, "/") + "/course/view.php?id=" + id.Text()
}

// platform – то, от чего зависит команда открытия.
type platform struct {
	goos     string
	wsl      bool
	lookPath func(string) (string, error)
}

func currentPlatform() platform {
	p := platform{goos: runtime.GOOS, lookPath: exec.LookPath}
	if p.goos == "linux" {
		if os.Getenv("WSL_DISTRO_NAME") != "" {
			p.wsl = true
		} else if b, err := os.ReadFile("/proc/version"); err == nil && strings.Contains(strings.ToLower(string(b)), "microsoft") {
			p.wsl = true
		}
	}
	return p
}

// openCommand – чем открыть target (адрес или уже подготовленный путь).
func openCommand(p platform, target string) (string, []string) {
	switch {
	case p.wsl:
		if p.lookPath != nil {
			if _, err := p.lookPath("wslview"); err == nil {
				return "wslview", []string{target}
			}
		}
		return "explorer.exe", []string{target}
	case p.goos == "darwin":
		return "open", []string{target}
	case p.goos == "windows":
		// без cmd: «&» в адресе не ломается
		return "rundll32", []string{"url.dll,FileProtocolHandler", target}
	}
	return "xdg-open", []string{target}
}

// startDetached запускает команду, не дожидаясь её и без вывода в терминал.
// Код возврата не проверяется (explorer.exe возвращает 1 и при успехе).
var startDetached = func(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, nil, nil
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// winPath – путь файла для Windows-программ из WSL.
var winPath = func(path string) string {
	out, err := exec.Command("wslpath", "-w", path).Output()
	if err != nil {
		return path
	}
	return strings.TrimSpace(string(out))
}

func (m *model) openTarget(target string, isFile bool) {
	p := currentPlatform()
	if isFile && p.wsl {
		target = winPath(target)
	}
	name, args := openCommand(p, target)
	if err := startDetached(name, args...); err != nil {
		m.setMsg("не удалось открыть: "+err.Error(), true)
		return
	}
	m.setMsg("открываю: "+target, false)
}

// openSources – клавиши o (ссылка) и f (файл) в карточке задачи и окне предмета.
func (m *model) openSources(files bool) {
	srcs := m.cardSources()
	resolve := m.resolverFor(m.cardGroup())
	var pick []Source
	for _, s := range srcs {
		if !files || s.File != "" {
			pick = append(pick, s)
		}
	}
	if len(pick) == 0 {
		if files {
			m.setMsg("у источников нет скачанных файлов", true)
		} else {
			m.setMsg("источников нет", true)
		}
		return
	}
	open := func(s Source) {
		if files {
			abs, ok := resolve(s.File)
			if !ok {
				if abs == "" {
					abs = s.File
				}
				m.setMsg("файла нет на диске: "+abs, true)
				return
			}
			m.openTarget(abs, true)
			return
		}
		if !isURL(s.Ref) {
			m.setMsg("нет ссылки: "+quoteRef(s.Ref), true)
			return
		}
		m.openTarget(strings.TrimSpace(s.Ref), false)
	}
	if len(pick) == 1 {
		open(pick[0])
		return
	}
	title := "Открыть ссылку"
	if files {
		title = "Открыть файл"
	}
	p := &picker{title: title, help: "↑↓ выбор · enter открыть · esc отмена"}
	for _, s := range pick {
		p.items = append(p.items, sourcePickLabel(s))
		hint := s.Ref
		if files {
			hint = s.File
		} else if !isURL(hint) {
			hint = "нет ссылки"
		}
		p.hints = append(p.hints, hint)
	}
	p.onPick = func(i int) { open(pick[i]) }
	m.picker = p
}

// cardGroup – предмет открытой карточки задачи или окна предмета.
func (m *model) cardGroup() *Group {
	if g := m.groupNow(); g != nil {
		return g
	}
	if t := m.taskOf(m.detail); t != nil {
		return m.groupOfList(t.List)
	}
	return nil
}

// cardSources – источники открытой карточки: у задачи – sources, у предмета –
// источники заметок и sources.
func (m *model) cardSources() []Source {
	if m.detail == nil {
		return nil
	}
	var out []Source
	add := func(v *Node) {
		if v == nil || v.Kind != KArray {
			return
		}
		for _, it := range v.Items {
			if it.Kind != KObject {
				continue
			}
			s := sourceOf(it)
			if s.Ref != "" || s.File != "" {
				out = append(out, s)
			}
		}
	}
	if m.detailGroup != nil {
		for _, k := range noteKeys {
			add(m.detail.Get(k))
		}
	}
	for _, k := range sourceKeys {
		add(m.detail.Get(k))
	}
	return out
}

// wrapLines – текст, перенесённый по ширине.
func wrapLines(s string, width int) []string {
	if s == "" {
		return []string{""}
	}
	return strings.Split(lipgloss.NewStyle().Width(max(4, width)).Render(s), "\n")
}
