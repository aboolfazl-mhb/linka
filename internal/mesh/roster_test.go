package mesh

import (
	"sync"
	"testing"
)

func TestRoster(t *testing.T) {
	base := testBase(t)
	d := t.TempDir()
	s, e := Open(d)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	n, e := s.Save(Network{Name: "Office", CIDR: base + "0/30"})
	if e != nil {
		t.Fatal(e)
	}
	check := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	reject := func(e error) {
		t.Helper()
		if e == nil {
			t.Fatal("expected rejection")
		}
	}
	add := func(id, name string) error { return s.Change(id, "add", Entry{Name: name}) }
	check(add(n.ID, "Alice"))
	reject(add(n.ID, "alice"))
	check(add(n.ID, "Bob"))
	m, e := s.Entries(n.ID)
	check(e)
	reject(s.Delete(n))
	b, e := Open(d)
	check(e)
	defer b.Close()
	var wg sync.WaitGroup
	for i, x := range []*Store{s, b} {
		wg.Add(1)
		go func(i int, x *Store) {
			defer wg.Done()
			if err := x.Change(m[i].ID, "add", Entry{Name: "Phone"}); err != nil {
				t.Error(err)
			}
		}(i, x)
	}
	wg.Wait()
	a, e := s.Entries(m[0].ID)
	check(e)
	z, e := s.Entries(m[1].ID)
	check(e)
	if len(a) != 1 || len(z) != 1 || a[0].IP == z[0].IP {
		t.Fatal(a, z)
	}
	reject(add(m[0].ID, "Full"))
	reject(s.Change(m[1].ID, "delete", a[0]))
	reject(s.Change(n.ID, "delete", m[0]))
	n.CIDR = base + "0/24"
	_, e = s.Save(n)
	reject(e)
	check(s.Change(n.ID, "disable", m[0]))
	reject(s.Change(n.ID, "enable", m[0]))
	a, e = b.Entries(m[0].ID)
	check(e)
	if a[0].Status() != "member disabled" {
		t.Fatal(a)
	}
	check(s.Change(m[0].ID, "delete", a[0]))
	check(add(m[1].ID, "Laptop"))
}
