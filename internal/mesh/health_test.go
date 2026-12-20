package mesh

import (
	"strings"
	"testing"
	"time"
)

func TestHealthReport(t *testing.T) {
	s, e := Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	n, e := s.Save(Network{Name: "test", CIDR: "10.96.77.0/24"})
	if e != nil {
		t.Fatal(e)
	}
	h, e := s.Health(n.ID)
	if e != nil || len(h.Issues) == 0 || h.Devices != 0 {
		t.Fatal(h, e)
	}
	if e = s.Change(n.ID, "add", Entry{Name: "A"}); e != nil {
		t.Fatal(e)
	}
	m, e := s.Entries(n.ID)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Change(m[0].ID, "add", Entry{Name: "B"}); e != nil {
		t.Fatal(e)
	}
	if e = s.Change(n.ID, "disable", m[0]); e != nil {
		t.Fatal(e)
	}
	h, e = s.Health(n.ID)
	if e != nil || h.Disabled != 1 || h.Members != 1 || h.Unpaired != 1 {
		t.Fatal(h, e)
	}
	h.Up = 1
	v := h
	v.At = h.At.Add(time.Second)
	v.RX = 2048
	v.TX = 1024
	if !strings.Contains(v.Rates(h), "2.0 KiB/s") {
		t.Fatal(v.Rates(h))
	}
	v.Interfaces = "other"
	if strings.Contains(v.Rates(h), "KiB") {
		t.Fatal("counter reset")
	}
}
