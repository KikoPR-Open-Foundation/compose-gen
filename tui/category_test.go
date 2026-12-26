package tui

import (
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	tea "github.com/charmbracelet/bubbletea"
)

func TestLoadCategories(t *testing.T) {
	source := fstest.MapFS{
		"templates/a.yml": {Data: []byte("name: A\ncategory: Frontend\nservices: {image: test}\n")},
		"templates/b.yml": {Data: []byte("name: B\ncategory: Database\nservices: {image: test}\n")},
		"templates/c.yml": {Data: []byte("name: C\ncategory: Frontend\nservices: {image: test}\n")},
		"templates/d.yml": {Data: []byte("name: D\nservices: {image: test}\n")},
		"templates/e.yml": {Data: []byte("name: E\ncategory: '  '\nservices: {image: test}\n")},
	}
	items, err := LoadServices(source)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, item := range items {
		got = append(got, item.Category+":"+item.Key)
	}
	want := []string{"Database:b", "Frontend:a", "Frontend:c", "Other:d", "Other:e"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestCategoryNavigation(t *testing.T) {
	m := Model{services: []ServiceItem{{Key: "db", Label: "DB service", Category: "Database"}, {Key: "fe", Label: "FE service", Category: "Frontend"}}, width: 80, height: 24}
	view := m.View()
	if !(strings.Index(view, "Database") >= 0 && strings.Index(view, "Database") < strings.Index(view, "DB service") && strings.Index(view, "DB service") < strings.Index(view, "Frontend") && strings.Index(view, "Frontend") < strings.Index(view, "FE service")) {
		t.Fatalf("incorrect group rendering: %s", view)
	}
	key := func(k tea.KeyMsg) { updated, _ := m.Update(k); m = updated.(Model) }
	key(tea.KeyMsg{Type: tea.KeyDown})
	if m.cursor != 1 {
		t.Fatal("down did not move to next service")
	}
	key(tea.KeyMsg{Type: tea.KeySpace})
	if !m.services[1].Selected || m.services[0].Selected {
		t.Fatal("space toggled wrong item")
	}
	key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	if m.cursor != 0 {
		t.Fatal("k did not move to previous service")
	}
	key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	if len(m.getSelectedServices()) != 2 {
		t.Fatal("select all failed")
	}
	key(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	if len(m.getSelectedServices()) != 0 {
		t.Fatal("deselect all failed")
	}
}
