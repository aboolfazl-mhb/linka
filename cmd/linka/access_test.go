package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"net"
	"net/netip"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func testAccess(t *testing.T) string {
	t.Helper()
	d := filepath.Join(t.TempDir(), "profiles")
	if err := openStore(d); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close(); db = nil })
	return d
}
func TestAccessStore(t *testing.T) {
	dir := testAccess(t)
	subnet, e := accessSuggest(dir, nil)
	if e != nil {
		t.Fatal(e)
	}
	a := accessServer{Name: "Lab", Protocol: "OpenVPN TCP", Port: 43125, Subnet: strings.TrimSuffix(subnet, "24") + "30"}
	id, e := saveAccess(dir, a)
	if e != nil {
		t.Fatal(e)
	}
	all, e := accessList(db)
	if e != nil || len(all) != 1 || all[0].ID != id {
		t.Fatal(all, e)
	}
	a = all[0]
	if e = reserveClient(a, "First"); e != nil {
		t.Fatal(e)
	}
	if reserveClient(a, "Full") == nil || deleteAccess(a) == nil {
		t.Fatal("pool capacity or deletion")
	}
	a.Subnet = subnet
	if _, e = saveAccess(dir, a); e == nil {
		t.Fatal("changed pool while reserved")
	}
	a = all[0]
	a.Name = "Edited"
	if _, e = saveAccess(dir, a); e != nil {
		t.Fatal(e)
	}
	if _, e = saveAccess(dir, a); e == nil {
		t.Fatal("stale update")
	}
	db.Close()
	if e = openStore(dir); e != nil {
		t.Fatal(e)
	}
	rows, e := accessClients(db, id)
	p := netip.MustParsePrefix(subnet)
	if e != nil || len(rows) != 1 || rows[0].IP != p.Addr().Next().Next().String() {
		t.Fatal(e, rows)
	}
	if _, e = db.Exec("DELETE FROM access_reservations WHERE server=?", id); e != nil {
		t.Fatal(e)
	}
	all, _ = accessList(db)
	if e = deleteAccess(all[0]); e != nil {
		t.Fatal(e)
	}
}
func TestAccessConflicts(t *testing.T) {
	dir := testAccess(t)
	a := accessServer{Name: "One", Protocol: "WireGuard", Port: 51820, Subnet: "10.91.0.0/24"}
	for _, ip := range []string{"10.0.0.0/7", "172.16.0.0/11", "192.168.0.0/15", "0.0.0.0/0", "192.0.2.0/24", "10.1.2.1/24", "10.0.0.0/31", "fd00::/64"} {
		if _, e := accessPrefix(ip); e == nil {
			t.Fatal(ip)
		}
	}
	b := accessServer{Name: "Two", Protocol: "OpenVPN UDP", Port: a.Port, Subnet: "10.92.0.0/24"}
	if accessConflict(b, []accessServer{a}) == nil {
		t.Fatal("shared UDP port")
	}
	b.Protocol = "OpenVPN TCP"
	if e := accessConflict(b, []accessServer{a}); e != nil {
		t.Fatal(e)
	}
	b.Subnet = "10.91.0.128/25"
	if accessConflict(b, []accessServer{a}) == nil {
		t.Fatal("overlap")
	}
	if e := saveRoutes(routePlan{{Profile: "demo", IP: "172.25.0.10"}}); e != nil {
		t.Fatal(e)
	}
	b.Subnet = "172.25.0.0/24"
	if _, e := saveAccess(dir, b); e == nil {
		t.Fatal("routing overlap")
	}
	b.Subnet = "172.30.255.0/24"
	if _, e := saveAccess(dir, b); e == nil {
		t.Fatal("TUN overlap")
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer ln.Close()
	if busy, e := portUsed("tcp", ln.Addr().(*net.TCPAddr).Port); !busy || e != nil {
		t.Fatal(busy, e)
	}
}
func TestAccessPanel(t *testing.T) {
	dir := testAccess(t)
	m := model{dir: dir, w: 90, h: 24}
	m.goPage(accessPage)
	key := func(k string) { m.Update(actionKey(k)) }
	text := func(s string) { m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}) }
	key("A")
	text("Office")
	key("Esc")
	if len(m.servers) > 0 || m.mode != "" {
		t.Fatal("cancel")
	}
	key("A")
	text("Office")
	key("Enter")
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	key("Enter")
	key("Enter")
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	text(strconv.Itoa(42195))
	key("Enter")
	if len(m.servers) != 1 || m.servers[0].Protocol != "OpenVPN UDP" {
		t.Fatal(m.mode, m.msg, m.View())
	}
	key("Enter")
	key("A")
	text("User1")
	key("Enter")
	key("A")
	text("user1")
	key("Enter")
	if len(m.reserved) != 1 || m.msg == "" {
		t.Fatal("duplicate")
	}
	key("Esc")
	key("X")
	text("User1")
	key("Enter")
	key("Esc")
	if len(m.reserved) > 0 || m.clientsOpen {
		t.Fatal(m.View())
	}
	key("X")
	text("Office")
	key("Enter")
	if len(m.servers) > 0 {
		t.Fatal(m.View())
	}
}
