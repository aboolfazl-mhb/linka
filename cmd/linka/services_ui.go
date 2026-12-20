package main

import (
	"errors"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"maps"
	"strings"
	"time"
)

func enabledSites(id int64) ([]webService, error) {
	all, e := servicesFor(id)
	if e != nil {
		return nil, e
	}
	var sites []webService
	for _, s := range all {
		if s.Enabled {
			sites = append(sites, s)
		}
	}
	return sites, nil
}

type webSubject struct {
	ID    int64
	Label string
	Group bool
}
type servicePanel struct {
	servicesOpen, webPicking, fromSites bool
	webPos, webWho                      int
	sites                               []webService
	subjects                            []webSubject
	webDraft                            webService
}

func (m *model) reloadSites(a accessServer) error {
	list, e := servicesFor(a.ID)
	if e != nil {
		return e
	}
	m.sites = list
	m.webPicking = false
	m.webPos = max(0, min(m.webPos, len(list)-1))
	m.servicesOpen = true
	return nil
}
func (m *model) webAudience(a accessServer, s webService) error {
	cs, e := accessClients(db, a.ID)
	if e != nil {
		return e
	}
	var choices []webSubject
	rows, e := db.Query("SELECT id,name FROM access_groups WHERE server=? ORDER BY name", a.ID)
	if e != nil {
		return e
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var label string
		if e = rows.Scan(&id, &label); e != nil {
			return e
		}
		choices = append(choices, webSubject{id, "Group    " + label, true})
	}
	if e = rows.Err(); e != nil {
		return e
	}
	for _, c := range cs {
		choices = append(choices, webSubject{c.ID, "Client   " + c.Name + "  " + c.IP, false})
	}
	m.webDraft = s
	m.webDraft.Users = maps.Clone(s.Users)
	m.webDraft.Groups = maps.Clone(s.Groups)
	m.subjects = choices
	m.webWho = 0
	m.webPicking = true
	return nil
}
func (m model) subjectMap(w webSubject) map[int64]bool {
	if w.Group {
		return m.webDraft.Groups
	}
	return m.webDraft.Users
}
func (m *model) serviceKey(v tea.KeyMsg, a accessServer) error {
	if !m.servicesOpen {
		return m.reloadSites(a)
	}
	k := strings.ToLower(v.String())
	m.msg = ""
	if k == "esc" {
		if m.mode != "" {
			m.mode, m.input = "", ""
		} else if m.webPicking {
			m.webPicking = false
		} else {
			if m.fromSites {
				m.page = sitesPage
				m.focus = false
			}
			m.servicePanel = servicePanel{}
		}
		return nil
	}
	save := func(s webService, op string) error {
		if e := saveService(m.dir, a, s, op); e != nil {
			return e
		}
		m.mode, m.input = "", ""
		if e := m.reloadSites(a); e != nil {
			return e
		}
		if s.ID == 0 {
			m.webPos = max(0, len(m.sites)-1)
		}
		m.msg = "Saved · Start the access server to apply"
		m.notice = time.Now().Add(5 * time.Second)
		return nil
	}
	if m.mode != "" {
		if k != "enter" {
			if v.Type == tea.KeySpace && len(m.input) < 512 {
				m.input += " "
			} else {
				m.accessForm(v)
			}
			return nil
		}
		x := strings.TrimSpace(m.input)
		switch m.mode {
		case "Service name":
			if !accessName(x) {
				return errors.New("Enter a valid service name")
			}
			m.webDraft.Name = x
			m.mode = "HTTP target"
			m.input = m.webDraft.Target
		case "HTTP target":
			m.webDraft.Target = x
			return save(m.webDraft, "edit")
		case "Delete service":
			if x != m.webDraft.Name {
				return errors.New("Type the exact service name")
			}
			return save(m.webDraft, "delete")
		}
		return nil
	}
	if m.webPicking {
		switch k {
		case "up":
			m.webWho = max(0, m.webWho-1)
		case "down":
			m.webWho = min(max(0, len(m.subjects)-1), m.webWho+1)
		case " ":
			if len(m.subjects) > 0 {
				w := m.subjects[m.webWho]
				selected := m.subjectMap(w)
				selected[w.ID] = !selected[w.ID]
			}
		case "enter":
			return save(m.webDraft, "acl")
		}
		return nil
	}
	switch k {
	case "r":
		return m.reloadSites(a)
	case "up":
		m.webPos = max(0, m.webPos-1)
		return nil
	case "down":
		m.webPos = min(max(0, len(m.sites)-1), m.webPos+1)
		return nil
	case "enter":
		if len(m.sites) > 0 {
			return m.webAudience(a, m.sites[m.webPos])
		}
		return nil
	}
	if tcpLive(a.ID) {
		return errors.New("Stop the server to change services")
	}
	if k == "a" {
		m.webDraft = webService{}
		m.mode, m.input = "Service name", ""
		return nil
	}
	if len(m.sites) == 0 {
		return nil
	}
	s := m.sites[m.webPos]
	switch k {
	case "s":
		s.Enabled = !s.Enabled
		return save(s, "edit")
	case "e":
		m.webDraft = s
		m.mode, m.input = "Service name", s.Name
	case "x":
		m.webDraft = s
		m.mode, m.input = "Delete service", ""
	}
	return nil
}
func (m model) serviceCard(h, w int) []string {
	u := m.ui()
	in := w - 4
	a := m.servers[m.serverPos]
	title := "Private Services"
	meta := a.Name
	var rows []string
	if m.mode != "" {
		rows = []string{u.bold("Internal website  /  HTTP"), u.divider(in), u.kv("Name", u.info(m.webDraft.Name), in), u.kv("Virtual IP", u.info("Automatic · TCP 80"), in), u.text("Enter a directly connected LAN address and port."), u.info("Example   192.168.1.20:8080"), u.muted("New sites are disabled and private by default.")}
		if m.mode == "Delete service" {
			rows = []string{u.danger("Remove this service?"), u.bold(m.webDraft.Name), u.muted("Repeat the name to confirm.")}
		}
	} else if m.webPicking {
		title = "Access"
		meta = m.webDraft.Name
		rows = []string{u.info("Select clients or groups, then save access"), u.divider(in)}
		limit := max(1, h-8)
		for i := max(0, m.webWho-limit+1); i < len(m.subjects) && len(rows) < limit+2; i++ {
			v := m.subjects[i]
			mark := "[ ] "
			if m.subjectMap(v)[v.ID] {
				mark = "[✓] "
			}
			line := mark + v.Label
			if i == m.webWho {
				line = u.selectRow(line, in)
			}
			rows = append(rows, line)
		}
		if len(m.subjects) == 0 {
			rows = append(rows, u.warning("Add clients or groups in Clients first."))
		}
		rows = append(rows, u.divider(in), u.muted("A direct grant or group membership allows access."))
	} else if len(m.sites) == 0 {
		rows = []string{u.bold("Publish an internal website"), "", u.info("1   New service  ·  Name and LAN address"), u.text("2   Access       ·  Select clients or groups"), u.text("3   Enable       ·  Start the access server"), "", u.muted("Each site receives a private IP on the VPN.")}
	} else {
		rows = []string{u.pair(u.bold("  Website"), u.muted("Address   /   State"), in), u.divider(in)}
		limit := max(1, h-11)
		for i := max(0, m.webPos-limit+1); i < len(m.sites) && len(rows) < limit+2; i++ {
			s := m.sites[i]
			state := "OFF"
			if s.Enabled {
				state = "READY"
				if tcpLive(a.ID) {
					state = "ENABLED"
				}
			}
			line := u.pair("  "+s.Name, fmt.Sprintf("%s   %7s", s.VIP, state), in)
			if i == m.webPos {
				line = u.selectRow(line, in)
			}
			rows = append(rows, line)
		}
		s := m.sites[m.webPos]
		rows = append(rows, u.divider(in), u.kv("Private URL", u.accent("http://"+s.VIP), in), u.kv("HTTP target", u.text(s.Target), in), u.kv("Access", u.info(fmt.Sprintf("%d clients · %d groups", len(s.Users), len(s.Groups))), in))
		if len(s.Users)+len(s.Groups) == 0 {
			rows = append(rows, u.warning("No grants · access denied to everyone"))
		} else {
			rows = append(rows, u.muted("Restart server · refresh WireGuard profiles after edits"))
		}
	}
	return u.card(title, meta, rows, h, w, true)
}
