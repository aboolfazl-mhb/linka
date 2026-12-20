package main

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type decoyConfig struct {
	Enabled     bool   `json:"enabled"`
	Intensity   string `json:"intensity"` // low, medium, high
	RouteVia    string `json:"route_via"` // auto, tor, vpn
	MinDelaySec int    `json:"min_delay_sec"`
	MaxDelaySec int    `json:"max_delay_sec"`
}

type decoyStatusDTO struct {
	Config         decoyConfig `json:"config"`
	Running        bool        `json:"running"`
	BurstsSent     int64       `json:"bursts_sent"`
	BytesGenerated int64       `json:"bytes_generated"`
	LastBurstAt    string      `json:"last_burst_at,omitempty"`
	LastRoute      string      `json:"last_route,omitempty"`
	LastErr        string      `json:"last_err,omitempty"`
}

var decoyTargets = []string{
	"https://www.cloudflare.com/cdn-cgi/trace",
	"https://www.wikipedia.org/favicon.ico",
	"https://www.debian.org/favicon.ico",
	"https://www.mozilla.org/favicon.ico",
	"https://www.kernel.org/theme/images/logos/favicon.png",
}

type decoyManager struct {
	mu          sync.RWMutex
	cfgPath     string
	cfg         decoyConfig
	srv         *webServer
	burstsSent  int64
	bytesGen    int64
	lastBurstAt string
	lastRoute   string
	lastErr     string
	stopCh      chan struct{}
	once        sync.Once
}

func cryptoRandInt(minV, maxV int) int {
	if maxV <= minV {
		return minV
	}
	var b [4]byte
	_, _ = rand.Read(b[:])
	n := int(binary.BigEndian.Uint32(b[:]) % uint32(maxV-minV+1))
	return minV + n
}

func normalizeDecoyConfig(c decoyConfig) decoyConfig {
	switch c.Intensity {
	case "low":
		if c.MinDelaySec <= 0 {
			c.MinDelaySec = 30
		}
		if c.MaxDelaySec <= c.MinDelaySec {
			c.MaxDelaySec = 90
		}
	case "high":
		if c.MinDelaySec <= 0 {
			c.MinDelaySec = 5
		}
		if c.MaxDelaySec <= c.MinDelaySec {
			c.MaxDelaySec = 20
		}
	default:
		c.Intensity = "medium"
		if c.MinDelaySec <= 0 {
			c.MinDelaySec = 12
		}
		if c.MaxDelaySec <= c.MinDelaySec {
			c.MaxDelaySec = 40
		}
	}
	if c.MinDelaySec < 3 {
		c.MinDelaySec = 3
	}
	if c.MaxDelaySec > 300 {
		c.MaxDelaySec = 300
	}
	if c.MaxDelaySec < c.MinDelaySec {
		c.MaxDelaySec = c.MinDelaySec + 5
	}
	if c.RouteVia != "tor" && c.RouteVia != "vpn" {
		c.RouteVia = "auto"
	}
	return c
}

func newDecoyManager(dir string, srv *webServer) *decoyManager {
	dm := &decoyManager{
		cfgPath: filepath.Join(filepath.Dir(dir), "decoy.json"),
		srv:     srv,
		stopCh:  make(chan struct{}),
		cfg: decoyConfig{
			Enabled:     false,
			Intensity:   "medium",
			RouteVia:    "auto",
			MinDelaySec: 12,
			MaxDelaySec: 40,
		},
	}
	var loaded decoyConfig
	if readJSON(dm.cfgPath, &loaded) == nil {
		dm.cfg = normalizeDecoyConfig(loaded)
	}
	dm.startLoop()
	return dm
}

func (dm *decoyManager) Close() {
	dm.once.Do(func() { close(dm.stopCh) })
}

func (dm *decoyManager) pickProxy() (proxyURL string, label string, ok bool) {
	dm.mu.RLock()
	via := dm.cfg.RouteVia
	dm.mu.RUnlock()

	torOpen := func() bool {
		c, err := net.DialTimeout("tcp", "127.0.0.1:9050", 400*time.Millisecond)
		if err != nil {
			return false
		}
		_ = c.Close()
		return true
	}
	vpnOpen := func() bool {
		c, err := net.DialTimeout("tcp", "127.0.0.1:17890", 400*time.Millisecond)
		if err != nil {
			return false
		}
		_ = c.Close()
		return true
	}

	if via == "tor" || (via == "auto" && torOpen()) {
		if torOpen() {
			return "socks5://127.0.0.1:9050", "Tor SOCKS5 (:9050)", true
		}
	}
	if via == "vpn" || via == "auto" {
		if vpnOpen() {
			return "http://127.0.0.1:17890", "VPN Proxy (:17890)", true
		}
	}
	return "", "", false
}

// SendBurst generates a single randomized decoy HTTPS request strictly through the active VPN or Tor proxy.
// OPSEC rule: NEVER falls back to direct server IP if neither VPN nor Tor is active.
func (dm *decoyManager) SendBurst() (int64, string, error) {
	pURL, label, ok := dm.pickProxy()
	if !ok {
		err := errors.New("paused: no active VPN (:17890) or Tor (:9050) proxy (direct leak prevented)")
		dm.mu.Lock()
		dm.lastErr = err.Error()
		dm.mu.Unlock()
		return 0, "", err
	}
	parsed, err := url.Parse(pURL)
	if err != nil {
		return 0, "", err
	}
	cl := &http.Client{
		Timeout: 12 * time.Second,
		Transport: &http.Transport{
			Proxy:               http.ProxyURL(parsed),
			DisableKeepAlives:   true,
			TLSHandshakeTimeout: 8 * time.Second,
		},
	}
	target := decoyTargets[cryptoRandInt(0, len(decoyTargets)-1)]
	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; rv:128.0) Gecko/20100101 Firefox/128.0")
	req.Header.Set("Accept", "*/*")

	resp, err := cl.Do(req)
	if err != nil {
		dm.mu.Lock()
		dm.lastErr = err.Error()
		dm.mu.Unlock()
		return 0, label, err
	}
	defer resp.Body.Close()
	n, _ := io.Copy(io.Discard, io.LimitReader(resp.Body, 256*1024))

	dm.mu.Lock()
	dm.burstsSent++
	dm.bytesGen += n + 512
	dm.lastBurstAt = time.Now().Format("15:04:05")
	dm.lastRoute = label
	dm.lastErr = ""
	dm.mu.Unlock()
	return n + 512, label, nil
}

func (dm *decoyManager) startLoop() {
	go func() {
		for {
			dm.mu.RLock()
			enabled := dm.cfg.Enabled
			minS := dm.cfg.MinDelaySec
			maxS := dm.cfg.MaxDelaySec
			dm.mu.RUnlock()

			waitSec := 5
			if enabled {
				waitSec = cryptoRandInt(minS, maxS)
			}
			select {
			case <-dm.stopCh:
				return
			case <-time.After(time.Duration(waitSec) * time.Second):
				dm.mu.RLock()
				stillOn := dm.cfg.Enabled
				dm.mu.RUnlock()
				if stillOn {
					_, _, _ = dm.SendBurst()
				}
			}
		}
	}()
}

func (dm *decoyManager) Save(next decoyConfig) error {
	next = normalizeDecoyConfig(next)
	dm.mu.Lock()
	dm.cfg = next
	if !next.Enabled {
		dm.lastErr = ""
	}
	err := writeJSON(dm.cfgPath, dm.cfg)
	_ = os.Chmod(dm.cfgPath, 0600)
	dm.mu.Unlock()
	return err
}

func (dm *decoyManager) Status() decoyStatusDTO {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return decoyStatusDTO{
		Config:         dm.cfg,
		Running:        dm.cfg.Enabled,
		BurstsSent:     dm.burstsSent,
		BytesGenerated: dm.bytesGen,
		LastBurstAt:    dm.lastBurstAt,
		LastRoute:      dm.lastRoute,
		LastErr:        dm.lastErr,
	}
}

func (s *webServer) registerDecoyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/opsec/decoy", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, s.decoy.Status())
	}))

	mux.HandleFunc("POST /api/opsec/decoy/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req decoyConfig
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if err := s.decoy.Save(req); err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "decoy_save", "ok", req.Intensity)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "status": s.decoy.Status()})
	}))

	mux.HandleFunc("POST /api/opsec/decoy/burst", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		n, route, err := s.decoy.SendBurst()
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "bytes": n, "route": route, "status": s.decoy.Status()})
	}))
}
