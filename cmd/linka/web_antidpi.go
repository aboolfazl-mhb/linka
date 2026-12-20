package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type antiDPIConfig struct {
	Enabled         bool `json:"enabled"`
	CheckIntervalS  int  `json:"check_interval_sec"`
	LatencySpikeMS  int  `json:"latency_spike_ms"`
	AutoHealChain   bool `json:"auto_heal_chain"`
	AutoRotatePort  bool `json:"auto_rotate_port"`
	AutoTorFallback bool `json:"auto_tor_fallback"`
}

type antiDPIEvent struct {
	At          string `json:"at"`
	Kind        string `json:"kind"` // ok, dpi_block, high_latency, chain_heal, port_hop, tor_fallback
	Detail      string `json:"detail"`
	ActionTaken string `json:"action_taken,omitempty"`
}

type antiDPIStatusDTO struct {
	Config       antiDPIConfig  `json:"config"`
	LastCheckAt  string         `json:"last_check_at,omitempty"`
	ProxyOK      bool           `json:"proxy_ok"`
	ProxyMS      int64          `json:"proxy_ms"`
	RealitySNIOK bool           `json:"reality_sni_ok"`
	TorReady     bool           `json:"tor_ready"`
	HealthState  string         `json:"health_state"` // healthy, degraded, healing
	Events       []antiDPIEvent `json:"events"`
}

var realitySafePorts = []int{8443, 2053, 2083, 2087, 2096, 4443}

type antiDPIManager struct {
	mu           sync.RWMutex
	cfgPath      string
	cfg          antiDPIConfig
	srv          *webServer
	lastCheckAt  string
	proxyOK      bool
	proxyMS      int64
	realitySNIOK bool
	torReady     bool
	healthState  string
	events       []antiDPIEvent
	stopCh       chan struct{}
	once         sync.Once
}

func newAntiDPIManager(dir string, srv *webServer) *antiDPIManager {
	am := &antiDPIManager{
		cfgPath:     filepath.Join(filepath.Dir(dir), "antidpi.json"),
		srv:         srv,
		healthState: "healthy",
		events:      []antiDPIEvent{},
		stopCh:      make(chan struct{}),
		cfg: antiDPIConfig{
			Enabled:         true,
			CheckIntervalS:  45,
			LatencySpikeMS:  1800,
			AutoHealChain:   true,
			AutoRotatePort:  false,
			AutoTorFallback: true,
		},
	}
	var loaded antiDPIConfig
	if readJSON(am.cfgPath, &loaded) == nil {
		if loaded.CheckIntervalS < 15 {
			loaded.CheckIntervalS = 45
		}
		if loaded.LatencySpikeMS < 300 {
			loaded.LatencySpikeMS = 1800
		}
		am.cfg = loaded
	}
	am.startLoop()
	return am
}

func (am *antiDPIManager) Close() {
	am.once.Do(func() { close(am.stopCh) })
}

func (am *antiDPIManager) addEventLocked(kind, detail, action string) {
	ev := antiDPIEvent{
		At:          time.Now().Format("15:04:05"),
		Kind:        kind,
		Detail:      detail,
		ActionTaken: action,
	}
	am.events = append([]antiDPIEvent{ev}, am.events...)
	if len(am.events) > 40 {
		am.events = am.events[:40]
	}
}

func probeHTTPViaProxy(proxyAddr string, timeout time.Duration) (int64, error) {
	u, err := url.Parse(proxyAddr)
	if err != nil {
		return -1, err
	}
	cl := &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			Proxy:               http.ProxyURL(u),
			DisableKeepAlives:   true,
			TLSHandshakeTimeout: timeout,
		},
	}
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "https://www.gstatic.com/generate_204", nil)
	start := time.Now()
	resp, err := cl.Do(req)
	ms := time.Since(start).Milliseconds()
	if err != nil {
		return -1, err
	}
	resp.Body.Close()
	if resp.StatusCode != 204 && resp.StatusCode != 200 {
		return ms, fmt.Errorf("unexpected HTTP %d", resp.StatusCode)
	}
	if ms < 1 {
		ms = 1
	}
	return ms, nil
}

func (am *antiDPIManager) RunProbe() antiDPIStatusDTO {
	am.mu.RLock()
	cfg := am.cfg
	srv := am.srv
	am.mu.RUnlock()

	var proxyOK bool
	var proxyMS int64 = -1
	var realitySNIOK = true
	var torReady bool
	state := "healthy"

	// 1. Check active sing-box proxy tunnel if VPN is active
	if srv != nil {
		smp := read(srv.dir, false)().(sample)
		if smp.state == "active" {
			ms, err := probeHTTPViaProxy("http://127.0.0.1:17890", 6*time.Second)
			if err == nil {
				proxyOK = true
				proxyMS = ms
				if int(ms) > cfg.LatencySpikeMS {
					state = "degraded"
					am.mu.Lock()
					am.addEventLocked("high_latency", fmt.Sprintf("Tunnel RTT %dms exceeded threshold %dms", ms, cfg.LatencySpikeMS), "monitoring")
					am.mu.Unlock()
				}
			} else {
				state = "healing"
				action := "logged only"
				if cfg.AutoHealChain && srv.chains != nil {
					if ac := srv.chains.FindByProfile(smp.active); ac != nil {
						if healed, evs, _, herr := srv.chains.HealChain(ac.ID, srv); herr == nil && healed && len(evs) > 0 {
							action = fmt.Sprintf("healed Hop%d -> %s (%dms)", evs[0].HopIndex, evs[0].NewHop, evs[0].NewPingMS)
						}
					}
				}
				am.mu.Lock()
				am.addEventLocked("dpi_block", "Active tunnel probe failed: "+err.Error(), action)
				am.mu.Unlock()
				if srv.alerts != nil {
					srv.alerts.NotifyAsync("antidpi", "Anti-DPI Tunnel Alert", fmt.Sprintf("Probe failed (%v) -> %s", err, action))
				}
			}
		} else {
			proxyOK = true
			proxyMS = 0
		}

		// 2. Check VLESS+Reality SNI handshake reachability
		if srv.reality != nil {
			rst := srv.reality.Status()
			if rst.Running {
				if _, err := tcpProbeHostPort(rst.SNI, 443, 4*time.Second); err != nil {
					realitySNIOK = false
					state = "degraded"
					action := "SNI unreachable"
					if cfg.AutoRotatePort {
						nextPort := realitySafePorts[0]
						for i, p := range realitySafePorts {
							if p == rst.ListenPort {
								nextPort = realitySafePorts[(i+1)%len(realitySafePorts)]
								break
							}
						}
						if srv.reality.Save(true, nextPort, rst.ServerHost, rst.SNI, rst.ExitMode) == nil {
							action = fmt.Sprintf("rotated Reality port %d -> %d", rst.ListenPort, nextPort)
						}
					}
					am.mu.Lock()
					am.addEventLocked("port_hop", "Reality SNI "+rst.SNI+":443 probe failed", action)
					am.mu.Unlock()
				}
			}
		}

		// 3. Check Tor Bootstrap
		if srv.tor != nil {
			tst := srv.tor.Status()
			torReady = tst.Running && tst.Bootstrap >= 100
			if tst.Running && tst.Bootstrap < 100 && cfg.AutoTorFallback {
				state = "degraded"
			}
		}
	}

	am.mu.Lock()
	am.lastCheckAt = time.Now().Format("15:04:05")
	am.proxyOK = proxyOK
	am.proxyMS = proxyMS
	am.realitySNIOK = realitySNIOK
	am.torReady = torReady
	am.healthState = state
	am.mu.Unlock()
	return am.Status()
}

func (am *antiDPIManager) startLoop() {
	go func() {
		for {
			am.mu.RLock()
			en := am.cfg.Enabled
			iv := am.cfg.CheckIntervalS
			am.mu.RUnlock()
			if iv < 15 {
				iv = 45
			}
			select {
			case <-am.stopCh:
				return
			case <-time.After(time.Duration(iv) * time.Second):
				if en {
					am.RunProbe()
				}
			}
		}
	}()
}

func (am *antiDPIManager) Save(next antiDPIConfig) error {
	if next.CheckIntervalS < 15 {
		next.CheckIntervalS = 15
	}
	if next.CheckIntervalS > 600 {
		next.CheckIntervalS = 600
	}
	if next.LatencySpikeMS < 300 {
		next.LatencySpikeMS = 300
	}
	am.mu.Lock()
	am.cfg = next
	err := writeJSON(am.cfgPath, am.cfg)
	_ = os.Chmod(am.cfgPath, 0600)
	am.mu.Unlock()
	return err
}

func (am *antiDPIManager) Status() antiDPIStatusDTO {
	am.mu.RLock()
	defer am.mu.RUnlock()
	evs := make([]antiDPIEvent, len(am.events))
	copy(evs, am.events)
	return antiDPIStatusDTO{
		Config:       am.cfg,
		LastCheckAt:  am.lastCheckAt,
		ProxyOK:      am.proxyOK,
		ProxyMS:      am.proxyMS,
		RealitySNIOK: am.realitySNIOK,
		TorReady:     am.torReady,
		HealthState:  am.healthState,
		Events:       evs,
	}
}

func (s *webServer) registerAntiDPIRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/opsec/antidpi", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, s.antidpi.Status())
	}))

	mux.HandleFunc("POST /api/opsec/antidpi/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req antiDPIConfig
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if err := s.antidpi.Save(req); err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "antidpi_save", "ok", fmt.Sprintf("enabled=%t heal=%t", req.Enabled, req.AutoHealChain))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "status": s.antidpi.Status()})
	}))

	mux.HandleFunc("POST /api/opsec/antidpi/probe", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		st := s.antidpi.RunProbe()
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "status": st})
	}))
}
