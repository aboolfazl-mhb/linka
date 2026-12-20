package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type chainHopResult struct {
	Profile string `json:"profile"`
	Title   string `json:"title"`
	Country string `json:"country"`
	Kind    string `json:"kind"`
	Host    string `json:"host"`
	Port    int    `json:"port"`
	PingMS  int64  `json:"ping_ms"` // -1 if unreachable
	OK      bool   `json:"ok"`
	Error   string `json:"error,omitempty"`
}

type chainTestSummary struct {
	TestedAt    string           `json:"tested_at"`
	AllHopsOK   bool             `json:"all_hops_ok"`
	TotalHopMS  int64            `json:"total_hop_ms"`
	Hops        []chainHopResult `json:"hops"`
	ExitIP      string           `json:"exit_ip,omitempty"`
	ExitIsTor   bool             `json:"exit_is_tor"`
	ExitChecked bool             `json:"exit_checked"`
	ExitError   string           `json:"exit_error,omitempty"`
}

type chainFailoverEvent struct {
	At        string `json:"at"`
	HopIndex  int    `json:"hop_index"`
	OldHop    string `json:"old_hop"`
	NewHop    string `json:"new_hop"`
	NewPingMS int64  `json:"new_ping_ms"`
	Reason    string `json:"reason"`
}

type vpnChain struct {
	ID           string               `json:"id"`
	Name         string               `json:"name"`
	ProfileName  string               `json:"profile_name"`
	Hops         []string             `json:"hops"`
	EndWithTor   bool                 `json:"end_with_tor"`
	AutoFailover bool                 `json:"auto_failover"`
	TorExitNodes string               `json:"tor_exit_nodes,omitempty"` // e.g. "{ch},{nl}" or ""
	CreatedAt    string               `json:"created_at"`
	UpdatedAt    string               `json:"updated_at,omitempty"`
	OPSECScore   int                  `json:"opsec_score"`
	Countries    []string             `json:"countries,omitempty"`
	LastTest     *chainTestSummary    `json:"last_test,omitempty"`
	FailoverLog  []chainFailoverEvent `json:"failover_log,omitempty"`
}

type chainManager struct {
	mu      sync.RWMutex
	dir     string
	cfgPath string
	chains  []vpnChain
	stopCh  chan struct{}
	once    sync.Once
}

func newChainManager(dir string) *chainManager {
	cm := &chainManager{
		dir:     dir,
		cfgPath: filepath.Join(filepath.Dir(dir), "chains.json"),
		chains:  []vpnChain{},
		stopCh:  make(chan struct{}),
	}
	var loaded []vpnChain
	if readJSON(cm.cfgPath, &loaded) == nil && loaded != nil {
		cm.chains = loaded
	}
	return cm
}

func (cm *chainManager) Close() {
	cm.once.Do(func() { close(cm.stopCh) })
}

// StartWatchdog continuously monitors the active VPN chain (when AutoFailover is enabled)
// and automatically replaces any dead/unreachable hop with the lowest-ping healthy VPN server.
func (cm *chainManager) StartWatchdog(s *webServer) {
	go func() {
		t := time.NewTicker(25 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-cm.stopCh:
				return
			case <-t.C:
				if s == nil {
					continue
				}
				smp := read(cm.dir, false)().(sample)
				if smp.state != "active" || smp.active == "" {
					continue
				}
				ac := cm.FindByProfile(smp.active)
				if ac == nil || !ac.AutoFailover {
					continue
				}
				_, _, _, _ = cm.HealChain(ac.ID, s)
			}
		}
	}()
}

func (cm *chainManager) saveStoreLocked() error {
	if err := writeJSON(cm.cfgPath, cm.chains); err != nil {
		return err
	}
	_ = os.Chmod(cm.cfgPath, 0600)
	return nil
}

func (cm *chainManager) computeOPSEC(hops []string, endWithTor bool) (int, []string) {
	items := map[string]item{}
	for _, it := range read(cm.dir, false)().(sample).items {
		items[it.name] = it
	}
	seenCountry := map[string]bool{}
	countries := []string{}
	for _, h := range hops {
		code := ""
		if it, ok := items[h]; ok {
			code, _ = country(it.title)
		}
		if code == "" {
			code = "??"
		}
		countries = append(countries, code)
		if code != "??" {
			seenCountry[code] = true
		}
	}
	score := 35
	if len(hops) >= 2 {
		score += 15
	}
	if len(hops) >= 3 {
		score += 10
	}
	distinct := len(seenCountry)
	if distinct >= 2 {
		score += 15
	}
	if distinct >= 3 {
		score += 5
	}
	if endWithTor {
		score += 20
	}
	if score > 100 {
		score = 100
	}
	return score, countries
}

func (cm *chainManager) List() []vpnChain {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	out := make([]vpnChain, len(cm.chains))
	copy(out, cm.chains)
	return out
}

func (cm *chainManager) FindByID(id string) *vpnChain {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	for _, c := range cm.chains {
		if c.ID == id {
			cp := c
			cp.Hops = append([]string{}, c.Hops...)
			return &cp
		}
	}
	return nil
}

func (cm *chainManager) FindByProfile(profileName string) *vpnChain {
	if profileName == "" {
		return nil
	}
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	for _, c := range cm.chains {
		if c.ProfileName == profileName {
			cp := c
			cp.Hops = append([]string{}, c.Hops...)
			return &cp
		}
	}
	return nil
}

func (cm *chainManager) compileProfile(profileName string, hops []string) error {
	if len(hops) < 2 || len(hops) > 5 {
		return errors.New("chain requires between 2 and 5 VPN hops")
	}
	seen := map[string]bool{}
	rawOutbounds := make([]map[string]any, 0, len(hops))

	for i, h := range hops {
		h = strings.TrimSpace(h)
		if !validName.MatchString(h) {
			return fmt.Errorf("invalid hop profile name %q", h)
		}
		if h == "tor-exit" || strings.HasPrefix(h, "chain-") {
			return fmt.Errorf("profile %q cannot be used as a VPN chain hop (prevents routing loops)", h)
		}
		if seen[h] {
			return fmt.Errorf("duplicate hop %q in chain", h)
		}
		seen[h] = true

		ob := eligible(cm.dir, h)
		if ob == nil {
			return fmt.Errorf("profile %q is not an eligible single-outbound VPN/proxy profile", h)
		}
		cp := make(map[string]any, len(ob)+2)
		for k, v := range ob {
			cp[k] = v
		}
		delete(cp, "detour")
		if i == 0 {
			cp["tag"] = "hop-0"
		} else if i == len(hops)-1 {
			cp["tag"] = "proxy"
			cp["detour"] = fmt.Sprintf("hop-%d", i-1)
		} else {
			cp["tag"] = fmt.Sprintf("hop-%d", i)
			cp["detour"] = fmt.Sprintf("hop-%d", i-1)
		}
		rawOutbounds = append(rawOutbounds, cp)
	}

	mainOutbounds := make([]map[string]any, 0, len(rawOutbounds)+1)
	for i := len(rawOutbounds) - 1; i >= 0; i-- {
		mainOutbounds = append(mainOutbounds, rawOutbounds[i])
	}
	mainOutbounds = append(mainOutbounds, map[string]any{
		"type": "direct",
		"tag":  "direct",
	})

	doc := map[string]any{
		"log": map[string]any{"level": "info"},
		"inbounds": []map[string]any{{
			"type":        "mixed",
			"tag":         "mixed-in",
			"listen":      "127.0.0.1",
			"listen_port": 17890,
		}},
		"outbounds": mainOutbounds,
		"route": map[string]any{
			"final": "proxy",
		},
	}

	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}

	if sb, err := exec.LookPath("sing-box"); err == nil {
		tmp, err := os.CreateTemp("", "linka-chain-check-*.json")
		if err != nil {
			return err
		}
		tmpPath := tmp.Name()
		_, _ = tmp.Write(data)
		_ = tmp.Close()
		defer os.Remove(tmpPath)

		if out, err := exec.Command(sb, "check", "-c", tmpPath).CombinedOutput(); err != nil {
			return fmt.Errorf("sing-box validation failed: %s", strings.TrimSpace(clean(string(out))))
		}
	}

	if err := os.MkdirAll(cm.dir, 0700); err != nil {
		return err
	}
	target := filepath.Join(cm.dir, profileName+".json")
	return os.WriteFile(target, data, 0600)
}

func sanitizeTorExitNodes(s string) string {
	s = strings.TrimSpace(s)
	if strings.ContainsAny(s, "\r\n;") {
		return ""
	}
	return s
}

func (cm *chainManager) Save(name string, hops []string, endWithTor bool, torExitNodes ...string) (vpnChain, error) {
	return cm.SaveWithOpts(name, hops, endWithTor, true, func() string {
		if len(torExitNodes) > 0 {
			return torExitNodes[0]
		}
		return ""
	}())
}

func (cm *chainManager) SaveWithOpts(name string, hops []string, endWithTor, autoFailover bool, torExitNodes string) (vpnChain, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 48 {
		return vpnChain{}, errors.New("chain name must be 1–48 characters")
	}
	cleanHops := make([]string, 0, len(hops))
	for _, h := range hops {
		h = strings.TrimSpace(h)
		if h != "" {
			cleanHops = append(cleanHops, h)
		}
	}

	id := randomHex(4)
	profileName := "chain-" + id
	if err := cm.compileProfile(profileName, cleanHops); err != nil {
		return vpnChain{}, err
	}

	score, countries := cm.computeOPSEC(cleanHops, endWithTor)

	ch := vpnChain{
		ID:           id,
		Name:         name,
		ProfileName:  profileName,
		Hops:         cleanHops,
		EndWithTor:   endWithTor,
		AutoFailover: autoFailover,
		TorExitNodes: sanitizeTorExitNodes(torExitNodes),
		CreatedAt:    time.Now().Format("2006-01-02 15:04"),
		OPSECScore:   score,
		Countries:    countries,
	}

	cm.mu.Lock()
	cm.chains = append(cm.chains, ch)
	err := cm.saveStoreLocked()
	cm.mu.Unlock()
	if err != nil {
		_ = os.Remove(filepath.Join(cm.dir, profileName+".json"))
		return vpnChain{}, err
	}
	return ch, nil
}

func (cm *chainManager) Update(id, name string, hops []string, endWithTor bool, torExitNodes string, autoFailover ...bool) (vpnChain, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 48 {
		return vpnChain{}, errors.New("chain name must be 1–48 characters")
	}
	cleanHops := make([]string, 0, len(hops))
	for _, h := range hops {
		h = strings.TrimSpace(h)
		if h != "" {
			cleanHops = append(cleanHops, h)
		}
	}

	existing := cm.FindByID(id)
	if existing == nil {
		return vpnChain{}, errors.New("chain not found")
	}

	if err := cm.compileProfile(existing.ProfileName, cleanHops); err != nil {
		return vpnChain{}, err
	}
	score, countries := cm.computeOPSEC(cleanHops, endWithTor)

	cm.mu.Lock()
	defer cm.mu.Unlock()
	for i := range cm.chains {
		if cm.chains[i].ID == id {
			cm.chains[i].Name = name
			cm.chains[i].Hops = cleanHops
			cm.chains[i].EndWithTor = endWithTor
			if len(autoFailover) > 0 {
				cm.chains[i].AutoFailover = autoFailover[0]
			}
			cm.chains[i].TorExitNodes = sanitizeTorExitNodes(torExitNodes)
			cm.chains[i].UpdatedAt = time.Now().Format("2006-01-02 15:04")
			cm.chains[i].OPSECScore = score
			cm.chains[i].Countries = countries
			cm.chains[i].LastTest = nil
			if err := cm.saveStoreLocked(); err != nil {
				return vpnChain{}, err
			}
			return cm.chains[i], nil
		}
	}
	return vpnChain{}, errors.New("chain not found")
}

func (cm *chainManager) SetAutoFailover(id string, enabled bool) (vpnChain, error) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	for i := range cm.chains {
		if cm.chains[i].ID == id {
			cm.chains[i].AutoFailover = enabled
			if err := cm.saveStoreLocked(); err != nil {
				return vpnChain{}, err
			}
			return cm.chains[i], nil
		}
	}
	return vpnChain{}, errors.New("chain not found")
}

func (cm *chainManager) Delete(id string) error {
	cm.mu.Lock()
	idx := -1
	var target vpnChain
	for i, c := range cm.chains {
		if c.ID == id {
			idx = i
			target = c
			break
		}
	}
	if idx < 0 {
		cm.mu.Unlock()
		return errors.New("chain not found")
	}
	cm.chains = append(cm.chains[:idx], cm.chains[idx+1:]...)
	err := cm.saveStoreLocked()
	cm.mu.Unlock()

	_ = os.Remove(filepath.Join(cm.dir, target.ProfileName+".json"))
	return err
}

func (cm *chainManager) Activate(id string, s *webServer) (vpnChain, error) {
	ch := cm.FindByID(id)
	if ch == nil {
		return vpnChain{}, errors.New("chain not found")
	}
	profPath := filepath.Join(cm.dir, ch.ProfileName+".json")
	if _, err := os.Stat(profPath); err != nil {
		if err := cm.compileProfile(ch.ProfileName, ch.Hops); err != nil {
			return vpnChain{}, fmt.Errorf("recompile chain: %w", err)
		}
	}

	if out, err := s.execSelf("", "connect", ch.ProfileName); err != nil {
		return vpnChain{}, fmt.Errorf("connect chain %s: %s (%v)", ch.Name, out, err)
	}

	s.idCache.mu.Lock()
	s.idCache.at = time.Time{}
	s.idCache.mu.Unlock()

	if s.tor != nil {
		tst := s.tor.Status()
		if ch.EndWithTor {
			cfg := tst.Config
			cfg.Mode = "vpn_tor"
			cfg.Enabled = true
			if ch.TorExitNodes != "" {
				cfg.ExitNodes = ch.TorExitNodes
			}
			if err := s.tor.Save(cfg); err != nil {
				return *ch, fmt.Errorf("VPN chain connected, but Tor failed to start: %w", err)
			}
		} else if tst.Running && tst.Config.Mode == "vpn_tor" {
			s.tor.Stop()
		}
	}
	return *ch, nil
}

func tcpProbeHostPort(host string, port int, timeout time.Duration) (int64, error) {
	if host == "" || port <= 0 {
		return -1, errors.New("missing server host/port")
	}
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	start := time.Now()
	d := net.Dialer{Timeout: timeout}
	conn, err := d.DialContext(context.Background(), "tcp", addr)
	if err != nil {
		return -1, err
	}
	_ = conn.Close()
	ms := time.Since(start).Milliseconds()
	if ms < 1 {
		ms = 1
	}
	return ms, nil
}

func extractHopEndpoint(dir, profName string) (host string, port int, kind string) {
	ob := eligible(dir, profName)
	if ob == nil {
		return "", 0, ""
	}
	if s, ok := ob["server"].(string); ok {
		host = s
	}
	if p, ok := ob["server_port"].(float64); ok {
		port = int(p)
	}
	if k, ok := ob["type"].(string); ok {
		kind = strings.ToUpper(k)
	}
	return host, port, kind
}

func isChainFriendlyKind(kind string) bool {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "vless", "vmess", "trojan", "shadowsocks", "anytls", "shadowtls", "hysteria2", "tuic":
		return true
	}
	return false
}

// findFastestReplacement probes all eligible VPN profiles not in `exclude` in parallel
// and returns the lowest-ping reachable replacement (strictly preferring real encrypted VPN
// protocols over plain HTTP/SOCKS proxies, and preferring a distinct country if within 30ms).
func (cm *chainManager) findFastestReplacement(exclude map[string]bool, usedCountries map[string]bool) (string, int64, bool) {
	smp := read(cm.dir, false)().(sample)
	type cand struct {
		name    string
		country string
		kind    string
		vpn     bool
		pingMS  int64
	}
	cands := []cand{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 16)

	for _, it := range smp.items {
		if it.name == "tor-exit" || strings.HasPrefix(it.name, "chain-") || exclude[it.name] {
			continue
		}
		host, port, kind := extractHopEndpoint(cm.dir, it.name)
		if host == "" || port <= 0 || strings.EqualFold(kind, "http") {
			// Plain HTTP CONNECT proxies (e.g. Webshare) block chaining to non-80/443 ports (403 Forbidden)
			continue
		}
		code, _ := country(it.title)
		wg.Add(1)
		go func(pname, pcode, pkind, phost string, pport int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			ms, err := tcpProbeHostPort(phost, pport, 2500*time.Millisecond)
			if err == nil && ms > 0 {
				mu.Lock()
				cands = append(cands, cand{name: pname, country: pcode, kind: pkind, vpn: isChainFriendlyKind(pkind), pingMS: ms})
				mu.Unlock()
			}
		}(it.name, code, kind, host, port)
	}
	wg.Wait()

	if len(cands) == 0 {
		return "", -1, false
	}
	// Prefer real VPN protocols first, then lowest TCP ping
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].vpn != cands[j].vpn {
			return cands[i].vpn
		}
		return cands[i].pingMS < cands[j].pingMS
	})

	best := cands[0]
	for _, c := range cands {
		if c.vpn != best.vpn || c.pingMS-best.pingMS > 30 {
			break
		}
		if c.country != "" && !usedCountries[c.country] {
			return c.name, c.pingMS, true
		}
	}
	return best.name, best.pingMS, true
}

// HealChain checks every hop of a chain; if any hop is unreachable (verified with 1 quick retry),
// it automatically swaps that hop with the lowest-ping healthy VPN server, recompiles, saves,
// and seamlessly reconnects sing-box if the chain is currently active.
func (cm *chainManager) HealChain(id string, s *webServer) (bool, []chainFailoverEvent, vpnChain, error) {
	ch := cm.FindByID(id)
	if ch == nil {
		return false, nil, vpnChain{}, errors.New("chain not found")
	}

	type hopCheck struct {
		ok  bool
		err string
	}
	checks := make([]hopCheck, len(ch.Hops))
	var wg sync.WaitGroup
	for i, h := range ch.Hops {
		wg.Add(1)
		go func(idx int, name string) {
			defer wg.Done()
			host, port, _ := extractHopEndpoint(cm.dir, name)
			_, err := tcpProbeHostPort(host, port, 3*time.Second)
			if err != nil {
				// 1 quick retry to avoid transient single-packet false positives
				time.Sleep(250 * time.Millisecond)
				_, err = tcpProbeHostPort(host, port, 3*time.Second)
			}
			if err != nil {
				checks[idx] = hopCheck{ok: false, err: err.Error()}
			} else {
				checks[idx] = hopCheck{ok: true}
			}
		}(i, h)
	}
	wg.Wait()

	// Collect healthy hops & countries to avoid duplicates
	exclude := map[string]bool{}
	usedCountries := map[string]bool{}
	items := map[string]item{}
	for _, it := range read(cm.dir, false)().(sample).items {
		items[it.name] = it
	}
	for i, h := range ch.Hops {
		exclude[h] = true
		if checks[i].ok {
			if it, ok := items[h]; ok {
				if code, _ := country(it.title); code != "" {
					usedCountries[code] = true
				}
			}
		}
	}

	newHops := append([]string{}, ch.Hops...)
	events := []chainFailoverEvent{}
	for i, c := range checks {
		if c.ok {
			continue
		}
		repl, pingMS, found := cm.findFastestReplacement(exclude, usedCountries)
		if !found {
			return false, events, *ch, fmt.Errorf("hop %d (%s) is down and no healthy replacement VPN was found", i+1, ch.Hops[i])
		}
		oldHop := newHops[i]
		newHops[i] = repl
		exclude[repl] = true
		if it, ok := items[repl]; ok {
			if code, _ := country(it.title); code != "" {
				usedCountries[code] = true
			}
		}
		events = append(events, chainFailoverEvent{
			At:        time.Now().Format("15:04:05"),
			HopIndex:  i + 1,
			OldHop:    oldHop,
			NewHop:    repl,
			NewPingMS: pingMS,
			Reason:    c.err,
		})
	}

	if len(events) == 0 {
		return false, nil, *ch, nil
	}

	if err := cm.compileProfile(ch.ProfileName, newHops); err != nil {
		return false, events, *ch, fmt.Errorf("recompile healed chain: %w", err)
	}
	score, countries := cm.computeOPSEC(newHops, ch.EndWithTor)

	var updated vpnChain
	cm.mu.Lock()
	for i := range cm.chains {
		if cm.chains[i].ID == id {
			cm.chains[i].Hops = newHops
			cm.chains[i].OPSECScore = score
			cm.chains[i].Countries = countries
			cm.chains[i].UpdatedAt = time.Now().Format("2006-01-02 15:04")
			cm.chains[i].FailoverLog = append(events, cm.chains[i].FailoverLog...)
			if len(cm.chains[i].FailoverLog) > 10 {
				cm.chains[i].FailoverLog = cm.chains[i].FailoverLog[:10]
			}
			cm.chains[i].LastTest = nil
			_ = cm.saveStoreLocked()
			updated = cm.chains[i]
			break
		}
	}
	cm.mu.Unlock()

	// If this chain is currently active in sing-box, seamlessly reload it without stopping Tor
	if s != nil {
		smp := read(cm.dir, false)().(sample)
		if smp.state == "active" && smp.active == ch.ProfileName {
			_, _ = s.execSelf("", "connect", ch.ProfileName)
			s.idCache.mu.Lock()
			s.idCache.at = time.Time{}
			s.idCache.mu.Unlock()
		}
		descParts := make([]string, 0, len(events))
		for _, ev := range events {
			descParts = append(descParts, fmt.Sprintf("Hop%d: %s -> %s (%dms)", ev.HopIndex, ev.OldHop, ev.NewHop, ev.NewPingMS))
		}
		summary := fmt.Sprintf("Chain %q auto-healed: %s", updated.Name, strings.Join(descParts, ", "))
		if s.auth != nil {
			s.auth.Audit("watchdog", "system", "chain_auto_failover", "ok", summary)
		}
		if s.alerts != nil {
			s.alerts.NotifyAsync("chain_failover", "LINKA Auto-Failover", summary)
		}
	}

	return true, events, updated, nil
}

// TestChain probes every hop's real TCP reachability/latency in parallel, and if the chain is active,
// also verifies the live exit IP (via Tor if EndWithTor, or via sing-box proxy).
func (cm *chainManager) TestChain(id string, s *webServer) (*chainTestSummary, error) {
	ch := cm.FindByID(id)
	if ch == nil {
		return nil, errors.New("chain not found")
	}
	smp := read(cm.dir, false)().(sample)
	byName := map[string]item{}
	for _, it := range smp.items {
		byName[it.name] = it
	}

	results := make([]chainHopResult, len(ch.Hops))
	var wg sync.WaitGroup
	for i, h := range ch.Hops {
		wg.Add(1)
		go func(idx int, name string) {
			defer wg.Done()
			host, port, kind := extractHopEndpoint(cm.dir, name)
			title := name
			code := ""
			if it, ok := byName[name]; ok {
				code, title = country(it.title)
				if title == "" {
					title = name
				}
				if kind == "" {
					kind = it.kind
				}
			}
			ms, err := tcpProbeHostPort(host, port, 4*time.Second)
			res := chainHopResult{
				Profile: name,
				Title:   title,
				Country: code,
				Kind:    kind,
				Host:    host,
				Port:    port,
				PingMS:  ms,
				OK:      err == nil,
			}
			if err != nil {
				res.Error = err.Error()
			}
			results[idx] = res
		}(i, h)
	}
	wg.Wait()

	allOK := true
	var totalMS int64
	for _, r := range results {
		if !r.OK {
			allOK = false
		} else {
			totalMS += r.PingMS
		}
	}

	summary := &chainTestSummary{
		TestedAt:   time.Now().Format("15:04:05"),
		AllHopsOK:  allOK,
		TotalHopMS: totalMS,
		Hops:       results,
	}

	if s != nil && smp.state == "active" && smp.active == ch.ProfileName {
		summary.ExitChecked = true
		if ch.EndWithTor && s.tor != nil {
			ip, isTor, err := s.tor.CheckExitIP()
			if err != nil {
				summary.ExitError = err.Error()
			} else {
				summary.ExitIP = ip
				summary.ExitIsTor = isTor
			}
		} else {
			loc := lookupIP(true)
			if loc.IP != "" {
				summary.ExitIP = loc.IP
			} else {
				summary.ExitError = "proxy exit IP check timed out"
			}
		}
	}

	cm.mu.Lock()
	for i := range cm.chains {
		if cm.chains[i].ID == id {
			cm.chains[i].LastTest = summary
			_ = cm.saveStoreLocked()
			break
		}
	}
	cm.mu.Unlock()

	return summary, nil
}

// AutoBuild probes eligible VPN profiles in parallel and builds a fast, multi-country VPN -> Tor chain.
// Plain HTTP proxies are excluded because they typically block CONNECT chaining to non-80/443 ports (403 Forbidden).
func (cm *chainManager) AutoBuild(name string, hopCount int, endWithTor bool, torExitNodes string) (vpnChain, error) {
	if hopCount < 2 || hopCount > 5 {
		hopCount = 3
	}
	smp := read(cm.dir, false)().(sample)
	type cand struct {
		name    string
		country string
		vpn     bool
		pingMS  int64
	}
	cands := []cand{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 16)

	for _, it := range smp.items {
		if it.name == "tor-exit" || strings.HasPrefix(it.name, "chain-") {
			continue
		}
		host, port, kind := extractHopEndpoint(cm.dir, it.name)
		if host == "" || port <= 0 || strings.EqualFold(kind, "http") {
			continue
		}
		code, _ := country(it.title)
		wg.Add(1)
		go func(pname, pcode, pkind, phost string, pport int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			ms, err := tcpProbeHostPort(phost, pport, 2500*time.Millisecond)
			if err == nil && ms > 0 {
				mu.Lock()
				cands = append(cands, cand{name: pname, country: pcode, vpn: isChainFriendlyKind(pkind), pingMS: ms})
				mu.Unlock()
			}
		}(it.name, code, kind, host, port)
	}
	wg.Wait()

	if len(cands) < 2 {
		return vpnChain{}, errors.New("fewer than 2 reachable VPN profiles (VLESS/Trojan/Shadowsocks/SOCKS) found for auto-chain")
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].vpn != cands[j].vpn {
			return cands[i].vpn
		}
		return cands[i].pingMS < cands[j].pingMS
	})

	picked := []string{}
	usedCountry := map[string]bool{}
	usedName := map[string]bool{}
	for _, c := range cands {
		if len(picked) >= hopCount {
			break
		}
		if c.country != "" && usedCountry[c.country] {
			continue
		}
		picked = append(picked, c.name)
		usedName[c.name] = true
		if c.country != "" {
			usedCountry[c.country] = true
		}
	}
	for _, c := range cands {
		if len(picked) >= hopCount {
			break
		}
		if usedName[c.name] {
			continue
		}
		picked = append(picked, c.name)
		usedName[c.name] = true
	}

	if strings.TrimSpace(name) == "" {
		suffix := "vpn"
		if endWithTor {
			suffix = "tor"
		}
		name = fmt.Sprintf("auto-%dhop-%s-%s", len(picked), suffix, time.Now().Format("1504"))
	}
	return cm.SaveWithOpts(name, picked, endWithTor, true, torExitNodes)
}

func (s *webServer) registerChainRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/chains", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		smp := read(s.dir, false)().(sample)
		activeChainID := ""
		if smp.state == "active" && s.chains != nil {
			if ac := s.chains.FindByProfile(smp.active); ac != nil {
				activeChainID = ac.ID
			}
		}

		type hopOption struct {
			Name    string `json:"name"`
			Title   string `json:"title"`
			Kind    string `json:"kind"`
			Country string `json:"country"`
		}
		opts := make([]hopOption, 0, len(smp.items))
		for _, it := range smp.items {
			if it.name == "tor-exit" || strings.HasPrefix(it.name, "chain-") {
				continue
			}
			ob := eligible(s.dir, it.name)
			if ob == nil {
				continue
			}
			if t, _ := ob["type"].(string); strings.EqualFold(t, "http") {
				// Exclude plain HTTP proxies from Chain Builder dropdown (they return 403 on detour/Tor ports)
				continue
			}
			code, title := country(it.title)
			if title == "" {
				title = it.name
			}
			opts = append(opts, hopOption{
				Name:    it.name,
				Title:   title,
				Kind:    it.kind,
				Country: code,
			})
		}

		var list []vpnChain
		if s.chains != nil {
			list = s.chains.List()
			for i := range list {
				if list[i].OPSECScore == 0 {
					list[i].OPSECScore, list[i].Countries = s.chains.computeOPSEC(list[i].Hops, list[i].EndWithTor)
				}
			}
		}
		if list == nil {
			list = []vpnChain{}
		}
		writeJSONResp(w, http.StatusOK, map[string]any{
			"chains":            list,
			"active_chain_id":   activeChainID,
			"eligible_profiles": opts,
		})
	}))

	mux.HandleFunc("POST /api/chains/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID           string   `json:"id"`
			Name         string   `json:"name"`
			Hops         []string `json:"hops"`
			EndWithTor   bool     `json:"end_with_tor"`
			AutoFailover *bool    `json:"auto_failover"`
			TorExitNodes string   `json:"tor_exit_nodes"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
			return
		}
		af := true
		if req.AutoFailover != nil {
			af = *req.AutoFailover
		}
		var ch vpnChain
		var err error
		if strings.TrimSpace(req.ID) != "" {
			ch, err = s.chains.Update(strings.TrimSpace(req.ID), req.Name, req.Hops, req.EndWithTor, req.TorExitNodes, af)
		} else {
			ch, err = s.chains.SaveWithOpts(req.Name, req.Hops, req.EndWithTor, af, req.TorExitNodes)
		}
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		routeStr := strings.Join(ch.Hops, " -> ")
		if ch.EndWithTor {
			routeStr += " -> Tor"
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "chain_save", "ok", fmt.Sprintf("%s (%s)", ch.Name, routeStr))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "chain": ch})
	}))

	mux.HandleFunc("POST /api/chains/auto", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Name         string `json:"name"`
			Hops         int    `json:"hops"`
			EndWithTor   bool   `json:"end_with_tor"`
			TorExitNodes string `json:"tor_exit_nodes"`
		}
		_ = readJSONBody(r, &req)
		if req.Hops == 0 {
			req.Hops = 3
		}
		ch, err := s.chains.AutoBuild(req.Name, req.Hops, req.EndWithTor, req.TorExitNodes)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "chain_auto_build", "ok", fmt.Sprintf("%s (%s)", ch.Name, strings.Join(ch.Hops, " -> ")))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "chain": ch})
	}))

	mux.HandleFunc("POST /api/chains/heal", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID string `json:"id"`
		}
		if err := readJSONBody(r, &req); err != nil || strings.TrimSpace(req.ID) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "chain id required"})
			return
		}
		healed, events, updated, err := s.chains.HealChain(strings.TrimSpace(req.ID), s)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSONResp(w, http.StatusOK, map[string]any{
			"ok":     true,
			"healed": healed,
			"events": events,
			"chain":  updated,
		})
	}))

	mux.HandleFunc("POST /api/chains/toggle-failover", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID      string `json:"id"`
			Enabled bool   `json:"enabled"`
		}
		if err := readJSONBody(r, &req); err != nil || strings.TrimSpace(req.ID) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "chain id required"})
			return
		}
		ch, err := s.chains.SetAutoFailover(strings.TrimSpace(req.ID), req.Enabled)
		if err != nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "chain": ch})
	}))

	mux.HandleFunc("POST /api/chains/test", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID string `json:"id"`
		}
		if err := readJSONBody(r, &req); err != nil || strings.TrimSpace(req.ID) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "chain id required"})
			return
		}
		res, err := s.chains.TestChain(strings.TrimSpace(req.ID), s)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "result": res})
	}))

	mux.HandleFunc("POST /api/chains/rotate", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		if s.tor == nil || !s.tor.Status().Running {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "Tor engine is not running"})
			return
		}
		if err := s.tor.NewCircuit(); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		time.Sleep(1500 * time.Millisecond)
		ip, isTor, err := s.tor.CheckExitIP()
		s.auth.Audit(clientIPKey(r), sess.Username, "chain_tor_rotate", "ok", "new Tor exit IP: "+ip)
		writeJSONResp(w, http.StatusOK, map[string]any{
			"ok":     true,
			"ip":     ip,
			"is_tor": isTor,
			"error":  func() string { if err != nil { return err.Error() }; return "" }(),
		})
	}))

	mux.HandleFunc("POST /api/chains/activate", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID string `json:"id"`
		}
		if err := readJSONBody(r, &req); err != nil || strings.TrimSpace(req.ID) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "chain id required"})
			return
		}
		ch, err := s.chains.Activate(strings.TrimSpace(req.ID), s)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		routeStr := strings.Join(ch.Hops, " -> ")
		if ch.EndWithTor {
			routeStr += " -> Tor"
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "chain_activate", "ok", fmt.Sprintf("%s (%s)", ch.Name, routeStr))
		writeJSONResp(w, http.StatusOK, map[string]any{
			"ok":      true,
			"chain":   ch,
			"message": fmt.Sprintf("Chain %q active (%s)", ch.Name, routeStr),
		})
	}))

	mux.HandleFunc("POST /api/chains/delete", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID string `json:"id"`
		}
		if err := readJSONBody(r, &req); err != nil || strings.TrimSpace(req.ID) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "chain id required"})
			return
		}
		if err := s.chains.Delete(strings.TrimSpace(req.ID)); err != nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "chain_delete", "warn", req.ID)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))
}
