package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var db *sql.DB

func tracked(path string) bool {
	k := filepath.Base(path)
	return db != nil && (k == "metrics.json" || k == "events.json" || k == "health.json" || strings.HasPrefix(k, "speed-") && strings.HasSuffix(k, ".json"))
}
func openStore(dir string) error {
	if e := openBaseStore(dir); e != nil {
		return e
	}
	if _, e := db.Exec(accessSchema + serviceSchema); e != nil {
		db.Close()
		return e
	}
	return securityInit()
}
func openBaseStore(dir string) error {
	path := filepath.Join(filepath.Dir(dir), "linka.db")
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return e
	}
	f.Close()
	conn, e := sql.Open("sqlite3", path+"?_busy_timeout=5000&_journal_mode=WAL&_synchronous=NORMAL&_txlock=immediate&_foreign_keys=on")
	if e != nil {
		return e
	}
	conn.SetMaxOpenConns(1)
	db = conn
	var version int
	if e = db.QueryRow("PRAGMA user_version").Scan(&version); e != nil {
		return e
	}
	if version == 1 {
		return nil
	}
	if version > 1 {
		return errors.New("newer Linka database")
	}
	tx, e := db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = tx.QueryRow("PRAGMA user_version").Scan(&version); e != nil {
		return e
	}
	if version == 1 {
		return nil
	}
	_, e = tx.Exec(`
 CREATE TABLE state(name TEXT PRIMARY KEY, data BLOB NOT NULL);
 CREATE TABLE apps(day TEXT, name TEXT, rx INTEGER, tx INTEGER, down REAL, up REAL, seen INTEGER, PRIMARY KEY(day,name));
 CREATE TABLE traffic(day TEXT PRIMARY KEY,rx INTEGER,tx INTEGER,seconds INTEGER,stops INTEGER);
 CREATE TABLE checks(profile TEXT,at TEXT,ms INTEGER,score INTEGER,PRIMARY KEY(profile,at));
 CREATE INDEX checks_time ON checks(at);
 CREATE TABLE speeds(profile TEXT,at TEXT,download REAL,upload REAL,rtt REAL,jitter REAL,PRIMARY KEY(profile,at));
 CREATE TABLE profiles(id TEXT PRIMARY KEY,title TEXT);
 CREATE INDEX titles ON profiles(title COLLATE NOCASE);
 PRAGMA user_version=1;`)
	if e != nil {
		return e
	}
	entries, e := os.ReadDir(filepath.Dir(path))
	if e != nil {
		return e
	}
	for _, f := range entries {
		if tracked(f.Name()) && f.Type().IsRegular() {
			b, e := os.ReadFile(filepath.Join(filepath.Dir(path), f.Name()))
			if e != nil {
				return e
			}
			if e = putState(tx, f.Name(), b, true); e != nil {
				return e
			}
		}
	}
	return tx.Commit()
}
func putState(tx *sql.Tx, k string, b []byte, initial bool) error {
	if !json.Valid(b) {
		return fmt.Errorf("invalid %s", k)
	}
	_, err := tx.Exec("INSERT OR REPLACE INTO state VALUES(?,?)", k, b)
	if err != nil {
		return err
	}
	switch {
	case k == "metrics.json":
		var v metrics
		if e := json.Unmarshal(b, &v); e != nil {
			return e
		}
		for day, u := range v.Days {
			if !initial && day != time.Now().Format("2006-01-02") {
				continue
			}
			if _, err = tx.Exec("INSERT OR REPLACE INTO traffic VALUES(?,?,?,?,?)", day, u.Down, u.Up, u.Seconds, u.Stops); err != nil {
				return err
			}
		}
	case k == "health.json":
		var h history
		if e := json.Unmarshal(b, &h); e != nil {
			return e
		}
		for id, a := range h {
			if !initial && len(a) > 0 {
				a = a[len(a)-1:]
			}
			for _, v := range a {
				if _, err = tx.Exec("INSERT OR IGNORE INTO checks VALUES(?,?,?,?)", id, v.At.UTC().Format(time.RFC3339Nano), v.MS, v.Score); err != nil {
					return err
				}
			}
		}
	case strings.HasPrefix(k, "speed-"):
		var v speed
		if e := json.Unmarshal(b, &v); e != nil {
			return e
		}
		_, err = tx.Exec("INSERT OR IGNORE INTO speeds VALUES(?,?,?,?,?,?)", v.ID, v.At.UTC().Format(time.RFC3339Nano), v.Down, v.Up, v.RTT, v.Jitter)
	}
	return err
}
func storeState(p string, b []byte) error {
	tx, e := db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = putState(tx, filepath.Base(p), b, false); e != nil {
		return e
	}
	return tx.Commit()
}
func readState(p string, v any) error {
	var b []byte
	e := db.QueryRow("SELECT data FROM state WHERE name=?", filepath.Base(p)).Scan(&b)
	if e == sql.ErrNoRows {
		return nil
	}
	if e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}
func indexProfiles(dir string) error {
	entries, e := os.ReadDir(dir)
	if e != nil {
		return e
	}
	hidden := catalogFor(dir).Hidden
	t, e := db.Begin()
	if e != nil {
		return e
	}
	defer t.Rollback()
	if _, e = t.Exec("DELETE FROM profiles"); e != nil {
		return e
	}
	for _, f := range entries {
		id := strings.TrimSuffix(f.Name(), ".json")
		if id == f.Name() || hidden[id] || !validName.MatchString(id) {
			continue
		}
		if _, e = t.Exec("INSERT INTO profiles VALUES(?,?)", id, titleFor(dir, id)); e != nil {
			return e
		}
	}
	return t.Commit()
}
func reports(dir string, args []string) error {
	if args[0] == "find" {
		if e := indexProfiles(dir); e != nil {
			return e
		}
		q := strings.Join(args[1:], " ")
		rows, e := db.Query("SELECT id,title FROM profiles WHERE instr(lower(id||' '||title),lower(?))>0 ORDER BY id", q)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var id, name string
			if e = rows.Scan(&id, &name); e != nil {
				return e
			}
			fmt.Println(id, name)
		}
		return rows.Err()
	}
	period := "day"
	if len(args) > 1 {
		period = args[1]
	}
	width := map[string]int{"day": 10, "month": 7, "year": 4}[period]
	if width == 0 {
		return errors.New("report day|month|year")
	}
	rows, e := db.Query("SELECT substr(day,1,?) AS span,sum(rx),sum(tx),sum(seconds),sum(stops) FROM traffic GROUP BY span ORDER BY span DESC", width)
	if e != nil {
		return e
	}
	defer rows.Close()
	fmt.Println("PERIOD       DOWNLOAD    UPLOAD      UPTIME      STOPS")
	for rows.Next() {
		var label string
		var rx, tx, secs, stops int64
		if e = rows.Scan(&label, &rx, &tx, &secs, &stops); e != nil {
			return e
		}
		fmt.Printf("%-12s %-11s %-11s %-11s %d\n", label, volume(rx), volume(tx), time.Duration(secs)*time.Second, stops)
	}
	return rows.Err()
}
