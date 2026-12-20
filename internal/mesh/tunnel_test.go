package mesh

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"net/netip"
	"testing"
)

func TestTunnelSwitches(t *testing.T) {
	s, e := Open(t.TempDir())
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
	for _, name := range []string{"A", "B"} {
		must(s.Change(n.ID, "add", Entry{Name: name}))
	}
	m, e := s.Entries(n.ID)
	must(e)
	for _, v := range m {
		must(s.Change(v.ID, "add", Entry{Name: "device"}))
	}
	a, e := s.Entries(m[0].ID)
	must(e)
	b, e := s.Entries(m[1].ID)
	must(e)
	id := a[0].ID
	must(s.tunnel([]string{"key", id}))
	k, e := ecdh.X25519().GenerateKey(rand.Reader)
	must(e)
	pub := base64.StdEncoding.EncodeToString(k.PublicKey().Bytes())
	if e = s.tunnel([]string{"peer", id, pub, "-"}); e == nil {
		t.Fatal("overwritten local key")
	}
	must(s.tunnel([]string{"peer", b[0].ID, pub, "-"}))
	assert := func(size int) {
		t.Helper()
		v, e := s.snapshot(id, 51820)
		must(e)
		if len(v.Peers) != size {
			t.Fatal("peer count", len(v.Peers))
		}
	}
	assert(1)
	must(s.Change(n.ID, "disable", m[1]))
	assert(0)
	m, e = s.Entries(n.ID)
	must(e)
	must(s.Change(n.ID, "enable", m[1]))
	assert(1)
	must(s.tunnel([]string{"forget", b[0].ID}))
	assert(0)
	for _, ep := range []string{"10.96.77.1:51820", "localhost", "192.0.2.1:0", "192.0.2.1:100\n"} {
		if endpoint(ep, netip.MustParsePrefix(n.CIDR)) {
			t.Fatal(ep)
		}
	}
}
