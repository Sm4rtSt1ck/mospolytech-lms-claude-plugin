package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestOpenCommand(t *testing.T) {
	has := func(names ...string) func(string) (string, error) {
		return func(n string) (string, error) {
			for _, x := range names {
				if x == n {
					return "/usr/bin/" + n, nil
				}
			}
			return "", errors.New("not found")
		}
	}
	u := "https://online.mospolytech.ru/mod/assign/view.php?id=1&x=2"
	cases := []struct {
		p    platform
		name string
		args []string
	}{
		{platform{goos: "linux", lookPath: has()}, "xdg-open", []string{u}},
		{platform{goos: "linux", wsl: true, lookPath: has("wslview")}, "wslview", []string{u}},
		{platform{goos: "linux", wsl: true, lookPath: has()}, "explorer.exe", []string{u}},
		{platform{goos: "darwin"}, "open", []string{u}},
		{platform{goos: "windows"}, "rundll32", []string{"url.dll,FileProtocolHandler", u}},
	}
	for _, c := range cases {
		name, args := openCommand(c.p, u)
		if name != c.name || !reflect.DeepEqual(args, c.args) {
			t.Errorf("%+v: %s %v, want %s %v", c.p.goos, name, args, c.name, c.args)
		}
	}
}

func TestFindKeyDir(t *testing.T) {
	docs := t.TempDir()
	for _, d := range []string{"web — Веб-разработка", "webdev — Другое", "testing", "x — a", "x — b", "4321 — История"} {
		os.MkdirAll(filepath.Join(docs, d), 0o755)
	}
	os.WriteFile(filepath.Join(docs, "physics — файл, не папка"), nil, 0o644)
	cases := map[string]string{
		"web":   "web — Веб-разработка", // не webdev
		"testing":  "testing",
		"4321": "4321 — История",
	}
	for key, want := range cases {
		got, err := findKeyDir(docs, key)
		if err != nil || got != filepath.Join(docs, want) {
			t.Errorf("%s: %q %v", key, got, err)
		}
	}
	if _, err := findKeyDir(docs, "x"); err == nil || !strings.Contains(err.Error(), "несколько") {
		t.Errorf("два каталога под одним ключом – ошибка: %v", err)
	}
	for _, key := range []string{"physics", "nope", ""} {
		if _, err := findKeyDir(docs, key); err == nil {
			t.Errorf("%q: должно быть не найдено", key)
		}
	}
	// файл источника – относительно папки предмета
	os.MkdirAll(filepath.Join(docs, "web — Веб-разработка", "lab-2 — REST API", "materials"), 0o755)
	f := filepath.Join(docs, "web — Веб-разработка", "lab-2 — REST API", "materials", "2. REST API.pdf")
	os.WriteFile(f, []byte("%PDF"), 0o644)
	m := testModel(t)
	m.cfg.DocumentsDir = docs
	resolve := m.resolverFor(&Group{Path: []string{"subjects", "web", "tasks"}})
	if abs, ok := resolve("lab-2 — REST API/materials/2. REST API.pdf"); !ok || abs != f {
		t.Errorf("resolve: %q %v", abs, ok)
	}
	if _, ok := resolve("materials/нет.pdf"); ok {
		t.Error("несуществующий файл")
	}
}

func TestSetDocs(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "u", "config.json")
	if err := setDocsPath(cfgPath, "/docs"); err != nil { // создаёт конфиг
		t.Fatal(err)
	}
	c, ok, _ := loadConfig(cfgPath)
	if !ok || c.DocumentsDir != "/docs" || c.LmsURL != defaultLmsURL {
		t.Fatalf("%+v", c)
	}
	c.Theme, c.FilePath = "light", "/p.json"
	saveConfig(cfgPath, c)
	if err := setDocsPath(cfgPath, "/other"); err != nil {
		t.Fatal(err)
	}
	c, _, _ = loadConfig(cfgPath)
	if c.DocumentsDir != "/other" || c.Theme != "light" || c.FilePath != "/p.json" {
		t.Fatalf("остальные поля должны сохраниться: %+v", c)
	}
}
