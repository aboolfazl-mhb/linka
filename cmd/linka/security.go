package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const securitySchema = `
CREATE TABLE IF NOT EXISTS device_policy(client INTEGER PRIMARY KEY REFERENCES access_reservations(id) ON DELETE CASCADE, owner TEXT NOT NULL DEFAULT '', disabled INTEGER NOT NULL DEFAULT 0, hours TEXT NOT NULL DEFAULT '');
CREATE TABLE IF NOT EXISTS owner_caps(server INTEGER REFERENCES access_servers(id) ON DELETE CASCADE,owner TEXT, devices INTEGER, sessions INTEGER,PRIMARY KEY(server,owner));
CREATE TABLE IF NOT EXISTS group_hours(gid INTEGER PRIMARY KEY REFERENCES access_groups(id) ON DELETE CASCADE,hours TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS security_log(id INTEGER PRIMARY KEY,stamp INTEGER NOT NULL DEFAULT(unixepoch()),event TEXT,subject INTEGER);
`

func securityInit() error {
	if _, e := db.Exec(securitySchema); e != nil {
		return e
	}
	for _, item := range []string{"web_services id", "web_users service", "web_groups service", "device_policy client", "owner_caps server", "access_groups id", "access_memberships client", "access_reservations id", "access_policy client", "access_limits client", "access_exits client", "group_hours gid", "access_servers id"} {
		p := strings.Fields(item)
		for _, op := range []string{"INSERT", "UPDATE", "DELETE"} {
			row := "NEW"
			if op == "DELETE" {
				row = "OLD"
			}
			q := fmt.Sprintf("CREATE TRIGGER IF NOT EXISTS audit_%s_%s AFTER %s ON %s BEGIN INSERT INTO security_log(event,subject) VALUES('%s %s',%s.%s); END", p[0], op, op, p[0], op, p[0], row, p[1])
			if _, e := db.Exec(q); e != nil {
				return e
			}
		}
	}
	return nil
}

type devicePolicy struct {
	Owner, Hours, GroupHours string
	Disabled                 bool
	Devices, Sessions        int
}

func allowedTime(spec string, t time.Time) (bool, error) {
	if spec == "" || spec == "-" {
		return true, nil
	}
	bad := errors.New("UTC: 12345 08:00-17:00 (Mon=1, Sun=7)")
	parts := strings.Fields(spec)
	if len(parts) != 2 || len(parts[0]) > 7 || strings.Trim(parts[0], "1234567") != "" {
		return false, bad
	}
	start, end, ok := strings.Cut(parts[1], "-")
	a, e := time.Parse("15:04", start)
	b, f := time.Parse("15:04", end)
	if !ok || e != nil || f != nil || a.Equal(b) {
		return false, bad
	}
	t = t.UTC()
	clock := t.Hour()*60 + t.Minute()
	x, y := a.Hour()*60+a.Minute(), b.Hour()*60+b.Minute()
	if y < x {
		if clock < y {
			t = t.AddDate(0, 0, -1)
		} else if clock < x {
			return false, nil
		}
	} else if clock < x || clock >= y {
		return false, nil
	}
	return strings.Contains(parts[0], strconv.Itoa((int(t.Weekday())+6)%7+1)), nil
}
func (c reservation) restriction(now time.Time) string {
	if c.Disabled {
		return "DISABLED"
	}
	for _, s := range []string{c.Hours, c.GroupHours} {
		if ok, _ := allowedTime(s, now); !ok {
			return "SCHEDULE"
		}
	}
	return ""
}
func setDevice(a accessServer, c reservation, op, value string) error {
	if tcpLive(a.ID) {
		return errors.New("Stop server before changing security")
	}
	tx, e := db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	cs, e := accessClients(tx, a.ID)
	if e != nil {
		return e
	}
	found := false
	for _, v := range cs {
		if v.ID == c.ID {
			found = true
			if v != c {
				return errors.New("Device changed, reload")
			}
		}
	}
	if !found {
		return errors.New("Device missing")
	}
	value = strings.TrimSpace(value)
	switch op {
	case "Owner":
		if value == "-" {
			value = ""
		}
		if value != "" && !validName.MatchString(value) {
			return errors.New("Use account ID letters, numbers, _ or -")
		}
		c.Owner = strings.ToLower(value)
	case "Device hours", "Group hours":
		if _, e = allowedTime(value, time.Now()); e != nil {
			return e
		}
		if op == "Device hours" {
			c.Hours = value
		} else {
			if c.GroupID == 0 {
				return errors.New("Select a group member")
			}
			_, e = tx.Exec("INSERT INTO group_hours VALUES(?,?) ON CONFLICT(gid) DO UPDATE SET hours=excluded.hours", c.GroupID, value)
			if e != nil {
				return e
			}
			return tx.Commit()
		}
	case "Toggle device":
		if value != c.Name {
			return errors.New("Repeat device name")
		}
		c.Disabled = !c.Disabled
	case "Device/session cap":
		var d, s int
		if _, e = fmt.Sscanf(value, "%d,%d", &d, &s); e != nil || fmt.Sprintf("%d,%d", d, s) != value || d < 1 || s < 1 || s > d || d > 65535 || c.Owner == "" {
			return errors.New("Set Owner first. Example 4,2")
		}
		_, e = tx.Exec("INSERT INTO owner_caps VALUES(?,?,?,?) ON CONFLICT(server,owner) DO UPDATE SET devices=excluded.devices,sessions=excluded.sessions", a.ID, c.Owner, d, s)
		if e != nil {
			return e
		}
	default:
		return errors.New("unknown operation")
	}
	if op != "Device/session cap" {
		_, e = tx.Exec("INSERT INTO device_policy VALUES(?,?,?,?) ON CONFLICT(client) DO UPDATE SET owner=excluded.owner,disabled=excluded.disabled,hours=excluded.hours", c.ID, c.Owner, c.Disabled, c.Hours)
		if e != nil {
			return e
		}
	}
	var count, cap int
	if e = tx.QueryRow("SELECT count(*),coalesce((SELECT devices FROM owner_caps WHERE server=? AND owner=?),0) FROM device_policy d JOIN access_reservations r ON r.id=d.client WHERE r.server=? AND d.owner=?", a.ID, c.Owner, a.ID, c.Owner).Scan(&count, &cap); e != nil {
		return e
	}
	if cap > 0 && count > cap {
		return errors.New("Device cap exceeded")
	}
	return tx.Commit()
}

type securityEvent struct {
	At             int64
	Server, Client int64
	Event          string
	Endpoint       string
}

func securityCLI(args []string) error {
	if len(args) != 1 || (args[0] != "--json" && args[0] != "--csv") {
		return errors.New("linka security --json or --csv")
	}
	rows, e := db.Query("SELECT stamp,event,subject FROM security_log ORDER BY id")
	if e != nil {
		return e
	}
	var events []securityEvent
	for rows.Next() {
		var ev securityEvent
		var subject int64
		if e = rows.Scan(&ev.At, &ev.Event, &subject); e != nil {
			rows.Close()
			return e
		}
		ev.Event += fmt.Sprintf(" #%d", subject)
		events = append(events, ev)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	servers, e := accessList(db)
	if e != nil {
		return e
	}
	for _, a := range servers {
		var b activityBook
		raw, err := os.ReadFile(activityPath(tcpID(a.ID)))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if e = json.Unmarshal(raw, &b); e != nil {
			return e
		}
		events = append(events, b.Events...)
	}
	if args[0] == "--json" {
		return json.NewEncoder(os.Stdout).Encode(events)
	}
	w := csv.NewWriter(os.Stdout)
	w.Write([]string{"UTC", "Server", "Client", "Event", "IP"})
	for _, v := range events {
		w.Write([]string{time.Unix(v.At, 0).UTC().Format(time.RFC3339), fmt.Sprint(v.Server), fmt.Sprint(v.Client), v.Event, v.Endpoint})
	}
	w.Flush()
	return w.Error()
}

type securityPanel struct {
	securityOpen, securityEvents bool
	securityRows                 []string
}

func (m *model) securityKey(v tea.KeyMsg, a accessServer) error {
	if !m.securityOpen {
		m.reloadAccess(a.ID)
		m.securityOpen = true
		return nil
	}
	k := strings.ToLower(v.String())
	if k == "esc" && m.mode == "" {
		m.securityPanel = securityPanel{}
		return nil
	}
	if k == "r" && m.mode == "" {
		m.reloadAccess(a.ID)
		return nil
	}
	if k == "v" && m.mode == "" {
		m.securityEvents = !m.securityEvents
		m.securityRows = nil
		rows, e := db.Query("SELECT datetime(stamp,'unixepoch'),event,subject FROM security_log ORDER BY id DESC LIMIT 6")
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var t, event string
			var id int64
			if e = rows.Scan(&t, &event, &id); e != nil {
				return e
			}
			m.securityRows = append(m.securityRows, fmt.Sprintf("%s %s #%d", t, event, id))
		}
		return rows.Err()
	}
	if len(m.reserved) == 0 || m.securityEvents {
		return nil
	}
	c := m.reserved[m.clientPos]
	if m.mode != "" {
		if k != "enter" {
			if v.Type == tea.KeySpace && len(m.input) < 512 {
				m.input += " "
			} else {
				m.accessForm(v)
			}
			return nil
		}
		if e := setDevice(a, c, m.mode, m.input); e != nil {
			return e
		}
		m.mode, m.input = "", ""
		m.reloadAccess(a.ID)
		return nil
	}
	m.input = ""
	switch k {
	case "up":
		m.clientPos = max(0, m.clientPos-1)
		m.refreshClients()
	case "down":
		m.clientPos = min(len(m.reserved)-1, m.clientPos+1)
		m.refreshClients()
	case "u":
		m.mode, m.input = "Owner", c.Owner
	case "t":
		m.mode, m.input = "Device hours", c.Hours
	case "g":
		m.mode, m.input = "Group hours", c.GroupHours
	case "l":
		m.mode = "Device/session cap"
	case "x":
		m.mode = "Toggle device"
	}
	return nil
}
func (m model) securityCard(h, w int) []string {
	u := m.ui()
	rows := []string{u.muted("U Owner | L Caps | T Hours | G Group hours | X Toggle | V Audit")}
	online, disabled := 0, 0
	for _, c := range m.reserved {
		if c.Disabled {
			disabled++
		}
		if s := m.clientState(c); s == "ONLINE" || s == "RECENT" {
			online++
		}
	}
	meta := fmt.Sprintf("%d active / %d devices / %d disabled", online, len(m.reserved), disabled)
	if m.securityEvents {
		rows = append(rows, u.info("Configuration events (all servers, UTC)"))
		rows = append(rows, m.securityRows...)
		rows = append(rows, u.info("This server / recent status changes"))
		for i := len(m.book.Events) - 1; i >= 0 && len(rows) < h-6; i-- {
			v := m.book.Events[i]
			rows = append(rows, fmt.Sprintf("%s #%d %s %s", time.Unix(v.At, 0).UTC().Format("01-02 15:04"), v.Client, v.Event, v.Endpoint))
		}
	} else if m.Mouse && len(m.reserved) > 0 {
		rows = m.securityRowsView(w)
	} else if len(m.reserved) > 0 {
		c := m.reserved[m.clientPos]
		a := m.book.Clients[c.ID]
		rows = append(rows, u.bold(fmt.Sprintf("%d/%d  %s  %s  %s", m.clientPos+1, len(m.reserved), c.Name, c.IP, m.clientState(c))), u.info(fmt.Sprintf("Owner %s | Device / session limits %d / %d (0 unlimited)", c.Owner, c.Devices, c.Sessions)), u.text(fmt.Sprintf("Disabled %t | Group %s", c.Disabled, c.GroupName)), u.text("Device UTC "+c.Hours+" | Group UTC "+c.GroupHours))
		if a.Last > 0 {
			rows = append(rows, u.text("Source "+a.Endpoint+" | Last UTC "+time.Unix(a.Last, 0).UTC().Format("2006-01-02 15:04:05")))
		}
		if a.Since > 0 && m.clientLive {
			rows = append(rows, u.text("Observed duration "+time.Since(time.Unix(a.Since, 0)).Round(time.Second).String()))
		}
		rows = append(rows, u.divider(w-4), u.muted("A in Clients adds a device. O exports its own profile."), u.muted("Hours: 12345 08:00-17:00 UTC | Mon=1 | - clears"), u.muted("Caps: 4,2 | X: repeat device name | Ctrl+U clears"), u.muted("D disconnects or resets peer. Stop server to edit."))
	} else {
		rows = append(rows, "Add a device with A in Clients.")
	}
	return u.card("Security Center", meta, rows, h, w, true)
}

// Reserve slots for the oldest observed sessions. A full account closes
// its idle profiles too, until the next available slot.
func (j tcpJob) excessSessions(dev string) map[int64]bool {
	for _, c := range j.Clients {
		if c.Sessions > 0 {
			seen, ok := j.observations(dev)
			if !ok {
				out := map[int64]bool{}
				for _, v := range j.Clients {
					if v.Sessions > 0 {
						out[v.ID] = true
					}
				}
				return out
			}
			return j.sessionCuts(seen, time.Now())
		}
	}
	return nil
}
func (j tcpJob) sessionCuts(seen map[string]observedPeer, now time.Time) map[int64]bool {
	out := map[int64]bool{}
	by := map[string][]reservation{}
	for _, c := range j.Clients {
		if c.Owner != "" && c.Sessions > 0 {
			by[c.Owner] = append(by[c.Owner], c)
		}
	}
	for _, cs := range by {
		active := []reservation{}
		for _, c := range cs {
			p, ok := seen[fmt.Sprintf("c%d", c.ID)]
			if ok && (j.Server.Protocol != "WireGuard" || now.Unix()-p.last <= 180) && c.restriction(now) == "" {
				active = append(active, c)
			}
		}
		limit := cs[0].Sessions
		if len(active) < limit {
			continue
		}
		sort.SliceStable(active, func(i, k int) bool {
			return seen[fmt.Sprintf("c%d", active[i].ID)].last < seen[fmt.Sprintf("c%d", active[k].ID)].last
		})
		for _, c := range cs {
			out[c.ID] = true
		}
		for _, c := range active[:limit] {
			delete(out, c.ID)
		}
	}
	return out
}
func (j tcpJob) readmit(dev string, c reservation) error {
	name := fmt.Sprintf("c%d", c.ID)
	if j.Token == "" || ovRead(name+".cut") != j.Token || ovRead(name+".blocked") != "" {
		return nil
	}
	if j.Server.Protocol == "WireGuard" {
		_, pub, e := accessWGKey(name+".wg", false)
		if e != nil {
			return e
		}
		if e = ovRun("", "wg", "set", dev, "peer", pub, "allowed-ips", c.IP+"/32"); e != nil {
			return e
		}
	} else {
		p, e := accessPrefix(j.Server.Subnet)
		if e != nil {
			return e
		}
		mask := net.IP(net.CIDRMask(p.Bits(), 32)).String()
		if e = ovWrite("ccd/"+name, "ifconfig-push "+c.IP+" "+mask+"\n"+j.pushes(c)); e != nil {
			return e
		}
	}
	return os.Remove(name + ".cut")
}
