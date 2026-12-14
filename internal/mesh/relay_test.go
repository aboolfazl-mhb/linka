package mesh

import (
	"net/netip"
	"strings"
	"testing"
)

func TestRelayBoundaries(t *testing.T) {
	for _, ep := range []string{"127.0.0.2:40000", "127.0.0.1:53", "localhost:8080", "192.0.2.1:51828"} {
		if loopRelay(ep) {
			t.Fatal(ep)
		}
	}
	if !loopRelay("127.0.0.1:51829") {
		t.Fatal("relay socket rejected")
	}
	for _, frame := range []string{"", "\x00\x01", "\xff\xff", "\x00\x20short"} {
		if recvFrames(strings.NewReader(frame), nil, netip.AddrPort{}) == nil {
			t.Fatal("accepted invalid frame")
		}
	}
}
