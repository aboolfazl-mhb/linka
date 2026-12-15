package main

import (
	"app/linka/internal/mesh"
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/term"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const version = "1.27.0"

type speed struct {
	ID                    string
	Down, Up, RTT, Jitter float64
	At                    time.Time
}

func num(v float64) string {
	if v <= 0 {
		return "—"
	}
	return fmt.Sprintf("%.1f", v)
}
func measureSpeed(addr, id string) speed {
	s := speed{ID: id, At: time.Now()}
	tr := &http.Transport{Proxy: http.ProxyURL(&url.URL{Scheme: "http", Host: addr}), DisableCompression: true}
	defer tr.CloseIdleConnections()
	c := http.Client{Transport: tr, Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	transfer := func(n int, up bool) float64 {
		path := "https://speed.cloudflare.com/__down?bytes=" + fmt.Sprint(n)
		method := "GET"
		var body io.Reader
		if up {
			method = "POST"
			path = "https://speed.cloudflare.com/__up"
			data := make([]byte, n)
			rand.Read(data)
			body = bytes.NewReader(data)
		}
		req, _ := http.NewRequest(method, path, body)
		req.Header.Set("Cache-Control", "no-cache")
		start := time.Now()
		res, e := c.Do(req)
		if e != nil {
			return 0
		}
		defer res.Body.Close()
		size, e := io.Copy(io.Discard, io.LimitReader(res.Body, int64(n)+4096))
		if e != nil || res.StatusCode/100 != 2 || !up && size != int64(n) {
			return 0
		}
		return time.Since(start).Seconds()
	}
	c.Timeout = 4 * time.Second
	var samples []float64
	for j := 0; j < 5; j++ {
		t := transfer(1024, false)
		if t == 0 {
			if j < 2 {
				continue
			}
			break
		}
		if j > 0 {
			samples = append(samples, t*1000)
		}
	}
	for i, t := range samples {
		s.RTT += t / float64(len(samples))
		if i > 0 {
			s.Jitter += math.Abs(t-samples[i-1]) / float64(len(samples)-1)
		}
	}
	c.Timeout = 15 * time.Second
	if t := transfer(2097152, false); t > 0 {
		s.Down = 2097152 * 8 / 1e6 / t
	} else if t := transfer(262144, false); t > 0 {
		s.Down = 262144 * 8 / 1e6 / t
	}
	if t := transfer(524288, true); t > 0 {
		s.Up = 524288 * 8 / 1e6 / t
	}
	return s
}
func benchmark(dir string, ids []string) ([]string, error) {
	if len(ids) > 5 {
		return nil, errors.New("choose up to five servers")
	}
	active := read(dir, false)().(sample).active
	local := len(ids) == 0
	if local {
		if !validName.MatchString(active) {
			return nil, errors.New("connect a profile first")
		}
		ids = []string{active}
	}
	rows := []string{"Mbps down / up · HTTPS ms / jitter · health"}
	for _, id := range ids {
		var v speed
		if local {
			v = measureSpeed("127.0.0.1:17890", id)
		} else {
			o := eligible(dir, id)
			if o == nil {
				return nil, fmt.Errorf("unsupported profile %s", id)
			}
			withProxy(o, func(addr string) int { v = measureSpeed(addr, id); return 1 })
		}
		if v.ID == "" {
			rows = append(rows, id+" · unavailable")
			continue
		}
		if e := writeJSON(file(dir, "speed-"+id), v); e != nil {
			return nil, e
		}
		h := loadHist(dir)
		quality := "No prior HTTPS checks"
		if len(h[id]) > 0 {
			quality = fmt.Sprintf("%d%% success · %d/100", h.rate(id), h.last(id).Score)
		}
		if v.RTT > 0 {
			quality = fmt.Sprintf("HTTPS sample %.0f ms · ", v.RTT) + quality
		}
		rows = append(rows, id+"  "+titleFor(dir, id), fmt.Sprintf("↓ %s   ↑ %s   RTT %s   ± %s", num(v.Down), num(v.Up), num(v.RTT), num(v.Jitter)), quality)
	}
	return rows, nil
}
func doctor(dir string) []string {
	s := read(dir, false)().(sample)
	var rows []string
	check := func(name string, ok bool) {
		label := "FAIL"
		if ok {
			label = "OK"
		}
		rows = append(rows, label+"   "+name)
	}
	check("sing-box engine", exec.Command("sing-box", "version").Run() == nil)
	check("systemd user session", exec.Command("systemctl", "--user", "show-environment").Run() == nil)
	_, e := net.LookupHost("example.com")
	check("DNS", e == nil)
	check("HTTPS via system", exec.Command("curl", "-fsS", "--noproxy", "*", "--max-time", "7", "-o", "/dev/null", "https://example.com").Run() == nil)
	rows = append(rows, "Service   "+s.state, fmt.Sprintf("TUN active   %t", s.tun))
	if validName.MatchString(s.active) {
		check("active configuration", exec.Command("sing-box", "check", "-c", filepath.Join(dir, s.active+".json")).Run() == nil)
		check("proxy HTTPS", request("127.0.0.1:17890") > 0)
		check("traffic meter", s.metrics.live())
	}
	for _, f := range s.feeds {
		if f.Updated.IsZero() {
			rows = append(rows, f.Key+" · URL missing")
			continue
		}
		check("saved feed "+f.Key, len(f.IDs) > 0 && (f.Expire == 0 || f.Expire > time.Now().Unix()) && (f.Total == 0 || f.Used < f.Total))
	}
	return rows
}
func mini(dir string, once bool) {
	live := term.IsTerminal(1) && !once
	var old metrics
	for {
		m := getMetrics(dir)
		line := "Linka · offline"
		if m.live() {
			dt := m.Last.Sub(old.Last).Seconds()
			down, up := "—", "—"
			if dt > 0 && !old.Last.IsZero() {
				down = volume(int64(float64(m.Total.Down-old.Total.Down) / dt))
				up = volume(int64(float64(m.Total.Up-old.Total.Up) / dt))
			}
			u := m.Servers[m.ID]
			line = fmt.Sprintf("● %s  %s  ↓ %s/s  ↑ %s/s  Σ %s", titleFor(dir, m.ID), average(u), down, up, time.Duration(u.Seconds)*time.Second)
		}
		if !live {
			fmt.Println(line)
			return
		}
		w, _, _ := term.GetSize(1)
		fmt.Print("\r\033[K", fit(line, max(1, w-1)))
		old = m
		time.Sleep(time.Second)
	}
}

type event struct {
	At   time.Time
	Text string
}

func events(dir string) []event { var a []event; readJSON(file(dir, "events"), &a); return a }
func notify(dir, text string) {
	f, e := os.OpenFile(file(dir, "events")+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return
	}
	defer f.Close()
	syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
	a := events(dir)
	for _, v := range a {
		if text == v.Text && time.Since(v.At) < time.Minute {
			return
		}
	}
	a = append([]event{{time.Now(), text}}, a...)
	writeJSON(file(dir, "events"), a[:min(100, len(a))])
}
func alerts(dir string) []string {
	var rows []string
	for _, ev := range mesh.Latest(filepath.Dir(dir), 20) {
		rows = append(rows, ev.At.Format("Jan02 15:04")+"  "+ev.Network+" · "+ev.Kind+" · "+ev.Device)
	}
	for _, f := range catalogFor(dir).list(dir) {
		if f.Total > 0 && f.Used >= f.Total*9/10 {
			rows = append(rows, f.Key+" · low quota")
		}
		if f.Expire > 0 && time.Until(time.Unix(f.Expire, 0)) < 72*time.Hour {
			rows = append(rows, f.Key+" · expired or due in 3 days")
		}
	}
	for _, v := range events(dir) {
		rows = append(rows, v.At.Local().Format("Jan02 15:04")+"  "+v.Text)
	}
	if len(rows) == 0 {
		rows = append(rows, "No notifications")
	}
	return rows
}

type toolResult struct {
	title string
	lines []string
}
type toolsUI struct {
	panel, query    string
	cursor          int
	lines, selected []string
	working         bool
}

var commands = []string{"Mesh networks", "Traffic Insights", "Speed test · active", "Compare selected", "Notifications", "Doctor", "VPN", "Routing", "Access Server", "Subscriptions", "Settings", "Statistics", "Logs", "Dashboard", "Import", "Network identity", "Toggle TUN", "Disconnect"}

func (m model) choices() []string {
	var a []string
	for _, v := range commands {
		if strings.Contains(strings.ToLower(v), strings.ToLower(m.query)) {
			a = append(a, v)
		}
	}
	return a
}
func (m *model) tool(name string) tea.Cmd {
	m.panel = name
	m.toolCursor = 0
	m.lines = nil
	if name == "Palette" {
		m.query = ""
		return nil
	}
	if name == "Traffic Insights" {
		m.lines = appRows("")
		return nil
	}
	if name == "Notifications" {
		m.lines = alerts(m.dir)
		return nil
	}
	if name == "Compare selected" && len(m.selected) < 2 {
		m.lines = []string{"VPN / Proxies · mark 2–5 with X, then C"}
		return nil
	}
	if m.working {
		m.lines = []string{"Test already running"}
		return nil
	}
	m.working = true
	m.lines = []string{"Running…   Esc to return"}
	dir := m.dir
	var ids []string
	if name == "Compare selected" {
		ids = append(ids, m.selected...)
	}
	return func() tea.Msg {
		if name == "Doctor" {
			return toolResult{name, doctor(dir)}
		}
		rows, e := benchmark(dir, ids)
		if e != nil {
			rows = []string{e.Error()}
		}
		return toolResult{name, rows}
	}
}
func (m *model) panelKey(v tea.KeyMsg) tea.Cmd {
	k := v.String()
	list := m.lines
	palette := m.panel == "Palette"
	if palette {
		list = m.choices()
	}
	switch k {
	case "esc", "ctrl+p":
		m.panel = ""
	case "down":
		m.toolCursor = min(m.toolCursor+1, max(0, len(list)-1))
	case "up":
		m.toolCursor = max(0, m.toolCursor-1)
	case "backspace":
		if palette && len(m.query) > 0 {
			q := []rune(m.query)
			m.query = string(q[:len(q)-1])
			m.toolCursor = 0
		}
	case "enter":
		if !palette || len(list) == 0 {
			return nil
		}
		name := list[max(0, min(m.toolCursor, len(list)-1))]
		m.panel = ""
		m.focus = false
		if page, ok := map[string]int{"Dashboard": 0, "VPN": vpnPage, "Routing": routingPage, "Access Server": accessPage, "Import": 2, "Statistics": 3, "Logs": 4, "Settings": 5, "Subscriptions": 6, "Mesh networks": 7}[name]; ok {
			m.goPage(page)
			if page == 7 {
				m.reloadMesh()
			}
			m.details = false
			return nil
		}
		if key := map[string]string{"Network identity": "i", "Toggle TUN": "v", "Disconnect": "d"}[name]; key != "" {
			m.page = 0
			m.details = false
			_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
			return cmd
		}
		return m.tool(name)
	default:
		if palette && v.Type == tea.KeyRunes {
			m.query += clean(string(v.Runes))
			m.toolCursor = 0
		}
	}
	return nil
}
func (m model) panelView() string {
	u := m.ui()
	list := m.lines
	isPalette := m.panel == "Palette"
	if isPalette {
		list = m.choices()
	}
	w := min(m.w-4, 88)
	if w < 30 {
		w = max(20, m.w-2)
	}
	inner := w - 4
	cardH := min(max(10, m.h-6), 28)

	var body []string
	if isPalette {
		body = append(body,
			u.accent("⌕ ")+u.muted("Search › ")+u.bold(m.query)+u.accent("▏"),
			u.divider(inner),
		)
	}
	shortcuts := map[string]string{
		"Traffic Insights": "Y", "Speed test · active": "W",
		"Compare selected": "C",
		"Notifications":    "N",
		"Doctor":           "CLI",
		"VPN":              "Enter",
		"Subscriptions":    "P",
		"Logs":             "L",
		"Import":           "A",
		"Network identity": "I",
		"Toggle TUN":       "V",
		"Disconnect":       "D",
	}

	vis := max(1, cardH-2-len(body))
	start := max(0, m.toolCursor-vis+1)
	if len(list) == 0 {
		body = append(body, u.muted("  No matching commands"))
	}
	for j := start; j < min(len(list), start+vis); j++ {
		line := list[j]
		if j == m.toolCursor {
			if isPalette {
				sc := shortcuts[line]
				body = append(body, u.selectRow(u.pair("▸ "+line, sc, inner), inner))
			} else {
				body = append(body, u.selectRow("▸ "+line, inner))
			}
			continue
		}
		if isPalette {
			sc := shortcuts[line]
			if sc != "" {
				body = append(body, u.pair("  "+u.text(line), u.muted(sc), inner))
			} else {
				body = append(body, "  "+u.text(line))
			}
			continue
		}
		// Semantic formatting for Doctor / tool results
		switch {
		case strings.HasPrefix(line, "OK   "):
			body = append(body, "  "+u.success("✓ OK  ")+"  "+u.text(strings.TrimPrefix(line, "OK   ")))
		case strings.HasPrefix(line, "FAIL   "):
			body = append(body, "  "+u.danger("✗ FAIL")+"  "+u.bold(strings.TrimPrefix(line, "FAIL   ")))
		case strings.HasPrefix(line, "Service   "):
			val := strings.TrimPrefix(line, "Service   ")
			st := u.danger("○ " + val)
			if val == "active" {
				st = u.success("● active")
			}
			body = append(body, "  "+u.kv("Service", st, inner-2))
		case strings.HasPrefix(line, "TUN active   "):
			val := strings.TrimPrefix(line, "TUN active   ")
			body = append(body, "  "+u.kv("TUN active", u.togglePill(val == "true"), inner-2))
		case strings.Contains(line, "URL missing") || strings.Contains(line, "low quota") || strings.Contains(line, "expired"):
			body = append(body, "  "+u.warning("▲ "+line))
		case strings.HasPrefix(line, "↓ "):
			body = append(body, "  "+u.info(line))
		case strings.HasPrefix(line, "Running…"):
			body = append(body, "  "+u.accent("↻ ")+u.subtle(line))
		default:
			body = append(body, "  "+u.subtle(line))
		}
	}

	title := m.panel
	meta := fmt.Sprintf("%d items", len(list))
	if isPalette {
		title = "Command Palette"
		meta = fmt.Sprintf("%d/%d", min(m.toolCursor+1, len(list)), len(list))
	} else if title == "Doctor" {
		okCnt, failCnt := 0, 0
		for _, ln := range list {
			if strings.HasPrefix(ln, "OK   ") {
				okCnt++
			} else if strings.HasPrefix(ln, "FAIL   ") {
				failCnt++
			}
		}
		if okCnt+failCnt > 0 {
			meta = fmt.Sprintf("%d ok · %d fail", okCnt, failCnt)
		}
	}
	card := u.card(title, meta, body, cardH, w, true)

	header := u.pair(u.accent("◈ LINKA")+u.muted("  /  ")+u.bold(title), u.muted("Esc to close"), w)
	var hint string
	if isPalette {
		hint = u.keys(w, [2]string{"↑↓", "Move"}, [2]string{"Enter", "Run"}, [2]string{"Esc", "Close"})
	} else {
		hint = u.keys(w, [2]string{"↑↓", "Scroll"}, [2]string{"Esc", "Back"})
	}

	var out []string
	if m.Mouse {
		header = u.pair(u.bold(title), u.accent("‹ Close"), w)
		hint = u.muted("Scroll to browse · Click outside to close")
	}
	out = append(out, header)
	out = append(out, card...)
	out = append(out, "", fit(hint, w))

	padX := strings.Repeat(" ", max(1, (m.w-w)/2))
	padY := max(0, (m.h-len(out))/3)
	var final []string
	for j := 0; j < padY; j++ {
		final = append(final, "")
	}
	for _, line := range out {
		final = append(final, padX+fit(line, w))
	}
	return strings.Join(final, "\n")
}
func toolCLI(dir string, args []string) error {
	var lines []string
	var err error
	switch args[0] {
	case "version":
		fmt.Println(version)
		return nil
	case "mini":
		mini(dir, len(args) > 1)
		return nil
	case "doctor":
		lines = doctor(dir)
	case "notifications":
		lines = alerts(dir)
	case "compare", "speed":
		if args[0] == "compare" && len(args) < 3 {
			return errors.New("compare NAME NAME [NAME ...]")
		}
		lines, err = benchmark(dir, args[1:])
	default:
		return archiveCLI(dir, args)
	}
	for _, s := range lines {
		fmt.Println(s)
	}
	return err
}
