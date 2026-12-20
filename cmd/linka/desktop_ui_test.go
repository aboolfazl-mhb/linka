package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestDeskCells(t *testing.T) {
	for _, size := range [][2]int{{34, 15}, {48, 18}, {68, 20}, {80, 24}, {105, 30}, {158, 45}} {
		for _, theme := range []int{0, 5, 6} {
			m := model{w: size[0], h: size[1]}
			m.Theme = theme
			m.Mouse = true
			for _, page := range navOrder {
				m.page = page
				check := func() {
					lines := strings.Split(m.View(), "\n")
					if len(lines) > m.h {
						t.Fatal(size, page, len(lines))
					}
					for _, v := range lines {
						if ansi.StringWidth(v) > m.w {
							t.Fatal(size, page, v)
						}
					}
				}
				check()
				click := func(x, y int) {
					m.Update(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: x, Y: y})
				}
				lines := strings.Split(m.View(), "\n")
				left := max(1, (m.w-min(m.w-2, 124))/2)
				click(left+2, len(lines)-1)
				if !m.open {
					t.Fatal("actions", page, size)
				}
				check()
				m.closeDesk()
				row := 0
				if page == 0 && m.h >= 30 {
					row = 6
				}
				click(left+2, row)
				if m.menuTitle != "Workspace" {
					t.Fatal(size, page, m.menuTitle)
				}
				check()
				m.closeDesk()
				click(left+12, row)
				if m.menuTitle != "Management center" {
					t.Fatal(size, page, m.menuTitle)
				}
				check()
				m.closeDesk()
			}
		}
	}
}
func TestDeskAccessFlow(t *testing.T) {
	dir := testAccess(t)
	m := model{dir: dir, page: accessPage, w: 105, h: 30}
	m.Mouse = true
	click := func(x, y int) {
		m.Update(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: x, Y: y})
	}
	press := func(key string) {
		for x := 0; x < m.w-2; x++ {
			if _, hit := m.bar(false, m.w-2, x); hit == key {
				click(x+1, 28)
				return
			}
		}
		t.Fatal("button not found", key, m.mode)
	}
	click(32, 4)
	if m.mode != "Server name" {
		t.Fatal(m.mode)
	}
	m.input = "Studio"
	press("Enter")
	press("Right")
	press("Enter")
	press("Enter")
	press("Enter")
	if len(m.servers) != 1 || m.servers[0].Protocol != "OpenVPN UDP" {
		t.Fatal(m.servers, m.msg)
	}
	press("Enter")
	press("A")
	m.input = "Tablet"
	press("Enter")
	press("K")
	click(31, 5)
	if m.mode != "Owner" {
		t.Fatal("owner", m.mode)
	}
	m.input = "team"
	press("Enter")
	if m.reserved[0].Owner != "team" {
		t.Fatal("save", m.msg)
	}
	click(22, 0)
	press("F")
	press("A")
	m.input = "Lab"
	press("Enter")
	press("Enter")
	click(31, 3)
	if !m.marks[m.reserved[0].ID] {
		t.Fatal("membership")
	}
	press("Enter")
	press("Enter")
	if m.reserved[0].GroupName != "Lab" {
		t.Fatal(m.msg)
	}
}
func TestDeskTheme(t *testing.T) {
	m := model{w: 100, h: 25, page: 5, dir: testAccess(t)}
	m.Mouse = true
	m.Update(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: 33, Y: 3})
	if m.menuTitle != "Color theme" {
		t.Fatal(m.menuTitle)
	}
	m.Update(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: 33, Y: 3})
	if m.Theme != 2 || m.open {
		t.Fatal(m.Theme)
	}
}
