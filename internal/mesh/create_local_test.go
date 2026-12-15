package mesh

import (
	"fmt"
	"net/netip"
	"testing"
)

func testBase(t *testing.T) string {
	t.Helper()
	for i := 0; i < 256; i++ {
		base := fmt.Sprintf("10.%d.199.", i)
		if checkRoutes(netip.MustParsePrefix(base+"0/24")) == nil {
			return base
		}
	}
	t.Fatal("no available private subnet")
	return ""
}
func TestSetupRollback(t *testing.T) {
	s, e := Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	_, e = s.db.Exec("CREATE TRIGGER reject_key BEFORE INSERT ON identities BEGIN SELECT RAISE(ABORT,'reject'); END;")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.CreateLocal(Network{Name: "Lab", CIDR: testBase(t) + "0/24"}, "VM"); e == nil {
		t.Fatal("expected rollback")
	}
	for _, table := range []string{"networks", "members", "devices", "identities"} {
		var count int
		if err := s.db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil || count != 0 {
			t.Fatal(table, err, count)
		}
	}
}
func TestSuggest(t *testing.T) {
	if SuggestSubnet([]Network{{CIDR: "10.77.0.0/16"}}, []netip.Prefix{netip.MustParsePrefix("10.78.0.0/25")}) != "10.79.0.0/24" {
		t.Fatal("overlap")
	}
}
