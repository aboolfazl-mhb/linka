package main

import (
	"app/linka/internal/mesh"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

type vipRoute struct {
	Profile, IP, App, User, Peer string
	UID, MeshPort                int
}
type routePlan []vipRoute

const routingState = "routing-v1"

func loadRoutes() (routePlan, error) {
	var v routePlan
	if db == nil {
		return nil, nil
	}
	err := readState(routingState, &v)
	return v, err
}
func (v vipRoute) slot() int {
	a, e := netip.ParseAddr(v.IP)
	if e != nil || !a.Is4() {
		return 0
	}
	b := a.As4()
	if b[0] != 172 || b[1] < 16 || b[1] > 31 || b[3] == 0 || b[3] == 255 || v.IP == "172.30.255.1" || v.IP == "172.30.255.2" {
		return 0
	}
	return (int(b[1])-16)*65536 + int(b[2])*256 + int(b[3])
}
func (v vipRoute) name() string  { return fmt.Sprintf("lv%06x", v.slot()) }
func (v vipRoute) table() string { return "linka_" + v.name() }
func (v vipRoute) unit() string  { return "linka-" + v.name() + ".service" }
func (v vipRoute) slice() string { return v.name() + ".slice" }
func (v vipRoute) present() bool { _, e := net.InterfaceByName(v.name()); return e == nil }
func (v vipRoute) valid() error {
	if !validName.MatchString(v.Profile) || v.slot() == 0 {
		return errors.New("expected profile and private 172.16–31 address")
	}
	if v.User != "" {
		u, e := user.Lookup(v.User)
		if e != nil || u.Uid != strconv.Itoa(v.UID) || v.UID < 1000 || v.UID == 65534 {
			return errors.New("select an existing non-system user")
		}
	}
	if v.App != "" && (!filepath.IsAbs(v.App) || strings.ContainsAny(v.App, "\r\n\x00")) {
		return errors.New("invalid executable")
	}
	if v.Peer != "" {
		if v.MeshPort < 17892 || v.MeshPort > 18891 {
			return errors.New("invalid Mesh port")
		}
		a, e := netip.ParseAddr(v.Peer)
		if e != nil || !a.Is4() || !a.IsPrivate() {
			return errors.New("enter the Mesh peer IPv4")
		}
	}
	return nil
}
func (p routePlan) validate() error {
	for i, v := range p {
		if e := v.valid(); e != nil {
			return e
		}
		for _, r := range p[:i] {
			if v.Profile == r.Profile || v.IP == r.IP || v.App != "" && v.App == r.App || v.User != "" && r.User != "" && v.UID == r.UID || v.Peer != "" && (v.Peer == r.Peer || v.MeshPort == r.MeshPort) {
				return fmt.Errorf("already assigned to %s", r.Profile)
			}
		}
	}
	return nil
}
func (p routePlan) find(id string) int {
	for i, v := range p {
		if id == v.Profile {
			return i
		}
	}
	return -1
}
func unavailable(dir string, p routePlan) ([]netip.Prefix, error) {
	used, e := systemRanges(dir, p)
	if e != nil || db == nil {
		return used, e
	}
	servers, e := accessList(db)
	if e != nil {
		return nil, e
	}
	for _, s := range servers {
		r, e := accessPrefix(s.Subnet)
		if e != nil {
			return nil, e
		}
		used = append(used, r)
	}
	return used, nil
}
func systemRanges(dir string, p routePlan) ([]netip.Prefix, error) {
	b, e := exec.Command("/usr/sbin/ip", "-4", "route", "show", "table", "all").Output()
	if e != nil {
		return nil, e
	}
	used := []netip.Prefix{netip.MustParsePrefix("172.30.255.0/30")}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) > 1 && strings.Contains(" local broadcast prohibit unreachable throw blackhole ", " "+f[0]+" ") {
			f = f[1:]
		}
		if a, e := netip.ParsePrefix(f[0]); e == nil && a.Bits() > 0 {
			used = append(used, a)
		} else if a, e := netip.ParseAddr(f[0]); e == nil {
			used = append(used, netip.PrefixFrom(a, 32))
		}
	}
	for _, v := range p {
		if a, e := netip.ParseAddr(v.IP); e == nil {
			used = append(used, netip.PrefixFrom(a, 32))
		}
	}
	if db != nil {
		rows, err := db.Query("SELECT vip FROM web_services")
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var ip string
			if err = rows.Scan(&ip); err != nil {
				rows.Close()
				return nil, err
			}
			if addr, e := netip.ParseAddr(ip); e == nil {
				used = append(used, netip.PrefixFrom(addr, 32))
			}
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return nil, err
		}
	}
	root := filepath.Dir(dir)
	if _, e := os.Stat(filepath.Join(root, "mesh.db")); e == nil {
		s, e := mesh.Open(root)
		if e != nil {
			return nil, e
		}
		defer s.Close()
		nets, e := s.List()
		if e != nil {
			return nil, e
		}
		for _, n := range nets {
			if a, e := netip.ParsePrefix(n.CIDR); e == nil {
				used = append(used, a)
			}
		}
	}
	return used, nil
}
func freeVIP(ip string, used []netip.Prefix) bool {
	if (vipRoute{IP: ip}).slot() == 0 {
		return false
	}
	a, _ := netip.ParseAddr(ip)
	for _, p := range used {
		if p.Contains(a) {
			return false
		}
	}
	return true
}
func nextVIP(used []netip.Prefix) string {
	for j := 0; j < 16; j++ {
		for k := 10; k <= 254; k++ {
			ip := fmt.Sprintf("172.%d.0.%d", 16+(9+j)%16, k)
			if freeVIP(ip, used) {
				return ip
			}
		}
	}
	return ""
}
func execPath(name string) (string, error) {
	a, e := exec.LookPath(name)
	if e != nil {
		return "", errors.New("executable not found")
	}
	return filepath.Abs(a)
}

func routingCLI(dir string, args []string) error {
	if len(args) == 0 {
		args = []string{"list"}
	}
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	lock, e := os.OpenFile(filepath.Join(filepath.Dir(dir), "routing.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return e
	}
	defer lock.Close()
	if args[0] != "list" && args[0] != "test" && syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return errors.New("routing changes in progress")
	}
	p, e := loadRoutes()
	if e != nil {
		return e
	}
	op := args[0]
	if op == "list" {
		for _, v := range p {
			fmt.Printf("%s %s %s user=%s app=%s peer=%s meshPort=%d\n", v.Profile, v.IP, v.status(), v.User, v.App, v.Peer, v.MeshPort)
		}
		return nil
	}
	if op == "assign-all" {
		used, e := unavailable(dir, p)
		if e != nil {
			return e
		}
		hidden := catalogFor(dir).Hidden
		entries, e := os.ReadDir(dir)
		if e != nil {
			return e
		}
		before := len(p)
		slot := 0
		for _, entry := range entries {
			id, ok := strings.CutSuffix(entry.Name(), ".json")
			if !ok || !entry.Type().IsRegular() || hidden[id] || p.find(id) >= 0 || routingOutbound(dir, id) == nil {
				continue
			}
			ip := ""
			for slot < 16*245 {
				candidate := fmt.Sprintf("172.%d.0.%d", 16+(9+slot/245)%16, 10+slot%245)
				slot++
				if freeVIP(candidate, used) {
					ip = candidate
					break
				}
			}
			if ip == "" {
				return errors.New("automatic address pool exhausted")
			}
			p = append(p, vipRoute{Profile: id, IP: ip})
		}
		if e = p.validate(); e != nil {
			return e
		}
		if e = saveRoutes(p); e != nil {
			return e
		}
		fmt.Printf("Assigned %d new IPs · existing routes unchanged\n", len(p)-before)
		return nil
	}
	if len(args) < 2 {
		return errors.New("routing add|start|stop|user|app|mesh|launch|test|remove PROFILE [value]")
	}
	id := args[1]
	i := p.find(id)
	if op == "add" {
		if i >= 0 {
			return errors.New("profile already assigned")
		}
		if routingOutbound(dir, id) == nil || catalogFor(dir).Hidden[id] {
			return errors.New("select an imported single-outbound proxy or VPN")
		}
		used, e := unavailable(dir, p)
		if e != nil {
			return e
		}
		ip := nextVIP(used)
		if len(args) > 2 && args[2] != "auto" {
			ip = args[2]
		}
		if !freeVIP(ip, used) {
			return errors.New("address reserved, invalid or overlaps a local route")
		}
		p = append(p, vipRoute{Profile: id, IP: ip})
	} else {
		if i < 0 {
			return errors.New("profile has no virtual IP")
		}
		v := &p[i]
		if v.slot() == 0 || !validName.MatchString(id) {
			return errors.New("invalid saved route")
		}
		switch op {
		case "start":
			if e := v.valid(); e != nil {
				return e
			}
			return v.start(dir)
		case "stop":
			return v.stop()
		case "test":
			lock.Close()
			return v.test()
		case "launch":
			if v.App == "" || v.status() != "UP" {
				return errors.New("start route and set an app first")
			}
			lock.Close()
			cmd := append([]string{"--user", "--scope", "--quiet", "--slice=" + v.slice(), "--", v.App}, args[2:]...)
			c := exec.Command("/usr/bin/systemd-run", cmd...)
			c.Stdin = os.Stdin
			c.Stdout = os.Stdout
			c.Stderr = os.Stderr
			return c.Run()
		}
		if v.present() || v.active() {
			return errors.New("stop this route before editing")
		}
		if op == "remove" {
			p = append(p[:i], p[i+1:]...)
		} else {
			if len(args) != 3 {
				return errors.New("enter a value or - to clear")
			}
			x := strings.TrimSpace(args[2])
			if x == "-" {
				x = ""
			}
			switch op {
			case "ip":
				if x != v.IP {
					used, e := unavailable(dir, p)
					if e != nil {
						return e
					}
					if !freeVIP(x, used) {
						return errors.New("invalid, occupied or reserved address")
					}
					v.IP = x
				}
			case "app":
				if x != "" {
					x, e = execPath(x)
					if e != nil {
						return e
					}
				}
				v.App = x
			case "user":
				v.User = x
				v.UID = 0
				if x != "" {
					u, e := user.Lookup(x)
					if e != nil {
						return errors.New("unknown Linux user")
					}
					v.UID, _ = strconv.Atoi(u.Uid)
				}
			case "mesh":
				if x != "" {
					if out := routingOutbound(dir, id); out == nil || out["type"] == "direct" {
						return errors.New("Mesh requires a VPN or remote proxy")
					}
					if _, _, e := meshSource(dir, x); e != nil {
						return e
					}
				}
				v.Peer = x
				v.MeshPort = 0
				if x != "" {
					used := map[int]bool{}
					for _, r := range p {
						used[r.MeshPort] = true
					}
					for port := 17892; port <= 18891; port++ {
						if !used[port] {
							v.MeshPort = port
							break
						}
					}
				}
			default:
				return errors.New("unknown routing operation")
			}
		}
	}
	if op != "remove" {
		if e := p.validate(); e != nil {
			return e
		}
	}
	if e = saveRoutes(p); e != nil {
		return e
	}
	fmt.Println("Routing saved ·", id)
	return nil
}
func saveRoutes(p routePlan) error {
	b, e := json.Marshal(p)
	if e != nil {
		return e
	}
	return storeState(routingState, b)
}

// Direct profiles are useful as an explicit per-app exception to a user route.
func routingOutbound(dir, id string) obj {
	if !validName.MatchString(id) {
		return nil
	}
	if out := eligible(dir, id); out != nil {
		return out
	}
	var c struct{ Outbounds []obj }
	if readJSON(filepath.Join(dir, id+".json"), &c) != nil || len(c.Outbounds) != 1 {
		return nil
	}
	out := c.Outbounds[0]
	if out["type"] != "direct" || len(out) > 2 {
		return nil
	}
	if _, tagged := out["tag"]; !tagged && len(out) > 1 {
		return nil
	}
	return obj{"type": "direct", "tag": "proxy"}
}
