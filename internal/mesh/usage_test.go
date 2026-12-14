package mesh

import (
	"bytes"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestUsageAndBudget(t *testing.T) {
	dir := t.TempDir()
	s, e := Open(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	n, e := s.Save(Network{Name: "test", CIDR: "10.96.77.0/24"})
	must(e)
	id := n.ID
	for _, bad := range []string{"0GiB", "-4MiB", "100", "99999999999999999999TiB"} {
		if _, e = s.Budget(id, bad); e == nil {
			t.Fatal(bad)
		}
	}
	_, e = s.Budget(id, "1KiB")
	must(e)
	day := "2024-02-29"
	must(s.account(id, day, 819, 0, 1))
	if len(Latest(dir, 5)) != 0 {
		t.Fatal("too early")
	}
	must(s.account(id, day, 1, 0, 0))
	if a := Latest(dir, 5); len(a) != 1 || a[0].Kind != "Budget 80%" {
		t.Fatal(a)
	}
	second, e := Open(dir)
	must(e)
	defer second.Close()
	var wg sync.WaitGroup
	for _, store := range []*Store{s, second} {
		wg.Add(1)
		go func(db *Store) {
			defer wg.Done()
			if e := db.account(id, day, 0, 204, 0); e != nil {
				t.Error(e)
			}
		}(store)
	}
	wg.Wait()
	if a := Latest(dir, 5); len(a) != 2 || a[0].Kind != "Budget 100%" {
		t.Fatal(a)
	}
	must(s.account(id, "2024-03-01", 820, 0, 0))
	if len(Latest(dir, 5)) != 3 {
		t.Fatal("month reset")
	}
	r, e := s.Usage(id, "month", day)
	must(e)
	if len(r.Days) != 29 || r.RX != 820 || r.TX != 408 || r.Starts != 1 {
		t.Fatal(r)
	}
	var buf bytes.Buffer
	must(r.CSV(&buf))
	if !strings.Contains(buf.String(), "2024-02-29,820,408,1228,1") {
		t.Fatal("csv")
	}
	r, e = s.Usage(id, "week", day)
	must(e)
	if r.From != "2024-02-24" || r.To != "2024-03-01" || r.RX != 1640 {
		t.Fatal(r)
	}
	_, e = s.Budget(id, "off")
	must(e)
	must(s.account(id, "2024-03-02", 5000, 0, 0))
	if len(Latest(dir, 5)) != 3 {
		t.Fatal("alert while disabled")
	}
	start, end, e := Bounds("2024-12-31", "week")
	must(e)
	if start.Weekday() != time.Saturday || end.Year() != 2025 {
		t.Fatal(start, end)
	}
}
