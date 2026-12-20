package mesh

import (
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"
)

const relayHelp = "linka mesh relay LAN_IP:TCP_PORT | via LOCAL_DEVICE REMOTE_DEVICE UDP_PORT (ticket on stdin)"

func serveRelay(bind string) error {
	addr, e := netip.ParseAddrPort(bind)
	if e != nil || !addr.Addr().Is4() || !addr.Addr().IsGlobalUnicast() || addr.Port() < 1024 {
		return errors.New(relayHelp)
	}
	deadline := time.Now().Add(5 * time.Minute)
	cert, e := temporaryCert(addr, deadline)
	if e != nil {
		return e
	}
	ln, e := net.ListenTCP("tcp4", net.TCPAddrFromAddrPort(addr))
	if e != nil {
		return e
	}
	defer ln.Close()
	if e = ln.SetDeadline(deadline); e != nil {
		return e
	}
	tokens := [2]string{randomText(32), randomText(32)}
	for _, t := range tokens {
		fmt.Printf("linka://relay/%s/%x/%s\n", addr, sha256.Sum256(cert.Certificate[0]), t)
	}
	var sockets [2]net.Conn
	for sockets[0] == nil || sockets[1] == nil {
		raw, e := ln.Accept()
		if e != nil {
			return e
		}
		c := tls.Server(raw, &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}})
		c.SetDeadline(time.Now().Add(5 * time.Second))
		var key [43]byte
		slot := -1
		if _, e = io.ReadFull(c, key[:]); e == nil && time.Now().Before(deadline) {
			for j, t := range tokens {
				if sockets[j] == nil && subtle.ConstantTimeCompare(key[:], []byte(t)) == 1 {
					slot = j
				}
			}
		}
		if slot < 0 {
			c.Close()
			continue
		}
		sockets[slot] = c
		defer c.Close()
		c.SetDeadline(deadline)
	}
	ln.Close()
	for _, c := range sockets {
		if _, e = c.Write([]byte{1}); e != nil {
			return e
		}
		c.SetDeadline(time.Time{})
	}
	fmt.Println("Two endpoints joined")
	done := make(chan error, 2)
	for i, c := range sockets {
		go func(dst, src net.Conn) { _, e := io.Copy(dst, src); done <- e }(c, sockets[1-i])
	}
	return <-done
}

type bridge struct {
	pub, ep string
	done    <-chan error
}

func (s *Store) via(a []string) error {
	bad := errors.New(relayHelp)
	if len(a) != 4 || !validID(a[1]) || !validID(a[2]) {
		return bad
	}
	port, e := strconv.Atoi(a[3])
	if e != nil || port < 1024 || port > 65535 {
		return bad
	}
	state, e := s.snapshot(a[1], port)
	if e != nil {
		return e
	}
	pub, _, local, e := s.Identity(a[2])
	if e != nil || local || pub == "" {
		return bad
	}
	found := false
	for _, p := range state.Peers {
		if p.Key == pub {
			found = true
		}
	}
	if !found {
		return errors.New("peer unavailable or disabled")
	}
	p, e := netip.ParsePrefix(state.CIDR)
	if e != nil {
		return e
	}
	if e = checkRoutes(p); e != nil {
		return e
	}
	fmt.Fprintln(os.Stderr, "Paste private relay ticket:")
	var t string
	if _, e = fmt.Fscan(io.LimitReader(os.Stdin, 512), &t); e != nil {
		return refused
	}
	v := strings.Split(strings.TrimPrefix(t, "linka://relay/"), "/")
	if !strings.HasPrefix(t, "linka://relay/") || len(v) != 3 || len(v[2]) != 43 || !endpoint(v[0], p) || v[0] == "-" {
		return refused
	}
	addr, _ := netip.ParseAddrPort(v[0])
	if addr.Port() < 1024 {
		return refused
	}
	c, e := tls.DialWithDialer(&net.Dialer{Timeout: 6 * time.Second}, "tcp4", v[0], pinned(addr, v[1]))
	if e != nil {
		return e
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Minute))
	if _, e = c.Write([]byte(v[2])); e != nil {
		return e
	}
	var ok [1]byte
	if _, e = io.ReadFull(c, ok[:]); e != nil || ok[0] != 1 {
		return refused
	}
	c.SetDeadline(time.Time{})
	udp, e := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		return e
	}
	defer udp.Close()
	if udp.LocalAddr().(*net.UDPAddr).Port == port {
		return errors.New("retry with another UDP port")
	}
	dst := netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), uint16(port))
	done := make(chan error, 2)
	go func() { done <- sendFrames(c, udp, dst) }()
	go func() { done <- recvFrames(c, udp, dst) }()
	return s.watchBridge(a[1], port, bridge{pub, udp.LocalAddr().String(), done})
}
func sendFrames(w io.Writer, u *net.UDPConn, src netip.AddrPort) error {
	buf := make([]byte, 2051)
	for {
		n, a, e := u.ReadFromUDPAddrPort(buf[2:])
		if e != nil {
			return e
		}
		if a != src || n < 32 || n > 2048 {
			continue
		}
		binary.BigEndian.PutUint16(buf, uint16(n))
		if _, e = w.Write(buf[:n+2]); e != nil {
			return e
		}
	}
}
func recvFrames(r io.Reader, u *net.UDPConn, dst netip.AddrPort) error {
	buf := make([]byte, 2048)
	for {
		if _, e := io.ReadFull(r, buf[:2]); e != nil {
			return e
		}
		n := int(binary.BigEndian.Uint16(buf))
		if n < 32 || n > len(buf) {
			return refused
		}
		if _, e := io.ReadFull(r, buf[:n]); e != nil {
			return e
		}
		if _, e := u.WriteToUDPAddrPort(buf[:n], dst); e != nil {
			return e
		}
	}
}
