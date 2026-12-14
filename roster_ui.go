package main

import (
	"app/linka/internal/mesh"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"path/filepath"
	"strings"
)

type rosterState struct {
	group, member, label, owner string
	entries                     []mesh.Entry
	cursor                      int
	target                      mesh.Entry
	warning                     string
}

func (m model) parentID() string {
	if m.member != "" {
		return m.member
	}
	return m.group
}
func (m *model) rosterAction(op string) {
	id := m.target.ID
	if op == "" && len(m.entries) > 0 {
		id = m.entries[m.cursor].ID
	}
	s, e := mesh.Open(filepath.Dir(m.dir))
	if e == nil {
		defer s.Close()
		if op != "" {
			e = s.Change(m.parentID(), op, m.target)
		}
		if e == nil {
			m.entries, e = s.Entries(m.parentID())
		}
	}
	m.warning = ""
	if e != nil {
		m.warning = e.Error()
		return
	}
	for i, v := range m.entries {
		if (op == "add" && v.Name == strings.TrimSpace(m.target.Name)) || (op != "add" && v.ID == id) {
			m.cursor = i
			break
		}
	}
	m.cursor = min(m.cursor, max(0, len(m.entries)-1))
	m.mode = ""
	m.input = ""
}
func (m *model) rosterKey(v tea.KeyMsg) bool {
	k := v.String()
	if strings.HasPrefix(m.mode, "Roster ") {
		switch k {
		case "esc":
			m.mode = ""
			m.input = ""
			m.warning = ""
		case "backspace":
			r := []rune(m.input)
			if len(r) > 0 {
				m.input = string(r[:len(r)-1])
			}
		case "enter":
			op := strings.TrimPrefix(m.mode, "Roster ")
			if op == "access" {
				if strings.TrimSpace(m.input) == "" {
					m.warning = "Enter all, none or a service list"
					return true
				}
				s, e := mesh.Open(filepath.Dir(m.dir))
				if e == nil {
					_, e = s.Access(m.target.ID, strings.ToLower(strings.TrimSpace(m.input)))
					s.Close()
				}
				if e != nil {
					m.warning = e.Error()
					return true
				}
				m.mode = ""
				m.input = ""
				m.rosterAction("")
				return true
			}
			if op == "delete" {
				if m.input != m.target.Name {
					m.warning = "Type exact name to confirm"
					return true
				}
			} else {
				m.target.Name = m.input
			}
			m.rosterAction(op)
		default:
			if v.Type == tea.KeyRunes || v.Type == tea.KeySpace {
				m.input += clean(string(v.Runes))
			}
		}
		return true
	}
	if m.page != 7 || m.mode != "" {
		return false
	}
	if m.group == "" {
		if k != "u" && k != "enter" && k != "right" {
			return false
		}
		if len(m.nets) > 0 {
			n := m.nets[m.pick]
			m.rosterState = rosterState{group: n.ID, label: n.Name}
			m.rosterAction("")
		}
		return true
	}
	m.warning = ""
	m.msg = ""
	if k == " " || v.Type == tea.KeySpace || (k == "enter" && m.member != "") {
		k = "s"
	}
	switch k {
	case "esc", "left", "b":
		if m.member != "" {
			m.target.ID = m.member
			m.member = ""
			m.entries = nil
			m.cursor = 0
			m.rosterAction("")
		} else {
			m.rosterState = rosterState{}
			m.reloadMesh()
		}
	case "l":
		if m.member == "" && len(m.entries) > 0 {
			m.target = m.entries[m.cursor]
			s, e := mesh.Open(filepath.Dir(m.dir))
			if e == nil {
				m.input, e = s.Access(m.target.ID, "")
				s.Close()
			}
			if e != nil {
				m.warning = e.Error()
				return true
			}
			m.mode = "Roster access"
		}
	case "up", "k":
		m.cursor = max(0, m.cursor-1)
	case "down", "j":
		m.cursor = max(0, min(m.cursor+1, len(m.entries)-1))
	case "a":
		m.target = mesh.Entry{}
		m.mode = "Roster add"
		m.input = ""
	case "r":
		m.rosterAction("")
	case "enter", "right", "e", "x", "s":
		if len(m.entries) == 0 {
			return true
		}
		m.target = m.entries[m.cursor]
		switch k {
		case "enter", "right":
			if m.member == "" {
				m.owner = m.target.Name
				m.member = m.target.ID
				m.entries = nil
				m.cursor = 0
				m.rosterAction("")
			}
		case "e":
			m.mode = "Roster rename"
			m.input = m.target.Name
		case "x":
			m.mode = "Roster delete"
			m.input = ""
		case "s":
			if m.target.Enabled {
				m.rosterAction("disable")
			} else {
				m.rosterAction("enable")
			}
		}
	default:
		return false
	}
	return true
}
func (m model) rosterCard(h, w int) []string {
	u := m.ui()
	title := "Members"
	path := m.label
	hint := "Enter Devices · L Access · Esc Back"
	if m.member != "" {
		title = "Devices"
		path += " / " + m.owner
		hint = "Enter Toggle · Esc Back"
	}
	rows := []string{u.accent(path)}
	if m.warning != "" {
		rows = append(rows, u.danger(m.warning))
	}
	if m.mode == "Roster access" {
		rows = append(rows, m.target.Name, "Inbound services on this host", "all / none / icmp,tcp:443,udp:53", "Backspace to edit · Enter Save")
	} else if m.mode == "Roster delete" {
		rows = append(rows, u.danger("Type name to delete"), m.target.Name, m.target.ID)
	} else {
		limit := max(1, h-9)
		start := max(0, m.cursor-limit+1)
		for i := start; i < min(start+limit, len(m.entries)); i++ {
			v := m.entries[i]
			st := u.muted("○ OFF")
			if v.Enabled && !v.ParentEnabled {
				st = u.danger("ON · member OFF")
			}
			if v.Status() == "enabled" {
				st = u.success("● ON")
			}
			row := u.pair("  "+v.Name, v.IP+"  "+st, w-4)
			if i == m.cursor {
				row = u.selectRow(u.pair("› "+v.Name, v.IP+"  "+ansi.Strip(st), w-4), w-4)
			}
			rows = append(rows, row)
		}
		if len(m.entries) == 0 {
			if m.member == "" {
				rows = append(rows, "", u.accent("No members yet"), "A   Add the first member", "L   Set their access policy")
			} else {
				rows = append(rows, "", u.accent("No devices yet"), "A   Register a device", "T   Configure WireGuard")
			}
		} else {
			rows = append(rows, u.divider(w-4), m.entries[m.cursor].ID)
		}
		if len(m.entries) > 0 {
			rows = append(rows, hint)
			if m.member != "" {
				rows = append(rows, u.keys(w-4, [2]string{"T", "WireGuard"}, [2]string{"S", "Toggle"}))
			}
		}
	}
	return u.card(title, fmt.Sprint(len(m.entries)), rows, h, w, true)
}

func (m *model) meshClick(x, y, w int) bool {
	if m.page != 7 || m.mode != "" {
		return false
	}
	side := 0
	if w >= 66 {
		side = 22
	}
	left := max(1, (m.w-w)/2) + side + 2
	right := left + w - side - 4
	if x < left || x >= right {
		return false
	}
	limit := max(1, min(28, m.h-4)-9)
	if m.group == "" {
		j := y - 2
		if j < 0 || j >= limit {
			return true
		}
		i := max(0, m.pick-limit+1) + j
		if i < len(m.nets) {
			m.pick = i
			m.rosterKey(tea.KeyMsg{Type: tea.KeyEnter})
		}
		return true
	}
	j := y - 3
	if m.warning != "" {
		j--
	}
	if j < 0 || j >= limit {
		return true
	}
	i := max(0, m.cursor-limit+1) + j
	if i >= len(m.entries) {
		return true
	}
	m.cursor = i
	if x >= right-4 {
		m.rosterKey(tea.KeyMsg{Type: tea.KeySpace})
	} else if m.member == "" {
		m.rosterKey(tea.KeyMsg{Type: tea.KeyEnter})
	}
	return true
}
