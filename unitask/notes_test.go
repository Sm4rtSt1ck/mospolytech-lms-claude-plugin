package main

import "testing"

func TestParseNotes(t *testing.T) {
	n := parseNotes("Посещение лекций не обязательно [ЛК, Петрова, 2026-11-19]\n\n  Отчёт без титульника [чат группы, со слов студентов]\nЛисты A4 (в отчёте)\nДата без источника [2026-12-01]\n")
	want := [][3]string{
		{"Посещение лекций не обязательно", "ЛК, Петрова", "2026-11-19"},
		{"Отчёт без титульника", "чат группы, со слов студентов", ""},
		{"Листы A4 (в отчёте)", "", ""},
		{"Дата без источника", "", "2026-12-01"},
	}
	if len(n.Items) != len(want) {
		t.Fatalf("items: %d, want %d", len(n.Items), len(want))
	}
	for i, w := range want {
		text, source, date := noteParts(n.Items[i])
		if text != w[0] || source != w[1] || date != w[2] {
			t.Errorf("%d: got %q %q %q, want %q", i, text, source, date, w)
		}
	}
	if n.Items[2].Get("date").Kind != KNull {
		t.Errorf("empty date must be null")
	}
}

func TestNotesRoundTrip(t *testing.T) {
	src := `[{"text":"Сдача очно","source":"ЛК, Петрова","date":"2026-11-19"},{"text":"Без источника","source":"","date":null},"строкой"]`
	v, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	back := parseNotes(notesToText(v))
	want, _ := Parse([]byte(`[{"text":"Сдача очно","source":"ЛК, Петрова","date":"2026-11-19"},{"text":"Без источника","source":"","date":null},{"text":"строкой","source":"","date":null}]`))
	if got := back.Compact(); got != want.Compact() {
		t.Errorf("got %s\nwant %s", got, want.Compact())
	}
	if len(parseNotes("  \n").Items) != 0 {
		t.Errorf("empty text must give []")
	}
}
