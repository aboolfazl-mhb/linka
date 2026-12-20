package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/subtle"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type sitePathRoute struct {
	Prefix string `json:"prefix"` // e.g. /api, /docs
	Action string `json:"action"` // proxy | redirect | static
	Target string `json:"target"` // URL or local dir
}

type siteAccessLog struct {
	At     string `json:"at"`
	IP     string `json:"ip"`
	Method string `json:"method"`
	Path   string `json:"path"`
	Status int    `json:"status"`
	Bytes  int64  `json:"bytes"`
	MS     int64  `json:"ms"`
}

type hostedSite struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Mode        string          `json:"mode"` // "static" or "proxy"
	ProxyTarget string          `json:"proxy_target,omitempty"`
	UseTLS      bool            `json:"use_tls,omitempty"`
	BasicUser   string          `json:"basic_user,omitempty"`
	BasicSalt   string          `json:"basic_salt,omitempty"`
	BasicHash   string          `json:"basic_hash,omitempty"`
	BindIP      string          `json:"bind_ip"`
	Port        int             `json:"port"`
	RootDir     string          `json:"root_dir"`
	IndexFile     string            `json:"index_file,omitempty"`
	AutoIndex     bool              `json:"auto_index,omitempty"`
	AllowedIPs    string            `json:"allowed_ips,omitempty"` // comma-separated IPs/CIDRs
	Routes        []sitePathRoute   `json:"routes,omitempty"`
	Maintenance   bool              `json:"maintenance,omitempty"`
	RateLimitRPM  int               `json:"rate_limit_rpm,omitempty"`
	EnableGzip    bool              `json:"enable_gzip,omitempty"`
	Error404      string            `json:"error_404,omitempty"`
	CustomHeaders map[string]string `json:"custom_headers,omitempty"`
	Crons         []siteCronJob     `json:"crons,omitempty"`
	AutoStart     bool              `json:"auto_start"`
	AccessSrvID int64           `json:"access_server_id,omitempty"`
	VIP         string          `json:"vip,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

type siteRuntime struct {
	srv         *http.Server
	ln          net.Listener
	activeConns atomic.Int64
	totalReqs   atomic.Int64
	totalBytes  atomic.Int64
	rateMu      sync.Mutex
	lastBytes   int64
	lastRateAt  time.Time
	lastBps     float64
	logMu       sync.Mutex
	logs        []siteAccessLog
	startedAt   time.Time
}

type siteCountingRW struct {
	http.ResponseWriter
	counter *atomic.Int64
	status  int
	written int64
}

func (w *siteCountingRW) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *siteCountingRW) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	if n > 0 {
		w.written += int64(n)
		w.counter.Add(int64(n))
	}
	return n, err
}

func (rt *siteRuntime) recordLog(entry siteAccessLog) {
	rt.logMu.Lock()
	rt.logs = append(rt.logs, entry)
	if len(rt.logs) > 120 {
		rt.logs = rt.logs[len(rt.logs)-120:]
	}
	rt.logMu.Unlock()
}

func (rt *siteRuntime) recentLogs() []siteAccessLog {
	rt.logMu.Lock()
	defer rt.logMu.Unlock()
	out := make([]siteAccessLog, len(rt.logs))
	for i := range rt.logs {
		out[i] = rt.logs[len(rt.logs)-1-i]
	}
	return out
}

func (rt *siteRuntime) sampleBps() float64 {
	rt.rateMu.Lock()
	defer rt.rateMu.Unlock()
	now := time.Now()
	cur := rt.totalBytes.Load()
	if rt.lastRateAt.IsZero() {
		rt.lastBytes = cur
		rt.lastRateAt = now
		return 0
	}
	dt := now.Sub(rt.lastRateAt).Seconds()
	if dt >= 0.4 {
		delta := cur - rt.lastBytes
		if delta < 0 {
			delta = 0
		}
		rt.lastBps = float64(delta) / dt
		rt.lastBytes = cur
		rt.lastRateAt = now
	}
	return rt.lastBps
}

type siteManager struct {
	mu        sync.RWMutex
	dir       string
	metaPath  string
	sitesRoot string
	sites     map[string]hostedSite
	running   map[string]*siteRuntime
}

func newSiteManager(dir string) *siteManager {
	root := filepath.Dir(dir)
	sm := &siteManager{
		dir:       dir,
		metaPath:  filepath.Join(root, "sites.json"),
		sitesRoot: filepath.Join(root, "sites"),
		sites:     map[string]hostedSite{},
		running:   map[string]*siteRuntime{},
	}
	sm.load()
	sm.autoStartAll()
	sm.startCronLoop()
	return sm
}

func (sm *siteManager) load() {
	var list []hostedSite
	if err := readJSON(sm.metaPath, &list); err != nil {
		return
	}
	sm.mu.Lock()
	for _, s := range list {
		if validName.MatchString(s.ID) {
			if s.Mode == "" {
				s.Mode = "static"
			}
			if s.IndexFile == "" {
				s.IndexFile = "index.html"
			}
			sm.sites[s.ID] = s
		}
	}
	sm.mu.Unlock()
}

func (sm *siteManager) saveLocked() error {
	list := make([]hostedSite, 0, len(sm.sites))
	for _, s := range sm.sites {
		list = append(list, s)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].CreatedAt.Before(list[j].CreatedAt) })
	return writeJSON(sm.metaPath, list)
}

func (sm *siteManager) autoStartAll() {
	sm.mu.RLock()
	var ids []string
	for id, s := range sm.sites {
		if s.AutoStart {
			ids = append(ids, id)
		}
	}
	sm.mu.RUnlock()
	for _, id := range ids {
		_ = sm.Start(id)
	}
}

type serverIPDTO struct {
	IP    string `json:"ip"`
	Iface string `json:"iface"`
	Label string `json:"label"`
}

func listServerIPs() []serverIPDTO {
	seen := map[string]bool{}
	out := []serverIPDTO{
		{IP: "0.0.0.0", Iface: "all", Label: "0.0.0.0 (All Interfaces)"},
	}
	seen["0.0.0.0"] = true
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 {
				continue
			}
			addrs, _ := iface.Addrs()
			for _, a := range addrs {
				ipNet, ok := a.(*net.IPNet)
				if !ok {
					continue
				}
				ip4 := ipNet.IP.To4()
				if ip4 == nil {
					continue
				}
				s := ip4.String()
				if seen[s] {
					continue
				}
				seen[s] = true
				out = append(out, serverIPDTO{
					IP:    s,
					Iface: iface.Name,
					Label: fmt.Sprintf("%s (%s)", s, iface.Name),
				})
			}
		}
	}
	if !seen["127.0.0.1"] {
		out = append(out, serverIPDTO{IP: "127.0.0.1", Iface: "lo", Label: "127.0.0.1 (loopback)"})
	}
	return out
}

func primaryLANIPv4() string {
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			if strings.HasPrefix(iface.Name, "docker") || strings.HasPrefix(iface.Name, "br-") || strings.HasPrefix(iface.Name, "veth") {
				continue
			}
			addrs, _ := iface.Addrs()
			for _, a := range addrs {
				if ipNet, ok := a.(*net.IPNet); ok {
					if ip4 := ipNet.IP.To4(); ip4 != nil && !ip4.IsLoopback() {
						return ip4.String()
					}
				}
			}
		}
	}
	return "127.0.0.1"
}

func slugSiteID(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	for _, r := range name {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
		case r == '-' || r == '_' || r == ' ' || r == '.':
			if b.Len() > 0 && b.String()[b.Len()-1] != '-' {
				b.WriteByte('-')
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 40 {
		out = out[:40]
	}
	return out
}

func pickFreePort(bindIP string, used map[int]bool) int {
	for p := 18080; p <= 18999; p++ {
		if used[p] {
			continue
		}
		ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", bindIP, p))
		if err == nil {
			ln.Close()
			return p
		}
	}
	return 0
}

func ipAllowed(remoteAddr, allowList string) bool {
	allowList = strings.TrimSpace(allowList)
	if allowList == "" {
		return true
	}
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	for _, tok := range strings.Split(allowList, ",") {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		if tok == "*" || tok == "0.0.0.0/0" {
			return true
		}
		if strings.Contains(tok, "/") {
			if _, ipNet, err := net.ParseCIDR(tok); err == nil && ipNet.Contains(ip) {
				return true
			}
		} else if eq := net.ParseIP(tok); eq != nil && eq.Equal(ip) {
			return true
		}
	}
	return false
}

func sanitizeRoutes(in []sitePathRoute) ([]sitePathRoute, error) {
	out := make([]sitePathRoute, 0, len(in))
	for _, r := range in {
		pfx := strings.TrimSpace(r.Prefix)
		act := strings.ToLower(strings.TrimSpace(r.Action))
		tgt := strings.TrimSpace(r.Target)
		if pfx == "" && tgt == "" {
			continue
		}
		if !strings.HasPrefix(pfx, "/") {
			pfx = "/" + pfx
		}
		switch act {
		case "proxy":
			u, err := url.Parse(tgt)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				return nil, fmt.Errorf("route %s: proxy target must be http:// or https://", pfx)
			}
		case "redirect":
			if tgt == "" {
				return nil, fmt.Errorf("route %s: redirect target required", pfx)
			}
		case "static":
			if !filepath.IsAbs(tgt) {
				return nil, fmt.Errorf("route %s: static target must be an absolute directory path", pfx)
			}
		default:
			return nil, fmt.Errorf("route %s: invalid action %q (use proxy, redirect, static)", pfx, act)
		}
		out = append(out, sitePathRoute{Prefix: pfx, Action: act, Target: tgt})
	}
	// Longest prefix first for accurate routing
	sort.SliceStable(out, func(i, j int) bool { return len(out[i].Prefix) > len(out[j].Prefix) })
	return out, nil
}

type siteCreateOpts struct {
	Name           string
	Mode           string
	ProxyTarget    string
	UseTLS         bool
	BasicUser      string
	BasicPass      string
	BindIP         string
	Port           int
	RootDir        string
	AutoIndex      bool
	AllowedIPs     string
	AccessServerID int64
}

type siteUpdateOpts struct {
	Name           string
	Mode           string
	ProxyTarget    string
	UseTLS         bool
	BindIP         string
	Port           int
	RootDir        string
	IndexFile      string
	AutoIndex      bool
	AllowedIPs     string
	Routes         []sitePathRoute
	Maintenance    bool
	RateLimitRPM   int
	EnableGzip     bool
	Error404       string
	CustomHeaders  map[string]string
	BasicUser      string
	BasicPass      string
	ClearBasicAuth bool
}

func (sm *siteManager) Create(opts siteCreateOpts) (hostedSite, error) {
	name := strings.TrimSpace(opts.Name)
	if name == "" {
		return hostedSite{}, errors.New("site name is required")
	}
	id := slugSiteID(name)
	if id == "" || !validName.MatchString(id) {
		return hostedSite{}, errors.New("invalid site name (use letters/numbers)")
	}
	mode := strings.ToLower(strings.TrimSpace(opts.Mode))
	if mode == "" {
		mode = "static"
	}
	if mode != "static" && mode != "proxy" {
		return hostedSite{}, errors.New("mode must be static or proxy")
	}
	proxyTarget := strings.TrimSpace(opts.ProxyTarget)
	if mode == "proxy" {
		u, err := url.Parse(proxyTarget)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return hostedSite{}, errors.New("valid http:// or https:// proxy target is required")
		}
	}

	bindIP := strings.TrimSpace(opts.BindIP)
	if bindIP == "" {
		bindIP = primaryLANIPv4()
	}
	if ip := net.ParseIP(bindIP); ip == nil || ip.To4() == nil {
		return hostedSite{}, errors.New("bind IP must be a valid IPv4 address")
	}

	sm.mu.Lock()
	if _, exists := sm.sites[id]; exists {
		sm.mu.Unlock()
		return hostedSite{}, errors.New("a site with this name already exists")
	}
	used := map[int]bool{}
	for _, s := range sm.sites {
		used[s.Port] = true
	}
	port := opts.Port
	if port == 0 {
		port = pickFreePort(bindIP, used)
		if port == 0 {
			sm.mu.Unlock()
			return hostedSite{}, errors.New("no free port available in 18080-18999")
		}
	} else if port < 1024 || port > 65535 {
		sm.mu.Unlock()
		return hostedSite{}, errors.New("port must be between 1024 and 65535")
	}

	rootDir := strings.TrimSpace(opts.RootDir)
	if rootDir == "" {
		rootDir = filepath.Join(sm.sitesRoot, id)
	} else if !filepath.IsAbs(rootDir) {
		sm.mu.Unlock()
		return hostedSite{}, errors.New("custom document root must be an absolute path")
	}

	if mode == "static" {
		if err := os.MkdirAll(rootDir, 0700); err != nil {
			sm.mu.Unlock()
			return hostedSite{}, err
		}
		indexPath := filepath.Join(rootDir, "index.html")
		if _, err := os.Stat(indexPath); os.IsNotExist(err) {
			scheme := "http"
			if opts.UseTLS {
				scheme = "https"
			}
			starter := fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>%s · LINKA Internal Site</title>
  <style>
    body { margin:0; font-family:system-ui,sans-serif; background:#09090b; color:#fafafa; display:grid; place-items:center; min-height:100vh; }
    .card { background:#111114; border:1px solid rgba(255,255,255,.1); border-radius:12px; padding:28px 34px; max-width:520px; }
    h1 { margin:0 0 8px; font-size:22px; color:#38bdf8; }
    p { margin:0 0 12px; color:#a1a1aa; line-height:1.6; font-size:14px; }
    code { background:#18181b; padding:2px 6px; border-radius:4px; color:#34d399; }
  </style>
</head>
<body>
  <div class="card">
    <h1>%s</h1>
    <p>Hosted automatically by <strong>LINKA Internal Web Hosting</strong>.</p>
    <p>Address: <code>%s://%s:%d</code></p>
    <p>Manage files, IP bindings, path routes &amp; access logs from the LINKA cPanel workspace.</p>
  </div>
</body>
</html>
`, name, name, scheme, bindIP, port)
			_ = os.WriteFile(indexPath, []byte(starter), 0600)
		}
	} else {
		_ = os.MkdirAll(rootDir, 0700)
	}

	site := hostedSite{
		ID:          id,
		Name:        name,
		Mode:        mode,
		ProxyTarget: proxyTarget,
		UseTLS:      opts.UseTLS,
		BindIP:      bindIP,
		Port:        port,
		RootDir:     rootDir,
		IndexFile:   "index.html",
		AutoIndex:   opts.AutoIndex,
		AllowedIPs:  strings.TrimSpace(opts.AllowedIPs),
		AutoStart:   true,
		AccessSrvID: opts.AccessServerID,
		CreatedAt:   time.Now().UTC(),
	}
	if u := strings.TrimSpace(opts.BasicUser); u != "" && opts.BasicPass != "" {
		salt := randomHex(16)
		site.BasicUser = u
		site.BasicSalt = salt
		site.BasicHash = hashPassword(opts.BasicPass, salt)
	}
	sm.sites[id] = site
	if err := sm.saveLocked(); err != nil {
		delete(sm.sites, id)
		sm.mu.Unlock()
		return hostedSite{}, err
	}
	sm.mu.Unlock()

	if err := sm.Start(id); err != nil {
		sm.mu.Lock()
		delete(sm.sites, id)
		_ = sm.saveLocked()
		sm.mu.Unlock()
		return hostedSite{}, fmt.Errorf("bind %s:%d failed: %w", bindIP, port, err)
	}

	if opts.AccessServerID > 0 && db != nil {
		if servers, err := accessList(db); err == nil {
			for _, srv := range servers {
				if srv.ID == opts.AccessServerID {
					ws := webService{
						Name:    name,
						Target:  fmt.Sprintf("%s:%d", bindIP, port),
						Enabled: true,
					}
					if err := saveService(sm.dir, srv, ws, "save"); err == nil {
						if svcs, err := servicesFor(srv.ID); err == nil {
							for _, item := range svcs {
								if item.Name == name {
									sm.mu.Lock()
									s := sm.sites[id]
									s.VIP = item.VIP
									sm.sites[id] = s
									_ = sm.saveLocked()
									site = s
									sm.mu.Unlock()
									break
								}
							}
						}
					}
					break
				}
			}
		}
	}

	return site, nil
}

func (sm *siteManager) Update(id string, opts siteUpdateOpts) (hostedSite, error) {
	sm.mu.Lock()
	site, ok := sm.sites[id]
	if !ok {
		sm.mu.Unlock()
		return hostedSite{}, errors.New("site not found")
	}
	wasRunning := sm.running[id] != nil
	sm.mu.Unlock()

	if n := strings.TrimSpace(opts.Name); n != "" {
		site.Name = n
	}
	if m := strings.ToLower(strings.TrimSpace(opts.Mode)); m != "" {
		if m != "static" && m != "proxy" {
			return hostedSite{}, errors.New("mode must be static or proxy")
		}
		site.Mode = m
	}
	if site.Mode == "proxy" {
		pt := strings.TrimSpace(opts.ProxyTarget)
		if pt == "" {
			pt = site.ProxyTarget
		}
		u, err := url.Parse(pt)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return hostedSite{}, errors.New("valid http:// or https:// proxy target is required")
		}
		site.ProxyTarget = pt
	} else {
		site.ProxyTarget = strings.TrimSpace(opts.ProxyTarget)
	}
	if ip := strings.TrimSpace(opts.BindIP); ip != "" {
		if parsed := net.ParseIP(ip); parsed == nil || parsed.To4() == nil {
			return hostedSite{}, errors.New("invalid IPv4 bind address")
		}
		site.BindIP = ip
	}
	if opts.Port > 0 {
		if opts.Port < 1024 || opts.Port > 65535 {
			return hostedSite{}, errors.New("port must be between 1024 and 65535")
		}
		site.Port = opts.Port
	}
	if rd := strings.TrimSpace(opts.RootDir); rd != "" {
		if !filepath.IsAbs(rd) {
			return hostedSite{}, errors.New("document root must be an absolute path")
		}
		if err := os.MkdirAll(rd, 0700); err != nil {
			return hostedSite{}, err
		}
		site.RootDir = rd
	}
	if idx := strings.TrimSpace(opts.IndexFile); idx != "" {
		site.IndexFile = filepath.Base(idx)
	}
	site.UseTLS = opts.UseTLS
	site.AutoIndex = opts.AutoIndex
	site.AllowedIPs = strings.TrimSpace(opts.AllowedIPs)
	site.Maintenance = opts.Maintenance
	if opts.RateLimitRPM < 0 {
		opts.RateLimitRPM = 0
	}
	site.RateLimitRPM = opts.RateLimitRPM
	site.EnableGzip = opts.EnableGzip
	site.Error404 = strings.TrimPrefix(strings.TrimSpace(opts.Error404), "/")
	if opts.CustomHeaders != nil {
		cleanH := map[string]string{}
		for k, v := range opts.CustomHeaders {
			k = strings.TrimSpace(k)
			v = strings.TrimSpace(v)
			if k != "" && v != "" && !strings.ContainsAny(k+v, "\r\n") {
				cleanH[k] = v
			}
		}
		site.CustomHeaders = cleanH
	}

	if opts.Routes != nil {
		cleanRoutes, err := sanitizeRoutes(opts.Routes)
		if err != nil {
			return hostedSite{}, err
		}
		site.Routes = cleanRoutes
	}

	if opts.ClearBasicAuth {
		site.BasicUser = ""
		site.BasicSalt = ""
		site.BasicHash = ""
	} else if u := strings.TrimSpace(opts.BasicUser); u != "" && opts.BasicPass != "" {
		salt := randomHex(16)
		site.BasicUser = u
		site.BasicSalt = salt
		site.BasicHash = hashPassword(opts.BasicPass, salt)
	}

	if wasRunning {
		_ = sm.Stop(id)
	}

	sm.mu.Lock()
	site.AutoStart = wasRunning
	sm.sites[id] = site
	err := sm.saveLocked()
	sm.mu.Unlock()
	if err != nil {
		return hostedSite{}, err
	}
	if wasRunning {
		if err := sm.Start(id); err != nil {
			return site, fmt.Errorf("saved config, but restart on %s:%d failed: %w", site.BindIP, site.Port, err)
		}
	}
	return site, nil
}

func makeStaticHandler(rootDir, indexFile, error404 string, autoIndex bool) http.Handler {
	if indexFile == "" {
		indexFile = "index.html"
	}
	fs := http.FileServer(http.Dir(rootDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isDotPath(r.URL.Path) {
			http.Error(w, "403 Forbidden (dotfiles protected)", http.StatusForbidden)
			return
		}
		rel := strings.TrimPrefix(filepath.Clean("/"+r.URL.Path), "/")
		full := filepath.Join(rootDir, rel)
		st, err := os.Stat(full)
		if err != nil && os.IsNotExist(err) && error404 != "" {
			errFile := filepath.Join(rootDir, filepath.Clean("/"+error404))
			if data, rerr := os.ReadFile(errFile); rerr == nil {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write(data)
				return
			}
		}
		if err == nil && st.IsDir() {
			idx := filepath.Join(full, indexFile)
			if _, ierr := os.Stat(idx); ierr == nil {
				http.ServeFile(w, r, idx)
				return
			}
			if !autoIndex {
				http.Error(w, "403 Directory listing disabled", http.StatusForbidden)
				return
			}
		}
		fs.ServeHTTP(w, r)
	})
}

func (sm *siteManager) Start(id string) error {
	sm.mu.Lock()
	site, ok := sm.sites[id]
	if !ok {
		sm.mu.Unlock()
		return errors.New("site not found")
	}
	if _, running := sm.running[id]; running {
		sm.mu.Unlock()
		return nil
	}
	addr := fmt.Sprintf("%s:%d", site.BindIP, site.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		sm.mu.Unlock()
		return err
	}

	var coreHandler http.Handler
	if site.Mode == "proxy" {
		targetURL, err := url.Parse(site.ProxyTarget)
		if err != nil {
			ln.Close()
			sm.mu.Unlock()
			return err
		}
		rp := httputil.NewSingleHostReverseProxy(targetURL)
		rp.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
		coreHandler = rp
	} else {
		coreHandler = makeStaticHandler(site.RootDir, site.IndexFile, site.Error404, site.AutoIndex)
	}

	// Precompile per-path route handlers
	type compiledRoute struct {
		prefix  string
		action  string
		target  string
		handler http.Handler
	}
	compiled := make([]compiledRoute, 0, len(site.Routes))
	for _, rt := range site.Routes {
		cr := compiledRoute{prefix: rt.Prefix, action: rt.Action, target: rt.Target}
		switch rt.Action {
		case "proxy":
			if u, err := url.Parse(rt.Target); err == nil {
				rp := httputil.NewSingleHostReverseProxy(u)
				rp.Transport = &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
				cr.handler = http.StripPrefix(strings.TrimSuffix(rt.Prefix, "/"), rp)
			}
		case "static":
			cr.handler = http.StripPrefix(strings.TrimSuffix(rt.Prefix, "/"), makeStaticHandler(rt.Target, site.IndexFile, site.Error404, site.AutoIndex))
		}
		compiled = append(compiled, cr)
	}

	limiter := newSiteRateLimiter()
	rt := &siteRuntime{ln: ln, startedAt: time.Now()}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		rt.activeConns.Add(1)
		rt.totalReqs.Add(1)
		if r.ContentLength > 0 {
			rt.totalBytes.Add(r.ContentLength)
		}
		defer rt.activeConns.Add(-1)

		cw := &siteCountingRW{ResponseWriter: w, counter: &rt.totalBytes, status: http.StatusOK}
		defer func() {
			ip := r.RemoteAddr
			if h, _, err := net.SplitHostPort(ip); err == nil {
				ip = h
			}
			rt.recordLog(siteAccessLog{
				At:     time.Now().Format("15:04:05"),
				IP:     ip,
				Method: r.Method,
				Path:   r.URL.RequestURI(),
				Status: cw.status,
				Bytes:  cw.written,
				MS:     time.Since(started).Milliseconds(),
			})
		}()

		cw.Header().Set("X-Content-Type-Options", "nosniff")
		cw.Header().Set("X-Frame-Options", "SAMEORIGIN")
		cw.Header().Set("Referrer-Policy", "no-referrer")
		for hk, hv := range site.CustomHeaders {
			cw.Header().Set(hk, hv)
		}

		if site.Maintenance {
			cw.Header().Set("Content-Type", "text/html; charset=utf-8")
			cw.Header().Set("Retry-After", "300")
			cw.WriteHeader(http.StatusServiceUnavailable)
			_, _ = fmt.Fprintf(cw, `<!doctype html><html><body style="margin:0;background:#09090b;color:#fafafa;font-family:system-ui,sans-serif;display:grid;place-items:center;min-height:100vh"><div style="text-align:center;padding:32px;border:1px solid #27272a;border-radius:12px;background:#111114"><h1 style="color:#fbbf24;margin:0 0 8px">503 Maintenance Mode</h1><p style="color:#a1a1aa;margin:0">%s is temporarily under maintenance.</p></div></body></html>`, site.Name)
			return
		}

		if !ipAllowed(r.RemoteAddr, site.AllowedIPs) {
			http.Error(cw, "403 Forbidden (IP not allowed)", http.StatusForbidden)
			return
		}
		if site.RateLimitRPM > 0 {
			ip := r.RemoteAddr
			if h, _, err := net.SplitHostPort(ip); err == nil {
				ip = h
			}
			if !limiter.Allow(ip, site.RateLimitRPM) {
				cw.Header().Set("Retry-After", "60")
				http.Error(cw, "429 Too Many Requests", http.StatusTooManyRequests)
				return
			}
		}
		if site.BasicUser != "" && site.BasicHash != "" {
			u, p, ok := r.BasicAuth()
			uOK := ok && subtle.ConstantTimeCompare([]byte(u), []byte(site.BasicUser)) == 1
			pOK := ok && subtle.ConstantTimeCompare([]byte(hashPassword(p, site.BasicSalt)), []byte(site.BasicHash)) == 1
			if !uOK || !pOK {
				cw.Header().Set("WWW-Authenticate", `Basic realm="LINKA Private Site"`)
				http.Error(cw, "Unauthorized", http.StatusUnauthorized)
				return
			}
		}

		var outW http.ResponseWriter = cw
		if site.EnableGzip && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			cw.Header().Set("Content-Encoding", "gzip")
			cw.Header().Add("Vary", "Accept-Encoding")
			gz := gzip.NewWriter(cw)
			defer gz.Close()
			outW = &gzipResponseWriter{ResponseWriter: cw, gz: gz}
		}

		for _, cr := range compiled {
			if strings.HasPrefix(r.URL.Path, cr.prefix) {
				if cr.action == "redirect" {
					http.Redirect(outW, r, cr.target, http.StatusFound)
					return
				}
				if cr.handler != nil {
					cr.handler.ServeHTTP(outW, r)
					return
				}
			}
		}

		coreHandler.ServeHTTP(outW, r)
	})

	rt.srv = &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS12},
	}

	var certPath, keyPath string
	if site.UseTLS {
		certPath, keyPath, err = ensureWebTLS(sm.dir)
		if err != nil {
			ln.Close()
			sm.mu.Unlock()
			return err
		}
	}

	sm.running[id] = rt
	site.AutoStart = true
	sm.sites[id] = site
	_ = sm.saveLocked()
	sm.mu.Unlock()

	go func() {
		if site.UseTLS {
			_ = rt.srv.ServeTLS(ln, certPath, keyPath)
		} else {
			_ = rt.srv.Serve(ln)
		}
		sm.mu.Lock()
		if cur, ok := sm.running[id]; ok && cur == rt {
			delete(sm.running, id)
		}
		sm.mu.Unlock()
	}()
	return nil
}

func (sm *siteManager) Stop(id string) error {
	sm.mu.Lock()
	site, ok := sm.sites[id]
	if !ok {
		sm.mu.Unlock()
		return errors.New("site not found")
	}
	rt, running := sm.running[id]
	delete(sm.running, id)
	site.AutoStart = false
	sm.sites[id] = site
	_ = sm.saveLocked()
	sm.mu.Unlock()

	if running && rt != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = rt.srv.Shutdown(ctx)
		if rt.ln != nil {
			_ = rt.ln.Close()
		}
	}
	return nil
}

func (sm *siteManager) Delete(id string, removeFiles bool) error {
	_ = sm.Stop(id)
	sm.mu.Lock()
	site, ok := sm.sites[id]
	if !ok {
		sm.mu.Unlock()
		return errors.New("site not found")
	}
	delete(sm.sites, id)
	err := sm.saveLocked()
	sm.mu.Unlock()
	if removeFiles && site.RootDir != "" && strings.HasPrefix(site.RootDir, sm.sitesRoot+string(filepath.Separator)) {
		_ = os.RemoveAll(site.RootDir)
	}
	return err
}

// jailDir resolves a relative directory inside the site's RootDir ("" allowed = RootDir itself).
func (sm *siteManager) jailDir(id, rel string) (string, string, error) {
	sm.mu.RLock()
	site, ok := sm.sites[id]
	sm.mu.RUnlock()
	if !ok {
		return "", "", errors.New("site not found")
	}
	rootClean := filepath.Clean(site.RootDir)
	rel = strings.TrimSpace(strings.ReplaceAll(rel, "\\", "/"))
	rel = strings.TrimPrefix(rel, "/")
	if rel == "" || rel == "." {
		return rootClean, "", nil
	}
	if strings.Contains(rel, "..") {
		return "", "", errors.New("invalid relative path")
	}
	full := filepath.Clean(filepath.Join(rootClean, rel))
	if full != rootClean && !strings.HasPrefix(full, rootClean+string(filepath.Separator)) {
		return "", "", errors.New("path traversal blocked")
	}
	normRel, _ := filepath.Rel(rootClean, full)
	if normRel == "." {
		normRel = ""
	}
	return full, filepath.ToSlash(normRel), nil
}

// jailPath resolves a non-empty relative path inside the site's RootDir.
func (sm *siteManager) jailPath(id, rel string) (string, error) {
	sm.mu.RLock()
	site, ok := sm.sites[id]
	sm.mu.RUnlock()
	if !ok {
		return "", errors.New("site not found")
	}
	rel = strings.TrimSpace(strings.ReplaceAll(rel, "\\", "/"))
	rel = strings.TrimPrefix(rel, "/")
	if rel == "" || strings.Contains(rel, "..") {
		return "", errors.New("invalid relative path")
	}
	full := filepath.Clean(filepath.Join(site.RootDir, rel))
	rootClean := filepath.Clean(site.RootDir) + string(filepath.Separator)
	if !strings.HasPrefix(full, rootClean) {
		return "", errors.New("path traversal blocked")
	}
	return full, nil
}

// DeployZip extracts a zip archive safely inside the site's RootDir (or target sub-dir) with Zip-Slip protection & 20 MiB cap.
func (sm *siteManager) DeployZip(id string, zipBytes []byte, subDir ...string) (int, error) {
	sm.mu.RLock()
	site, ok := sm.sites[id]
	sm.mu.RUnlock()
	if !ok {
		return 0, errors.New("site not found")
	}
	if site.Mode == "proxy" {
		return 0, errors.New("zip deploy is only available for static sites")
	}
	baseRel := ""
	if len(subDir) > 0 {
		baseRel = strings.Trim(strings.ReplaceAll(subDir[0], "\\", "/"), "/")
	}
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return 0, fmt.Errorf("invalid zip archive: %w", err)
	}
	const maxTotal = 20 << 20 // 20 MiB decompressed cap
	var total int64
	count := 0
	for _, f := range zr.File {
		name := strings.TrimPrefix(strings.ReplaceAll(f.Name, "\\", "/"), "/")
		if name == "" || strings.HasPrefix(name, "__MACOSX/") {
			continue
		}
		if baseRel != "" {
			name = baseRel + "/" + name
		}
		full, err := sm.jailPath(id, name)
		if err != nil {
			return count, fmt.Errorf("blocked unsafe zip entry %q: %w", f.Name, err)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(full, 0700); err != nil {
				return count, err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(full), 0700); err != nil {
			return count, err
		}
		rc, err := f.Open()
		if err != nil {
			return count, err
		}
		limited := io.LimitReader(rc, maxTotal-total+1)
		data, err := io.ReadAll(limited)
		rc.Close()
		if err != nil {
			return count, err
		}
		total += int64(len(data))
		if total > maxTotal {
			return count, errors.New("zip archive exceeds 20 MiB uncompressed limit")
		}
		if err := os.WriteFile(full, data, 0600); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

type siteDTO struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Mode        string          `json:"mode"`
	ProxyTarget string          `json:"proxy_target,omitempty"`
	UseTLS      bool            `json:"use_tls"`
	Protected   bool            `json:"protected"`
	BasicUser   string          `json:"basic_user,omitempty"`
	BindIP      string          `json:"bind_ip"`
	Port        int             `json:"port"`
	RootDir     string          `json:"root_dir"`
	IndexFile     string            `json:"index_file"`
	AutoIndex     bool              `json:"auto_index"`
	AllowedIPs    string            `json:"allowed_ips,omitempty"`
	Routes        []sitePathRoute   `json:"routes"`
	Maintenance   bool              `json:"maintenance"`
	RateLimitRPM  int               `json:"rate_limit_rpm"`
	EnableGzip    bool              `json:"enable_gzip"`
	Error404      string            `json:"error_404,omitempty"`
	CustomHeaders map[string]string `json:"custom_headers"`
	Crons         []siteCronJob     `json:"crons"`
	VIP           string            `json:"vip,omitempty"`
	URL         string          `json:"url"`
	Running     bool            `json:"running"`
	ActiveConns int64           `json:"active_conns"`
	TotalReqs   int64           `json:"total_reqs"`
	TotalBytes  int64           `json:"total_bytes"`
	Bps         float64         `json:"bps"`
	Uptime      string          `json:"uptime"`
	FileCount   int             `json:"file_count"`
	CreatedAt   time.Time       `json:"created_at"`
}

func (sm *siteManager) List() []siteDTO {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	out := make([]siteDTO, 0, len(sm.sites))
	for _, s := range sm.sites {
		scheme := "http"
		if s.UseTLS {
			scheme = "https"
		}
		idx := s.IndexFile
		if idx == "" {
			idx = "index.html"
		}
		routes := s.Routes
		if routes == nil {
			routes = []sitePathRoute{}
		}
		hdrs := s.CustomHeaders
		if hdrs == nil {
			hdrs = map[string]string{}
		}
		crons := s.Crons
		if crons == nil {
			crons = []siteCronJob{}
		}
		dto := siteDTO{
			ID:            s.ID,
			Name:          s.Name,
			Mode:          s.Mode,
			ProxyTarget:   s.ProxyTarget,
			UseTLS:        s.UseTLS,
			Protected:     s.BasicUser != "" && s.BasicHash != "",
			BasicUser:     s.BasicUser,
			BindIP:        s.BindIP,
			Port:          s.Port,
			RootDir:       s.RootDir,
			IndexFile:     idx,
			AutoIndex:     s.AutoIndex,
			AllowedIPs:    s.AllowedIPs,
			Routes:        routes,
			Maintenance:   s.Maintenance,
			RateLimitRPM:  s.RateLimitRPM,
			EnableGzip:    s.EnableGzip,
			Error404:      s.Error404,
			CustomHeaders: hdrs,
			Crons:         crons,
			VIP:           s.VIP,
			URL:         fmt.Sprintf("%s://%s:%d", scheme, s.BindIP, s.Port),
			Uptime:      "—",
			CreatedAt:   s.CreatedAt,
		}
		if rt, ok := sm.running[s.ID]; ok {
			dto.Running = true
			dto.ActiveConns = rt.activeConns.Load()
			dto.TotalReqs = rt.totalReqs.Load()
			dto.TotalBytes = rt.totalBytes.Load()
			dto.Bps = rt.sampleBps()
			dto.Uptime = time.Since(rt.startedAt).Round(time.Second).String()
		}
		if s.Mode == "static" {
			if entries, err := os.ReadDir(s.RootDir); err == nil {
				dto.FileCount = len(entries)
			}
		}
		out = append(out, dto)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}

func (s *webServer) registerSiteRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/sites", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		type vipSvcDTO struct {
			ID         int64  `json:"id"`
			ServerID   int64  `json:"server_id"`
			ServerName string `json:"server_name"`
			Name       string `json:"name"`
			VIP        string `json:"vip"`
			Target     string `json:"target"`
			Enabled    bool   `json:"enabled"`
			Users      int    `json:"users"`
			Groups     int    `json:"groups"`
		}
		vipSvcs := []vipSvcDTO{}
		if db != nil {
			if servers, err := accessList(db); err == nil {
				for _, srv := range servers {
					if svcs, err := servicesFor(srv.ID); err == nil {
						for _, ws := range svcs {
							vipSvcs = append(vipSvcs, vipSvcDTO{
								ID: ws.ID, ServerID: srv.ID, ServerName: srv.Name,
								Name: ws.Name, VIP: ws.VIP, Target: ws.Target,
								Enabled: ws.Enabled, Users: len(ws.Users), Groups: len(ws.Groups),
							})
						}
					}
				}
			}
		}
		writeJSONResp(w, http.StatusOK, map[string]any{
			"sites":        s.sites.List(),
			"default_ip":   primaryLANIPv4(),
			"server_ips":   listServerIPs(),
			"vip_services": vipSvcs,
		})
	}))

	mux.HandleFunc("GET /api/sites/interfaces", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, map[string]any{
			"default_ip": primaryLANIPv4(),
			"ips":        listServerIPs(),
		})
	}))

	mux.HandleFunc("POST /api/sites/create", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Name           string `json:"name"`
			Mode           string `json:"mode"`
			ProxyTarget    string `json:"proxy_target"`
			UseTLS         bool   `json:"use_tls"`
			BasicUser      string `json:"basic_user"`
			BasicPass      string `json:"basic_pass"`
			BindIP         string `json:"bind_ip"`
			Port           int    `json:"port"`
			RootDir        string `json:"root_dir"`
			AutoIndex      bool   `json:"auto_index"`
			AllowedIPs     string `json:"allowed_ips"`
			AccessServerID int64  `json:"access_server_id"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		site, err := s.sites.Create(siteCreateOpts{
			Name:           req.Name,
			Mode:           req.Mode,
			ProxyTarget:    req.ProxyTarget,
			UseTLS:         req.UseTLS,
			BasicUser:      req.BasicUser,
			BasicPass:      req.BasicPass,
			BindIP:         req.BindIP,
			Port:           req.Port,
			RootDir:        req.RootDir,
			AutoIndex:      req.AutoIndex,
			AllowedIPs:     req.AllowedIPs,
			AccessServerID: req.AccessServerID,
		})
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_create", "ok", fmt.Sprintf("%s (%s) -> %s:%d tls=%t", site.ID, site.Mode, site.BindIP, site.Port, site.UseTLS))
		if s.alerts != nil {
			s.alerts.NotifyAsync("site", "Internal Site Created", fmt.Sprintf("%s (%s) on %s:%d", site.Name, site.Mode, site.BindIP, site.Port))
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "site": site})
	}))

	mux.HandleFunc("POST /api/sites/update", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID             string          `json:"id"`
			Name           string          `json:"name"`
			Mode           string          `json:"mode"`
			ProxyTarget    string          `json:"proxy_target"`
			UseTLS         bool            `json:"use_tls"`
			BindIP         string          `json:"bind_ip"`
			Port           int             `json:"port"`
			RootDir        string          `json:"root_dir"`
			IndexFile      string            `json:"index_file"`
			AutoIndex      bool              `json:"auto_index"`
			AllowedIPs     string            `json:"allowed_ips"`
			Routes         []sitePathRoute   `json:"routes"`
			Maintenance    bool              `json:"maintenance"`
			RateLimitRPM   int               `json:"rate_limit_rpm"`
			EnableGzip     bool              `json:"enable_gzip"`
			Error404       string            `json:"error_404"`
			CustomHeaders  map[string]string `json:"custom_headers"`
			BasicUser      string            `json:"basic_user"`
			BasicPass      string            `json:"basic_pass"`
			ClearBasicAuth bool              `json:"clear_basic_auth"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.ID) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		site, err := s.sites.Update(req.ID, siteUpdateOpts{
			Name:           req.Name,
			Mode:           req.Mode,
			ProxyTarget:    req.ProxyTarget,
			UseTLS:         req.UseTLS,
			BindIP:         req.BindIP,
			Port:           req.Port,
			RootDir:        req.RootDir,
			IndexFile:      req.IndexFile,
			AutoIndex:      req.AutoIndex,
			AllowedIPs:     req.AllowedIPs,
			Routes:         req.Routes,
			Maintenance:    req.Maintenance,
			RateLimitRPM:   req.RateLimitRPM,
			EnableGzip:     req.EnableGzip,
			Error404:       req.Error404,
			CustomHeaders:  req.CustomHeaders,
			BasicUser:      req.BasicUser,
			BasicPass:      req.BasicPass,
			ClearBasicAuth: req.ClearBasicAuth,
		})
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_update", "ok", fmt.Sprintf("%s -> %s:%d routes=%d", site.ID, site.BindIP, site.Port, len(site.Routes)))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "site": site})
	}))

	mux.HandleFunc("GET /api/sites/logs", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		id := r.URL.Query().Get("id")
		s.sites.mu.RLock()
		rt, ok := s.sites.running[id]
		s.sites.mu.RUnlock()
		if !ok || rt == nil {
			writeJSONResp(w, http.StatusOK, map[string]any{"logs": []siteAccessLog{}})
			return
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"logs": rt.recentLogs()})
	}))

	mux.HandleFunc("POST /api/sites/toggle", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID    string `json:"id"`
			Start bool   `json:"start"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.ID) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid site id"})
			return
		}
		var err error
		act := "site_stop"
		if req.Start {
			act = "site_start"
			err = s.sites.Start(req.ID)
		} else {
			err = s.sites.Stop(req.ID)
		}
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, act, "ok", req.ID)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/sites/delete", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID          string `json:"id"`
			RemoveFiles bool   `json:"remove_files"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.ID) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid site id"})
			return
		}
		if err := s.sites.Delete(req.ID, req.RemoveFiles); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_delete", "warn", req.ID)
		if s.alerts != nil {
			s.alerts.NotifyAsync("site", "Internal Site Deleted", "Site "+req.ID+" removed by "+sess.Username)
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/sites/upload-zip", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID         string `json:"id"`
			Dir        string `json:"dir"`
			DataBase64 string `json:"data_base64"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.ID) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		raw, err := base64.StdEncoding.DecodeString(req.DataBase64)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid base64 zip"})
			return
		}
		count, err := s.sites.DeployZip(req.ID, raw, req.Dir)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_zip_deploy", "ok", fmt.Sprintf("%s (%d files)", req.ID, count))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "files": count})
	}))

	// --- cPanel-style Directory-Aware File Manager ---
	mux.HandleFunc("GET /api/sites/files", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		id := r.URL.Query().Get("id")
		dirRel := r.URL.Query().Get("dir")
		fullDir, normDir, err := s.sites.jailDir(id, dirRel)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.sites.mu.RLock()
		site := s.sites.sites[id]
		s.sites.mu.RUnlock()

		type entryDTO struct {
			Name  string `json:"name"`
			Path  string `json:"path"`
			IsDir bool   `json:"is_dir"`
			Size  int64  `json:"size"`
			Perm  string `json:"perm"`
			Mod   string `json:"mod"`
		}
		entries := []entryDTO{}
		dirItems, err := os.ReadDir(fullDir)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		for _, d := range dirItems {
			info, _ := d.Info()
			sz := int64(0)
			perm := "0600"
			mod := ""
			if info != nil {
				sz = info.Size()
				perm = fmt.Sprintf("%04o", info.Mode().Perm())
				mod = info.ModTime().Local().Format("2006-01-02 15:04")
			}
			relPath := d.Name()
			if normDir != "" {
				relPath = normDir + "/" + d.Name()
			}
			entries = append(entries, entryDTO{
				Name:  d.Name(),
				Path:  relPath,
				IsDir: d.IsDir(),
				Size:  sz,
				Perm:  perm,
				Mod:   mod,
			})
		}
		sort.Slice(entries, func(i, j int) bool {
			if entries[i].IsDir != entries[j].IsDir {
				return entries[i].IsDir
			}
			return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
		})

		// Calculate real disk usage of site root
		var diskBytes int64
		_ = filepath.WalkDir(site.RootDir, func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				if info, e := d.Info(); e == nil {
					diskBytes += info.Size()
				}
			}
			return nil
		})

		writeJSONResp(w, http.StatusOK, map[string]any{
			"root":       site.RootDir,
			"dir":        normDir,
			"disk_bytes": diskBytes,
			"entries":    entries,
			"files":      entries, // backwards compat
		})
	}))

	mux.HandleFunc("GET /api/sites/file", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		full, err := s.sites.jailPath(r.URL.Query().Get("id"), r.URL.Query().Get("path"))
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		raw, err := os.ReadFile(full)
		if err != nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "file not found"})
			return
		}
		if len(raw) > 512*1024 {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "file too large for inline editor (>512 KiB)"})
			return
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"content": string(raw)})
	}))

	mux.HandleFunc("GET /api/sites/file/download", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		full, err := s.sites.jailPath(r.URL.Query().Get("id"), r.URL.Query().Get("path"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		st, err := os.Stat(full)
		if err != nil || st.IsDir() {
			http.Error(w, "file not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(full)))
		http.ServeFile(w, r, full)
	}))

	mux.HandleFunc("POST /api/sites/file/mkdir", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID   string `json:"id"`
			Path string `json:"path"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		full, err := s.sites.jailPath(req.ID, req.Path)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if err := os.MkdirAll(full, 0755); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_mkdir", "ok", req.ID+"/"+req.Path)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/sites/file/rename", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID   string `json:"id"`
			From string `json:"from"`
			To   string `json:"to"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		src, err := s.sites.jailPath(req.ID, req.From)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		dst, err := s.sites.jailPath(req.ID, req.To)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if err := os.Rename(src, dst); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_rename", "ok", req.ID+": "+req.From+" -> "+req.To)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/sites/file/chmod", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID   string `json:"id"`
			Path string `json:"path"`
			Mode string `json:"mode"` // e.g. "0644" or "755"
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		full, err := s.sites.jailPath(req.ID, req.Path)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		m, err := strconv.ParseUint(strings.TrimSpace(req.Mode), 8, 32)
		if err != nil || m > 0777 {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "mode must be octal 0000-0777 (e.g. 0644)"})
			return
		}
		if err := os.Chmod(full, os.FileMode(m)); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_chmod", "ok", fmt.Sprintf("%s/%s -> %04o", req.ID, req.Path, m))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/sites/file/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID       string `json:"id"`
			Path     string `json:"path"`
			Content  string `json:"content"`
			IsBase64 bool   `json:"is_base64"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		full, err := s.sites.jailPath(req.ID, req.Path)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		var data []byte
		if req.IsBase64 {
			data, err = base64.StdEncoding.DecodeString(req.Content)
			if err != nil {
				writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid base64 payload"})
				return
			}
		} else {
			data = []byte(req.Content)
		}
		if err := os.MkdirAll(filepath.Dir(full), 0700); err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		if err := os.WriteFile(full, data, 0600); err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_file_save", "ok", req.ID+"/"+req.Path)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "bytes": len(data)})
	}))

	mux.HandleFunc("POST /api/sites/file/delete", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID   string `json:"id"`
			Path string `json:"path"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		full, err := s.sites.jailPath(req.ID, req.Path)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if err := os.RemoveAll(full); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_file_delete", "warn", req.ID+"/"+req.Path)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/sites/vip/toggle", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		if db == nil {
			writeJSONResp(w, http.StatusServiceUnavailable, map[string]any{"error": "store unavailable"})
			return
		}
		var req struct {
			ServerID  int64 `json:"server_id"`
			ServiceID int64 `json:"service_id"`
			Enabled   bool  `json:"enabled"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		servers, _ := accessList(db)
		for _, srv := range servers {
			if srv.ID == req.ServerID {
				svcs, _ := servicesFor(srv.ID)
				for _, ws := range svcs {
					if ws.ID == req.ServiceID {
						ws.Enabled = req.Enabled
						if err := saveService(s.dir, srv, ws, "save"); err != nil {
							writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
							return
						}
						s.auth.Audit(clientIPKey(r), sess.Username, "vip_service_toggle", "ok", ws.Name)
						writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
						return
					}
				}
			}
		}
		writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "service not found"})
	}))

	s.registerCPanelRoutes(mux)
}
