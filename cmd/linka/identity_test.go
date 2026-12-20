package main

import (
	"strings"
	"testing"
)

func TestMasked(t *testing.T) {
	m := model{}
	m.identity = identity{key: m.routeKey(), system: location{IP: "203.0.113.41"}, proxy: location{IP: "192.0.2.1"}}
	m.state = "active"
	m.identity.key = m.routeKey()
	if strings.Contains(strings.Join(m.ipRows(50), " "), "203.0.113.41") {
		t.Fatal("not masked")
	}
	m.showIP = true
	if !strings.Contains(strings.Join(m.ipRows(50), " "), "192.0.2.1") {
		t.Fatal("proxy missing")
	}
	m.active = "changed"
	if strings.Contains(strings.Join(m.ipRows(50), " "), "192.0.2.1") {
		t.Fatal("stale")
	}
}
