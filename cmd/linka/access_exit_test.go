package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAccessExitSelection(t *testing.T) {
	choices := []exitChoice{{key: "bad", code: "DE", score: -1}, {key: "good", code: "DE", score: 85}}
	if id, e := selectExit("@DE", choices); e != nil || id != "good" {
		t.Fatal(id, e)
	}
	if _, e := selectExit("@US", choices); e == nil {
		t.Fatal("unexpected fallback")
	}
	if id, e := selectExit(directExit, nil); e != nil || id != directExit {
		t.Fatal(id, e)
	}
}
func TestAccessExitRoutes(t *testing.T) {
	a := reservation{ID: 1, IP: "10.90.0.2", Exit: "alpha"}
	b := reservation{ID: 2, IP: "10.90.0.3", Exit: directExit}
	c := reservation{ID: 3, IP: "10.90.0.4"}
	j := tcpJob{Server: accessServer{ID: 1, Subnet: "10.90.0.0/24"}, Clients: []reservation{a, b, c}}
	if !hasPolicies(j.Clients) || len(j.destinations(a)) != 0 {
		t.Fatal("implicit LAN grant")
	}
	for _, r := range []reservation{a, b} {
		if !strings.Contains(j.pushes(r), "redirect-gateway def1") {
			t.Fatal("missing default")
		}
	}
	if j.pushes(c) != "" {
		t.Fatal("unexpected default")
	}
	if _, e := j.exitConfig("lk0_1", "198.18.0.1/30"); e == nil {
		t.Fatal("missing profile")
	}
	for _, kind := range []string{"http", "socks", "vless", "vmess", "trojan", "shadowsocks"} {
		j.Out = map[string]obj{"alpha": {"type": kind, "tag": "proxy"}}
		data, e := j.exitConfig("lk0_1", "198.18.0.1/30")
		if e != nil || !json.Valid(data) || strings.Contains(string(data), b.IP) || !strings.Contains(string(data), a.IP) || !strings.Contains(string(data), "reject") {
			t.Fatal(kind, e)
		}
	}
	rules := j.internetRules("lk0_1")
	if strings.Contains(rules, c.IP) || !strings.Contains(rules, "oifname \"ex0_1\" ip saddr "+a.IP) || strings.Count(rules, "masquerade") != 1 {
		t.Fatal(rules)
	}
}
func TestAccessExitDB(t *testing.T) {
	testAccess(t)
	a := accessServer{ID: 1, Rev: 1, Name: "Lab", Protocol: "WireGuard", Subnet: "10.90.0.0/24", Port: 51820}
	if _, e := db.Exec("INSERT INTO access_servers(id,name,protocol,subnet,port) VALUES(?,?,?,?,?)", a.ID, a.Name, a.Protocol, a.Subnet, a.Port); e != nil {
		t.Fatal(e)
	}
	if e := reserveClient(a, "test"); e != nil {
		t.Fatal(e)
	}
	cs, e := accessClients(db, a.ID)
	if e != nil || len(cs) != 1 || cs[0].Exit != "" {
		t.Fatal(cs, e)
	}
	if _, e = db.Exec("INSERT INTO access_exits(client,selection) VALUES(?,?)", cs[0].ID, "missing"); e != nil {
		t.Fatal(e)
	}
	cs, e = accessClients(db, a.ID)
	if e != nil || cs[0].Exit != "missing" {
		t.Fatal(e)
	}
	j := tcpJob{Clients: cs}
	if e = j.resolveExits(t.TempDir()); e == nil {
		t.Fatal("missing profile silently accepted")
	}

}
