package mesh

import (
	"net/netip"
	"testing"
)

func TestAccessValidation(t *testing.T) {
	for _, x := range []string{"tcp:0", "tcp:65536", "tcp:80; accept", "udp:-1", "anything", "icmp,", "tcp:80\n"} {
		if _, e := rules(x); e == nil {
			t.Fatal(x)
		}
	}
	for _, x := range []string{"all", "none", "udp:53,icmp,tcp:443"} {
		if _, e := rules(x); e != nil {
			t.Fatal(e)
		}
	}
	if privateSubnet(netip.MustParsePrefix("10.0.0.0/7")) {
		t.Fatal("overbroad subnet")
	}
}
