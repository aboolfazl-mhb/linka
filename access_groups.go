package main

import (
	"errors"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"time"
)

type accessGroup struct {
	ID                 int64
	Name, Policy, Spec string
	Count              int
}
type groupPanel struct {
	groupOpen, groupPick bool
	groups               []accessGroup
	groupPos, memberPos  int
	marks                map[int64]bool
}

func saveGroup(a accessServer, g accessGroup, action, x string, marks map[int64]bool) error {
	if tcpLive(a.ID) {
		return errors.New("Stop listener before editing groups")
	}
	x = strings.TrimSpace(x)
	if (action == "New group" || action == "Rename group") && !accessName(x) {
		return errors.New("Enter a group name (1-48 characters)")
	}
	switch action {
	case "New group":
		return changed(db.Exec("INSERT INTO access_groups(server,name) SELECT id,? FROM access_servers WHERE id=?", x, a.ID))
	case "Rename group":
		return changed(db.Exec("UPDATE access_groups SET name=? WHERE id=? AND server=?", x, g.ID, a.ID))
	case "Delete group":
		if x != g.Name || g.Count != 0 {
			return errors.New("Empty group first and repeat its name")
		}
		return changed(db.Exec("DELETE FROM access_groups WHERE id=? AND server=? AND name=? AND NOT EXISTS(SELECT 1 FROM access_memberships WHERE gid=?)", g.ID, a.ID, x, g.ID))
	case "Group LAN":
		if x == "" {
			x = "-"
		}
		if _, err := parseLAN(x, a.Subnet); err != nil {
			return err
		}
		return changed(db.Exec("UPDATE access_groups SET rules=? WHERE id=? AND server=?", x, g.ID, a.ID))
	case "Group limits":
		if _, err := parseLimits(x); err != nil {
			return err
		}
		return changed(db.Exec("UPDATE access_groups SET spec=? WHERE id=? AND server=?", x, g.ID, a.ID))
	case "Move", "Remove":
		if len(marks) == 0 {
			return errors.New("Mark clients with Space")
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		for id := range marks {
			if action == "Move" {
				err = changed(tx.Exec("INSERT INTO access_memberships(client,gid) SELECT r.id,g.id FROM access_reservations r JOIN access_groups g ON g.server=r.server WHERE r.server=? AND r.id=? AND g.id=? ON CONFLICT(client) DO UPDATE SET gid=excluded.gid", a.ID, id, g.ID))
			} else {
				err = changed(tx.Exec("DELETE FROM access_memberships WHERE client=? AND gid=? AND gid IN (SELECT id FROM access_groups WHERE server=?)", id, g.ID, a.ID))
			}
			if err != nil {
				return errors.New("No changes. Check selected clients and group")
			}
		}
		return tx.Commit()
	}
	return errors.New("Unknown group action")
}
func (m *model) refreshGroups(a accessServer) error {
	m.reloadAccess(a.ID)
	if m.accessError != "" {
		return errors.New(m.accessError)
	}
	rows, e := db.Query("SELECT id,name,rules,spec,(SELECT count(*) FROM access_memberships WHERE gid=access_groups.id) FROM access_groups WHERE server=? ORDER BY id", a.ID)
	if e != nil {
		return e
	}
	defer rows.Close()
	var gs []accessGroup
	for rows.Next() {
		var g accessGroup
		if e = rows.Scan(&g.ID, &g.Name, &g.Policy, &g.Spec, &g.Count); e != nil {
			return e
		}
		gs = append(gs, g)
	}
	if e = rows.Err(); e != nil {
		return e
	}
	m.groups = gs
	m.groupPos = max(0, min(m.groupPos, len(gs)-1))
	m.memberPos = max(0, min(m.memberPos, len(m.reserved)-1))
	m.marks = map[int64]bool{}
	if len(gs) == 0 {
		m.groupPick = false
	}
	return nil
}
func (m *model) groupKey(v tea.KeyMsg, a accessServer) error {
	if !m.groupOpen {
		m.groupPanel = groupPanel{}
		if e := m.refreshGroups(a); e != nil {
			return e
		}
		m.groupOpen = true
		return nil
	}
	k := strings.ToLower(v.String())
	var g accessGroup
	if len(m.groups) > 0 {
		g = m.groups[m.groupPos]
	}
	if m.mode != "" {
		if k != "enter" {
			if v.Type == tea.KeySpace {
				if len(m.input) < 512 {
					m.input += " "
				}
			} else {
				m.accessForm(v)
			}
			return nil
		}
		if e := saveGroup(a, g, m.mode, m.input, m.marks); e != nil {
			return e
		}
		add := m.mode == "New group"
		m.mode, m.input = "", ""
		if e := m.refreshGroups(a); e != nil {
			return e
		}
		if add {
			m.groupPos = max(0, len(m.groups)-1)
		}
		m.msg = "Group saved"
		m.notice = time.Now().Add(3 * time.Second)
		return nil
	}
	if k == "esc" {
		if m.groupPick {
			m.groupPick = false
			m.marks = map[int64]bool{}
		} else {
			m.groupPanel = groupPanel{}
		}
		return nil
	}
	if k == "r" {
		return m.refreshGroups(a)
	}
	if m.groupPick {
		switch k {
		case "up":
			m.memberPos = max(0, m.memberPos-1)
		case "down":
			m.memberPos = max(0, min(len(m.reserved)-1, m.memberPos+1))
		case " ":
			if len(m.reserved) > 0 {
				id := m.reserved[m.memberPos].ID
				if m.marks[id] {
					delete(m.marks, id)
				} else {
					m.marks[id] = true
				}
			}
		case "enter", "x":
			if len(m.marks) == 0 {
				return errors.New("Mark clients with Space")
			}
			m.mode = "Move"
			if k == "x" {
				m.mode = "Remove"
			}
			m.input = ""
		}
		return nil
	}
	m.input = ""
	if k == "a" {
		m.mode = "New group"
		return nil
	}
	if g.ID == 0 {
		return nil
	}
	switch k {
	case "up":
		m.groupPos = max(0, m.groupPos-1)
	case "down":
		m.groupPos = min(len(m.groups)-1, m.groupPos+1)
	case "enter":
		m.groupPick = true
		m.memberPos = 0
	case "p":
		m.mode, m.input = "Group LAN", g.Policy
	case "l":
		m.mode, m.input = "Group limits", g.Spec
	case "e":
		m.mode, m.input = "Rename group", g.Name
	case "x":
		m.mode = "Delete group"
	}
	return nil
}
func (m model) groupHints() [][2]string {
	if m.groupPick {
		return [][2]string{{"Space", "Mark"}, {"Enter", "Move here"}, {"X", "Remove"}, {"Esc", "Groups"}}
	}
	return [][2]string{{"A", "New"}, {"Enter", "Members"}, {"P", "LAN"}, {"L", "Pool"}, {"E", "Rename"}, {"X", "Delete"}, {"Esc", "Clients"}}
}
func (m model) groupCard(h, w int) []string {
	u := m.ui()
	in := w - 4
	title := "Groups"
	meta := m.servers[m.serverPos].Name
	rows := []string{u.muted("A New | Enter Members | P LAN | L Pool | E Rename | X Delete")}
	var g accessGroup
	if len(m.groups) > 0 {
		g = m.groups[m.groupPos]
	}
	if m.Mouse {
		rows = []string{u.muted("Select a group to manage its members and policies")}
	}
	n, pos := len(m.groups), m.groupPos
	if m.groupPick {
		title = "Members / " + g.Name
		meta = fmt.Sprintf("%d marked", len(m.marks))
		rows = []string{u.info("Space Mark | Enter Move here | X Remove | Esc Back")}
		if m.Mouse {
			rows = []string{u.info("Click devices to mark them, then choose Move here")}
		}
		n, pos = len(m.reserved), m.memberPos
	}
	limit := max(1, h-12)
	for i := max(0, pos-limit+1); i < n && len(rows) <= limit; i++ {
		var label, right string
		if m.groupPick {
			c := m.reserved[i]
			label = "[ ] " + c.Name
			if m.marks[c.ID] {
				label = "[x] " + c.Name
			}
			right = c.GroupName
			if right == "" {
				right = "Personal"
			}
		} else {
			v := m.groups[i]
			label = v.Name
			right = fmt.Sprintf("%d clients", v.Count)
		}
		line := u.pair(label, right, in)
		if i == pos {
			line = u.selectRow(line, in)
		}
		rows = append(rows, line)
	}
	rows = append(rows, u.divider(in))
	switch m.mode {
	case "Group LAN":
		rows = append(rows, u.info("IP:tcp:443,IP:ping | - denies LAN | Ctrl+U clears"), u.warning("Overrides personal LAN. Unassigned clients without rules lose LAN."))
	case "Group limits":
		rows = append(rows, u.info("Shared MiB, KiB/s per direction, UTC expiry"), u.text("1024,256,2027-12-31T23:59Z | 0,0,- unlimited"))
	case "Delete group":
		rows = append(rows, u.warning("Type empty group name: "+g.Name))
	case "Move", "Remove":
		rows = append(rows, u.warning(fmt.Sprintf("%s %d selected / %s? Enter confirms", m.mode, len(m.marks), g.Name)), u.text("Move replaces LAN policy. Removal restores personal rules."))
	default:
		if g.ID == 0 {
			rows = append(rows, u.text("A creates the first group."))
		} else {
			spec := g.Spec
			if spec == "" {
				spec = "Unlimited"
			}
			rows = append(rows, u.text("LAN  "+g.Policy), u.info("Pool  "+spec))
			if p, ok := m.book.Pools[-g.ID]; ok && m.bookID == m.servers[m.serverPos].ID {
				rows = append(rows, u.text(fmt.Sprintf("Last usage  %.2f MiB", float64(p.Up+p.Down)/(1<<20))))
			}
			rows = append(rows, u.muted("Group LAN replaces personal rules. Both limits apply."))
		}
	}
	return u.card(title, meta, rows, h, w, true)
}
