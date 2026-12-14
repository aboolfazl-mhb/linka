package mesh

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"net/netip"
	"strings"
)

const schema2 = `
CREATE TABLE members(id TEXT PRIMARY KEY NOT NULL,network TEXT NOT NULL REFERENCES networks(id),name TEXT NOT NULL COLLATE NOCASE,enabled INTEGER NOT NULL DEFAULT 1,rev INTEGER NOT NULL DEFAULT 1,UNIQUE(network,name),UNIQUE(network,id));
CREATE TABLE devices(id TEXT PRIMARY KEY NOT NULL,network TEXT NOT NULL,member TEXT NOT NULL,name TEXT NOT NULL COLLATE NOCASE,ip TEXT NOT NULL,enabled INTEGER NOT NULL DEFAULT 1,rev INTEGER NOT NULL DEFAULT 1,FOREIGN KEY(network,member) REFERENCES members(network,id),UNIQUE(network,ip),UNIQUE(member,name));
CREATE TRIGGER keep_range BEFORE UPDATE OF cidr ON networks WHEN NEW.cidr<>OLD.cidr AND EXISTS(SELECT 1 FROM devices WHERE network=OLD.id) BEGIN SELECT RAISE(ABORT,'Remove devices before changing subnet'); END;
CREATE TRIGGER keep_members BEFORE DELETE ON networks WHEN EXISTS(SELECT 1 FROM members WHERE network=OLD.id) BEGIN SELECT RAISE(ABORT,'Remove members first'); END;
CREATE TRIGGER keep_devices BEFORE DELETE ON members WHEN EXISTS(SELECT 1 FROM devices WHERE member=OLD.id) BEGIN SELECT RAISE(ABORT,'Remove devices first'); END;
PRAGMA user_version=2;`

type Entry struct {
	ID, Name, IP           string
	Enabled, ParentEnabled bool
	Rev                    int
}

func (v Entry) Status() string {
	if !v.Enabled {
		return "disabled"
	}
	if !v.ParentEnabled {
		return "member disabled"
	}
	return "enabled"
}
func scope(parent string) (string, string, error) {
	if strings.HasPrefix(parent, "LNK-") {
		return "members", "network", nil
	}
	if strings.HasPrefix(parent, "MEM-") {
		return "devices", "member", nil
	}
	return "", "", errors.New("expected network or member ID")
}
func (s *Store) Entries(parent string) ([]Entry, error) {
	table, _, e := scope(parent)
	if e != nil {
		return nil, e
	}
	q := "SELECT n.id,m.id,m.name,'',m.enabled,1,m.rev FROM networks n LEFT JOIN members m ON n.id=m.network WHERE n.id=? ORDER BY m.name"
	if table == "devices" {
		q = "SELECT m.id,d.id,d.name,d.ip,d.enabled,m.enabled,d.rev FROM members m LEFT JOIN devices d ON m.id=d.member WHERE m.id=? ORDER BY d.name"
	}
	rows, e := s.db.Query(q, parent)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []Entry
	for rows.Next() {
		var v Entry
		var id string
		var key, name, ip sql.NullString
		var on, rev sql.NullInt64
		if e = rows.Scan(&id, &key, &name, &ip, &on, &v.ParentEnabled, &rev); e != nil {
			return nil, e
		}
		if !key.Valid {
			return []Entry{}, nil
		}
		v.ID = key.String
		v.Name = name.String
		v.IP = ip.String
		v.Enabled = on.Int64 == 1
		v.Rev = int(rev.Int64)
		out = append(out, v)
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	if out == nil {
		return nil, errors.New("parent not found")
	}
	return out, nil
}
func freeIP(tx *sql.Tx, net, cidr string) (string, error) {
	p, e := netip.ParsePrefix(cidr)
	if e != nil {
		return "", e
	}
	rows, e := tx.Query("SELECT ip FROM devices WHERE network=?", net)
	if e != nil {
		return "", e
	}
	defer rows.Close()
	used := map[string]bool{}
	for rows.Next() {
		var ip string
		if e = rows.Scan(&ip); e != nil {
			return "", e
		}
		used[ip] = true
	}
	if e = rows.Err(); e != nil {
		return "", e
	}
	for a := p.Addr().Next(); p.Contains(a.Next()); a = a.Next() {
		if !used[a.String()] {
			return a.String(), nil
		}
	}
	return "", errors.New("subnet full")
}
func (s *Store) Change(parent, op string, v Entry) error {
	table, col, e := scope(parent)
	if e != nil {
		return e
	}
	v.Name = strings.TrimSpace(v.Name)
	if op == "add" || op == "rename" {
		if v.Name == "" || !validText(v.Name, 64) {
			return errors.New("use 1–64 printable characters")
		}
	}
	tx, e := s.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if op == "add" {
		var id [8]byte
		if _, e = rand.Read(id[:]); e != nil {
			return e
		}
		if table == "members" {
			_, e = tx.Exec("INSERT INTO members(id,network,name) VALUES(?,?,?)", fmt.Sprintf("MEM-%X", id), parent, v.Name)
		} else {
			var net, cidr string
			if e = tx.QueryRow("SELECT n.id,n.cidr FROM networks n JOIN members m ON m.network=n.id WHERE m.id=?", parent).Scan(&net, &cidr); e != nil {
				return e
			}
			ip, err := freeIP(tx, net, cidr)
			if err != nil {
				return err
			}
			_, e = tx.Exec("INSERT INTO devices(id,network,member,name,ip) VALUES(?,?,?,?,?)", fmt.Sprintf("DEV-%X", id), net, parent, v.Name, ip)
		}
	} else {
		q := "UPDATE " + table + " SET rev=rev+1,"
		var args []any
		switch op {
		case "rename":
			q += "name=?"
			args = append(args, v.Name)
		case "enable", "disable":
			q += "enabled=?"
			args = append(args, op == "enable")
		case "delete":
			q = "DELETE FROM " + table
		default:
			return errors.New(rosterHelp)
		}
		res, err := tx.Exec(q+" WHERE "+col+"=? AND id=? AND rev=?", append(args, parent, v.ID, v.Rev)...)
		if err != nil {
			return err
		}
		if count, _ := res.RowsAffected(); count != 1 {
			return errors.New("record changed; refresh")
		}
	}
	if e != nil {
		if strings.Contains(e.Error(), "UNIQUE") {
			return errors.New("name already used")
		}
		return e
	}
	return tx.Commit()
}

const rosterHelp = "linka mesh members NETWORK_ID | devices MEMBER_ID\n  append: add NAME | rename ID NAME | enable ID | disable ID | delete ID --confirm"

func (s *Store) roster(a []string) error {
	bad := errors.New(rosterHelp)
	if len(a) < 2 {
		return bad
	}
	parent := a[1]
	t, _, e := scope(parent)
	if e != nil || t != a[0] {
		return bad
	}
	entries, e := s.Entries(parent)
	if e != nil {
		return e
	}
	if len(a) > 2 {
		op := a[2]
		var v Entry
		switch {
		case op == "add" && len(a) == 4:
			v.Name = a[3]
		case len(a) == 4 && (op == "enable" || op == "disable"), len(a) == 5 && (op == "rename" || op == "delete" && a[4] == "--confirm"):
			for _, x := range entries {
				if x.ID == a[3] {
					v = x
					break
				}
			}
			if v.ID == "" {
				return errors.New("ID not found in this group")
			}
			if op == "rename" {
				v.Name = a[4]
			}
		default:
			return bad
		}
		if e = s.Change(parent, op, v); e != nil {
			return e
		}
		entries, e = s.Entries(parent)
		if e != nil {
			return e
		}
	}
	fmt.Println("ID                    RESERVED IP      LOCAL STATUS     NAME")
	for _, v := range entries {
		fmt.Printf("%-21s %-16s %-16s %s\n", v.ID, v.IP, v.Status(), v.Name)
	}
	return nil
}
