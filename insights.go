package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type totals struct{ rx, tx int64 }

func ingest() error {
	scan := bufio.NewScanner(os.Stdin)
	scan.Buffer(make([]byte, 4096), 4194304)
	prev := map[string]totals{}
	current := map[string]totals{}
	last := time.Now()
	for scan.Scan() {
		var msg struct {
			Type string
			Data json.RawMessage
		}
		if json.Unmarshal(scan.Bytes(), &msg) != nil {
			continue
		}
		if msg.Type == "map" {
			var values map[string]map[string]int64
			if json.Unmarshal(msg.Data, &values) != nil {
				continue
			}
			for k, apps := range values {
				for name, n := range apps {
					if name == "sing-box" || n < 0 {
						continue
					}
					t := current[name]
					if k == "@rx" {
						t.rx = n
					} else if k == "@tx" {
						t.tx = n
					}
					current[name] = t
				}
			}
		} else if msg.Type == "printf" {
			now := time.Now()
			dt := now.Sub(last).Seconds()
			last = now
			t, e := db.Begin()
			if e != nil {
				return e
			}
			for name, v := range current {
				old := prev[name]
				rx, tx := max(0, v.rx-old.rx), max(0, v.tx-old.tx)
				if rx+tx == 0 {
					continue
				}
				_, e = t.Exec(`INSERT INTO apps VALUES(?,?,?,?,?,?,?) ON CONFLICT(day,name) DO UPDATE SET rx=rx+excluded.rx,tx=tx+excluded.tx,down=excluded.down,up=excluded.up,seen=excluded.seen`, now.Format("2006-01-02"), clean(name), rx, tx, float64(rx)/dt, float64(tx)/dt, now.Unix())
				if e != nil {
					t.Rollback()
					return e
				}
			}
			if _, e = t.Exec("INSERT OR REPLACE INTO state VALUES('heartbeat',?)", now.Unix()); e != nil {
				t.Rollback()
				return e
			}
			if e = t.Commit(); e != nil {
				return e
			}
			prev = current
			current = map[string]totals{}
		}
	}
	if e := scan.Err(); e != nil {
		return e
	}
	return errors.New("collector stream ended")
}
func appRows(day string) []string {
	if db == nil {
		return []string{"Database unavailable"}
	}
	now := time.Now()
	if day == "" {
		day = now.Format("2006-01-02")
	}
	var beat int64
	db.QueryRow("SELECT data FROM state WHERE name='heartbeat'").Scan(&beat)
	status := "LIVE"
	if now.Unix()-beat > 7 {
		status = "OFFLINE"
	}
	a := []string{status + "   " + day + "   TCP + UDP · user apps", fmt.Sprintf("%-15s %10s %10s %11s", "Application", "Down/s", "Up/s", "Total")}
	rows, e := db.Query("SELECT name,rx,tx,down,up,seen FROM apps WHERE day=? ORDER BY rx+tx DESC", day)
	if e != nil {
		return []string{e.Error()}
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var rx, tx, seen int64
		var down, up float64
		if rows.Scan(&name, &rx, &tx, &down, &up, &seen) != nil {
			continue
		}
		if now.Unix()-seen >= 3 || status != "LIVE" {
			down = 0
			up = 0
		}
		a = append(a, fmt.Sprintf("%s %10s %10s %11s", fit(clean(name), 15), volume(int64(down)), volume(int64(up)), volume(rx+tx)))
	}
	if len(a) == 2 {
		a = append(a, "No application samples yet")
	}
	return a
}
func appsCLI(args []string) error {
	day := ""
	if len(args) > 1 {
		day = args[1]
		if _, e := time.Parse("2006-01-02", day); e != nil {
			return e
		}
	}
	fmt.Println(strings.Join(appRows(day), "\n"))
	return nil
}
