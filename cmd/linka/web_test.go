package main

import (
	"archive/zip"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWebOPSECAuthCSRFAndTLS(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "profiles")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}

	// 1. Built-in ECDSA P-256 TLS cert generation & 0600 permissions
	certPath, keyPath, err := ensureWebTLS(dir)
	if err != nil {
		t.Fatal("ensureWebTLS:", err)
	}
	if st, err := os.Stat(keyPath); err != nil || st.Mode().Perm() != 0600 {
		t.Fatalf("key perm expected 0600, got %v %v", st, err)
	}
	if _, err := os.Stat(certPath); err != nil {
		t.Fatal("missing cert:", err)
	}

	auth, gen, err := newWebAuth(dir)
	if err != nil {
		t.Fatal(err)
	}
	if gen == "" || !auth.Verify("admin", gen) || auth.Verify("admin", "wrong") {
		t.Fatal("auth verify mismatch")
	}

	srv := newWebServer(dir, auth)
	srv.tlsEnabled = true
	h := srv.handler()

	// 2. Static SPA loads with strict zero-leak CSP and no external CDN references
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "LINKA") {
		t.Fatalf("index status=%d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "fonts.googleapis.com") {
		t.Fatal("OPSEC leak: external Google Fonts reference found in index.html")
	}
	if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "default-src 'self'") {
		t.Fatal("missing strict CSP")
	}
	if rec.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatal("missing no-referrer policy")
	}

	// 3. Unauthenticated API rejected
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/opsec/audit", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}

	// 4. Login returns HttpOnly + Secure cookie and CSRF token
	body, _ := json.Marshal(map[string]string{"username": "admin", "password": gen})
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(body))
	req.RemoteAddr = "192.168.1.50:12345"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("login failed: %d %s", rec.Code, rec.Body.String())
	}
	var loginResp struct {
		OK   bool   `json:"ok"`
		CSRF string `json:"csrf"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &loginResp); err != nil || loginResp.CSRF == "" {
		t.Fatalf("missing CSRF token in login response: %s", rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 || !cookies[0].HttpOnly || !cookies[0].Secure {
		t.Fatalf("expected HttpOnly+Secure cookie, got %+v", cookies)
	}

	// 5. POST without CSRF token must be rejected with 403 Forbidden
	req = httptest.NewRequest("POST", "/api/auth/revoke-all", nil)
	req.AddCookie(cookies[0])
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without CSRF, got %d", rec.Code)
	}

	// 6. OPSEC Audit & Topology Graph endpoints
	req = httptest.NewRequest("GET", "/api/opsec/audit", nil)
	req.AddCookie(cookies[0])
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"score":`) || !strings.Contains(rec.Body.String(), `"login"`) {
		t.Fatalf("opsec audit failed: %d %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest("GET", "/api/topology", nil)
	req.AddCookie(cookies[0])
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"nodes":`) || !strings.Contains(rec.Body.String(), `"edges":`) {
		t.Fatalf("topology failed: %d %s", rec.Code, rec.Body.String())
	}

	// 7. POST with valid CSRF revokes all sessions immediately
	req = httptest.NewRequest("POST", "/api/auth/revoke-all", nil)
	req.AddCookie(cookies[0])
	req.Header.Set(webCSRFHeader, loginResp.CSRF)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("revoke-all failed: %d %s", rec.Code, rec.Body.String())
	}

	// Old cookie must now fail with 401
	req = httptest.NewRequest("GET", "/api/overview", nil)
	req.AddCookie(cookies[0])
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session should return 401, got %d", rec.Code)
	}

	// 8. Rate limit check
	for i := 0; i < 8; i++ {
		auth.RecordFailure("10.0.0.9")
	}
	if auth.CheckRateLimit("10.0.0.9") {
		t.Fatal("expected rate limit after 8 failures")
	}
}

func TestWebSitesHostingAndJail(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "profiles")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	sm := newSiteManager(dir)
	site, err := sm.Create(siteCreateOpts{Name: "Demo Portal", BindIP: "127.0.0.1"})
	if err != nil {
		t.Fatal("Create:", err)
	}
	defer sm.Delete(site.ID, true)

	if site.Port < 18080 || site.ID != "demo-portal" {
		t.Fatalf("unexpected site: %+v", site)
	}

	// Path traversal must be rejected
	if _, err := sm.jailPath(site.ID, "../../etc/passwd"); err == nil {
		t.Fatal("expected path traversal rejection")
	}
	if _, err := sm.jailPath(site.ID, "/../secret"); err == nil {
		t.Fatal("expected leading slash traversal rejection")
	}

	// Write a custom file inside the jail and fetch it over HTTP
	p, err := sm.jailPath(site.ID, "hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("LINKA-OK"), 0600); err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get("http://" + site.BindIP + ":" + itoa(site.Port) + "/hello.txt")
	if err != nil {
		t.Fatal("GET hosted site:", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	list := sm.List()
	if len(list) != 1 || !list[0].Running || list[0].TotalReqs < 1 {
		t.Fatalf("expected running site with >=1 req: %+v", list)
	}
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestProFeaturesTOTPAPIKeysSplitAndKillSwitch(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "profiles")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	auth, gen, err := newWebAuth(dir)
	if err != nil {
		t.Fatal(err)
	}

	// 1. TOTP 2FA setup & enable
	sec, uri := auth.SetupTOTP()
	if sec == "" || !strings.HasPrefix(uri, "otpauth://totp/") {
		t.Fatalf("bad totp setup: %s %s", sec, uri)
	}
	code, err := totpCodeAt(sec, auth.creds.UpdatedAt)
	_ = code
	liveCode, err := totpCodeAt(sec, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := auth.EnableTOTP(sec, liveCode); err != nil {
		t.Fatal("EnableTOTP:", err)
	}

	srv := newWebServer(dir, auth)
	h := srv.handler()

	// Login without TOTP should ask for TOTP
	b1, _ := json.Marshal(map[string]string{"username": "admin", "password": gen})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(b1)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"need_totp":true`) {
		t.Fatalf("expected need_totp, got %d %s", rec.Code, rec.Body.String())
	}

	// Login WITH valid TOTP succeeds
	b2, _ := json.Marshal(map[string]string{"username": "admin", "password": gen, "totp": liveCode})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/auth/login", bytes.NewReader(b2)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("2fa login failed: %d %s", rec.Code, rec.Body.String())
	}

	// 2. Read-Only API Key: allowed on GET, blocked on POST
	rawKey, _, err := auth.CreateAPIKey("monitor", "read")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/api/split", nil)
	req.Header.Set("Authorization", "Bearer "+rawKey)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("read key GET failed: %d", rec.Code)
	}
	req = httptest.NewRequest("POST", "/api/split/save", strings.NewReader(`{"adblock":true}`))
	req.Header.Set("Authorization", "Bearer "+rawKey)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("read key POST should be 403, got %d", rec.Code)
	}

	// 3. Split-Tunneling compile + Kill Switch ruleset
	out, err := compileSplitOverlay(dir, splitConfig{
		AdBlock: true, BypassLAN: true, BypassIR: true,
		Rules: []splitRule{{Kind: "domain_suffix", Value: "openai.com", Action: "proxy"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(out)
	if err != nil || !strings.Contains(string(raw), "openai.com") || !strings.Contains(string(raw), "doubleclick.net") {
		t.Fatalf("bad split overlay: %s", string(raw))
	}
	ks := killSwitchRuleset("1.2.3.4")
	if !strings.Contains(ks, "linka_killswitch") || !strings.Contains(ks, "1.2.3.4") {
		t.Fatalf("bad killswitch ruleset: %s", ks)
	}
}

func TestSitesProxyTLSZipAndAlerts(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "profiles")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}

	// 1. Reverse Proxy + Automatic HTTPS + Basic Auth
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("UPSTREAM-OK"))
	}))
	defer upstream.Close()

	sm := newSiteManager(dir)
	psite, err := sm.Create(siteCreateOpts{
		Name:        "App Proxy",
		Mode:        "proxy",
		ProxyTarget: upstream.URL,
		UseTLS:      true,
		BasicUser:   "ops",
		BasicPass:   "secret123",
		BindIP:      "127.0.0.1",
	})
	if err != nil {
		t.Fatal("Create proxy:", err)
	}
	defer sm.Delete(psite.ID, true)

	cl := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	proxyURL := "https://" + psite.BindIP + ":" + itoa(psite.Port) + "/"
	resp, err := cl.Get(proxyURL)
	if err != nil {
		t.Fatal("GET proxy no auth:", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without basic auth, got %d", resp.StatusCode)
	}

	req, _ := http.NewRequest("GET", proxyURL, nil)
	req.SetBasicAuth("ops", "secret123")
	resp, err = cl.Do(req)
	if err != nil {
		t.Fatal("GET proxy with auth:", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || string(body) != "UPSTREAM-OK" {
		t.Fatalf("expected 200 UPSTREAM-OK, got %d %q", resp.StatusCode, string(body))
	}

	// 2. Zip Deploy (valid + Zip-Slip rejection)
	ssite, err := sm.Create(siteCreateOpts{Name: "Zip Site", Mode: "static", BindIP: "127.0.0.1"})
	if err != nil {
		t.Fatal("Create static:", err)
	}
	defer sm.Delete(ssite.ID, true)

	var goodBuf bytes.Buffer
	zw := zip.NewWriter(&goodBuf)
	f, _ := zw.Create("sub/page.html")
	_, _ = f.Write([]byte("<h1>ZIP-OK</h1>"))
	_ = zw.Close()

	n, err := sm.DeployZip(ssite.ID, goodBuf.Bytes())
	if err != nil || n != 1 {
		t.Fatalf("DeployZip failed: n=%d err=%v", n, err)
	}
	if _, err := os.Stat(filepath.Join(ssite.RootDir, "sub", "page.html")); err != nil {
		t.Fatalf("expected extracted file: %v", err)
	}

	var badBuf bytes.Buffer
	bzw := zip.NewWriter(&badBuf)
	bf, _ := bzw.Create("../evil.txt")
	_, _ = bf.Write([]byte("pwn"))
	_ = bzw.Close()
	if _, err := sm.DeployZip(ssite.ID, badBuf.Bytes()); err == nil {
		t.Fatal("expected zip-slip error")
	}

	// 3. Smart Alerts: save, mask tokens, webhook delivery
	var gotWebhook string
	hookSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotWebhook = string(b)
		w.WriteHeader(200)
	}))
	defer hookSrv.Close()

	am := newAlertManager(dir)
	if err := am.Save(alertsConfig{
		Enabled:       true,
		TelegramToken: "123456:SECRET",
		WebhookURL:    hookSrv.URL,
		OnPanic:       true,
	}); err != nil {
		t.Fatal("alerts Save:", err)
	}
	pub := am.GetPublic()
	if pub["has_telegram_token"] != true || pub["enabled"] != true {
		t.Fatalf("unexpected public alerts: %+v", pub)
	}
	res := am.SendSync("Test Alert", "LINKA OK")
	if res["webhook"] != "ok" || !strings.Contains(gotWebhook, "LINKA OK") {
		t.Fatalf("webhook delivery failed: res=%+v body=%q", res, gotWebhook)
	}

	// 4. Real kernel /proc/net/dev telemetry
	tel := newRealTelemetry(dir)
	defer tel.Close()
	snap := tel.Snapshot()
	if len(snap.Interfaces) == 0 {
		t.Fatal("expected real kernel interfaces from /proc/net/dev")
	}

	// 5. cPanel Site Update: Path Routes (Proxy + Redirect), IP Allowlist & Live Access Logs
	if len(listServerIPs()) == 0 {
		t.Fatal("expected server IPs")
	}
	cpSite, err := sm.Create(siteCreateOpts{Name: "CPanel Test", Mode: "static", BindIP: "127.0.0.1"})
	if err != nil {
		t.Fatal("Create cPanel site:", err)
	}
	defer sm.Delete(cpSite.ID, true)

	updated, err := sm.Update(cpSite.ID, siteUpdateOpts{
		BindIP:     "127.0.0.1",
		Port:       cpSite.Port,
		Mode:       "static",
		AllowedIPs: "127.0.0.1/32",
		Routes: []sitePathRoute{
			{Prefix: "/api", Action: "proxy", Target: upstream.URL},
			{Prefix: "/go", Action: "redirect", Target: "/index.html"},
		},
	})
	if err != nil || len(updated.Routes) != 2 {
		t.Fatalf("Update failed: %v %+v", err, updated)
	}
	r1, err := http.Get("http://127.0.0.1:" + itoa(updated.Port) + "/api/hello")
	if err != nil {
		t.Fatal("GET /api/hello:", err)
	}
	b1, _ := io.ReadAll(r1.Body)
	r1.Body.Close()
	if r1.StatusCode != 200 || string(b1) != "UPSTREAM-OK" {
		t.Fatalf("expected proxied /api 200 UPSTREAM-OK, got %d %q", r1.StatusCode, string(b1))
	}
	sm.mu.RLock()
	rt := sm.running[cpSite.ID]
	sm.mu.RUnlock()
	if rt == nil || len(rt.recentLogs()) == 0 {
		t.Fatal("expected live access log entry")
	}

	// 6. cPanel Pro: .env dotfile 403 protection, Custom Headers, Rate-Limit 429, Maintenance 503, Backups & Cron
	_ = os.WriteFile(filepath.Join(updated.RootDir, ".env"), []byte("SECRET=123\n"), 0600)
	_ = os.WriteFile(filepath.Join(updated.RootDir, "404.html"), []byte("CUSTOM-404"), 0600)
	updated, err = sm.Update(cpSite.ID, siteUpdateOpts{
		BindIP:        "127.0.0.1",
		Port:          updated.Port,
		Mode:          "static",
		EnableGzip:    true,
		Error404:      "404.html",
		RateLimitRPM:  3,
		CustomHeaders: map[string]string{"X-Linka-Test": "cpanel-ok"},
	})
	if err != nil {
		t.Fatal("Update pro opts:", err)
	}
	baseURL := "http://127.0.0.1:" + itoa(updated.Port)

	// .env must be blocked with 403
	rEnv, err := http.Get(baseURL + "/.env")
	if err != nil || rEnv.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for /.env, got %v %v", rEnv, err)
	}
	if rEnv.Header.Get("X-Linka-Test") != "cpanel-ok" {
		t.Fatalf("expected custom header X-Linka-Test, got %q", rEnv.Header.Get("X-Linka-Test"))
	}
	rEnv.Body.Close()

	// Custom 404 page
	r404, err := http.Get(baseURL + "/does-not-exist")
	if err != nil || r404.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %v %v", r404, err)
	}
	b404, _ := io.ReadAll(r404.Body)
	r404.Body.Close()
	if !strings.Contains(string(b404), "CUSTOM-404") {
		t.Fatalf("expected CUSTOM-404 body, got %q", string(b404))
	}

	// Rate limit (3 rpm -> 4th request gets 429)
	r3, _ := http.Get(baseURL + "/")
	if r3 != nil {
		r3.Body.Close()
	}
	r4, err := http.Get(baseURL + "/")
	if err != nil || r4.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on 4th req, got %v %v", r4, err)
	}
	r4.Body.Close()

	// Maintenance Mode -> 503
	_, err = sm.Update(cpSite.ID, siteUpdateOpts{
		BindIP: "127.0.0.1", Port: updated.Port, Mode: "static", Maintenance: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	rMaint, err := http.Get(baseURL + "/")
	if err != nil || rMaint.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 in maintenance mode, got %v %v", rMaint, err)
	}
	rMaint.Body.Close()

	// Backup Create & Cron Exec
	bkpFile, bsz, err := sm.CreateBackup(cpSite.ID)
	if err != nil || bkpFile == "" || bsz == 0 {
		t.Fatalf("CreateBackup failed: %s %d %v", bkpFile, bsz, err)
	}
	sm.mu.Lock()
	st := sm.sites[cpSite.ID]
	st.Crons = []siteCronJob{{ID: "j1", Name: "echo-test", IntervalMin: 60, Command: "echo CRON-OK", Enabled: true}}
	sm.sites[cpSite.ID] = st
	sm.mu.Unlock()
	out, status, err := sm.execCronJob(cpSite.ID, "j1")
	if err != nil || status != "ok" || !strings.Contains(out, "CRON-OK") {
		t.Fatalf("execCronJob failed: status=%s out=%q err=%v", status, out, err)
	}

	// 7. Internal DNS & Ad Sinkhole
	dm := newDNSManager(dir, sm)
	defer dm.Stop()
	if err := dm.Save(dnsConfig{
		Enabled:  false,
		BindAddr: "127.0.0.1:0",
		Upstream: "1.1.1.1:53",
		AdBlock:  true,
		Records:  []dnsRecord{{Domain: "portal.lan", IP: "10.10.10.5"}},
	}); err != nil {
		t.Fatal("dns Save:", err)
	}
	if act, ip := dm.resolveLocalOrBlocked("portal.lan"); act != "local" || ip.String() != "10.10.10.5" {
		t.Fatalf("expected local 10.10.10.5, got %s %v", act, ip)
	}
	if act, ip := dm.resolveLocalOrBlocked("ads.doubleclick.net"); act != "blocked" || ip.String() != "0.0.0.0" {
		t.Fatalf("expected blocked 0.0.0.0, got %s %v", act, ip)
	}

	// 8. Firewall & IP Ban
	fm := newFirewallManager(dir)
	if err := fm.Ban("203.0.113.9", "scanner", "admin"); err != nil {
		t.Fatal("fw Ban:", err)
	}
	if !fm.IsBanned("203.0.113.9:54321") {
		t.Fatal("expected 203.0.113.9 to be banned")
	}
	fm.Unban("203.0.113.9")
	if fm.IsBanned("203.0.113.9:54321") {
		t.Fatal("expected 203.0.113.9 to be unbanned")
	}

	// 9. Built-in Uptime Monitor
	um := newUptimeManager(dir, am, sm)
	defer um.Close()
	mon, err := um.Add("Test Upstream", "http", upstream.URL, 30)
	if err != nil {
		t.Fatal("uptime Add:", err)
	}
	beat, err := um.Probe(mon.ID)
	if err != nil || !beat.OK || beat.Status != 200 {
		t.Fatalf("expected UP 200 beat, got %+v %v", beat, err)
	}

	// 10. VPN Anonymity & OPSEC Hardening Suite
	an := newAnonManager(dir, nil)
	defer an.Close()
	if err := an.Save(anonConfig{
		RotateEnabled:   true,
		RotateIntervalM: 15,
		DoHProvider:     "mullvad",
		BlockQUIC:       true,
		BlockWebRTCSTUN: true,
		ForceIPv4Only:   true,
	}); err != nil {
		t.Fatal("anon Save:", err)
	}
	ovRaw, err := os.ReadFile(an.overlayPath)
	if err != nil || !strings.Contains(string(ovRaw), "dns.mullvad.net") || !strings.Contains(string(ovRaw), "19302") || !strings.Contains(string(ovRaw), "ipv4_only") {
		t.Fatalf("bad anon overlay: %v %s", err, string(ovRaw))
	}
	mac := generateRandomMAC()
	if len(mac) != 17 || strings.Count(mac, ":") != 5 {
		t.Fatalf("bad random MAC: %q", mac)
	}
	sc, chks, _ := an.RunDeepAudit()
	if sc < 0 || sc > 100 || len(chks) < 4 {
		t.Fatalf("unexpected deep audit: score=%d checks=%d", sc, len(chks))
	}

	// 11. Tor Engine: torrc generation (VPN->Tor + CookieAuth + HiddenService v3), Auto-Rotate & sing-box profile
	tm := newTorManager(dir, sm)
	defer tm.Close()
	if !tm.cfg.AutoRotate || tm.cfg.RotateIntervalSec != 300 {
		t.Fatalf("expected default Tor AutoRotate=true 300s, got %+v", tm.cfg)
	}
	if err := tm.SetAutoRotate(true, 10); err != nil {
		t.Fatal("SetAutoRotate:", err)
	}
	if tm.Status().Config.RotateIntervalSec != 30 {
		t.Fatalf("expected Tor RotateIntervalSec clamped to 30s, got %d", tm.Status().Config.RotateIntervalSec)
	}
	tm.cfg.Mode = "vpn_tor"
	tm.cfg.OnionSites[cpSite.ID] = true
	if err := tm.writeTorrcLocked(); err != nil {
		t.Fatal("writeTorrc:", err)
	}
	rcRaw, err := os.ReadFile(tm.torrc)
	if err != nil || !strings.Contains(string(rcRaw), "Socks5Proxy 127.0.0.1:17890") || !strings.Contains(string(rcRaw), "CookieAuthentication 1") || !strings.Contains(string(rcRaw), "HiddenServiceVersion 3") {
		t.Fatalf("bad torrc: %v %s", err, string(rcRaw))
	}
	profName, err := tm.CreateSingBoxProfile()
	if err != nil || profName != "tor-exit" {
		t.Fatalf("CreateSingBoxProfile failed: %s %v", profName, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "tor-exit.json")); err != nil {
		t.Fatalf("expected tor-exit.json: %v", err)
	}
}

func TestMultiHopVPNChain(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "profiles")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	// Create 3 mock SOCKS5 sing-box profiles (eligible single-outbound)
	for _, p := range []struct {
		name string
		ip   string
		port int
	}{
		{"hop-de", "198.51.100.1", 1080},
		{"hop-nl", "198.51.100.2", 1080},
		{"hop-ch", "198.51.100.3", 1080},
	} {
		doc := map[string]any{
			"inbounds": []map[string]any{{
				"type":        "mixed",
				"tag":         "mixed-in",
				"listen":      "127.0.0.1",
				"listen_port": 17890,
			}},
			"outbounds": []map[string]any{{
				"type":        "socks",
				"tag":         "proxy",
				"server":      p.ip,
				"server_port": p.port,
			}},
		}
		b, _ := json.Marshal(doc)
		if err := os.WriteFile(filepath.Join(dir, p.name+".json"), b, 0600); err != nil {
			t.Fatal(err)
		}
	}

	cm := newChainManager(dir)

	// Reject tor-exit in hops (prevents 17890 <-> 9050 loop)
	if _, err := cm.Save("bad-loop", []string{"hop-de", "tor-exit"}, true); err == nil {
		t.Fatal("expected tor-exit to be rejected as a VPN chain hop")
	}
	// Reject duplicates
	if _, err := cm.Save("bad-dup", []string{"hop-de", "hop-de"}, false); err == nil {
		t.Fatal("expected duplicate hop to be rejected")
	}

	// Build 3-hop VPN chain -> Tor
	ch, err := cm.Save("eu-triple-tor", []string{"hop-de", "hop-nl", "hop-ch"}, true)
	if err != nil {
		t.Fatalf("chain Save failed: %v", err)
	}
	if !ch.EndWithTor || len(ch.Hops) != 3 {
		t.Fatalf("unexpected chain: %+v", ch)
	}

	// Verify compiled sing-box detour sequence: hop-0 <- hop-1 <- proxy
	raw, err := os.ReadFile(filepath.Join(dir, ch.ProfileName+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Outbounds []map[string]any `json:"outbounds"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	byTag := map[string]map[string]any{}
	for _, ob := range parsed.Outbounds {
		if tag, ok := ob["tag"].(string); ok {
			byTag[tag] = ob
		}
	}
	if byTag["hop-0"]["server"] != "198.51.100.1" || byTag["hop-0"]["detour"] != nil {
		t.Fatalf("bad hop-0: %+v", byTag["hop-0"])
	}
	if byTag["hop-1"]["server"] != "198.51.100.2" || byTag["hop-1"]["detour"] != "hop-0" {
		t.Fatalf("bad hop-1: %+v", byTag["hop-1"])
	}
	if byTag["proxy"]["server"] != "198.51.100.3" || byTag["proxy"]["detour"] != "hop-1" {
		t.Fatalf("bad proxy hop: %+v", byTag["proxy"])
	}

	// Verify FindByProfile, Update, real TCP TestChain, AutoBuild, and Delete
	if got := cm.FindByProfile(ch.ProfileName); got == nil || got.ID != ch.ID {
		t.Fatalf("FindByProfile failed: %+v", got)
	}
	upd, err := cm.Update(ch.ID, "eu-updated-tor", []string{"hop-ch", "hop-de"}, true, "{ch},{is}")
	if err != nil || upd.Name != "eu-updated-tor" || upd.TorExitNodes != "{ch},{is}" || len(upd.Hops) != 2 {
		t.Fatalf("Update failed: %+v %v", upd, err)
	}

	// Spin up 2 real local TCP listeners to test TestChain & AutoBuild with real probes
	ln1, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln1.Close()
	ln2, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln2.Close()

	for idx, ln := range []net.Listener{ln1, ln2} {
		tcpAddr := ln.Addr().(*net.TCPAddr)
		doc := map[string]any{
			"inbounds": []map[string]any{{
				"type": "mixed", "tag": "mixed-in", "listen": "127.0.0.1", "listen_port": 17890,
			}},
			"outbounds": []map[string]any{{
				"type": "socks", "tag": "proxy", "server": "127.0.0.1", "server_port": tcpAddr.Port,
			}},
		}
		b, _ := json.Marshal(doc)
		pname := "live-a"
		if idx == 1 {
			pname = "live-b"
		}
		if err := os.WriteFile(filepath.Join(dir, pname+".json"), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	liveCh, err := cm.Save("live-2hop", []string{"live-a", "live-b"}, true, "{nl}")
	if err != nil {
		t.Fatal("live Save:", err)
	}
	testRes, err := cm.TestChain(liveCh.ID, nil)
	if err != nil || !testRes.AllHopsOK || len(testRes.Hops) != 2 || testRes.TotalHopMS < 2 {
		t.Fatalf("TestChain failed: %+v %v", testRes, err)
	}
	autoCh, err := cm.AutoBuild("auto-test", 2, true, "{ch}")
	if err != nil || len(autoCh.Hops) != 2 || !autoCh.EndWithTor || autoCh.OPSECScore < 70 {
		t.Fatalf("AutoBuild failed: %+v %v", autoCh, err)
	}

	// Simulate Hop 2 ("live-b") dying and verify HealChain auto-replaces it with healthy "live-c"
	_ = ln2.Close()
	ln3, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln3.Close()
	docC := map[string]any{
		"inbounds": []map[string]any{{
			"type": "mixed", "tag": "mixed-in", "listen": "127.0.0.1", "listen_port": 17890,
		}},
		"outbounds": []map[string]any{{
			"type": "socks", "tag": "proxy", "server": "127.0.0.1", "server_port": ln3.Addr().(*net.TCPAddr).Port,
		}},
	}
	bc, _ := json.Marshal(docC)
	if err := os.WriteFile(filepath.Join(dir, "live-c.json"), bc, 0600); err != nil {
		t.Fatal(err)
	}
	healed, evs, healedCh, err := cm.HealChain(liveCh.ID, nil)
	if err != nil || !healed || len(evs) != 1 || evs[0].OldHop != "live-b" || evs[0].NewHop != "live-c" || len(healedCh.FailoverLog) != 1 {
		t.Fatalf("HealChain failed: healed=%v evs=%+v ch=%+v err=%v", healed, evs, healedCh, err)
	}

	// Verify Access Server client can be assigned both a pure N-Hop VPN Chain and a Chain -> Tor exit
	vpnOnlyCh, err := cm.SaveWithOpts("vpn-only-2hop", []string{"live-a", "live-c"}, false, true, "")
	if err != nil {
		t.Fatal("vpn-only Save:", err)
	}
	job := tcpJob{
		Clients: []reservation{
			{ID: 1, Name: "u-chain-tor", IP: "10.88.0.2", Exit: liveCh.ProfileName},
			{ID: 2, Name: "u-chain-vpn", IP: "10.88.0.3", Exit: vpnOnlyCh.ProfileName},
		},
	}
	if err := job.resolveExits(dir); err != nil {
		t.Fatalf("resolveExits for chains failed: %v", err)
	}
	cfgBytes, err := job.exitConfig("ov1", "198.18.0.1/30")
	if err != nil {
		t.Fatalf("exitConfig for chains failed: %v", err)
	}
	cfgStr := string(cfgBytes)
	if !strings.Contains(cfgStr, `"server_port":9053`) || !strings.Contains(cfgStr, `"detour":"profile1-hop-0"`) {
		t.Fatalf("unexpected chain exitConfig: %s", cfgStr)
	}

	if err := cm.Delete(ch.ID); err != nil {
		t.Fatal("Delete:", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ch.ProfileName+".json")); !os.IsNotExist(err) {
		t.Fatalf("expected compiled profile to be removed on Delete")
	}
}

func TestFleetDecoyVaultDuressAndReality(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "profiles")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}

	// 1. Multi-Node Fleet Control against a mock remote LINKA node
	mockRemote := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer lk_test_secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/api/overview":
			_ = json.NewEncoder(w).Encode(map[string]any{"version": "1.28.5", "state": "active", "exit_mode": "vpn_tor", "tor_exit_ip": "185.220.101.1"})
		case "/api/topology":
			_ = json.NewEncoder(w).Encode(map[string]any{"online_users": 3, "total_users": 5})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
		}
	}))
	defer mockRemote.Close()

	fm := newFleetManager(dir)
	fn, err := fm.Add("DE-Node", mockRemote.URL, "lk_test_secret", "exit", "DE")
	if err != nil || !fn.Online || fn.TorExitIP != "185.220.101.1" || fn.OnlineUsers != 3 {
		t.Fatalf("fleet Add/Probe failed: %+v %v", fn, err)
	}

	// 2. Decoy Traffic config & normalization
	dm := newDecoyManager(dir, nil)
	defer dm.Close()
	if err := dm.Save(decoyConfig{Enabled: false, Intensity: "high", RouteVia: "tor"}); err != nil {
		t.Fatal("decoy Save:", err)
	}
	if st := dm.Status(); st.Config.Intensity != "high" || st.Config.MinDelaySec != 5 {
		t.Fatalf("unexpected decoy status: %+v", st)
	}

	// 3. AES-256-GCM Encrypted Vault Seal + Wrong Passphrase Rejection + Restore
	samplePath := filepath.Join(dir, "sample.json")
	_ = os.WriteFile(samplePath, []byte(`{"secret":"ok"}`), 0600)
	vm := newVaultManager(dir)
	env, err := vm.Seal("MasterPass123!")
	if err != nil || env.FileCount < 1 {
		t.Fatalf("vault Seal failed: %+v %v", env, err)
	}
	if _, err := vm.Decrypt("WrongPass"); err == nil {
		t.Fatal("expected Decrypt to fail with wrong passphrase")
	}
	_ = os.Remove(samplePath)
	restored, err := vm.Restore("MasterPass123!")
	if err != nil || restored < 1 {
		t.Fatalf("vault Restore failed: n=%d err=%v", restored, err)
	}
	if b, err := os.ReadFile(samplePath); err != nil || string(b) != `{"secret":"ok"}` {
		t.Fatalf("restored file mismatch: %v %q", err, string(b))
	}

	// 4. Duress Password verification & separation from primary password
	auth, genPass, err := newWebAuth(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := auth.SetDuressPassword(genPass); err == nil {
		t.Fatal("expected error when duress password equals primary password")
	}
	if err := auth.SetDuressPassword("Panic999!"); err != nil {
		t.Fatal("SetDuressPassword:", err)
	}
	if !auth.DuressEnabled() || !auth.VerifyDuress("admin", "Panic999!") || auth.Verify("admin", "Panic999!") {
		t.Fatal("duress verification failed")
	}

	// 5. VLESS + XTLS-Reality keypair, client creation, sing-box check & vless:// URI export
	rm := newRealityManager(dir)
	if rm.cfg.PublicKey == "" || rm.cfg.PrivateKey == "" || rm.cfg.ShortID == "" {
		t.Fatalf("expected auto-generated Reality X25519 keys, got %+v", rm.cfg)
	}
	rcl, err := rm.AddClient("alice")
	if err != nil || rcl.UUID == "" {
		t.Fatalf("Reality AddClient failed: %+v %v", rcl, err)
	}
	if _, err := rm.compileLocked(); err != nil {
		t.Fatalf("Reality compileLocked/sing-box check failed: %v", err)
	}
	uri, _, err := rm.ExportURI(rcl.ID, "89.46.217.13")
	if err != nil || !strings.HasPrefix(uri, "vless://"+rcl.UUID+"@89.46.217.13:8443?") || !strings.Contains(uri, "security=reality") {
		t.Fatalf("bad Reality URI: %q %v", uri, err)
	}
}

func TestAntiDPITGBotPortalIDSAndBackups(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "profiles")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}

	// 1. Self-Healing Anti-DPI Engine
	ad := newAntiDPIManager(dir, nil)
	defer ad.Close()
	if err := ad.Save(antiDPIConfig{Enabled: false, CheckIntervalS: 30, LatencySpikeMS: 1200, AutoHealChain: true}); err != nil {
		t.Fatal("antiDPI Save:", err)
	}
	if st := ad.Status(); st.Config.CheckIntervalS != 30 || !st.Config.AutoHealChain {
		t.Fatalf("unexpected antiDPI status: %+v", st)
	}

	// 2. Telegram Ops & User Bot command auth & config
	tg := newTGBotManager(dir, nil)
	defer tg.Close()
	if err := tg.Save(tgBotConfig{Enabled: false, BotToken: "123:TEST", AdminChatIDs: []int64{42}, AllowUserPortal: true}); err != nil {
		t.Fatal("tg Save:", err)
	}
	if !tg.isAdmin(42) || tg.isAdmin(99) {
		t.Fatal("tg isAdmin mismatch")
	}
	if rep := tg.handleCommand(42, "/help"); !strings.Contains(rep, "/rotate") {
		t.Fatalf("unexpected /help reply: %q", rep)
	}

	// 3. Accounting, Quota/Expiry Plans & Portal token
	pm := newPortalManager(dir, nil)
	defer pm.Close()
	pl, err := pm.SavePlan(1, 2, 50.5, "2030-01-01", true, "VIP")
	if err != nil || pl.QuotaGB != 50.5 || len(pl.Token) < 16 {
		t.Fatalf("SavePlan failed: %+v %v", pl, err)
	}
	newTok, err := pm.RegenToken(1, 2)
	if err != nil || newTok == pl.Token {
		t.Fatalf("RegenToken failed: %q %v", newTok, err)
	}

	// 4. IDS/IPS & Threat IP detection
	im := newIDSManager(dir, nil)
	defer im.Close()
	if isPublicBanCandidate("127.0.0.1") || isPublicBanCandidate("192.168.1.5") || !isPublicBanCandidate("203.0.113.55") {
		t.Fatal("isPublicBanCandidate logic failed")
	}

	// 5. Encrypted Cloud Auto-Backup & Disaster Recovery
	_ = os.WriteFile(filepath.Join(dir, "bk-test.json"), []byte(`{"ok":true}`), 0600)
	mockSrv := &webServer{vault: newVaultManager(dir)}
	bm := newBackupManager(dir, mockSrv)
	defer bm.Close()
	rec, err := bm.RunNow("BackupSecret99!")
	if err != nil || rec.FileCount < 1 || rec.SizeBytes < 50 {
		t.Fatalf("backup RunNow failed: %+v %v", rec, err)
	}
	_ = os.Remove(filepath.Join(dir, "bk-test.json"))
	restored, err := bm.RestoreByID(rec.ID, "BackupSecret99!")
	if err != nil || restored < 1 {
		t.Fatalf("backup RestoreByID failed: n=%d err=%v", restored, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "bk-test.json")); err != nil {
		t.Fatalf("expected bk-test.json restored: %v", err)
	}
}

func TestConnectionsHoneypotBenchmarkAndGeoMap(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "profiles")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}

	// 1. Honeypot HTTP Canary detection & TCP trap listener
	hm := newHoneypotManager(dir, nil)
	defer hm.Close()
	if err := hm.Save(honeypotConfig{Enabled: true, AutoBan: false, TrapPorts: []int{}, CanaryPaths: []string{"/wp-admin", "/.env"}}); err != nil {
		t.Fatal("honeypot Save:", err)
	}
	reqTrap := httptest.NewRequest("GET", "/wp-admin/login.php", nil)
	if !hm.CheckHTTPCanary(reqTrap) {
		t.Fatal("expected /wp-admin/login.php to trigger HTTP canary")
	}
	reqSafe := httptest.NewRequest("GET", "/api/overview", nil)
	if hm.CheckHTTPCanary(reqSafe) {
		t.Fatal("normal API path should not trigger HTTP canary")
	}

	// 2. Benchmark real TCP jitter measurement against a local listener
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	avg, jit, loss := measureTCPJitter("127.0.0.1", ln.Addr().(*net.TCPAddr).Port, 4)
	if loss != 0 || avg <= 0 || jit < 0 {
		t.Fatalf("unexpected jitter probe: avg=%v jit=%v loss=%d", avg, jit, loss)
	}

	// 3. Offline GeoMap coordinate lookup
	if c, ok := lookupCoord("CH"); !ok || c.Name != "Switzerland" {
		t.Fatalf("expected CH -> Switzerland, got %+v %v", c, ok)
	}
}
