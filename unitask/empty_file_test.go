package main

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// A fresh progress.json (the plugin's skeleton) has no subjects and no tasks to copy fields from:
// subjects and tasks are still created, in the plugin's format.
func TestEmptyFileSubjectAndTask(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "progress.json")
	os.WriteFile(p, []byte(`{"updated": "2026-12-01", "semester": "2026-autumn", "subjects": {}}`), 0o644)
	m := newModel(defaultConfig(), filepath.Join(dir, "c.json"), false, p)
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 40})

	_ = m.View()
	m.openSubjectPicker()
	_ = m.View()
	if m.picker == nil || m.picker.onAdd == nil {
		t.Fatalf("subject picker without «+ новый предмет…»: %q", m.msg)
	}
	m.picker.onAdd()
	m.picker = nil
	if m.prompt == nil {
		t.Fatalf("no name prompt: %q", m.msg)
	}
	m.prompt.onOK("Веб-разработка")
	m.prompt = nil

	subj := m.root.Get("subjects").Get("veb-razrabotka")
	if subj == nil || subj.Get("name").Text() != "Веб-разработка" || subj.Get("tasks") == nil || subj.Get("notes") == nil {
		t.Fatalf("subject not created in the plugin's format: %s", m.root.Marshal())
	}
	if len(m.groups) != 1 || m.groupFilter != "Веб-разработка" {
		t.Fatalf("empty subject not shown: groups %d, filter %q", len(m.groups), m.groupFilter)
	}

	_ = m.View()
	m.startNewTask()
	_ = m.View()
	tasks := subj.Get("tasks").Items
	if len(tasks) != 1 {
		t.Fatalf("task not created: %q, %s", m.msg, m.root.Marshal())
	}
	n := tasks[0]
	for _, k := range []string{"id", "title", "type", "kind", "deadline", "status", "done_at", "notes", "sources"} {
		if n.Get(k) == nil {
			t.Errorf("new task has no %q: %s", k, n.Marshal())
		}
	}
	if n.Get("id").Text() != "new-1" || n.Get("status").Text() != "to-do" || n.Get("sources").Kind != KArray {
		t.Errorf("new task fields: %s", n.Marshal())
	}

	// reloaded from disk, the empty-subject file still shows the subject
	os.WriteFile(p, []byte(`{"semester": "2026-autumn", "subjects": {"web": {"name": "Веб", "tasks": []}}}`), 0o644)
	m2 := newModel(defaultConfig(), filepath.Join(dir, "c.json"), false, p)
	if len(m2.groups) != 1 {
		t.Fatalf("subject without tasks not found: %d groups", len(m2.groups))
	}
}
