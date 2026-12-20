package main

import (
	"fmt"
	"net"
	"os"
	"strings"
	"testing"
)

func TestDashboardPing(t *testing.T) {
	ln, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer ln.Close()
	dir := t.TempDir()
	data := fmt.Sprintf(`{"outbounds":[{"type":"socks","server":"127.0.0.1","server_port":%d}]}`, ln.Addr().(*net.TCPAddr).Port)
	if e = os.WriteFile(dir+"/demo.json", []byte(data), 0600); e != nil {
		t.Fatal(e)
	}
	m := model{w: 80, h: 24, sample: read(dir, false)().(sample)}
	m.active = "demo"
	m.state = "active"
	m.times = m.measure()().(measurements)
	r := m.ping(m.items[0])
	if !strings.HasSuffix(r, " ms") {
		t.Fatal(r)
	}
	for _, width := range []int{36, 80} {
		m.w = width
		for _, p := range []int{0, proxyPage} {
			m.page = p
			if !strings.Contains(m.View(), r) {
				t.Fatal(m.View())
			}
		}
	}
	ln.Close()
	if probe(m.items[0].addr) != "failed" {
		t.Fatal("closed listener")
	}
	if m.ping(item{kind: "DIRECT"}) != "—" {
		t.Fatal("direct")
	}
}
