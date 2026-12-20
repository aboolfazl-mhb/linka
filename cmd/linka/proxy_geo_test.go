package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProxyPersistence(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "profiles")
	addr := "1.0.0.255:80"
	if e := os.WriteFile(filepath.Join(root, "dbip-country.csv"), []byte("1.0.0.0,1.0.0.255,AU\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := saveProxyResults(dir, map[string]bool{addr: true}, measurements{addr: "123 ms"}); e != nil {
		t.Fatal(e)
	}
	m := model{dir: dir, page: proxyPage}
	m.proxies = loadProxyCache(dir)
	m.items = []item{{"example", "HTTP", addr, "test"}}
	if m.ping(m.items[0]) != "123 ms" || m.measure() != nil {
		t.Fatal("cached result refreshed")
	}
	code, title := country(m.proxies[addr].label("test"))
	if code != "AU" || !strings.Contains(title, "Australia · test") {
		t.Fatal(code, title)
	}
	if m.measureProfiles(true) == nil {
		t.Fatal("manual refresh unavailable")
	}
}
