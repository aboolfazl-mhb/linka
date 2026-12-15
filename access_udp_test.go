package main

import (
	"net"
	"testing"
)

func TestAccessUDP(t *testing.T) {
	a := accessServer{ID: 1, Name: "A", Protocol: "OpenVPN UDP", Subnet: "10.90.0.0/24", Port: 1194}
	j := tcpJob{Action: "start", Server: a, Host: "192.168.66.2"}
	if err := j.validate(); err != nil {
		t.Fatal(err)
	}
	if a.ovProto(true) != "udp4" || a.ovProto(false) != "udp4" {
		t.Fatal("UDP transport")
	}
	b := accessServer{ID: 2, Name: "B", Protocol: "OpenVPN TCP", Subnet: "10.91.0.0/24", Port: 1194}
	if b.ovProto(true) != "tcp4-server" || b.ovProto(false) != "tcp-client" {
		t.Fatal("TCP transport")
	}
	if err := accessConflict(a, []accessServer{b}); err != nil {
		t.Fatal(err)
	}
	b.Protocol = "WireGuard"
	if accessConflict(a, []accessServer{b}) == nil {
		t.Fatal("UDP collision")
	}
	b.Protocol = "Unsupported"
	j.Server = b
	if j.validate() == nil {
		t.Fatal("unsupported protocol")
	}
	sock, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer sock.Close()
	if used, e := portUsed(a.transport(), sock.LocalAddr().(*net.UDPAddr).Port); e != nil || !used {
		t.Fatal("occupied UDP port missed", e)
	}
}
