package main

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"net"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const routingPage = 11

type routeView struct {
	vipRoute
	State   string
	Traffic string
}
type routingUI struct {
	routePos, choicePos int
	choose              bool
	candidates          []item
	editing             string
}
type routeAuth struct {
	op, id string
	err    error
}

func routeViews(stats bool) []routeView {
	plan, _ := loadRoutes()
	rows := make([]routeView, 0, len(plan))
	if len(plan) == 0 {
		return nil
	}
	devices, _ := net.Interfaces()
	live := map[string]bool{}
	for _, dev := range devices {
		live[dev.Name] = true
	}
	for _, v := range plan {
		r := routeView{vipRoute: v, State: "OFF", Traffic: "—"}
		if live[v.name()] {
			r.State = "CHECK"
			if !stats {
				r.State = "UP"
			} else if s, ok := v.counters(); ok {
				r.State = "UP"
				r.Traffic = "↓ " + volume(s.DownloadTotal) + "  ↑ " + volume(s.UploadTotal)
			}
		}
		rows = append(rows, r)
	}
	return rows
}
func (m *model) routeNotice(s string) { m.msg = s; m.notice = time.Now().Add(7 * time.Second) }
func (m *model) routeAction(args ...string) tea.Cmd {
	m.busy = true
	m.msg = "Working…"
	m.notice = time.Time{}
	return func() tea.Msg {
		c := exec.Command("/proc/self/exe", append([]string{"routing"}, args...)...)
		b, e := c.CombinedOutput()
		s := strings.TrimSpace(clean(string(b)))
		if e != nil {
			return result("Failed · " + s)
		}
		return result(s)
	}
}
func (m *model) routingKey(v tea.KeyMsg) (bool, tea.Cmd) {
	k := v.String()
	if m.mode != "" {
		m.msg = ""
		switch k {
		case "esc":
			m.mode = ""
			m.input = ""
		case "backspace":
			if r := []rune(m.input); len(r) > 0 {
				m.input = string(r[:len(r)-1])
			}
		case "ctrl+u":
			m.input = ""
		case "enter":
			op := map[string]string{"Virtual IP": "add", "Change IP": "ip", "Linux user": "user", "App executable": "app", "Mesh peer": "mesh", "Type REMOVE": "remove"}[m.mode]
			x := strings.TrimSpace(m.input)
			if op == "add" {
				m.routePos = len(m.routes)
			}
			if op == "remove" && x != "REMOVE" {
				m.msg = "Type REMOVE to confirm"
				return true, nil
			}
			if x == "" {
				m.msg = "Enter a value"
				return true, nil
			}
			m.mode = ""
			m.input = ""
			m.choose = false
			m.msg = ""
			return true, m.routeAction(op, m.editing, x)
		default:
			if (v.Type == tea.KeyRunes || v.Type == tea.KeySpace) && len(m.input) < 256 {
				m.input += clean(string(v.Runes))
			}
		}
		return true, nil
	}
	k = strings.ToLower(k)
	if m.choose {
		switch k {
		case "esc", "left":
			m.choose = false
		case "up", "k":
			m.choicePos = max(0, m.choicePos-1)
		case "down", "j":
			m.choicePos = min(len(m.candidates)-1, m.choicePos+1)
		case "enter":
			if len(m.candidates) == 0 {
				return true, nil
			}
			m.editing = m.candidates[m.choicePos].name
			plan, e := loadRoutes()
			if e != nil {
				m.routeNotice("Failed · " + e.Error())
				return true, nil
			}
			used, e := unavailable(m.dir, plan)
			if e != nil {
				m.routeNotice("Failed · " + e.Error())
				return true, nil
			}
			m.input = nextVIP(used)
			m.mode = "Virtual IP"
			m.msg = ""
		}
		return true, nil
	}
	rows := m.routes
	m.routePos = max(0, min(m.routePos, len(rows)-1))
	switch k {
	case "tab", "shift+tab", "q", "esc", "left", "ctrl+p", "m":
		return false, nil
	case "up", "k", "down", "j":
		if !m.focus {
			return false, nil
		}
		d := 1
		if k == "up" || k == "k" {
			d = -1
		}
		m.routePos = max(0, min(len(rows)-1, m.routePos+d))
	case "b":
		return true, m.routeAction("assign-all")
	case "a":
		m.candidates = nil
		for _, it := range m.items {
			found := false
			for _, r := range rows {
				if it.name == r.Profile {
					found = true
					break
				}
			}
			if !found && routingOutbound(m.dir, it.name) != nil {
				m.candidates = append(m.candidates, it)
			}
		}
		if len(m.candidates) == 0 {
			m.routeNotice("Import a new proxy or VPN profile first")
			return true, nil
		}
		m.choicePos = 0
		m.choose = true
		m.focus = true
		m.msg = ""
	case "enter", "right":
		m.focus = true
	case "s", "e", "u", "p", "g", "x", "h", "l":
		if len(rows) == 0 {
			return true, nil
		}
		r := rows[m.routePos]
		m.editing = r.Profile
		m.msg = ""
		if k == "s" {
			op := "start"
			if r.State != "OFF" {
				op = "stop"
			}
			return true, tea.ExecProcess(exec.Command("/usr/bin/sudo", "-v"), func(e error) tea.Msg { return routeAuth{op, r.Profile, e} })
		}
		if k == "h" {
			return true, m.routeAction("test", r.Profile)
		}
		if k == "l" {
			if r.App == "" || r.State != "UP" {
				m.routeNotice("Set an app with P, then start with S")
				return true, nil
			}
			return true, tea.ExecProcess(exec.Command("/proc/self/exe", "routing", "launch", r.Profile), func(e error) tea.Msg {
				if e != nil {
					return result("Failed · App exited with an error")
				}
				return result("App closed")
			})
		}
		if r.State != "OFF" {
			m.routeNotice("Stop this route with S before editing")
			return true, nil
		}
		m.input = ""
		switch k {
		case "e":
			m.mode = "Change IP"
			m.input = r.IP
		case "u":
			m.mode = "Linux user"
			m.input = r.User
		case "p":
			m.mode = "App executable"
			m.input = r.App
		case "g":
			m.mode = "Mesh peer"
			m.input = r.Peer
		case "x":
			m.mode = "Type REMOVE"
		}
	}
	return true, nil
}
func (m model) routingCard(h, w int) []string {
	u := m.ui()
	in := w - 4
	var rows []string
	if m.choose {
		rows = append(rows, u.accent("Choose a VPN or proxy profile"), u.divider(in))
		limit := max(1, h-4)
		for i := max(0, m.choicePos-limit+1); i < len(m.candidates) && len(rows) < h-2; i++ {
			it := m.candidates[i]
			if i == m.choicePos {
				rows = append(rows, u.selectRow(u.pair("▸ "+m.title(it.title), it.kind, in), in))
			} else {
				rows = append(rows, u.pair("  "+u.text(m.title(it.title)), u.tag(it.kind, u.p.Info), in))
			}
		}
		return u.card("New virtual IP", fmt.Sprintf("%d/%d", m.choicePos+1, len(m.candidates)), rows, h, w, true)
	}
	if len(m.routes) == 0 {
		rows = []string{
			u.accent("Virtual IP Routing on Ubuntu"),
			u.muted("Bind isolated local IPs to any imported VPN or proxy."),
			"",
			u.pair(u.keycap("A", "Assign IP"), u.muted("Pick an imported VPN or proxy"), in),
			u.pair(u.keycap("B", "Assign all"), u.muted("Auto-assign all eligible profiles"), in),
			u.pair(u.keycap("S", "Start / Stop"), u.muted("Bring virtual interface up or down"), in),
			u.pair(u.keycap("H", "Test exit"), u.muted("Verify public exit IP"), in),
			"",
			u.muted("Each virtual IP gets its own HTTP/SOCKS listener on :17890."),
		}
		return u.card("Routing", "0 routes", rows, h, w, true)
	}
	pos := min(m.routePos, len(m.routes)-1)
	r := m.routes[pos]
	rows = append(rows, u.pair(u.muted("  Virtual IP       Profile"), u.muted("State"), in))
	limit := max(1, h-12)
	for i := max(0, pos-limit+1); i < len(m.routes) && len(rows) <= limit; i++ {
		x := m.routes[i]
		display := x.Profile
		if in >= 36 {
			for _, it := range m.items {
				if it.name == x.Profile && it.title != it.name {
					display += "  " + m.title(it.title)
					break
				}
			}
		}
		if i == pos {
			label := fmt.Sprintf("%-16s %s", x.IP, display)
			rows = append(rows, u.selectRow(u.pair("▸ "+label, x.State, in), in))
			continue
		}
		ipPad := fmt.Sprintf("%-16s", x.IP)
		st := u.muted("○ OFF")
		switch x.State {
		case "UP":
			st = u.success("● UP")
		case "CHECK":
			st = u.warning("▲ CHECK")
		}
		rows = append(rows, u.pair("  "+u.info(ipPad)+" "+u.text(display), st, in))
	}
	rows = append(rows,
		u.divider(in),
		u.kv("HTTP / SOCKS", u.info(r.IP+":17890"), in),
		u.kv("Session", u.bold(r.Traffic), in),
	)
	val := func(s string) string {
		if s == "" {
			return u.muted("—")
		}
		return u.text(s)
	}
	app := r.App
	if app != "" {
		app = filepath.Base(app)
	}
	peer := r.Peer
	if peer != "" {
		peer += fmt.Sprintf(" · TCP %d", r.MeshPort)
	}
	rows = append(rows,
		u.kv("Linux user  (U)", val(r.User), in),
		u.kv("App · launch  (P/L)", val(app), in),
		u.kv("Mesh peer  (G)", val(peer), in),
		u.muted("User & app: public IPv4 TCP except 22/53 · Private/IPv6/UDP untouched"),
	)
	return u.card("Routing", fmt.Sprintf("%d / %d", pos+1, len(m.routes)), rows, h, w, true)
}
