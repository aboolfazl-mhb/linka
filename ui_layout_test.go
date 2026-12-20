package main

import (
	"app/linka/internal/mesh"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"os"
	"strings"
	"testing"
)

func TestTerminalLayouts(t *testing.T) {
	for _, size := range [][2]int{{34, 15}, {48, 18}, {68, 20}, {80, 24}, {96, 26}, {120, 32}, {160, 45}} {
		for theme := range themes {
			m := model{w: size[0], h: size[1], sample: sample{state: "active"}}
			m.Theme = theme
			m.nets = []mesh.Network{{ID: "LNK-1234567890123456", Name: "Studio", CIDR: "10.77.0.0/24", Description: "Development"}}
			check := func() {
				v := m.View()
				a := strings.Split(v, "\n")
				if len(a) > m.h {
					t.Fatalf("height %d %v page %d", len(a), size, m.page)
				}
				for _, line := range a {
					if ansi.StringWidth(line) > m.w {
						t.Fatalf("width %v page %d %q", size, m.page, line)
					}
				}
			}
			for i := 0; i <= otherPage; i++ {
				m.page = i
				check()
				m.open = true
				check()
				m.open = false
			}
			if theme == 0 && m.w == 80 && os.Getenv("PREVIEW") != "" {
				fmt.Println(ansi.Strip(m.View()))
			}
			m.group = "id"
			m.label = "Studio"
			m.entries = []mesh.Entry{{Name: "Ali", Enabled: true, ParentEnabled: true}}
			check()
			m.member = "owner"
			m.owner = "Ali"
			check()
			m.wireID = "test"
			m.wireName = "Device"
			check()
			for _, s := range []string{"Health", "Relay", "Via"} {
				m.ops = s
				check()
			}
			for _, s := range []string{"Invitation", "Relay ticket", "Source"} {
				m.input = "Secret-test-value"
				m.mode = s
				check()
				if strings.Contains(m.View(), m.input) {
					t.Fatal("visible input", s)
				}
			}
		}
	}
}
func TestMenu(t *testing.T) {
	m := model{w: 80, h: 24, page: 7}
	m.Mouse = true
	m.Update(actionKey("?"))
	if !m.open {
		t.Fatal("menu closed")
	}
	m.Update(actionKey("Enter"))
	if m.mode != "Mesh name" {
		t.Fatal(m.mode)
	}
	m.Update(actionKey("Esc"))
	m.Update(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: 3, Y: len(strings.Split(m.View(), "\n")) - 1})
	if !m.open {
		t.Fatal("mouse menu")
	}
	m.Update(actionKey("Esc"))
	m.cursor = 2
	m.toolCursor = 4
	m.panel = "Palette"
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != 2 {
		t.Fatal("selection moved")
	}
}
func TestActionClicks(t *testing.T) {
	m := model{w: 80, h: 24, page: 7}
	m.Mouse = true
	click := func(x, y int) {
		m.Update(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: x, Y: y})
	}
	click(15, len(strings.Split(m.View(), "\n"))-1)
	if m.mode != "Mesh name" {
		t.Fatal("footer", m.mode)
	}
	m.Update(actionKey("Esc"))
	m.Update(actionKey("?"))
	click(20, 2)
	if m.mode != "Invitation" {
		t.Fatal("sheet", m.mode)
	}
}
