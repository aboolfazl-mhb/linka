package main

import (
	"errors"
	"fmt"
	"net/netip"
	"os/exec"
	"strings"
)

const serviceSchema = `
CREATE TABLE IF NOT EXISTS web_services(
 id INTEGER PRIMARY KEY AUTOINCREMENT, server INTEGER NOT NULL REFERENCES access_servers(id) ON DELETE RESTRICT,
 name TEXT NOT NULL COLLATE NOCASE,vip TEXT NOT NULL UNIQUE,target TEXT NOT NULL,enabled INTEGER NOT NULL DEFAULT 0,UNIQUE(server,name));
CREATE TABLE IF NOT EXISTS web_users(service INTEGER REFERENCES web_services(id) ON DELETE CASCADE, client INTEGER REFERENCES access_reservations(id) ON DELETE CASCADE,PRIMARY KEY(service,client));
CREATE TABLE IF NOT EXISTS web_groups(service INTEGER REFERENCES web_services(id) ON DELETE CASCADE, gid INTEGER REFERENCES access_groups(id) ON DELETE CASCADE,PRIMARY KEY(service,gid));`

type webService struct {
	ID                int64
	Name, VIP, Target string
	Enabled           bool
	Users, Groups     map[int64]bool
}

func (s webService) allow(c reservation) bool {
	return s.Enabled && !c.Disabled && (s.Users[c.ID] || c.GroupID > 0 && s.Groups[c.GroupID])
}
func servicesFor(server int64) ([]webService, error) {
	tx, e := db.Begin()
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	rows, e := tx.Query("SELECT id,name,vip,target,enabled FROM web_services WHERE server=? ORDER BY id", server)
	if e != nil {
		return nil, e
	}
	var list []webService
	for rows.Next() {
		s := webService{Users: map[int64]bool{}, Groups: map[int64]bool{}}
		if e = rows.Scan(&s.ID, &s.Name, &s.VIP, &s.Target, &s.Enabled); e != nil {
			rows.Close()
			return nil, e
		}
		list = append(list, s)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return nil, e
	}
	for _, s := range list {
		r, err := tx.Query("SELECT client,0 FROM web_users WHERE service=? UNION ALL SELECT gid,1 FROM web_groups WHERE service=?", s.ID, s.ID)
		if err != nil {
			return nil, err
		}
		for r.Next() {
			var id int64
			var group bool
			if err = r.Scan(&id, &group); err != nil {
				r.Close()
				return nil, err
			}
			if group {
				s.Groups[id] = true
			} else {
				s.Users[id] = true
			}
		}
		r.Close()
		if err = r.Err(); err != nil {
			return nil, err
		}
	}
	return list, tx.Commit()
}
func serviceTarget(s string, subnet string) (string, error) {
	ap, e := netip.ParseAddrPort(s)
	prefix, _ := netip.ParsePrefix(subnet)
	if e != nil || !ap.Addr().Is4() || !ap.Addr().IsPrivate() || ap.Port() == 0 || prefix.Contains(ap.Addr()) {
		return "", errors.New("Use a private LAN IPv4:port outside the VPN pool")
	}
	return ap.Addr().String(), nil
}
func saveService(dir string, a accessServer, s webService, op string) error {
	if tcpLive(a.ID) {
		return errors.New("Stop this server before editing services")
	}
	s.Name = strings.TrimSpace(s.Name)
	if op == "delete" {
		return changed(db.Exec("DELETE FROM web_services WHERE id=? AND server=? AND name=?", s.ID, a.ID, s.Name))
	}
	if !accessName(s.Name) {
		return errors.New("Enter a name (1-48 characters)")
	}
	host, e := serviceTarget(s.Target, a.Subnet)
	if e != nil {
		return e
	}
	if s.ID == 0 {
		used, e := accessUsed(dir)
		if e != nil {
			return e
		}
		servers, e := accessList(db)
		if e != nil {
			return e
		}
		for _, v := range servers {
			p, _ := accessPrefix(v.Subnet)
			used = append(used, p)
		}
		used = append(used, netip.PrefixFrom(netip.MustParseAddr(host), 32))
		s.VIP = nextVIP(used)
		if s.VIP == "" {
			return errors.New("No available virtual IP")
		}
		return changed(db.Exec("INSERT INTO web_services(server,name,vip,target) VALUES(?,?,?,?)", a.ID, s.Name, s.VIP, s.Target))
	}
	if host == s.VIP {
		return errors.New("Target cannot be the virtual address")
	}
	tx, e := db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = changed(tx.Exec("UPDATE web_services SET name=?,target=?,enabled=? WHERE id=? AND server=?", s.Name, s.Target, s.Enabled, s.ID, a.ID)); e != nil {
		return e
	}
	if op == "acl" {
		for _, q := range []string{"DELETE FROM web_users WHERE service=?", "DELETE FROM web_groups WHERE service=?"} {
			if _, e = tx.Exec(q, s.ID); e != nil {
				return e
			}
		}
		for id, on := range s.Users {
			if on {
				if e = changed(tx.Exec("INSERT INTO web_users SELECT ?,id FROM access_reservations WHERE id=? AND server=?", s.ID, id, a.ID)); e != nil {
					return e
				}
			}
		}
		for id, on := range s.Groups {
			if on {
				if e = changed(tx.Exec("INSERT INTO web_groups SELECT ?,id FROM access_groups WHERE id=? AND server=?", s.ID, id, a.ID)); e != nil {
					return e
				}
			}
		}
	}
	return tx.Commit()
}
func (j tcpJob) serviceRoutes(c reservation) []string {
	out := j.destinations(c)
	for _, s := range j.Services {
		if s.allow(c) {
			out = append(out, s.VIP)
		}
	}
	return out
}
func (j tcpJob) checkServices() error {
	pool, _ := accessPrefix(j.Server.Subnet)
	seen := map[string]bool{}
	for _, s := range j.Services {
		if !s.Enabled || seen[s.VIP] || (vipRoute{IP: s.VIP}).slot() == 0 || pool.Contains(netip.MustParseAddr(s.VIP)) {
			return errors.New("Invalid service VIP")
		}
		seen[s.VIP] = true
		host, e := serviceTarget(s.Target, j.Server.Subnet)
		if e != nil {
			return e
		}
		if j.Host != "" {
			return errors.New("Shared LAN host conflicts with private services")
		}
		for _, c := range j.Clients {
			for _, d := range j.destinations(c) {
				if d == host || d == s.VIP {
					return fmt.Errorf("Remove separate LAN rule for %s before starting", d)
				}
			}
		}
		route, e := exec.Command("ip", "-4", "route", "get", host).Output()
		if e != nil || !strings.HasPrefix(string(route), host+" dev ") {
			return fmt.Errorf("%s must be on the directly connected LAN", host)
		}
	}
	return nil
}
func (j tcpJob) webRules(dev string) string {
	var b strings.Builder
	for _, s := range j.Services {
		for _, c := range j.Clients {
			if s.allow(c) {
				fmt.Fprintf(&b, "add rule inet %s incoming iifname %q ip saddr %s ip daddr %s tcp dport 80 accept\n", dev, dev, c.IP, s.VIP)
			}
		}
		fmt.Fprintf(&b, "add rule inet %s incoming ip daddr %s drop\n", dev, s.VIP)
	}
	return b.String()
}
