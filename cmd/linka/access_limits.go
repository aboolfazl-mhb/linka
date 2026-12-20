package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type accessLimit struct{ MiB, Rate, Expiry int64 }
type lanTotals struct{ Up, Down int64 }
type usageBook map[int64]lanTotals

const limitTime = "2006-01-02T15:04Z"

func parseLimits(raw string) (accessLimit, error) {
	var l accessLimit
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "-" {
		return l, nil
	}
	fields := strings.Split(raw, ",")
	if len(fields) != 3 {
		return l, errors.New("use MiB,KiB/s,UTC or - to clear")
	}
	var e error
	l.MiB, e = strconv.ParseInt(strings.TrimSpace(fields[0]), 10, 32)
	if e != nil || l.MiB < 0 {
		return l, errors.New("invalid quota in MiB")
	}
	l.Rate, e = strconv.ParseInt(strings.TrimSpace(fields[1]), 10, 32)
	if e != nil || l.Rate < 0 || l.Rate > 1000000 {
		return l, errors.New("rate must be 0-1000000 KiB/s")
	}
	date := strings.ToUpper(strings.TrimSpace(fields[2]))
	if date != "-" {
		t, e := time.Parse(limitTime, date)
		if e != nil || t.Year() < 2000 || t.Year() > 2200 {
			return l, errors.New("use YYYY-MM-DDTHH:MMZ or -")
		}
		l.Expiry = t.Unix()
	}
	return l, nil
}
func saveLimits(a accessServer, c reservation, raw string) error {
	if tcpLive(a.ID) {
		return errors.New("stop server before editing")
	}
	if _, e := parseLimits(raw); e != nil {
		return e
	}
	if raw == "-" {
		raw = ""
	}
	return changed(db.Exec("INSERT INTO access_limits(client,spec) SELECT id,? FROM access_reservations WHERE id=? AND server=? ON CONFLICT(client) DO UPDATE SET spec=excluded.spec", raw, c.ID, a.ID))
}
func (l accessLimit) reason(u lanTotals, now int64) string {
	if l.Expiry != 0 && now >= l.Expiry {
		return "EXPIRED"
	}
	if l.MiB > 0 && u.Up+u.Down >= l.MiB<<20 {
		return "QUOTA"
	}
	return ""
}
func (j tcpJob) meterRules(dev string) string {
	var b strings.Builder
	if len(j.Services) == 0 {
		fmt.Fprintf(&b, "add chain inet %s account { type filter hook forward priority -5; policy accept; }\n", dev)
	} else {
		fmt.Fprintf(&b, `add chain inet %[1]s account
add chain inet %[1]s meter_forward { type filter hook forward priority -5; policy accept; }
add chain inet %[1]s meter_input { type filter hook input priority -5; policy accept; }
add chain inet %[1]s meter_output { type filter hook output priority -5; policy accept; }
add rule inet %[1]s meter_forward jump account
`, dev)
		for _, s := range j.Services {
			fmt.Fprintf(&b, "add rule inet %s meter_input ip daddr %s tcp dport 80 jump account\nadd rule inet %s meter_output ip saddr %s tcp sport 80 jump account\n", dev, s.VIP, dev, s.VIP)
		}
	}
	seen := map[int64]bool{}
	for _, c := range j.Clients {
		gid := c.GroupID
		gl, _ := parseLimits(c.GroupLimits)
		pool := j.Base[-gid]
		left := (gl.MiB << 20) - pool.Up - pool.Down
		if gid > 0 && !seen[gid] {
			seen[gid] = true
			if left > 0 {
				fmt.Fprintf(&b, "add quota inet %s g%d { over %d bytes; }\n", dev, gid, left)
			}
			if gl.Rate > 0 {
				for _, dir := range []string{"u", "d"} {
					fmt.Fprintf(&b, "add limit inet %s g%s%d { rate over %d kbytes/second burst 16 kbytes; }\n", dev, dir, gid, gl.Rate)
				}
			}
		}
		l, _ := parseLimits(c.Limits)
		u := j.Base[c.ID]
		remaining := (l.MiB << 20) - u.Up - u.Down
		if remaining > 0 {
			fmt.Fprintf(&b, "add quota inet %s q%d { over %d bytes; }\n", dev, c.ID, remaining)
		}
		for _, d := range []string{"u", "d"} {
			iface, addr := "iifname", "saddr"
			if d == "d" {
				iface, addr = "oifname", "daddr"
			}
			fmt.Fprintf(&b, "add counter inet %s %s%d\n", dev, d, c.ID)
			prefix := fmt.Sprintf("add rule inet %s account %s %q ip %s %s ", dev, iface, dev, addr, c.IP)
			if c.Disabled || c.effectiveReason(j.Base) != "" {
				b.WriteString(prefix + "drop\n")
				continue
			}
			if l.Expiry != 0 {
				fmt.Fprintf(&b, "%smeta time >= %q drop\n", prefix, time.Unix(l.Expiry, 0).UTC().Format("2006-01-02 15:04:05"))
			}
			if gid > 0 && gl.Expiry != 0 {
				fmt.Fprintf(&b, "%smeta time >= %q drop\n", prefix, time.Unix(gl.Expiry, 0).UTC().Format("2006-01-02 15:04:05"))
			}
			if l.Rate > 0 {
				fmt.Fprintf(&b, "%slimit rate over %d kbytes/second burst 16 kbytes drop\n", prefix, l.Rate)
			}
			if gid > 0 && gl.Rate > 0 {
				fmt.Fprintf(&b, "%slimit name g%s%d drop\n", prefix, d, gid)
			}
			if remaining > 0 {
				fmt.Fprintf(&b, "%squota name q%d drop\n", prefix, c.ID)
			}
			if gid > 0 && left > 0 {
				fmt.Fprintf(&b, "%squota name g%d drop\n", prefix, gid)
			}
			fmt.Fprintf(&b, "%scounter name %s%d\n", prefix, d, c.ID)
		}
	}
	return b.String()
}
func loadUsage() (usageBook, error) {
	u := usageBook{}
	data, e := os.ReadFile("usage.json")
	if os.IsNotExist(e) {
		return u, nil
	}
	if e != nil {
		return nil, e
	}
	if e = json.Unmarshal(data, &u); e != nil || u == nil {
		return nil, errors.New("invalid usage history")
	}
	return u, nil
}
func writeMeter(file string, v any) error {
	data, e := json.Marshal(v)
	if e != nil {
		return e
	}
	if bytes.Equal([]byte(ovRead(file)), data) {
		return nil
	}
	if e = os.WriteFile(file+".tmp", data, 0600); e != nil {
		return e
	}
	return os.Rename(file+".tmp", file)
}

type nftItem struct {
	Name        string
	Bytes, Used int64
}

func (j tcpJob) snapshot(dev string, enforce bool) (usageBook, error) {
	out, e := exec.Command("nft", "-j", "list", "table", "inet", dev).Output()
	if e != nil {
		return nil, e
	}
	var data struct {
		Nftables []struct{ Counter, Quota *nftItem }
	}
	if e = json.Unmarshal(out, &data); e != nil {
		return nil, e
	}
	counters := map[string]int64{}
	for _, i := range data.Nftables {
		if i.Counter != nil {
			counters[i.Counter.Name] = i.Counter.Bytes
		}
		if i.Quota != nil {
			counters[i.Quota.Name] = i.Quota.Used
		}
	}
	// Negative IDs keep group history independent of membership changes.
	totals := usageBook{}
	for id, v := range j.Base {
		if id < 0 {
			totals[id] = v
		}
	}
	for _, c := range j.Clients {
		id := strconv.FormatInt(c.ID, 10)
		up, ok := counters["u"+id]
		down, ok2 := counters["d"+id]
		if !ok || !ok2 {
			return nil, errors.New("missing counters")
		}
		u := j.Base[c.ID]
		l, _ := parseLimits(c.Limits)
		// The final packet may cross the threshold and be dropped by nft.
		if l.MiB > 0 && counters["q"+id]+u.Up+u.Down >= l.MiB<<20 {
			if e = ovWrite("c"+id+".spent", strconv.FormatInt(l.MiB, 10)); e != nil {
				return nil, e
			}
		}
		u.Up += up
		u.Down += down
		totals[c.ID] = u
		if c.GroupID > 0 {
			gid := -c.GroupID
			p := totals[gid]
			p.Up += up
			p.Down += down
			totals[gid] = p
			base := j.Base[gid]
			gl, _ := parseLimits(c.GroupLimits)
			key := fmt.Sprintf("g%d", c.GroupID)
			if gl.MiB > 0 && counters[key]+base.Up+base.Down >= gl.MiB<<20 {
				if e = ovWrite(key+".spent", strconv.FormatInt(gl.MiB, 10)); e != nil {
					return nil, e
				}
			}
		}
	}
	if e = writeMeter("usage.json", totals); e != nil {
		return nil, e
	}
	if err := j.activity(dev, totals, enforce); err != nil {
		ovWrite("activity.error", err.Error())
	} else {
		os.Remove("activity.error")
	}
	if enforce {
		excess := j.excessSessions(dev)
		for _, c := range j.Clients {
			if c.effectiveReason(totals) == "" && c.restriction(time.Now()) == "" && !excess[c.ID] {
				if err := j.readmit(dev, c); err != nil {
					return totals, err
				}
				continue
			}
			name := fmt.Sprintf("c%d", c.ID)
			if ovRead(name+".cut") == j.Token {
				continue
			}
			if j.Server.Protocol == "WireGuard" {
				_, pub, err := accessWGKey(name+".wg", false)
				if err == nil {
					err = ovRun("", "wg", "set", dev, "peer", pub, "remove")
				}
				if err != nil && ovRead(name+".blocked") == "" {
					return totals, err
				}
			} else {
				if err := os.Remove("ccd/" + name); err != nil && !os.IsNotExist(err) {
					return totals, err
				}
				if _, err := ovMgmt("kill " + name); err != nil && !strings.Contains(err.Error(), "not found") {
					return totals, err
				}
			}
			if e = ovWrite(name+".cut", j.Token); e != nil {
				return totals, e
			}
		}
	}
	return totals, nil
}
func (c reservation) accessReason(u lanTotals) string {
	l, _ := parseLimits(c.Limits)
	if why := l.reason(u, time.Now().Unix()); why != "" {
		return why
	}
	spent, _ := strconv.ParseInt(ovRead(fmt.Sprintf("c%d.spent", c.ID)), 10, 64)
	if l.MiB > 0 && spent >= l.MiB {
		return "QUOTA"
	}
	return ""
}
func (j tcpJob) showUsage(u usageBook) {
	for _, c := range j.Clients {
		t := u[c.ID]
		fmt.Printf(" usage%d=%d,%d,%s ", c.ID, t.Up, t.Down, c.effectiveReason(u))
	}
}
func (j tcpJob) watchMeter(dev string, lock *os.File) error {
	defer lock.Close()
	for {
		time.Sleep(2 * time.Second)
		if e := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); e != nil {
			return e
		}
		if ovRead("meter.token") != j.Token {
			return nil
		}
		if _, e := net.InterfaceByName(dev); e != nil {
			return stopExit(dev)
		}
		_, e := j.snapshot(dev, true)
		if e != nil {
			ovWrite("meter.error", e.Error())
		} else {
			os.Remove("meter.error")
		}
		if e = syscall.Flock(int(lock.Fd()), syscall.LOCK_UN); e != nil {
			return e
		}
	}
}
func (j tcpJob) startMeter() error {
	data, e := json.Marshal(j)
	if e != nil {
		return e
	}
	if e = ovWrite("meter.token", j.Token); e != nil {
		return e
	}
	cmd := exec.Command("/proc/self/exe", "access-meter", j.Device)
	if e = ovWrite("meter.job", string(data)); e != nil {
		return e
	}
	f, e := os.Open("meter.job")
	if e != nil {
		return e
	}
	defer f.Close()
	cmd.Stdin = f
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if e = cmd.Start(); e != nil {
		return e
	}
	return cmd.Process.Release()
}
func (j tcpJob) finalMeter(dev string) error {
	u, e := j.snapshot(dev, false)
	if e != nil {
		return e
	}
	j.showUsage(u)
	os.Remove("meter.token")
	return stopExit(dev)
}
func meterText(raw string, id int64) (string, string) {
	prefix := fmt.Sprintf("usage%d=", id)
	for _, f := range strings.Fields(raw) {
		if !strings.HasPrefix(f, prefix) {
			continue
		}
		parts := strings.Split(strings.TrimPrefix(f, prefix), ",")
		if len(parts) != 3 {
			continue
		}
		up, _ := strconv.ParseInt(parts[0], 10, 64)
		down, _ := strconv.ParseInt(parts[1], 10, 64)
		return fmt.Sprintf("Up %.2f MiB | Down %.2f MiB | Total %.2f MiB", float64(up)/1048576, float64(down)/1048576, float64(up+down)/1048576), parts[2]
	}
	return "R to read usage", ""
}

func (c reservation) effectiveReason(book usageBook) string {
	if c.GroupID > 0 {
		l, _ := parseLimits(c.GroupLimits)
		if why := l.reason(book[-c.GroupID], time.Now().Unix()); why != "" {
			return "GROUP-" + why
		}
		spent, _ := strconv.ParseInt(ovRead(fmt.Sprintf("g%d.spent", c.GroupID)), 10, 64)
		if l.MiB > 0 && spent >= l.MiB {
			return "GROUP-QUOTA"
		}
	}
	return c.accessReason(book[c.ID])
}
