package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type feed struct {
	Key, Name, URL          string
	Every                   int
	Updated                 time.Time
	IDs                     []string
	Added, Removed, Skipped int
	Total, Used, Expire     int64
}
type catalog struct {
	Feeds  map[string]*feed
	Hidden map[string]bool
}

func file(dir, key string) string { return filepath.Join(filepath.Dir(dir), key+".json") }
func writeJSON(p string, v any) error {
	if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	if tracked(p) {
		return storeState(p, b)
	}
	f, e := os.CreateTemp(filepath.Dir(p), ".save-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), p)
}
func readJSON(p string, v any) error {
	if tracked(p) {
		return readState(p, v)
	}
	b, e := os.ReadFile(p)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}
func catalogFor(dir string) catalog {
	c := catalog{map[string]*feed{}, map[string]bool{}}
	readJSON(file(dir, "subscriptions"), &c)
	return c
}
func (c catalog) list(dir string) []feed {
	var a []feed
	for _, f := range c.Feeds {
		v := *f
		v.URL = ""
		a = append(a, v)
	}
	legacy := map[string]int{}
	files, _ := os.ReadDir(dir)
	for _, p := range files {
		id := strings.TrimSuffix(p.Name(), ".json")
		j := len(id) - 4
		if id == p.Name() || j < 1 || id[j] != '-' || c.Hidden[id] {
			continue
		}
		if _, e := strconv.Atoi(id[j+1:]); e == nil {
			legacy[id[:j]]++
		}
	}
	for key, n := range legacy {
		if c.Feeds[key] == nil {
			a = append(a, feed{Key: key, Name: key, IDs: make([]string, n)})
		}
	}
	sort.Slice(a, func(i, j int) bool { return a[i].Key < a[j].Key })
	return a
}
func (f *feed) info(header string) {
	f.Total = 0
	f.Used = 0
	f.Expire = 0
	for _, kv := range strings.Split(header, ";") {
		k, v, _ := strings.Cut(strings.TrimSpace(kv), "=")
		n, _ := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if n < 0 {
			continue
		}
		switch strings.ToLower(k) {
		case "total":
			f.Total = n
		case "upload", "download":
			f.Used += n
		case "expire":
			f.Expire = n
		}
	}
}
func (f feed) quota() string {
	if f.Total <= 0 {
		return "Not provided"
	}
	return volume(max(0, f.Total-f.Used)) + " / " + volume(f.Total)
}
func (f feed) expiry() string {
	if f.Expire <= 0 {
		return "Not provided"
	}
	return time.Unix(f.Expire, 0).Format("2006-01-02")
}
func syncFeed(dir string, c catalog, key, src string) error {
	f := c.Feeds[key]
	fresh := f == nil
	if fresh {
		f = &feed{Key: key, Name: key}
	}
	if src == "" {
		src = f.URL
	}
	var header string
	links, e := subscription(src, &header)
	if e != nil {
		return e
	}
	known := map[[32]byte]string{}
	old := map[string]bool{}
	for _, id := range f.IDs {
		old[id] = true
	}
	entries, _ := os.ReadDir(dir)
	for _, entry := range entries {
		id := strings.TrimSuffix(entry.Name(), ".json")
		if id == entry.Name() || !strings.HasPrefix(id, key+"-") || len(id) != len(key)+4 {
			continue
		}
		if _, e := strconv.Atoi(id[len(key)+1:]); e != nil {
			continue
		}
		b, e := os.ReadFile(filepath.Join(dir, entry.Name()))
		if e != nil {
			continue
		}
		h := sha256.Sum256(b)
		if known[h] == "" || old[id] {
			known[h] = id
		}
	}
	seen := map[[32]byte]bool{}
	var ids []string
	added, skip, next := 0, 0, 1
	for _, link := range links {
		b, e := convert(link)
		h := sha256.Sum256(b)
		if e != nil || seen[h] {
			skip++
			continue
		}
		id := known[h]
		if id == "" {
			for next <= 999 {
				id = fmt.Sprintf("%s-%03d", key, next)
				next++
				if _, err := os.Stat(filepath.Join(dir, id+".json")); os.IsNotExist(err) {
					break
				}
				id = ""
			}
			if id == "" {
				return errors.New("profile limit reached")
			}
			if e = saveProfile(dir, id, b); e != nil {
				skip++
				continue
			}
		}
		if e = putTitle(dir, id, displayTitle(link)); e != nil {
			return e
		}
		if !old[id] {
			added++
		}
		delete(old, id)
		delete(c.Hidden, id)
		ids = append(ids, id)
		seen[h] = true
	}
	if len(ids) == 0 {
		return errors.New("no usable servers; previous subscription retained")
	}
	for id := range old {
		c.Hidden[id] = true
	}
	f.URL = src
	f.IDs = ids
	f.Added = added
	f.Removed = len(old)
	f.Skipped = skip
	f.Updated = time.Now()
	f.info(header)
	c.Feeds[key] = f
	if e = writeJSON(file(dir, "subscriptions"), c); e != nil {
		return e
	}
	fmt.Printf("Imported %s · %d servers · +%d -%d · skipped %d\n", key, len(ids), added, len(old), skip)
	return nil
}
func schedule() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".config/systemd/user")
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	for ext, body := range map[string]string{"service": "[Service]\nType=oneshot\nExecStart=" + strconv.Quote(strings.ReplaceAll(exe, "%", "%%")) + " sub due\nUMask=0077\n", "timer": "[Timer]\nOnCalendar=*:0/5\nPersistent=true\n[Install]\nWantedBy=timers.target\n"} {
		if e := os.WriteFile(filepath.Join(dir, "linka-refresh."+ext), []byte(body), 0600); e != nil {
			return e
		}
	}
	if e := command("systemctl", "--user", "daemon-reload"); e != nil {
		return e
	}
	return command("systemctl", "--user", "enable", "--now", "linka-refresh.timer")
}
func manage(dir string, args []string, src string) error {
	lock, e := os.OpenFile(file(dir, "subscriptions")+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return e
	}
	defer lock.Close()
	if syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return errors.New("update in progress")
	}
	c := catalog{map[string]*feed{}, map[string]bool{}}
	if e = readJSON(file(dir, "subscriptions"), &c); e != nil {
		return e
	}
	if len(args) == 0 || args[0] == "list" {
		for _, f := range c.list(dir) {
			fmt.Println(f.Key, f.Name, len(f.IDs), f.quota(), f.expiry())
		}
		return nil
	}
	if args[0] == "due" || args[0] == "update" && len(args) == 1 {
		var err error
		for k, f := range c.Feeds {
			if args[0] == "due" && (f.Every == 0 || time.Since(f.Updated) < time.Duration(f.Every)*time.Hour) {
				continue
			}
			if e := syncFeed(dir, c, k, ""); e != nil {
				err = e
			}
		}
		return err
	}
	if len(args) < 2 || !validName.MatchString(args[1]) {
		return errors.New("subscription key required")
	}
	key := args[1]
	f := c.Feeds[key]
	if src != "" {
		return syncFeed(dir, c, key, src)
	}
	if f == nil {
		return errors.New("import the URL once using the same group key")
	}
	switch args[0] {
	case "update":
		return syncFeed(dir, c, key, "")
	case "delete":
		for _, id := range f.IDs {
			c.Hidden[id] = true
		}
		delete(c.Feeds, key)
	case "rename":
		if len(args) != 3 || strings.TrimSpace(args[2]) == "" {
			return errors.New("enter display name")
		}
		f.Name = clean(args[2])
	case "interval":
		if len(args) != 3 {
			return errors.New("hours required")
		}
		n, e := strconv.Atoi(args[2])
		if e != nil || n < 0 || n > 8760 {
			return errors.New("0–8760 hours")
		}
		if n > 0 {
			if e = schedule(); e != nil {
				return e
			}
		}
		f.Every = n
	default:
		return errors.New("sub list | update [KEY] | rename KEY NAME | interval KEY HOURS | delete KEY")
	}
	if e = writeJSON(file(dir, "subscriptions"), c); e != nil {
		return e
	}
	fmt.Println("Saved", key)
	return nil
}
