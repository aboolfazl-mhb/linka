package main

import (
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
)

type lanGrant struct{ host, match string }

func parseLAN(raw, subnet string) ([]lanGrant, error) {
	if raw == "" || raw == "-" {
		return nil, nil
	}
	pool, e := accessPrefix(subnet)
	if e != nil {
		return nil, e
	}
	items := strings.Split(raw, ",")
	if len(items) > 16 {
		return nil, errors.New("maximum 16 rules per client")
	}
	var grants []lanGrant
	for _, item := range items {
		parts := strings.Split(strings.TrimSpace(item), ":")
		ip, e := netip.ParseAddr(parts[0])
		if e != nil || !ip.Is4() || !ip.IsPrivate() || pool.Contains(ip) {
			return nil, errors.New("use private IPv4 outside the VPN pool")
		}
		g := lanGrant{host: ip.String()}
		switch {
		case len(parts) == 2 && parts[1] == "*":
		case len(parts) == 2 && parts[1] == "ping":
			g.match = " icmp type echo-request"
		case len(parts) == 3 && (parts[1] == "tcp" || parts[1] == "udp"):
			port, err := strconv.ParseUint(parts[2], 10, 16)
			if err != nil || port == 0 {
				return nil, errors.New("port must be 1-65535")
			}
			g.match = fmt.Sprintf(" %s dport %d", parts[1], port)
		default:
			return nil, errors.New("use IP:tcp:443, IP:udp:53, IP:ping or IP:*")
		}
		grants = append(grants, g)
	}
	return grants, nil
}
func hasPolicies(clients []reservation) bool {
	for _, c := range clients {
		if c.Policy != "" || c.Exit != "" {
			return true
		}
	}
	return false
}
func (j tcpJob) grants(c reservation) []lanGrant {
	if j.Host != "" {
		return []lanGrant{{host: j.Host}}
	}
	gs, _ := parseLAN(c.Policy, j.Server.Subnet)
	return gs
}
func (j tcpJob) destinations(c reservation) []string {
	seen := map[string]bool{}
	var hosts []string
	for _, g := range j.grants(c) {
		if !seen[g.host] {
			hosts = append(hosts, g.host)
			seen[g.host] = true
		}
	}
	return hosts
}
func (j tcpJob) pushes(c reservation) string {
	var s strings.Builder
	if c.Exit != "" {
		s.WriteString("push \"redirect-gateway def1\"\npush \"dhcp-option DNS 1.1.1.1\"\n")
	}
	for _, ip := range j.serviceRoutes(c) {
		fmt.Fprintf(&s, "push \"route %s 255.255.255.255\"\n", ip)
	}
	return s.String()
}
func (j tcpJob) lanRules(dev, gw string) string {
	var s strings.Builder
	fmt.Fprintf(&s, `create table inet %[1]s
add chain inet %[1]s incoming { type filter hook input priority -10; policy accept; }
add rule inet %[1]s incoming iifname "%[1]s" ip saddr %[2]s ip daddr %[3]s icmp type echo-request accept
%[4]sadd rule inet %[1]s incoming iifname "%[1]s" drop
add chain inet %[1]s transit { type filter hook forward priority -10; policy accept; }
add chain inet %[1]s lan_nat { type nat hook postrouting priority srcnat; policy accept; }
`, dev, j.Server.Subnet, gw, j.webRules(dev))
	s.WriteString(j.internetRules(dev))
	for _, c := range j.Clients {
		for _, g := range j.grants(c) {
			fmt.Fprintf(&s, "add rule inet %s transit iifname %q ip saddr %s ip daddr %s%s accept\n", dev, dev, c.IP, g.host, g.match)
		}
		for _, host := range j.destinations(c) {
			fmt.Fprintf(&s, "add rule inet %s lan_nat iifname %q ip saddr %s ip daddr %s masquerade\n", dev, dev, c.IP, host)
			fmt.Fprintf(&s, "add rule inet %s transit oifname %q ip saddr %s ip daddr %s ct state established,related accept\n", dev, dev, host, c.IP)
		}
	}
	fmt.Fprintf(&s, "add rule inet %s transit iifname %q drop\nadd rule inet %s transit oifname %q drop\n", dev, dev, dev, dev)
	return s.String() + j.meterRules(dev)
}
func saveLAN(a accessServer, c reservation, raw string) error {
	if tcpLive(a.ID) {
		return errors.New("stop the listener first")
	}
	if _, e := parseLAN(raw, a.Subnet); e != nil {
		return e
	}
	return changed(db.Exec("INSERT INTO access_policy(client,rules) SELECT id,? FROM access_reservations WHERE id=? AND server=? ON CONFLICT(client) DO UPDATE SET rules=excluded.rules", raw, c.ID, a.ID))
}
