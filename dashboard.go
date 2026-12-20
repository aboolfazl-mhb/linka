package main

import (
	"app/linka/internal/mesh"
	_ "app/linka/theme"
	"encoding/json"
	"errors"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	l "github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

type item struct{ name, kind, addr, title string }
type sample struct {
	routes                     []routeView
	proxies                    proxyCache
	latest                     []mesh.Event
	tun                        bool
	metrics                    metrics
	feeds                      []feed
	hist                       history
	smart                      bool
	state, active, since, logs string
	items                      []item
	rx, tx                     int64
	at                         time.Time
}
type result string
type frame time.Time
type measurements map[string]string
type proxySaveError struct{ results measurements }

func probe(addr string) string {
	start := time.Now()
	c, err := net.DialTimeout("tcp", addr, 2500*time.Millisecond)
	elapsed := time.Since(start)
	if err != nil {
		var e net.Error
		if errors.As(err, &e) && e.Timeout() {
			return "timeout"
		}
		return "failed"
	}
	c.Close()
	if elapsed < time.Millisecond {
		return "<1 ms"
	}
	return fmt.Sprintf("%d ms", elapsed.Round(time.Millisecond).Milliseconds())
}
func (m *model) measure() tea.Cmd { return m.measureProfiles(false) }
func (m *model) measureProfiles(manual bool) tea.Cmd {
	if m.testing {
		return nil
	}
	targets := map[string]bool{}
	proxies := map[string]bool{}
	dir := m.dir
	for _, i := range m.items {
		if manual && profilePage(m.page) && i.category() != m.page {
			continue
		}
		if i.category() == proxyPage && i.addr != "" {
			if !manual && m.proxies[i.addr].Ping != "" {
				continue
			}
			proxies[i.addr] = true
		}
		if i.addr != "" {
			targets[i.addr] = true
		}
	}
	m.next = time.Now().Add(60 * time.Second)
	if len(targets) == 0 {
		return nil
	}
	m.testing = true
	return func() tea.Msg {
		results := measurements{}
		var lock sync.Mutex
		var wg sync.WaitGroup
		jobs := make(chan string, len(targets))
		for a := range targets {
			jobs <- a
		}
		close(jobs)
		for j := 0; j < min(4, len(targets)); j++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for a := range jobs {
					r := probe(a)
					lock.Lock()
					results[a] = r
					lock.Unlock()
				}
			}()
		}
		wg.Wait()
		if err := saveProxyResults(dir, proxies, results); err != nil {
			return proxySaveError{results}
		}
		return results
	}
}
func (m model) ping(i item) string {
	if i.addr == "" {
		return "—"
	}
	if i.category() == proxyPage && m.proxies[i.addr].Ping != "" {
		return m.proxies[i.addr].Ping
	}
	if r := m.times[i.addr]; r != "" {
		return r
	}
	return "…"
}

type prefs struct {
	Theme                     int
	HideLogo, NoMotion, Mouse bool
	MouseConfigured           bool
	Stars                     map[string]bool
}

var themes = []string{"Tokyo Night", "Catppuccin Mocha", "Dracula", "Nord", "OLED Black", "Monochrome", "Ubuntu"}
var accents = []string{"75", "183", "213", "110", "15", "7", "208"}

func (m *model) savePrefs() {
	m.plain = m.Theme == 5
	if e := writeJSON(file(m.dir, "appearance"), m.prefs); e != nil {
		m.msg = e.Error()
	}
}

type pulse time.Time

func animate() tea.Cmd {
	return tea.Tick(105*time.Millisecond, func(t time.Time) tea.Msg { return pulse(t) })
}

type model struct {
	accessPanel
	routingUI
	meshState
	toolsUI
	identity                  identity
	checking, showIP, details bool

	categoryPage int
	frameNo      int
	notice       time.Time
	prefs
	subpos   int
	starred  bool
	pending  string
	imported string

	flags   string
	ranked  bool
	times   measurements
	next    time.Time
	testing bool
	sample
	w, h, page, pos                             int
	engine, dir, mode, input, name, filter, msg string
	focus, plain, busy                          bool
	totalRX, totalTX                            int64
	down, up                                    []float64
}

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}
func read(dir string, logs bool, routing ...bool) tea.Cmd {
	return func() tea.Msg {
		s := sample{state: "unknown", active: "—", since: "—", at: time.Now()}
		out, _ := exec.Command("systemctl", "--user", "show", "linka.service", "-p", "ActiveState,MainPID,ActiveEnterTimestampMonotonic").Output()
		for _, line := range strings.Split(string(out), "\n") {
			k, v, _ := strings.Cut(line, "=")
			switch k {
			case "ActiveState":
				s.state = v
			case "MainPID":
				b, _ := os.ReadFile("/proc/" + v + "/cmdline")
				for _, p := range strings.Split(string(b), "\x00") {
					if filepath.Dir(p) == dir {
						s.active = strings.TrimSuffix(filepath.Base(p), ".json")
					}
				}
			case "ActiveEnterTimestampMonotonic":
				u, _ := os.ReadFile("/proc/uptime")
				var sec float64
				fmt.Sscan(string(u), &sec)
				start, _ := strconv.ParseFloat(v, 64)
				if start > 0 {
					s.since = (time.Duration(sec-start/1e6) * time.Second).String()
				}
			}
		}
		if s.state != "active" {
			s.since = "—"
			s.active = "—"
		}
		s.routes = routeViews(len(routing) > 0 && routing[0])
		cat := catalogFor(dir)
		s.feeds = cat.list(dir)
		s.proxies = loadProxyCache(dir)
		files, _ := os.ReadDir(dir)
		for _, f := range files {
			n := strings.TrimSuffix(f.Name(), ".json")
			if cat.Hidden[n] && n != s.active {
				continue
			}
			if n == f.Name() || !validName.MatchString(n) || !f.Type().IsRegular() {
				continue
			}
			b, _ := os.ReadFile(filepath.Join(dir, f.Name()))
			var cfg struct {
				Outbounds []struct {
					Type, Server, Network, Version string
					Port                           int `json:"server_port"`
				}
			}
			addr := ""
			json.Unmarshal(b, &cfg)
			kind := "—"
			if len(cfg.Outbounds) > 0 {
				o := cfg.Outbounds[0]
				kind = strings.ToUpper(clean(o.Type))
				if o.Type == "socks" && o.Version == "5" {
					kind = "SOCKS5"
				}
				switch o.Type {
				case "vless", "vmess", "trojan", "shadowsocks", "socks", "http", "anytls", "ssh", "shadowtls":
					if o.Server != "" && o.Port > 0 && o.Port <= 65535 && o.Network != "udp" {
						addr = net.JoinHostPort(o.Server, strconv.Itoa(o.Port))
					}
				}
			}
			it := item{n, kind, addr, titleFor(dir, n)}
			if it.category() == proxyPage {
				it.title = s.proxies[addr].label(it.title)
			}
			s.items = append(s.items, it)
		}
		s.metrics = getMetrics(dir)
		s.rx = s.metrics.Total.Down
		s.tx = s.metrics.Total.Up
		if logs {
			b, _ := exec.Command("journalctl", "--user", "-u", "linka.service", "-n", "40", "-o", "cat", "--no-pager").Output()
			s.logs = strings.TrimSpace(string(b))
		}
		s.tun = tunOn()
		s.hist = loadHist(dir)
		s.smart = watching()
		s.latest = mesh.Latest(filepath.Dir(dir), 1)
		return s
	}
}
func (m model) Init() tea.Cmd {
	if m.NoMotion {
		return read(m.dir, false)
	}
	return tea.Batch(read(m.dir, false), animate())
}
func country(t string) (string, string) {
	r := []rune(t)
	for j := 0; j+1 < len(r); j++ {
		a, b := r[j]-0x1f1e6, r[j+1]-0x1f1e6
		if a >= 0 && a < 26 && b >= 0 && b < 26 {
			return string([]rune{'A' + a, 'A' + b}), strings.TrimSpace(string(r[:j]) + string(r[j+2:]))
		}
	}
	return "", t
}
func (m model) title(t string) string {
	code, name := country(t)
	if code == "" {
		return t
	}
	if m.flags == "text" {
		return name
	}
	if m.flags == "sixel" && icons[code] != "" {
		return "  " + string(rune(0xe000+int(code[0]-'A')*26+int(code[1]-'A'))) + " " + name
	}
	return string([]rune{0x1f1e6 + rune(code[0]-'A'), 0x1f1e6 + rune(code[1]-'A')}) + " " + name
}
func latencyValue(p string) int {
	if p == "<1 ms" {
		return 0
	}
	n, e := strconv.Atoi(strings.TrimSuffix(p, " ms"))
	if e != nil {
		return 1 << 30
	}
	return n
}
func (m model) colored(p string) string {
	u := m.ui()
	if p == "—" || p == "…" {
		return u.muted(p)
	}
	if !u.color {
		return p
	}
	n := latencyValue(p)
	c := u.p.Danger
	if n < 100 {
		c = u.p.Success
	} else if n < 150 {
		c = u.p.Info
	} else if n < 200 {
		c = u.p.Warning
	}
	return l.NewStyle().Foreground(c).Render(p)
}
func (m model) visible() (a []item) {
	for _, i := range m.items {
		if profilePage(m.page) && i.category() != m.page {
			continue
		}
		code, _ := country(i.title)
		if m.starred && !m.Stars[i.name] {
			continue
		}
		if strings.Contains(strings.ToLower(i.name+" "+i.title+" "+code), strings.ToLower(m.filter)) {
			a = append(a, i)
		}
	}
	if m.ranked {
		sort.SliceStable(a, func(i, j int) bool { return latencyValue(m.ping(a[i])) < latencyValue(m.ping(a[j])) })
	}
	return
}
func (m *model) action(args ...string) tea.Cmd {
	m.busy = true
	m.msg = "Working…"
	m.notice = time.Time{}
	work := func() tea.Msg {
		var cmd *exec.Cmd
		if args[0] == "import" {
			cmd = exec.Command("/proc/self/exe", "import", args[1], "-")
			cmd.Stdin = strings.NewReader(args[2])
		} else {
			cmd = exec.Command("/proc/self/exe", args...)
		}
		b, e := cmd.CombinedOutput()
		if e != nil {
			return result("Failed · " + clean(strings.TrimSpace(string(b))))
		}
		if args[0] == "sub" {
			return result(clean(strings.TrimSpace(string(b))))
		}
		if args[0] == "tun" {
			return result(clean(string(b)))
		}
		if args[0] == "smart" {
			return result("Smart mode · testing profiles in background")
		}
		if args[0] == "manual" {
			return result("Manual mode")
		}
		if args[0] == "test" || args[0] == "import" {
			return result(strings.TrimSpace(string(b)))
		}
		return result(map[string]string{"import": "Profile saved", "connect": "Start requested · check service state", "disconnect": "Service stopped"}[args[0]])
	}
	if !m.NoMotion {
		return tea.Batch(work, animate())
	}
	return work
}
func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case deskResult:
		m.busy = false
		m.panel = "Management"
		m.toolCursor = 0
		m.lines = nil
		for _, line := range strings.Split(v.message, "\n") {
			m.lines = append(m.lines, clean(line))
		}
		return m, nil
	case routeAuth:
		if v.err != nil {
			m.routeNotice("Failed · Authorization cancelled")
			return m, nil
		}
		return m, m.routeAction(v.op, v.id)
	case relayEvent:
		return m, m.hostEvent(v)
	case usageResult:
		if m.ops != "Usage" || m.epoch != v.epoch {
			return m, nil
		}
		if v.err != nil {
			m.problem = v.err.Error()
			return m, nil
		}
		m.usage = v.u
		m.budget = v.b
		m.dayIndex = max(0, min(m.dayIndex, len(v.u.Days)-1))
		if m.anchor == "" {
			return m, m.usagePoll(3 * time.Second)
		}
		return m, nil
	case dailyResult:
		if m.ops != "History" || m.epoch != v.epoch {
			return m, nil
		}
		if v.err != nil {
			m.problem = v.err.Error()
			return m, nil
		}
		m.report = v.report
		m.row = max(0, min(m.row, len(v.report.Events)-1))
		if m.offset == 0 {
			return m, m.dailyPoll(2 * time.Second)
		}
		return m, nil
	case healthResult:
		if m.ops != "Health" || m.epoch != v.epoch {
			return m, nil
		}
		if v.err != nil {
			m.problem = v.err.Error()
			return m, nil
		}
		m.problem = ""
		m.rate = v.h.Rates(m.health)
		m.health = v.h
		return m, m.healthPoll(time.Second)
	case joinedPanel:
		return m, m.joined(v)
	case inviteEnded:
		m.wireLoad()
		if v.err != nil {
			m.wireError = "Invitation cancelled or failed"
		}
		return m, nil
	case qrTimeout:
		if !time.Time(v).Before(m.qrUntil) {
			m.qrView = ""
		}
		return m, nil
	case tcpReady:
		return m, func() tea.Msg {
			if v.err != nil {
				return tcpDone{v.job, "", v.err}
			}
			result, e := v.job.invoke()
			return tcpDone{v.job, result, e}
		}
	case tcpDone:
		m.tcpFinish(v)
		return m, nil
	case wireReady:
		return m, m.wireStart(v)
	case wireExit:
		if v.job == m.wireJob {
			m.wireJob = nil
			if m.viaID == m.wireID && m.wireID != "" {
				m.wireError = v.msg
			}
			m.viaID = ""
			if m.wireID == m.wireRunning {
				m.wireError = v.msg
			}
			m.wireRunning = ""
		}
		return m, nil
	case toolResult:
		m.working = false
		if m.panel == v.title {
			m.lines = v.lines
		} else {
			m.msg = v.title + " finished"
			m.notice = time.Now().Add(6 * time.Second)
		}
	case tea.WindowSizeMsg:
		m.w = v.Width
		m.h = v.Height
	case proxySaveError:
		m.msg = "Proxy info could not be saved"
		m.notice = time.Now().Add(6 * time.Second)
		m.testing = false
		m.times = v.results
	case measurements:
		before := m.visible()
		if m.times == nil {
			m.times = measurements{}
		}
		for addr, ping := range v {
			m.times[addr] = ping
		}
		m.proxies = loadProxyCache(m.dir)
		if m.ranked && m.pos < len(before) {
			for j, it := range m.visible() {
				if it.name == before[m.pos].name {
					m.pos = j
					break
				}
			}
		}
		m.testing = false
	case identity:
		m.checking = false
		if v.key == m.routeKey() {
			if m.identity.system.IP != "" && v.system.IP != "" && m.identity.system.IP != v.system.IP {
				v.changed = true
			}
			if m.identity.proxy.IP != "" && v.proxy.IP != "" && m.identity.proxy.IP != v.proxy.IP {
				v.changed = true
			}
			if v.changed {
				notify(m.dir, "Public IP changed")
			}
			m.identity = v
		}
	case sample:
		if m.page == accessPage && m.clientsOpen {
			m.refreshClients()
		}
		if !m.at.IsZero() {
			dt := v.at.Sub(m.at).Seconds()
			if dt > 0 {
				push := func(a []float64, n int64) []float64 {
					a = append(a, max(0, float64(n)/dt))
					return a[max(0, len(a)-60):]
				}
				m.totalRX += max(0, v.rx-m.rx)
				m.totalTX += max(0, v.tx-m.tx)
				m.down = push(m.down, v.rx-m.rx)
				m.up = push(m.up, v.tx-m.tx)
			}
		}
		if len(v.items) != len(m.items) {
			m.next = time.Time{}
		}
		if len(v.latest) > 0 && !m.at.IsZero() && (len(m.latest) == 0 || v.latest[0].Seq > m.latest[0].Seq) {
			ev := v.latest[0]
			m.toast = ev.Network + " · " + ev.Kind + " · " + ev.Device
			m.toastUntil = time.Now().Add(5 * time.Second)
			if m.panel == "Notifications" {
				m.lines = alerts(m.dir)
			}
		}
		m.sample = v
		if m.imported != "" {
			key := m.imported
			for _, f := range v.feeds {
				if f.Key == key && len(f.IDs) > 0 {
					key = f.IDs[0]
					break
				}
			}
			for _, it := range v.items {
				if it.name == key {
					m.goPage(it.category())
					m.focus = true
					m.filter = m.imported
					break
				}
			}
			m.imported = ""
		}
		if m.panel == "Traffic Insights" {
			m.lines = appRows("")
			m.toolCursor = max(0, min(m.toolCursor, len(m.lines)-1))
		}
		m.pos = min(m.pos, max(0, len(m.visible())-1))
		var cmd tea.Cmd
		if time.Now().After(m.next) {
			cmd = m.measure()
		}
		return m, tea.Batch(cmd, m.checkIP(false), tea.Tick(time.Second, func(t time.Time) tea.Msg { return frame(t) }))
	case frame:
		return m, read(m.dir, m.page == 4, m.page == routingPage)
	case pulse:
		m.frameNo++
		if !m.NoMotion && (m.busy || m.frameNo < 7) {
			return m, animate()
		}
		return m, nil
	case result:
		m.notice = time.Now().Add(6 * time.Second)
		m.busy = false
		m.msg = string(v)
		if strings.HasPrefix(m.msg, "Imported ") {
			if fields := strings.Fields(m.msg); len(fields) > 1 && validName.MatchString(fields[1]) {
				m.imported = fields[1]
			}
		}
	case tea.MouseMsg:
		if ok, cmd := m.desktopClick(v); ok {
			return m, cmd
		}
		if ok, cmd := m.clickMenu(v); ok {
			return m, cmd
		}
		if m.ops != "" {
			return m, nil
		}
		if m.wireID != "" {
			return m, nil
		}
		if m.panel != "" {
			return m, nil
		}
		if m.Mouse && !m.busy && m.mode == "" && v.Action == tea.MouseActionPress {
			if v.Button == tea.MouseButtonWheelDown || v.Button == tea.MouseButtonWheelUp {
				key := tea.KeyDown
				if v.Button == tea.MouseButtonWheelUp {
					key = tea.KeyUp
				}
				return m.Update(tea.KeyMsg{Type: key})
			}
			w := min(124, m.w-2)
			if v.Button == tea.MouseButtonLeft && m.meshClick(v.X, v.Y, w) {
				return m, nil
			}
			padX := max(1, (m.w-w)/2)
			if m.page == vpnPage && v.Button == tea.MouseButtonLeft && v.Y >= 2 {
				left := padX
				if w >= 66 {
					left += sidebarWidth + 1
				}
				if v.X >= left && v.X < padX+w {
					rh := categoryHeight(min(28, m.h-4))
					if rh == 1 || (v.Y-2)%rh < 2 {
						m.openCategory((v.Y - 2) / rh)
					}
					return m, nil
				}
			}
			if v.Button == tea.MouseButtonLeft && w >= 66 && v.X >= padX && v.X < padX+sidebarWidth {
				offset := 0
				if !m.HideLogo && m.page == 0 && w >= 46 && m.h >= 30 {
					offset = 6
				}
				idx := v.Y - offset - 2
				if min(28, m.h-4-offset) >= 27 {
					if idx%2 != 1 {
						return m, nil
					}
					idx = (idx - 1) / 2
				}
				items := navOrder
				if idx >= 0 && idx < len(items) {
					if items[idx] == sitesPage {
						return m.deskRun(shortcut{key: ":sites"})
					}
					m.goPage(items[idx])
					if m.page == 7 {
						m.reloadMesh()
					}
					m.focus = m.page == vpnPage || m.page == routingPage || m.page == accessPage
				}
			}
		}
	case tea.KeyMsg:
		if m.qrView != "" {
			m.qrView = ""
			return m, nil
		}
		k := v.String()
		if k == "ctrl+c" {
			return m, tea.Quit
		}
		if m.mode == "Source" {
			return m, m.sourceKey(v)
		}
		if m.open {
			return m.sheetKey(k)
		}
		if m.mode == "" && m.panel == "" && !m.busy && m.reveal == 0 {
			if k == "?" || k == "f1" {
				m.open = true
				m.index = 0
				return m, nil
			}
			if k == "pgdown" || k == "pgup" {
				if k == "pgdown" {
					m.scroll = min(100, m.scroll+max(1, m.h-8))
				} else {
					m.scroll = 0
				}
				return m, nil
			}
			m.scroll = 0
			if len(k) == 1 && k != "J" && m.page != 7 && k >= "A" && k <= "Z" {
				k = strings.ToLower(k)
				v.Runes = []rune(k)
			}
		}
		if m.mode == "" && m.page == 7 && m.wireID == "" && m.ops == "" && m.panel == "" && strings.Contains("dvs", strings.ToLower(k)) && len(k) == 1 && !(strings.ToLower(k) == "s" && m.group != "") {
			return m, nil
		}
		if m.ops != "" {
			return m, m.opsKey(v)
		}
		if m.busy {
			return m, nil
		}
		if m.panel != "" {
			return m, m.panelKey(v)
		}
		if m.mode == "" && m.page == sitesPage && (k == "enter" || k == "right") {
			return m.deskRun(shortcut{key: ":sites"})
		}
		if m.page == accessPage && m.servicesOpen && m.mode == "" && !m.webPicking && (k == "tab" || k == "shift+tab") {
			m.servicePanel = servicePanel{}
			m.page = sitesPage
			m.focus = false
		}
		if m.page == accessPage {
			if ok, cmd := m.tcpKey(v); ok {
				return m, cmd
			}
		}
		if m.page == accessPage && m.accessKey(v) {
			return m, nil
		}
		if m.page == routingPage {
			if ok, cmd := m.routingKey(v); ok {
				return m, cmd
			}
		}
		if m.wireID != "" {
			return m, m.wireKey(v)
		}
		if m.page == 7 && m.member != "" && m.mode == "" && len(m.entries) > 0 && strings.EqualFold(k, "t") {
			ent := m.entries[m.cursor]
			m.wireID = ent.ID
			m.wireName = ent.Name
			m.wireIP = ent.IP
			m.wireLoad()
			return m, nil
		}
		if m.page == 7 && m.group == "" {
			if m.mode == "" && strings.EqualFold(k, "y") {
				m.ops = "Relay"
				m.problem = ""
				m.msg = ""
				return m, nil
			}
			if m.mode == "" && strings.EqualFold(k, "u") && len(m.nets) > 0 {
				return m, m.usageStart("week")
			}
			if m.mode == "" && strings.EqualFold(k, "b") && len(m.nets) > 0 {
				m.ops = "History"
				m.epoch++
				m.problem = ""
				m.offset = 0
				m.row = 0
				m.report = mesh.Report{}
				return m, m.dailyPoll(0)
			}
			if m.mode == "" && strings.EqualFold(k, "h") && len(m.nets) > 0 {
				m.ops = "Health"
				m.epoch++
				m.problem = ""
				m.health.At = time.Time{}
				return m, m.healthPoll(0)
			}
			if m.mode == "Joining" {
				return m, nil
			}
			if m.mode == "Invitation" {
				switch k {
				case "esc":
					m.mode = ""
					m.input = ""
				case "enter":
					link := strings.TrimSpace(m.input)
					m.mode = "Joining"
					m.input = ""
					return m, enrollPanel(link)
				case "backspace":
					m.input = ""
				default:
					if v.Type == tea.KeyRunes && len(m.input)+len(string(v.Runes)) <= 512 {
						m.input += string(v.Runes)
					}
				}
				return m, nil
			}
			if m.mode == "" && k == "J" {
				if m.wireJob != nil {
					m.meshError = "Stop the current tunnel before joining"
				} else {
					m.mode = "Invitation"
					m.input = ""
					m.msg = ""
					m.meshError = ""
				}
				return m, nil
			}
		}
		if m.meshKey(v) {
			return m, nil
		}
		if m.mode == "" {
			switch k {
			case "ctrl+p":
				return m, m.tool("Palette")
			case "y":
				return m, m.tool("Traffic Insights")
			case "w":
				return m, m.tool("Speed test · active")
			case "c":
				return m, m.tool("Compare selected")
			case "n":
				if m.page != 6 {
					return m, m.tool("Notifications")
				}
			case "x":
				if profilePage(m.page) {
					a := m.visible()
					if m.pos < len(a) {
						id := a[m.pos].name
						for j, t := range m.selected {
							if t == id {
								m.selected = append(m.selected[:j], m.selected[j+1:]...)
								return m, nil
							}
						}
						if len(m.selected) < 5 {
							m.selected = append(m.selected, id)
						}
					}
					return m, nil
				}
			}
		}
		m.msg = ""
		m.notice = time.Time{}
		if m.mode != "" {
			switch k {
			case "ctrl+u":
				m.input = ""
			case "esc":
				m.mode = ""
			case "backspace":
				r := []rune(m.input)
				if len(r) > 0 {
					m.input = string(r[:len(r)-1])
				}
			case "enter":
				switch m.mode {
				case "Rename", "Hours", "Delete":
					mode := m.mode
					m.mode = ""
					val := strings.TrimSpace(m.input)
					m.input = ""
					if mode == "Delete" {
						if val != m.pending {
							m.msg = "Cancelled"
							return m, nil
						}
						return m, m.action("sub", "delete", m.pending)
					}
					if mode == "Hours" {
						return m, m.action("sub", "interval", m.pending, val)
					}
					return m, m.action("sub", "rename", m.pending, val)
				case "Search":
					m.filter = m.input
					m.pos = 0
				case "Profile name":
					if !validName.MatchString(m.input) {
						m.msg = "Use letters, numbers, - or _"
						return m, nil
					}
					m.name = m.input
					m.input = ""
					return m, m.beginSource()

				}
				m.mode = ""
			default:
				if v.Type == tea.KeyRunes || v.Type == tea.KeySpace {
					m.input += clean(string(v.Runes))
				}
			}
			return m, nil
		}
		a := m.visible()
		if m.page == 6 {
			if k == "u" && len(m.feeds) == 0 {
				m.msg = "A to import"
				return m, nil
			}
			if len(m.feeds) > 0 {
				m.subpos = min(m.subpos, len(m.feeds)-1)
				f := m.feeds[m.subpos]
				m.pending = f.Key
				switch k {
				case "down", "j":
					m.subpos = (m.subpos + 1) % len(m.feeds)
					return m, nil
				case "up", "k":
					m.subpos = (m.subpos + len(m.feeds) - 1) % len(m.feeds)
					return m, nil
				case "u":
					return m, m.action("sub", "update", f.Key)
				case "e":
					m.name = f.Key
					return m, m.beginSource()
				case "n", "i", "x":
					m.mode = map[string]string{"n": "Rename", "i": "Hours", "x": "Delete"}[k]
					m.input = ""
					return m, nil
				case "enter":
					target := v2rayPage
					if len(f.IDs) > 0 {
						for _, it := range m.items {
							if it.name == f.IDs[0] {
								target = it.category()
								break
							}
						}
					}
					m.goPage(target)
					m.filter = f.Key + "-"
					m.starred = false
					m.focus = true
					m.pos = 0
					return m, nil
				}
			}
		}
		if m.page == 5 {
			switch strings.ToLower(k) {
			case "g":
				m.HideLogo = !m.HideLogo
				m.savePrefs()
				return m, nil
			case "b":
				m.NoMotion = !m.NoMotion
				m.savePrefs()
				return m, nil
			case "m":
				m.MouseConfigured = true
				m.Mouse = !m.Mouse
				m.savePrefs()
				if m.Mouse {
					return m, tea.EnableMouseCellMotion
				}
				return m, tea.DisableMouse
			}
		}
		switch k {
		case "f":
			if profilePage(m.page) && m.pos < len(a) {
				id := a[m.pos].name
				m.Stars[id] = !m.Stars[id]
				m.savePrefs()
				m.pos = min(m.pos, max(0, len(m.visible())-1))
			}
		case "*":
			if !profilePage(m.page) {
				m.openCategory(m.categoryIndex())
			}
			m.focus = true
			m.starred = !m.starred
			m.pos = 0
		case "p":
			m.page = 6
			m.focus = false

		case "q":
			return m, tea.Quit
		case "tab", "down", "j", "up", "k", "shift+tab":
			step := 1
			if k == "up" || k == "k" || k == "shift+tab" {
				step = -1
			}
			if m.page == vpnPage && m.focus && k != "tab" && k != "shift+tab" {
				ids := m.categories()
				m.categoryPage = ids[(m.categoryIndex()+step+len(ids))%len(ids)]
			} else if m.focus && k != "tab" && k != "shift+tab" {
				m.pos = max(0, min(len(a)-1, m.pos+step))
			} else {
				m.focus = false
				m.goPage(navOrder[(navIndex(m.page)+step+len(navOrder))%len(navOrder)])
				if m.page == 7 {
					m.reloadMesh()
				}
			}
		case "left", "esc":
			m.details = false
			if profilePage(m.page) {
				m.goPage(vpnPage)
				m.focus = true
			} else if m.page == vpnPage {
				m.page = 0
				m.focus = false
			} else if m.focus {
				m.focus = false
			} else {
				m.page = 0
			}
			m.filter = ""
			m.pos = 0
		case "i":
			m.page = 0
			m.details = !m.details
			m.focus = false
			return m, m.checkIP(false)
		case "z":
			m.showIP = !m.showIP
		case "u":
			return m, m.checkIP(true)
		case "r":
			m.ranked = !m.ranked
			m.pos = 0

		case "t":
			return m, m.measureProfiles(true)
		case "l":
			m.page = 4
			m.focus = false
		case "right", "enter", " ":
			switch m.page {
			case 0:
				m.goPage(vpnPage)
				m.focus = true
			case vpnPage:
				if !m.focus {
					m.focus = true
				} else {
					m.openCategory(m.categoryIndex())
				}
			case v2rayPage, proxyPage, otherPage:
				if !m.focus || k == "right" {
					m.focus = true
					break
				}
				if m.pos < len(a) {
					n := a[m.pos].name
					if n == m.active {
						return m, m.action("disconnect")
					}
					return m, m.action("connect", n)
				}
			case 2:
				m.mode = "Profile name"
				m.input = ""
			case 5:
				m.Theme = (m.Theme + 1) % len(themes)
				m.savePrefs()
			}
		case "/":
			m.focus = true
			m.mode = "Search"
			if !profilePage(m.page) {
				m.openCategory(m.categoryIndex())
			}
			m.input = m.filter
		case "a":
			m.page = 2
			m.focus = false
			m.mode = "Profile name"
			m.input = ""
		case "v":
			if m.tun {
				return m, m.action("tun", "off")
			}
			return m, m.action("tun", "on")
		case "s":
			if m.smart {
				return m, m.action("manual")
			}
			return m, m.action("smart")
		case "h":
			id := m.active
			if profilePage(m.page) && m.pos < len(a) {
				id = a[m.pos].name
			}
			if validName.MatchString(id) {
				return m, m.action("test", id)
			}
			m.msg = "Pick a server first"
		case "d":
			if m.state == "active" || m.smart {
				return m, m.action("disconnect")
			}
		case "?":
			m.msg = "A import   / search   L logs   D stop   Esc back   Q quit"
		}
	}
	return m, nil
}

func fit(s string, w int) string {
	s = ansi.Truncate(s, w, "…")
	return s + strings.Repeat(" ", max(0, w-l.Width(s)))
}
func chart(a []float64, w int) string {
	if len(a) == 0 {
		return "sampling…"
	}
	a = a[max(0, len(a)-w):]
	peak := 1.
	for _, x := range a {
		peak = max(peak, x)
	}
	s := ""
	for _, x := range a {
		s += string([]rune("·▁▂▃▄▅▆▇█")[int(x/peak*8)])
	}
	x := a[len(a)-1]
	unit := "B/s"
	for _, u := range []string{"KiB/s", "MiB/s", "GiB/s"} {
		if x < 1024 {
			break
		}
		x /= 1024
		unit = u
	}
	return fmt.Sprintf("%7.1f %-5s  %s%s", x, unit, strings.Repeat(" ", w-l.Width(s)), s)
}
func volume(x int64) string {
	f := float64(x)
	u := "B"
	for _, v := range []string{"KiB", "MiB", "GiB", "TiB"} {
		if f < 1024 {
			break
		}
		f /= 1024
		u = v
	}
	return fmt.Sprintf("%.1f %s", f, u)
}
func (m model) View() string {
	if m.qrView != "" && time.Now().Before(m.qrUntil) {
		return m.qrView
	}
	return m.render(nil)
}

const sidebarWidth = 24

func (m model) render(visible *[][2]string) string {
	if m.ops == "Relay" && m.reveal > 0 && m.tickets[1] != "" && m.w >= 34 && m.h >= 15 {
		u := m.ui()
		lines := []string{u.accent(fmt.Sprintf("Linka · Private ticket %d", m.reveal)), "Copy only the lines below", ""}
		for t := m.tickets[m.reveal-1]; len(t) > 0; {
			n := min(len(t), m.w-2)
			lines = append(lines, t[:n])
			t = t[n:]
		}
		return strings.Join(append(lines, "", u.muted("1 / 2 Hide or switch · Esc Back")), "\n")
	}
	u := m.ui()
	if m.w < 34 || m.h < 15 {
		return " " + u.accent("◈ LINKA") + " " + u.muted("· resize to 34×15 · Q quit")
	}
	if m.open {
		return m.sheetView()
	}
	if m.panel != "" {
		return m.panelView()
	}
	pages := []string{"Dashboard", "VPN", "Import", "Statistics", "Logs", "Settings", "Subscriptions", "Mesh", "VPN › Proxies", "VPN › V2Ray", "VPN › Other", "Routing", "Access Server", "Private Services"}
	navIcons := []string{"◈", "◇", "+", "◔", "≡", "⚙", "↻", "◎", "⇄", "", "", "⇆", "◆", "◫"}
	w := min(124, m.w-2)
	var logo []string
	if !m.HideLogo && m.page == 0 && w >= 46 && m.h >= 30 {
		logo = []string{
			"██╗     ██╗███╗   ██╗██╗  ██╗ █████╗",
			"██║     ██║████╗  ██║██║ ██╔╝██╔══██╗",
			"██║     ██║██╔██╗ ██║█████╔╝ ███████║",
			"██║     ██║██║╚██╗██║██╔═██╗ ██╔══██║",
			"███████╗██║██║ ╚████║██║  ██╗██║  ██║",
			"╚══════╝╚═╝╚═╝  ╚═══╝╚═╝  ╚═╝╚═╝  ╚═╝",
		}
	}
	h := min(28, m.h-4-len(logo))
	if h < 12 {
		logo = nil
		h = max(6, min(28, m.h-4))
	}
	side := 0
	sideW := sidebarWidth
	if w >= 66 {
		side = sideW + 1
	}
	inner := w - side - 4

	// Navigation sidebar
	nav := make([]string, max(0, h-2))
	sideInner := sideW - 4
	counts := map[int]int{}
	for _, it := range m.items {
		counts[it.category()]++
	}
	items := navOrder
	activePage := navOrder[navIndex(m.page)]
	if m.page == accessPage && m.servicesOpen {
		activePage = sitesPage
	}
	for n, j := range items {
		idx := n
		if h >= 27 {
			idx = n*2 + 1
		}
		if idx >= len(nav) {
			continue
		}
		name := pages[j]
		label := navIcons[j] + " " + name
		if j == vpnPage && sideInner >= 15 {
			cnt := fmt.Sprint(len(m.items))
			if activePage == j {
				nav[idx] = u.selectRow(u.pair("▌ "+label, cnt, sideInner), sideInner)
			} else {
				nav[idx] = u.pair("  "+u.muted(navIcons[j])+" "+u.subtle(name), u.muted(cnt), sideInner)
			}
			continue
		}
		if activePage == j {
			nav[idx] = u.selectRow("▌ "+label, sideInner)
		} else {
			nav[idx] = "  " + u.muted(navIcons[j]) + " " + u.subtle(name)
		}
	}
	if len(nav) > len(items) {
		nav[len(nav)-1] = u.pair(u.muted("  v"+version), u.muted("core"), sideInner)
		if len(nav) > 2 && h >= 20 {
			nav[len(nav)-2] = u.divider(sideInner)
		}
		if len(nav) > 4 && h >= 24 {
			st := u.danger("○ Offline")
			if m.state == "active" {
				st = u.success("● Online")
			}
			tunBadge := u.muted("Local")
			if m.tun {
				tunBadge = u.info("TUN")
			}
			nav[len(nav)-3] = u.pair("  "+st, tunBadge, sideInner)
		}
	}
	left := u.card("Navigation", "", nav, h, sideW, !m.focus && m.page != 6)

	var right []string
	var hintPairs [][2]string
	if w < 56 {
		hintPairs = [][2]string{{"↑↓", "Menu"}, {"↵", "Open"}, {"?", "Help"}, {"Q", "Quit"}}
	} else {
		hintPairs = [][2]string{{"↑↓", "Navigate"}, {"Enter", "Select"}, {"Ctrl+P", "Palette"}, {"D", "Stop"}, {"Q", "Quit"}}
	}

	activeLatency := "—"
	for _, i := range m.items {
		if i.name == m.active {
			activeLatency = m.ping(i)
			break
		}
	}

	switch m.page {
	case 0, 3:
		n := h
		mainW := w - side
		if m.page == 0 {
			activeTitle := m.active
			latency := activeLatency
			kind := "—"
			for _, i := range m.items {
				if i.name == m.active {
					kind = i.kind
					activeTitle = m.title(i.title)
				}
			}
			top := min(8, max(6, h-5))
			if h >= 16 && h < 19 {
				top = 6
			}
			modeText := u.subtle("Manual")
			if m.smart {
				modeText = u.warning("Smart")
			}
			if m.tun {
				modeText += " " + u.muted("·") + " " + u.info("TUN")
			} else {
				modeText += " " + u.muted("·") + " " + u.subtle("Local")
			}
			last := m.hist.last(m.active)
			quality, health := u.muted("—"), u.muted("Not tested")
			if !last.At.IsZero() {
				qBar := u.bar(float64(last.Score)/100.0, 6, u.p.Success)
				if last.Score < 50 {
					qBar = u.bar(float64(last.Score)/100.0, 6, u.p.Danger)
				} else if last.Score < 80 {
					qBar = u.bar(float64(last.Score)/100.0, 6, u.p.Warning)
				}
				quality = qBar + " " + u.scoreBadge(last.Score) + u.muted("%")
				if last.MS == 0 {
					health = u.danger("✗ Failed")
				} else {
					health = u.success(fmt.Sprintf("%d ms", last.MS))
				}
				health += u.muted(" · " + last.At.Local().Format("15:04"))
			}
			dot := u.danger("○ ")
			if m.state == "active" {
				dot = u.success("● ")
			}
			engVer := strings.TrimPrefix(m.engine, "sing-box version ")
			var rows []string
			if inner >= 56 && top >= 7 {
				// 2-column executive cockpit inside Connection card
				colW := (inner - 3) / 2
				colR := inner - 3 - colW
				sep := " " + u.muted("│") + " "
				uptime := u.muted("—")
				if m.since != "—" && m.since != "" {
					uptime = u.muted("up ") + u.info(m.since)
				}
				protoVal := u.tag(kind, u.p.Info)
				if kind == "—" {
					protoVal = u.muted("—")
				}
				pingVal := u.signalBars(latency) + " " + m.colored(latency)
				rows = []string{
					u.pair(dot+u.accent(activeTitle), uptime, inner),
					u.divider(inner),
					u.kv("Protocol", protoVal, colW) + sep + u.kv("TCP ping", pingVal, colR),
					u.kv("Route", modeText, colW) + sep + u.kv("HTTPS", health, colR),
					u.kv("Quality", quality, colW) + sep + u.kv("Profiles", u.bold(fmt.Sprint(len(m.items)))+u.muted(" · "+engVer), colR),
				}
			} else {
				rows = []string{
					u.pair(dot+u.accent(activeTitle), u.info(m.since), inner),
					u.kv("Mode", u.bold(kind)+"  "+u.muted("·")+"  "+modeText, inner),
					u.kv("HTTPS", health, inner),
					u.kv("Quality", quality, inner),
					u.kv("TCP ping", m.colored(latency), inner),
					u.kv("Profiles", u.text(fmt.Sprint(len(m.items)))+u.muted("  ·  "+engVer), inner),
				}
			}
			checksMeta := fmt.Sprintf("%d checks", len(m.hist[m.active]))
			if len(m.hist[m.active]) == 1 {
				checksMeta = "1 check"
			}
			right = u.card("Connection", checksMeta, rows, top, mainW, false)
			n -= top
		}

		// Compute group summary data for Dashboard
		groupPrefix := m.active
		if idx := strings.LastIndex(groupPrefix, "-"); idx > 0 && len(groupPrefix)-idx == 4 {
			if _, e := strconv.Atoi(groupPrefix[idx+1:]); e == nil {
				groupPrefix = groupPrefix[:idx]
			}
		} else {
			groupPrefix = ""
		}
		gCount, gTested, gPassed := 0, 0, 0
		for _, i := range m.items {
			if groupPrefix != "" && !strings.HasPrefix(i.name, groupPrefix+"-") {
				continue
			}
			gCount++
			v := m.hist.last(i.name)
			if !v.At.IsZero() {
				gTested++
				if v.MS > 0 {
					gPassed++
				}
			}
		}
		if groupPrefix == "" {
			groupPrefix = "All profiles"
		}

		bentoSplit := m.page == 0 && !m.details && mainW >= 68 && n >= 11
		if m.page == 0 {
			hintPairs = [][2]string{{"I", "IP"}, {"Z", "Mask"}, {"U", "Refresh"}, {"V", "TUN"}, {"S", "Smart"}, {"H", "Test"}, {"Ctrl+P", "Cmd"}, {"Q", "Quit"}}
			if m.details {
				right = nil
				n = h
			}
			if bentoSplit {
				// Side-by-side Bento row: Network Identity (left) + Profile Group & Health (right)
				midH := min(7, n-4)
				leftW := (mainW - 1) / 2
				rightW := mainW - 1 - leftW
				idCard := u.card("Network identity", map[bool]string{true: "visible", false: "masked"}[m.showIP], m.ipRows(leftW-4), midH, leftW, false)

				rIn := rightW - 4
				passRatio := 0.0
				if gTested > 0 {
					passRatio = float64(gPassed) / float64(gTested)
				}
				barCol := u.p.Success
				if gTested > 0 && passRatio < 0.5 {
					barCol = u.p.Danger
				} else if gTested > 0 && passRatio < 0.8 {
					barCol = u.p.Warning
				}
				smartSt := u.muted("○ Manual")
				if m.smart {
					smartSt = u.warning("● Auto-switch")
				}
				tunSt := u.muted("○ Local proxy")
				if m.tun {
					tunSt = u.info("● System TUN")
				}
				grpBody := []string{
					u.kv("Group", u.accent(groupPrefix), rIn),
					u.kv("Profiles", u.bold(fmt.Sprintf("%d", gCount))+u.muted(" profiles"), rIn),
					u.kv("HTTPS pass", u.text(fmt.Sprintf("%d/%d", gPassed, gTested))+" "+u.bar(passRatio, max(4, min(8, rIn-18)), barCol), rIn),
					u.kv("Monitor", smartSt, rIn),
					u.kv("Tunnel", tunSt, rIn),
				}
				grpCard := u.card("Group & Health", fmt.Sprintf("%d srv", gCount), grpBody, midH, rightW, false)
				right = append(right, hjoin(idCard, grpCard)...)
				n -= midH
			} else if m.details || n >= 10 {
				size := min(7, n-4)
				if m.details {
					size = n
				}
				meta := "masked"
				if m.showIP {
					meta = "visible"
				}
				right = append(right, u.card("Network identity", meta, m.ipRows(inner), size, mainW, m.details)...)
				n -= size
			}
		}
		if n == 0 {
			break
		}
		var group []string
		if m.page == 0 && !bentoSplit && n >= 9 {
			group = u.card("Profile group", fmt.Sprintf("%d profiles", gCount), []string{
				u.kv("Group", u.bold(groupPrefix), inner),
				u.kv("HTTPS tests", u.text(fmt.Sprintf("%d/%d passed", gPassed, gTested)), inner),
			}, 4, mainW, false)
			n -= 4
		}
		sparkW := max(6, inner-17)
		rows := []string{
			u.info("↓ ") + u.sparkline(m.down, sparkW, u.p.Info),
			u.secondary("↑ ") + u.sparkline(m.up, sparkW, u.p.Secondary),
		}
		if n >= 6 {
			rows = append(rows, u.divider(inner), u.pair(u.info("↓ Total  ")+u.bold(volume(m.totalRX)), u.secondary("↑ Total  ")+u.bold(volume(m.totalTX)), inner))
		} else if n >= 5 {
			rows = append(rows, u.pair(u.info("↓ ")+u.bold(volume(m.totalRX)), u.secondary("↑ ")+u.bold(volume(m.totalTX)), inner))
		}
		if n >= 8 && m.page != 3 {
			rows = append(rows, u.muted("Live proxy counters · 1s sampling window"))
		}
		trafficMeta := "offline"
		if m.metrics.live() {
			trafficMeta = "● live"
		} else {
			rows = []string{u.muted("○ Waiting for live proxy counters…")}
		}
		if m.page == 3 {
			for _, s := range m.metrics.summary() {
				rows = append(rows, u.subtle(s))
			}
			rows = append(rows, "", u.accent("Last 7 days · proxy traffic"))
			var peak int64 = 1
			var values [7]int64
			for j := range values {
				day := time.Now().AddDate(0, 0, -j).Format("2006-01-02")
				v := m.metrics.Days[day]
				values[j] = v.Down + v.Up
				peak = max(peak, values[j])
			}
			barW := max(8, inner-21)
			for j, v := range values {
				ratio := float64(v) / float64(peak)
				dayLbl := u.muted(time.Now().AddDate(0, 0, -j).Format("Mon 02"))
				rows = append(rows, u.pair(dayLbl+"  "+u.bar(ratio, barW, u.p.Accent), u.text(volume(v)), inner))
			}
			rows = append(rows, "", u.accent("Recent HTTPS · "+m.active))
			a := m.hist[m.active]
			if len(a) == 0 {
				rows = append(rows, u.muted("No checks recorded yet"))
			}
			for j := len(a) - 1; j >= 0; j-- {
				v := a[j]
				msStr := u.danger("fail")
				if v.MS > 0 {
					msStr = m.colored(fmt.Sprintf("%d ms", v.MS))
				}
				rows = append(rows, u.pair(u.muted(v.At.Local().Format("15:04:05"))+"   "+msStr, u.scoreBadge(v.Score)+u.muted("/100"), inner))
			}
			hintPairs = [][2]string{{"↑↓", "Navigate"}, {"Y", "Apps"}, {"Ctrl+P", "Palette"}, {"Q", "Quit"}}
		}
		if n > 0 {
			right = append(right, u.card("Linka traffic", trafficMeta, rows, n, mainW, m.page == 3)...)
		}
		right = append(right, group...)

	case vpnPage:
		ids := m.categories()
		var rows []string
		for j, id := range ids {
			label := []string{"V2Ray", "Proxies", "Other"}[j]
			detail := []string{"VLESS · VMess · Trojan · Shadowsocks", "HTTP · HTTPS · SOCKS", "Direct · other protocols"}[j]
			count := fmt.Sprint(counts[id]) + "  ›"
			row := u.pair("  "+u.bold(label), u.info(count), inner)
			if m.focus && j == m.categoryIndex() {
				row = u.selectRow(u.pair("▌ "+label, count, inner), inner)
			}
			rows = append(rows, row)
			if categoryHeight(h) == 3 {
				rows = append(rows, u.muted("  "+detail), "")
			}
		}
		right = u.card("VPN", fmt.Sprintf("%d profiles", len(m.items)), rows, h, w-side, m.focus)
		hintPairs = [][2]string{{"↑↓", "Category"}, {"Enter", "Open"}, {"A", "Import"}, {"Tab", "Next page"}, {"Esc", "Back"}}
		if !m.focus {
			hintPairs = [][2]string{{"Enter", "Choose category"}, {"↑↓", "Navigate"}, {"A", "Import"}}
		}
	case v2rayPage, proxyPage, otherPage:
		a := m.visible()
		heading := "Profile"
		cardMeta := fmt.Sprintf("%d", len(a))
		if len(a) > 0 {
			cardMeta = fmt.Sprintf("%d/%d", m.pos+1, len(a))
		}
		if m.starred {
			cardMeta = "★ " + cardMeta
		}
		if m.ranked {
			cardMeta = "sorted · " + cardMeta
		}

		var rows []string
		headerLines := 0
		// Filter & status toolbar strip when height allows
		if h >= 12 {
			var pills []string
			if m.starred {
				pills = append(pills, u.tag("★ STARS", u.p.Warning))
			} else {
				pills = append(pills, u.tag(fmt.Sprintf("ALL %d", counts[m.page]), u.p.Accent))
			}
			if m.ranked {
				pills = append(pills, u.tag("PING ↑", u.p.Info))
			}
			if m.filter != "" {
				pills = append(pills, u.tag("/ "+m.filter, u.p.Secondary))
			}
			if len(m.selected) > 0 {
				pills = append(pills, u.tag(fmt.Sprintf("◆ %d marked", len(m.selected)), u.p.Secondary))
			}
			rightInfo := u.muted("TCP latency")
			if m.testing {
				rightInfo = u.info("↻ probing…")
			}
			rows = append(rows, u.pair(strings.Join(pills, " "), rightInfo, inner))
			headerLines++
		}

		showScroll := len(a) > max(1, h-4-headerLines)
		rowW := inner
		if showScroll {
			rowW = inner - 2
		}
		showSig := rowW >= 60
		suffix := fmt.Sprintf("%-7s %9s", "Type", "TCP ping")
		if showSig {
			suffix = fmt.Sprintf("%-7s %4s %9s", "Type", "Sig", "TCP ping")
		}
		if rowW >= 45 {
			suffix += fmt.Sprintf(" %7s", "Score")
		}
		hdrRow := u.pair(u.muted(heading), u.muted(suffix), rowW)
		if showScroll {
			hdrRow += "  "
		}
		rows = append(rows, hdrRow)
		headerLines++
		if h >= 8 {
			rows = append(rows, u.divider(inner))
			headerLines++
		}
		if m.focus {
			hintPairs = [][2]string{{"Enter", "Toggle"}, {"/", "Search"}, {"R", "Sort"}, {"F", "Star"}, {"T", "Ping"}, {"H", "Test"}, {"X", "Mark"}, {"C", "Compare"}}
		} else {
			hintPairs = [][2]string{{"Enter", "Focus"}, {"/", "Search"}, {"R", "Sort"}, {"*", "Stars"}, {"T", "Ping"}, {"Q", "Quit"}}
		}
		vis := max(1, h-2-headerLines)
		start := max(0, m.pos-vis+1)
		for j := start; j < len(a) && len(rows) < h-2; j++ {
			i := a[j]
			rowIdx := j - start
			isSelected := m.focus && j == m.pos
			isMarked := false
			for _, id := range m.selected {
				if id == i.name {
					isMarked = true
					break
				}
			}
			mark := u.muted("○ ")
			if m.Stars[i.name] {
				mark = u.warning("★ ")
			}
			if i.name == m.active {
				mark = u.success("● ")
			}
			if isMarked {
				mark = u.secondary("◆ ")
			}

			pingText := m.ping(i)
			kindStr := fmt.Sprintf("%-7s", ansi.Truncate(i.kind, 7, "…"))
			pingPad := strings.Repeat(" ", max(0, 9-l.Width(pingText)))
			sb := ""
			if showScroll {
				sb = " " + u.scrollChar(rowIdx, vis, start, len(a))
			}

			if isSelected {
				prefix := "▸ "
				if isMarked {
					prefix = "◆ "
				} else if i.name == m.active {
					prefix = "● "
				}
				var detail string
				if showSig {
					rawSig := "····"
					if pingText != "—" && pingText != "…" {
						n := latencyValue(pingText)
						switch {
						case n < 100:
							rawSig = "▂▄▆█"
						case n < 150:
							rawSig = "▂▄▆·"
						case n < 220:
							rawSig = "▂▄··"
						case n < 1<<29:
							rawSig = "▂···"
						}
					}
					detail = kindStr + " " + rawSig + " " + pingPad + pingText
				} else {
					detail = kindStr + " " + pingPad + pingText
				}
				if rowW >= 45 {
					score := "—"
					if c := m.hist.last(i.name); !c.At.IsZero() {
						score = fmt.Sprint(c.Score)
					}
					detail += fmt.Sprintf(" %7s", score)
				}
				rows = append(rows, u.selectRow(u.pair(prefix+m.title(i.title), detail, rowW), rowW)+sb)
				continue
			}

			var detail string
			if showSig {
				detail = u.muted(kindStr) + " " + u.signalBars(pingText) + " " + pingPad + m.colored(pingText)
			} else {
				detail = u.muted(kindStr) + " " + pingPad + m.colored(pingText)
			}
			if rowW >= 45 {
				scoreStr := u.muted("—")
				scoreW := 1
				if c := m.hist.last(i.name); !c.At.IsZero() {
					scoreStr = u.scoreBadge(c.Score)
					scoreW = len(fmt.Sprint(c.Score))
				}
				detail += " " + strings.Repeat(" ", max(0, 7-scoreW)) + scoreStr
			}
			nameStr := u.text(m.title(i.title))
			if i.name == m.active {
				nameStr = u.bold(m.title(i.title))
			}
			rows = append(rows, u.pair(mark+nameStr, detail, rowW)+sb)
		}
		if len(a) == 0 {
			rows = append(rows, "", u.muted("  No profiles found · use Import"))
		}
		right = u.card(pages[m.page], cardMeta, rows, h, w-side, m.focus)

	case 2:
		step1 := u.pill("1", u.p.Accent) + "  " + u.bold("Name or group prefix")
		step2 := u.pill("2", u.p.Secondary) + "  " + u.bold("Paste link, subscription URL, or file path")
		protos := u.pill("VLESS", u.p.Info) + " " + u.pill("VMess", u.p.Secondary) + " " + u.pill("Trojan", u.p.Success) + " " + u.pill("SS", u.p.Warning)
		rows := []string{
			"",
			u.accent("Add a VPN, proxy or subscription"),
			u.muted("Choose Import profile to start."),
			"",
			step1,
			step2,
			"",
			u.divider(inner),
			"",
			u.kv("Protocols", protos, inner),
			u.kv("Proxies", u.info("HTTP / SOCKS5 · host:port:user:pass"), inner),
			u.kv("Webshare", u.muted("Paste URL for HTTP or prefix with socks5+"), inner),
			u.kv("Local proxy", u.info("127.0.0.1:17890")+" "+u.muted("(HTTP / SOCKS)"), inner),
		}
		right = u.card("Import", "wizard", rows, h, w-side, true)
		hintPairs = [][2]string{{"Enter", "Start Import"}, {"A", "Quick Add"}, {"Esc", "Back"}, {"Q", "Quit"}}

	case 4:
		raw := strings.Split(m.logs, "\n")
		var logs []string
		for _, r := range raw {
			if strings.TrimSpace(r) != "" {
				logs = append(logs, u.logLine(r))
			}
		}
		if len(logs) == 0 {
			logs = []string{u.muted("No recent service logs")}
		}
		right = u.card("Service logs", "linka.service", logs[max(0, len(logs)-h+2):], h, w-side, true)
		hintPairs = [][2]string{{"↑↓", "Navigate"}, {"D", "Stop"}, {"Esc", "Dashboard"}, {"Q", "Quit"}}

	case 5:
		// Build live theme gallery strip
		var chips1, chips2 []string
		for idx, tName := range themes {
			short := strings.Split(tName, " ")[0]
			var chip string
			if idx == m.Theme {
				chip = u.tag("● "+short, u.p.Accent)
			} else {
				chip = u.muted("  " + short + " ")
			}
			if idx < 4 {
				chips1 = append(chips1, chip)
			} else {
				chips2 = append(chips2, chip)
			}
		}
		rows := []string{
			u.kv("Active Theme  (Enter)", u.accent(themes[m.Theme]), inner),
			strings.Join(chips1, " "),
			strings.Join(chips2, " "),
			u.kv("Palette Swatches", u.swatches(), inner),
			u.divider(inner),
			u.kv("ASCII Logo  (G)", u.togglePill(!m.HideLogo), inner),
			u.kv("Animations  (B)", u.togglePill(!m.NoMotion), inner),
			u.kv("Mouse support  (M)", u.togglePill(m.Mouse), inner),
			u.divider(inner),
			u.kv("System TUN  (V)", u.togglePill(m.tun), inner),
			u.kv("Flag renderer", u.info(m.flags), inner),
			"",
			u.muted("Changes are saved automatically to appearance.json"),
		}
		if m.Mouse {
			rows = m.settingsRows(inner)
		}
		right = u.card("Appearance & Settings", themes[m.Theme], rows, h, w-side, true)
		hintPairs = [][2]string{{"Enter", "Next Theme"}, {"G", "Logo"}, {"B", "Motion"}, {"M", "Mouse"}, {"V", "TUN"}, {"Q", "Quit"}}

	case sitesPage:
		right = u.card("Private Services", "HTTP", []string{u.bold("Publish an internal website"), "", u.info("Enter  ·  Choose an access server"), u.muted("Manage websites, private IPs and access grants."), "", u.text("↑ / ↓   Browse sections")}, h, w-side, true)
		hintPairs = [][2]string{{"Enter", "Choose server"}, {"↑↓", "Navigate"}, {"Esc", "Back"}}
	case accessPage:
		right = m.accessCard(h, w-side)
		hintPairs = m.accessHints()
	case routingPage:
		right = m.routingCard(h, w-side)
		hintPairs = [][2]string{{"A", "Add"}, {"B", "All"}, {"E", "IP"}, {"S", "On/Off"}, {"U", "User"}, {"P", "App"}, {"L", "Launch"}, {"G", "Mesh"}, {"H", "Exit IP"}, {"X", "Remove"}}
		if m.choose {
			hintPairs = [][2]string{{"↑↓", "Select"}, {"Enter", "Assign IP"}, {"Esc", "Back"}}
		}
	case 7:
		right = m.meshCard(h, w-side)
		hintPairs = [][2]string{{"A", "New"}, {"E", "Edit"}, {"X", "Delete"}, {"R", "Reload"}, {"Tab", "Next"}}
		if m.group != "" {
			hintPairs = [][2]string{{"A", "Add"}, {"E", "Rename"}, {"S", "Toggle"}, {"X", "Delete"}, {"Esc", "Back"}}
		} else {
			hintPairs = append([][2]string{{"Enter", "Members"}}, hintPairs...)
		}
		if m.member != "" {
			hintPairs = append([][2]string{{"T", "Tunnel"}}, hintPairs...)
		}
		if m.wireID != "" {
			right = m.wireCard(h, w-side)
			hintPairs = [][2]string{{"R", "Refresh"}, {"Esc", "Back"}, {"Q", "Quit"}}
		}
		if m.ops != "" {
			right = m.opsCard(h, w-side)
			hintPairs = [][2]string{{"Esc", "Back"}, {"Q", "Quit"}}
			if m.ops == "Health" {
				hintPairs = append(hintPairs, [2]string{"R", "Refresh"})
			}
		}
	case 6:
		meta := "0 groups"
		rows := []string{"", u.muted("No subscriptions yet"), "", u.keycap("A", "Add a subscription")}
		if len(m.feeds) > 0 {
			idx := min(m.subpos, len(m.feeds)-1)
			f := m.feeds[idx]
			meta = fmt.Sprintf("%d / %d", idx+1, len(m.feeds))
			interval := u.muted("Off")
			if f.Every > 0 {
				interval = u.info(fmt.Sprintf("Every %dh", f.Every))
			}
			rows = []string{
				u.pair(u.accent(f.Name), u.muted(f.Key), inner),
				u.divider(inner),
				u.kv("Profiles", u.bold(fmt.Sprint(len(f.IDs))), inner),
			}
			if f.Updated.IsZero() {
				rows = append(rows, "", u.warning("▲ Legacy group · press E to link URL"))
			} else {
				delta := u.success(fmt.Sprintf("+%d", f.Added)) + "  " + u.danger(fmt.Sprintf("-%d", f.Removed)) + "  " + u.muted(fmt.Sprintf("skip %d", f.Skipped))
				rows = append(rows,
					u.kv("Auto refresh", interval, inner),
					u.kv("Remaining", u.text(f.quota()), inner),
					u.kv("Expires", u.text(f.expiry()), inner),
					u.kv("Last sync", u.subtle(f.Updated.Local().Format("Jan 02 15:04")), inner),
					u.kv("Last diff", delta, inner),
				)
				if f.Total > 0 {
					ratio := min(1.0, float64(f.Used)/float64(f.Total))
					barColor := u.p.Success
					if ratio >= 0.9 {
						barColor = u.p.Danger
					} else if ratio >= 0.7 {
						barColor = u.p.Warning
					}
					pct := fmt.Sprintf(" %3.0f%%", ratio*100)
					rows = append(rows, "", u.bar(ratio, max(6, inner-len(pct)), barColor)+u.muted(pct))
				}
			}
			rows = append(rows, "",
				u.keys(inner, [2]string{"↑↓", "Groups"}, [2]string{"Enter", "Profiles"}, [2]string{"U", "Update"}),
				u.keys(inner, [2]string{"I", "Hours"}, [2]string{"E", "URL"}, [2]string{"N", "Rename"}, [2]string{"X", "Delete"}),
			)
		}
		right = u.card("Subscriptions", meta, rows, h, w-side, true)
		hintPairs = [][2]string{{"↑↓", "Groups"}, {"U", "Update"}, {"E", "URL"}, {"I", "Hours"}, {"A", "Add"}, {"Tab", "Exit"}}
	}

	var out []string
	if len(logo) > 0 {
		for j, line := range logo {
			if !m.NoMotion && m.frameNo < j {
				line = ""
			}
			pad := strings.Repeat(" ", max(0, (w-37)/2))
			styled := line
			if u.color && line != "" {
				c := u.p.Accent
				if j >= 3 {
					c = u.p.Secondary
				}
				styled = l.NewStyle().Bold(true).Foreground(c).Render(line)
			}
			out = append(out, pad+styled)
		}
	}

	// Top status header
	heading := u.accent("◈ LINKA") + u.muted("  ›  ") + u.bold(pages[m.page])
	if len(logo) > 0 {
		heading = u.accent("◈ ") + u.bold(pages[m.page])
	}
	var badges []string
	if m.smart {
		badges = append(badges, u.pill("SMART", u.p.Warning))
	}
	if m.tun {
		badges = append(badges, u.pill("TUN", u.p.Info))
	}
	if m.state == "active" && activeLatency != "—" && activeLatency != "…" && w >= 72 {
		latColor := u.p.Success
		if lv := latencyValue(activeLatency); lv >= 220 {
			latColor = u.p.Danger
		} else if lv >= 150 {
			latColor = u.p.Warning
		} else if lv >= 100 {
			latColor = u.p.Info
		}
		badges = append(badges, u.pill(activeLatency, latColor))
	}
	if m.page == accessPage {
		badges = []string{u.pill("OFFLINE", u.p.Warning)}
		if len(m.servers) > 0 && tcpLive(m.servers[m.serverPos].ID) {
			badges = []string{u.pill("LISTENING", u.p.Warning)}
		}
	} else if m.page == 7 {
		heading = u.accent("◈ ") + u.bold(m.meshPath())
		badges = nil
		if m.server != nil {
			badges = append(badges, u.pill("RELAY", u.p.Info))
		}
		if m.wireJob != nil {
			badges = append(badges, u.pill("SESSION", u.p.Success))
		}
		if w >= 54 {
			badges = append(badges, u.muted("Proxy "+m.state))
		}
	} else if m.state == "active" {
		badges = append(badges, u.pill("● ACTIVE", u.p.Success))
	} else {
		badges = append(badges, u.pill("○ "+strings.ToUpper(m.state), u.p.Danger))
	}
	if m.Mouse && m.mode == "" {
		out = append(out, m.topbar(w, badges))
	} else {
		out = append(out, u.pair(heading, strings.Join(badges, " "), w))
	}

	for j, r := range right {
		if side > 0 && j < len(left) {
			r = left[j] + " " + r
		}
		out = append(out, r)
	}

	// Status / notice / input bar
	note := m.msg
	if !m.notice.IsZero() && time.Now().After(m.notice) {
		note = ""
	}
	noteStyled := ""
	if m.busy {
		spin := "●"
		if !m.NoMotion {
			frames := []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")
			spin = string(frames[m.frameNo%len(frames)])
		}
		noteStyled = u.accent(spin) + " " + u.text(note)
	} else if note != "" {
		if strings.HasPrefix(note, "Failed") {
			noteStyled = u.danger("✗ " + note)
		} else {
			noteStyled = u.success("✓ " + note)
		}
	}
	if profilePage(m.page) && m.focus && noteStyled == "" {
		if a := m.visible(); m.pos < len(a) {
			noteStyled = u.accent("▸ ") + u.bold(a[m.pos].name) + u.muted("  ·  ") + u.subtle(m.title(a[m.pos].title))
		}
	}
	if noteStyled == "" && m.page == accessPage {
		noteStyled = u.muted("OpenVPN / WireGuard | S start/stop | R refresh")
	}
	if noteStyled == "" && m.page == routingPage {
		noteStyled = u.muted("Enter Focus · App before user · Stop before editing")
	}
	if noteStyled == "" && m.page == 0 {
		if m.smart {
			noteStyled = u.warning("● Smart monitor active") + u.muted("   ·   press S to return to manual")
		} else {
			noteStyled = u.muted("Ctrl+P Command Palette   ·   W Speed test   ·   N Notifications   ·   S Smart mode")
		}
	}
	if noteStyled == "" {
		if m.testing {
			noteStyled = u.info("↻ Testing TCP latency…")
		} else {
			if m.page == proxyPage {
				noteStyled = u.muted("T Refresh saved TCP ping · GeoIP by DB-IP")
			} else {
				noteStyled = u.muted("T Test TCP ping   ·   Auto refresh 60s")
			}
		}
	}

	if m.page == 7 && m.mode == "" {
		noteStyled = u.muted("U Usage · B History · N Notifications")
		if m.group != "" {
			noteStyled = u.muted("Peer controls · S / Space Toggle · R Refresh")
		}
	}
	if m.wireID != "" {
		noteStyled = u.muted("WireGuard · Interface UP does not confirm peer reachability")
		if m.wireError != "" {
			noteStyled = u.danger(m.wireError)
		}
	}
	if m.ops != "" {
		noteStyled = u.muted("Mesh / " + m.ops)
	}
	if m.server != nil && m.ops == "" && m.page == 7 {
		noteStyled = u.accent("Relay running · Y Manage · Q stops session")
	}
	if m.page == 7 {
		hintPairs = m.meshHints()
		if m.ops == "" && m.wireID == "" && m.group == "" && m.mode == "" && note != "" {
			noteStyled = u.success(note)
		}
		if m.ops == "" && m.wireID == "" && m.group != "" && m.member == "" {
			noteStyled = u.muted("L Access policy · S Toggle · R Refresh")
		}
		if m.ops != "" && m.problem != "" {
			noteStyled = u.danger(m.problem)
		}
	}
	hintPairs = append([][2]string{{"?", "Actions"}}, hintPairs...)
	if visible != nil {
		*visible = hintPairs
	}
	hintLine := u.keys(w, hintPairs...)
	if m.mode != "" {
		promptLabel := m.mode
		inputVal := m.input
		if m.mode == "Delete" {
			promptLabel = "Type " + m.pending + " to delete"
		}
		if m.mode == "Hours" {
			promptLabel = "Hours (0 off)"
		}
		if m.mode == "Relay ticket" || m.mode == "Invitation" || m.mode == "Source" {
			inputVal = fmt.Sprintf("%d chars · hidden", len(m.input))
		}
		if m.page == 7 {
			if m.mode == "Roster add" || m.mode == "Roster rename" {
				kind := "member"
				if m.member != "" {
					kind = "device"
				}
				promptLabel = map[string]string{"Roster add": "New ", "Roster rename": "Rename "}[m.mode] + kind
			}
			if m.mode == "Joining" {
				promptLabel = "Joining…"
			}
			if m.mode == "Roster delete" || m.mode == "Mesh delete" {
				promptLabel = "Repeat name"
			}
		}
		room := max(4, w-l.Width(promptLabel)-6)
		if l.Width(inputVal) > room {
			inputVal = ansi.TruncateLeft(inputVal, l.Width(inputVal)-room+1, "…")
		}
		noteStyled = u.pill(promptLabel, u.p.Accent) + " " + u.bold(inputVal) + u.accent("▏")
		if m.msg != "" {
			hintLine = u.danger("✗ " + m.msg)
		} else {
			hintLine = u.keys(w, [2]string{"Enter", "Confirm"}, [2]string{"Esc", "Cancel"})
		}
	}

	if m.page == accessPage && m.mode != "" && m.msg == "" {
		label := "Next"
		if m.mode == "Listen port" || m.mode == "Reserve client" {
			label = "Save"
		}
		hintLine = u.keys(w, [2]string{"Enter", label}, [2]string{"Ctrl+U", "Clear"}, [2]string{"Esc", "Cancel"})
		if m.mode == "Protocol" {
			hintLine = u.keys(w, [2]string{"←→", "Protocol"}, [2]string{"Enter", "Next"}, [2]string{"Esc", "Cancel"})
		}
	}
	if m.page == routingPage && m.mode != "" && m.msg == "" {
		hint := "Enter Save · Ctrl+U Clear · - Remove rule"
		switch m.mode {
		case "Virtual IP", "Change IP":
			hint = "Enter Assign · Ctrl+U Change address · Esc Cancel"
		case "Mesh peer":
			hint = "Peer IPv4 · Check Mesh access before starting · - Clear"
		case "Type REMOVE":
			hint = "Remove mapping only · Esc Cancel"
		}
		hintLine = u.muted(hint)
	}
	if m.setup != nil && m.mode == "Mesh review" {
		noteStyled = u.info("Review your private network")
		if m.msg == "" {
			hintLine = u.keys(w, [2]string{"Enter", "Create"}, [2]string{"Tab", "Customize"}, [2]string{"Esc", "Cancel"})
		}
	}
	if m.mode != "" && m.page == 7 {
		if m.warning != "" {
			hintLine = u.danger(m.warning)
		}
		if m.wireError != "" {
			hintLine = u.danger(m.wireError)
		}
		if m.problem != "" && m.ops != "" {
			hintLine = u.danger(m.problem)
		}
	}
	if m.mode == "" && m.ops == "Usage" && m.problem == "" {
		noteStyled = u.muted("A Compare · D Devices · ← → Period · C CSV")
		if m.exported != "" {
			noteStyled = u.success("~/.config/linka/exports/" + m.exported)
		}
	}
	if m.mode == "Joining" {
		hintLine = u.muted("Waiting for the host…")
	}
	if m.mode == "" && m.ops == "History" {
		noteStyled = u.muted("← → Day · ↑↓ Events · T Today")
	}
	if m.mode == "" && m.ops == "" && m.wireError == "" && m.warning == "" && time.Now().Before(m.toastUntil) {
		noteStyled = u.info(m.toast)
	}
	if m.Mouse {
		buttons, _ := m.bar(false, w, -1)
		if m.mode != "" {
			help := map[string]string{"Device hours": "12345 08:00-17:00 UTC", "Group hours": "12345 08:00-17:00 UTC", "Toggle device": "Repeat device name", "Device/session cap": "Devices,sessions · 4,2", "Owner": "Account ID", "Group LAN": "IP:tcp:443", "Source": "Paste link or file path"}[m.mode]
			if m.msg != "" {
				buttons = u.pair(buttons, u.danger(ansi.Truncate(m.msg, max(0, w-l.Width(buttons)-1), "…")), w)
			} else if help != "" && w > l.Width(buttons)+len(help) {
				buttons = u.pair(buttons, u.info(help), w)
			}
		}
		hintLine = buttons
		if m.mode == "" && !m.busy && note == "" && m.page != 7 && !profilePage(m.page) {
			tip := "Select a row  ·  Scroll to browse  ·  Actions shows all options"
			switch m.page {
			case 0:
				tip = "Choose a workspace from the sidebar or open Menu"
			case 5:
				tip = "Click a setting to change it  ·  Preferences save automatically"
			case 2:
				tip = "Import a link, a local file or a subscription"
			case 6:
				tip = "Scroll to change subscription  ·  Actions shows all options"
			}
			noteStyled = u.muted(tip)
		}
	}
	if m.mode == "Source" && m.input == "" {
		hintLine = u.accent("Shift+Insert") + u.text("  Paste   ·   Esc  Cancel")
		if w >= 65 {
			hintLine = u.accent("Shift+Insert") + u.text(" or Ctrl+Shift+V  ·  Paste link  ·  Esc Cancel")
		}
		if w >= 87 {
			hintLine += u.muted("  ·  Right-click to paste")
		}
	}
	out = append(out, fit(noteStyled, w), fit(hintLine, w))

	padX := strings.Repeat(" ", max(1, (m.w-w)/2))
	for j, line := range out {
		out[j] = padX + fit(line, w)
	}
	return strings.Join(out, "\n")
}
func dashboard(engine, state, profile string, names []string, after *[]string) bool {
	if !term.IsTerminal(0) || !term.IsTerminal(1) || os.Getenv("TERM") == "dumb" {
		return false
	}
	home, _ := os.UserHomeDir()
	mode := flagMode()
	opts := []tea.ProgramOption{tea.WithAltScreen()}
	if mode == "sixel" {
		loadIcons()
		opts = append(opts, tea.WithOutput(&flagWriter{os.Stdout}))
	}
	dir := filepath.Join(home, ".config/linka/profiles")
	var pref prefs
	readJSON(file(dir, "appearance"), &pref)
	if !pref.MouseConfigured {
		pref.Mouse = true
	}
	if pref.Theme < 0 || pref.Theme >= len(themes) {
		pref.Theme = 0
	}
	if pref.Stars == nil {
		pref.Stars = map[string]bool{}
	}
	if pref.Mouse {
		opts = append(opts, tea.WithMouseCellMotion())
	}
	app := &model{prefs: pref, plain: pref.Theme == 5, flags: mode, engine: engine, dir: filepath.Join(home, ".config/linka/profiles"), sample: sample{state: state, active: profile}}
	defer app.wireStop()
	defer app.stopHost()
	_, err := tea.NewProgram(app, opts...).Run()
	if err == nil {
		*after = app.resumeArgs
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	return true
}

func (m *model) beginSource() tea.Cmd {
	m.mode = "Source"
	m.msg = ""
	m.input = ""
	if m.Mouse {
		return tea.DisableMouse
	}
	return nil
}
func (m *model) sourceKey(v tea.KeyMsg) tea.Cmd {
	empty := m.input == ""
	m.msg = ""
	switch v.String() {
	case "ctrl+u":
		m.input = ""
	case "esc":
		m.mode, m.input = "", ""
		if empty && m.Mouse {
			return tea.EnableMouseCellMotion
		}
		return nil
	case "backspace":
		r := []rune(m.input)
		if len(r) > 0 {
			m.input = string(r[:len(r)-1])
		}
	case "enter":
		p := strings.TrimSpace(m.input)
		if p == "" {
			return m.beginSource()
		}
		if strings.HasPrefix(p, "~/") {
			h, _ := os.UserHomeDir()
			p = filepath.Join(h, p[2:])
		}
		m.mode, m.filter, m.input = "", "", ""
		return m.action("import", m.name, p)
	default:
		if v.Type == tea.KeyRunes || v.Type == tea.KeySpace {
			data := string(v.Runes)
			if v.Paste {
				data = strings.TrimSpace(data)
			}
			m.input += clean(data)
		}
	}
	if m.Mouse {
		if empty && m.input != "" {
			return tea.EnableMouseCellMotion
		}
		if !empty && m.input == "" {
			return tea.DisableMouse
		}
	}
	return nil
}
