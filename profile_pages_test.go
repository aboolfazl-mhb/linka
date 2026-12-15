package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"strings"
	"testing"
)

func TestProfilePages(t *testing.T) {
	m := model{page: v2rayPage, w: 100, h: 24}
	m.items = []item{{"a", "VLESS", "", "VPNOnly"}, {"b", "HTTP", "", "ProxyOnly"}, {"c", "SOCKS5", "", "OtherProxy"}, {"d", "SHADOWSOCKS", "", "OtherVPN"}}
	if len(m.visible()) != 2 || strings.Contains(m.View(), "ProxyOnly") || !strings.Contains(m.View(), "VPNOnly") {
		t.Fatal("VPN entries")
	}
	m.filter = "VPNOnly"
	m.selected = []string{"a"}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.page != vpnPage || !strings.Contains(m.View(), "V2Ray") || !strings.Contains(m.View(), "Proxies") {
		t.Fatal("categories")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.page != proxyPage || len(m.selected) > 0 || len(m.visible()) != 2 || strings.Contains(m.View(), "VPNOnly") || !strings.Contains(m.View(), "ProxyOnly") {
		t.Fatal("proxy entries")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	m.input = "other"
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if a := m.visible(); m.page != proxyPage || len(a) != 1 || a[0].name != "c" {
		t.Fatal("proxy search")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.page != v2rayPage || len(m.visible()) != 2 {
		t.Fatal("back to VPN")
	}
	m.page = 2
	m.Update(result("Imported b"))
	m.Update(m.sample)
	if m.page != proxyPage || !m.focus || m.filter != "b" {
		t.Fatal("import destination")
	}
}

func TestCategoryMouse(t *testing.T) {
	m := model{w: 100, h: 24, page: vpnPage}
	m.Mouse = true
	m.Update(tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonLeft, X: 30, Y: 5})
	if m.page != proxyPage || !m.focus {
		t.Fatal("click", m.page)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.page != 2 {
		t.Fatal("Tab should go to Import")
	}
}
