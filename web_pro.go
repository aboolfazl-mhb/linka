package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// --- 1. SPLIT-TUNNELING & SMART FILTERING ---
type splitRule struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`   // domain, domain_suffix, ip_cidr
	Value  string `json:"value"`
	Action string `json:"action"` // proxy, direct, block
	Note   string `json:"note"`
}

type splitConfig struct {
	AdBlock   bool        `json:"adblock"`
	BypassLAN bool        `json:"bypass_lan"`
	BypassIR  bool        `json:"bypass_ir"`
	Rules     []splitRule `json:"rules"`
}

func splitConfigPath(dir string) string {
	return filepath.Join(filepath.Dir(dir), "split-rules.json")
}

func loadSplitConfig(dir string) splitConfig {
	cfg := splitConfig{BypassLAN: true}
	_ = readJSON(splitConfigPath(dir), &cfg)
	if cfg.Rules == nil {
		cfg.Rules = []splitRule{}
	}
	return cfg
}

func compileSplitOverlay(dir string, cfg splitConfig) (string, error) {
	rules := []map[string]any{}
	if cfg.BypassLAN {
		rules = append(rules, map[string]any{"ip_is_private": true, "outbound": "direct"})
	}
	if cfg.AdBlock {
		rules = append(rules, map[string]any{
			"domain_suffix": []string{"doubleclick.net", "googlesyndication.com", "googleadservices.com", "adservice.google.com", "analytics.google.com"},
			"action":        "reject",
		})
	}
	if cfg.BypassIR {
		rules = append(rules, map[string]any{"domain_suffix": []string{".ir"}, "outbound": "direct"})
	}
	for _, r := range cfg.Rules {
		val := strings.TrimSpace(r.Value)
		if val == "" {
			continue
		}
		entry := map[string]any{}
		switch r.Kind {
		case "domain":
			entry["domain"] = []string{val}
		case "domain_suffix":
			entry["domain_suffix"] = []string{val}
		case "ip_cidr":
			entry["ip_cidr"] = []string{val}
		default:
			continue
		}
		switch r.Action {
		case "direct":
			entry["outbound"] = "direct"
		case "block":
			entry["action"] = "reject"
		default:
			entry["outbound"] = "proxy"
		}
		rules = append(rules, entry)
	}
	overlay := map[string]any{
		"route": map[string]any{
			"rules": rules,
		},
	}
	outPath := filepath.Join(filepath.Dir(dir), "split-route.json")
	if err := writeJSON(outPath, overlay); err != nil {
		return "", err
	}
	return outPath, nil
}

// --- 2. KILL SWITCH (nftables) & LEAK CHECK ---
func killSwitchRuleset(vpnServerIP string) string {
	var b strings.Builder
	b.WriteString("table inet linka_killswitch {\n")
	b.WriteString("  chain output {\n")
	b.WriteString("    type filter hook output priority 0; policy drop;\n")
	b.WriteString("    oifname \"lo\" accept\n")
	b.WriteString("    oifname \"linka0\" accept\n")
	b.WriteString("    ct state established,related accept\n")
	b.WriteString("    ip daddr { 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16 } accept\n")
	if vpnServerIP != "" {
		fmt.Fprintf(&b, "    ip daddr %s accept\n", vpnServerIP)
	}
	b.WriteString("    udp dport { 67, 68 } accept\n")
	b.WriteString("  }\n")
	b.WriteString("}\n")
	return b.String()
}

func killSwitchActive() bool {
	return exec.Command("nft", "list", "table", "inet", "linka_killswitch").Run() == nil
}

func activeServerHost(dir, active string) string {
	if !validName.MatchString(active) {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(dir, active+".json"))
	if err != nil {
		return ""
	}
	var cfg struct {
		Outbounds []struct {
			Server string `json:"server"`
		} `json:"outbounds"`
	}
	if json.Unmarshal(raw, &cfg) == nil && len(cfg.Outbounds) > 0 {
		return cfg.Outbounds[0].Server
	}
	return ""
}

func qrSVG(content string) string {
	cmd := exec.Command("/usr/bin/qrencode", "-t", "SVG", "-m", "2", "--inline", "-o", "-")
	cmd.Stdin = strings.NewReader(content)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return string(out)
}

// --- 5. COMPOSITE MULTI-PROXY (URLTest / Multi-Hop Chain) ---
func composeProfile(dir, name, mode string, profileNames []string) error {
	name = strings.TrimSpace(name)
	if !validName.MatchString(name) {
		return errors.New("profile name must use letters, numbers, - or _")
	}
	if len(profileNames) < 2 {
		return errors.New("select at least 2 profiles")
	}
	if mode == "chain" && len(profileNames) != 2 {
		return errors.New("Multi-Hop Chain requires exactly 2 profiles (Entry + Exit)")
	}
	if mode != "urltest" && mode != "chain" {
		return errors.New("mode must be urltest or chain")
	}

	var outbounds []map[string]any
	var tags []string
	for i, pid := range profileNames {
		if !validName.MatchString(pid) {
			return fmt.Errorf("invalid profile %q", pid)
		}
		ob := eligible(dir, pid)
		if ob == nil {
			return fmt.Errorf("profile %q is not an eligible proxy outbound", pid)
		}
		tag := fmt.Sprintf("node-%d-%s", i+1, pid)
		ob["tag"] = tag
		outbounds = append(outbounds, ob)
		tags = append(tags, tag)
	}

	var mainOutbounds []map[string]any
	if mode == "urltest" {
		selector := map[string]any{
			"type":      "urltest",
			"tag":       "proxy",
			"outbounds": tags,
			"url":       "https://www.gstatic.com/generate_204",
			"interval":  "3m",
			"tolerance": 50,
		}
		mainOutbounds = append([]map[string]any{selector}, outbounds...)
	} else {
		// Multi-Hop Chain: exit outbound detours through entry outbound
		entry := outbounds[0]
		exit := outbounds[1]
		entry["tag"] = "hop-entry"
		exit["tag"] = "proxy"
		exit["detour"] = "hop-entry"
		mainOutbounds = []map[string]any{exit, entry}
	}
	mainOutbounds = append(mainOutbounds, map[string]any{"type": "direct", "tag": "direct"})

	doc := map[string]any{
		"log": map[string]any{"level": "info"},
		"inbounds": []map[string]any{{
			"type":        "mixed",
			"tag":         "mixed-in",
			"listen":      "127.0.0.1",
			"listen_port": 17890,
		}},
		"outbounds": mainOutbounds,
	}

	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".compose-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	_, wErr := tmp.Write(raw)
	cErr := tmp.Close()
	if wErr != nil || cErr != nil {
		os.Remove(tmpName)
		return errors.New("failed writing composite config")
	}
	if out, err := exec.Command("sing-box", "check", "-c", tmpName).CombinedOutput(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("sing-box validation failed: %s", strings.TrimSpace(string(out)))
	}
	dest := filepath.Join(dir, name+".json")
	if err := os.Chmod(tmpName, 0600); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, dest); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}

func (s *webServer) registerProRoutes(mux *http.ServeMux) {
	// --- 2FA & API KEYS ---
	mux.HandleFunc("GET /api/auth/2fa/status", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, map[string]any{"enabled": s.auth.TOTPEnabled()})
	}))

	mux.HandleFunc("POST /api/auth/2fa/setup", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		secret, uri := s.auth.SetupTOTP()
		writeJSONResp(w, http.StatusOK, map[string]any{
			"secret": secret,
			"uri":    uri,
			"qr_svg": qrSVG(uri),
		})
	}))

	mux.HandleFunc("POST /api/auth/2fa/enable", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Secret string `json:"secret"`
			Code   string `json:"code"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if err := s.auth.EnableTOTP(req.Secret, req.Code); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "totp_enabled", "ok", "2FA TOTP activated")
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/auth/2fa/disable", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Password string `json:"password"`
		}
		if err := readJSONBody(r, &req); err != nil || !s.auth.Verify(sess.Username, req.Password) {
			writeJSONResp(w, http.StatusUnauthorized, map[string]any{"error": "current password required"})
			return
		}
		if err := s.auth.DisableTOTP(); err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "totp_disabled", "warn", "2FA TOTP disabled")
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("GET /api/auth/keys", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, map[string]any{"keys": s.auth.ListAPIKeys()})
	}))

	mux.HandleFunc("POST /api/auth/keys/create", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Name string `json:"name"`
			Role string `json:"role"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		raw, meta, err := s.auth.CreateAPIKey(req.Name, req.Role)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "api_key_create", "ok", fmt.Sprintf("%s (%s)", meta.Name, meta.Role))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "key": raw, "meta": meta})
	}))

	mux.HandleFunc("POST /api/auth/keys/revoke", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID string `json:"id"`
		}
		if err := readJSONBody(r, &req); err != nil || req.ID == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid key id"})
			return
		}
		if err := s.auth.RevokeAPIKey(req.ID); err != nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "api_key_revoke", "warn", req.ID)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	// --- 1. SPLIT-TUNNELING ---
	mux.HandleFunc("GET /api/split", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		cfg := loadSplitConfig(s.dir)
		writeJSONResp(w, http.StatusOK, map[string]any{
			"config":       cfg,
			"overlay_path": filepath.Join(filepath.Dir(s.dir), "split-route.json"),
		})
	}))

	mux.HandleFunc("POST /api/split/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var cfg splitConfig
		if err := readJSONBody(r, &cfg); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid split config"})
			return
		}
		for i := range cfg.Rules {
			if cfg.Rules[i].ID == "" {
				cfg.Rules[i].ID = randomHex(4)
			}
		}
		if err := writeJSON(splitConfigPath(s.dir), cfg); err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		overlayPath, err := compileSplitOverlay(s.dir, cfg)
		if err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "split_rules_save", "ok", fmt.Sprintf("%d rules · adblock=%t ir=%t", len(cfg.Rules), cfg.AdBlock, cfg.BypassIR))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "overlay_path": overlayPath})
	}))

	// --- 2. KILL SWITCH & LEAK CHECK ---
	mux.HandleFunc("GET /api/opsec/leaks", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		smp := read(s.dir, false)().(sample)
		srvHost := activeServerHost(s.dir, smp.active)
		ksOn := killSwitchActive()
		ipv6Off := false
		if b, err := os.ReadFile("/proc/sys/net/ipv6/conf/all/disable_ipv6"); err == nil && strings.TrimSpace(string(b)) == "1" {
			ipv6Off = true
		}
		dnsServers := []string{}
		if b, err := os.ReadFile("/etc/resolv.conf"); err == nil {
			for _, ln := range strings.Split(string(b), "\n") {
				ln = strings.TrimSpace(ln)
				if strings.HasPrefix(ln, "nameserver ") {
					dnsServers = append(dnsServers, strings.TrimSpace(strings.TrimPrefix(ln, "nameserver ")))
				}
			}
		}
		ruleset := killSwitchRuleset(srvHost)
		ksFile := filepath.Join(filepath.Dir(s.dir), "killswitch.nft")
		_ = os.WriteFile(ksFile, []byte(ruleset), 0600)

		writeJSONResp(w, http.StatusOK, map[string]any{
			"killswitch_active": ksOn,
			"ipv6_disabled":     ipv6Off,
			"dns_servers":       dnsServers,
			"active_vpn_host":   srvHost,
			"ruleset_path":      ksFile,
			"ruleset":           ruleset,
		})
	}))

	mux.HandleFunc("POST /api/opsec/killswitch", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Enable bool `json:"enable"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		ksFile := filepath.Join(filepath.Dir(s.dir), "killswitch.nft")
		if req.Enable {
			smp := read(s.dir, false)().(sample)
			ruleset := killSwitchRuleset(activeServerHost(s.dir, smp.active))
			if err := os.WriteFile(ksFile, []byte(ruleset), 0600); err != nil {
				writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
				return
			}
			cmd := exec.Command("nft", "-f", ksFile)
			if out, err := cmd.CombinedOutput(); err != nil {
				s.auth.Audit(clientIPKey(r), sess.Username, "killswitch_enable", "warn", "requires CAP_NET_ADMIN / sudo")
				writeJSONResp(w, http.StatusForbidden, map[string]any{
					"error": fmt.Sprintf("nftables requires root privileges (%s). Run on server: sudo nft -f %s", strings.TrimSpace(string(out)), ksFile),
				})
				return
			}
			s.auth.Audit(clientIPKey(r), sess.Username, "killswitch_enable", "ok", "nftables table inet linka_killswitch loaded")
			writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "active": true})
			return
		}
		if out, err := exec.Command("nft", "delete", "table", "inet", "linka_killswitch").CombinedOutput(); err != nil {
			writeJSONResp(w, http.StatusForbidden, map[string]any{
				"error": fmt.Sprintf("cannot remove table (%s). Run: sudo nft delete table inet linka_killswitch", strings.TrimSpace(string(out))),
			})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "killswitch_disable", "warn", "nftables killswitch removed")
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "active": false})
	}))

	// --- 4. ACCESS CLIENT CONFIG EXPORT + WIREGUARD QR ---
	mux.HandleFunc("GET /api/access/client/export", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		if db == nil {
			writeJSONResp(w, http.StatusServiceUnavailable, map[string]any{"error": "store unavailable"})
			return
		}
		sid, _ := strconv.ParseInt(r.URL.Query().Get("server_id"), 10, 64)
		cid, _ := strconv.ParseInt(r.URL.Query().Get("client_id"), 10, 64)
		if sid <= 0 || cid <= 0 {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid server_id or client_id"})
			return
		}
		servers, _ := accessList(db)
		var srv *accessServer
		for i := range servers {
			if servers[i].ID == sid {
				srv = &servers[i]
				break
			}
		}
		if srv == nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "server not found"})
			return
		}
		clients, _ := accessClients(db, sid)
		var cli *reservation
		for i := range clients {
			if clients[i].ID == cid {
				cli = &clients[i]
				break
			}
		}
		if cli == nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "client not found"})
			return
		}

		host := strings.TrimSpace(r.URL.Query().Get("host"))
		if host == "" {
			host = primaryLANIPv4()
		}

		// Use LINKA's real PKI & WireGuard exporter (generates real <ca>, <cert>, <key>, <tls-crypt> or real WG keys)
		job := tcpJob{
			Action:  "export",
			Server:  *srv,
			Clients: clients,
			Client:  cli.ID,
			Host:    host,
		}
		if err := job.validate(); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		exportedPath, err := job.invoke()
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "export failed: " + err.Error()})
			return
		}
		rawConf, err := os.ReadFile(exportedPath)
		if err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		conf := string(rawConf)
		ext := ".ovpn"
		qr := ""
		if srv.Protocol == "WireGuard" {
			ext = ".conf"
			qr = qrSVG(conf)
		}
		writeJSONResp(w, http.StatusOK, map[string]any{
			"protocol": srv.Protocol,
			"filename": fmt.Sprintf("%s-%s%s", srv.Name, cli.Name, ext),
			"config":   conf,
			"qr_svg":   qr,
		})
	}))

	// Start / Stop Access Server listener directly from Web Panel
	mux.HandleFunc("POST /api/access/toggle", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		if db == nil {
			writeJSONResp(w, http.StatusServiceUnavailable, map[string]any{"error": "store unavailable"})
			return
		}
		var req struct {
			ServerID int64 `json:"server_id"`
			Start    bool  `json:"start"`
		}
		if err := readJSONBody(r, &req); err != nil || req.ServerID <= 0 {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid server_id"})
			return
		}
		servers, _ := accessList(db)
		var srv *accessServer
		for i := range servers {
			if servers[i].ID == req.ServerID {
				srv = &servers[i]
				break
			}
		}
		if srv == nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "server not found"})
			return
		}
		clients, err := accessClients(db, srv.ID)
		if err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		if req.Start && len(clients) == 0 {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "add at least 1 client (+ Client) before starting this server"})
			return
		}
		action := "stop"
		if req.Start {
			action = "start"
		}
		job := tcpJob{Action: action, Server: *srv, Clients: clients}
		if req.Start {
			svcs, err := enabledSites(srv.ID)
			if err != nil {
				writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
			job.Services = svcs
		}
		if err := job.validate(); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if req.Start {
			// Ensure any Chain -> Tor client exit has its VPN chain + Tor vpn_tor running before starting listener
			if s.chains != nil {
				for _, cl := range clients {
					if strings.HasPrefix(cl.Exit, "chain-") {
						if ch := s.chains.FindByProfile(cl.Exit); ch != nil && ch.EndWithTor {
							_, _ = s.chains.Activate(ch.ID, s)
							break
						}
					}
				}
			}
			if err := job.resolveExits(s.dir); err != nil {
				writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
		}
		if _, err := job.invoke(); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "access_"+action, "ok", srv.Name)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": fmt.Sprintf("%s: %sed", srv.Name, action)})
	}))

	// --- 5. COMPOSITE MULTI-PROXY (URLTest / Multi-Hop Chain) ---
	mux.HandleFunc("POST /api/profiles/compose", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Name     string   `json:"name"`
			Mode     string   `json:"mode"` // urltest, chain
			Profiles []string `json:"profiles"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if err := composeProfile(s.dir, req.Name, req.Mode, req.Profiles); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "profile_compose", "ok", fmt.Sprintf("%s (%s: %s)", req.Name, req.Mode, strings.Join(req.Profiles, ",")))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "name": req.Name})
	}))

	// --- 6. LIVE PER-APP INSIGHTS (bpftrace SQLite) ---
	mux.HandleFunc("GET /api/insights", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		if db == nil {
			writeJSONResp(w, http.StatusOK, map[string]any{"status": "OFFLINE", "apps": []any{}})
			return
		}
		day := strings.TrimSpace(r.URL.Query().Get("day"))
		if day == "" {
			day = time.Now().Format("2006-01-02")
		}
		if _, err := time.Parse("2006-01-02", day); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid day (YYYY-MM-DD)"})
			return
		}
		now := time.Now()
		var beat int64
		_ = db.QueryRow("SELECT data FROM state WHERE name='heartbeat'").Scan(&beat)
		status := "LIVE"
		if now.Unix()-beat > 7 {
			status = "OFFLINE"
		}
		type appDTO struct {
			Name  string  `json:"name"`
			RX    int64   `json:"rx"`
			TX    int64   `json:"tx"`
			Total int64   `json:"total"`
			Down  float64 `json:"down"`
			Up    float64 `json:"up"`
			Seen  int64   `json:"seen"`
		}
		apps := []appDTO{}
		var totalRX, totalTX int64
		rows, err := db.Query("SELECT name,rx,tx,down,up,seen FROM apps WHERE day=? ORDER BY rx+tx DESC LIMIT 60", day)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var a appDTO
				if rows.Scan(&a.Name, &a.RX, &a.TX, &a.Down, &a.Up, &a.Seen) == nil {
					if now.Unix()-a.Seen >= 3 || status != "LIVE" {
						a.Down = 0
						a.Up = 0
					}
					a.Total = a.RX + a.TX
					totalRX += a.RX
					totalTX += a.TX
					apps = append(apps, a)
				}
			}
		}
		writeJSONResp(w, http.StatusOK, map[string]any{
			"status":   status,
			"day":      day,
			"total_rx": totalRX,
			"total_tx": totalTX,
			"apps":     apps,
		})
	}))
}
