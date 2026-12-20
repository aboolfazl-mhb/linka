package main

import (
	"testing"
	"time"
)

func TestAccessSecurityHours(t *testing.T) {
	mon := time.Date(2026, 12, 14, 8, 0, 0, 0, time.UTC)
	for _, x := range []struct {
		spec string
		at   time.Time
		want bool
	}{
		{"12345 08:00-17:00", mon, true}, {"12345 08:00-17:00", mon.Add(9 * time.Hour), false}, {"7 23:00-09:00", mon, true}, {"1 23:00-09:00", mon, false}, {"-", mon, true}} {
		ok, e := allowedTime(x.spec, x.at)
		if e != nil || ok != x.want {
			t.Fatal(x, e)
		}
	}
	for _, bad := range []string{"8 00:00-12:00", "1 07:00-07:00", "1 20:00-26:00"} {
		if _, e := allowedTime(bad, mon); e == nil {
			t.Fatal(bad)
		}
	}
}
func TestAccessSecurity(t *testing.T) {
	testAccess(t)
	a := accessServer{ID: 1, Rev: 1, Name: "Lab", Subnet: "10.90.0.0/24", Protocol: "OpenVPN UDP", Port: 1194}
	if _, e := db.Exec("INSERT INTO access_servers(id,name,protocol,subnet,port) VALUES(1,'Lab','OpenVPN UDP','10.90.0.0/24',1194)"); e != nil {
		t.Fatal(e)
	}
	for _, n := range []string{"Phone", "Desktop", "Other"} {
		if e := reserveClient(a, n); e != nil {
			t.Fatal(e)
		}
	}
	list := func() []reservation {
		cs, e := accessClients(db, 1)
		if e != nil {
			t.Fatal(e)
		}
		return cs
	}
	set := func(i int, op, v string) {
		t.Helper()
		if e := setDevice(a, list()[i], op, v); e != nil {
			t.Fatal(e)
		}
	}
	set(0, "Owner", "Ali")
	set(0, "Device/session cap", "2,1")
	set(1, "Owner", "ali")
	if setDevice(a, list()[2], "Owner", "ali") == nil {
		t.Fatal("cap ignored")
	}
	cs := list()
	j := tcpJob{Server: a, Clients: cs}
	seen := map[string]observedPeer{"c1": {last: 90}, "c2": {last: 60}}
	cuts := j.sessionCuts(seen, time.Now())
	if !cuts[1] || cuts[2] || cuts[3] {
		t.Fatal(cuts)
	}
	set(0, "Toggle device", "Phone")
	if list()[0].restriction(time.Now()) != "DISABLED" {
		t.Fatal("enabled")
	}
	set(0, "Toggle device", "Phone")
	if e := saveGroup(a, accessGroup{}, "New group", "Team", nil); e != nil {
		t.Fatal(e)
	}
	if e := saveGroup(a, accessGroup{ID: 1}, "Move", "", map[int64]bool{1: true, 2: true}); e != nil {
		t.Fatal(e)
	}
	set(0, "Group hours", "1 08:00-17:00")
	set(1, "Device hours", "1 10:00-18:00")
	mon := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	cs = list()
	if cs[0].restriction(mon) != "" || cs[1].restriction(mon) != "SCHEDULE" || cs[1].restriction(mon.Add(8*time.Hour)) != "SCHEDULE" {
		t.Fatal(cs)
	}
	var n int
	if e := db.QueryRow("SELECT count(*) FROM security_log WHERE event LIKE '%device_policy'").Scan(&n); e != nil || n < 5 {
		t.Fatal(n, e)
	}
}
