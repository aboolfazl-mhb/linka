package main

import (
	"app/linka/internal/mesh"
	"context"
	"crypto/rand"
	"encoding/hex"

	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func meshSource(dir, peer string) (string, string, error) {
	if net.ParseIP(peer).To4() == nil {
		return "", "", errors.New("expected registered Mesh IPv4")
	}
	s, e := mesh.Open(filepath.Dir(dir))
	if e != nil {
		return "", "", e
	}
	defer s.Close()
	nets, e := s.List()
	if e != nil {
		return "", "", e
	}
	for _, n := range nets {
		members, e := s.Entries(n.ID)
		if e != nil {
			return "", "", e
		}
		registered := false
		local := ""
		iface := ""
		for _, m := range members {
			if !m.Enabled {
				continue
			}
			devices, e := s.Entries(m.ID)
			if e != nil {
				return "", "", e
			}
			for _, d := range devices {
				if !d.Enabled {
					continue
				}
				pub, _, self, e := s.Identity(d.ID)
				if e != nil || pub == "" {
					continue
				}
				if self && len(d.ID) == 20 && strings.HasPrefix(mesh.LinkStats(d.ID), "Interface UP") {
					iface = "lk" + strings.ToLower(d.ID[4:16])
					local = d.IP
				} else if !self && d.IP == peer {
					registered = true
				}
			}
		}
		if registered && local != "" {
			if !validName.MatchString(iface) || net.ParseIP(local).To4() == nil {
				return "", "", errors.New("invalid Mesh interface")
			}
			return local, iface, nil
		}
	}
	return "", "", errors.New("select an enabled registered peer on a running Mesh")
}
func (v vipRoute) config(dir, local string) (obj, error) {
	out := routingOutbound(dir, v.Profile)
	if local != "" && out["type"] == "direct" {
		return nil, errors.New("direct outbound unavailable for Mesh")
	}
	if out == nil || catalogFor(dir).Hidden[v.Profile] {
		return nil, errors.New("profile missing or unsupported")
	}
	ins := []obj{{"type": "mixed", "tag": "vip", "listen": v.IP, "listen_port": 17890}}
	if v.User != "" || v.App != "" {
		ins = append(ins, obj{"type": "redirect", "tag": "policy", "listen": v.IP, "listen_port": 17891})
	}
	if local != "" {
		ins = append(ins, obj{"type": "mixed", "tag": "mesh", "listen": local, "listen_port": v.MeshPort})
	}
	cfg := obj{"log": obj{"level": "error"}, "inbounds": ins, "outbounds": []obj{out}}
	if local != "" {
		cfg["route"] = obj{"rules": []obj{
			{"inbound": "mesh", "source_ip_cidr": v.Peer + "/32", "ip_is_private": true, "action": "reject"},
			{"inbound": "mesh", "source_ip_cidr": v.Peer + "/32", "action": "route", "outbound": "proxy"},
			{"inbound": "mesh", "action": "reject"},
		}}
	}
	return cfg, nil
}
func (v vipRoute) runtime() string {
	return filepath.Join("/run/user", strconv.Itoa(os.Getuid()), "linka-"+v.name()+".json")
}
func (v vipRoute) active() bool {
	return exec.Command("/usr/bin/systemctl", "--user", "is-active", "--quiet", v.unit()).Run() == nil
}
func (v vipRoute) status() string {
	if !v.present() {
		return "OFF"
	}
	if v.active() {
		return "UP"
	}
	return "CHECK"
}
func (v vipRoute) counters() (snapshot, bool) {
	var api apiConfig
	if readJSON(v.runtime(), &api) != nil || !strings.HasPrefix(api.Experimental.API.Address, "127.0.0.1:") {
		return snapshot{}, false
	}
	return counters(api)
}
func (v vipRoute) test() error {
	if v.status() != "UP" {
		return errors.New("start this route first")
	}
	tr := &http.Transport{Proxy: http.ProxyURL(&url.URL{Scheme: "http", Host: v.IP + ":17890"})}
	defer tr.CloseIdleConnections()
	c := http.Client{Transport: tr, Timeout: 10 * time.Second}
	start := time.Now()
	res, e := c.Get("https://checkip.amazonaws.com/")
	if e != nil {
		return errors.New("exit IP check failed")
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 80))
	ip := net.ParseIP(strings.TrimSpace(string(b)))
	if res.StatusCode != 200 || ip == nil {
		return errors.New("no valid exit IP")
	}
	fmt.Printf("%s → %s · HTTPS %d ms\n", v.IP, ip, time.Since(start).Milliseconds())
	return nil
}
func routeCmd(data string, cmd string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, cmd, args...)
	c.Stdin = strings.NewReader(data)
	if b, e := c.CombinedOutput(); e != nil {
		return fmt.Errorf("%s: %s", filepath.Base(cmd), clean(strings.TrimSpace(string(b))))
	}
	return nil
}
func privileged(data, path string, args ...string) error {
	if os.Geteuid() == 0 {
		return routeCmd(data, path, args...)
	}
	return routeCmd(data, "/usr/bin/sudo", append([]string{"-n", "--", path}, args...)...)
}
func vipIP(args ...string) error { return privileged("", "/usr/sbin/ip", args...) }
func nftRoute(s string) error    { return privileged(s, "/usr/sbin/nft", "-f", "-") }
func (v vipRoute) guard(local, iface string) string {
	t := v.table()
	s := fmt.Sprintf("create table ip %[1]s\nadd chain ip %[1]s guard { type filter hook input priority -12; policy accept; }\nadd rule ip %[1]s guard ip daddr %[2]s iifname != \"lo\" drop\n", t, v.IP)
	s += fmt.Sprintf("add chain ip %s localonly { type filter hook output priority -12; policy accept; }\nadd rule ip %s localonly ip daddr %s tcp dport 17890 meta skuid != %d drop\n", t, t, v.IP, os.Getuid())
	if local != "" {
		s += fmt.Sprintf("add rule ip %[1]s guard ip daddr %[2]s tcp dport %[5]d iifname != \"%[3]s\" drop\nadd rule ip %[1]s guard ip daddr %[2]s tcp dport %[5]d ip saddr != %[4]s drop\n", t, local, iface, v.Peer, v.MeshPort)
	}
	return s
}
func groupMatch(name string) string {
	return fmt.Sprintf("socket cgroupv2 level 4 \"user.slice/user-%d.slice/user@%d.service/%s\"", os.Getuid(), os.Getuid(), name)
}
func (v vipRoute) rules() string {
	var b strings.Builder
	for _, app := range []bool{true, false} {
		if app && v.App == "" || !app && v.User == "" {
			continue
		}
		chain, priority, match := "uid", -103, fmt.Sprintf("meta skuid %d", v.UID)
		if app {
			chain, priority, match = "app", -104, groupMatch(v.slice())
		}
		fmt.Fprintf(&b, "add chain ip %s %s { type nat hook output priority %d; policy accept; }\n", v.table(), chain, priority)
		prefix := "add rule ip " + v.table() + " " + chain + " "
		for _, rule := range []string{"ct direction reply return", "fib daddr type local return", "ip daddr { 0.0.0.0/8, 10.0.0.0/8, 100.64.0.0/10, 127.0.0.0/8, 169.254.0.0/16, 172.16.0.0/12, 192.168.0.0/16, 224.0.0.0/3 } return", "tcp dport { 22, 53 } return", groupMatch("linkaEngine.slice") + " return", match + " meta l4proto tcp counter dnat to " + v.IP + ":17891"} {
			b.WriteString(prefix + rule + "\n")
		}
	}
	return b.String()
}
func (v vipRoute) hold() string { return "linka-hold-" + v.name() + ".service" }
func (v vipRoute) start(dir string) (err error) {
	if os.Geteuid() == 0 {
		return errors.New("run Routing as a regular Linux desktop user")
	}
	if e := v.valid(); e != nil {
		return e
	}
	if v.present() || v.active() {
		return errors.New("already running or stale interface")
	}
	if tunOn() {
		return errors.New("turn off system TUN before enabling Routing")
	}
	used, e := unavailable(dir, nil)
	if e != nil {
		return e
	}
	if !freeVIP(v.IP, used) {
		return errors.New("virtual IP overlaps a route")
	}
	local, iface := "", ""
	if v.Peer != "" {
		local, iface, e = meshSource(dir, v.Peer)
		if e != nil {
			return e
		}
		if e = checkMeshACL(dir, v.Peer, v.MeshPort); e != nil {
			return e
		}
		ln, e := net.Listen("tcp4", net.JoinHostPort(local, strconv.Itoa(v.MeshPort)))
		if e != nil {
			return fmt.Errorf("Mesh proxy port %d in use", v.MeshPort)
		}
		ln.Close()
	}
	cfg, e := v.config(dir, local)
	if e != nil {
		return e
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	address := ln.Addr().String()
	ln.Close()
	var key [32]byte
	if _, e = rand.Read(key[:]); e != nil {
		return e
	}
	cfg["experimental"] = obj{"clash_api": obj{"external_controller": address, "secret": hex.EncodeToString(key[:])}}
	bin, e := exec.LookPath("sing-box")
	if e != nil {
		return e
	}
	if err = writeJSON(v.runtime(), cfg); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.Remove(v.runtime())
		}
	}()
	if exec.Command(bin, "check", "-c", v.runtime()).Run() != nil {
		return errors.New("sing-box rejected route config")
	}
	if v.User != "" || v.App != "" {
		if _, e := os.Stat("/sys/fs/cgroup/cgroup.controllers"); e != nil {
			return errors.New("automatic routing requires cgroup v2")
		}
	}
	if err = nftRoute(v.guard(local, iface)); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			nftRoute("delete table ip " + v.table() + "\n")
		}
	}()
	if err = vipIP("link", "add", v.name(), "type", "dummy"); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			vipIP("link", "del", v.name())
		}
	}()
	if err = vipIP("link", "set", v.name(), "alias", "linka-routing-"+v.IP); err != nil {
		return err
	}
	if err = vipIP("addr", "add", v.IP+"/32", "dev", v.name()); err != nil {
		return err
	}
	if err = vipIP("link", "set", v.name(), "up"); err != nil {
		return err
	}
	if v.App != "" {
		if err = routeCmd("", "/usr/bin/systemd-run", "--user", "--quiet", "--collect", "--slice="+v.slice(), "--unit="+v.hold(), "/usr/bin/sleep", "infinity"); err != nil {
			return err
		}
		defer func() {
			if err != nil {
				routeCmd("", "/usr/bin/systemctl", "--user", "stop", v.hold())
			}
		}()
	}
	if err = routeCmd("", "/usr/bin/systemd-run", "--user", "--quiet", "--collect", "--unit="+v.unit(), "--slice=linkaEngine.slice", "-p", "Restart=on-failure", "-p", "RestartSec=3s", "-p", "UMask=0077", "-p", "StandardOutput=null", "-p", "StandardError=null", bin, "run", "-c", v.runtime()); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			routeCmd("", "/usr/bin/systemctl", "--user", "stop", v.unit())
		}
	}()
	for i := 0; i < 35; i++ {
		if _, ok := v.counters(); ok {
			if rules := v.rules(); rules != "" {
				if err = nftRoute(rules); err != nil {
					return err
				}
			}
			fmt.Println("UP", v.IP+":17890")
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("route failed readiness check")
}
func (v vipRoute) stop() error {
	if !v.present() {
		return errors.New("route is not running")
	}
	b, e := os.ReadFile("/sys/class/net/" + v.name() + "/ifalias")
	if e != nil || strings.TrimSpace(string(b)) != "linka-routing-"+v.IP {
		return errors.New("interface ownership mismatch")
	}
	if e = privileged("", "/usr/sbin/nft", "list", "table", "ip", v.table()); e != nil {
		return e
	}
	if e = routeCmd("", "/usr/bin/systemctl", "--user", "stop", v.unit()); e != nil && v.active() {
		return e
	}
	if v.App != "" {
		routeCmd("", "/usr/bin/systemctl", "--user", "stop", v.hold())
	}
	if e = nftRoute("delete table ip " + v.table() + "\n"); e != nil {
		return e
	}
	if e = vipIP("link", "del", v.name()); e != nil {
		return e
	}
	os.Remove(v.runtime())
	fmt.Println("Stopped", v.IP)
	return nil
}

func checkMeshACL(dir, peer string, port int) error {
	s, e := mesh.Open(filepath.Dir(dir))
	if e != nil {
		return e
	}
	defer s.Close()
	nets, e := s.List()
	if e != nil {
		return e
	}
	for _, n := range nets {
		members, e := s.Entries(n.ID)
		if e != nil {
			return e
		}
		for _, m := range members {
			devices, e := s.Entries(m.ID)
			if e != nil {
				return e
			}
			for _, d := range devices {
				if d.IP == peer {
					policy, e := s.Access(m.ID, "")
					if e != nil {
						return e
					}
					if policy == "all" || strings.Contains(","+policy+",", fmt.Sprintf(",tcp:%d,", port)) {
						return nil
					}
					return fmt.Errorf("Mesh > %s > %s > L: allow tcp:%d first", n.Name, m.Name, port)
				}
			}
		}
	}
	return errors.New("Mesh peer unavailable")
}
