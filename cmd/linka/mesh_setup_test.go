package main

import (
	"app/linka/internal/mesh"
	tea "github.com/charmbracelet/bubbletea"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewNetworkUI(t *testing.T) {
	root := t.TempDir()
	m := model{w: 95, h: 26, dir: filepath.Join(root, "profiles")}
	press := func(k string) { m.Update(actionKey(k)) }
	typeText := func(s string) { m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}) }
	press("M")
	press("A")
	typeText("Office")
	press("Enter")
	if m.mode != "Mesh review" || !strings.Contains(m.View(), "Reserved IP") {
		t.Fatal(m.mode, m.View())
	}
	press("Esc")
	m.reloadMesh()
	if len(m.nets) != 0 {
		t.Fatal("cancel saved")
	}
	press("A")
	typeText("Office")
	press("Enter")
	press("Enter")
	if len(m.nets) != 1 || !m.wireLocal || m.wirePub == "" || m.wireJob != nil || m.wireIP == "" {
		t.Fatal(m.mode, m.msg, m.View())
	}
	s, err := mesh.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	health, err := s.Health(m.group)
	if err != nil || health.Members != 1 || health.Devices != 1 || health.Local != 1 || health.Up != 0 {
		t.Fatal(health, err)
	}
	press("Enter")
	if m.mode != "UDP port" || m.input == "" || m.msg != "" {
		t.Fatal("missing start flow")
	}
	press("Esc")
	press("Esc")
	press("Esc")
	press("Esc")
	press("A")
	typeText("office")
	press("Enter")
	if m.mode != "Mesh name" || m.msg == "" {
		t.Fatal("duplicate accepted", m.mode)
	}
	press("Esc")
	press("A")
	typeText("Lab")
	press("Enter")
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	press("Enter")
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	typeText("LabVM")
	press("Enter")
	if m.mode != "Mesh CIDR" {
		t.Fatal(m.mode)
	}
	press("Enter")
	typeText("Practice")
	press("Enter")
	press("Enter")
	if m.wireName != "LabVM" || m.draft.Description != "Practice" || len(m.nets) != 2 {
		t.Fatal(m.mode, m.msg, m.View())
	}
}
