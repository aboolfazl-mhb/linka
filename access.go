package main

import (
	"database/sql"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// These are local plans. Saving a plan never starts a listener or issues credentials.
const accessSchema = `
CREATE TABLE IF NOT EXISTS access_servers(
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 name TEXT NOT NULL UNIQUE COLLATE NOCASE,
 protocol TEXT NOT NULL CHECK(protocol IN ('OpenVPN TCP','OpenVPN UDP','WireGuard')),
 subnet TEXT NOT NULL UNIQUE,
 port INTEGER NOT NULL CHECK(port BETWEEN 1 AND 65535),
 revision INTEGER NOT NULL DEFAULT 1);
CREATE UNIQUE INDEX IF NOT EXISTS access_transport ON access_servers(
 (CASE protocol WHEN 'OpenVPN TCP' THEN 'tcp' ELSE 'udp' END), port);
CREATE TABLE IF NOT EXISTS access_reservations(
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 server INTEGER NOT NULL REFERENCES access_servers(id) ON DELETE RESTRICT,
 name TEXT NOT NULL COLLATE NOCASE,
 ip TEXT NOT NULL, UNIQUE(server,name), UNIQUE(server,ip));
CREATE TABLE IF NOT EXISTS access_policy(client INTEGER PRIMARY KEY REFERENCES access_reservations(id) ON DELETE CASCADE,rules TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS access_limits(client INTEGER PRIMARY KEY REFERENCES access_reservations(id) ON DELETE CASCADE,spec TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS access_groups(
 id INTEGER PRIMARY KEY AUTOINCREMENT, server INTEGER NOT NULL REFERENCES access_servers(id) ON DELETE CASCADE,
 name TEXT NOT NULL COLLATE NOCASE, rules TEXT NOT NULL DEFAULT '-', spec TEXT NOT NULL DEFAULT '', UNIQUE(server,name));
CREATE TABLE IF NOT EXISTS access_memberships(
 client INTEGER PRIMARY KEY REFERENCES access_reservations(id) ON DELETE CASCADE,
 gid INTEGER NOT NULL REFERENCES access_groups(id) ON DELETE RESTRICT);
CREATE TABLE IF NOT EXISTS access_exits(client INTEGER PRIMARY KEY REFERENCES access_reservations(id) ON DELETE CASCADE,selection TEXT NOT NULL);`

type accessServer struct {
	ID, Rev                int64
	Name, Protocol, Subnet string
	Port, Count            int
}
type reservation struct {
	devicePolicy
	GroupID                        int64
	GroupName, GroupLimits         string
	ID                             int64
	Name, IP, Policy, Limits, Exit string
}

var accessProtocols = []string{"OpenVPN TCP", "OpenVPN UDP", "WireGuard"}

func (s accessServer) transport() string {
	if s.Protocol == accessProtocols[0] {
		return "tcp"
	}
	return "udp"
}
func (s accessServer) available() bool {
	if s.Protocol == "WireGuard" {
		_, err := exec.LookPath("wg")
		return err == nil
	}
	if _, err := exec.LookPath("openvpn"); err == nil {
		return true
	}
	st, e := os.Stat("/usr/sbin/openvpn")
	return e == nil && st.Mode()&0111 != 0
}
func accessName(s string) bool {
	return s != "" && utf8.ValidString(s) && utf8.RuneCountInString(s) <= 48 && strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) < 0
}
func accessPrefix(raw string) (netip.Prefix, error) {
	p, e := netip.ParsePrefix(raw)
	if e == nil && p.Addr().Is4() && p == p.Masked() && p.Bits() <= 30 {
		for _, cidr := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"} {
			base := netip.MustParsePrefix(cidr)
			if p.Bits() >= base.Bits() && base.Contains(p.Addr()) {
				return p, nil
			}
		}
	}
	return netip.Prefix{}, errors.New("use a private IPv4 subnet with at least four addresses")
}
func accessRange(s string) (string, int) {
	p, e := accessPrefix(s)
	if e != nil {
		return "—", 0
	}
	return p.Addr().Next().String(), (1 << (32 - p.Bits())) - 3
}

type accessQuery interface {
	Query(string, ...any) (*sql.Rows, error)
}

func accessList(q accessQuery) ([]accessServer, error) {
	rows, e := q.Query("SELECT id,revision,name,protocol,subnet,port,(SELECT count(*) FROM access_reservations WHERE server=a.id) FROM access_servers a ORDER BY name COLLATE NOCASE")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []accessServer
	for rows.Next() {
		var a accessServer
		if e = rows.Scan(&a.ID, &a.Rev, &a.Name, &a.Protocol, &a.Subnet, &a.Port, &a.Count); e != nil {
			return nil, e
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
func accessClients(q accessQuery, id int64) ([]reservation, error) {
	rows, e := q.Query("SELECT r.id,r.name,r.ip,coalesce(g.rules,(SELECT rules FROM access_policy WHERE client=r.id),''),coalesce((SELECT spec FROM access_limits WHERE client=r.id),''),coalesce((SELECT selection FROM access_exits WHERE client=r.id),'') ,coalesce(g.id,0),coalesce(g.name,''),coalesce(g.spec,''),coalesce(d.owner,''),coalesce(d.disabled,0),coalesce(d.hours,''),coalesce(h.hours,''),coalesce(o.devices,0),coalesce(o.sessions,0) FROM access_reservations r LEFT JOIN access_memberships m ON m.client=r.id LEFT JOIN access_groups g ON g.id=m.gid AND g.server=r.server LEFT JOIN device_policy d ON d.client=r.id LEFT JOIN group_hours h ON h.gid=g.id LEFT JOIN owner_caps o ON o.server=r.server AND o.owner=d.owner WHERE r.server=? ORDER BY r.id", id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []reservation
	for rows.Next() {
		var c reservation
		if e = rows.Scan(&c.ID, &c.Name, &c.IP, &c.Policy, &c.Limits, &c.Exit, &c.GroupID, &c.GroupName, &c.GroupLimits, &c.Owner, &c.Disabled, &c.Hours, &c.GroupHours, &c.Devices, &c.Sessions); e != nil {
			return nil, e
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
func accessUsed(dir string) ([]netip.Prefix, error) {
	routes, e := loadRoutes()
	if e != nil {
		return nil, e
	}
	return systemRanges(dir, routes)
}
func accessSuggest(dir string, servers []accessServer) (string, error) {
	used, e := accessUsed(dir)
	if e != nil {
		return "", e
	}
	for _, s := range servers {
		p, e := accessPrefix(s.Subnet)
		if e != nil {
			return "", e
		}
		used = append(used, p)
	}
	for i := 0; i < 256; i++ {
		p := netip.PrefixFrom(netip.AddrFrom4([4]byte{10, byte(i + 90), 0, 0}), 24)
		free := true
		for _, r := range used {
			if p.Overlaps(r) {
				free = false
				break
			}
		}
		if free {
			return p.String(), nil
		}
	}
	return "", nil
}
func portUsed(proto string, port int) (bool, error) {
	for _, suffix := range []string{"", "6"} {
		b, e := os.ReadFile("/proc/net/" + proto + suffix)
		if os.IsNotExist(e) && suffix == "6" {
			continue
		}
		if e != nil {
			return false, e
		}
		for _, line := range strings.Split(string(b), "\n") {
			f := strings.Fields(line)
			if len(f) < 4 || proto == "tcp" && f[3] != "0A" {
				continue
			}
			_, raw, _ := strings.Cut(f[1], ":")
			if n, e := strconv.ParseUint(raw, 16, 16); e == nil && int(n) == port {
				return true, nil
			}
		}
	}
	return false, nil
}
func accessConflict(candidate accessServer, existing []accessServer) error {
	if !accessName(candidate.Name) {
		return errors.New("name must be 1–48 printable characters")
	}
	switch candidate.Protocol {
	case "OpenVPN TCP", "OpenVPN UDP", "WireGuard":
	default:
		return errors.New("unknown protocol")
	}
	if candidate.Port < 1 || candidate.Port > 65535 {
		return errors.New("port must be 1–65535")
	}
	p, e := accessPrefix(candidate.Subnet)
	if e != nil {
		return e
	}
	for _, s := range existing {
		if s.ID == candidate.ID && s.ID != 0 {
			if s.Count > 0 && candidate.Subnet != s.Subnet {
				return errors.New("remove IP reservations before changing subnet")
			}
			continue
		}
		if strings.EqualFold(s.Name, candidate.Name) {
			return errors.New("server name already used")
		}
		if s.transport() == candidate.transport() && s.Port == candidate.Port {
			return fmt.Errorf("port reserved by %s", s.Name)
		}
		if other, e := accessPrefix(s.Subnet); e != nil || p.Overlaps(other) {
			return fmt.Errorf("subnet overlaps %s", s.Name)
		}
	}
	return nil
}
func changed(res sql.Result, e error) error {
	if e != nil {
		return e
	}
	if n, e := res.RowsAffected(); e != nil || n != 1 {
		return errors.New("record changed, reload with R")
	}
	return nil
}
func saveAccess(dir string, a accessServer) (int64, error) {
	a.Name = strings.TrimSpace(a.Name)
	if e := accessConflict(a, nil); e != nil {
		return 0, e
	}
	used, e := accessUsed(dir)
	if e != nil {
		return 0, e
	}
	p, _ := accessPrefix(a.Subnet)
	for _, r := range used {
		if p.Overlaps(r) {
			return 0, fmt.Errorf("overlap with %s", r)
		}
	}
	if busy, e := portUsed(a.transport(), a.Port); e != nil {
		return 0, e
	} else if busy {
		return 0, errors.New("port in use on this host")
	}
	tx, e := db.Begin()
	if e != nil {
		return 0, e
	}
	defer tx.Rollback()
	all, e := accessList(tx)
	if e != nil {
		return 0, e
	}
	if e = accessConflict(a, all); e != nil {
		return 0, e
	}
	if a.ID == 0 {
		res, e := tx.Exec("INSERT INTO access_servers(name,protocol,subnet,port) VALUES(?,?,?,?)", a.Name, a.Protocol, a.Subnet, a.Port)
		if e != nil {
			return 0, e
		}
		a.ID, e = res.LastInsertId()
		if e != nil {
			return 0, e
		}
	} else {
		e = changed(tx.Exec("UPDATE access_servers SET name=?,protocol=?,subnet=?,port=?,revision=revision+1 WHERE id=? AND revision=?", a.Name, a.Protocol, a.Subnet, a.Port, a.ID, a.Rev))
		if e != nil {
			return 0, e
		}
	}
	return a.ID, tx.Commit()
}
func reserveClient(a accessServer, name string) error {
	name = strings.TrimSpace(name)
	if !accessName(name) {
		return errors.New("invalid client name")
	}
	tx, e := db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var subnet string
	if e = tx.QueryRow("SELECT subnet FROM access_servers WHERE id=? AND revision=?", a.ID, a.Rev).Scan(&subnet); e != nil {
		return errors.New("server changed, reload with R")
	}
	p, e := accessPrefix(subnet)
	if e != nil {
		return e
	}
	clients, e := accessClients(tx, a.ID)
	if e != nil {
		return e
	}
	taken := map[string]bool{}
	for _, c := range clients {
		if strings.EqualFold(c.Name, name) {
			return errors.New("client already reserved")
		}
		taken[c.IP] = true
	}
	for ip := p.Addr().Next().Next(); p.Contains(ip.Next()); ip = ip.Next() {
		if taken[ip.String()] {
			continue
		}
		if _, e = tx.Exec("INSERT INTO access_reservations(server,name,ip) VALUES(?,?,?)", a.ID, name, ip.String()); e != nil {
			return e
		}
		return tx.Commit()
	}
	return errors.New("address pool full")
}
func deleteAccess(a accessServer) error {
	return changed(db.Exec("DELETE FROM access_servers WHERE id=? AND revision=? AND NOT EXISTS (SELECT 1 FROM access_reservations WHERE server=?)", a.ID, a.Rev, a.ID))
}
func accessCLI(args []string) error {
	if len(args) > 1 || len(args) == 1 && args[0] != "list" {
		return errors.New("use linka access list or the Access Server panel")
	}
	list, e := accessList(db)
	if e != nil {
		return e
	}
	fmt.Println("Access Server")
	for _, s := range list {
		gw, max := accessRange(s.Subnet)
		fmt.Printf("%s   %s/%d   %s   gateway %s   %d/%d reserved\n", map[bool]string{true: "[UP] ", false: "[DOWN] "}[tcpLive(s.ID)]+s.Name, s.Protocol, s.Port, s.Subnet, gw, s.Count, max)
	}
	return nil
}
