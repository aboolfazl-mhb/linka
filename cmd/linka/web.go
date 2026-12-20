package main

import (
	"app/linka/internal/mesh"
	"crypto/tls"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed webui/*
var webuiAssets embed.FS

const defaultWebAddr = "0.0.0.0:8787"

type webServer struct {
	dir        string
	auth       *webAuthManager
	sites      *siteManager
	alerts     *alertManager
	tel        *realTelemetry
	dns        *dnsManager
	fw         *firewallManager
	uptime     *uptimeManager
	anon         *anonManager
	tor          *torManager
	chains       *chainManager
	fleet        *fleetManager
	decoy        *decoyManager
	vault        *vaultManager
	reality      *realityManager
	antidpi      *antiDPIManager
	tgbot        *tgBotManager
	portal       *portalManager
	ids          *idsManager
	backups      *backupManager
	honeypot     *honeypotManager
	bench        *benchmarkManager
	bindAddr     string
	tlsEnabled bool
	mu           sync.RWMutex
	pings        map[string]string
	lastPingAt   time.Time
	autoPingOn   bool
	pingScanning bool
	clientRates  map[string]clientRateSample
	idCache    struct {
		mu     sync.Mutex
		at     time.Time
		system location
		proxy  location
		state  string
		active string
	}
}

func newWebServer(dir string, auth *webAuthManager) *webServer {
	sites := newSiteManager(dir)
	alerts := newAlertManager(dir)
	srv := &webServer{
		dir:      dir,
		auth:     auth,
		sites:    sites,
		alerts:   alerts,
		tel:      newRealTelemetry(dir),
		dns:      newDNSManager(dir, sites),
		fw:       newFirewallManager(dir),
		uptime:   newUptimeManager(dir, alerts, sites),
		bindAddr:    defaultWebAddr,
		pings:       map[string]string{},
		autoPingOn:  true,
		clientRates: map[string]clientRateSample{},
	}
	srv.anon = newAnonManager(dir, srv)
	srv.tor = newTorManager(dir, sites)
	srv.chains = newChainManager(dir)
	srv.fleet = newFleetManager(dir)
	srv.decoy = newDecoyManager(dir, srv)
	srv.vault = newVaultManager(dir)
	srv.reality = newRealityManager(dir)
	srv.antidpi = newAntiDPIManager(dir, srv)
	srv.tgbot = newTGBotManager(dir, srv)
	srv.portal = newPortalManager(dir, srv)
	srv.ids = newIDSManager(dir, srv)
	srv.backups = newBackupManager(dir, srv)
	srv.honeypot = newHoneypotManager(dir, srv)
	srv.bench = newBenchmarkManager(dir)
	srv.chains.StartWatchdog(srv)
	srv.startAutoPing()
	return srv
}

func (s *webServer) runPingScan() int {
	s.mu.Lock()
	if s.pingScanning {
		s.mu.Unlock()
		return 0
	}
	s.pingScanning = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.pingScanning = false
		s.mu.Unlock()
	}()

	smp := read(s.dir, false)().(sample)
	targets := map[string]bool{}
	for _, it := range smp.items {
		if it.addr != "" {
			targets[it.addr] = true
		}
	}
	if len(targets) == 0 {
		return 0
	}
	res := map[string]string{}
	var lock sync.Mutex
	var wg sync.WaitGroup
	jobs := make(chan string, len(targets))
	for a := range targets {
		jobs <- a
	}
	close(jobs)
	workers := min(16, max(1, len(targets)))
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for a := range jobs {
				v := probe(a)
				lock.Lock()
				res[a] = v
				lock.Unlock()
			}
		}()
	}
	wg.Wait()
	s.mu.Lock()
	for k, v := range res {
		s.pings[k] = v
	}
	s.lastPingAt = time.Now()
	s.mu.Unlock()
	return len(res)
}

func (s *webServer) startAutoPing() {
	go func() {
		time.Sleep(2 * time.Second)
		s.mu.RLock()
		on := s.autoPingOn
		s.mu.RUnlock()
		if on {
			s.runPingScan()
		}
		t := time.NewTicker(60 * time.Second)
		defer t.Stop()
		for range t.C {
			s.mu.RLock()
			on = s.autoPingOn
			s.mu.RUnlock()
			if on {
				s.runPingScan()
			}
		}
	}()
}

func writeJSONResp(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func readJSONBody(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 16<<20))
	return dec.Decode(dst)
}

func (s *webServer) execSelf(stdin string, args ...string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		exe = "/proc/self/exe"
	}
	cmd := exec.Command(exe, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(clean(string(out))), err
}

func (s *webServer) withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.fw != nil && s.fw.IsBanned(r.RemoteAddr) {
			http.Error(w, "403 Forbidden (IP banned)", http.StatusForbidden)
			return
		}
		if s.ids != nil && s.ids.IsKnownThreat(clientIPKey(r)) {
			http.Error(w, "403 Forbidden (Threat Intelligence Block)", http.StatusForbidden)
			return
		}
		if s.honeypot != nil && s.honeypot.CheckHTTPCanary(r) {
			http.Error(w, "403 Forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=(), interest-cohort=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		if s.tlsEnabled || r.TLS != nil {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

func (s *webServer) setSessionCookie(w http.ResponseWriter, r *http.Request, tok string, exp time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     webCookieName,
		Value:    tok,
		Path:     "/",
		Expires:  exp,
		HttpOnly: true,
		Secure:   s.tlsEnabled || r.TLS != nil,
		SameSite: http.SameSiteStrictMode,
	})
}

func (s *webServer) clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     webCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.tlsEnabled || r.TLS != nil,
		SameSite: http.SameSiteStrictMode,
	})
}

func (s *webServer) requireRead(fn func(http.ResponseWriter, *http.Request, webSession)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.auth.Session(r)
		if !ok {
			writeJSONResp(w, http.StatusUnauthorized, map[string]any{"error": "authentication required"})
			return
		}
		fn(w, r, sess)
	}
}

func (s *webServer) requireWrite(fn func(http.ResponseWriter, *http.Request, webSession)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.auth.Session(r)
		if !ok {
			writeJSONResp(w, http.StatusUnauthorized, map[string]any{"error": "authentication required"})
			return
		}
		if !s.auth.VerifyCSRF(r, sess) {
			s.auth.Audit(clientIPKey(r), sess.Username, "csrf_reject", "warn", r.URL.Path)
			writeJSONResp(w, http.StatusForbidden, map[string]any{"error": "invalid or missing CSRF token"})
			return
		}
		fn(w, r, sess)
	}
}

func (s *webServer) buildOverview() map[string]any {
	smp := read(s.dir, false)().(sample)
	engine := "unavailable"
	if out, err := exec.Command("sing-box", "version").Output(); err == nil {
		engine = strings.TrimPrefix(strings.SplitN(string(out), "\n", 2)[0], "sing-box version ")
	}

	snap := s.tel.Snapshot()
	downPts := snap.DownSeries
	upPts := snap.UpSeries

	s.mu.RLock()
	pingsCopy := map[string]string{}
	for k, v := range s.pings {
		pingsCopy[k] = v
	}
	s.mu.RUnlock()

	activeTitle := smp.active
	activeKind := "—"
	activePing := "—"
	activeCode := ""
	v2rayCnt, proxyCnt, otherCnt := 0, 0, 0
	for _, it := range smp.items {
		switch it.category() {
		case v2rayPage:
			v2rayCnt++
		case proxyPage:
			proxyCnt++
		default:
			otherCnt++
		}
		if it.name == smp.active {
			code, cleanName := country(it.title)
			activeCode = code
			activeTitle = cleanName
			activeKind = it.kind
			if p := pingsCopy[it.addr]; p != "" {
				activePing = p
			}
		}
	}

	type dayStat struct {
		Date  string `json:"date"`
		Label string `json:"label"`
		Down  int64  `json:"down"`
		Up    int64  `json:"up"`
		Total int64  `json:"total"`
	}
	days := make([]dayStat, 0, 7)
	for j := 6; j >= 0; j-- {
		t := time.Now().AddDate(0, 0, -j)
		k := t.Format("2006-01-02")
		u := smp.metrics.Days[k]
		days = append(days, dayStat{
			Date:  k,
			Label: t.Format("Mon 02"),
			Down:  u.Down,
			Up:    u.Up,
			Total: u.Down + u.Up,
		})
	}

	lastCheck := smp.hist.last(smp.active)
	routes := routeViews(false)
	var accessServers []accessServer
	if db != nil {
		accessServers, _ = accessList(db)
	}
	meshCount := 0
	if ms, err := mesh.Open(filepath.Dir(s.dir)); err == nil {
		if nets, err := ms.List(); err == nil {
			meshCount = len(nets)
		}
		ms.Close()
	}

	totalDown := smp.rx
	totalUp := smp.tx
	if !snap.VPNLive && totalDown == 0 && totalUp == 0 {
		totalDown = snap.HostTotalDown
		totalUp = snap.HostTotalUp
	}

	// Determine unified Exit Mode (direct | vpn | tor | vpn_tor)
	torRunning := false
	torBootstrap := 0
	torExitIP := ""
	torMode := "direct"
	torAutoRotate := false
	torRotateSec := 300
	torNextRotateIn := 0
	torRotateCount := 0
	if s.tor != nil {
		tst := s.tor.Status()
		torRunning = tst.Running
		torBootstrap = tst.Bootstrap
		torExitIP = tst.ExitIP
		torMode = tst.Config.Mode
		torAutoRotate = tst.Config.AutoRotate
		torRotateSec = tst.Config.RotateIntervalSec
		torNextRotateIn = tst.NextRotateIn
		torRotateCount = tst.RotateCount
	}
	exitMode := "direct"
	if smp.state == "active" {
		if smp.active == "tor-exit" {
			exitMode = "tor"
		} else if torRunning && torMode == "vpn_tor" {
			exitMode = "vpn_tor"
		} else {
			exitMode = "vpn"
		}
	} else if torRunning {
		exitMode = "tor"
	}

	type quickProf struct {
		Name  string `json:"name"`
		Title string `json:"title"`
	}
	vpnProfs := make([]quickProf, 0, len(smp.items))
	for _, it := range smp.items {
		if it.name == "tor-exit" {
			continue
		}
		_, cleanTitle := country(it.title)
		if cleanTitle == "" {
			cleanTitle = it.name
		}
		vpnProfs = append(vpnProfs, quickProf{Name: it.name, Title: cleanTitle})
	}

	var activeChain *vpnChain
	if smp.state == "active" && s.chains != nil {
		if ac := s.chains.FindByProfile(smp.active); ac != nil {
			activeChain = ac
			activeTitle = ac.Name
			activeKind = fmt.Sprintf("CHAIN (%d-Hop)", len(ac.Hops))
		}
	}

	return map[string]any{
		"version":          version,
		"engine":           engine,
		"tls":              s.tlsEnabled,
		"state":            smp.state,
		"exit_mode":        exitMode,
		"active_chain":     activeChain,
		"tor_running":        torRunning,
		"tor_bootstrap":      torBootstrap,
		"tor_exit_ip":        torExitIP,
		"tor_auto_rotate":    torAutoRotate,
		"tor_rotate_sec":     torRotateSec,
		"tor_next_rotate_in": torNextRotateIn,
		"tor_rotate_count":   torRotateCount,
		"vpn_profiles":     vpnProfs,
		"active":           smp.active,
		"active_title":     activeTitle,
		"active_code":      activeCode,
		"active_kind":      activeKind,
		"active_ping":      activePing,
		"since":            smp.since,
		"tun":              smp.tun,
		"smart":            smp.smart,
		"meter_live":       snap.VPNLive || snap.PrimaryIface != "",
		"telemetry_source": snap.Source,
		"primary_iface":    snap.PrimaryIface,
		"vpn_conns":        snap.VPNConns,
		"host_down_bps":    snap.HostDownBps,
		"host_up_bps":      snap.HostUpBps,
		"vpn_down_bps":     snap.VPNDownBps,
		"vpn_up_bps":       snap.VPNUpBps,
		"total_down":       totalDown,
		"total_up":         totalUp,
		"down_series":      downPts,
		"up_series":        upPts,
		"days7":         days,
		"health_score":  lastCheck.Score,
		"health_ms":     lastCheck.MS,
		"health_rate":   smp.hist.rate(smp.active),
		"health_checks": len(smp.hist[smp.active]),
		"counts": map[string]int{
			"profiles":      len(smp.items),
			"v2ray":         v2rayCnt,
			"proxy":         proxyCnt,
			"other":         otherCnt,
			"subscriptions": len(smp.feeds),
			"routes":        len(routes),
			"access":        len(accessServers),
			"mesh":          meshCount,
			"sites":         len(s.sites.List()),
		},
	}
}

func (s *webServer) handler() http.Handler {
	mux := http.NewServeMux()

	// Auth endpoints
	mux.HandleFunc("GET /api/auth/me", func(w http.ResponseWriter, r *http.Request) {
		sess, ok := s.auth.Session(r)
		writeJSONResp(w, http.StatusOK, map[string]any{
			"authenticated": ok,
			"username":      sess.Username,
			"csrf":          sess.CSRF,
			"version":       version,
			"tls":           s.tlsEnabled,
		})
	})

	mux.HandleFunc("POST /api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		ip := clientIPKey(r)
		if !s.auth.CheckRateLimit(ip) {
			s.auth.Audit(ip, "", "login_rate_limited", "warn", "exceeded 8 attempts in 5m")
			if s.alerts != nil {
				s.alerts.NotifyAsync("brute_force", "Brute-Force Rate Limit", "IP "+ip+" exceeded 8 failed logins in 5m")
			}
			writeJSONResp(w, http.StatusTooManyRequests, map[string]any{"error": "too many failed attempts; try again in 5 minutes"})
			return
		}
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
			TOTP     string `json:"totp"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
			return
		}
		isDuress := false
		if !s.auth.Verify(req.Username, req.Password) {
			if s.auth.VerifyDuress(req.Username, req.Password) {
				isDuress = true
			} else {
				s.auth.RecordFailure(ip)
				s.auth.Audit(ip, strings.TrimSpace(req.Username), "login_failed", "fail", "invalid credentials")
				writeJSONResp(w, http.StatusUnauthorized, map[string]any{"error": "invalid username or password"})
				return
			}
		}
		if isDuress {
			// Silent Duress Mode: issue convincing normal session while wiping sensitive state in background
			go s.executeDuressWipe()
		} else if s.auth.TOTPEnabled() {
			if strings.TrimSpace(req.TOTP) == "" {
				writeJSONResp(w, http.StatusOK, map[string]any{"need_totp": true})
				return
			}
			if !s.auth.VerifyTOTPCode(req.TOTP) {
				s.auth.RecordFailure(ip)
				s.auth.Audit(ip, strings.TrimSpace(req.Username), "login_2fa_failed", "fail", "invalid TOTP code")
				writeJSONResp(w, http.StatusUnauthorized, map[string]any{"error": "invalid 6-digit 2FA code"})
				return
			}
		}
		s.auth.ClearFailures(ip)
		user := strings.TrimSpace(req.Username)
		tok, sess := s.auth.CreateSession(user, ip)
		s.setSessionCookie(w, r, tok, sess.Expires)
		s.auth.Audit(ip, user, "login", "ok", "session started")
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "username": user, "csrf": sess.CSRF})
	})

	mux.HandleFunc("POST /api/auth/logout", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		s.auth.DestroySession(r)
		s.clearSessionCookie(w, r)
		s.auth.Audit(clientIPKey(r), sess.Username, "logout", "ok", "session ended")
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/auth/revoke-all", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		n := s.auth.RevokeAll()
		s.clearSessionCookie(w, r)
		s.auth.Audit(clientIPKey(r), sess.Username, "revoke_all_sessions", "warn", fmt.Sprintf("revoked %d session(s)", n))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "revoked": n})
	}))

	mux.HandleFunc("POST /api/auth/password", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Current string `json:"current"`
			Next    string `json:"next"`
			User    string `json:"username"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid request"})
			return
		}
		if !s.auth.Verify(sess.Username, req.Current) {
			s.auth.Audit(clientIPKey(r), sess.Username, "password_change_failed", "fail", "wrong current password")
			writeJSONResp(w, http.StatusUnauthorized, map[string]any{"error": "current password is incorrect"})
			return
		}
		newUser := strings.TrimSpace(req.User)
		if newUser == "" {
			newUser = sess.Username
		}
		if err := s.auth.SetCredentials(newUser, req.Next); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		tok, newSess := s.auth.CreateSession(newUser, clientIPKey(r))
		s.setSessionCookie(w, r, tok, newSess.Expires)
		s.auth.Audit(clientIPKey(r), newUser, "password_changed", "ok", "credentials rotated & old sessions revoked")
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "username": newUser, "csrf": newSess.CSRF})
	}))

	// Overview & SSE Live Stream
	mux.HandleFunc("GET /api/overview", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, s.buildOverview())
	}))

	mux.HandleFunc("GET /api/stream", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")

		send := func() bool {
			b, err := json.Marshal(s.buildOverview())
			if err != nil {
				return false
			}
			if _, err := fmt.Fprintf(w, "event: overview\ndata: %s\n\n", b); err != nil {
				return false
			}
			flusher.Flush()
			return true
		}

		if !send() {
			return
		}
		tick := time.NewTicker(2 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-r.Context().Done():
				return
			case <-tick.C:
				if _, valid := s.auth.Session(r); !valid {
					_, _ = fmt.Fprintf(w, "event: auth_expired\ndata: {}\n\n")
					flusher.Flush()
					return
				}
				if !send() {
					return
				}
			}
		}
	}))

	// OPSEC Audit & Emergency Panic
	mux.HandleFunc("GET /api/opsec/audit", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		score, checks := s.opsecAudit()
		sessions, fails := s.auth.Stats()
		writeJSONResp(w, http.StatusOK, map[string]any{
			"score":           score,
			"checks":          checks,
			"events":          s.auth.RecentAudit(80),
			"tls":             s.tlsEnabled,
			"bind_addr":       s.bindAddr,
			"active_sessions": sessions,
			"recent_failures": fails,
		})
	}))

	mux.HandleFunc("POST /api/opsec/panic", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		out, err := s.execSelf("", "disconnect")
		status := "ok"
		if err != nil {
			status = "warn"
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "opsec_panic", status, "emergency disconnect (TUN + Smart + VPN stopped)")
		if s.alerts != nil {
			s.alerts.NotifyAsync("panic", "Emergency Panic Executed", "Triggered by "+sess.Username+" from "+clientIPKey(r))
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": "Emergency disconnect executed", "detail": out})
	}))

	// Network identity
	mux.HandleFunc("GET /api/identity", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		force := r.URL.Query().Get("force") == "1"
		smp := read(s.dir, false)().(sample)
		s.idCache.mu.Lock()
		fresh := !force && time.Since(s.idCache.at) < time.Minute && s.idCache.state == smp.state && s.idCache.active == smp.active
		sysLoc, proxLoc, checkedAt := s.idCache.system, s.idCache.proxy, s.idCache.at
		s.idCache.mu.Unlock()

		if !fresh {
			var wg sync.WaitGroup
			wg.Add(1)
			go func() {
				defer wg.Done()
				sysLoc = lookupIP(false)
			}()
			if smp.state == "active" {
				wg.Add(1)
				go func() {
					defer wg.Done()
					proxLoc = lookupIP(true)
				}()
			} else {
				proxLoc = location{}
			}
			wg.Wait()
			checkedAt = time.Now()
			s.idCache.mu.Lock()
			s.idCache.system = sysLoc
			s.idCache.proxy = proxLoc
			s.idCache.at = checkedAt
			s.idCache.state = smp.state
			s.idCache.active = smp.active
			s.idCache.mu.Unlock()
		}

		writeJSONResp(w, http.StatusOK, map[string]any{
			"system":  sysLoc,
			"proxy":   proxLoc,
			"checked": checkedAt.Format(time.RFC3339),
			"active":  smp.state == "active",
		})
	}))

	// Doctor
	mux.HandleFunc("GET /api/doctor", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		raw := doctor(s.dir)
		type checkItem struct {
			Status string `json:"status"`
			Label  string `json:"label"`
		}
		out := make([]checkItem, 0, len(raw))
		for _, ln := range raw {
			switch {
			case strings.HasPrefix(ln, "OK   "):
				out = append(out, checkItem{"ok", strings.TrimPrefix(ln, "OK   ")})
			case strings.HasPrefix(ln, "FAIL   "):
				out = append(out, checkItem{"fail", strings.TrimPrefix(ln, "FAIL   ")})
			case strings.Contains(ln, "URL missing"):
				out = append(out, checkItem{"warn", ln})
			default:
				out = append(out, checkItem{"info", ln})
			}
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"checks": out})
	}))

	// Profiles
	mux.HandleFunc("GET /api/profiles", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		smp := read(s.dir, false)().(sample)
		var pref prefs
		readJSON(file(s.dir, "appearance"), &pref)
		s.mu.RLock()
		pings := map[string]string{}
		for k, v := range s.pings {
			pings[k] = v
		}
		s.mu.RUnlock()

		type profileDTO struct {
			Name     string `json:"name"`
			Title    string `json:"title"`
			Country  string `json:"country"`
			Kind     string `json:"kind"`
			Category string `json:"category"`
			Active   bool   `json:"active"`
			Starred  bool   `json:"starred"`
			Ping     string `json:"ping"`
			PingMS   int    `json:"ping_ms"`
			Score    int    `json:"score"`
			HealthMS int    `json:"health_ms"`
			Tested   bool   `json:"tested"`
		}
		list := make([]profileDTO, 0, len(smp.items))
		for _, it := range smp.items {
			code, cleanTitle := country(it.title)
			cat := "other"
			switch it.category() {
			case v2rayPage:
				cat = "v2ray"
			case proxyPage:
				cat = "proxy"
			}
			pStr := pings[it.addr]
			if it.addr == "" {
				pStr = "—"
			}
			pMS := -1
			if pStr != "" && pStr != "—" {
				v := latencyValue(pStr)
				if v < 1<<29 {
					pMS = v
				}
			}
			hc := smp.hist.last(it.name)
			list = append(list, profileDTO{
				Name:     it.name,
				Title:    cleanTitle,
				Country:  code,
				Kind:     it.kind,
				Category: cat,
				Active:   smp.state == "active" && it.name == smp.active,
				Starred:  pref.Stars != nil && pref.Stars[it.name],
				Ping:     pStr,
				PingMS:   pMS,
				Score:    hc.Score,
				HealthMS: hc.MS,
				Tested:   !hc.At.IsZero(),
			})
		}
		s.mu.RLock()
		autoPing := s.autoPingOn
		scanning := s.pingScanning
		lastAt := ""
		if !s.lastPingAt.IsZero() {
			lastAt = s.lastPingAt.Format("15:04:05")
		}
		s.mu.RUnlock()
		writeJSONResp(w, http.StatusOK, map[string]any{
			"profiles":      list,
			"active":        smp.active,
			"state":         smp.state,
			"auto_ping":     autoPing,
			"ping_scanning": scanning,
			"last_ping_at":  lastAt,
		})
	}))

	mux.HandleFunc("POST /api/profiles/ping", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		n := s.runPingScan()
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "probed": n})
	}))

	mux.HandleFunc("POST /api/profiles/auto-ping", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Enabled bool `json:"enabled"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
			return
		}
		s.mu.Lock()
		s.autoPingOn = req.Enabled
		s.mu.Unlock()
		if req.Enabled {
			go s.runPingScan()
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "auto_ping": req.Enabled})
	}))

	mux.HandleFunc("POST /api/profiles/connect", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Name string `json:"name"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.Name) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid profile name"})
			return
		}
		if req.Name == "tor-exit" && s.tor != nil {
			s.tor.EnsureDirectForTorProfile()
		}
		out, err := s.execSelf("", "connect", req.Name)
		if err != nil {
			s.auth.Audit(clientIPKey(r), sess.Username, "vpn_connect", "fail", req.Name)
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "vpn_connect", "ok", req.Name)
		if s.alerts != nil {
			s.alerts.NotifyAsync("vpn", "VPN Connected", "Profile: "+req.Name+" (by "+sess.Username+")")
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": out})
	}))

	mux.HandleFunc("POST /api/profiles/disconnect", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		out, err := s.execSelf("", "disconnect")
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "vpn_disconnect", "ok", "stopped")
		if s.alerts != nil {
			s.alerts.NotifyAsync("vpn", "VPN Disconnected", "Stopped by "+sess.Username)
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": "Disconnected"})
	}))

	// Unified 1-Click Exit Mode Switcher: direct | vpn | tor | vpn_tor
	mux.HandleFunc("POST /api/exit-mode", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Mode    string `json:"mode"`    // direct | vpn | tor | vpn_tor
			Profile string `json:"profile"` // optional VPN profile name for vpn / vpn_tor
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		pickVPNProfile := func() string {
			if req.Profile != "" && req.Profile != "tor-exit" && validName.MatchString(req.Profile) {
				return req.Profile
			}
			smp := read(s.dir, false)().(sample)
			if smp.state == "active" && smp.active != "" && smp.active != "tor-exit" && smp.active != "—" {
				return smp.active
			}
			for _, it := range smp.items {
				if it.name != "tor-exit" {
					return it.name
				}
			}
			return ""
		}

		// Clear IP cache on any mode switch
		s.idCache.mu.Lock()
		s.idCache.at = time.Time{}
		s.idCache.mu.Unlock()

		switch req.Mode {
		case "direct":
			_, _ = s.execSelf("", "disconnect")
			if s.tor != nil {
				s.tor.Stop()
			}
			s.auth.Audit(clientIPKey(r), sess.Username, "exit_mode", "ok", "direct")
			writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "mode": "direct", "message": "Direct Server IP active (VPN & Tor off)"})

		case "vpn":
			prof := pickVPNProfile()
			if prof == "" {
				writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "no VPN profile found — import a server first"})
				return
			}
			if s.tor != nil {
				s.tor.Stop()
			}
			if out, err := s.execSelf("", "connect", prof); err != nil {
				writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
				return
			}
			s.auth.Audit(clientIPKey(r), sess.Username, "exit_mode", "ok", "vpn:"+prof)
			writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "mode": "vpn", "profile": prof, "message": "VPN active: " + prof})

		case "tor":
			if s.tor == nil {
				writeJSONResp(w, http.StatusServiceUnavailable, map[string]any{"error": "Tor manager unavailable"})
				return
			}
			cfg := s.tor.Status().Config
			cfg.Mode = "direct"
			cfg.Enabled = true
			if err := s.tor.Save(cfg); err != nil {
				writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
			prof, err := s.tor.CreateSingBoxProfile()
			if err != nil {
				writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
			if out, err := s.execSelf("", "connect", prof); err != nil {
				writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
				return
			}
			s.auth.Audit(clientIPKey(r), sess.Username, "exit_mode", "ok", "tor")
			writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "mode": "tor", "message": "Tor 3-Hop active (127.0.0.1:17890 → Tor)"})

		case "vpn_tor":
			if s.tor == nil {
				writeJSONResp(w, http.StatusServiceUnavailable, map[string]any{"error": "Tor manager unavailable"})
				return
			}
			prof := pickVPNProfile()
			if prof == "" {
				writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "no VPN profile found for VPN → Tor mode"})
				return
			}
			if out, err := s.execSelf("", "connect", prof); err != nil {
				writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
				return
			}
			cfg := s.tor.Status().Config
			cfg.Mode = "vpn_tor"
			cfg.Enabled = true
			if err := s.tor.Save(cfg); err != nil {
				writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
			s.auth.Audit(clientIPKey(r), sess.Username, "exit_mode", "ok", "vpn_tor:"+prof)
			writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "mode": "vpn_tor", "profile": prof, "message": "Onion-over-VPN active (" + prof + " → Tor :9050)"})

		default:
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "mode must be direct, vpn, tor, or vpn_tor"})
		}
	}))

	mux.HandleFunc("POST /api/profiles/test", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Name string `json:"name"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.Name) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid profile name"})
			return
		}
		out, err := s.execSelf("", "test", req.Name)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": out})
	}))

	mux.HandleFunc("POST /api/profiles/star", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Name string `json:"name"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.Name) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid profile name"})
			return
		}
		var pref prefs
		readJSON(file(s.dir, "appearance"), &pref)
		if pref.Stars == nil {
			pref.Stars = map[string]bool{}
		}
		pref.Stars[req.Name] = !pref.Stars[req.Name]
		if err := writeJSON(file(s.dir, "appearance"), pref); err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "starred": pref.Stars[req.Name]})
	}))

	mux.HandleFunc("POST /api/profiles/import", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Name   string `json:"name"`
			Source string `json:"source"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.Name) || strings.TrimSpace(req.Source) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "valid name (letters, numbers, - or _) and source required"})
			return
		}
		out, err := s.execSelf(strings.TrimSpace(req.Source), "import", req.Name, "-")
		if err != nil {
			s.auth.Audit(clientIPKey(r), sess.Username, "profile_import", "fail", req.Name)
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "profile_import", "ok", req.Name)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": out})
	}))

	// Toggles: TUN & Smart
	mux.HandleFunc("POST /api/toggles/tun", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			On bool `json:"on"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		act := "off"
		if req.On {
			act = "on"
		}
		out, err := s.execSelf("", "tun", act)
		if err != nil {
			s.auth.Audit(clientIPKey(r), sess.Username, "tun_"+act, "fail", out)
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "tun_"+act, "ok", "system tunnel "+act)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": out, "tun": tunOn()})
	}))

	mux.HandleFunc("POST /api/toggles/smart", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			On bool `json:"on"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		act := "manual"
		if req.On {
			act = "smart"
		}
		out, err := s.execSelf("", act)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "mode_"+act, "ok", "routing mode "+act)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": out, "smart": watching()})
	}))

	// Subscriptions (Read + CRUD)
	mux.HandleFunc("GET /api/subscriptions", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		feeds := catalogFor(s.dir).list(s.dir)
		type feedDTO struct {
			Key     string `json:"key"`
			Name    string `json:"name"`
			Count   int    `json:"count"`
			Every   int    `json:"every"`
			Quota   string `json:"quota"`
			Expiry  string `json:"expiry"`
			Used    int64  `json:"used"`
			Total   int64  `json:"total"`
			Updated string `json:"updated"`
			Legacy  bool   `json:"legacy"`
			Added   int    `json:"added"`
			Removed int    `json:"removed"`
			Skipped int    `json:"skipped"`
		}
		out := make([]feedDTO, 0, len(feeds))
		for _, f := range feeds {
			upd := ""
			if !f.Updated.IsZero() {
				upd = f.Updated.Local().Format("2006-01-02 15:04")
			}
			out = append(out, feedDTO{
				Key:     f.Key,
				Name:    f.Name,
				Count:   len(f.IDs),
				Every:   f.Every,
				Quota:   f.quota(),
				Expiry:  f.expiry(),
				Used:    f.Used,
				Total:   f.Total,
				Updated: upd,
				Legacy:  f.Updated.IsZero(),
				Added:   f.Added,
				Removed: f.Removed,
				Skipped: f.Skipped,
			})
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"subscriptions": out})
	}))

	mux.HandleFunc("POST /api/subscriptions/update", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Key string `json:"key"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.Key) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid subscription key"})
			return
		}
		out, err := s.execSelf("", "sub", "update", req.Key)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "sub_update", "ok", req.Key)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": out})
	}))

	mux.HandleFunc("POST /api/subscriptions/interval", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Key   string `json:"key"`
			Hours int    `json:"hours"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.Key) || req.Hours < 0 || req.Hours > 720 {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid key or hours (0–720)"})
			return
		}
		out, err := s.execSelf("", "sub", "interval", req.Key, strconv.Itoa(req.Hours))
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "sub_interval", "ok", fmt.Sprintf("%s -> %dh", req.Key, req.Hours))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": out})
	}))

	mux.HandleFunc("POST /api/subscriptions/delete", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Key string `json:"key"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.Key) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid subscription key"})
			return
		}
		out, err := s.execSelf("", "sub", "delete", req.Key)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "sub_delete", "warn", req.Key)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": out})
	}))

	// Routing
	mux.HandleFunc("GET /api/routing", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		routes := routeViews(true)
		type routeDTO struct {
			Profile  string `json:"profile"`
			IP       string `json:"ip"`
			Listener string `json:"listener"`
			State    string `json:"state"`
			Traffic  string `json:"traffic"`
			User     string `json:"user"`
			App      string `json:"app"`
			Peer     string `json:"peer"`
			MeshPort int    `json:"mesh_port"`
		}
		out := make([]routeDTO, 0, len(routes))
		for _, rv := range routes {
			out = append(out, routeDTO{
				Profile:  rv.Profile,
				IP:       rv.IP,
				Listener: rv.IP + ":17890",
				State:    rv.State,
				Traffic:  rv.Traffic,
				User:     rv.User,
				App:      rv.App,
				Peer:     rv.Peer,
				MeshPort: rv.MeshPort,
			})
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"routes": out})
	}))

	mux.HandleFunc("POST /api/routing/assign-all", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		out, err := s.execSelf("", "routing", "assign-all")
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "routing_assign_all", "ok", out)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": out})
	}))

	mux.HandleFunc("POST /api/routing/test", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Profile string `json:"profile"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.Profile) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid profile"})
			return
		}
		out, err := s.execSelf("", "routing", "test", req.Profile)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": out})
	}))

	// Access Server + Clients + Web Services (Read + Create)
	mux.HandleFunc("GET /api/access", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		if db == nil {
			writeJSONResp(w, http.StatusOK, map[string]any{"servers": []any{}})
			return
		}
		servers, err := accessList(db)
		if err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		type clientDTO struct {
			ID       int64  `json:"id"`
			Name     string `json:"name"`
			IP       string `json:"ip"`
			Group    string `json:"group"`
			Owner    string `json:"owner"`
			Exit     string `json:"exit"`
			ExitRaw  string `json:"exit_raw"`
			Limits   string `json:"limits"`
			Policy   string `json:"policy"`
			Disabled bool   `json:"disabled"`
		}
		type webSvcDTO struct {
			ID      int64  `json:"id"`
			Name    string `json:"name"`
			VIP     string `json:"vip"`
			Target  string `json:"target"`
			Enabled bool   `json:"enabled"`
			Users   int    `json:"users"`
			Groups  int    `json:"groups"`
		}
		type serverDTO struct {
			ID        int64       `json:"id"`
			Name      string      `json:"name"`
			Protocol  string      `json:"protocol"`
			Subnet    string      `json:"subnet"`
			Gateway   string      `json:"gateway"`
			Port      int         `json:"port"`
			Capacity  int         `json:"capacity"`
			Reserved  int         `json:"reserved"`
			Live      bool        `json:"live"`
			Available bool        `json:"available"`
			Clients   []clientDTO `json:"clients"`
			Services  []webSvcDTO `json:"services"`
		}
		out := make([]serverDTO, 0, len(servers))
		for _, srv := range servers {
			gw, capN := accessRange(srv.Subnet)
			cls, _ := accessClients(db, srv.ID)
			cList := make([]clientDTO, 0, len(cls))
			for _, c := range cls {
				exLbl := exitTitle(c.Exit)
				if c.Exit == "tor-exit" {
					if s.tor != nil && s.tor.Status().Config.Mode == "vpn_tor" {
						exLbl = "🧅 VPN → Tor"
					} else {
						exLbl = "🧅 Tor (3-Hop)"
					}
				}
				cList = append(cList, clientDTO{
					ID:       c.ID,
					Name:     c.Name,
					IP:       c.IP,
					Group:    c.GroupName,
					Owner:    c.Owner,
					Exit:     exLbl,
					ExitRaw:  c.Exit,
					Limits:   c.Limits,
					Policy:   c.Policy,
					Disabled: c.Disabled,
				})
			}
			svcs, _ := servicesFor(srv.ID)
			sList := make([]webSvcDTO, 0, len(svcs))
			for _, ws := range svcs {
				sList = append(sList, webSvcDTO{
					ID:      ws.ID,
					Name:    ws.Name,
					VIP:     ws.VIP,
					Target:  ws.Target,
					Enabled: ws.Enabled,
					Users:   len(ws.Users),
					Groups:  len(ws.Groups),
				})
			}
			out = append(out, serverDTO{
				ID:        srv.ID,
				Name:      srv.Name,
				Protocol:  srv.Protocol,
				Subnet:    srv.Subnet,
				Gateway:   gw,
				Port:      srv.Port,
				Capacity:  capN,
				Reserved:  len(cList),
				Live:      tcpLive(srv.ID),
				Available: srv.available(),
				Clients:   cList,
				Services:  sList,
			})
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"servers": out})
	}))

	mux.HandleFunc("POST /api/access/create", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		if db == nil {
			writeJSONResp(w, http.StatusServiceUnavailable, map[string]any{"error": "store unavailable"})
			return
		}
		var req struct {
			Name     string `json:"name"`
			Protocol string `json:"protocol"`
			Subnet   string `json:"subnet"`
			Port     int    `json:"port"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if req.Subnet == "" {
			existing, _ := accessList(db)
			if sug, err := accessSuggest(s.dir, existing); err == nil {
				req.Subnet = sug
			}
		}
		if req.Port == 0 {
			req.Port = 1194
			if req.Protocol == "WireGuard" {
				req.Port = 51820
			}
		}
		id, err := saveAccess(s.dir, accessServer{
			Name:     strings.TrimSpace(req.Name),
			Protocol: strings.TrimSpace(req.Protocol),
			Subnet:   strings.TrimSpace(req.Subnet),
			Port:     req.Port,
		})
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "access_create", "ok", req.Name+" ("+req.Protocol+")")
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "id": id})
	}))

	mux.HandleFunc("POST /api/access/client/add", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		if db == nil {
			writeJSONResp(w, http.StatusServiceUnavailable, map[string]any{"error": "store unavailable"})
			return
		}
		var req struct {
			ServerID int64  `json:"server_id"`
			Name     string `json:"name"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		servers, err := accessList(db)
		if err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		var target *accessServer
		for i := range servers {
			if servers[i].ID == req.ServerID {
				target = &servers[i]
				break
			}
		}
		if target == nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "server not found"})
			return
		}
		if err := reserveClient(*target, strings.TrimSpace(req.Name)); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "access_client_add", "ok", target.Name+"/"+req.Name)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	// Mesh (Read + Create/Delete)
	mux.HandleFunc("GET /api/mesh", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		ms, err := mesh.Open(filepath.Dir(s.dir))
		if err != nil {
			writeJSONResp(w, http.StatusOK, map[string]any{"networks": []any{}, "error": err.Error()})
			return
		}
		defer ms.Close()
		nets, err := ms.List()
		if err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		counts, _ := ms.Counts()
		type netDTO struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			CIDR        string `json:"cidr"`
			Description string `json:"description"`
			Members     int    `json:"members"`
			Devices     int    `json:"devices"`
			Keys        int    `json:"keys"`
		}
		out := make([]netDTO, 0, len(nets))
		for _, n := range nets {
			c := counts[n.ID]
			out = append(out, netDTO{
				ID:          n.ID,
				Name:        n.Name,
				CIDR:        n.CIDR,
				Description: n.Description,
				Members:     c[0],
				Devices:     c[1],
				Keys:        c[2],
			})
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"networks": out})
	}))

	mux.HandleFunc("POST /api/mesh/create", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Name        string `json:"name"`
			CIDR        string `json:"cidr"`
			Description string `json:"description"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		ms, err := mesh.Open(filepath.Dir(s.dir))
		if err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		defer ms.Close()
		n, err := ms.Save(mesh.Network{
			Name:        strings.TrimSpace(req.Name),
			CIDR:        strings.TrimSpace(req.CIDR),
			Description: strings.TrimSpace(req.Description),
		})
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "mesh_create", "ok", n.Name+" ("+n.CIDR+")")
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "network": n})
	}))

	// Logs
	mux.HandleFunc("GET /api/logs", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		b, _ := exec.Command("journalctl", "--user", "-u", "linka.service", "-n", "120", "-o", "short-iso", "--no-pager").Output()
		lines := []string{}
		for _, ln := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			if strings.TrimSpace(ln) != "" {
				lines = append(lines, clean(ln))
			}
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"lines": lines})
	}))

	// Advanced Routing, Access CRUD, Network Topology Graph, Internal Websites, Pro Features, Smart Alerts, Docker, DNS, Firewall, Uptime
	s.registerAdvancedRoutes(mux)
	s.registerSiteRoutes(mux)
	s.registerProRoutes(mux)
	s.registerAlertRoutes(mux)
	s.registerDockerRoutes(mux)
	s.registerDNSRoutes(mux)
	s.registerFirewallRoutes(mux)
	s.registerUptimeRoutes(mux)
	s.registerAnonymityRoutes(mux)
	s.registerTorRoutes(mux)
	s.registerChainRoutes(mux)
	s.registerFleetRoutes(mux)
	s.registerDecoyRoutes(mux)
	s.registerVaultRoutes(mux)
	s.registerRealityRoutes(mux)
	s.registerAntiDPIRoutes(mux)
	s.registerTGBotRoutes(mux)
	s.registerPortalRoutes(mux)
	s.registerIDSRoutes(mux)
	s.registerBackupRoutes(mux)
	s.registerConnectionRoutes(mux)
	s.registerHoneypotRoutes(mux)
	s.registerBenchmarkRoutes(mux)
	s.registerGeoMapRoutes(mux)

	// Static embedded SPA
	sub, _ := fs.Sub(webuiAssets, "webui")
	fileServer := http.FileServer(http.FS(sub))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "endpoint not found"})
			return
		}
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			data, err := fs.ReadFile(sub, "index.html")
			if err != nil {
				http.Error(w, "UI asset missing", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write(data)
			return
		}
		fileServer.ServeHTTP(w, r)
	})

	return s.withSecurityHeaders(mux)
}

func webCLI(dir string, args []string) error {
	addr := defaultWebAddr
	useTLS := true
	sub := "serve"
	rest := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub = args[0]
		rest = args[1:]
	}
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case "--addr", "-a":
			if i+1 < len(rest) {
				addr = rest[i+1]
				i++
			}
		case "--http":
			useTLS = false
		case "--tls":
			useTLS = true
		}
	}

	switch sub {
	case "help", "--help", "-h":
		fmt.Println("Usage: linka web [serve|set-password|install-service|status|stop] [--addr 0.0.0.0:8787] [--tls|--http]")
		return nil
	case "set-password":
		if len(rest) < 2 {
			return errors.New("usage: linka web set-password USERNAME PASSWORD")
		}
		auth, _, err := newWebAuth(dir)
		if err != nil {
			return err
		}
		if err := auth.SetCredentials(rest[0], rest[1]); err != nil {
			return err
		}
		auth.Audit("cli", rest[0], "password_set_cli", "ok", "credentials updated via CLI")
		fmt.Println("Web panel credentials updated for user:", rest[0])
		return nil
	case "status":
		return command("systemctl", "--user", "status", "linka-web.service", "--no-pager")
	case "stop":
		return command("systemctl", "--user", "stop", "linka-web.service")
	case "install-service":
		auth, generated, err := newWebAuth(dir)
		if err != nil {
			return err
		}
		modeFlag := "--tls"
		scheme := "https"
		if !useTLS {
			modeFlag = "--http"
			scheme = "http"
		} else {
			if _, _, err := ensureWebTLS(dir); err != nil {
				return err
			}
		}
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		unitDir := filepath.Join(home, ".config", "systemd", "user")
		if err := os.MkdirAll(unitDir, 0700); err != nil {
			return err
		}
		unit := fmt.Sprintf("[Unit]\nDescription=LINKA Web Control Panel\nAfter=network-online.target\n\n[Service]\nType=simple\nExecStart=%q web serve --addr %s %s\nRestart=on-failure\nRestartSec=3\nUMask=0077\n\n[Install]\nWantedBy=default.target\n", exe, addr, modeFlag)
		unitPath := filepath.Join(unitDir, "linka-web.service")
		if err := os.WriteFile(unitPath, []byte(unit), 0600); err != nil {
			return err
		}
		if err := command("systemctl", "--user", "daemon-reload"); err != nil {
			return err
		}
		if err := command("systemctl", "--user", "enable", "--now", "linka-web.service"); err != nil {
			return err
		}
		if err := command("systemctl", "--user", "restart", "linka-web.service"); err != nil {
			return err
		}
		fmt.Printf("LINKA Web Panel service installed and started on %s://%s\n", scheme, addr)
		if generated != "" {
			fmt.Printf("Initial login  ->  username: %s   password: %s\n", auth.creds.Username, generated)
		} else {
			fmt.Printf("Login username ->  %s (use 'linka web set-password USER PASS' to change)\n", auth.creds.Username)
		}
		return nil
	case "serve":
		auth, generated, err := newWebAuth(dir)
		if err != nil {
			return err
		}
		srv := newWebServer(dir, auth)
		srv.bindAddr = addr
		srv.tlsEnabled = useTLS
		httpSrv := &http.Server{
			Addr:              addr,
			Handler:           srv.handler(),
			ReadHeaderTimeout: 10 * time.Second,
			TLSConfig: &tls.Config{
				MinVersion: tls.VersionTLS12,
			},
		}
		if useTLS {
			certPath, keyPath, err := ensureWebTLS(dir)
			if err != nil {
				return err
			}
			fmt.Printf("LINKA Web Panel v%s listening on https://%s (ECDSA P-256 TLS)\n", version, addr)
			if generated != "" {
				fmt.Printf("Initial login  ->  username: %s   password: %s\n", auth.creds.Username, generated)
			}
			return httpSrv.ListenAndServeTLS(certPath, keyPath)
		}
		fmt.Printf("LINKA Web Panel v%s listening on http://%s\n", version, addr)
		if generated != "" {
			fmt.Printf("Initial login  ->  username: %s   password: %s\n", auth.creds.Username, generated)
		}
		return httpSrv.ListenAndServe()
	default:
		return fmt.Errorf("unknown web subcommand %q (use serve, set-password, install-service, status, stop)", sub)
	}
}
