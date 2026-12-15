package main

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
	"time"
)

func TestAccessCalendar(t *testing.T) {
	a := userActivity{}
	now := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)
	a.record(now, lanTotals{Up: 100, Down: 200}, lanTotals{Up: 130, Down: 230})
	a.record(now, lanTotals{}, lanTotals{Up: 130, Down: 230})
	a.record(now.Add(time.Second), lanTotals{}, lanTotals{Up: 175, Down: 280})
	if a.period("2026-12-31") != (lanTotals{30, 30}) || a.period("2027-01") != (lanTotals{45, 50}) {
		t.Fatal(a)
	}
	a.record(now.AddDate(1, 0, 0), lanTotals{}, lanTotals{Up: 175, Down: 280})
	if _, ok := a.Days["2026-12-31"]; ok {
		t.Fatal("stale period retained")
	}
}
func TestAccessPeerAddress(t *testing.T) {
	for _, prefix := range []string{"tcp4-server:", "udp4:", ""} {
		row := "CLIENT_LIST\tc1\t" + prefix + "192.0.2.1:1100\t10.90.0.2\t\t30\t40\tdate\t1797334619"
		peer := ovObservations(row)["c1"]
		if peer.ip != "192.0.2.1" || peer.last != 1797334619 {
			t.Fatal(peer)
		}
	}
	if len(ovObservations("CLIENT_LIST\tc2\t192.0.2.2:1234\t\t\t0\t0\tdate\t1")) != 0 {
		t.Fatal("rejected login")
	}
	wg := wgObservations("aa 123\nbb 0", "aa [2001:db8::1]:443\nbb (none)")
	if len(wg) != 1 || wg["aa"].ip != "2001:db8::1" {
		t.Fatal(wg)
	}
}
func TestAccessRenew(t *testing.T) {
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	for _, tc := range [][3]string{
		{"500,64,2026-12-31T12:00Z", "100,1", "600,64,2027-01-01T12:00Z"},
		{"500,64,2026-01-01T00:00Z", "0,2", "500,64,2026-12-17T12:00Z"},
		{"256,0,-", "128,0", "384,0,-"},
		{"0,256,2026-12-31T12:00Z", "0,1", "0,256,2027-01-01T12:00Z"},
	} {
		v, e := renewSpec(tc[0], tc[1], now)
		if e != nil || v != tc[2] {
			t.Fatal(v, e)
		}
	}
	for _, s := range []string{"-1,0", "0,-1", "hello", "0,0", "0,1", "2147483647,0"} {
		if _, e := renewSpec("100,0,-", s, now); e == nil {
			t.Fatal(s)
		}
	}
	if !strings.Contains(allowanceText(accessLimit{MiB: 1}, 524288, 60), "50.0%") {
		t.Fatal("quota")
	}
}

func TestAccessDashboardLayout(t *testing.T) {
	for _, size := range [][2]int{{48, 18}, {80, 24}, {108, 30}, {140, 45}} {
		m := model{w: size[0], h: size[1], page: accessPage}
		m.servers = []accessServer{{ID: 1, Protocol: "WireGuard", Subnet: "10.90.0.0/24"}}
		m.reserved = []reservation{{ID: 1, Name: "One", IP: "10.90.0.2", Limits: "100,64,-"}}
		m.clientsOpen = true
		m.clientDetail = true
		m.clientLive = true
		m.book = activityBook{At: time.Now().UnixMilli(), Clients: map[int64]userActivity{1: {Endpoint: "192.0.2.55", State: "RECENT", Last: 12345}}}
		m.upTrend = []float64{100, 300}
		m.downTrend = []float64{20, 300}
		for _, mode := range []string{"", "Renew", "Limits"} {
			m.mode = mode
			view := m.View()
			if strings.Contains(view, "192.0.2.55") {
				t.Fatal("address not masked")
			}
			lines := strings.Split(view, "\n")
			if len(lines) > m.h {
				t.Fatal(size, "height")
			}
			for _, line := range lines {
				if ansi.StringWidth(line) > m.w {
					t.Fatal(size, line)
				}
			}
		}
		m.mode = ""
		m.revealAddress = true
		if m.w >= 108 && !strings.Contains(m.View(), "192.0.2.55") {
			t.Fatal("address hidden after Z")
		}
	}
}
