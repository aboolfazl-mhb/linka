package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPrivateServiceWorkflow(t *testing.T) {
	dir := testAccess(t)
	if err := saveRoutes(routePlan{{IP: "172.25.0.10"}}); err != nil {
		t.Fatal(err)
	}
	_, err := db.Exec("INSERT INTO access_servers(id,name,protocol,subnet,port) VALUES(1,'Studio','WireGuard','10.90.0.0/24',51820),(2,'Elsewhere','OpenVPN TCP','10.91.0.0/24',1194);INSERT INTO access_reservations(id,server,name,ip) VALUES(1,1,'A','10.90.0.2'),(2,1,'B','10.90.0.3'),(3,2,'C','10.91.0.2');INSERT INTO access_groups(id,server,name) VALUES(1,1,'Team');INSERT INTO access_memberships VALUES(1,1)")
	if err != nil {
		t.Fatal(err)
	}
	m := model{dir: dir, w: 110, h: 30}
	m.Mouse = true
	m.deskRun(shortcut{key: ":sites"})
	m.deskRun(shortcut{key: ":sites-1"})
	if !m.servicesOpen {
		t.Fatal(m.msg)
	}
	a := m.servers[m.serverPos]
	send := func(k string) { m.Update(actionKey(k)) }
	send("A")
	m.input = "Office"
	send("Enter")
	m.input = "192.168.3.2:8080"
	send("Enter")
	if len(m.sites) != 1 || m.sites[0].Enabled || m.sites[0].VIP == "" {
		t.Fatal(m.msg, m.sites)
	}
	vip := m.sites[0].VIP
	if vip == "172.25.0.10" {
		t.Fatal("collision with routing")
	}
	send("S")
	cs, e := accessClients(db, 1)
	if e != nil {
		t.Fatal(e)
	}
	if m.sites[0].allow(cs[0]) {
		t.Fatal("unassigned client")
	}
	send("Enter")
	m.Update(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: 32, Y: 4})
	send("Enter")
	s := m.sites[0]
	if !s.allow(cs[0]) || s.allow(cs[1]) {
		t.Fatal(s, m.msg)
	}
	j := tcpJob{Server: a, Clients: cs, Services: m.sites}
	if !strings.Contains(j.pushes(cs[0]), vip) || strings.Contains(j.pushes(cs[1]), vip) {
		t.Fatal("routes")
	}
	if !strings.Contains(j.webRules("lk0"), "ip daddr "+vip+" drop") {
		t.Fatal("missing isolation")
	}
	send("Enter")
	send("Space")
	send("Esc")
	if !m.sites[0].allow(cs[0]) {
		t.Fatal("cancel")
	}
	s.Users[3] = true
	if saveService(dir, a, s, "acl") == nil {
		t.Fatal("cross-server grant")
	}
	m.reloadSites(a)
	if !m.sites[0].allow(cs[0]) {
		t.Fatal("rollback")
	}
	send("E")
	m.input = "Books"
	send("Enter")
	m.input = "192.168.3.2:8081"
	send("Enter")
	if m.sites[0].VIP != vip || m.sites[0].Name != "Books" {
		t.Fatal(m.msg)
	}
	send("A")
	m.input = "HR"
	send("Enter")
	m.input = "192.168.3.3:80"
	send("Enter")
	if len(m.sites) != 2 || m.sites[1].VIP == vip {
		t.Fatal("duplicate virtual IP", m.msg)
	}
	send("X")
	m.input = "HR"
	send("Enter")
	if len(m.sites) != 1 {
		t.Fatal(m.msg)
	}
}
func TestPrivateWebsiteHTTP(t *testing.T) {
	for _, v := range []string{"127.0.0.1:8000", "10.90.0.2:80", "example.org:443", "8.8.8.8:80", "192.168.1.1:0"} {
		if _, e := serviceTarget(v, "10.90.0.0/24"); e == nil {
			t.Fatal(v)
		}
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RequestURI() != "/app?q=1" || r.Header.Get("X-Forwarded-For") != "10.90.0.2" {
			t.Error("wrong query or remote address")
		}
		w.Header().Set("Location", "http://"+r.Host+"/login")
		w.WriteHeader(302)
	}))
	defer site.Close()
	b := webBinding{"172.25.0.10", strings.TrimPrefix(site.URL, "http://"), map[string]bool{"10.90.0.2": true}}
	for _, ip := range []string{"10.90.0.2", "10.90.0.3"} {
		req := httptest.NewRequest("GET", "/app?q=1", nil)
		req.Host = b.VIP
		req.RemoteAddr = ip + ":1234"
		req.Header.Set("X-Forwarded-For", "10.90.0.2")
		w := httptest.NewRecorder()
		b.handler().ServeHTTP(w, req)
		if ip == "10.90.0.2" {
			if w.Code != 302 || w.Header().Get("Location") != "http://172.25.0.10/login" {
				t.Fatal(w.Code, w.Header())
			}
		} else if w.Code != 403 {
			t.Fatal(w.Code)
		}
	}
}

func TestPrivateServiceSidebar(t *testing.T) {
	dir := testAccess(t)
	if _, e := db.Exec("INSERT INTO access_servers(name,protocol,subnet,port) VALUES('Studio','WireGuard','10.90.0.0/24',51820)"); e != nil {
		t.Fatal(e)
	}
	for _, h := range []int{24, 29, 30, 35, 38} {
		m := model{dir: dir, w: 110, h: h}
		m.Mouse = true
		found := false
		for y, line := range strings.Split(m.View(), "\n") {
			if strings.Contains(line, "Private Services") {
				found = true
				m.Update(tea.MouseMsg{Button: tea.MouseButtonLeft, Action: tea.MouseActionPress, X: 9, Y: y})
				if !m.open || len(m.menuEntries) != 1 {
					t.Fatal(h, m.menuTitle)
				}
				m.Update(actionKey("Enter"))
				if !m.servicesOpen {
					t.Fatal(h)
				}
				break
			}
		}
		if !found {
			t.Fatal(h)
		}
	}
}

func TestSitesKeyboard(t *testing.T) {
	dir := testAccess(t)
	if _, err := db.Exec("INSERT INTO access_servers(name,protocol,subnet,port) VALUES('Alpha','WireGuard','10.90.0.0/24',51820),('Beta','OpenVPN TCP','10.91.0.0/24',1194)"); err != nil {
		t.Fatal(err)
	}
	for _, mouse := range []bool{false, true} {
		m := model{dir: dir, w: 126, h: 34}
		m.Mouse = mouse
		send := func(k string) { m.Update(actionKey(k)) }
		for range 5 {
			send("Down")
		}
		if m.page != sitesPage || !strings.Contains(m.View(), "Choose") {
			t.Fatal(m.page)
		}
		send("Down")
		if m.page != 3 {
			t.Fatal(m.page)
		}
		send("Up")
		send("Enter")
		if !m.open {
			t.Fatal("chooser")
		}
		send("Down")
		send("Enter")
		if !m.servicesOpen || m.servers[m.serverPos].Name != "Beta" {
			t.Fatal(m.page, m.msg)
		}
		send("Esc")
		if m.page != sitesPage {
			t.Fatal("back")
		}
		m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
		if m.page != accessPage {
			t.Fatal(m.page)
		}
		send("Tab")
		if m.page != sitesPage {
			t.Fatal(m.page)
		}
		send("Enter")
		send("Esc")
		send("Tab")
		if m.page != 3 {
			t.Fatal("tab", m.page)
		}
	}
}
