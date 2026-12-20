package main

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"strconv"
	"strings"
	"time"
)

const accessPage = 12

type accessPanel struct {
	exitMenu []exitChoice
	exitPos  int
	clientMonitor
	groupPanel
	securityPanel
	servicePanel
	qrView, qrFile       string
	qrServer, qrClient   int64
	qrUntil              time.Time
	online               string
	onlineID             int64
	servers              []accessServer
	reserved             []reservation
	serverPos, clientPos int
	clientsOpen          bool
	draftAccess          accessServer
	accessError          string
}

func (m *model) reloadAccess(id int64) {
	defer m.refreshClients()
	if db == nil {
		return
	}
	m.servers, m.accessError = nil, ""
	rows, e := accessList(db)
	if e != nil {
		m.accessError = e.Error()
		return
	}
	m.servers = rows
	m.serverPos = max(0, min(m.serverPos, len(rows)-1))
	for i, s := range rows {
		if s.ID == id {
			m.serverPos = i
		}
	}
	if len(rows) == 0 {
		m.clientsOpen = false
	}
	if m.clientsOpen {
		m.reserved, e = accessClients(db, rows[m.serverPos].ID)
		if e != nil {
			m.accessError = e.Error()
		}
		m.clientPos = max(0, min(m.clientPos, len(m.reserved)-1))
	}
}
func (m *model) accessForm(v tea.KeyMsg) {
	k := v.String()
	m.msg = ""
	a := &m.draftAccess
	switch k {
	case "esc":
		m.mode = ""
		m.input = ""
	case "ctrl+u":
		if m.mode != "Protocol" {
			m.input = ""
		}
	case "backspace":
		if m.mode != "Protocol" {
			if s := []rune(m.input); len(s) > 0 {
				m.input = string(s[:len(s)-1])
			}
		}
	case "left", "right", "up", "down", "tab", " ":
		if m.mode == "Protocol" {
			for j, x := range accessProtocols {
				if a.Protocol == x {
					step := 1
					if k == "left" || k == "up" {
						step = 2
					}
					a.Protocol = accessProtocols[(j+step)%3]
					m.input = a.Protocol
					if a.Port == 1194 || a.Port == 51820 {
						a.Port = 1194
						if a.Protocol == "WireGuard" {
							a.Port = 51820
						}
					}
					break
				}
			}
		} else if k == " " {
			m.input += " "
		}
	case "enter":
		x := strings.TrimSpace(m.input)
		var e error
		id := a.ID
		switch m.mode {
		case "Server name":
			if !accessName(x) {
				m.msg = "Name required · max 48 characters"
				return
			}
			a.Name = x
			m.mode = "Protocol"
			m.input = a.Protocol
			return
		case "Protocol":
			m.mode = "Client subnet"
			m.input = a.Subnet
			return
		case "Client subnet":
			if _, err := accessPrefix(x); err != nil {
				m.msg = err.Error()
				return
			}
			a.Subnet = x
			m.mode = "Listen port"
			m.input = strconv.Itoa(a.Port)
			return
		case "Listen port":
			port, err := strconv.Atoi(x)
			if err != nil || port < 1 || port > 65535 {
				m.msg = "Port must be 1–65535"
				return
			}
			a.Port = port
			id, e = saveAccess(m.dir, *a)
			if e != nil {
				m.mode = "Server name"
				m.input = a.Name
			}
		case "Reserve client":
			e = reserveClient(*a, x)
			if e == nil {
				m.clientPos = len(m.reserved)
			}
		case "Confirm name":
			if m.clientsOpen {
				c := m.reserved[m.clientPos]
				if x != c.Name {
					m.msg = "Type the exact client name"
					return
				}
				e = changed(db.Exec("DELETE FROM access_reservations WHERE id=? AND server=?", c.ID, a.ID))
			} else {
				if x != a.Name {
					m.msg = "Type the exact server name"
					return
				}
				e = deleteAccess(*a)
			}
		}
		if e != nil {
			m.msg = e.Error()
			return
		}
		m.mode = ""
		m.input = ""
		m.focus = true
		m.reloadAccess(id)
		m.msg = "Saved locally · No listener started"
		m.notice = time.Now().Add(4 * time.Second)
	default:
		if m.mode != "Protocol" && (v.Type == tea.KeyRunes || v.Type == tea.KeySpace) && len(m.input) < 512 {
			m.input += clean(string(v.Runes))
		}
	}
}
func (m *model) accessKey(v tea.KeyMsg) bool {
	if m.mode != "" {
		m.accessForm(v)
		return true
	}
	k := strings.ToLower(v.String())
	n := len(m.servers)
	pos, count := &m.serverPos, n
	if m.clientsOpen {
		pos, count = &m.clientPos, len(m.reserved)
	}
	m.msg = ""
	switch k {
	case "up", "down", "j", "k":
		if !m.focus {
			return false
		}
		step := 1
		if k == "up" || k == "k" {
			step = -1
		}
		*pos = max(0, min(count-1, *pos+step))
	case "esc", "left":
		if !m.clientsOpen {
			return false
		}
		m.clientsOpen = false
		m.clientMonitor = clientMonitor{}
		m.reloadAccess(0)
	case "r":
		m.reloadAccess(0)
	case "enter", "right":
		if n > 0 && !m.clientsOpen {
			m.clientsOpen = true
			m.clientPos = 0
			m.reloadAccess(m.servers[m.serverPos].ID)
		}
		m.focus = true
	case "a":
		m.input = ""
		if m.clientsOpen {
			m.draftAccess = m.servers[m.serverPos]
			m.mode = "Reserve client"
			return true
		}
		subnet, e := accessSuggest(m.dir, m.servers)
		if e != nil {
			m.accessError = e.Error()
			return true
		}
		m.draftAccess = accessServer{Protocol: accessProtocols[0], Subnet: subnet, Port: 1194}
		m.mode = "Server name"
	case "e", "x":
		if n == 0 || count == 0 {
			return true
		}
		m.draftAccess = m.servers[m.serverPos]
		if k == "e" {
			if !m.clientsOpen {
				m.mode = "Server name"
				m.input = m.draftAccess.Name
			}
		} else {
			if !m.clientsOpen && m.draftAccess.Count > 0 {
				m.msg = "Remove client reservations first"
				m.notice = time.Now().Add(5 * time.Second)
				return true
			}
			m.mode = "Confirm name"
			m.input = ""
		}
	case "tab", "shift+tab", "q", "m", "ctrl+p":
		return false
	default:
		return true
	}
	return true
}
func (m model) accessCard(h, w int) []string {
	u := m.ui()
	in := w - 4
	var rows []string
	if m.servicesOpen {
		return m.serviceCard(h, w)
	}
	if m.securityOpen {
		return m.securityCard(h, w)
	}
	if m.groupOpen {
		return m.groupCard(h, w)
	}
	title, meta := "Access Server", "PLANS"
	if m.mode == "Client exit" {
		return m.exitCard(h, w)
	}
	if m.mode == "Renew" {
		c := m.reserved[m.clientPos]
		rows = []string{u.bold("Renew | " + c.Name), u.info("Current: " + c.Limits), u.text("Add MiB,days | 1024,30 adds 1 GiB and 30 days"), u.muted("Use 0 for an unchanged field. L sets base limits."), u.muted("Expired terms restart now. Usage is retained.")}
	} else if m.mode == "" && m.clientDetail && m.clientsOpen && len(m.reserved) > 0 {
		return m.monitorCard(h, w)
	} else if m.mode == "Limits" {
		rows = []string{u.bold("Limits | " + m.reserved[m.clientPos].Name), u.text("Total MiB, KiB/s per direction, UTC expiry"), u.info("1024,256,2027-12-31T23:59Z"), u.text("0 = unlimited | - = no expiry"), u.text("Example: 500,0,-  |  Clear all with Ctrl+U"), u.warning("Counts combined LAN traffic across sessions."), u.muted("Raise the total allowance to renew quota.")}
	} else if m.mode == "LAN policy" {
		rows = []string{u.bold("LAN policy | " + m.reserved[m.clientPos].Name), u.text("Comma-separated rules, up to 16"), u.info("192.168.1.10:tcp:443,192.168.1.20:udp:53"), u.text("IP:ping allows echo | IP:* allows all ports"), u.warning("- denies LAN | Ctrl+U then Enter clears policy"), u.warning("Any policy disables shared access for all users."), u.muted("Unassigned users then have no LAN access.")}
	} else if m.mode == "Start with policies" {
		rows = []string{u.bold("Start listener on all IPv4 interfaces?"), u.text("Private Services and per-client permissions apply."), u.text("Only granted sites are routed to clients."), u.warning("Internet profiles use 1.1.1.1 for DNS."), u.muted("Enter starts | Esc cancels")}
	} else if m.mode == "Allowed LAN IPv4" {
		rows = []string{u.bold("Start " + m.servers[m.serverPos].Protocol + " on all IPv4 interfaces"), u.text("Allow one directly connected LAN host (all ports)."), u.warning("Enter the destination IPv4 to start. Esc cancels.")}
	} else if m.mode == "Confirm name" {
		name := m.draftAccess.Name
		if m.clientsOpen {
			name = m.reserved[m.clientPos].Name
		}
		rows = []string{u.danger("Remove local record?"), u.bold(name), u.muted("Repeat the name to confirm.")}
	} else if m.clientsOpen && len(m.servers) > 0 {
		s := m.servers[m.serverPos]
		title = "Clients"
		_, capacity := accessRange(s.Subnet)
		connected := 0
		for _, c := range m.reserved {
			state := m.clientState(c)
			if state == "ONLINE" || state == "RECENT" {
				connected++
			}
		}
		label := "online"
		if s.Protocol == "WireGuard" {
			label = "recent"
		}
		meta = fmt.Sprintf("%d %s · %d/%d", connected, label, len(m.reserved), capacity)
		rows = []string{
			u.pair(u.accent(s.Name)+"  "+u.tag(s.Protocol, u.p.Info), u.info(s.Subnet), in),
			u.pair(u.muted("  Client / Group"), u.muted("IP / Status"), in),
			u.divider(in),
		}
		if len(m.reserved) == 0 {
			rows = append(rows, u.muted("  No client IPs reserved yet · press A to add"))
		}
		limit := max(1, h-10)
		for j := max(0, m.clientPos-limit+1); j < len(m.reserved) && len(rows) < limit+3; j++ {
			c := m.reserved[j]
			nameDisp := c.Name
			if c.GroupID > 0 {
				nameDisp += " / " + c.GroupName
			}
			lbl := m.tcpLabel(s, c)
			if j == m.clientPos {
				rows = append(rows, u.selectRow(u.pair("▸ "+nameDisp, lbl, in), in))
			} else {
				st := m.clientState(c)
				dot := u.muted("○ ")
				lblStyled := u.subtle(lbl)
				switch st {
				case "ONLINE", "RECENT":
					dot = u.success("● ")
					lblStyled = u.success(lbl)
				case "BLOCKED", "DISABLED", "EXPIRED", "QUOTA":
					dot = u.danger("✗ ")
					lblStyled = u.danger(lbl)
				case "WAITING", "STALE", "HOURS":
					dot = u.warning("▲ ")
					lblStyled = u.warning(lbl)
				}
				rows = append(rows, u.pair(dot+u.text(nameDisp), lblStyled, in))
			}
		}
		hint := "O Export · R Status · D Disconnect · B Block"
		if s.Protocol == "WireGuard" {
			hint = "O .conf+PNG · G QR · R Recent · D Reset · B Block"
		}
		policy := "Shared host at startup"
		if hasPolicies(m.reserved) && len(m.reserved) > 0 {
			policy = m.reserved[m.clientPos].Policy
			if policy == "" || policy == "-" {
				policy = "No LAN"
			}
		}
		rows = append(rows, u.divider(in), u.kv("LAN policy", u.info(policy), in))
		if len(m.reserved) > 0 {
			c := m.reserved[m.clientPos]
			rows = append(rows, u.kv("Exit route", u.accent(m.selectedExit(c)), in))
			limits := c.Limits
			if limits == "" {
				limits = "Unlimited"
			}
			usage := u.muted("R to read usage")
			if x, ok := m.book.Clients[c.ID]; ok && m.bookID == s.ID {
				usage = u.info("↓ "+volume(x.Total.Down)) + "  " + u.secondary("↑ "+volume(x.Total.Up)) + "  " + u.muted("Σ ") + u.bold(volume(x.Total.Up+x.Total.Down))
			} else if m.onlineID == s.ID {
				txt, _ := meterText(m.online, c.ID)
				usage = u.info(txt)
			}
			rows = append(rows, u.kv("Limits", u.text(limits), in), u.kv("Traffic", usage, in))
		}
		if !m.Mouse {
			rows = append(rows, u.muted(hint))
		}
	} else if m.mode != "" {
		a := m.draftAccess
		title = "Server plan"
		meta = "OFFLINE"
		fields := []string{"Server name", "Protocol", "Client subnet", "Listen port"}
		vals := []string{a.Name, a.Protocol, a.Subnet, strconv.Itoa(a.Port)}
		for j, f := range fields {
			if f == m.mode {
				rows = append(rows, u.selectRow(u.pair("▸ "+f, m.input+"▏", in), in))
				meta = fmt.Sprintf("%d / 4", j+1)
			} else {
				rows = append(rows, u.kv(f, u.text(vals[j]), in))
			}
		}
		if m.mode == "Client subnet" {
			a.Subnet = m.input
		}
		gw, count := accessRange(a.Subnet)
		rows = append(rows, u.divider(in), u.kv("Gateway", u.info(gw), in), u.kv("Client capacity", u.bold(strconv.Itoa(count)), in), u.muted("Private network · no public listener started"))
	} else if m.accessError != "" {
		rows = []string{u.danger("✗ " + m.accessError)}
	} else if len(m.servers) == 0 {
		rows = []string{
			u.accent("Plan a private VPN Access Server"),
			"",
			u.tag("+ Create server", u.p.Success) + "  " + u.muted("(press A or click here)"),
			"  " + u.tag("OpenVPN TCP", u.p.Accent) + " " + u.tag("OpenVPN UDP", u.p.Secondary) + " " + u.tag("WireGuard", u.p.Info),
			"",
			u.muted("Reserve client IPs, policies, limits, and exits before launch."),
			u.muted("Saving a plan never starts a public listener automatically."),
		}
	} else {
		limit := max(1, h-11)
		for i := max(0, m.serverPos-limit+1); i < len(m.servers) && len(rows) < limit; i++ {
			a := m.servers[i]
			live := tcpLive(a.ID)
			detail := fmt.Sprintf("%s · :%d", a.Protocol, a.Port)
			if i == m.serverPos {
				prefix := "▸ "
				if live {
					prefix = "● "
				}
				rows = append(rows, u.selectRow(u.pair(prefix+a.Name, detail, in), in))
			} else {
				dot := u.muted("○ ")
				if live {
					dot = u.success("● ")
				}
				pCol := u.p.Accent
				if a.Protocol == "WireGuard" {
					pCol = u.p.Info
				} else if a.Protocol == "OpenVPN UDP" {
					pCol = u.p.Secondary
				}
				protoBadge := u.tag(a.Protocol, pCol)
				rows = append(rows, u.pair(dot+u.text(a.Name), protoBadge+" "+u.muted(fmt.Sprintf(":%d", a.Port)), in))
			}
		}
		a := m.servers[m.serverPos]
		gw, count := accessRange(a.Subnet)
		tool := u.warning("▲ Missing")
		if a.available() {
			tool = u.success("✓ Installed")
		}
		listen := u.muted("○ Stopped")
		if tcpLive(a.ID) {
			listen = u.success("● Listening")
		}
		rows = append(rows,
			u.divider(in),
			u.kv("Client subnet", u.info(a.Subnet), in),
			u.kv("Gateway", u.text(gw), in),
			u.kv("Reserved IPs", u.bold(fmt.Sprintf("%d / %d", a.Count, count)), in),
			u.kv("Protocol tool", tool, in),
			u.kv("Listener", listen, in),
			u.keys(in, [2]string{"Enter", "Clients"}, [2]string{"S", "Start/Stop"}, [2]string{"A", "New"}),
		)
	}
	return u.card(title, meta, rows, h, w, true)
}
func (m model) accessHints() [][2]string {
	if m.servicesOpen {
		if m.webPicking {
			return [][2]string{{"Space", "Mark"}, {"Enter", "Save access"}, {"Esc", "Cancel"}}
		}
		if len(m.sites) == 0 {
			return [][2]string{{"A", "New service"}, {"Esc", "Servers"}}
		}
		toggle := "Enable"
		if m.sites[m.webPos].Enabled {
			toggle = "Disable"
		}
		return [][2]string{{"A", "New service"}, {"Enter", "Access"}, {"S", toggle}, {"E", "Edit"}, {"X", "Delete"}, {"R", "Reload"}, {"Esc", "Servers"}}
	}
	if m.securityOpen {
		return [][2]string{{"↑↓", "Devices"}, {"U", "Owner"}, {"V", "Audit"}, {"D", "Disconnect"}, {"Esc", "Clients"}}
	}
	if m.groupOpen {
		return m.groupHints()
	}
	if m.clientDetail && m.clientsOpen {
		return [][2]string{{"T", "Day/Month"}, {"Z", "IP"}, {"U", "Renew"}, {"L", "Limits"}, {"R", "Refresh"}, {"Esc", "Back"}}
	}
	if m.clientsOpen {
		return [][2]string{{"K", "Security"}, {"F", "Groups"}, {"E", "Exit"}, {"Enter", "Dashboard"}, {"U", "Renew"}, {"L", "Limits"}, {"P", "Policy"}, {"O", "Export"}, {"B", "Block"}, {"A", "Reserve IP"}, {"X", "Release"}, {"R", "Refresh"}, {"Esc", "Servers"}}
	}
	return [][2]string{{"W", "Services"}, {"S", "Start/Stop"}, {"A", "New"}, {"Enter", "Clients"}, {"E", "Edit"}, {"X", "Delete"}, {"R", "Refresh"}, {"Tab", "Next"}}
}
