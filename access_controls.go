package main

import (
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"os/exec"
	"strings"
	"time"
)

type tcpReady struct {
	job tcpJob
	err error
}
type tcpDone struct {
	job    tcpJob
	result string
	err    error
}

func (m *model) tcpKey(v tea.KeyMsg) (bool, tea.Cmd) {
	if len(m.servers) == 0 {
		return false, nil
	}
	a := m.servers[m.serverPos]
	k := strings.ToLower(v.String())
	if m.servicesOpen || k == "w" && !m.clientsOpen && m.mode == "" {
		if err := m.serviceKey(v, a); err != nil {
			m.msg = "Failed: " + err.Error()
			m.notice = time.Now().Add(7 * time.Second)
		}
		return true, nil
	}
	if (m.securityOpen || (k == "k" && m.clientsOpen && m.mode == "" && !m.clientDetail)) && !(k == "d" && m.mode == "" && tcpLive(a.ID) && len(m.reserved) > 0 && !m.securityEvents) {
		if err := m.securityKey(v, a); err != nil {
			m.msg = err.Error()
			m.notice = time.Now().Add(6 * time.Second)
		}
		return true, nil
	}
	if m.groupOpen || (k == "f" && m.mode == "" && m.clientsOpen && !m.clientDetail) {
		if err := m.groupKey(v, a); err != nil {
			m.msg = err.Error()
			m.notice = time.Now().Add(6 * time.Second)
		}
		return true, nil
	}
	if m.exitKey(v, a) {
		return true, nil
	}
	active := tcpLive(a.ID)
	fail := func(msg string) (bool, tea.Cmd) {
		m.msg = "Failed: " + msg
		m.notice = time.Now().Add(7 * time.Second)
		return true, nil
	}
	action := ""
	host := ""
	if m.mode == "" {
		if handled, cmd := m.monitorKey(k, a); handled {
			return handled, cmd
		}
		if active && (k == "x" || k == "e" || k == "a" && m.clientsOpen) {
			return fail("Stop the listener before editing")
		}
		switch {
		case k == "l" && m.clientsOpen && len(m.reserved) > 0:
			if active {
				return fail("Stop server before changing limits")
			}
			m.mode = "Limits"
			m.input = m.reserved[m.clientPos].Limits
			m.msg = ""
			return true, nil
		case k == "r" && !active && m.clientsOpen:
			m.reloadAccess(a.ID)
			action = "usage"
		case k == "p" && m.clientsOpen && len(m.reserved) > 0:
			if active {
				return fail("Stop the listener before editing")
			}
			if m.reserved[m.clientPos].GroupID != 0 {
				return fail("Use F Groups to edit LAN policy")
			}
			m.mode = "LAN policy"
			m.input = m.reserved[m.clientPos].Policy
			m.msg = ""
			return true, nil
		case k == "s" && !m.clientsOpen:
			if !a.openVPN() && a.Protocol != "WireGuard" {
				return fail("Choose OpenVPN or WireGuard")
			}
			if !a.available() {
				return fail("Install " + a.Protocol + " tools first")
			}
			if active {
				action = "stop"
			} else {
				if a.Count == 0 {
					return fail("Enter > A to reserve a client first")
				}
				clients, err := accessClients(db, a.ID)
				if err != nil {
					return fail(err.Error())
				}
				m.mode = "Allowed LAN IPv4"
				sites, err := enabledSites(a.ID)
				if err != nil {
					return fail(err.Error())
				}
				if hasPolicies(clients) || len(sites) > 0 {
					m.mode = "Start with policies"
				}
				m.input = ""
				m.msg = ""
				return true, nil
			}
		case k == "g" && a.Protocol == "WireGuard" && m.clientsOpen && len(m.reserved) > 0:
			if !active || m.qrServer != a.ID || m.qrClient != m.reserved[m.clientPos].ID || m.qrFile == "" {
				return fail("Press O to export this client first")
			}
			qr, e := wgDisplay(m.qrFile, m.w, m.h)
			if e != nil {
				return fail(e.Error())
			}
			m.qrView = qr
			m.qrUntil = time.Now().Add(45 * time.Second)
			return true, tea.Tick(45*time.Second, func(t time.Time) tea.Msg { return qrTimeout(t) })
		case k == "o" && m.clientsOpen && len(m.reserved) > 0:
			if !active {
				return fail("Start the server first")
			}
			m.mode = "Server IPv4"
			m.input = ""
			m.msg = ""
			return true, nil
		case k == "d" && m.clientsOpen && len(m.reserved) > 0 && active:
			action = "disconnect"
		case k == "b" && m.clientsOpen && len(m.reserved) > 0 && active:
			m.mode = "Block permanently - type client name"
			m.input = ""
			m.msg = ""
			return true, nil
		case k == "r" && active:
			m.reloadAccess(a.ID)
			action = "status"
		default:
			return false, nil
		}
	} else {
		if k != "enter" {
			return false, nil
		}
		host = strings.TrimSpace(m.input)
		switch m.mode {
		case "Renew":
			c := m.reserved[m.clientPos]
			spec, err := renewSpec(c.Limits, host, time.Now())
			if err != nil {
				return fail(err.Error())
			}
			if err = saveLimits(a, c, spec); err != nil {
				return fail(err.Error())
			}
			m.mode = ""
			m.input = ""
			m.reloadAccess(a.ID)
			m.msg = "Renewed | " + spec
			m.notice = time.Now().Add(5 * time.Second)
			return true, nil
		case "Limits":
			if err := saveLimits(a, m.reserved[m.clientPos], host); err != nil {
				return fail(err.Error())
			}
			m.mode = ""
			m.input = ""
			m.reloadAccess(a.ID)
			m.msg = "Limits saved"
			m.notice = time.Now().Add(4 * time.Second)
			return true, nil
		case "LAN policy":
			if err := saveLAN(a, m.reserved[m.clientPos], host); err != nil {
				return fail(err.Error())
			}
			m.mode = ""
			m.input = ""
			m.reloadAccess(a.ID)
			m.msg = "Policy saved"
			m.notice = time.Now().Add(4 * time.Second)
			return true, nil
		case "Start with policies":
			if host != "" {
				return fail("Clear input and press Enter to start")
			}
			action = "start"
		case "Allowed LAN IPv4":
			action = "start"
		case "Server IPv4":
			action = "export"
		case "Block permanently - type client name":
			if host != m.reserved[m.clientPos].Name {
				return fail("Type exact client name")
			}
			action = "block"
			host = ""
		default:
			return false, nil
		}
	}
	clients, e := accessClients(db, a.ID)
	if e != nil {
		return fail(e.Error())
	}
	job := tcpJob{Action: action, Server: a, Clients: clients, Host: host}
	if action == "block" || action == "export" || action == "disconnect" {
		job.Client = m.reserved[m.clientPos].ID
	}
	if action == "start" {
		job.Services, e = enabledSites(a.ID)
		if e != nil {
			return fail(e.Error())
		}
	}
	if e = job.validate(); e != nil {
		return fail(e.Error())
	}
	if action == "start" {
		if err := job.resolveExits(m.dir); err != nil {
			return fail(err.Error())
		}
		ranges, err := accessUsed(m.dir)
		if err != nil {
			return fail(err.Error())
		}
		pool, _ := accessPrefix(a.Subnet)
		for _, r := range ranges {
			if r.Overlaps(pool) {
				return fail("Subnet conflict: " + r.String())
			}
		}
	}
	m.mode = ""
	m.input = ""
	m.msg = ""
	m.busy = true
	return true, tea.ExecProcess(exec.Command("/usr/bin/sudo", "-v"), func(e error) tea.Msg { return tcpReady{job, e} })
}
func (m *model) tcpFinish(v tcpDone) {
	m.busy = false
	m.notice = time.Now().Add(12 * time.Second)
	m.online = ""
	if v.job.Action == "stop" || v.job.Action == "block" {
		m.qrFile = ""
	}
	m.reloadAccess(v.job.Server.ID)
	if v.err != nil {
		m.msg = "Failed: " + v.err.Error()
		return
	}
	if v.job.Action != "status" && v.job.Action != "usage" {
		db.Exec("INSERT INTO security_log(event,subject) VALUES(?,?)", fmt.Sprintf("%s server %d", v.job.Action, v.job.Server.ID), v.job.Client)
	}
	switch v.job.Action {
	case "start":
		m.msg = fmt.Sprintf("%s %d started | Allowed LAN host %s", v.job.Server.Protocol, v.job.Server.Port, v.job.Host)
		if v.job.Host == "" {
			m.msg = v.job.Server.Protocol + " started | Per-client access"
		}
	case "stop":
		m.online = " " + v.result + " "
		m.onlineID = v.job.Server.ID
		m.msg = v.job.Server.Protocol + " stopped"
	case "export":
		m.msg = v.result
		if v.job.Server.Protocol == "WireGuard" {
			m.qrFile = v.result
			m.qrServer = v.job.Server.ID
			m.qrClient = v.job.Client
		}
	case "status", "usage":
		m.online = " " + v.result + " "
		m.onlineID = v.job.Server.ID
		m.msg = "Client status refreshed"
	case "disconnect":
		m.msg = "Disconnected | Client can reconnect"
		if v.job.Server.Protocol == "WireGuard" {
			m.msg = "Peer reset | Reconnect the client tunnel"
		}
	case "block":
		m.msg = "Client blocked permanently"
	}
}
func (m model) tcpLabel(a accessServer, c reservation) string {
	if m.bookID == a.ID && m.book.At > 0 {
		return m.clientState(c) + "  " + c.IP
	}
	if _, reason := meterText(m.online, c.ID); m.onlineID == a.ID && reason != "" {
		return reason + "  " + c.IP
	}
	if m.onlineID != a.ID || m.online == "" || !tcpLive(a.ID) {
		return c.IP
	}
	if strings.Contains(m.online, fmt.Sprintf(" blocked%d ", c.ID)) {
		return "BLOCKED  " + c.IP
	}
	if strings.Contains(m.online, fmt.Sprintf(" c%d ", c.ID)) {
		if a.Protocol == "WireGuard" {
			return "RECENT  " + c.IP
		}
		return "ONLINE  " + c.IP
	}
	if a.Protocol == "WireGuard" {
		return "NO RECENT HANDSHAKE  " + c.IP
	}
	return "OFFLINE  " + c.IP
}
