package main

import (
	"encoding/json"
	tea "github.com/charmbracelet/bubbletea"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type location struct{ IP, Country, City, Org string }
type identity struct {
	key           string
	system, proxy location
	checked       time.Time
	changed       bool
}

func lookupIP(proxy bool) location {
	tr := &http.Transport{DisableKeepAlives: true}
	if proxy {
		tr.Proxy = http.ProxyURL(&url.URL{Scheme: "http", Host: "127.0.0.1:17890"})
	}
	c := http.Client{Transport: tr, Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for _, endpoint := range []string{"https://ipinfo.io/json", "https://api.ipify.org?format=json"} {
		res, err := c.Get(endpoint)
		if err != nil {
			continue
		}
		var v location
		err = json.NewDecoder(io.LimitReader(res.Body, 32768)).Decode(&v)
		res.Body.Close()
		if res.StatusCode == 200 && err == nil && net.ParseIP(v.IP) != nil {
			return v
		}
	}
	return location{}
}
func (m model) routeKey() string {
	k := m.state + "/" + m.active
	if m.tun {
		k += "/tun"
	}
	return k
}
func (m *model) checkIP(force bool) tea.Cmd {
	k := m.routeKey()
	if m.checking || (!force && (m.page != 0 || m.identity.key == k && time.Since(m.identity.checked) < time.Minute)) {
		return nil
	}
	m.checking = true
	active := m.state == "active"
	return func() tea.Msg {
		v := identity{key: k}
		ch := make(chan location, 1)
		if active {
			go func() { ch <- lookupIP(true) }()
		}
		v.system = lookupIP(false)
		if active {
			v.proxy = <-ch
		}
		v.checked = time.Now()
		return v
	}
}
func (m model) ipRows(w int) []string {
	u := m.ui()
	v := m.identity
	if v.key != m.routeKey() {
		return []string{u.muted("↻ Checking public IP…")}
	}
	value := func(s string) string {
		if s == "" {
			return u.muted("Unavailable")
		}
		if m.showIP {
			return u.bold(s)
		}
		if strings.Contains(s, ":") {
			return u.text(strings.Split(s, ":")[0] + ":…")
		}
		p := strings.Split(s, ".")
		return u.text(p[0] + ".***.***." + p[3])
	}
	geo := func(x location) string {
		code := x.Country
		if len(code) == 2 && code[0] >= 'A' && code[0] <= 'Z' && code[1] >= 'A' && code[1] <= 'Z' {
			code = m.title(string([]rune{0x1f1e6 + rune(code[0]-65), 0x1f1e6 + rune(code[1]-65)}) + " " + code)
		}
		res := clean(strings.TrimSpace(code + "  " + x.City))
		if res == "" {
			return u.muted("—")
		}
		return u.text(res)
	}
	org := func(s string) string {
		s = clean(strings.TrimSpace(s))
		if s == "" {
			return u.muted("—")
		}
		return u.subtle(s)
	}
	status := u.success("● HTTPS OK")
	if v.system.IP == "" {
		status = u.danger("▲ Check failed")
	}
	if v.changed {
		status += " " + u.warning("· IP changed")
	}
	if m.checking {
		status = u.warning("↻ Refreshing…")
	}
	proxy := u.muted("Off")
	if m.state == "active" {
		proxy = value(v.proxy.IP)
	}
	rows := []string{
		u.kv("System", value(v.system.IP), w),
		u.kv("Proxy", proxy, w),
		u.kv("Location", geo(v.system), w),
		u.kv("Provider", org(v.system.Org), w),
		u.pair(status, u.muted(v.checked.Local().Format("15:04:05")), w),
	}
	if m.details {
		rows = append(rows,
			"",
			u.accent("Proxy exit"),
			u.kv("Location", geo(v.proxy), w),
			u.kv("Provider", org(v.proxy.Org), w),
			"",
			u.keys(w, [2]string{"U", "Refresh"}, [2]string{"Z", "Mask"}, [2]string{"I", "Back"}),
		)
	}
	return rows
}
