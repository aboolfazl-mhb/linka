package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type honeypotConfig struct {
	Enabled     bool     `json:"enabled"`
	AutoBan     bool     `json:"auto_ban"`
	TrapPorts   []int    `json:"trap_ports"`
	CanaryPaths []string `json:"canary_paths"`
}

type honeypotHit struct {
	At      string `json:"at"`
	IP      string `json:"ip"`
	Kind    string `json:"kind"` // tcp_trap, http_canary
	Target  string `json:"target"`
	Detail  string `json:"detail,omitempty"`
	Banned  bool   `json:"banned"`
}

type honeypotStatusDTO struct {
	Config      honeypotConfig `json:"config"`
	ActivePorts []int          `json:"active_ports"`
	TotalHits   int            `json:"total_hits"`
	Hits        []honeypotHit  `json:"hits"`
}

type honeypotManager struct {
	mu        sync.RWMutex
	cfgPath   string
	cfg       honeypotConfig
	srv       *webServer
	listeners map[int]net.Listener
	hits      []honeypotHit
	totalHits int
}

func newHoneypotManager(dir string, srv *webServer) *honeypotManager {
	hm := &honeypotManager{
		cfgPath:   filepath.Join(filepath.Dir(dir), "honeypot.json"),
		srv:       srv,
		listeners: map[int]net.Listener{},
		hits:      []honeypotHit{},
		cfg: honeypotConfig{
			Enabled:     false,
			AutoBan:     true,
			TrapPorts:   []int{2222, 2323},
			CanaryPaths: []string{"/wp-admin", "/wp-login.php", "/phpmyadmin", "/.env", "/admin.php"},
		},
	}
	var loaded honeypotConfig
	if readJSON(hm.cfgPath, &loaded) == nil {
		if len(loaded.CanaryPaths) == 0 {
			loaded.CanaryPaths = hm.cfg.CanaryPaths
		}
		hm.cfg = loaded
	}
	if hm.cfg.Enabled {
		hm.syncListeners()
	}
	return hm
}

func (hm *honeypotManager) Close() {
	hm.mu.Lock()
	for p, ln := range hm.listeners {
		_ = ln.Close()
		delete(hm.listeners, p)
	}
	hm.mu.Unlock()
}

func (hm *honeypotManager) recordHit(ip, kind, target, detail string) {
	ip = strings.TrimSpace(ip)
	if h, _, err := net.SplitHostPort(ip); err == nil {
		ip = h
	}
	hm.mu.RLock()
	autoBan := hm.cfg.AutoBan
	srv := hm.srv
	hm.mu.RUnlock()

	banned := false
	if autoBan && isPublicBanCandidate(ip) && srv != nil && srv.fw != nil && !srv.fw.IsBanned(ip) {
		if srv.fw.Ban(ip, fmt.Sprintf("Honeypot %s (%s)", kind, target), "honeypot") == nil {
			banned = true
		}
	}
	hit := honeypotHit{
		At:     time.Now().Format("15:04:05"),
		IP:     ip,
		Kind:   kind,
		Target: target,
		Detail: detail,
		Banned: banned,
	}
	hm.mu.Lock()
	hm.totalHits++
	hm.hits = append([]honeypotHit{hit}, hm.hits...)
	if len(hm.hits) > 80 {
		hm.hits = hm.hits[:80]
	}
	hm.mu.Unlock()

	if srv != nil && srv.alerts != nil {
		srv.alerts.NotifyAsync("honeypot", "Honeypot Trap Triggered", fmt.Sprintf("Attacker %s hit %s (%s) · banned=%t", ip, target, kind, banned))
	}
}

func (hm *honeypotManager) CheckHTTPCanary(r *http.Request) bool {
	hm.mu.RLock()
	en := hm.cfg.Enabled
	paths := hm.cfg.CanaryPaths
	hm.mu.RUnlock()
	if !en {
		return false
	}
	reqPath := strings.ToLower(strings.TrimSpace(r.URL.Path))
	for _, cp := range paths {
		cp = strings.ToLower(strings.TrimSpace(cp))
		if cp != "" && (reqPath == cp || strings.HasPrefix(reqPath, cp+"/")) {
			go hm.recordHit(clientIPKey(r), "http_canary", r.URL.Path, r.UserAgent())
			return true
		}
	}
	return false
}

func (hm *honeypotManager) syncListeners() {
	hm.mu.Lock()
	for p, ln := range hm.listeners {
		_ = ln.Close()
		delete(hm.listeners, p)
	}
	if !hm.cfg.Enabled {
		hm.mu.Unlock()
		return
	}
	ports := append([]int{}, hm.cfg.TrapPorts...)
	hm.mu.Unlock()

	for _, port := range ports {
		if port < 1024 || port > 65535 {
			continue
		}
		ln, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", port))
		if err != nil {
			continue
		}
		hm.mu.Lock()
		hm.listeners[port] = ln
		hm.mu.Unlock()

		go func(p int, l net.Listener) {
			for {
				conn, err := l.Accept()
				if err != nil {
					return
				}
				go func(c net.Conn) {
					defer c.Close()
					_ = c.SetDeadline(time.Now().Add(2 * time.Second))
					_, _ = c.Write([]byte("SSH-2.0-OpenSSH_8.9p1 Ubuntu-3ubuntu0.6\r\n"))
					buf := make([]byte, 128)
					n, _ := c.Read(buf)
					snippet := strings.TrimSpace(clean(string(buf[:n])))
					if len(snippet) > 64 {
						snippet = snippet[:64]
					}
					hm.recordHit(c.RemoteAddr().String(), "tcp_trap", fmt.Sprintf("TCP :%d", p), snippet)
				}(conn)
			}
		}(port, ln)
	}
}

func (hm *honeypotManager) Save(next honeypotConfig) error {
	cleanPorts := []int{}
	seenP := map[int]bool{}
	for _, p := range next.TrapPorts {
		if p >= 1024 && p <= 65535 && !seenP[p] && len(cleanPorts) < 8 {
			seenP[p] = true
			cleanPorts = append(cleanPorts, p)
		}
	}
	next.TrapPorts = cleanPorts
	cleanPaths := []string{}
	for _, cp := range next.CanaryPaths {
		cp = strings.TrimSpace(cp)
		if cp != "" {
			if !strings.HasPrefix(cp, "/") {
				cp = "/" + cp
			}
			cleanPaths = append(cleanPaths, cp)
		}
	}
	next.CanaryPaths = cleanPaths

	hm.mu.Lock()
	hm.cfg = next
	err := writeJSON(hm.cfgPath, hm.cfg)
	_ = os.Chmod(hm.cfgPath, 0600)
	hm.mu.Unlock()
	hm.syncListeners()
	return err
}

func (hm *honeypotManager) ClearHits() {
	hm.mu.Lock()
	hm.hits = []honeypotHit{}
	hm.totalHits = 0
	hm.mu.Unlock()
}

func (hm *honeypotManager) Status() honeypotStatusDTO {
	hm.mu.RLock()
	defer hm.mu.RUnlock()
	active := make([]int, 0, len(hm.listeners))
	for p := range hm.listeners {
		active = append(active, p)
	}
	hits := make([]honeypotHit, len(hm.hits))
	copy(hits, hm.hits)
	return honeypotStatusDTO{
		Config:      hm.cfg,
		ActivePorts: active,
		TotalHits:   hm.totalHits,
		Hits:        hits,
	}
}

func (s *webServer) registerHoneypotRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/opsec/honeypot", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, s.honeypot.Status())
	}))

	mux.HandleFunc("POST /api/opsec/honeypot/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Enabled     bool   `json:"enabled"`
			AutoBan     bool   `json:"auto_ban"`
			TrapPorts   string `json:"trap_ports"`   // comma-separated
			CanaryPaths string `json:"canary_paths"` // comma or newline-separated
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		ports := []int{}
		for _, tok := range strings.Split(req.TrapPorts, ",") {
			if p, err := strconv.Atoi(strings.TrimSpace(tok)); err == nil && p >= 1024 && p <= 65535 {
				ports = append(ports, p)
			}
		}
		paths := []string{}
		for _, tok := range strings.FieldsFunc(req.CanaryPaths, func(r rune) bool { return r == ',' || r == '\n' }) {
			tok = strings.TrimSpace(tok)
			if tok != "" {
				paths = append(paths, tok)
			}
		}
		if err := s.honeypot.Save(honeypotConfig{
			Enabled:     req.Enabled,
			AutoBan:     req.AutoBan,
			TrapPorts:   ports,
			CanaryPaths: paths,
		}); err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "honeypot_save", "ok", fmt.Sprintf("enabled=%t ports=%v", req.Enabled, ports))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "status": s.honeypot.Status()})
	}))

	mux.HandleFunc("POST /api/opsec/honeypot/clear", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		s.honeypot.ClearHits()
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "status": s.honeypot.Status()})
	}))
}
