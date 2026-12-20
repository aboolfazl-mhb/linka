package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type dnsRecord struct {
	Domain string `json:"domain"`
	IP     string `json:"ip"`
}

type dnsConfig struct {
	Enabled   bool        `json:"enabled"`
	BindAddr  string      `json:"bind_addr"` // e.g. 0.0.0.0:1053
	Upstream  string      `json:"upstream"`  // e.g. 1.1.1.1:53
	AdBlock   bool        `json:"adblock"`
	AutoSites bool        `json:"auto_sites"` // resolve <site-id>.lan -> site.BindIP
	Records   []dnsRecord `json:"records"`
	Blocked   []string    `json:"blocked"`
}

type dnsQueryLog struct {
	At     string `json:"at"`
	Client string `json:"client"`
	Domain string `json:"domain"`
	Action string `json:"action"` // local | blocked | forwarded
	Answer string `json:"answer"`
	MS     int64  `json:"ms"`
}

var defaultSinkholeSuffixes = []string{
	"doubleclick.net",
	"googlesyndication.com",
	"googleadservices.com",
	"google-analytics.com",
	"adservice.google.com",
	"pagead2.googlesyndication.com",
	"connect.facebook.net",
	"ads.twitter.com",
	"taboola.com",
	"outbrain.com",
	"adnxs.com",
	"scorecardresearch.com",
	"app-measurement.com",
	"telemetry.mozilla.org",
	"metrics.icloud.com",
}

type dnsManager struct {
	mu      sync.RWMutex
	path    string
	cfg     dnsConfig
	sites   *siteManager
	conn    net.PacketConn
	running bool
	lastErr string

	queriesTotal  atomic.Int64
	localHits     atomic.Int64
	blockedHits   atomic.Int64
	forwardedHits atomic.Int64

	logMu sync.Mutex
	logs  []dnsQueryLog
}

func newDNSManager(dir string, sites *siteManager) *dnsManager {
	dm := &dnsManager{
		path:  filepath.Join(filepath.Dir(dir), "dns.json"),
		sites: sites,
		cfg: dnsConfig{
			Enabled:   false,
			BindAddr:  "0.0.0.0:1053",
			Upstream:  "1.1.1.1:53",
			AdBlock:   true,
			AutoSites: true,
			Records: []dnsRecord{
				{Domain: "linka.lan", IP: primaryLANIPv4()},
			},
			Blocked: []string{},
		},
	}
	var loaded dnsConfig
	if readJSON(dm.path, &loaded) == nil {
		if loaded.BindAddr == "" {
			loaded.BindAddr = "0.0.0.0:1053"
		}
		if loaded.Upstream == "" {
			loaded.Upstream = "1.1.1.1:53"
		}
		dm.cfg = loaded
	}
	if dm.cfg.Enabled {
		_ = dm.Start()
	}
	return dm
}

func (dm *dnsManager) saveLocked() error {
	return writeJSON(dm.path, dm.cfg)
}

func (dm *dnsManager) recordLog(lg dnsQueryLog) {
	dm.logMu.Lock()
	dm.logs = append(dm.logs, lg)
	if len(dm.logs) > 80 {
		dm.logs = dm.logs[len(dm.logs)-80:]
	}
	dm.logMu.Unlock()
}

func (dm *dnsManager) recentLogs() []dnsQueryLog {
	dm.logMu.Lock()
	defer dm.logMu.Unlock()
	out := make([]dnsQueryLog, len(dm.logs))
	for i := range dm.logs {
		out[i] = dm.logs[len(dm.logs)-1-i]
	}
	return out
}

func (dm *dnsManager) Start() error {
	dm.mu.Lock()
	if dm.running && dm.conn != nil {
		dm.mu.Unlock()
		return nil
	}
	addr := dm.cfg.BindAddr
	if addr == "" {
		addr = "0.0.0.0:1053"
	}
	pc, err := net.ListenPacket("udp", addr)
	if err != nil {
		dm.lastErr = err.Error()
		dm.running = false
		dm.mu.Unlock()
		return err
	}
	dm.conn = pc
	dm.running = true
	dm.lastErr = ""
	dm.mu.Unlock()

	go dm.serve(pc)
	return nil
}

func (dm *dnsManager) Stop() {
	dm.mu.Lock()
	pc := dm.conn
	dm.conn = nil
	dm.running = false
	dm.mu.Unlock()
	if pc != nil {
		_ = pc.Close()
	}
}

func (dm *dnsManager) Save(next dnsConfig) error {
	if next.BindAddr == "" {
		next.BindAddr = "0.0.0.0:1053"
	}
	if next.Upstream == "" {
		next.Upstream = "1.1.1.1:53"
	}
	if !strings.Contains(next.Upstream, ":") {
		next.Upstream += ":53"
	}
	cleanRecs := make([]dnsRecord, 0, len(next.Records))
	for _, r := range next.Records {
		dom := strings.ToLower(strings.Trim(strings.TrimSpace(r.Domain), "."))
		ip := strings.TrimSpace(r.IP)
		if dom == "" || ip == "" {
			continue
		}
		if p := net.ParseIP(ip); p == nil || p.To4() == nil {
			return fmt.Errorf("invalid IPv4 for %s: %s", dom, ip)
		}
		cleanRecs = append(cleanRecs, dnsRecord{Domain: dom, IP: ip})
	}
	cleanBlk := make([]string, 0, len(next.Blocked))
	for _, b := range next.Blocked {
		b = strings.ToLower(strings.Trim(strings.TrimSpace(b), "."))
		if b != "" {
			cleanBlk = append(cleanBlk, b)
		}
	}
	next.Records = cleanRecs
	next.Blocked = cleanBlk

	dm.Stop()
	dm.mu.Lock()
	dm.cfg = next
	err := dm.saveLocked()
	dm.mu.Unlock()
	if err != nil {
		return err
	}
	_ = os.Chmod(dm.path, 0600)
	if next.Enabled {
		return dm.Start()
	}
	return nil
}

func (dm *dnsManager) resolveLocalOrBlocked(domain string) (action string, ip net.IP) {
	domain = strings.ToLower(strings.Trim(domain, "."))
	dm.mu.RLock()
	cfg := dm.cfg
	dm.mu.RUnlock()

	for _, r := range cfg.Records {
		if domain == r.Domain {
			return "local", net.ParseIP(r.IP).To4()
		}
	}
	if cfg.AutoSites && dm.sites != nil && strings.HasSuffix(domain, ".lan") {
		sub := strings.TrimSuffix(domain, ".lan")
		for _, st := range dm.sites.List() {
			if st.ID == sub {
				if ip4 := net.ParseIP(st.BindIP).To4(); ip4 != nil {
					return "local", ip4
				}
			}
		}
	}
	if cfg.AdBlock {
		for _, suf := range defaultSinkholeSuffixes {
			if domain == suf || strings.HasSuffix(domain, "."+suf) {
				return "blocked", net.IPv4(0, 0, 0, 0)
			}
		}
	}
	for _, b := range cfg.Blocked {
		if domain == b || strings.HasSuffix(domain, "."+b) {
			return "blocked", net.IPv4(0, 0, 0, 0)
		}
	}
	return "forward", nil
}

// parseDNSQuery extracts QNAME, QTYPE, and end-of-question offset from a standard RFC 1035 packet.
func parseDNSQuery(pkt []byte) (string, uint16, int, error) {
	if len(pkt) < 17 {
		return "", 0, 0, errors.New("short dns packet")
	}
	pos := 12
	var labels []string
	for pos < len(pkt) {
		n := int(pkt[pos])
		pos++
		if n == 0 {
			break
		}
		if n > 63 || pos+n > len(pkt) {
			return "", 0, 0, errors.New("malformed qname")
		}
		labels = append(labels, string(pkt[pos:pos+n]))
		pos += n
	}
	if pos+4 > len(pkt) {
		return "", 0, 0, errors.New("truncated question")
	}
	qtype := binary.BigEndian.Uint16(pkt[pos : pos+2])
	return strings.Join(labels, "."), qtype, pos + 4, nil
}

func buildDNSAResponse(req []byte, qEnd int, ip4 net.IP) []byte {
	resp := make([]byte, 0, qEnd+16)
	resp = append(resp, req[:qEnd]...)
	// Standard response, recursion available, no error
	resp[2] = 0x81
	resp[3] = 0x80
	binary.BigEndian.PutUint16(resp[6:8], 1) // ANCOUNT = 1
	binary.BigEndian.PutUint16(resp[8:10], 0)
	binary.BigEndian.PutUint16(resp[10:12], 0)
	// Answer: pointer to QNAME (0xC00C), Type A (1), Class IN (1), TTL 60, RDLEN 4, IPv4
	ans := []byte{
		0xc0, 0x0c,
		0x00, 0x01,
		0x00, 0x01,
		0x00, 0x00, 0x00, 0x3c,
		0x00, 0x04,
		ip4[0], ip4[1], ip4[2], ip4[3],
	}
	resp = append(resp, ans...)
	return resp
}

func (dm *dnsManager) serve(pc net.PacketConn) {
	buf := make([]byte, 2048)
	for {
		n, addr, err := pc.ReadFrom(buf)
		if err != nil {
			return
		}
		pkt := make([]byte, n)
		copy(pkt, buf[:n])
		go dm.handlePacket(pc, addr, pkt)
	}
}

func (dm *dnsManager) handlePacket(pc net.PacketConn, client net.Addr, pkt []byte) {
	started := time.Now()
	dm.queriesTotal.Add(1)
	domain, qtype, qEnd, err := parseDNSQuery(pkt)
	if err != nil {
		return
	}
	clientIP := client.String()
	if h, _, e := net.SplitHostPort(clientIP); e == nil {
		clientIP = h
	}

	action, ip4 := dm.resolveLocalOrBlocked(domain)
	if (action == "local" || action == "blocked") && ip4 != nil && qtype == 1 {
		resp := buildDNSAResponse(pkt, qEnd, ip4)
		_, _ = pc.WriteTo(resp, client)
		if action == "local" {
			dm.localHits.Add(1)
		} else {
			dm.blockedHits.Add(1)
		}
		dm.recordLog(dnsQueryLog{
			At: time.Now().Format("15:04:05"), Client: clientIP, Domain: domain,
			Action: action, Answer: ip4.String(), MS: time.Since(started).Milliseconds(),
		})
		return
	}

	// Forward to upstream DNS
	dm.mu.RLock()
	upstream := dm.cfg.Upstream
	dm.mu.RUnlock()
	upConn, err := net.DialTimeout("udp", upstream, 3*time.Second)
	if err != nil {
		return
	}
	defer upConn.Close()
	_ = upConn.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := upConn.Write(pkt); err != nil {
		return
	}
	rbuf := make([]byte, 2048)
	rn, err := upConn.Read(rbuf)
	if err != nil {
		return
	}
	_, _ = pc.WriteTo(rbuf[:rn], client)
	dm.forwardedHits.Add(1)
	dm.recordLog(dnsQueryLog{
		At: time.Now().Format("15:04:05"), Client: clientIP, Domain: domain,
		Action: "forwarded", Answer: upstream, MS: time.Since(started).Milliseconds(),
	})
}

func (s *webServer) registerDNSRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/dns", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		s.dns.mu.RLock()
		cfg := s.dns.cfg
		running := s.dns.running
		lastErr := s.dns.lastErr
		s.dns.mu.RUnlock()

		autoRecords := []dnsRecord{}
		if cfg.AutoSites && s.sites != nil {
			for _, st := range s.sites.List() {
				autoRecords = append(autoRecords, dnsRecord{Domain: st.ID + ".lan", IP: st.BindIP})
			}
		}

		writeJSONResp(w, http.StatusOK, map[string]any{
			"config":        cfg,
			"running":       running,
			"error":         lastErr,
			"auto_records":  autoRecords,
			"sinkhole_size": len(defaultSinkholeSuffixes) + len(cfg.Blocked),
			"stats": map[string]int64{
				"total":     s.dns.queriesTotal.Load(),
				"local":     s.dns.localHits.Load(),
				"blocked":   s.dns.blockedHits.Load(),
				"forwarded": s.dns.forwardedHits.Load(),
			},
			"logs": s.dns.recentLogs(),
		})
	}))

	mux.HandleFunc("POST /api/dns/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req dnsConfig
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if err := s.dns.Save(req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "dns_save", "ok", fmt.Sprintf("enabled=%t bind=%s records=%d", req.Enabled, req.BindAddr, len(req.Records)))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/dns/test", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Domain string `json:"domain"`
		}
		if err := readJSONBody(r, &req); err != nil || strings.TrimSpace(req.Domain) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "domain required"})
			return
		}
		dom := strings.TrimSpace(req.Domain)
		action, ip4 := s.dns.resolveLocalOrBlocked(dom)
		ans := "forwarded to upstream"
		if ip4 != nil {
			ans = ip4.String()
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "domain": dom, "action": action, "answer": ans})
	}))
}
