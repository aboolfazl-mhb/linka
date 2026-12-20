package main

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type torConfig struct {
	Enabled           bool            `json:"enabled"`
	Mode              string          `json:"mode"` // "vpn_tor" (Onion-over-VPN via 127.0.0.1:17890) | "direct"
	SocksPort         int             `json:"socks_port"`
	DNSPort           int             `json:"dns_port"`
	ControlPort       int             `json:"control_port"`
	UseBridges        bool            `json:"use_bridges"`
	Bridges           []string        `json:"bridges"`
	ExitNodes         string          `json:"exit_nodes,omitempty"`    // e.g. {ch},{is},{nl}
	ExcludeNodes      string          `json:"exclude_nodes,omitempty"` // e.g. {ru},{cn}
	AutoRotate        bool            `json:"auto_rotate"`
	RotateIntervalSec int             `json:"rotate_interval_sec"` // 30..3600 seconds (default 300 = 5m)
	OnionSites        map[string]bool `json:"onion_sites"`
}

type torStatusDTO struct {
	Installed     bool              `json:"installed"`
	Version       string            `json:"version"`
	Running       bool              `json:"running"`
	PID           int               `json:"pid"`
	Bootstrap     int               `json:"bootstrap"`
	Summary       string            `json:"summary"`
	ReadBytes     int64             `json:"read_bytes"`
	WriteBytes    int64             `json:"write_bytes"`
	ExitIP        string            `json:"exit_ip"`
	IsTor         bool              `json:"is_tor"`
	LastErr       string            `json:"last_err,omitempty"`
	LastRotatedAt string            `json:"last_rotated_at,omitempty"`
	NextRotateIn  int               `json:"next_rotate_in"`
	RotateCount   int               `json:"rotate_count"`
	Config        torConfig         `json:"config"`
	OnionAddrs    map[string]string `json:"onion_addrs"`
}

var bootstrapProgRe = regexp.MustCompile(`PROGRESS=(\d+)`)
var bootstrapSumRe = regexp.MustCompile(`SUMMARY="([^"]*)"`)

type torManager struct {
	mu       sync.RWMutex
	dir      string // profiles dir
	baseDir  string // ~/.config/linka/tor
	cfgPath  string
	torrc    string
	dataDir  string
	hidDir   string
	sites    *siteManager
	cfg      torConfig
	cmd      *exec.Cmd
	running  bool
	exitIP       string
	isTor        bool
	lastErr      string
	lastRotateAt time.Time
	rotateCount  int
	stopRotCh    chan struct{}
	rotOnce      sync.Once
	logsMu       sync.Mutex
	logs         []string
}

func clampTorRotateSec(sec int) int {
	if sec <= 0 {
		return 300
	}
	if sec < 30 {
		return 30
	}
	if sec > 3600 {
		return 3600
	}
	return sec
}

func newTorManager(dir string, sites *siteManager) *torManager {
	root := filepath.Dir(dir)
	base := filepath.Join(root, "tor")
	tm := &torManager{
		dir:       dir,
		baseDir:   base,
		cfgPath:   filepath.Join(root, "tor.json"),
		torrc:     filepath.Join(base, "torrc"),
		dataDir:   filepath.Join(base, "data"),
		hidDir:    filepath.Join(base, "hidden"),
		sites:     sites,
		stopRotCh: make(chan struct{}),
		cfg: torConfig{
			Enabled:           false,
			Mode:              "direct",
			SocksPort:         9050,
			DNSPort:           9053,
			ControlPort:       9051,
			AutoRotate:        true,
			RotateIntervalSec: 300,
			OnionSites:        map[string]bool{},
		},
	}
	var loaded torConfig
	if readJSON(tm.cfgPath, &loaded) == nil {
		if loaded.SocksPort == 0 {
			loaded.SocksPort = 9050
		}
		if loaded.DNSPort == 0 {
			loaded.DNSPort = 9053
		}
		if loaded.ControlPort == 0 {
			loaded.ControlPort = 9051
		}
		if loaded.Mode == "" {
			loaded.Mode = "vpn_tor"
		}
		if loaded.RotateIntervalSec == 0 {
			loaded.RotateIntervalSec = 300
			loaded.AutoRotate = true
		} else {
			loaded.RotateIntervalSec = clampTorRotateSec(loaded.RotateIntervalSec)
		}
		if loaded.OnionSites == nil {
			loaded.OnionSites = map[string]bool{}
		}
		tm.cfg = loaded
	}
	if tm.cfg.Enabled {
		_ = tm.Start()
	}
	_, _ = tm.CreateSingBoxProfile()
	tm.startAutoRotator()
	return tm
}

func (tm *torManager) Close() {
	tm.rotOnce.Do(func() { close(tm.stopRotCh) })
}

func (tm *torManager) startAutoRotator() {
	go func() {
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-tm.stopRotCh:
				return
			case <-t.C:
				tm.mu.RLock()
				running := tm.running
				autoRot := tm.cfg.AutoRotate
				intervalSec := tm.cfg.RotateIntervalSec
				lastAt := tm.lastRotateAt
				tm.mu.RUnlock()

				if !running || !autoRot || intervalSec < 30 {
					continue
				}
				if lastAt.IsZero() {
					tm.mu.Lock()
					tm.lastRotateAt = time.Now()
					tm.mu.Unlock()
					continue
				}
				if time.Since(lastAt) >= time.Duration(intervalSec)*time.Second {
					if err := tm.NewCircuit(); err == nil {
						time.Sleep(1500 * time.Millisecond)
						ip, isTor, _ := tm.CheckExitIP()
						tm.addLog(fmt.Sprintf("[LINKA] Auto-rotated Tor IP (every %ds) -> %s (is_tor=%t)", intervalSec, ip, isTor))
					}
				}
			}
		}
	}()
}

func (tm *torManager) addLog(ln string) {
	ln = strings.TrimSpace(clean(ln))
	if ln == "" {
		return
	}
	tm.logsMu.Lock()
	tm.logs = append(tm.logs, ln)
	if len(tm.logs) > 120 {
		tm.logs = tm.logs[len(tm.logs)-120:]
	}
	tm.logsMu.Unlock()
}

func (tm *torManager) RecentLogs() []string {
	tm.logsMu.Lock()
	defer tm.logsMu.Unlock()
	return append([]string{}, tm.logs...)
}

func (tm *torManager) writeTorrcLocked() error {
	for _, d := range []string{tm.baseDir, tm.dataDir, tm.hidDir} {
		if err := os.MkdirAll(d, 0700); err != nil {
			return err
		}
		_ = os.Chmod(d, 0700)
	}
	var b strings.Builder
	b.WriteString("# Managed by LINKA Tor Engine (0600)\n")
	b.WriteString("DataDirectory " + tm.dataDir + "\n")
	b.WriteString(fmt.Sprintf("SocksPort 127.0.0.1:%d\n", tm.cfg.SocksPort))
	b.WriteString(fmt.Sprintf("DNSPort 127.0.0.1:%d\n", tm.cfg.DNSPort))
	b.WriteString(fmt.Sprintf("ControlPort 127.0.0.1:%d\n", tm.cfg.ControlPort))
	b.WriteString("CookieAuthentication 1\n")
	b.WriteString("AvoidDiskWrites 1\n")
	b.WriteString("ClientUseIPv6 0\n")
	b.WriteString("CircuitBuildTimeout 15\n")

	if tm.cfg.Mode == "vpn_tor" {
		// Route Tor through LINKA's active sing-box SOCKS5 proxy (Onion-over-VPN: anti-censorship + ISP-invisible!)
		b.WriteString("Socks5Proxy 127.0.0.1:17890\n")
	} else if tm.cfg.UseBridges && len(tm.cfg.Bridges) > 0 {
		b.WriteString("UseBridges 1\n")
		for _, br := range tm.cfg.Bridges {
			br = strings.TrimSpace(br)
			if br != "" && !strings.ContainsAny(br, "\r\n") {
				b.WriteString("Bridge " + br + "\n")
			}
		}
	}
	if ex := strings.TrimSpace(tm.cfg.ExitNodes); ex != "" && !strings.ContainsAny(ex, "\r\n") {
		b.WriteString("ExitNodes " + ex + "\n")
		b.WriteString("StrictNodes 1\n")
	}
	if exc := strings.TrimSpace(tm.cfg.ExcludeNodes); exc != "" && !strings.ContainsAny(exc, "\r\n") {
		b.WriteString("ExcludeNodes " + exc + "\n")
	}

	// Publish enabled cPanel Hosted Sites as v3 .onion Hidden Services
	if tm.sites != nil {
		for _, st := range tm.sites.List() {
			if tm.cfg.OnionSites[st.ID] {
				hsDir := filepath.Join(tm.hidDir, st.ID)
				_ = os.MkdirAll(hsDir, 0700)
				_ = os.Chmod(hsDir, 0700)
				virtPort := 80
				if st.UseTLS {
					virtPort = 443
				}
				b.WriteString(fmt.Sprintf("HiddenServiceDir %s\n", hsDir))
				b.WriteString(fmt.Sprintf("HiddenServiceVersion 3\n"))
				b.WriteString(fmt.Sprintf("HiddenServicePort %d %s:%d\n", virtPort, st.BindIP, st.Port))
			}
		}
	}
	return os.WriteFile(tm.torrc, []byte(b.String()), 0600)
}

func findTorBin() (string, error) {
	if p, err := exec.LookPath("tor"); err == nil {
		return p, nil
	}
	for _, cand := range []string{"/usr/sbin/tor", "/usr/bin/tor", "/usr/local/bin/tor"} {
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			return cand, nil
		}
	}
	return "", errors.New("tor binary not installed (run: sudo apt install -y tor)")
}

func (tm *torManager) Start() error {
	bin, err := findTorBin()
	if err != nil {
		return err
	}
	tm.mu.Lock()
	if tm.running && tm.cmd != nil && tm.cmd.Process != nil {
		tm.mu.Unlock()
		return nil
	}
	if err := tm.writeTorrcLocked(); err != nil {
		tm.lastErr = err.Error()
		tm.mu.Unlock()
		return err
	}
	cmd := exec.Command(bin, "-f", tm.torrc)
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		tm.lastErr = err.Error()
		tm.mu.Unlock()
		return err
	}
	tm.cmd = cmd
	tm.running = true
	tm.lastErr = ""
	tm.lastRotateAt = time.Now()
	tm.cfg.Enabled = true
	_ = writeJSON(tm.cfgPath, tm.cfg)
	_ = os.Chmod(tm.cfgPath, 0600)
	tm.mu.Unlock()

	go func() {
		if stdout != nil {
			sc := bufio.NewScanner(stdout)
			for sc.Scan() {
				tm.addLog(sc.Text())
			}
		}
	}()
	go func() {
		if stderr != nil {
			sc := bufio.NewScanner(stderr)
			for sc.Scan() {
				tm.addLog(sc.Text())
			}
		}
	}()
	go func() {
		err := cmd.Wait()
		tm.mu.Lock()
		if tm.cmd == cmd {
			tm.running = false
			tm.cmd = nil
			if err != nil {
				tm.lastErr = err.Error()
			}
		}
		tm.mu.Unlock()
	}()
	return nil
}

func (tm *torManager) Stop() {
	tm.mu.Lock()
	cmd := tm.cmd
	tm.cmd = nil
	tm.running = false
	tm.cfg.Enabled = false
	_ = writeJSON(tm.cfgPath, tm.cfg)
	tm.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

func (tm *torManager) Save(next torConfig) error {
	if next.Mode != "direct" {
		next.Mode = "vpn_tor"
	}
	if next.SocksPort < 1024 || next.SocksPort > 65535 {
		next.SocksPort = 9050
	}
	if next.DNSPort < 1024 || next.DNSPort > 65535 {
		next.DNSPort = 9053
	}
	if next.ControlPort < 1024 || next.ControlPort > 65535 {
		next.ControlPort = 9051
	}
	next.RotateIntervalSec = clampTorRotateSec(next.RotateIntervalSec)
	tm.mu.Lock()
	if next.OnionSites == nil {
		next.OnionSites = tm.cfg.OnionSites
	}
	if next.OnionSites == nil {
		next.OnionSites = map[string]bool{}
	}
	wasRunning := tm.running
	tm.cfg = next
	err := writeJSON(tm.cfgPath, tm.cfg)
	_ = os.Chmod(tm.cfgPath, 0600)
	tm.mu.Unlock()
	if err != nil {
		return err
	}
	if wasRunning {
		tm.Stop()
		time.Sleep(300 * time.Millisecond)
	}
	if next.Enabled {
		return tm.Start()
	}
	return nil
}

func (tm *torManager) controlCmd(command string) (string, error) {
	tm.mu.RLock()
	port := tm.cfg.ControlPort
	cookiePath := filepath.Join(tm.dataDir, "control_auth_cookie")
	tm.mu.RUnlock()

	cookie, err := os.ReadFile(cookiePath)
	if err != nil {
		return "", err
	}
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 2*time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	r := bufio.NewReader(conn)

	fmt.Fprintf(conn, "AUTHENTICATE %s\r\n", hex.EncodeToString(cookie))
	line, err := r.ReadString('\n')
	if err != nil || !strings.HasPrefix(line, "250") {
		return "", fmt.Errorf("tor auth failed: %s", strings.TrimSpace(line))
	}
	fmt.Fprintf(conn, "%s\r\n", command)
	var out strings.Builder
	for {
		ln, err := r.ReadString('\n')
		if err != nil {
			break
		}
		out.WriteString(ln)
		if strings.HasPrefix(ln, "250 ") || strings.HasPrefix(ln, "5") || strings.HasPrefix(ln, "4") {
			break
		}
	}
	return out.String(), nil
}

func (tm *torManager) SetAutoRotate(enabled bool, intervalSec int) error {
	sec := clampTorRotateSec(intervalSec)
	tm.mu.Lock()
	tm.cfg.AutoRotate = enabled
	tm.cfg.RotateIntervalSec = sec
	if enabled {
		tm.lastRotateAt = time.Now()
	}
	err := writeJSON(tm.cfgPath, tm.cfg)
	_ = os.Chmod(tm.cfgPath, 0600)
	tm.mu.Unlock()
	return err
}

func (tm *torManager) NewCircuit() error {
	resp, err := tm.controlCmd("SIGNAL NEWNYM")
	if err != nil {
		return err
	}
	if !strings.Contains(resp, "250") {
		return errors.New(strings.TrimSpace(resp))
	}
	tm.mu.Lock()
	tm.exitIP = ""
	tm.isTor = false
	tm.lastRotateAt = time.Now()
	tm.rotateCount++
	tm.mu.Unlock()
	return nil
}

func (tm *torManager) ToggleOnionSite(siteID string, enable bool) (string, error) {
	if !validName.MatchString(siteID) {
		return "", errors.New("invalid site id")
	}
	tm.mu.Lock()
	if tm.cfg.OnionSites == nil {
		tm.cfg.OnionSites = map[string]bool{}
	}
	if enable {
		tm.cfg.OnionSites[siteID] = true
	} else {
		delete(tm.cfg.OnionSites, siteID)
	}
	_ = writeJSON(tm.cfgPath, tm.cfg)
	err := tm.writeTorrcLocked()
	running := tm.running
	tm.mu.Unlock()
	if err != nil {
		return "", err
	}
	if running {
		_, _ = tm.controlCmd("SIGNAL RELOAD")
	} else if enable {
		if err := tm.Start(); err != nil {
			return "", err
		}
	}
	if !enable {
		return "", nil
	}
	// Wait briefly for Tor to generate v3 .onion hostname
	hostFile := filepath.Join(tm.hidDir, siteID, "hostname")
	for i := 0; i < 15; i++ {
		if b, err := os.ReadFile(hostFile); err == nil {
			addr := strings.TrimSpace(string(b))
			if strings.HasSuffix(addr, ".onion") {
				return addr, nil
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	return "", nil
}

func (tm *torManager) OnionAddrs() map[string]string {
	out := map[string]string{}
	tm.mu.RLock()
	enabled := map[string]bool{}
	for k, v := range tm.cfg.OnionSites {
		if v {
			enabled[k] = true
		}
	}
	tm.mu.RUnlock()
	for id := range enabled {
		if b, err := os.ReadFile(filepath.Join(tm.hidDir, id, "hostname")); err == nil {
			if addr := strings.TrimSpace(string(b)); addr != "" {
				out[id] = addr
			}
		}
	}
	return out
}

func (tm *torManager) CheckExitIP() (string, bool, error) {
	tm.mu.RLock()
	port := tm.cfg.SocksPort
	running := tm.running
	tm.mu.RUnlock()
	if !running {
		return "", false, errors.New("Tor is not running")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "curl", "-s", "--max-time", "10", "--socks5-hostname", fmt.Sprintf("127.0.0.1:%d", port), "https://check.torproject.org/api/ip").Output()
	if err != nil {
		return "", false, errors.New("Tor check failed (wait for Bootstrap 100%)")
	}
	var res struct {
		IsTor bool   `json:"IsTor"`
		IP    string `json:"IP"`
	}
	if err := json.Unmarshal(out, &res); err != nil || res.IP == "" {
		return "", false, errors.New("invalid response from check.torproject.org")
	}
	tm.mu.Lock()
	tm.exitIP = res.IP
	tm.isTor = res.IsTor
	tm.mu.Unlock()
	return res.IP, res.IsTor, nil
}

func (tm *torManager) EnsureDirectForTorProfile() {
	tm.mu.RLock()
	needSwitch := tm.cfg.Mode == "vpn_tor"
	running := tm.running
	cfg := tm.cfg
	tm.mu.RUnlock()
	if needSwitch {
		cfg.Mode = "direct"
		if running {
			cfg.Enabled = true
			_ = tm.Save(cfg)
		} else {
			tm.mu.Lock()
			tm.cfg.Mode = "direct"
			_ = writeJSON(tm.cfgPath, tm.cfg)
			tm.mu.Unlock()
		}
	}
}

func (tm *torManager) CreateSingBoxProfile() (string, error) {
	tm.mu.RLock()
	port := tm.cfg.SocksPort
	tm.mu.RUnlock()
	cfg := map[string]any{
		"log": map[string]any{"level": "warn"},
		"inbounds": []map[string]any{
			{
				"type":        "mixed",
				"tag":         "mixed-in",
				"listen":      "127.0.0.1",
				"listen_port": 17890,
			},
		},
		"outbounds": []map[string]any{
			{
				"type":        "socks",
				"tag":         "proxy",
				"server":      "127.0.0.1",
				"server_port": port,
				"version":     "5",
			},
		},
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return "", err
	}
	p := filepath.Join(tm.dir, "tor-exit.json")
	if err := os.WriteFile(p, b, 0600); err != nil {
		return "", err
	}
	return "tor-exit", nil
}

func (tm *torManager) Status() torStatusDTO {
	bin, err := findTorBin()
	installed := err == nil && bin != ""
	ver := ""
	if installed {
		if out, e := exec.Command(bin, "--version").Output(); e == nil {
			ver = strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
		}
	}
	tm.mu.RLock()
	dto := torStatusDTO{
		Installed:  installed,
		Version:    ver,
		Running:    tm.running,
		ExitIP:     tm.exitIP,
		IsTor:      tm.isTor,
		LastErr:    tm.lastErr,
		Config:     tm.cfg,
		OnionAddrs: tm.OnionAddrs(),
	}
	if tm.cmd != nil && tm.cmd.Process != nil {
		dto.PID = tm.cmd.Process.Pid
	}
	dto.RotateCount = tm.rotateCount
	if !tm.lastRotateAt.IsZero() {
		dto.LastRotatedAt = tm.lastRotateAt.Format("15:04:05")
		if tm.running && tm.cfg.AutoRotate && tm.cfg.RotateIntervalSec >= 30 {
			rem := tm.cfg.RotateIntervalSec - int(time.Since(tm.lastRotateAt).Seconds())
			if rem < 0 {
				rem = 0
			}
			dto.NextRotateIn = rem
		}
	}
	tm.mu.RUnlock()

	if dto.Running {
		if resp, err := tm.controlCmd("GETINFO status/bootstrap-phase"); err == nil {
			if m := bootstrapProgRe.FindStringSubmatch(resp); len(m) > 1 {
				dto.Bootstrap, _ = strconv.Atoi(m[1])
			}
			if m := bootstrapSumRe.FindStringSubmatch(resp); len(m) > 1 {
				dto.Summary = m[1]
			}
		}
		if resp, err := tm.controlCmd("GETINFO traffic/read"); err == nil {
			for _, ln := range strings.Split(resp, "\n") {
				if _, v, ok := strings.Cut(strings.TrimSpace(ln), "traffic/read="); ok {
					dto.ReadBytes, _ = strconv.ParseInt(strings.TrimSpace(v), 10, 64)
				}
			}
		}
		if resp, err := tm.controlCmd("GETINFO traffic/written"); err == nil {
			for _, ln := range strings.Split(resp, "\n") {
				if _, v, ok := strings.Cut(strings.TrimSpace(ln), "traffic/written="); ok {
					dto.WriteBytes, _ = strconv.ParseInt(strings.TrimSpace(v), 10, 64)
				}
			}
		}
	}
	return dto
}

func (s *webServer) registerTorRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/tor", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		st := s.tor.Status()
		writeJSONResp(w, http.StatusOK, map[string]any{
			"status": st,
			"logs":   s.tor.RecentLogs(),
		})
	}))

	mux.HandleFunc("POST /api/tor/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req torConfig
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if err := s.tor.Save(req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "tor_save", "ok", fmt.Sprintf("enabled=%t mode=%s socks=%d", req.Enabled, req.Mode, req.SocksPort))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "status": s.tor.Status()})
	}))

	mux.HandleFunc("POST /api/tor/new-circuit", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		if err := s.tor.NewCircuit(); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "tor_new_circuit", "ok", "SIGNAL NEWNYM")
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": "New Tor circuit requested (SIGNAL NEWNYM)"})
	}))

	mux.HandleFunc("POST /api/tor/auto-rotate", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Enabled     bool `json:"enabled"`
			IntervalSec int  `json:"interval_sec"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if err := s.tor.SetAutoRotate(req.Enabled, req.IntervalSec); err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "tor_auto_rotate", "ok", fmt.Sprintf("enabled=%t every=%ds", req.Enabled, clampTorRotateSec(req.IntervalSec)))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "status": s.tor.Status()})
	}))

	mux.HandleFunc("POST /api/tor/check-ip", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		ip, isTor, err := s.tor.CheckExitIP()
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "ip": ip, "is_tor": isTor})
	}))

	mux.HandleFunc("POST /api/tor/create-profile", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		name, err := s.tor.CreateSingBoxProfile()
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "tor_create_profile", "ok", name)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "profile": name})
	}))

	mux.HandleFunc("POST /api/tor/onion/toggle", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			SiteID string `json:"site_id"`
			Enable bool   `json:"enable"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		addr, err := s.tor.ToggleOnionSite(req.SiteID, req.Enable)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "tor_onion_toggle", "ok", fmt.Sprintf("%s enabled=%t %s", req.SiteID, req.Enable, addr))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "onion": addr})
	}))
}
