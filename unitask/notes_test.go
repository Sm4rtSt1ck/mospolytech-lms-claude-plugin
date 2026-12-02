package main

import (
	"strings"
	"testing"
)

func TestParseNoteLines(t *testing.T) {
	n, err := parseNotes(strings.Join([]string{
		"Сдача очно [lk | Иванов И. И., Петров П. П. | https://e.mospolytech.ru/#/chat/QjM1%3D | 2026-11-19]",
		"",
		"  Отчёт без титульника, листинг обязателен [tg | 123-456/Важное | пару переносят на 14:30 | 2026-10-14-12-30]",
		"Листы A4 (в отчёте)",
		"Из методички [tg | | | 2026-12-01 | materials/Методичка, ч. 1.pdf]",
		`Скобки \[в цитате\] и черта [tg | чат \| тема | цитата \[1\] | 2026-12-02]`,
	}, "\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []Source{
		{Text: "Сдача очно", Source: "lk", Chat: "Иванов И. И., Петров П. П.", Ref: "https://e.mospolytech.ru/#/chat/QjM1%3D", Timestamp: "2026-11-19"},
		{Text: "Отчёт без титульника, листинг обязателен", Source: "tg", Chat: "123-456/Важное", Ref: "пару переносят на 14:30", Timestamp: "2026-10-14-12-30"},
		{Text: "Листы A4 (в отчёте)"},
		{Text: "Из методички", Source: "tg", Timestamp: "2026-12-01", File: "materials/Методичка, ч. 1.pdf"},
		{Text: `Скобки \[в цитате\] и черта`, Source: "tg", Chat: "чат | тема", Ref: "цитата [1]", Timestamp: "2026-12-02"},
	}
	if len(n.Items) != len(want) {
		t.Fatalf("items: %d, want %d", len(n.Items), len(want))
	}
	for i, w := range want {
		if got := sourceOf(n.Items[i]); got != w {
			t.Errorf("%d:\n got %+v\nwant %+v", i, got, w)
		}
	}
	// без даты – поля timestamp нет, а не null
	if n.Items[2].Get("timestamp") != nil || n.Items[2].Get("chat") != nil {
		t.Errorf("пустые необязательные поля не пишутся: %s", n.Items[2].Compact())
	}
}

func TestNotesRoundTrip(t *testing.T) {
	src := `[{"text":"Сдача очно","source":"lk","chat":"Иванов И. И.","ref":"https://e.mospolytech.ru/#/chat/x","timestamp":"2026-11-19","seen":true},` +
		`{"text":"Квадратные [скобки] | черта","source":"tg","chat":"a, b","ref":"цитата, с запятой","timestamp":"2026-10-14-12-30","file":"materials/a b.pdf"},` +
		`{"text":"Без источника"},"строкой"]`
	v, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	txt := notesToText(v)
	back, err := parseNotes(txt, v)
	if err != nil {
		t.Fatal(err)
	}
	// неизменённые объекты – те же (с неизвестным полем seen)
	if back.Items[0] != v.Items[0] || back.Items[0].Get("seen") == nil {
		t.Errorf("неизменённая заметка должна остаться прежним объектом")
	}
	// а разбор без старых объектов даёт те же значения
	fresh, err := parseNotes(txt, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		a, b := sourceOf(v.Items[i]), sourceOf(fresh.Items[i])
		if a != b {
			t.Errorf("%d: %+v != %+v\nline: %s", i, a, b, strings.Split(txt, "\n")[i])
		}
	}
	if sourceOf(fresh.Items[3]).Text != "строкой" {
		t.Errorf("строка-заметка: %s", fresh.Items[3].Compact())
	}
	// изменённая строка – новый объект без неизвестных полей
	lines := strings.Split(txt, "\n")
	lines[0] = strings.Replace(lines[0], "Сдача очно", "Сдача только очно", 1)
	lines[3] = "" // пустая строка удаляет
	ch, err := parseNotes(strings.Join(lines, "\n"), v)
	if err != nil {
		t.Fatal(err)
	}
	if len(ch.Items) != 3 || ch.Items[0].Get("seen") != nil || sourceOf(ch.Items[0]).Text != "Сдача только очно" {
		t.Errorf("правка: %s", ch.Compact())
	}
	if e, _ := parseNotes("  \n", nil); len(e.Items) != 0 {
		t.Errorf("empty text must give []")
	}
}
