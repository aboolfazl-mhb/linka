package main

import (
	"strings"
	"testing"
)

func TestAccessGroups(t *testing.T) {
	testAccess(t)
	a := accessServer{ID: 1, Rev: 1, Name: "Lab", Protocol: "OpenVPN UDP", Subnet: "10.90.0.0/24", Port: 1194}
	_, err := db.Exec("INSERT INTO access_servers(id,name,protocol,subnet,port) VALUES(1,'Lab','OpenVPN UDP','10.90.0.0/24',1194),(2,'Other','WireGuard','10.91.0.0/24',1195); INSERT INTO access_reservations(id,server,name,ip) VALUES(1,1,'A','10.90.0.2'),(2,1,'B','10.90.0.3'),(3,2,'Z','10.91.0.2'); INSERT INTO access_policy VALUES(1,'192.168.1.2:ping')")
	if err != nil {
		t.Fatal(err)
	}
	g := accessGroup{ID: 1, Name: "QA"}
	both := map[int64]bool{1: true, 2: true}
	save := func(k, x string) {
		t.Helper()
		if e := saveGroup(a, g, k, x, both); e != nil {
			t.Fatal(e)
		}
	}
	save("New group", "QA")
	save("New group", "Ops")
	if saveGroup(a, g, "Move", "", map[int64]bool{1: true, 3: true}) == nil {
		t.Fatal("cross server")
	}
	clients := func() []reservation {
		cs, e := accessClients(db, 1)
		if e != nil || len(cs) != 2 {
			t.Fatal(e)
		}
		return cs
	}
	if clients()[0].GroupID != 0 {
		t.Fatal("partial move")
	}
	save("Move", "")
	if clients()[0].Policy != "-" {
		t.Fatal("default")
	}
	save("Group LAN", "192.168.1.3:ping")
	save("Group limits", "1,256,-")
	cs := clients()
	if cs[1].Policy != "192.168.1.3:ping" || cs[0].GroupName != "QA" {
		t.Fatal(cs)
	}
	j := tcpJob{Clients: cs, Base: usageBook{-1: {Up: 100}}}
	r := j.meterRules("lk0")
	if strings.Count(r, "quota name g1") != 4 || strings.Count(r, "add quota") != 1 || strings.Count(r, "limit name gu1") != 2 || !strings.Contains(r, "1048476 bytes") {
		t.Fatal(r)
	}
	if cs[1].effectiveReason(usageBook{-1: {Down: 1 << 20}}) != "GROUP-QUOTA" {
		t.Fatal("quota")
	}
	if saveGroup(a, g, "Delete group", "QA", nil) == nil {
		t.Fatal("deleted occupied group")
	}
	g.ID = 2
	save("Move", "")
	if clients()[0].GroupName != "Ops" {
		t.Fatal("move")
	}
	save("Remove", "")
	if clients()[0].Policy != "192.168.1.2:ping" {
		t.Fatal("restore")
	}
	g.ID = 1
	save("Delete group", "QA")
}
