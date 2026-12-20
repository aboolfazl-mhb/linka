package main

import (
	"encoding/json"
	tea "github.com/charmbracelet/bubbletea"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestVIPAllocation(t *testing.T) {
	space := []netip.Prefix{netip.MustParsePrefix("172.25.0.0/16"), netip.MustParsePrefix("172.26.0.10/32")}
	if nextVIP(space) != "172.26.0.11" {
		t.Fatal(nextVIP(space))
	}
	for _, s := range []string{"192.168.1.1", "172.15.1.1", "172.32.0.1", "172.25.1.1", "172.30.255.1", "172.22.0.255", "172.22.0.0", "172.25.0.10;"} {
		if freeVIP(s, space) {
			t.Fatal(s)
		}
	}
	p := routePlan{{Profile: "first", IP: "172.25.1.1", App: "/usr/bin/curl"}, {Profile: "second", IP: "172.25.1.2", App: "/usr/bin/curl"}}
	if p.validate() == nil {
		t.Fatal("duplicate app permitted")
	}
	p[1].App = ""
	p[1].IP = p[0].IP
	if p.validate() == nil {
		t.Fatal("duplicate virtual address")
	}
}
func TestVIPPolicy(t *testing.T) {
	r := vipRoute{Profile: "demo", IP: "172.25.0.10", App: "/usr/bin/curl", User: "demo", UID: 1000, Peer: "10.88.0.2", MeshPort: 17892}
	rules := r.rules()
	for _, want := range []string{"ct direction reply return", "fib daddr type local", "22, 53", "linkaEngine.slice", "meta skuid 1000", "lv09000a.slice", "dnat to 172.25.0.10:17891", "172.16.0.0/12"} {
		if !strings.Contains(rules, want) {
			t.Fatal(want)
		}
	}
	if !strings.Contains(r.guard("10.88.0.1", "lkdemo"), "ip saddr != 10.88.0.2 drop") {
		t.Fatal("mesh restriction")
	}
	if (vipRoute{Profile: "demo", IP: r.IP}).rules() != "" {
		t.Fatal("unexpected redirect")
	}
}
func TestVIPStoreAndUI(t *testing.T) {
	if db != nil {
		t.Skip("store in use")
	}
	root := t.TempDir()
	dir := filepath.Join(root, "profiles")
	os.MkdirAll(dir, 0700)
	if e := openStore(dir); e != nil {
		t.Fatal(e)
	}
	defer func() { db.Close(); db = nil }()
	b, e := convert("http://demo:example@127.0.0.1:15000")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(dir, "demo.json"), b, 0600); e != nil {
		t.Fatal(e)
	}
	m := model{page: routingPage, dir: dir, w: 100, h: 25}
	m.items = []item{{"demo", "HTTP", "", "Lab"}}
	m.Update(actionKey("A"))
	m.Update(actionKey("Enter"))
	if m.mode != "Virtual IP" || m.input == "" {
		t.Fatal(m.mode, m.msg)
	}
	ip := m.input
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if e = routingCLI(dir, []string{"add", "demo", ip}); e != nil {
		t.Fatal(e)
	}
	if e = routingCLI(dir, []string{"app", "demo", "curl"}); e != nil {
		t.Fatal(e)
	}
	p, e := loadRoutes()
	if e != nil || len(p) != 1 || p[0].IP != ip || p[0].App == "" {
		t.Fatal(e, p)
	}
	m.routes = routeViews(true)
	if !strings.Contains(m.View(), ip) {
		t.Fatal(m.View())
	}
	m.Update(actionKey("U"))
	if m.mode != "Linux user" {
		t.Fatal(m.mode)
	}
	v := p[0]
	v.Peer = "10.88.0.2"
	v.MeshPort = 17892
	cfg, e := v.config(dir, "10.88.0.1")
	if e != nil {
		t.Fatal(e)
	}
	if bin, e := exec.LookPath("sing-box"); e == nil {
		path := filepath.Join(root, "test.json")
		b, _ := json.Marshal(cfg)
		os.WriteFile(path, b, 0600)
		if out, e := exec.Command(bin, "check", "-c", path).CombinedOutput(); e != nil {
			t.Fatal(e, string(out))
		}
	}
	if e = routingCLI(dir, []string{"remove", "demo"}); e != nil {
		t.Fatal(e)
	}
	for j := 0; j < 2; j++ {
		if e = routingCLI(dir, []string{"assign-all"}); e != nil {
			t.Fatal(e)
		}
	}
	if p, e = loadRoutes(); e != nil || len(p) != 1 || p[0].IP != ip {
		t.Fatal("bulk allocation", p, e)
	}
	if e = routingCLI(dir, []string{"ip", "demo", "172.30.255.1"}); e == nil {
		t.Fatal("TUN conflict")
	}
	if _, e = os.Stat(filepath.Join(dir, "demo.json")); e != nil {
		t.Fatal("profile removed")
	}
}
