package mesh

import "testing"

func TestLifecycle(t *testing.T) {
	base := testBase(t)
	d := t.TempDir()
	s, e := Open(d)
	if e != nil {
		t.Fatal(e)
	}
	n, e := s.Save(Network{Name: "Office", CIDR: base + "0/24"})
	if e != nil {
		t.Fatal(e)
	}
	s.Close()
	s, e = Open(d)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if v, e := s.Get(n.ID); e != nil || v != n {
		t.Fatal(v, e)
	}
	for _, v := range []Network{{Name: "office", CIDR: "10.78.0.0/24"}, {Name: "B", CIDR: base + "128/25"}, {Name: "B", CIDR: "172.30.255.0/24"}, {Name: "B", CIDR: "8.8.8.0/24"}, {Name: "B", CIDR: "10.78.0.1/24"}} {
		if _, e = s.Save(v); e == nil {
			t.Fatal(v)
		}
	}
	n.Name = "Home"
	v, e := s.Save(n)
	if e != nil || v.ID != n.ID || v.Name != "Home" {
		t.Fatal(v, e)
	}
	if _, e = s.Save(n); e == nil || s.Delete(n) == nil {
		t.Fatal("stale revision")
	}
	if e = s.Delete(v); e != nil {
		t.Fatal(e)
	}
	if a, e := s.List(); e != nil || len(a) != 0 {
		t.Fatal(a, e)
	}
}
func TestConcurrentOverlap(t *testing.T) {
	base := testBase(t)
	d := t.TempDir()
	a, e := Open(d)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	b, e := Open(d)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close()
	results := make(chan error, 2)
	go func() { _, e := a.Save(Network{Name: "A", CIDR: base + "0/24"}); results <- e }()
	go func() { _, e := b.Save(Network{Name: "B", CIDR: base + "0/25"}); results <- e }()
	if (<-results == nil) == (<-results == nil) {
		t.Fatal("expected one successful write")
	}
}
