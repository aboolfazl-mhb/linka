package main

import (
	"app/linka/internal/mesh"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"path/filepath"
	"strings"
	"time"
)

type meshState struct {
	actionSheet
	counts map[string][3]int
	operations
	wirePanel
	rosterState
	nets      []mesh.Network
	pick      int
	draft     mesh.Network
	meshError string
}

func (m *model) reloadMesh() {
	m.rosterState = rosterState{}
	s, e := mesh.Open(filepath.Dir(m.dir))
	if e == nil {
		defer s.Close()
		m.nets, e = s.List()
		if e == nil {
			m.counts, e = s.Counts()
		}
	}
	if e != nil {
		m.meshError = e.Error()
		return
	}
	m.meshError = ""
	m.pick = max(0, min(m.pick, len(m.nets)-1))
}
func (m *model) meshKey(v tea.KeyMsg) bool {
	if m.mode == "" && v.Type == tea.KeyRunes && len(v.Runes) == 1 && (m.page == 7 || v.String() == "M") {
		if v.String() == "M" && m.page != 5 {
			m.page = 7
			m.focus = false
			m.reloadMesh()
			return true
		}
		v.Runes = []rune(strings.ToLower(v.String()))
	}
	if m.rosterKey(v) {
		return true
	}
	k := v.String()
	if strings.HasPrefix(m.mode, "Mesh ") {
		m.msg = ""
		switch k {
		case "esc":
			m.mode = ""
			m.input = ""
		case "backspace":
			r := []rune(m.input)
			if len(r) > 0 {
				m.input = string(r[:len(r)-1])
			}
		case "enter":
			switch m.mode {
			case "Mesh name":
				if strings.TrimSpace(m.input) == "" {
					m.msg = "Name required"
					return true
				}
				m.draft.Name = strings.TrimSpace(m.input)
				m.mode = "Mesh CIDR"
				m.input = m.draft.CIDR
				return true
			case "Mesh CIDR":
				m.draft.CIDR = strings.TrimSpace(m.input)
				m.mode = "Mesh description"
				m.input = m.draft.Description
				return true
			case "Mesh delete":
				if m.input != m.draft.Name {
					m.msg = "Type the exact network name"
					return true
				}
			}
			s, e := mesh.Open(filepath.Dir(m.dir))
			if e == nil {
				if m.mode == "Mesh delete" {
					e = s.Delete(m.draft)
				} else {
					m.draft.Description = m.input
					var n mesh.Network
					n, e = s.Save(m.draft)
					if e == nil {
						m.draft = n
					}
				}
				s.Close()
			}
			if e != nil {
				m.msg = e.Error()
				if m.mode != "Mesh delete" {
					m.mode = "Mesh name"
					m.input = m.draft.Name
				}
				return true
			}
			m.msg = "Network saved"
			if m.mode == "Mesh delete" {
				m.msg = "Network deleted"
			}
			m.notice = time.Now().Add(4 * time.Second)
			m.mode = ""
			m.input = ""
			m.reloadMesh()
			for j, n := range m.nets {
				if n.ID == m.draft.ID {
					m.pick = j
				}
			}
		default:
			if v.Type == tea.KeyRunes || v.Type == tea.KeySpace {
				m.input += clean(string(v.Runes))
			}
		}
		return true
	}
	if m.mode != "" {
		return false
	}
	if k == "m" && m.page != 5 {
		m.page = 7
		m.focus = false
		m.reloadMesh()
		return true
	}
	if m.page != 7 {
		return false
	}
	switch k {
	case "up", "k":
		m.pick = max(0, m.pick-1)
	case "down", "j":
		m.pick = max(0, min(m.pick+1, len(m.nets)-1))
	case "r":
		m.reloadMesh()
	case "a":
		m.draft = mesh.Network{}
		m.mode = "Mesh name"
		m.input = ""
	case "s":
		return true
	case "e", "x":
		if len(m.nets) == 0 {
			return true
		}
		m.draft = m.nets[m.pick]
		m.mode = "Mesh name"
		m.input = m.draft.Name
		if k == "x" {
			m.mode = "Mesh delete"
			m.input = ""
		}
	default:
		return false
	}
	m.msg = ""
	return true
}
func (m model) meshCard(h, w int) []string {
	if m.group != "" {
		return m.rosterCard(h, w)
	}
	u := m.ui()
	inner := w - 4
	var rows []string
	if m.mode == "Invitation" || m.mode == "Joining" {
		rows = []string{u.accent("Join a private network"), u.divider(inner), "Paste a trusted invitation.", "The link stays hidden.", "", u.muted("Requires a unique subnet.")}
		if m.mode == "Joining" {
			rows = append(rows, u.info("Connecting…"))
		}
	} else if m.meshError != "" && m.mode == "" {
		rows = []string{u.danger(m.meshError)}
	} else if m.mode == "Mesh delete" {
		rows = []string{u.danger("Delete local network?"), m.draft.Name, m.draft.ID, m.draft.CIDR, "", "Type its name to confirm."}
	} else if strings.HasPrefix(m.mode, "Mesh ") {
		rows = []string{u.accent("Network details"), u.divider(inner)}
		for i, key := range []string{"Mesh name", "Mesh CIDR", "Mesh description"} {
			value := []string{m.draft.Name, m.draft.CIDR, m.draft.Description}[i]
			label := []string{"Name", "Subnet", "Note"}[i]
			if key == m.mode {
				rows = append(rows, u.selectRow(u.pair("› "+label, m.input, inner), inner))
			} else {
				rows = append(rows, u.kv(label, value, inner))
			}
		}
		rows = append(rows, "", u.muted("Private IPv4 · 10.77.0.0/24"), "Note is optional")
	} else if len(m.nets) == 0 {
		rows = []string{"", u.accent("Create a private network"), "A   New network", "", "Choose a name and a private", "IPv4 range, e.g. 10.77.0.0/24.", "", "Shift+J  Join by invitation", "Y  Host a relay"}
	} else {
		n := m.nets[m.pick]
		limit := max(1, h-9)
		start := max(0, m.pick-limit+1)
		for j := start; j < min(len(m.nets), start+limit); j++ {
			v := m.nets[j]
			row := u.pair("  "+v.Name, u.subtle(v.CIDR), inner)
			if j == m.pick {
				row = u.selectRow(u.pair("› "+v.Name, v.CIDR, inner), inner)
			}
			rows = append(rows, row)
		}
		c := m.counts[n.ID]
		rows = append(rows, u.divider(inner), u.pair(u.accent(n.Name), u.muted(n.ID), inner))
		if h >= 17 {
			rows = append(rows, u.subtle(n.Description))
		}
		if inner >= 40 && len(rows)+5 <= h-2 {
			width := (inner - 2) / 3
			card := func(title string, count, width int) []string {
				return u.card(title, "", []string{u.bold(fmt.Sprint(count))}, 3, width, false)
			}
			rows = append(rows, hjoin(hjoin(card("Members", c[0], width), card("Devices", c[1], width)), card("Keys", c[2], inner-2-width*2))...)
		} else {
			rows = append(rows, u.pair("Members", u.bold(fmt.Sprint(c[0])), inner), u.pair("Devices", u.bold(fmt.Sprint(c[1])), inner), u.pair("Keys", u.info(fmt.Sprint(c[2])), inner))
		}

		if len(rows)+3 <= h-2 {
			next := "H  Check network health"
			if c[0] == 0 {
				next = "Enter → A   Add first member"
			} else if c[1] == 0 {
				next = "Open member → A   Add device"
			} else if c[2] == 0 {
				next = "Open device → T   Set up keys"
			}
			rows = append(rows, "", u.accent(next), u.divider(inner))
		}
		if len(rows)+4 <= h-2 {
			rows = append(rows, u.pair(u.keycap("H", "Health"), u.muted("Status & traffic"), inner), u.pair(u.keycap("Shift+J", "Join"), u.muted("Use an invitation"), inner), u.pair(u.keycap("Y", "Host relay"), u.muted("Connect two peers"), inner))

		}

	}
	return u.card("Networks", fmt.Sprintf("%d / %d", min(m.pick+1, len(m.nets)), len(m.nets)), rows, h, w, true)
}
