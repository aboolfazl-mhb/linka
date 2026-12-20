package main

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	l "github.com/charmbracelet/lipgloss"
	"strings"
)

type actionSheet struct {
	desktopUI
	open       bool
	index      int
	toolCursor int
	scroll     int
}
type shortcut struct{ key, label string }

func (m model) actions() []shortcut {
	if m.menuTitle != "" {
		return m.menuEntries
	}
	var a []shortcut
	add := func(pairs string) {
		for _, part := range strings.Split(pairs, "|") {
			key, label, _ := strings.Cut(part, " ")
			a = append(a, shortcut{key, label})
		}
	}
	if m.page == sitesPage {
		add("Enter Choose server|Esc Back")
		return a
	}
	if m.page == accessPage {
		if m.securityOpen {
			if m.securityEvents {
				add("V Devices|Esc Clients")
			} else {
				add("Up Previous device|Down Next device|U Owner|L Device and session limits|T Device hours|G Group hours|X Enable or disable device|V Audit log|D Disconnect|R Refresh|Esc Clients")
			}
			return a
		}
		if m.clientsOpen && !m.groupOpen && !m.clientDetail && len(m.reserved) == 0 {
			add("A Reserve IP|F Groups|K Security|Esc Servers")
			return a
		}
		if !m.clientsOpen && len(m.servers) == 0 {
			add("A Create server|R Refresh")
			return a
		}
		for _, p := range m.accessHints() {
			a = append(a, shortcut{p[0], p[1]})
			if p[0] == "O" {
				add("D Disconnect")
				if len(m.servers) > 0 && m.servers[m.serverPos].Protocol == "WireGuard" {
					add("G Show QR code")
				}
			}
		}
		return a
	}
	if m.page == routingPage {
		if m.choose {
			add("Enter Assign IP|Esc Back")
			return a
		}
		add("A Add virtual IP|B Assign all profiles|E Change IP|Enter Focus routes|S Start or stop|U Linux user|P Set application|L Launch application|G Mesh device|H Test exit IP|X Remove mapping|Tab Next page|Esc Back")
		return a
	}
	if m.page == 7 {
		switch {
		case m.ops == "Usage":
			add("A Compare|D Devices|W Week|M Month|L Budget|C CSV export|P Previous period|N Next period|T Today|R Refresh")
		case m.ops == "History":
			add("P Previous day|N Next day|T Today|R Refresh")
		case m.ops == "Health":
			add("R Refresh health")
		case m.ops == "Via":
			if len(m.clients) > 0 {
				add("Enter Use selected device")
			}
		case m.ops == "Relay":
			if m.server == nil {
				add("Enter Start relay")
			} else {
				if m.tickets[1] != "" {
					add("1 Show first ticket|2 Show second ticket")
				}
				add("D Stop relay")
			}
		case m.wireID != "":
			if m.wireLocal {
				if m.wireRunning == m.wireID {
					add("D Stop tunnel")
				} else if m.wireJob == nil {
					add("Enter Start tunnel")
				}
			} else if m.wirePub == "" {
				add("G Generate local key|P Add remote peer|I Invite device")
			} else {
				if m.viaID == m.wireID {
					add("D Stop relay tunnel")
				} else if m.wireJob == nil {
					add("V Connect via relay")
				}
				add("P Edit remote peer|F Forget remote peer")
			}
			add("R Reload identity")
		case m.group != "":
			if m.member == "" {
				if len(m.entries) > 0 {
					add("Enter Open devices|L Access policy")
				}
				add("A Add member")
			} else {
				if len(m.entries) > 0 {
					add("T WireGuard settings")
				}
				add("A Add device")
			}
			if len(m.entries) > 0 {
				if m.entries[m.cursor].Enabled {
					add("S Disable selected")
				} else {
					add("S Enable selected")
				}
				add("E Rename|X Delete")
			}
			add("R Refresh")
		default:
			if len(m.nets) > 0 {
				add("Enter Open members|H Network health|U Usage reports|B History|N Notifications")
			}
			add("A Create network|Shift+J Join by invitation|Y Relay host")
			if len(m.nets) > 0 {
				add("E Edit network|X Delete network")
			}
			add("R Refresh|Ctrl+P Command palette")
		}
		add("Esc Back")
		return a
	}
	switch m.page {
	case 0:
		add("Enter VPN|D Disconnect|M Mesh networks|I IP details|Z Mask IP|U Refresh IP|S Smart mode|V System TUN|H Test connection|W Speed test|Y Traffic insights|N Notifications")
	case vpnPage:
		add("Enter Open category|A Import profile")
	case v2rayPage, proxyPage, otherPage:
		if m.focus {
			add("Enter Toggle connection|F Favorite|X Mark for comparison|C Compare marked|H Test selected")
		} else {
			add("Enter Focus profile list")
		}
		add("/ Search profiles|R Sort|* Favorites only|T Refresh latency|A Import profile")
	case 2:
		add("Enter Import profile")
	case 3:
		add("Y Traffic insights|W Speed test")
	case 4:
		add("N Notifications")
	case 5:
		add(":admin Management center|:theme Choose theme|Enter Next theme|G Logo|B Animations|M Mouse support|V System TUN")
	case 6:
		add("A Add subscription|Up Previous|Down Next")
		if len(m.feeds) > 0 {
			add("Enter View profiles|U Refresh subscription|I Update interval|E Edit URL|N Rename|X Delete")
		}
	}
	add("Ctrl+P Command palette|Tab Next page|Esc Back")
	return a
}
func actionKey(key string) tea.KeyMsg {
	if t, ok := map[string]tea.KeyType{"Up": tea.KeyUp, "Down": tea.KeyDown, "Left": tea.KeyLeft, "Right": tea.KeyRight, "Space": tea.KeySpace, "Ctrl+U": tea.KeyCtrlU, "Enter": tea.KeyEnter, "Tab": tea.KeyTab, "Esc": tea.KeyEsc, "Ctrl+P": tea.KeyCtrlP}[key]; ok {
		return tea.KeyMsg{Type: t}
	}
	if key == "Shift+J" {
		key = "J"
	} else {
		key = strings.ToLower(key)
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
}
func (m model) sheetBounds() (int, int, int, int) {
	w := min(60, m.w-2)
	h := min(m.h-3, len(m.actions())+2)
	return w, h, max(1, (m.w-w)/2), max(0, m.index-h+3)
}
func (m model) sheetView() string {
	u := m.ui()
	a := m.actions()
	w, h, left, start := m.sheetBounds()
	inner := w - 4
	var rows []string
	for i := start; i < min(start+h-2, len(a)); i++ {
		if m.Mouse || m.menuTitle != "" {
			label := "  " + a[i].label
			if i == m.index {
				rows = append(rows, u.selectRow(u.pair("▸ "+a[i].label, "›", inner), inner))
			} else {
				text := u.text(label)
				switch {
				case a[i].key == "X" || a[i].key == ":end" || a[i].key == ":quit" || a[i].key == "B":
					text = u.danger(label)
				case a[i].key == "A" || a[i].key == "S" || strings.HasPrefix(a[i].key, ":run "):
					text = u.success(label)
				case a[i].key == ":close" || a[i].key == "Esc":
					text = u.muted(label)
				case a[i].key == ":admin" || a[i].key == ":theme":
					text = u.info(label)
				}
				rows = append(rows, u.pair(text, u.muted("›"), inner))
			}
			continue
		}
		if i == m.index {
			rows = append(rows, u.selectRow(u.pair("▸ "+a[i].label, a[i].key, inner), inner))
		} else {
			rows = append(rows, u.pair("  "+u.text(a[i].label), u.tag(a[i].key, u.p.Accent), inner))
		}
	}
	title := m.menuTitle
	if title == "" {
		title = "Actions"
	}
	lines := u.card(title, fmt.Sprintf("%d / %d", m.index+1, len(a)), rows, h, w, true)
	footer := u.keys(w, [2]string{"↑↓", "Move"}, [2]string{"Enter", "Run"}, [2]string{"Esc", "Close"})
	if m.Mouse {
		footer = u.accent("  ‹ Close") + "  " + u.muted("Click a row to select")
	}
	lines = append(lines, fit(footer, w))
	pad := strings.Repeat(" ", left)
	for i := range lines {
		lines[i] = pad + lines[i]
	}
	return strings.Join(lines, "\n")
}
func (m *model) sheetKey(k string) (tea.Model, tea.Cmd) {
	a := m.actions()
	m.index = min(m.index, len(a)-1)
	switch k {
	case "q", "esc", "?", "f1":
		m.closeDesk()
	case "down", "j":
		m.index = (m.index + 1) % len(a)
	case "up", "k":
		m.index = (m.index + len(a) - 1) % len(a)
	case "enter":
		return m.deskRun(a[m.index])
	}
	return m, nil
}
func (m *model) clickMenu(v tea.MouseMsg) (bool, tea.Cmd) {
	if !m.Mouse || m.mode != "" || m.panel != "" || m.busy || m.reveal != 0 || m.w < 34 || m.h < 15 {
		return false, nil
	}
	if m.open {
		if v.Button == tea.MouseButtonWheelDown {
			m.sheetKey("down")
		} else if v.Button == tea.MouseButtonWheelUp {
			m.sheetKey("up")
		} else if v.Button == tea.MouseButtonLeft && v.Action == tea.MouseActionPress {
			w, h, left, start := m.sheetBounds()
			if v.Y < 1 || v.Y >= h-1 || v.X < left || v.X >= left+w {
				m.closeDesk()
			} else if i := start + v.Y - 1; i < len(m.actions()) {
				m.index = i
				_, cmd := m.sheetKey("enter")
				return true, cmd
			}
		}
		return true, nil
	}
	if v.Button == tea.MouseButtonLeft && v.Action == tea.MouseActionPress {
		w := min(124, m.w-2)
		left := max(1, (m.w-w)/2)
		var hints [][2]string
		lines := strings.Split(m.render(&hints), "\n")
		if v.Y == len(lines)-1 {
			for _, hint := range hints {
				span := l.Width(m.ui().keycap(hint[0], hint[1]))
				if left+span > max(1, (m.w-w)/2)+w {
					break
				}
				if v.X >= left && v.X < left+span {
					key := hint[0]
					if key == "↑↓" {
						return true, nil
					}
					if key == "↵" {
						key = "Enter"
					}
					_, cmd := m.Update(actionKey(key))
					return true, cmd
				}
				left += span + 2
			}
			return true, nil
		}
		if m.page == 7 && m.group == "" && m.ops == "" && v.Y >= 0 && v.Y < len(lines)-2 {
			for _, p := range [][2]string{{"H", "Health"}, {"Y", "Host relay"}, {"Shift+J", "Join"}} {
				tag := m.ui().keycap(p[0], p[1])
				idx := strings.Index(lines[v.Y], tag)
				if idx < 0 {
					continue
				}
				x := l.Width(lines[v.Y][:idx])
				if v.X >= x && v.X < x+l.Width(tag) {
					_, cmd := m.Update(actionKey(p[0]))
					return true, cmd
				}
			}
		}
	}
	return false, nil
}
func (m model) meshPath() string {
	path := "Mesh"
	if m.group != "" {
		path += " › " + m.label
		if m.member != "" {
			path += " › " + m.owner
		}
	}
	if m.wireID != "" {
		path += " › " + m.wireName
	}
	if m.ops != "" {
		path += " › " + m.ops
	}
	return path
}
func (m model) meshHints() [][2]string {
	var out [][2]string
	for _, a := range m.actions() {
		label := strings.Fields(a.label)[0]
		if a.key == "H" {
			label = "Health"
		}
		if a.key == "Enter" && m.ops == "" && m.wireID == "" {
			if m.group == "" {
				label = "Members"
			} else {
				label = "Devices"
			}
		}
		out = append(out, [2]string{a.key, label})
	}
	return out
}
