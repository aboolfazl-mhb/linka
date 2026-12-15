package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// The privileged meter owns history. The panel only reads a separate projection.
type userActivity struct {
	Since                         int64
	Total                         lanTotals
	Days                          map[string]lanTotals
	Last                          int64
	Endpoint, State, SelectedExit string
	ExitDown                      bool
}
type activityBook struct {
	Events  []securityEvent
	Pools   usageBook
	At      int64
	Clients map[int64]userActivity
}
type observedPeer struct {
	ip   string
	last int64
}

func observeEndpoint(raw string) string {
	if prefix, rest, ok := strings.Cut(raw, ":"); ok {
		switch prefix {
		case "tcp4-server", "tcp6-server", "udp4", "udp6", "udp", "tcp-server":
			raw = rest
		}
	}
	host, _, err := net.SplitHostPort(raw)
	if err != nil {
		return ""
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.String()
	}
	return ""
}
func ovObservations(raw string) map[string]observedPeer {
	seen := map[string]observedPeer{}
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Split(line, "\t")
		if len(f) < 9 || f[0] != "CLIENT_LIST" || net.ParseIP(f[3]) == nil {
			continue
		}
		ts, err := strconv.ParseInt(f[8], 10, 64)
		if err == nil && ts > 0 {
			seen[f[1]] = observedPeer{observeEndpoint(f[2]), ts}
		}
	}
	return seen
}
func wgObservations(times, addresses string) map[string]observedPeer {
	seen := map[string]observedPeer{}
	for _, line := range strings.Split(times, "\n") {
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		ts, e := strconv.ParseInt(f[1], 10, 64)
		if e == nil && ts > 0 {
			seen[f[0]] = observedPeer{last: ts}
		}
	}
	for _, line := range strings.Split(addresses, "\n") {
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		if v, ok := seen[f[0]]; ok {
			v.ip = observeEndpoint(f[1])
			seen[f[0]] = v
		}
	}
	return seen
}
func (j tcpJob) observations(dev string) (map[string]observedPeer, bool) {
	if j.Server.Protocol != "WireGuard" {
		raw := ovRead("clients.status")
		return ovObservations(raw), strings.Contains(raw, "\nEND")
	}
	times, e := exec.Command("wg", "show", dev, "latest-handshakes").Output()
	if e != nil {
		return nil, false
	}
	endpoints, e := exec.Command("wg", "show", dev, "endpoints").Output()
	if e != nil {
		return nil, false
	}
	data := wgObservations(string(times), string(endpoints))
	seen := map[string]observedPeer{}
	for _, c := range j.Clients {
		id := fmt.Sprintf("c%d", c.ID)
		_, key, err := accessWGKey(id+".wg", false)
		if peer, ok := data[key]; err == nil && ok {
			seen[id] = peer
		}
	}
	return seen, true
}
func (a *userActivity) record(now time.Time, base, total lanTotals) {
	if a.Days == nil {
		a.Days = map[string]lanTotals{}
		a.Total = base
	}
	day := now.UTC().Format("2006-01-02")
	v := a.Days[day]
	v.Up += max(int64(0), total.Up-a.Total.Up)
	v.Down += max(int64(0), total.Down-a.Total.Down)
	a.Days[day] = v
	a.Total = total
	oldest := now.UTC().AddDate(0, -11, 0).Format("2006-01")
	for k := range a.Days {
		if k < oldest {
			delete(a.Days, k)
		}
	}
}
func (a userActivity) period(key string) lanTotals {
	var sum lanTotals
	for day, v := range a.Days {
		if strings.HasPrefix(day, key) {
			sum.Up += v.Up
			sum.Down += v.Down
		}
	}
	return sum
}
func activityPath(dev string) string { return filepath.Join("/var/lib/linka-reports", dev+".json") }
func publishActivity(dev string, book activityBook) error {
	var uid int
	if _, e := fmt.Sscanf(dev, "lk%x_", &uid); e != nil {
		return e
	}
	path := activityPath(dev)
	dir := filepath.Dir(path)
	if err := os.Mkdir(dir, 0711); err == nil {
		if err = os.Chmod(dir, 0711); err != nil {
			return err
		}
	} else if !os.IsExist(err) {
		return err
	}
	info, e := os.Lstat(dir)
	if e != nil || !info.IsDir() || info.Mode().Perm()&0022 != 0 {
		return errors.New("invalid activity directory")
	}
	f, e := os.CreateTemp(dir, ".pending-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(book)
	if e == nil {
		e = f.Chmod(0400)
	}
	if e == nil {
		e = f.Chown(uid, -1)
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), path)
}
func (j tcpJob) activity(dev string, u usageBook, running bool) error {
	var old activityBook
	raw, e := os.ReadFile("activity.json")
	if e == nil {
		if err := json.Unmarshal(raw, &old); err != nil {
			return err
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	now := time.Now().UTC()
	b := activityBook{Events: old.Events, At: now.UnixMilli(), Clients: map[int64]userActivity{}}
	var seen map[string]observedPeer
	valid := false
	if running {
		seen, valid = j.observations(dev)
	}
	for _, c := range j.Clients {
		a := old.Clients[c.ID]
		a.record(now, j.Base[c.ID], u[c.ID])
		a.SelectedExit = c.Exit
		a.ExitDown = false
		if running && c.viaProfile() {
			_, err := net.InterfaceByName(exitDev(dev))
			a.ExitDown = err != nil
		}
		key := fmt.Sprintf("c%d", c.ID)
		a.State = "OFFLINE"
		if running && !valid {
			a.State = "WAITING"
		}
		if p, ok := seen[key]; ok && valid {
			a.Last = p.last
			a.Endpoint = p.ip
			a.State = "ONLINE"
			if j.Server.Protocol == "WireGuard" {
				a.State = "IDLE"
				if now.Unix()-p.last <= 180 {
					a.State = "RECENT"
				}
			}
		}
		if c.GroupID > 0 {
			if b.Pools == nil {
				b.Pools = usageBook{}
			}
			b.Pools[-c.GroupID] = u[-c.GroupID]
		}
		if why := c.effectiveReason(u); why != "" {
			a.State = why
		}
		if ovRead(key+".blocked") != "" {
			a.State = "BLOCKED"
		}
		if why := c.restriction(now); why != "" {
			a.State = why
		}
		if c.Sessions > 0 && j.Token != "" && ovRead(key+".cut") == j.Token && c.effectiveReason(u) == "" && c.restriction(now) == "" && ovRead(key+".blocked") == "" {
			a.State = "SESSION-CAP"
		}
		prev := old.Clients[c.ID]
		if a.State == "ONLINE" || a.State == "RECENT" {
			if a.Since == 0 || prev.Endpoint != a.Endpoint {
				a.Since = now.Unix()
			}
			if a.State == "ONLINE" {
				a.Since = a.Last
			}
		} else {
			a.Since = 0
		}
		if prev.State != a.State || prev.Endpoint != a.Endpoint {
			b.Events = append(b.Events, securityEvent{now.Unix(), j.Server.ID, c.ID, a.State, a.Endpoint})
			if len(b.Events) > 512 {
				b.Events = b.Events[len(b.Events)-512:]
			}
		}
		b.Clients[c.ID] = a
	}
	ledger := b
	ledger.At = 0
	if e = writeMeter("activity.json", ledger); e != nil {
		return e
	}
	return publishActivity(dev, b)
}
