package main

import (
	"bufio"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type proxyInfo struct {
	Code, Country, Ping string
	Checked             time.Time
}
type proxyCache map[string]proxyInfo

func loadProxyCache(dir string) proxyCache {
	var cache proxyCache
	if dir != "" {
		_ = readJSON(file(dir, "proxy-info"), &cache)
	}
	if cache == nil {
		cache = proxyCache{}
	}
	return cache
}
func (p proxyInfo) label(title string) string {
	if p.Country == "" || len(p.Code) != 2 || p.Code[0] < 'A' || p.Code[0] > 'Z' || p.Code[1] < 'A' || p.Code[1] > 'Z' {
		return title
	}
	_, base := country(title)
	return fmt.Sprintf("%c%c %s · %s", 0x1f1e6+int(p.Code[0]-'A'), 0x1f1e6+int(p.Code[1]-'A'), clean(p.Country), base)
}

// DB-IP Country Lite CSV from https://db-ip.com/db/download/ip-to-country-lite
// Resolve numeric server addresses locally, without sending them to an API.
func proxyCountries(path string, targets map[string]bool) map[string]proxyInfo {
	out := map[string]proxyInfo{}
	hosts := map[netip.Addr][]string{}
	var ips []netip.Addr
	for addr := range targets {
		host, _, err := net.SplitHostPort(addr)
		if err != nil {
			continue
		}
		ip, err := netip.ParseAddr(host)
		if err != nil || ip.IsPrivate() || !ip.IsGlobalUnicast() {
			continue
		}
		ip = ip.Unmap()
		if len(hosts[ip]) == 0 {
			ips = append(ips, ip)
		}
		hosts[ip] = append(hosts[ip], addr)
	}
	if len(ips) == 0 {
		return out
	}
	sort.Slice(ips, func(i, j int) bool { return ips[i].Less(ips[j]) })
	names := map[string]string{}
	b, _ := os.ReadFile("/usr/share/zoneinfo/iso3166.tab")
	for _, line := range strings.Split(string(b), "\n") {
		code, name, ok := strings.Cut(line, "\t")
		if ok && len(code) == 2 {
			names[code] = strings.TrimSpace(name)
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Split(sc.Text(), ",")
		if len(fields) != 3 {
			continue
		}
		first, e1 := netip.ParseAddr(fields[0])
		last, e2 := netip.ParseAddr(fields[1])
		if e1 != nil || e2 != nil || last.Less(first) {
			continue
		}
		j := sort.Search(len(ips), func(i int) bool { return !ips[i].Less(first) })
		for ; j < len(ips) && !last.Less(ips[j]); j++ {
			code := fields[2]
			for _, addr := range hosts[ips[j]] {
				out[addr] = proxyInfo{Code: code, Country: names[code]}
			}
		}
		if len(out) == len(targets) {
			break
		}
	}
	return out
}

func saveProxyResults(dir string, targets map[string]bool, results measurements) error {
	if dir == "" || len(targets) == 0 {
		return nil
	}
	cache := loadProxyCache(dir)
	geo := proxyCountries(filepath.Join(filepath.Dir(dir), "dbip-country.csv"), targets)
	for addr := range targets {
		p := geo[addr]
		if p.Country == "" {
			p = cache[addr]
		}
		p.Ping = results[addr]
		p.Checked = time.Now()
		cache[addr] = p
	}
	return writeJSON(file(dir, "proxy-info"), cache)
}
