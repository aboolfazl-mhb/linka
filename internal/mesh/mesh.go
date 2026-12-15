// Package mesh manages local network definitions. It does not configure interfaces.
package mesh

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Network struct {
	ID, Name, CIDR, Description, Created, Updated string
	Revision                                      int
}
type Store struct{ db *sql.DB }

func Open(root string) (*Store, error) {
	if e := os.MkdirAll(root, 0700); e != nil {
		return nil, e
	}
	path := filepath.Join(root, "mesh.db")
	f, e := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	f.Close()
	db, e := sql.Open("sqlite3", path+"?_busy_timeout=4000&_txlock=immediate&_journal_mode=WAL&_foreign_keys=on")
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(1)
	if e = migrate(db); e != nil {
		db.Close()
		return nil, e
	}
	return &Store{db}, nil
}
func (s *Store) Close() { s.db.Close() }
func migrate(db *sql.DB) error {
	tx, e := db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var v int
	if e = tx.QueryRow("PRAGMA user_version").Scan(&v); e != nil {
		return e
	}
	switch v {
	case 0:
		_, e = tx.Exec(`CREATE TABLE networks(
 id TEXT PRIMARY KEY NOT NULL,name TEXT NOT NULL COLLATE NOCASE UNIQUE,
 cidr TEXT NOT NULL UNIQUE,description TEXT NOT NULL,
 created TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,updated TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
 revision INTEGER NOT NULL DEFAULT 1);
 PRAGMA user_version=1;`)
		if e != nil {
			return e
		}
		fallthrough
	case 1:
		if _, e = tx.Exec(schema2); e != nil {
			return e
		}
		fallthrough
	case 2:
		if _, e = tx.Exec("CREATE TABLE identities(device TEXT PRIMARY KEY NOT NULL REFERENCES devices(id) ON DELETE CASCADE,secret TEXT,pub TEXT UNIQUE NOT NULL,endpoint TEXT NOT NULL DEFAULT '-'); PRAGMA user_version=3;"); e != nil {
			return e
		}
		fallthrough
	case 3:
		if _, e = tx.Exec("ALTER TABLE members ADD COLUMN policy TEXT NOT NULL DEFAULT 'all';PRAGMA user_version=4;"); e != nil {
			return e
		}
		fallthrough
	case 4:
		if _, e = tx.Exec(schema5); e != nil {
			return e
		}
		fallthrough
	case 5:
		if _, e = tx.Exec(schema6); e != nil {
			return e
		}
		fallthrough
	case 6:
		if _, e = tx.Exec(schema7); e != nil {
			return e
		}
		fallthrough
	case 7:
	default:
		return fmt.Errorf("unsupported mesh schema %d", v)
	}
	return tx.Commit()
}

type query interface {
	Query(string, ...any) (*sql.Rows, error)
}

func list(q query) ([]Network, error) {
	rows, e := q.Query("SELECT id,name,cidr,description,created,updated,revision FROM networks ORDER BY name,id")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var a []Network
	for rows.Next() {
		var n Network
		if e = rows.Scan(&n.ID, &n.Name, &n.CIDR, &n.Description, &n.Created, &n.Updated, &n.Revision); e != nil {
			return nil, e
		}
		a = append(a, n)
	}
	return a, rows.Err()
}
func (s *Store) List() ([]Network, error) { return list(s.db) }
func (s *Store) Get(id string) (Network, error) {
	a, e := s.List()
	if e != nil {
		return Network{}, e
	}
	for _, n := range a {
		if n.ID == id {
			return n, nil
		}
	}
	return Network{}, errors.New("network ID not found")
}
func validText(v string, max int) bool {
	if !utf8.ValidString(v) || utf8.RuneCountInString(v) > max {
		return false
	}
	for _, r := range v {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return false
		}
	}
	return true
}
func checkRoutes(p netip.Prefix) error {
	if p.Overlaps(netip.MustParsePrefix("172.30.255.0/30")) {
		return errors.New("overlaps Linka TUN")
	}
	b, e := exec.Command("ip", "-4", "route", "show", "table", "main").Output()
	if e != nil {
		return errors.New("cannot verify local routes (iproute2 required)")
	}
	for _, line := range strings.Split(string(b), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		r, e := netip.ParsePrefix(fields[0])
		if e == nil && r.Bits() > 0 && p.Overlaps(r) {
			return fmt.Errorf("overlaps local route %s", r)
		}
	}
	return nil
}
func (s *Store) Save(n Network) (Network, error) {
	return s.save(n, nil)
}
func (s *Store) save(n Network, initNetwork func(*sql.Tx, Network) error) (Network, error) {
	n.Name = strings.TrimSpace(n.Name)
	n.Description = strings.TrimSpace(n.Description)
	if n.Name == "" || !validText(n.Name, 64) || !validText(n.Description, 240) {
		return n, errors.New("name 1–64 chars, description up to 240; no controls")
	}
	p, e := netip.ParsePrefix(strings.TrimSpace(n.CIDR))
	if e != nil || !p.Addr().Is4() || !p.Addr().IsPrivate() || p != p.Masked() || p.Bits() > 30 {
		return n, errors.New("use a private IPv4 network, e.g. 10.77.0.0/24")
	}
	valid := false
	for _, base := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"} {
		r := netip.MustParsePrefix(base)
		if r.Contains(p.Addr()) && p.Bits() >= r.Bits() {
			valid = true
		}
	}
	if !valid {
		return n, errors.New("range outside private space")
	}
	n.CIDR = p.String()
	if e = checkRoutes(p); e != nil {
		return n, e
	}
	tx, e := s.db.Begin()
	if e != nil {
		return n, e
	}
	defer tx.Rollback()
	a, e := list(tx)
	if e != nil {
		return n, e
	}
	for _, v := range a {
		if v.ID == n.ID {
			continue
		}
		if strings.EqualFold(n.Name, v.Name) {
			return n, errors.New("name already exists")
		}
		r, err := netip.ParsePrefix(v.CIDR)
		if err != nil {
			return n, err
		}
		if p.Overlaps(r) {
			return n, fmt.Errorf("overlaps %s", v.Name)
		}
	}
	if n.ID == "" {
		var id [8]byte
		if _, e = rand.Read(id[:]); e != nil {
			return n, e
		}
		n.ID = fmt.Sprintf("LNK-%X", id)
		_, e = tx.Exec("INSERT INTO networks(id,name,cidr,description) VALUES(?,?,?,?)", n.ID, n.Name, n.CIDR, n.Description)
	} else {
		var res sql.Result
		res, e = tx.Exec("UPDATE networks SET name=?,cidr=?,description=?,updated=CURRENT_TIMESTAMP,revision=revision+1 WHERE id=? AND revision=?", n.Name, n.CIDR, n.Description, n.ID, n.Revision)
		if e == nil {
			if num, _ := res.RowsAffected(); num != 1 {
				return n, errors.New("network changed or removed; refresh")
			}
		}
	}
	if e != nil {
		return n, e
	}
	if initNetwork != nil {
		if e = initNetwork(tx, n); e != nil {
			return n, e
		}
	}
	if e = tx.Commit(); e != nil {
		return n, e
	}
	return s.Get(n.ID)
}
func (s *Store) Delete(n Network) error {
	res, e := s.db.Exec("DELETE FROM networks WHERE id=? AND revision=?", n.ID, n.Revision)
	if e != nil {
		return e
	}
	if num, _ := res.RowsAffected(); num != 1 {
		return errors.New("network changed or removed; refresh")
	}
	return nil
}

const Help = "linka mesh list | show ID | create NAME CIDR [DESCRIPTION] | edit ID NAME CIDR [DESCRIPTION] | delete ID --confirm"

func CLI(root string, args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" {
		fmt.Println(Help + "\n" + rosterHelp + "\n" + tunnelHelp + "\n" + accessHelp + "\n" + inviteHelp + "\n" + relayHelp + "\n" + healthHelp + "\n" + historyHelp + "\n" + usageHelp)
		return nil
	}
	s, e := Open(root)
	if e != nil {
		return e
	}
	defer s.Close()
	var n Network
	switch args[0] {
	case "budget", "usage":
		return s.usageCLI(args)
	case "history":
		return s.historyCLI(args)
	case "health":
		return s.healthCLI(args)
	case "relay":
		if len(args) != 2 {
			return errors.New(relayHelp)
		}
		return serveRelay(args[1])
	case "via":
		return s.via(args)
	case "access":
		if len(args) < 2 || len(args) > 3 {
			return errors.New(accessHelp)
		}
		policy := ""
		if len(args) == 3 {
			policy = args[2]
		}
		value, err := s.Access(args[1], policy)
		if err == nil {
			fmt.Println(value)
		}
		return err
	case "invite", "join":
		return s.pair(args)
	case "tunnel":
		return s.tunnel(args[1:])
	case "members", "devices":
		return s.roster(args)
	case "list":
		a, e := s.List()
		if e != nil {
			return e
		}
		fmt.Println("NETWORK ID            PRIVATE SUBNET      NAME")
		for _, v := range a {
			fmt.Printf("%-21s %-19s %s\n", v.ID, v.CIDR, v.Name)
		}
		return nil
	case "show", "edit", "delete":
		if len(args) < 2 {
			return errors.New(Help)
		}
		n, e = s.Get(args[1])
		if e != nil {
			return e
		}
		if args[0] == "delete" {
			if len(args) != 3 || args[2] != "--confirm" {
				return errors.New("append --confirm to delete " + n.ID)
			}
			return s.Delete(n)
		}
		if args[0] == "edit" {
			args = args[1:]
			args[0] = "create"
		}
	case "create":
	default:
		return errors.New(Help)
	}
	if args[0] == "create" {
		if len(args) < 3 || len(args) > 4 {
			return errors.New(Help)
		}
		n.Name = args[1]
		n.CIDR = args[2]
		if len(args) == 4 {
			n.Description = args[3]
		}
		n, e = s.Save(n)
		if e != nil {
			return e
		}
	}
	fmt.Printf("%s  %s  %s\n%s\nCreated %s UTC · Updated %s UTC · CLI: linka mesh tunnel\n", n.ID, n.Name, n.CIDR, n.Description, n.Created, n.Updated)
	return nil
}
