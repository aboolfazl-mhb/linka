package mesh

import (
	"errors"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
)

const accessHelp = "linka mesh access MEMBER_ID [all|none|icmp,tcp:443,udp:53]"

func rules(raw string) ([]string, error) {
	if raw == "all" {
		return []string{""}, nil
	}
	if raw == "none" {
		return nil, nil
	}
	var a []string
	bad := errors.New(accessHelp)
	if len(raw) > 256 {
		return nil, bad
	}
	for _, part := range strings.Split(raw, ",") {
		if part == "icmp" {
			a = append(a, "icmp type echo-request ")
			continue
		}
		proto, port, ok := strings.Cut(part, ":")
		n, e := strconv.ParseUint(port, 10, 16)
		if !ok || e != nil || n == 0 || (proto != "tcp" && proto != "udp") {
			return nil, bad
		}
		a = append(a, fmt.Sprintf("%s dport %d ", proto, n))
	}
	return a, nil
}
func (s *Store) Access(id string, policy string) (string, error) {
	if policy != "" {
		if _, e := rules(policy); e != nil {
			return "", e
		}
		if _, e := s.db.Exec("UPDATE members SET policy=?,rev=rev+1 WHERE id=?", policy, id); e != nil {
			return "", e
		}
	}
	var value string
	e := s.db.QueryRow("SELECT policy FROM members WHERE id=?", id).Scan(&value)
	return value, e
}
func filter(name string, v state) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "add table ip %s\nadd chain ip %s incoming { type filter hook input priority -5; policy accept; }\nadd chain ip %s transit { type filter hook forward priority -5; policy accept; }\n", name, name, name)
	fmt.Fprintf(&b, "add rule ip %s transit iifname \"%s\" drop\n", name, name)
	prefix := fmt.Sprintf("add rule ip %s incoming iifname \"%s\" ", name, name)
	b.WriteString(prefix + "ct direction reply ct state established,related accept\n")
	for _, p := range v.Peers {
		ip, e := netip.ParseAddr(p.IP)
		if e != nil {
			return "", e
		}
		a, e := rules(p.Policy)
		if e != nil {
			return "", e
		}
		for _, r := range a {
			fmt.Fprintf(&b, "%sip saddr %s ip daddr %s %saccept\n", prefix, ip, v.IP, r)
		}
	}
	b.WriteString(prefix + "drop\n")
	return b.String(), nil
}

func privateSubnet(p netip.Prefix) bool {
	for _, cidr := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"} {
		r := netip.MustParsePrefix(cidr)
		if r.Contains(p.Addr()) && p.Bits() >= r.Bits() && p.Bits() <= 30 {
			return true
		}
	}
	return false
}
