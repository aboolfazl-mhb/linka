package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	l "github.com/charmbracelet/lipgloss"
)

type desktopUI struct {
	menuTitle   string
	menuEntries []shortcut
	resumeArgs  []string
}

var deskPages = []string{"Dashboard", "VPN", "Import", "Statistics", "Logs", "Settings", "Subscriptions", "Mesh", "", "", "", "Routing", "Access Server", "Private Services"}

func (m *model) deskMenu(title string, entries []shortcut) {
	m.open = true
	m.index = 0
	m.menuTitle = title
	m.menuEntries = entries
}
func (m *model) closeDesk() {
	m.menuTitle = ""
	m.menuEntries = nil
	m.open = false
	m.index = 0
}
func (m model) toolbar(top bool) []shortcut {
	if m.mode != "" {
		if top {
			return nil
		}
		a := []shortcut{{"Enter", "Confirm"}, {"Esc", "Cancel"}}
		switch m.mode {
		case "Protocol":
			a = append(a, shortcut{"Left", "Previous"}, shortcut{"Right", "Next"})
		case "Mesh review":
			a = append(a, shortcut{"Tab", "Customize"})
		case "Client exit":
			a = append(a, shortcut{"Up", "↑"}, shortcut{"Down", "↓"}, shortcut{"Ctrl+U", "Clear"})
		default:
			a = append(a, shortcut{"Ctrl+U", "Clear"})
		}
		return a
	}
	if top {
		return []shortcut{{":nav", "≡ Menu"}, {":admin", "Manage"}, {"Esc", "‹ Back"}}
	}
	a := []shortcut{{"?", "Actions"}}
	for _, b := range m.actions() {
		if b.key == "Esc" || b.key == "Tab" || b.key == "Ctrl+P" || b.key == "↑↓" {
			continue
		}
		a = append(a, b)
	}
	return a
}

// Drawing and hit testing use the same cell widths, including Unicode labels.
func (m model) bar(top bool, w, x int) (string, string) {
	u := m.ui()
	line := ""
	hit := ""
	for i, b := range m.toolbar(top) {
		label := " " + b.label + " "
		bg, fg := u.p.PillBg, u.p.Text
		switch {
		case i == 0:
			bg, fg = u.p.Accent, u.p.PillBg
		case b.key == "X" || (b.key == "B" && m.clientsOpen) || b.key == "D":
			fg = u.p.Danger
		case b.key == "A" || b.key == "S" || b.key == "Enter":
			fg = u.p.Success
		case b.key == ":admin" || b.key == "K" || b.key == "F" || b.key == "E":
			fg = u.p.Info
		case b.key == "Esc" || b.key == "Ctrl+U":
			fg = u.p.Subtle
		}
		part := "[" + b.label + "]"
		if u.color {
			part = l.NewStyle().Bold(true).Foreground(fg).Background(bg).Render(label)
		}
		start := l.Width(line)
		if start > 0 {
			start++
		}
		end := start + l.Width(part)
		if end > w {
			break
		}
		if x >= start && x < end {
			hit = b.key
		}
		if start > 0 {
			line += " "
		}
		line += part
	}
	return line, hit
}
func (m model) topbar(w int, badges []string) string {
	line, _ := m.bar(true, w, -1)
	u := m.ui()
	name := deskPages[navOrder[navIndex(m.page)]]
	if m.page == accessPage {
		switch {
		case m.servicesOpen:
			name = "Private Services"
		case m.securityOpen:
			name = "Security"
		case m.groupOpen:
			name = "Groups"
		case m.clientsOpen:
			name = "Clients"
		}
	}
	if l.Width(line)+len(name)+14 <= w {
		line += "   " + u.accent("◈ LINKA") + u.muted(" › ") + u.bold(name)
	} else if l.Width(line)+len(name)+9 <= w {
		line += "  " + u.accent("LINKA") + " " + u.bold(name)
	}
	right := strings.Join(badges, " ")
	if l.Width(line)+l.Width(right)+2 > w {
		return line
	}
	return u.pair(line, right, w)
}
func (m *model) deskRun(b shortcut) (tea.Model, tea.Cmd) {
	k := b.key
	if k == "M" && m.page == 5 && m.Mouse {
		m.deskMenu("Disable mouse? M restores it", []shortcut{{":close", "Keep mouse enabled"}, {":mouseoff", "Use keyboard only"}})
		return m, nil
	}
	if k == "Ctrl+U" && m.mode == "Source" {
		return m, m.sourceKey(actionKey(k))
	}
	if k == "Ctrl+U" && m.mode != "" {
		m.input = ""
		m.msg = ""
		return m, nil
	}
	switch k {
	case ":theme":
		var entries []shortcut
		for i, name := range themes {
			if i == m.Theme {
				name += "   ✓"
			}
			entries = append(entries, shortcut{fmt.Sprintf(":theme%d", i), name})
		}
		m.deskMenu("Color theme", entries)
	case ":reports":
		m.deskMenu("Security reports", []shortcut{{":export --csv", "Export CSV"}, {":export --json", "Export JSON"}})
	case ":nav":
		if m.ops != "" || m.wireID != "" {
			m.deskMenu("Mesh session", []shortcut{{"Esc", "Back to Mesh"}, {":admin", "Management center"}, {":close", "Close menu"}})
			return m, nil
		}
		var a []shortcut
		for _, id := range navOrder {
			if id == sitesPage {
				a = append(a, shortcut{":sites", deskPages[id]})
				continue
			}
			a = append(a, shortcut{fmt.Sprintf(":page%d", id), deskPages[id]})
		}
		a = append(a, shortcut{":admin", "Management center"}, shortcut{":quit", "Quit LINKA"})
		m.deskMenu("Workspace", a)
	case ":sites":
		m.closeDesk()
		m.scroll = 0
		m.goPage(accessPage)
		m.focus = true
		m.details = false
		if len(m.servers) == 0 {
			m.msg = "Create a server plan first"
			return m, nil
		}
		var choices []shortcut
		for _, server := range m.servers {
			choices = append(choices, shortcut{fmt.Sprintf(":sites-%d", server.ID), server.Name + "  ·  " + server.Protocol})
		}
		m.page = sitesPage
		m.focus = false
		m.deskMenu("Services · choose server", choices)
	case ":mouseoff":
		m.closeDesk()
		return m.Update(actionKey("M"))
	case ":quit":
		m.deskMenu("Quit LINKA?", []shortcut{{":close", "Cancel"}, {":end", "Quit and close local sessions"}})
	case ":end":
		return m, tea.Quit
	case ":close":
		m.closeDesk()
	case ":admin":
		a := []shortcut{{":run maintenance backup", "Create encrypted backup"}, {":copies", "Restore a snapshot"}, {":run maintenance status", "Scheduled tasks"}, {":timers", "Manage automation"}, {":run maintenance check", "Check for updates"}, {":ask maintenance update", "Install latest update"}, {":ask maintenance rollback --confirm", "Revert application version"}, {":export --csv", "Export security log · CSV"}, {":export --json", "Export security log · JSON"}, {":close", "Back"}}
		m.deskMenu("Management center", a)
	case ":timers":
		var a []shortcut
		for _, s := range []string{"backup", "recover", "update"} {
			for _, op := range []string{"enable", "disable"} {
				a = append(a, shortcut{":run maintenance " + op + " " + s, strings.ToUpper(op[:1]) + op[1:] + " automatic " + s})
			}
		}
		m.deskMenu("Automation", append(a, shortcut{":admin", "Back"}))
	case ":copies":
		var a []shortcut
		home, _ := os.UserHomeDir()
		paths, _ := filepath.Glob(filepath.Join(home, ".local/state/linka-maint/snapshot-*.lka"))
		sort.Sort(sort.Reverse(sort.StringSlice(paths)))
		for _, p := range paths {
			if st, e := os.Stat(p); e == nil {
				a = append(a, shortcut{":ask maintenance restore " + filepath.Base(p) + " --confirm", fmt.Sprintf("%s   %s", st.ModTime().Format("02 Jan 2006  15:04:05"), volume(st.Size()))})
			}
		}
		title := "Restore · select backup"
		if len(a) == 0 {
			title = "No backups yet"
		}
		m.deskMenu(title, append(a, shortcut{":admin", "Back"}))
	default:
		if strings.HasPrefix(k, ":sites-") {
			var id int64
			fmt.Sscanf(k, ":sites-%d", &id)
			m.closeDesk()
			m.page = accessPage
			m.focus = true
			m.fromSites = true
			m.reloadAccess(id)
			if len(m.servers) > 0 && m.servers[m.serverPos].ID == id {
				return m.Update(actionKey("W"))
			}
			m.msg = "Server changed, please reload"
		} else if strings.HasPrefix(k, ":theme") {
			fmt.Sscanf(k, ":theme%d", &m.Theme)
			m.savePrefs()
			m.closeDesk()
		} else if strings.HasPrefix(k, ":page") {
			var id int
			fmt.Sscanf(k, ":page%d", &id)
			m.closeDesk()
			m.scroll = 0
			m.goPage(id)
			m.focus = id == vpnPage || id == routingPage || id == accessPage
			m.details = false
			if id == 7 {
				m.reloadMesh()
			}
		} else if strings.HasPrefix(k, ":ask ") {
			title := "Confirm · " + b.label
			label := "Confirm changes"
			if strings.Contains(k, " restore ") {
				title = "Replace settings and exit?"
				label = "Restore " + b.label
			}
			m.deskMenu(title, []shortcut{{":admin", "Cancel"}, {strings.Replace(k, ":ask ", ":run ", 1), label}})
		} else if strings.HasPrefix(k, ":run ") || strings.HasPrefix(k, ":export ") {
			args := strings.Fields(k)[1:]
			if len(args) > 1 && args[1] == "restore" {
				m.resumeArgs = args
				return m, tea.Quit
			}
			m.closeDesk()
			m.panel = "Management"
			m.lines = []string{"Running…"}
			m.toolCursor = 0
			m.busy = true
			return m, func() tea.Msg {
				exe, e := os.Executable()
				if e != nil {
					return deskResult{e.Error()}
				}
				if strings.HasPrefix(k, ":export ") {
					home, _ := os.UserHomeDir()
					dir := filepath.Join(home, ".config/linka/exports")
					if e = os.MkdirAll(dir, 0700); e != nil {
						return deskResult{e.Error()}
					}
					f, e := os.CreateTemp(dir, "security-*."+strings.TrimPrefix(args[0], "--"))
					if e != nil {
						return deskResult{e.Error()}
					}
					cmd := exec.Command(exe, "security", args[0])
					cmd.Stdout = f
					e = cmd.Run()
					end := f.Close()
					if e != nil || end != nil {
						os.Remove(f.Name())
						return deskResult{"FAIL   Could not export log"}
					}
					return deskResult{"OK   Export saved\n" + f.Name()}
				}
				raw, e := exec.Command(exe, args...).CombinedOutput()
				if e != nil {
					return deskResult{"FAIL   " + strings.TrimSpace(string(raw))}
				}
				return deskResult{"OK   " + b.label + "\n" + strings.TrimSpace(string(raw))}
			}
		} else {
			m.closeDesk()
			return m.Update(actionKey(k))
		}
	}
	return m, nil
}

type deskResult struct{ message string }

func (m *model) desktopClick(v tea.MouseMsg) (bool, tea.Cmd) {
	if !m.Mouse || m.w < 34 || m.h < 15 || m.open {
		return false, nil
	}
	press := v.Button == tea.MouseButtonLeft && v.Action == tea.MouseActionPress
	if m.qrView != "" || m.reveal != 0 {
		if press {
			m.qrView = ""
			m.reveal = 0
		}
		return true, nil
	}
	if m.busy {
		return true, nil
	}
	if v.Button == tea.MouseButtonWheelUp || v.Button == tea.MouseButtonWheelDown {
		key := "Down"
		if v.Button == tea.MouseButtonWheelUp {
			key = "Up"
		}
		_, cmd := m.Update(actionKey(key))
		return true, cmd
	}
	if !press {
		return false, nil
	}
	if m.panel != "" {
		h := min(max(10, m.h-6), 28)
		top := max(0, (m.h-h-3)/3)
		w := min(m.w-4, 88)
		left := max(1, (m.w-w)/2)
		if v.Y <= top || v.Y >= top+h+1 || v.X < left || v.X >= left+w {
			m.panel = ""
			return true, nil
		}
		if m.panel == "Palette" {
			i := v.Y - top - 4
			if i >= 0 && i < h-4 {
				i += max(0, m.toolCursor-(h-4)+1)
				if i < len(m.choices()) {
					m.toolCursor = i
					return true, m.panelKey(actionKey("Enter"))
				}
			}
		}
		return true, nil
	}
	w := min(124, m.w-2)
	x := v.X - max(1, (m.w-w)/2)
	offset := 0
	if !m.HideLogo && m.page == 0 && w >= 46 && m.h >= 30 {
		offset = 6
	}
	h := min(28, m.h-4-offset)
	if v.Y == offset && m.mode == "" || v.Y == offset+h+2 {
		_, k := m.bar(v.Y == offset, w, x)
		if k != "" {
			_, cmd := m.deskRun(shortcut{key: k})
			return true, cmd
		}
		return true, nil
	}
	if x < 0 || x >= w {
		return true, nil
	}
	if w >= 66 && x < sidebarWidth+1 {
		return false, nil
	}
	y := v.Y - offset - 2
	if y < 0 || y >= h-2 {
		return true, nil
	}
	pick := func(pos *int, n, header, limit int) bool {
		row := y - header
		i := max(0, *pos-limit+1) + row
		if row < 0 || row >= limit || i >= n {
			return false
		}
		*pos = i
		return true
	}
	if y == h-3 || m.scroll > 0 {
		lines := strings.Split(m.View(), "\n")
		if v.Y < len(lines) && y == h-3 {
			if strings.Contains(lines[v.Y], "PgDn  More") {
				m.scroll += max(1, h-3)
				return true, nil
			}
			if strings.Contains(lines[v.Y], "PgUp  Top") {
				m.scroll = 0
				return true, nil
			}
		}
		if m.scroll > 0 {
			return true, nil
		}
	}
	if m.mode == "Client exit" {
		pick(&m.exitPos, len(m.exitMatches()), 3, max(1, h-9))
		return true, nil
	}
	if m.mode != "" {
		return true, nil
	}
	switch {
	case m.page == 5:
		key := map[int]string{1: ":theme", 2: "G", 3: "B", 4: "M", 7: "V", 8: ":admin", 9: ":reports"}[y]
		if key != "" {
			_, cmd := m.deskRun(shortcut{key: key})
			return true, cmd
		}
	case m.page == 2 && y >= 1 && y <= 6:
		_, cmd := m.Update(actionKey("Enter"))
		return true, cmd
	case profilePage(m.page):
		header := 2
		if h >= 12 {
			header++
		}
		if pick(&m.pos, len(m.visible()), header, max(1, h-2-header)) {
			m.focus = true
		}
	case m.page == routingPage:
		if m.choose {
			pick(&m.choicePos, len(m.candidates), 2, max(1, h-4))
		} else if pick(&m.routePos, len(m.routes), 1, max(1, h-12)) {
			m.focus = true
		}
	case m.page == accessPage:
		switch {
		case m.servicesOpen:
			if m.webPicking {
				if pick(&m.webWho, len(m.subjects), 2, max(1, h-8)) {
					_, cmd := m.Update(actionKey("Space"))
					return true, cmd
				}
			} else {
				pick(&m.webPos, len(m.sites), 2, max(1, h-11))
			}
		case m.securityOpen:
			if !m.securityEvents && len(m.reserved) > 0 {
				if key := map[int]string{3: "U", 4: "L", 5: "T", 6: "G", 7: "X", 8: "V"}[y]; key != "" {
					_, cmd := m.Update(actionKey(key))
					return true, cmd
				}
			}
		case m.clientDetail:
		case m.groupPick:
			if pick(&m.memberPos, len(m.reserved), 1, max(1, h-12)) {
				_, cmd := m.Update(actionKey("Space"))
				return true, cmd
			}
		case m.groupOpen:
			pick(&m.groupPos, len(m.groups), 1, max(1, h-12))
		case m.clientsOpen:
			if pick(&m.clientPos, len(m.reserved), 3, max(1, h-10)) {
				m.refreshClients()
			}
		default:
			if len(m.servers) == 0 && y == 2 {
				_, cmd := m.Update(actionKey("A"))
				return true, cmd
			}
			if pick(&m.serverPos, len(m.servers), 0, max(1, h-11)) {
				m.focus = true
			}
		}
	default:
		return false, nil
	}
	return true, nil
}

func (m model) settingsRows(width int) []string {
	u := m.ui()
	row := func(name, value string) string { return u.pair(u.text("  "+name), value+u.muted("  › "), width) }
	themeVal := u.accent(themes[m.Theme])
	if width >= 54 && u.color {
		themeVal = u.swatches() + "  " + themeVal
	}
	return []string{
		u.accent("  ◈ APPEARANCE"),
		row("Theme", themeVal),
		row("Logo", u.togglePill(!m.HideLogo)),
		row("Motion", u.togglePill(!m.NoMotion)),
		row("Mouse", u.togglePill(m.Mouse)),
		u.divider(width),
		u.accent("  ⚙ SYSTEM"),
		row("System tunnel", u.togglePill(m.tun)),
		row("Backups & updates", u.tag("Manage", u.p.Info)),
		row("Activity reports", u.tag("Export", u.p.Secondary)),
		u.divider(width),
		u.kv("  Flag renderer", u.info(m.flags), width),
		u.kv("  LINKA", u.muted("v"+version), width),
	}
}

func (m model) securityRowsView(w int) []string {
	u := m.ui()
	c := m.reserved[m.clientPos]
	a := m.book.Clients[c.ID]
	in := w - 4
	row := func(name, value string) string {
		val := u.info(value)
		if value == "" || value == "-" {
			val = u.muted("—")
		}
		return u.pair(u.text("  "+name), val+u.muted("  › "), in)
	}
	caps := "Unlimited"
	if c.Devices > 0 {
		caps = fmt.Sprintf("%d devices / %d sessions", c.Devices, c.Sessions)
	}
	state := u.success("● Enabled")
	if c.Disabled {
		state = u.danger("○ Disabled")
	}
	cs := m.clientState(c)
	csStyled := u.muted(cs)
	switch cs {
	case "ONLINE", "RECENT":
		csStyled = u.tag("● "+cs, u.p.Success)
	case "BLOCKED", "DISABLED", "EXPIRED", "QUOTA":
		csStyled = u.tag("✗ "+cs, u.p.Danger)
	case "WAITING", "STALE", "HOURS":
		csStyled = u.tag("▲ "+cs, u.p.Warning)
	default:
		csStyled = u.tag("○ "+cs, u.p.Muted)
	}
	rows := []string{
		u.pair(u.bold(fmt.Sprintf("  %d/%d   %s", m.clientPos+1, len(m.reserved), c.Name)), csStyled, in),
		u.kv("  Address", u.info(c.IP), in),
		u.divider(in),
		row("Owner", c.Owner),
		row("Limits", caps),
		row("Device hours · UTC", c.Hours),
		row("Group hours · UTC", c.GroupHours),
		u.pair(u.text("  Device"), state+u.muted("  › "), in),
		row("Audit log", "View"),
		u.divider(in),
	}
	if a.Last > 0 {
		rows = append(rows,
			u.kv("  Source", u.text(a.Endpoint), in),
			u.kv("  Last seen · UTC", u.subtle(time.Unix(a.Last, 0).UTC().Format("02 Jan 15:04:05")), in),
		)
	}
	if a.Since > 0 && m.clientLive {
		rows = append(rows, u.kv("  Duration", u.success(time.Since(time.Unix(a.Since, 0)).Round(time.Second).String()), in))
	}
	return append(rows, u.muted("  Stop the server to edit · Click or press a key above"))
}
