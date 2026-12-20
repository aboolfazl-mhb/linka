package main

import (
	"strings"
	"testing"
	"time"
)

func TestAccessLimits(t *testing.T) {
	for _, bad := range []string{"-1,0,-", "1,2", "0,-1,-", "0,0,2027-02-30T00:00Z", "0,0,2027-01-01", "1,2000000,-"} {
		if _, e := parseLimits(bad); e == nil {
			t.Fatal(bad)
		}
	}
	spec := "1,64,2028-01-01T00:00Z"
	l, e := parseLimits(spec)
	if e != nil {
		t.Fatal(e)
	}
	if l.reason(lanTotals{Up: 524288, Down: 524288}, l.Expiry-1) != "QUOTA" || l.reason(lanTotals{}, l.Expiry) != "EXPIRED" || l.reason(lanTotals{}, l.Expiry-1) != "" {
		t.Fatal(l)
	}
	j := tcpJob{Clients: []reservation{{ID: 3, IP: "10.90.0.2", Limits: "1,64,-"}}, Base: usageBook{3: {Up: 80, Down: 20}}}
	r := j.meterRules("lk0")
	if !strings.Contains(r, "over 1048476 bytes") || strings.Count(r, "quota name q3") != 2 || strings.Count(r, "rate over 64 kbytes/second") != 2 {
		t.Fatal(r)
	}
	if _, reason := meterText(" usage3=1,2,EXPIRED ", 3); reason != "EXPIRED" {
		t.Fatal(reason)
	}
	if (accessLimit{}).reason(lanTotals{Up: 1 << 40}, time.Now().Unix()) != "" {
		t.Fatal("unlimited")
	}
}
func TestAccessLimitStore(t *testing.T) {
	testAccess(t)
	a := accessServer{ID: 1, Rev: 1, Name: "Lab", Protocol: "OpenVPN UDP", Subnet: "10.90.0.0/24", Port: 1194}
	if _, e := db.Exec("INSERT INTO access_servers(id,name,protocol,subnet,port) VALUES(?,?,?,?,?)", a.ID, a.Name, a.Protocol, a.Subnet, a.Port); e != nil {
		t.Fatal(e)
	}
	if e := reserveClient(a, "test"); e != nil {
		t.Fatal(e)
	}
	cs, e := accessClients(db, 1)
	if e != nil || len(cs) != 1 {
		t.Fatal(e)
	}
	if e = saveLimits(a, cs[0], "1,64,-"); e != nil {
		t.Fatal(e)
	}
	cs, e = accessClients(db, 1)
	if e != nil || cs[0].Limits != "1,64,-" {
		t.Fatal(e)
	}
	if e = saveLimits(a, cs[0], "-"); e != nil {
		t.Fatal(e)
	}
	cs, e = accessClients(db, 1)
	if e != nil || cs[0].Limits != "" {
		t.Fatal(e)
	}
}
