package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type opsecCheck struct {
	ID     string `json:"id"`
	Status string `json:"status"` // ok, warn, fail
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

func (s *webServer) opsecAudit() (int, []opsecCheck) {
	root := filepath.Dir(s.dir)
	var checks []opsecCheck
	add := func(id, status, title, detail string) {
		checks = append(checks, opsecCheck{ID: id, Status: status, Title: title, Detail: detail})
	}

	// 1. Transport security
	if s.tlsEnabled {
		add("tls", "ok", "HTTPS / TLS Transport", "Encrypted with ECDSA P-256 TLS + Secure cookies")
	} else if strings.HasPrefix(s.bindAddr, "127.0.0.1:") || strings.HasPrefix(s.bindAddr, "[::1]:") {
		add("tls", "ok", "Loopback-only Binding", "Listening on "+s.bindAddr+" (not exposed to LAN)")
	} else {
		add("tls", "warn", "Plaintext HTTP on LAN", "Listening on "+s.bindAddr+" without TLS — enable --tls for encrypted credentials")
	}

	// 2. Sensitive file permissions (must be 0600 / no group or world access)
	sensitive := []string{
		filepath.Join(root, "web-auth.json"),
		filepath.Join(root, "web-audit.jsonl"),
		filepath.Join(root, "meter-api.json"),
		filepath.Join(root, "subscriptions.json"),
		filepath.Join(root, "web-tls", "key.pem"),
	}
	badPerms := []string{}
	checkedFiles := 0
	for _, p := range sensitive {
		if st, err := os.Stat(p); err == nil {
			checkedFiles++
			if st.Mode().Perm()&0077 != 0 {
				badPerms = append(badPerms, fmt.Sprintf("%s (%04o)", filepath.Base(p), st.Mode().Perm()))
			}
		}
	}
	if len(badPerms) == 0 {
		add("perms", "ok", "Secret File Permissions", fmt.Sprintf("%d sensitive files locked to 0600", checkedFiles))
	} else {
		add("perms", "fail", "Exposed Secret Permissions", "Tighten to 0600: "+strings.Join(badPerms, ", "))
	}

	// 3. Profiles directory mode
	if st, err := os.Stat(s.dir); err == nil {
		if st.Mode().Perm()&0077 != 0 {
			add("profdir", "warn", "Profiles Directory Mode", fmt.Sprintf("Mode %04o allows non-owner access (recommend 0700)", st.Mode().Perm()))
		} else {
			add("profdir", "ok", "Profiles Directory Isolation", "Locked to owner-only (0700)")
		}
	}

	// 4. IPv6 leak surface check
	ipv6Disabled := false
	if raw, err := os.ReadFile("/proc/sys/net/ipv6/conf/all/disable_ipv6"); err == nil && strings.TrimSpace(string(raw)) == "1" {
		ipv6Disabled = true
	}
	if ipv6Disabled {
		add("ipv6", "ok", "IPv6 Leak Surface", "System IPv6 disabled via sysctl")
	} else {
		add("ipv6", "warn", "IPv6 Enabled on Host", "Ensure IPv6 traffic does not bypass IPv4-only VPN/TUN routes")
	}

	// 5. Tunnel & proxy posture
	smp := read(s.dir, false)().(sample)
	if smp.state == "active" && smp.tun {
		add("route", "ok", "Full-System Tunnel Active", "Profile "+smp.active+" routing via TUN")
	} else if smp.state == "active" {
		add("route", "warn", "Local Proxy Mode Only", "Profile "+smp.active+" active on 127.0.0.1:17890 (non-proxied apps use direct route)")
	} else {
		add("route", "warn", "VPN Disconnected", "All system traffic currently uses direct ISP route")
	}

	// 6. Auth & session hygiene
	sessions, recentFails := s.auth.Stats()
	if recentFails > 0 {
		add("auth", "warn", "Failed Login Attempts", fmt.Sprintf("%d failed logins in last 5m · %d active sessions", recentFails, sessions))
	} else {
		add("auth", "ok", "Session & Brute-Force Guard", fmt.Sprintf("0 failed logins · %d active session(s) · CSRF & rate-limit armed", sessions))
	}

	// Compute score 0-100
	score := 100
	for _, c := range checks {
		switch c.Status {
		case "fail":
			score -= 25
		case "warn":
			score -= 10
		}
	}
	if score < 0 {
		score = 0
	}
	return score, checks
}
