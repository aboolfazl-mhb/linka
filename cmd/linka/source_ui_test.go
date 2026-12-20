package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"testing"
)

func TestImportSourcePaste(t *testing.T) {
	for _, mouse := range []bool{false, true} {
		m := model{page: 2, w: 120, h: 30}
		m.Mouse = mouse
		m.mode = "Profile name"
		m.input = "Lab"
		_, cmd := m.Update(actionKey("Enter"))
		if m.mode != "Source" || (cmd != nil) != mouse {
			t.Fatal("source focus")
		}
		m.Update(actionKey("Enter"))
		if m.mode != "Source" {
			t.Fatal("empty submit")
		}
		url := "https://example.test/PRIVATE?a=1&b=2"
		paste := tea.KeyMsg{Type: tea.KeyRunes, Paste: true, Runes: []rune(url + "\r\n")}
		_, cmd = m.Update(paste)
		if m.input != url || strings.Contains(m.View(), "PRIVATE") || (cmd != nil) != mouse {
			t.Fatal("paste")
		}
		m.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
		if m.input != "" {
			t.Fatal("clear")
		}
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		if m.mode != "" {
			t.Fatal("cancel")
		}
		m.beginSource()
		m.Update(paste)
		_, cmd = m.Update(actionKey("Enter"))
		if cmd == nil || m.input != "" || m.mode != "" {
			t.Fatal("submit")
		}
	}
}
