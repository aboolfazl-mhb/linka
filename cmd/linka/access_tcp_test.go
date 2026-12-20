package main

import (
	"strings"
	"testing"
)

func TestAccessTCPConstraints(t *testing.T) {
	j := tcpJob{Action: "start", Server: accessServer{ID: 1, Name: "Lab", Protocol: "OpenVPN TCP", Subnet: "10.90.0.0/24", Port: 1194}, Clients: []reservation{{ID: 1, IP: "10.90.0.2"}}, Host: "192.168.66.2"}
	if e := j.validate(); e != nil {
		t.Fatal(e)
	}
	for _, bad := range []string{"127.0.0.1", "::1", "10.90.0.2", "8.8.8.8", "192.168.1.1\nroute foo", "0.0.0.0"} {
		j.Host = bad
		if j.validate() == nil {
			t.Fatal(bad)
		}
	}
	j.Host = "192.168.66.2"
	for _, op := range []string{"export", "block", "disconnect"} {
		j.Action = op
		j.Client = 2
		if j.validate() == nil {
			t.Fatal(op)
		}
		j.Client = 1
		if e := j.validate(); e != nil {
			t.Fatal(e)
		}
	}
	for _, ip := range []string{"10.90.0.0", "10.90.0.1", "10.90.0.255", "10.90.1.2"} {
		j.Clients[0].IP = ip
		if j.validate() == nil {
			t.Fatal(ip)
		}
	}
}
func TestAccessTCPFilter(t *testing.T) {
	rules := (tcpJob{Host: "192.168.66.2", Server: accessServer{Subnet: "10.90.0.0/24"}, Clients: []reservation{{IP: "10.90.0.2"}}}).lanRules("lk0_1", "10.90.0.1")
	for _, s := range []string{"ip daddr 192.168.66.2 accept", "ip daddr 192.168.66.2 masquerade", "incoming iifname \"lk0_1\" drop", "transit iifname \"lk0_1\" drop", "transit oifname \"lk0_1\" drop"} {
		if !strings.Contains(rules, s) {
			t.Fatal(s)
		}
	}
}
