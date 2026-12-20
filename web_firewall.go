package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type bannedIP struct {
	IP     string `json:"ip"`
	Reason string `json:"reason"`
	At     string `json:"at"`
	By     string `json:"by"`
}

type fwPortRule struct {
	Proto  string `json:"proto"`  // tcp | udp
	Port   int    `json:"port"`   // 1..65535
	Action string `json:"action"` // accept | drop
	Note   string `json:"note"`
}

type firewallConfig struct {
	Banned []bannedIP   `json:"banned"`
	Rules  []fwPortRule `json:"rules"`
}

type listeningPortDTO struct {
	Proto   string `json:"proto"`
	Address string `json:"address"`
	Port    string `json:"port"`
	Process string `json:"process"`
}

type firewallManager struct {
	mu          sync.RWMutex
	path        string
	rulesetPath string
	cfg         firewallConfig
	banMap      map[string]bool
	nftApplied  bool
	nftNote     string
}

func newFirewallManager(dir string) *firewallManager {
	root := filepath.Dir(dir)
	fm := &firewallManager{
		path:        filepath.Join(root, "firewall.json"),
		rulesetPath: filepath.Join(root, "firewall.nft"),
		banMap:      map[string]bool{},
		cfg:         firewallConfig{Banned: []bannedIP{}, Rules: []fwPortRule{}},
	}
	var loaded firewallConfig
	if readJSON(fm.path, &loaded) == nil {
		if loaded.Banned == nil {
			loaded.Banned = []bannedIP{}
		}
		if loaded.Rules == nil {
			loaded.Rules = []fwPortRule{}
		}
		fm.cfg = loaded
		for _, b := range loaded.Banned {
			fm.banMap[b.IP] = true
		}
	}
	return fm
}

func (fm *firewallManager) IsBanned(remoteAddr string) bool {
	host := remoteAddr
	if h, _, err := net.SplitHostPort(remoteAddr); err == nil {
		host = h
	}
	fm.mu.RLock()
	banned := fm.banMap[host]
	fm.mu.RUnlock()
	return banned
}

func (fm *firewallManager) buildRulesetLocked() string {
	var b strings.Builder
	b.WriteString("table inet linka_fw {\n")
	b.WriteString("  chain input {\n")
	b.WriteString("    type filter hook input priority -10; policy accept;\n")
	b.WriteString("    iif \"lo\" accept\n")
	for _, ban := range fm.cfg.Banned {
		if ip := net.ParseIP(ban.IP); ip != nil {
			if ip.To4() != nil {
				b.WriteString(fmt.Sprintf("    ip saddr %s drop # %s\n", ban.IP, ban.Reason))
			} else {
				b.WriteString(fmt.Sprintf("    ip6 saddr %s drop # %s\n", ban.IP, ban.Reason))
			}
		}
	}
	for _, r := range fm.cfg.Rules {
		if r.Port >= 1 && r.Port <= 65535 && (r.Proto == "tcp" || r.Proto == "udp") {
			act := "drop"
			if r.Action == "accept" {
				act = "accept"
			}
			b.WriteString(fmt.Sprintf("    %s dport %d %s # %s\n", r.Proto, r.Port, act, r.Note))
		}
	}
	b.WriteString("  }\n")
	b.WriteString("}\n")
	return b.String()
}

func (fm *firewallManager) syncLocked() {
	_ = writeJSON(fm.path, fm.cfg)
	_ = os.Chmod(fm.path, 0600)
	rs := fm.buildRulesetLocked()
	_ = os.WriteFile(fm.rulesetPath, []byte(rs), 0600)

	// Try applying via nft if running with CAP_NET_ADMIN / passwordless sudo; otherwise HTTP-layer ban still enforces immediately.
	if _, err := exec.LookPath("nft"); err == nil {
		_ = exec.Command("nft", "delete", "table", "inet", "linka_fw").Run()
		if out, err := exec.Command("nft", "-f", fm.rulesetPath).CombinedOutput(); err == nil {
			fm.nftApplied = true
			fm.nftNote = "Applied to kernel nftables (inet linka_fw)"
		} else {
			fm.nftApplied = false
			msg := strings.TrimSpace(string(out))
			if msg == "" {
				msg = err.Error()
			}
			fm.nftNote = "Enforced in LINKA HTTP/Site layer (for kernel nftables run: sudo nft -f " + fm.rulesetPath + ")"
			_ = msg
		}
	} else {
		fm.nftApplied = false
		fm.nftNote = "Enforced in LINKA HTTP/Site layer (nft binary not found)"
	}
}

func (fm *firewallManager) Ban(ip, reason, by string) error {
	ip = strings.TrimSpace(ip)
	if parsed := net.ParseIP(ip); parsed == nil {
		return fmt.Errorf("invalid IP address: %q", ip)
	}
	if ip == "127.0.0.1" || ip == "::1" {
		return fmt.Errorf("cannot ban loopback address %s", ip)
	}
	if reason == "" {
		reason = "Manual ban"
	}
	fm.mu.Lock()
	defer fm.mu.Unlock()
	if !fm.banMap[ip] {
		fm.banMap[ip] = true
		fm.cfg.Banned = append([]bannedIP{{
			IP: ip, Reason: reason, At: time.Now().Format("2006-01-02 15:04:05"), By: by,
		}}, fm.cfg.Banned...)
	}
	fm.syncLocked()
	return nil
}

func (fm *firewallManager) Unban(ip string) {
	ip = strings.TrimSpace(ip)
	fm.mu.Lock()
	defer fm.mu.Unlock()
	delete(fm.banMap, ip)
	kept := make([]bannedIP, 0, len(fm.cfg.Banned))
	for _, b := range fm.cfg.Banned {
		if b.IP != ip {
			kept = append(kept, b)
		}
	}
	fm.cfg.Banned = kept
	fm.syncLocked()
}

func (fm *firewallManager) SaveRules(rules []fwPortRule) {
	clean := make([]fwPortRule, 0, len(rules))
	for _, r := range rules {
		p := strings.ToLower(strings.TrimSpace(r.Proto))
		if p != "tcp" && p != "udp" {
			p = "tcp"
		}
		a := strings.ToLower(strings.TrimSpace(r.Action))
		if a != "accept" {
			a = "drop"
		}
		if r.Port >= 1 && r.Port <= 65535 {
			clean = append(clean, fwPortRule{Proto: p, Port: r.Port, Action: a, Note: strings.TrimSpace(r.Note)})
		}
	}
	fm.mu.Lock()
	fm.cfg.Rules = clean
	fm.syncLocked()
	fm.mu.Unlock()
}

func readListeningPorts() []listeningPortDTO {
	out, err := exec.Command("ss", "-tulnp").Output()
	if err != nil {
		return []listeningPortDTO{}
	}
	seen := map[string]bool{}
	res := []listeningPortDTO{}
	for i, ln := range strings.Split(string(out), "\n") {
		if i == 0 || strings.TrimSpace(ln) == "" {
			continue
		}
		fields := strings.Fields(ln)
		if len(fields) < 5 {
			continue
		}
		proto := strings.ToUpper(fields[0])
		local := fields[4]
		proc := ""
		if len(fields) >= 7 {
			proc = fields[6]
		}
		idx := strings.LastIndex(local, ":")
		addr, port := local, ""
		if idx > 0 {
			addr = local[:idx]
			port = local[idx+1:]
		}
		key := proto + "|" + addr + "|" + port
		if seen[key] {
			continue
		}
		seen[key] = true
		res = append(res, listeningPortDTO{Proto: proto, Address: addr, Port: port, Process: proc})
	}
	sort.Slice(res, func(i, j int) bool {
		if res[i].Port != res[j].Port {
			return res[i].Port < res[j].Port
		}
		return res[i].Proto < res[j].Proto
	})
	return res
}

func (s *webServer) registerFirewallRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/firewall", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		s.fw.mu.RLock()
		cfg := s.fw.cfg
		rs := s.fw.buildRulesetLocked()
		applied := s.fw.nftApplied
		note := s.fw.nftNote
		rpath := s.fw.rulesetPath
		s.fw.mu.RUnlock()

		writeJSONResp(w, http.StatusOK, map[string]any{
			"banned":       cfg.Banned,
			"rules":        cfg.Rules,
			"ports":        readListeningPorts(),
			"nft_applied":  applied,
			"nft_note":     note,
			"ruleset_path": rpath,
			"ruleset":      rs,
		})
	}))

	mux.HandleFunc("POST /api/firewall/ban", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			IP     string `json:"ip"`
			Reason string `json:"reason"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if err := s.fw.Ban(req.IP, req.Reason, sess.Username); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "fw_ban_ip", "warn", req.IP+" ("+req.Reason+")")
		if s.alerts != nil {
			s.alerts.NotifyAsync("brute_force", "IP Banned", fmt.Sprintf("IP %s banned by %s (%s)", req.IP, sess.Username, req.Reason))
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/firewall/unban", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			IP string `json:"ip"`
		}
		if err := readJSONBody(r, &req); err != nil || strings.TrimSpace(req.IP) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "ip required"})
			return
		}
		s.fw.Unban(req.IP)
		s.auth.Audit(clientIPKey(r), sess.Username, "fw_unban_ip", "ok", req.IP)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/firewall/rules", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Rules []fwPortRule `json:"rules"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		s.fw.SaveRules(req.Rules)
		s.auth.Audit(clientIPKey(r), sess.Username, "fw_rules_save", "ok", fmt.Sprintf("%d rules", len(req.Rules)))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))
}
