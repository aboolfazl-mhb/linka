package mesh

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

const historyHelp = "linka mesh history NETWORK_ID [YYYY-MM-DD] [--json]"
const schema5 = `
CREATE TABLE daily(network TEXT REFERENCES networks(id) ON DELETE CASCADE,day TEXT NOT NULL,rx INTEGER NOT NULL,tx INTEGER NOT NULL,starts INTEGER NOT NULL,PRIMARY KEY(network,day));
CREATE TABLE mesh_events(seq INTEGER PRIMARY KEY AUTOINCREMENT,network TEXT REFERENCES networks(id) ON DELETE CASCADE,at INTEGER NOT NULL,day TEXT NOT NULL,device TEXT NOT NULL,kind TEXT NOT NULL);
CREATE INDEX mesh_event_day ON mesh_events(network,day,seq);
PRAGMA user_version=5;`

var zone, _ = time.LoadLocation("Asia/Tehran")

func Day(offset int) string { return time.Now().In(zone).AddDate(0, 0, offset).Format(time.DateOnly) }

type Event struct {
	Seq                   int64
	At                    time.Time
	Network, Device, Kind string
}
type Report struct {
	Day            string
	RX, TX, Starts int64
	Events         []Event
}

func (s *Store) History(id, day string) (Report, error) {
	r := Report{Day: day, Events: []Event{}}
	if _, e := time.Parse(time.DateOnly, day); e != nil {
		return r, errors.New(historyHelp)
	}
	e := s.db.QueryRow("SELECT COALESCE(d.rx,0),COALESCE(d.tx,0),COALESCE(d.starts,0) FROM networks n LEFT JOIN daily d ON d.network=n.id AND d.day=? WHERE n.id=?", day, id).Scan(&r.RX, &r.TX, &r.Starts)
	if e != nil {
		return r, e
	}
	r.Events, e = events(s.db, id, day, 100)
	return r, e
}
func events(db *sql.DB, id, day string, n int) ([]Event, error) {
	q := "SELECT e.seq,e.at,n.name,e.device,e.kind FROM mesh_events e JOIN networks n ON n.id=e.network "
	var args []any
	if id != "" {
		q += " WHERE e.network=? AND e.day=? "
		args = []any{id, day}
	}
	rows, e := db.Query(q+" ORDER BY e.seq DESC LIMIT ?", append(args, n)...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	a := []Event{}
	for rows.Next() {
		var v Event
		var ts int64
		if e = rows.Scan(&v.Seq, &ts, &v.Network, &v.Device, &v.Kind); e != nil {
			return nil, e
		}
		v.At = time.Unix(ts, 0).In(zone)
		a = append(a, v)
	}
	return a, rows.Err()
}
func Latest(root string, n int) []Event {
	if _, err := os.Stat(filepath.Join(root, "mesh.db")); err != nil {
		return nil
	}
	db, e := sql.Open("sqlite3", filepath.Join(root, "mesh.db")+"?mode=ro&_busy_timeout=100")
	if e != nil {
		return nil
	}
	defer db.Close()
	a, _ := events(db, "", "", n)
	return a
}
func (s *Store) historyCLI(a []string) error {
	asJSON := a[len(a)-1] == "--json"
	if asJSON {
		a = a[:len(a)-1]
	}
	if len(a) < 2 || len(a) > 3 {
		return errors.New(historyHelp)
	}
	day := Day(0)
	if len(a) == 3 {
		day = a[2]
	}
	r, e := s.History(a[1], day)
	if e != nil {
		return e
	}
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(r)
	}
	fmt.Printf("%s Tehran · %d starts · RX %d B · TX %d B\n", day, r.Starts, r.RX, r.TX)
	for _, v := range r.Events {
		fmt.Println(v.At.Format("15:04:05"), v.Kind, v.Device)
	}
	return nil
}

type record struct {
	deviceID                  string
	s                         *Store
	net, local, mode, partial string
	up                        bool
	rx, tx                    int64
	seen                      map[string]string
	names                     map[string]string
	warned                    bool
}

func (s *Store) recorder(id string, via bool) (*record, error) {
	r := &record{s: s, deviceID: id, mode: "Direct", seen: map[string]string{}, names: map[string]string{}}
	if via {
		r.mode = "Relay"
	}
	e := s.db.QueryRow("SELECT network,name FROM devices WHERE id=?", id).Scan(&r.net, &r.local)
	return r, e
}
func (r *record) warn(e error) {
	if e != nil && !r.warned {
		fmt.Fprintln(os.Stderr, "Mesh history write failed:", e)
		r.warned = true
	}
}
func (r *record) event(kind, device string) {
	now := time.Now().In(zone)
	_, e := r.s.db.Exec("INSERT INTO mesh_events(network,at,day,device,kind) VALUES(?,?,?,?,?)", r.net, now.Unix(), now.Format(time.DateOnly), device, kind)
	r.warn(e)
}
func (r *record) finish() {
	if r.up {
		r.event(r.mode+" down", r.local)
	} else {
		r.event(r.mode+" start failed", r.local)
	}
}
func (r *record) meter(rx, tx int64) {
	if rx < 0 || tx < 0 {
		return
	}
	starts := 0
	if !r.up {
		starts = 1
		r.up = true
		r.event(r.mode+" up", r.local)
	}
	dx, dy := rx-r.rx, tx-r.tx
	if dx < 0 {
		dx = rx
	}
	if dy < 0 {
		dy = tx
	}
	if starts == 0 && dx == 0 && dy == 0 {
		return
	}
	e := r.s.account(r.net, Day(0), dx, dy, starts, r.deviceID, r.local)
	if e == nil {
		r.rx = rx
		r.tx = tx
	}
	r.warn(e)
}
func (r *record) handshakes(fields []string, now int64) {
	if len(fields)%2 != 0 {
		return
	}
	current := map[string]string{}
	for j := 0; j < len(fields); j += 2 {
		k := fields[j]
		ts, e := strconv.ParseInt(fields[j+1], 10, 64)
		if e != nil {
			return
		}
		st := "Peer waiting"
		if ts > 0 {
			st = "Handshake recent"
			if now-ts > 180 {
				st = "Handshake stale"
			}
		}
		current[k] = st
		if r.seen[k] == st {
			continue
		}
		var name string
		if r.s.db.QueryRow("SELECT d.name FROM devices d JOIN identities i ON i.device=d.id WHERE d.network=? AND i.pub=?", r.net, k).Scan(&name) != nil {
			name = "Peer"
		}
		r.names[k] = name
		r.event(st, name)
	}
	for k := range r.seen {
		if _, ok := current[k]; !ok {
			r.event("Peer removed", r.names[k])
			delete(r.names, k)
		}
	}
	r.seen = current
}
func (r *record) Write(b []byte) (int, error) {
	lines := strings.Split(r.partial+string(b), "\n")
	r.partial = lines[len(lines)-1]
	for _, line := range lines[:len(lines)-1] {
		switch {
		case strings.HasPrefix(line, "METER "):
			var rx, tx int64
			if _, e := fmt.Sscanf(line, "METER %d %d", &rx, &tx); e == nil {
				r.meter(rx, tx)
			}
		case strings.HasPrefix(line, "HS "):
			r.handshakes(strings.Fields(line[3:]), time.Now().Unix())
			if os.Getenv("LINKA_PANEL") == "1" {
				fmt.Println(line)
			}
		default:
			fmt.Println(line)
		}
	}
	return len(b), nil
}
func emitMeter(name string) {
	read := func(key string) (int64, error) {
		b, e := os.ReadFile("/sys/class/net/" + name + "/statistics/" + key + "_bytes")
		if e != nil {
			return 0, e
		}
		return strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	}
	rx, e := read("rx")
	tx, f := read("tx")
	if e == nil && f == nil {
		fmt.Println("METER", rx, tx)
	}
}
