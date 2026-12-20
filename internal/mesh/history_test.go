package mesh

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDailyAndAlerts(t *testing.T) {
	dir := t.TempDir()
	s, e := Open(dir)
	if e != nil {
		t.Fatal(e)
	}
	n, e := s.Save(Network{Name: "Test", CIDR: "10.96.77.0/24"})
	if e != nil {
		t.Fatal(e)
	}
	r := record{s: s, net: n.ID, local: "Client", mode: "Direct", seen: map[string]string{}, names: map[string]string{}}
	r.Write([]byte("MET"))
	r.Write([]byte("ER 100 200\nMETER 100 200\nMETER 250 400\n"))
	for _, now := range []int64{1000, 1001, 1181, 1182} {
		r.handshakes([]string{"fake-key", "1000"}, now)
	}
	r.handshakes([]string{"fake-key", "1183"}, 1183)
	r.finish()
	s.Close()
	s, e = Open(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	a, e := s.History(n.ID, Day(0))
	if e != nil || len(a.Events) != 5 || a.Starts != 1 || a.RX != 250 || a.TX != 400 {
		t.Fatal(a, e)
	}
	b, _ := json.Marshal(a)
	if strings.Contains(string(b), "fake-key") || !strings.Contains(string(b), "Handshake stale") {
		t.Fatal("unexpected report")
	}
	if a, e = s.History(n.ID, Day(-1)); e != nil || len(a.Events) != 0 || a.RX != 0 {
		t.Fatal(a, e)
	}
	if len(Latest(dir, 3)) != 3 {
		t.Fatal("alerts missing")
	}
	if e = s.Delete(n); e != nil || len(Latest(dir, 5)) != 0 {
		t.Fatal("delete did not clear history", e)
	}
	if time.Date(2026, 1, 1, 21, 0, 0, 0, time.UTC).In(zone).Day() != 2 {
		t.Fatal("timezone")
	}
}
