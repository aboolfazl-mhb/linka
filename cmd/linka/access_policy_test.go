package main

import (
	"strings"
	"testing"
)

func TestAccessPolicy(t *testing.T) {
	testAccess(t)
	a := accessServer{ID: 1, Name: "Lab", Protocol: "WireGuard", Port: 51820, Subnet: "10.90.0.0/24", Rev: 1}
	if _, e := db.Exec("INSERT INTO access_servers(id,name,protocol,subnet,port) VALUES(?,?,?,?,?)", a.ID, a.Name, a.Protocol, a.Subnet, a.Port); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"A", "B"} {
		if e := reserveClient(a, name); e != nil {
			t.Fatal(e)
		}
	}
	cs, e := accessClients(db, a.ID)
	if e != nil || len(cs) != 2 || hasPolicies(cs) {
		t.Fatal(cs, e)
	}
	raw := "192.168.66.2:tcp:8080,192.168.66.2:ping,192.168.66.3:udp:9001"
	if e = saveLAN(a, cs[0], raw); e != nil {
		t.Fatal(e)
	}
	for _, bad := range []string{"192.168.1.1:tcp:0", "192.168.1.1:udp:65536", "192.168.1.1:tcp:22;", "10.90.0.5:*", "8.8.8.8:*", "192.168.1.2", "192.168.1.2:ping,", strings.Repeat("192.168.1.1:*,", 16) + "192.168.1.2:*"} {
		if saveLAN(a, cs[0], bad) == nil {
			t.Fatal(bad)
		}
	}
	cs, e = accessClients(db, a.ID)
	if e != nil || cs[0].Policy != raw {
		t.Fatal(e)
	}
	j := tcpJob{Server: a, Clients: cs, Action: "start"}
	if e = j.validate(); e != nil {
		t.Fatal(e)
	}
	if len(j.destinations(cs[0])) != 2 || len(j.destinations(cs[1])) != 0 {
		t.Fatal("wrong routes")
	}
	rules := j.lanRules("lk1", "10.90.0.1")
	if strings.Contains(rules, "ip saddr 10.90.0.3 ip daddr ") || !strings.Contains(rules, "udp dport 9001") || !strings.Contains(rules, "tcp dport 8080") {
		t.Fatal(rules)
	}
	j.Host = "192.168.66.2"
	if j.validate() == nil {
		t.Fatal("shared access override")
	}
	if e = saveLAN(a, cs[0], ""); e != nil {
		t.Fatal(e)
	}
	cs, e = accessClients(db, a.ID)
	if e != nil || hasPolicies(cs) {
		t.Fatal("clear policy", e)
	}
}
