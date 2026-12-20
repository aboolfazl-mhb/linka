package main

import (
	"app/linka/internal/mesh"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type networkSetup struct {
	device string
	custom bool
}

func suggestedPort() string {
	for port := 51828; port <= 51860; port++ {
		c, e := net.ListenUDP("udp4", &net.UDPAddr{Port: port})
		if e == nil {
			c.Close()
			return strconv.Itoa(port)
		}
	}
	return ""
}

func (m *model) beginSetup() {
	host, _ := os.Hostname()
	if host == "" || len([]rune(host)) > 64 {
		host = "This-device"
	}
	var used []netip.Prefix
	data, _ := exec.Command("ip", "-4", "route", "show", "table", "main").Output()
	for _, line := range strings.Split(string(data), "\n") {
		field, _, _ := strings.Cut(line, " ")
		if p, e := netip.ParsePrefix(field); e == nil {
			used = append(used, p)
		}
	}
	m.setup = &networkSetup{device: host}
	m.draft = mesh.Network{CIDR: mesh.SuggestSubnet(m.nets, used)}
	m.mode = "Mesh name"
	m.input = ""
}

func (m *model) setupKey(v tea.KeyMsg) bool {
	m.msg = ""
	switch v.String() {
	case "esc":
		m.setup = nil
		m.mode = ""
		m.input = ""
		m.draft = mesh.Network{}
	case "e", "E":
		if m.mode == "Mesh review" {
			m.setup = nil
			m.mode = "Mesh CIDR"
			m.input = m.draft.CIDR
			return true
		}
		m.input += v.String()
	case "tab":
		if m.mode == "Mesh review" {
			m.mode = "Mesh name"
			m.input = m.draft.Name
			m.setup.custom = true
		}
	case "backspace":
		if r := []rune(m.input); len(r) > 0 {
			m.input = string(r[:len(r)-1])
		}
	case "ctrl+u":
		m.input = ""
	case "enter":
		value := strings.TrimSpace(m.input)
		switch m.mode {
		case "Mesh name":
			if value == "" || len([]rune(value)) > 64 {
				m.msg = "Use a name of 1–64 characters"
				return true
			}
			for _, n := range m.nets {
				if strings.EqualFold(n.Name, value) {
					m.msg = "Network name already used"
					return true
				}
			}
			m.draft.Name = value
			if m.setup.custom || m.draft.CIDR == "" {
				m.mode = "Mesh device"
				m.input = m.setup.device
				return true
			}
		case "Mesh device":
			if value == "" || len([]rune(value)) > 64 {
				m.msg = "Device name required (max 64)"
				return true
			}
			m.setup.device = value
			m.mode = "Mesh CIDR"
			m.input = m.draft.CIDR
			return true
		case "Mesh CIDR":
			p, e := netip.ParsePrefix(value)
			if e != nil || !p.Addr().Is4() || !p.Addr().IsPrivate() || p.Masked() != p || p.Bits() > 30 {
				m.msg = "Use a private subnet such as 10.88.0.0/24"
				return true
			}
			m.draft.CIDR = p.String()
			m.mode = "Mesh description"
			m.input = m.draft.Description
			return true
		case "Mesh description":
			if len([]rune(value)) > 240 {
				m.msg = "Note too long (max 240)"
				return true
			}
			m.draft.Description = value
		case "Mesh review":
			s, e := mesh.Open(filepath.Dir(m.dir))
			if e != nil {
				m.msg = e.Error()
				return true
			}
			created, e := s.CreateLocal(m.draft, m.setup.device)
			s.Close()
			if e != nil {
				m.msg = e.Error()
				return true
			}
			m.setup = nil
			m.mode = ""
			m.input = ""
			m.draft = created.Network
			m.reloadMesh()
			for j, n := range m.nets {
				if n.ID == created.ID {
					m.pick = j
				}
			}
			m.rosterState = rosterState{group: created.ID, member: created.MemberID, label: created.Name, owner: created.Device}
			m.rosterAction("")
			m.wireID, m.wireName, m.wireIP = created.DeviceID, created.Device, created.IP
			m.wireLoad()
			m.msg = ""
			return true
		}
		m.mode = "Mesh review"
		m.input = ""
	default:
		if m.mode != "Mesh review" && (v.Type == tea.KeyRunes || v.Type == tea.KeySpace) {
			m.input += clean(string(v.Runes))
		}
	}
	return true
}
func (m model) setupCard(h, w int) []string {
	u := m.ui()
	in := w - 4
	name, dev, cidr, desc := m.draft.Name, m.setup.device, m.draft.CIDR, m.draft.Description
	switch m.mode {
	case "Mesh name":
		name = m.input + "▏"
	case "Mesh device":
		dev = m.input + "▏"
	case "Mesh CIDR":
		cidr = m.input
	case "Mesh description":
		desc = m.input + "▏"
	}
	ip := "—"
	if p, e := netip.ParsePrefix(cidr); e == nil && p.Addr().Is4() && p.Bits() <= 30 {
		ip = p.Masked().Addr().Next().String()
	}
	stage := "1 / 2"
	hint := "Name your network to continue"
	if m.mode == "Mesh review" {
		stage = "2 / 2"
		hint = "Enter · Create    Tab · Customize"
	} else if m.setup.custom {
		stage = "Customize"
		hint = "Ctrl+U · Clear field    Enter · Next"
	}
	rows := []string{u.accent(hint), u.divider(in), u.kv("Network", u.bold(name), in), u.kv("This device", u.text(dev), in), u.kv("Subnet", u.info(cidr), in), u.kv("Reserved IP", u.success(ip), in)}
	if desc != "" {
		rows = append(rows, u.kv("Note", u.text(desc), in))
	}
	rows = append(rows, "", u.muted("Creates one local member, device and key."), u.muted("Start the tunnel separately after creation."), u.muted("E on review · Empty network instead"))
	return u.card("New network", stage, rows, h, w, true)
}
