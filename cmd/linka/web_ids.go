package main

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

type idsConfig struct {
	Enabled      bool `json:"enabled"`
	AutoBan      bool `json:"auto_ban"`
	SSHThreshold int  `json:"ssh_threshold"`
	WebThreshold int  `json:"web_threshold"`
}

type idsEvent struct {
	At       string `json:"at"`
	Source   string `json:"source"` // ssh, web_auth, threat_feed
	IP       string `json:"ip"`
	Severity string `json:"severity"` // high, medium
	Reason   string `json:"reason"`
	Banned   bool   `json:"banned"`
}

type idsStatusDTO struct {
	Config        idsConfig  `json:"config"`
	LastScanAt    string     `json:"last_scan_at,omitempty"`
	ThreatFeedCnt int        `json:"threat_feed_count"`
	LastFeedSync  string     `json:"last_feed_sync,omitempty"`
	TotalBlocked  int        `json:"total_blocked"`
	Events        []idsEvent `json:"events"`
}

var sshFailIPRe = regexp.MustCompile(`(?:Failed password|Invalid user|authentication failure).*?from\s+([0-9]{1,3}(?:\.[0-9]{1,3}){3})`)

func isPublicBanCandidate(rawIP string) bool {
	ip := net.ParseIP(strings.TrimSpace(rawIP))
	if ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
		return false
	}
	return true
}

type idsManager struct {
	mu           sync.RWMutex
	cfgPath      string
	feedPath     string
	cfg          idsConfig
	srv          *webServer
	lastScanAt   string
	lastFeedSync string
	threatIPs    map[string]bool
	totalBlocked int
	events       []idsEvent
	stopCh       chan struct{}
	once         sync.Once
}

func newIDSManager(dir string, srv *webServer) *idsManager {
	root := filepath.Dir(dir)
	im := &idsManager{
		cfgPath:   filepath.Join(root, "ids.json"),
		feedPath:  filepath.Join(root, "threat-feed.txt"),
		srv:       srv,
		threatIPs: map[string]bool{},
		events:    []idsEvent{},
		stopCh:    make(chan struct{}),
		cfg: idsConfig{
			Enabled:      true,
			AutoBan:      true,
			SSHThreshold: 6,
			WebThreshold: 8,
		},
	}
	var loaded idsConfig
	if readJSON(im.cfgPath, &loaded) == nil {
		if loaded.SSHThreshold < 3 {
			loaded.SSHThreshold = 6
		}
		if loaded.WebThreshold < 3 {
			loaded.WebThreshold = 8
		}
		im.cfg = loaded
	}
	im.loadCachedFeed()
	im.startLoop()
	return im
}

func (im *idsManager) Close() {
	im.once.Do(func() { close(im.stopCh) })
}

func (im *idsManager) loadCachedFeed() {
	b, err := os.ReadFile(im.feedPath)
	if err != nil {
		return
	}
	m := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(string(b)))
	for sc.Scan() {
		ln := strings.TrimSpace(sc.Text())
		if ln == "" || strings.HasPrefix(ln, "#") {
			continue
		}
		if net.ParseIP(ln) != nil {
			m[ln] = true
		}
	}
	im.mu.Lock()
	im.threatIPs = m
	im.mu.Unlock()
}

func (im *idsManager) IsKnownThreat(rawIP string) bool {
	im.mu.RLock()
	defer im.mu.RUnlock()
	return im.threatIPs[strings.TrimSpace(rawIP)]
}

func (im *idsManager) SyncThreatFeed() (int, error) {
	cl := &http.Client{Timeout: 15 * time.Second}
	resp, err := cl.Get("https://rules.emergingthreats.net/blockrules/compromised-ips.txt")
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("threat feed HTTP %d", resp.StatusCode)
	}
	m := map[string]bool{}
	var keep strings.Builder
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		ln := strings.TrimSpace(sc.Text())
		if ln == "" || strings.HasPrefix(ln, "#") {
			continue
		}
		if isPublicBanCandidate(ln) {
			m[ln] = true
			keep.WriteString(ln + "\n")
		}
	}
	_ = os.WriteFile(im.feedPath, []byte(keep.String()), 0600)
	im.mu.Lock()
	im.threatIPs = m
	im.lastFeedSync = time.Now().Format("15:04:05")
	im.mu.Unlock()
	return len(m), nil
}

func (im *idsManager) addEventLocked(ev idsEvent) {
	im.events = append([]idsEvent{ev}, im.events...)
	if len(im.events) > 60 {
		im.events = im.events[:60]
	}
}

func (im *idsManager) RunScan() idsStatusDTO {
	im.mu.RLock()
	cfg := im.cfg
	srv := im.srv
	im.mu.RUnlock()

	sshCounts := map[string]int{}
	// 1. Scan real SSH brute-force logs (journalctl or /var/log/auth.log)
	if out, err := exec.Command("journalctl", "-u", "ssh", "-u", "sshd", "--since", "10 minutes ago", "--no-pager", "-n", "400").Output(); err == nil && len(out) > 0 {
		for _, m := range sshFailIPRe.FindAllStringSubmatch(string(out), -1) {
			if len(m) > 1 && isPublicBanCandidate(m[1]) {
				sshCounts[m[1]]++
			}
		}
	} else if b, err := os.ReadFile("/var/log/auth.log"); err == nil {
		txt := string(b)
		if len(txt) > 65536 {
			txt = txt[len(txt)-65536:]
		}
		for _, m := range sshFailIPRe.FindAllStringSubmatch(txt, -1) {
			if len(m) > 1 && isPublicBanCandidate(m[1]) {
				sshCounts[m[1]]++
			}
		}
	}

	// 2. Scan LINKA web-audit.jsonl for web auth / CSRF brute-force
	webCounts := map[string]int{}
	if srv != nil && srv.auth != nil {
		for _, entry := range srv.auth.RecentAudit(120) {
			if time.Since(entry.At) <= 15*time.Minute && (entry.Action == "login_failed" || entry.Action == "csrf_reject" || entry.Action == "login_rate_limited") {
				if isPublicBanCandidate(entry.IP) {
					webCounts[entry.IP]++
				}
			}
		}
	}

	handleOffender := func(source, ip, reason string) {
		banned := false
		if cfg.AutoBan && srv != nil && srv.fw != nil && !srv.fw.IsBanned(ip) {
			if srv.fw.Ban(ip, "IDS: "+reason, "ids") == nil {
				banned = true
				im.mu.Lock()
				im.totalBlocked++
				im.mu.Unlock()
				if srv.alerts != nil {
					srv.alerts.NotifyAsync("ids_ban", "IDS Auto-Ban Triggered", fmt.Sprintf("Banned %s (%s: %s)", ip, source, reason))
				}
			}
		}
		im.mu.Lock()
		im.addEventLocked(idsEvent{
			At:       time.Now().Format("15:04:05"),
			Source:   source,
			IP:       ip,
			Severity: "high",
			Reason:   reason,
			Banned:   banned,
		})
		im.mu.Unlock()
	}

	for ip, cnt := range sshCounts {
		if cnt >= cfg.SSHThreshold {
			handleOffender("ssh", ip, fmt.Sprintf("%d failed SSH logins in 10m", cnt))
		}
	}
	for ip, cnt := range webCounts {
		if cnt >= cfg.WebThreshold {
			handleOffender("web_auth", ip, fmt.Sprintf("%d web auth/CSRF failures in 15m", cnt))
		}
	}

	im.mu.Lock()
	im.lastScanAt = time.Now().Format("15:04:05")
	im.mu.Unlock()
	return im.Status()
}

func (im *idsManager) startLoop() {
	go func() {
		t := time.NewTicker(45 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-im.stopCh:
				return
			case <-t.C:
				im.mu.RLock()
				en := im.cfg.Enabled
				im.mu.RUnlock()
				if en {
					im.RunScan()
				}
			}
		}
	}()
}

func (im *idsManager) Save(next idsConfig) error {
	if next.SSHThreshold < 3 {
		next.SSHThreshold = 3
	}
	if next.WebThreshold < 3 {
		next.WebThreshold = 3
	}
	im.mu.Lock()
	im.cfg = next
	err := writeJSON(im.cfgPath, im.cfg)
	_ = os.Chmod(im.cfgPath, 0600)
	im.mu.Unlock()
	return err
}

func (im *idsManager) Status() idsStatusDTO {
	im.mu.RLock()
	defer im.mu.RUnlock()
	evs := make([]idsEvent, len(im.events))
	copy(evs, im.events)
	return idsStatusDTO{
		Config:        im.cfg,
		LastScanAt:    im.lastScanAt,
		ThreatFeedCnt: len(im.threatIPs),
		LastFeedSync:  im.lastFeedSync,
		TotalBlocked:  im.totalBlocked,
		Events:        evs,
	}
}

func (s *webServer) registerIDSRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/ids", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, s.ids.Status())
	}))

	mux.HandleFunc("POST /api/ids/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req idsConfig
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if err := s.ids.Save(req); err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "ids_save", "ok", fmt.Sprintf("enabled=%t autoban=%t", req.Enabled, req.AutoBan))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "status": s.ids.Status()})
	}))

	mux.HandleFunc("POST /api/ids/scan", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		st := s.ids.RunScan()
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "status": st})
	}))

	mux.HandleFunc("POST /api/ids/sync-feed", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		n, err := s.ids.SyncThreatFeed()
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "ids_feed_sync", "ok", fmt.Sprintf("%d threat IPs loaded", n))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "count": n, "status": s.ids.Status()})
	}))
}
