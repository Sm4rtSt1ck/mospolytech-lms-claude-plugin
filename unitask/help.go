package main

// Справка «?»: все клавиши программы по экранам.

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var helpSections = []struct {
	title string
	keys  [][2]string
}{
	{"Доска", [][2]string{
		{"←↑↓→ / hjkl", "выбор колонки и задачи"},
		{"⇧←/⇧→, < >", "перенести задачу в соседнюю колонку"},
		{"1–9", "перенести в колонку с этим номером"},
		{"enter", "открыть задачу"},
		{"n / D", "новая задача / удалить задачу"},
		{"/", "поиск по всем полям, esc – сбросить"},
		{"v", "выбрать предмет"},
		{"e", "окно предмета: сведения, заметки, источники"},
		{"F2", "переименовать предмет"},
		{"t", "показывать: все / задачи / события"},
		{"c, [ ]", "семестр: выбрать, создать / соседний"},
		{"o", "сортировка: по дедлайну / как в файле"},
		{"u / r / W", "отменить / перечитать / перезаписать файл"},
		{"s / q", "настройки / выход"},
	}},
	{"Карточка задачи и окно предмета", [][2]string{
		{"↑↓", "выбор поля"},
		{"enter / e", "изменить поле (enter – сохранить, alt+enter – новая строка)"},
		{"o", "открыть ссылку источника (несколько – выбор из списка); цитату – скопировать"},
		{"f", "открыть скачанный файл источника"},
		{"y", "скопировать ссылку или цитату источника в буфер обмена"},
		{"a / d", "добавить / удалить поле"},
		{"p", "перенести задачу в другой предмет"},
		{"⇧←/⇧→", "сменить статус задачи"},
		{"PgUp/PgDn", "прокрутка окна предмета"},
		{"u", "отменить последнее изменение"},
		{"esc", "назад"},
	}},
}

func (m *model) viewHelp(h int) string {
	keyW := 0
	for _, sec := range helpSections {
		for _, k := range sec.keys {
			keyW = max(keyW, lipgloss.Width(k[0]))
		}
	}
	var lines []string
	for i, sec := range helpSections {
		if i > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, m.st.bold.Render(sec.title))
		for _, k := range sec.keys {
			lines = append(lines, "  "+m.st.accent.Render(fmt.Sprintf("%-*s", keyW, k[0]))+"  "+k[1])
		}
	}
	if len(lines) > h-2 {
		lines = lines[:max(1, h-2)]
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(m.theme.Accent).
		Padding(0, 2).Render(strings.Join(lines, "\n"))
}
