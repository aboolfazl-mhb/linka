package main

import (
	"app/linka/internal/mesh"
	tea "github.com/charmbracelet/bubbletea"
	"path/filepath"
	"testing"
)

func TestMeshSwitches(t *testing.T) {
	root := t.TempDir()
	s, e := mesh.Open(root)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	n, e := s.Save(mesh.Network{Name: "QA", CIDR: "10.88.66.0/24"})
	if e != nil {
		t.Fatal(e)
	}
	m := model{dir: filepath.Join(root, "profiles")}
	key := func(k string) {
		v := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		if k == "enter" {
			v.Type = tea.KeyEnter
		}
		if k == "space" {
			v.Type = tea.KeySpace
		}
		if !m.meshKey(v) {
			t.Fatal("unhandled", k)
		}
	}
	for _, k := range []string{"M", "enter", "A", "Alpha", "enter", "A", "Zulu", "enter", "S"} {
		key(k)
	}
	check := func(id string, i int, name string, on bool) mesh.Entry {
		t.Helper()
		a, e := s.Entries(id)
		if e != nil || len(a) <= i || a[i].Name != name || a[i].Enabled != on {
			t.Fatal(a, e)
		}
		return a[i]
	}
	z := check(n.ID, 1, "Zulu", false)
	check(n.ID, 0, "Alpha", true)
	for _, k := range []string{"space", "enter", "A", "Phone", "enter", "enter"} {
		key(k)
	}
	check(z.ID, 0, "Phone", false)
	key("s")
	check(z.ID, 0, "Phone", true)
	key("b")
	key("S")
	check(n.ID, 1, "Zulu", false)
	key("enter")
	m.w = 80
	m.h = 24
	if !m.meshClick(75, 3, 78) {
		t.Fatal("mouse")
	}
	check(z.ID, 0, "Phone", false)
	m.meshClick(75, 3, 78)
	check(z.ID, 0, "Phone", true)
	if m.entries[0].Status() != "member disabled" {
		t.Fatal(m.entries)
	}
}
