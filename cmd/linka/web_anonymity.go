package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type anonConfig struct {
	RotateEnabled    bool     `json:"rotate_enabled"`
	RotateIntervalM  int      `json:"rotate_interval_min"` // 5..1440
	RotatePool       []string `json:"rotate_pool"`         // blank = all non-hidden profiles
	DoHProvider      string   `json:"doh_provider"`        // cloudflare | quad9 | mullvad
	BlockQUIC        bool     `json:"block_quic"`          // block UDP/443 QUIC leaks
	BlockWebRTCSTUN  bool     `json:"block_webrtc_stun"`   // block UDP 3478,5349,19302
	ForceIPv4Only    bool     `json:"force_ipv4_only"`     // prevent IPv6 DNS/route leaks
	AutoAlertOnDrop  bool     `json:"auto_alert_on_drop"`  // alert if VPN drops unexpectedly
	LastRotatedAt    string   `json:"last_rotated_at,omitempty"`
	LastRotatedTo    string   `json:"last_rotated_to,omitempty"`
	RotationCount    int      `json:"rotation_count"`
}

type anonCheck struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"` // ok | warn | fail
	Detail string `json:"detail"`
}

type anonManager struct {
	mu          sync.RWMutex
	dir         string
	path        string
	overlayPath string
	cfg         anonConfig
	srv         *webServer
	stop        chan struct{}
	lastRotate  time.Time
	wasVPNUp    bool
}

func newAnonManager(dir string, srv *webServer) *anonManager {
	root := filepath.Dir(dir)
	am := &anonManager{
		dir:         dir,
		path:        filepath.Join(root, "opsec-anon.json"),
		overlayPath: filepath.Join(dir, "anon-overlay.json"),
		srv:         srv,
		stop:        make(chan struct{}),
		cfg: anonConfig{
			RotateEnabled:   false,
			RotateIntervalM: 30,
			DoHProvider:     "mullvad",
			BlockQUIC:       true,
			BlockWebRTCSTUN: true,
			ForceIPv4Only:   true,
			AutoAlertOnDrop: true,
		},
	}
	var loaded anonConfig
	if readJSON(am.path, &loaded) == nil {
		if loaded.RotateIntervalM < 5 {
			loaded.RotateIntervalM = 30
		}
		if loaded.DoHProvider == "" {
			loaded.DoHProvider = "mullvad"
		}
		am.cfg = loaded
	}
	go am.loop()
	return am
}

func (am *anonManager) Close() {
	select {
	case <-am.stop:
	default:
		close(am.stop)
	}
}

func (am *anonManager) Save(next anonConfig) error {
	if next.RotateIntervalM < 5 {
		next.RotateIntervalM = 5
	}
	if next.RotateIntervalM > 1440 {
		next.RotateIntervalM = 1440
	}
	switch next.DoHProvider {
	case "cloudflare", "quad9", "mullvad":
	default:
		next.DoHProvider = "mullvad"
	}
	am.mu.Lock()
	next.LastRotatedAt = am.cfg.LastRotatedAt
	next.LastRotatedTo = am.cfg.LastRotatedTo
	next.RotationCount = am.cfg.RotationCount
	am.cfg = next
	err := writeJSON(am.path, am.cfg)
	am.mu.Unlock()
	if err == nil {
		_ = os.Chmod(am.path, 0600)
		_, _ = am.CompileOverlay()
	}
	return err
}

func (am *anonManager) Get() anonConfig {
	am.mu.RLock()
	defer am.mu.RUnlock()
	cp := am.cfg
	cp.RotatePool = append([]string{}, am.cfg.RotatePool...)
	return cp
}

func (am *anonManager) CompileOverlay() (string, error) {
	cfg := am.Get()
	dohURL := "https://dns.mullvad.net/dns-query"
	switch cfg.DoHProvider {
	case "cloudflare":
		dohURL = "https://1.1.1.1/dns-query"
	case "quad9":
		dohURL = "https://9.9.9.9/dns-query"
	}
	strategy := "prefer_ipv4"
	if cfg.ForceIPv4Only {
		strategy = "ipv4_only"
	}
	rules := []map[string]any{}
	if cfg.BlockQUIC {
		rules = append(rules, map[string]any{
			"network": "udp",
			"port":    []int{443},
			"action":  "reject",
		})
	}
	if cfg.BlockWebRTCSTUN {
		rules = append(rules, map[string]any{
			"network": "udp",
			"port":    []int{3478, 3479, 5349, 19302, 19305},
			"action":  "reject",
		})
	}
	overlay := map[string]any{
		"dns": map[string]any{
			"servers": []map[string]any{
				{
					"tag":              "anon-doh",
					"address":          dohURL,
					"address_strategy": strategy,
					"strategy":         strategy,
				},
			},
			"final":    "anon-doh",
			"strategy": strategy,
		},
		"route": map[string]any{
			"rules": rules,
		},
	}
	b, err := json.MarshalIndent(overlay, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(am.overlayPath, b, 0600); err != nil {
		return "", err
	}
	return am.overlayPath, nil
}

func (am *anonManager) RotateNow() (string, error) {
	smp := read(am.dir, false)().(sample)
	cfg := am.Get()

	candidates := []string{}
	poolSet := map[string]bool{}
	for _, p := range cfg.RotatePool {
		if strings.TrimSpace(p) != "" {
			poolSet[strings.TrimSpace(p)] = true
		}
	}
	for _, it := range smp.items {
		if it.name == smp.active {
			continue
		}
		if len(poolSet) > 0 && !poolSet[it.name] {
			continue
		}
		candidates = append(candidates, it.name)
	}
	if len(candidates) == 0 {
		return "", errors.New("no alternate VPN profile available to rotate to")
	}

	var rb [4]byte
	_, _ = rand.Read(rb[:])
	idx := int(uint32(rb[0])<<24|uint32(rb[1])<<16|uint32(rb[2])<<8|uint32(rb[3])) % len(candidates)
	if idx < 0 {
		idx = -idx
	}
	nextProf := candidates[idx]

	if am.srv != nil {
		if out, err := am.srv.execSelf("", "connect", nextProf); err != nil {
			return "", fmt.Errorf("rotate to %s failed: %s", nextProf, out)
		}
		// Invalidate cached IP identity
		am.srv.idCache.mu.Lock()
		am.srv.idCache.at = time.Time{}
		am.srv.idCache.mu.Unlock()
	}

	am.mu.Lock()
	am.lastRotate = time.Now()
	am.cfg.LastRotatedAt = am.lastRotate.Format("2006-01-02 15:04:05")
	am.cfg.LastRotatedTo = nextProf
	am.cfg.RotationCount++
	_ = writeJSON(am.path, am.cfg)
	am.mu.Unlock()

	if am.srv != nil && am.srv.alerts != nil {
		am.srv.alerts.NotifyAsync("vpn", "Identity Rotated", "Switched VPN exit to profile: "+nextProf)
	}
	return nextProf, nil
}

func (am *anonManager) loop() {
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-am.stop:
			return
		case <-tick.C:
			cfg := am.Get()
			smp := read(am.dir, false)().(sample)
			vpnUp := smp.state == "active"

			// Unexpected VPN drop alert
			am.mu.Lock()
			prevUp := am.wasVPNUp
			am.wasVPNUp = vpnUp
			lastRot := am.lastRotate
			am.mu.Unlock()

			if prevUp && !vpnUp && cfg.AutoAlertOnDrop && am.srv != nil && am.srv.alerts != nil {
				am.srv.alerts.NotifyAsync("panic", "VPN Tunnel Dropped Unexpectedly", "linka.service transitioned from active to "+smp.state)
			}

			// Scheduled Identity Rotation
			if cfg.RotateEnabled && vpnUp {
				iv := time.Duration(max(5, cfg.RotateIntervalM)) * time.Minute
				if lastRot.IsZero() {
					am.mu.Lock()
					am.lastRotate = time.Now()
					am.mu.Unlock()
				} else if time.Since(lastRot) >= iv {
					_, _ = am.RotateNow()
				}
			}
		}
	}
}

func generateRandomMAC() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	// Unicast (bit 0 = 0), locally administered (bit 1 = 1)
	b[0] = (b[0] & 0xfe) | 0x02
	return fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", b[0], b[1], b[2], b[3], b[4], b[5])
}

func readNICMAC(iface string) (current, permanent string) {
	if iface == "" {
		return "", ""
	}
	if b, err := os.ReadFile("/sys/class/net/" + iface + "/address"); err == nil {
		current = strings.TrimSpace(string(b))
	}
	if out, err := exec.Command("ethtool", "-P", iface).Output(); err == nil {
		if _, v, ok := strings.Cut(string(out), ":"); ok {
			permanent = strings.TrimSpace(v)
		}
	}
	return current, permanent
}

func (am *anonManager) RunDeepAudit() (int, []anonCheck, map[string]any) {
	smp := read(am.dir, false)().(sample)
	cfg := am.Get()
	checks := []anonCheck{}
	score := 100

	// 1. VPN Tunnel Active & TUN Mode
	if smp.state == "active" {
		if smp.tun {
			checks = append(checks, anonCheck{"vpn", "VPN Tunnel & Full-Device TUN", "ok", "Active (" + smp.active + ") with TUN linka0"})
		} else {
			score -= 15
			checks = append(checks, anonCheck{"vpn", "VPN Tunnel & Full-Device TUN", "warn", "Active (" + smp.active + ") in proxy-only mode (non-proxy apps bypass VPN)"})
		}
	} else {
		score -= 30
		checks = append(checks, anonCheck{"vpn", "VPN Tunnel & Full-Device TUN", "fail", "VPN is currently OFFLINE — real IP exposed"})
	}

	// 2. IPv6 Leak Check (kernel sysctl + global IPv6 addresses)
	v6Disabled := false
	if b, err := os.ReadFile("/proc/sys/net/ipv6/conf/all/disable_ipv6"); err == nil && strings.TrimSpace(string(b)) == "1" {
		v6Disabled = true
	}
	globalV6 := []string{}
	if ifaces, err := net.Interfaces(); err == nil {
		for _, ifc := range ifaces {
			if ifc.Flags&net.FlagLoopback != 0 || ifc.Flags&net.FlagUp == 0 {
				continue
			}
			addrs, _ := ifc.Addrs()
			for _, a := range addrs {
				if ipNet, ok := a.(*net.IPNet); ok && ipNet.IP.To4() == nil && ipNet.IP.IsGlobalUnicast() {
					globalV6 = append(globalV6, ifc.Name+":"+ipNet.IP.String())
				}
			}
		}
	}
	if v6Disabled || len(globalV6) == 0 {
		checks = append(checks, anonCheck{"ipv6", "IPv6 Leak Surface", "ok", "No global IPv6 egress addresses detected"})
	} else {
		score -= 15
		checks = append(checks, anonCheck{"ipv6", "IPv6 Leak Surface", "fail", "Global IPv6 active: " + strings.Join(globalV6, ", ")})
	}

	// 3. DNS Privacy & Encrypted DoH Overlay
	_, ovErr := os.Stat(am.overlayPath)
	if ovErr == nil && cfg.BlockWebRTCSTUN && cfg.BlockQUIC {
		checks = append(checks, anonCheck{"dns_dpi", "Encrypted DoH + Anti-WebRTC/QUIC", "ok", "Compiled (" + cfg.DoHProvider + " DoH · QUIC & STUN blocked)"})
	} else {
		score -= 15
		checks = append(checks, anonCheck{"dns_dpi", "Encrypted DoH + Anti-WebRTC/QUIC", "warn", "Apply Anonymity Hardening overlay to block WebRTC STUN & QUIC leaks"})
	}

	// 4. Kill Switch (nftables)
	ksOn := false
	if out, err := exec.Command("nft", "list", "table", "inet", "linka_killswitch").CombinedOutput(); err == nil && strings.Contains(string(out), "linka_killswitch") {
		ksOn = true
	}
	if ksOn {
		checks = append(checks, anonCheck{"killswitch", "Firewall Kill Switch (nftables)", "ok", "Armed — blocks all traffic if VPN drops"})
	} else {
		score -= 15
		checks = append(checks, anonCheck{"killswitch", "Firewall Kill Switch (nftables)", "warn", "Not armed in kernel nftables"})
	}

	// 5. MAC Address & Host Fingerprint
	iface := ""
	if am.srv != nil && am.srv.tel != nil {
		iface = am.srv.tel.Snapshot().PrimaryIface
	}
	curMAC, permMAC := readNICMAC(iface)
	if curMAC != "" && permMAC != "" && !strings.EqualFold(curMAC, permMAC) {
		checks = append(checks, anonCheck{"mac", "NIC Hardware MAC Spoofing", "ok", iface + " randomized (" + curMAC + ")"})
	} else if curMAC != "" {
		score -= 10
		checks = append(checks, anonCheck{"mac", "NIC Hardware MAC Spoofing", "warn", iface + " using hardware MAC (" + curMAC + ")"})
	}

	// 6. Identity Rotation
	if cfg.RotateEnabled {
		checks = append(checks, anonCheck{"rotate", "Auto Identity Rotation", "ok", fmt.Sprintf("Active every %dm (%d rotations)", cfg.RotateIntervalM, cfg.RotationCount)})
	} else {
		score -= 10
		checks = append(checks, anonCheck{"rotate", "Auto Identity Rotation", "warn", "Disabled — exit IP remains static"})
	}

	if score < 0 {
		score = 0
	}

	hostName, _ := os.Hostname()
	tz := time.Now().Format("MST -0700")
	meta := map[string]any{
		"primary_iface": iface,
		"current_mac":   curMAC,
		"permanent_mac": permMAC,
		"hostname":      hostName,
		"timezone":      tz,
		"overlay_path":  am.overlayPath,
		"overlay_ready": ovErr == nil,
	}
	return score, checks, meta
}

func (s *webServer) registerAnonymityRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/opsec/anon", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		score, checks, meta := s.anon.RunDeepAudit()
		writeJSONResp(w, http.StatusOK, map[string]any{
			"score":  score,
			"checks": checks,
			"config": s.anon.Get(),
			"meta":   meta,
		})
	}))

	mux.HandleFunc("POST /api/opsec/anon/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req anonConfig
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if err := s.anon.Save(req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "anon_config_save", "ok", fmt.Sprintf("rotate=%t(%dm) doh=%s quic_blk=%t stun_blk=%t", req.RotateEnabled, req.RotateIntervalM, req.DoHProvider, req.BlockQUIC, req.BlockWebRTCSTUN))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "overlay_path": s.anon.overlayPath})
	}))

	mux.HandleFunc("POST /api/opsec/anon/rotate", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		nextProf, err := s.anon.RotateNow()
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "anon_identity_rotate", "ok", nextProf)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "profile": nextProf})
	}))

	mux.HandleFunc("POST /api/opsec/anon/mac", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		iface := ""
		if s.tel != nil {
			iface = s.tel.Snapshot().PrimaryIface
		}
		if iface == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "no primary NIC detected"})
			return
		}
		newMAC := generateRandomMAC()
		cmdStr := fmt.Sprintf("sudo ip link set %s down && sudo ip link set %s address %s && sudo ip link set %s up", iface, iface, newMAC, iface)
		s.auth.Audit(clientIPKey(r), sess.Username, "anon_mac_generate", "ok", iface+" -> "+newMAC)
		writeJSONResp(w, http.StatusOK, map[string]any{
			"ok":      true,
			"iface":   iface,
			"new_mac": newMAC,
			"command": cmdStr,
		})
	}))

	mux.HandleFunc("POST /api/opsec/anon/wipe", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			DisconnectVPN bool `json:"disconnect_vpn"`
		}
		_ = readJSONBody(r, &req)

		// 1. Clear web audit log
		_ = os.WriteFile(filepath.Join(filepath.Dir(s.dir), "web-audit.jsonl"), []byte{}, 0600)
		// 2. Clear DNS query logs
		if s.dns != nil {
			s.dns.logMu.Lock()
			s.dns.logs = nil
			s.dns.logMu.Unlock()
		}
		// 3. Clear all hosted site access logs
		if s.sites != nil {
			s.sites.mu.RLock()
			for _, rt := range s.sites.running {
				rt.logMu.Lock()
				rt.logs = nil
				rt.logMu.Unlock()
			}
			s.sites.mu.RUnlock()
		}
		// 4. Clear IP identity cache
		s.idCache.mu.Lock()
		s.idCache.system = location{}
		s.idCache.proxy = location{}
		s.idCache.at = time.Time{}
		s.idCache.mu.Unlock()

		if req.DisconnectVPN {
			_, _ = s.execSelf("", "disconnect")
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": "Zero-Trace wipe completed (audit, DNS, site logs & IP cache cleared)"})
	}))
}
