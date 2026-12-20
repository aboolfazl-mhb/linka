package mesh

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"
)

const inviteHelp = "linka mesh invite LOCAL_DEVICE GUEST_DEVICE LOCAL_IPV4:PORT | join [UDP_PORT] (paste one-time invitation on stdin)"

type offer struct{ Network, Name, CIDR, Host, Guest, HostIP, GuestIP, Public, Policy string }

var refused = errors.New("invalid or expired invitation")

func randomText(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
func (s *Store) offer(host, guest string) (offer, error) {
	var o offer
	e := s.db.QueryRow(`SELECT n.id,n.name,n.cidr,h.id,g.id,h.ip,g.ip,i.pub,b.policy FROM devices h JOIN networks n ON n.id=h.network JOIN members a ON a.id=h.member JOIN identities i ON i.device=h.id JOIN devices g ON g.network=h.network JOIN members b ON b.id=g.member WHERE h.id=? AND g.id=? AND i.secret IS NOT NULL AND h.enabled AND g.enabled AND a.enabled AND b.enabled AND NOT EXISTS(SELECT 1 FROM identities WHERE device=g.id)`, host, guest).Scan(&o.Network, &o.Name, &o.CIDR, &o.Host, &o.Guest, &o.HostIP, &o.GuestIP, &o.Public, &o.Policy)
	if e == sql.ErrNoRows {
		e = errors.New("need enabled local identity and unpaired guest on the same network")
	}
	return o, e
}
func (s *Store) pair(a []string) error {
	if a[0] == "join" && len(a) <= 2 {
		port := 51828
		if len(a) == 2 {
			n, e := strconv.Atoi(a[1])
			if e != nil || n < 1024 || n > 65535 {
				return errors.New(inviteHelp)
			}
			port = n
		}
		return s.join(port)
	}
	if a[0] != "invite" || len(a) != 4 {
		return errors.New(inviteHelp)
	}
	o, e := s.offer(a[1], a[2])
	if e != nil {
		return e
	}
	addr, e := netip.ParseAddrPort(a[3])
	if e != nil || addr.Port() < 1024 || !endpoint(a[3], netip.MustParsePrefix(o.CIDR)) {
		return errors.New(inviteHelp)
	}
	deadline := time.Now().Add(5 * time.Minute)
	cert, e := temporaryCert(addr, deadline)
	if e != nil {
		return e
	}
	der := cert.Certificate[0]
	ln, e := net.ListenTCP("tcp4", net.TCPAddrFromAddrPort(addr))
	if e != nil {
		return e
	}
	defer ln.Close()
	if e = ln.SetDeadline(deadline); e != nil {
		return e
	}
	token := randomText(32)
	fmt.Printf("Access: %s · single use · expires in 5 minutes\nlinka://join/%s/%x/%s\n", o.Policy, addr, sha256.Sum256(der), token)
	cfg := &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}}
	for {
		raw, e := ln.Accept()
		if e != nil {
			return e
		}
		c := tls.Server(raw, cfg)
		c.SetDeadline(time.Now().Add(12 * time.Second))
		var req [2]string
		if json.NewDecoder(io.LimitReader(c, 2048)).Decode(&req) != nil || subtle.ConstantTimeCompare([]byte(req[0]), []byte(token)) != 1 || time.Now().After(deadline) {
			c.Close()
			continue
		}
		defer c.Close()
		if _, e = decode(req[1]); e != nil {
			return e
		}
		if e = json.NewEncoder(c).Encode(o); e != nil {
			return e
		}
		var ok bool
		if json.NewDecoder(io.LimitReader(c, 64)).Decode(&ok) != nil || !ok || time.Now().After(deadline) {
			return refused
		}
		now, e := s.offer(a[1], a[2])
		if e != nil || now != o {
			return refused
		}
		_, e = s.db.Exec("INSERT INTO identities(device,pub) VALUES(?,?)", o.Guest, req[1])
		if e != nil {
			return e
		}
		fmt.Println("Paired", o.Guest)
		return json.NewEncoder(c).Encode(true)
	}
}
func (s *Store) join(port int) error {
	fmt.Fprintln(os.Stderr, "Paste trusted linka:// invitation:")
	var link string
	if _, e := fmt.Fscan(io.LimitReader(os.Stdin, 512), &link); e != nil {
		return refused
	}
	v := strings.Split(strings.TrimPrefix(link, "linka://join/"), "/")
	if !strings.HasPrefix(link, "linka://join/") || len(v) != 3 || len(v[1]) != 64 || len(v[2]) != 43 {
		return refused
	}
	addr, e := netip.ParseAddrPort(v[0])
	if e != nil || !addr.Addr().Is4() || addr.Port() < 1024 {
		return refused
	}
	cfg := pinned(addr, v[1])
	c, e := tls.DialWithDialer(&net.Dialer{Timeout: 6 * time.Second}, "tcp4", v[0], cfg)
	if e != nil {
		return e
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(12 * time.Second))
	k, e := ecdh.X25519().GenerateKey(rand.Reader)
	if e != nil {
		return e
	}
	enc := base64.StdEncoding.EncodeToString
	if e = json.NewEncoder(c).Encode([2]string{v[2], enc(k.PublicKey().Bytes())}); e != nil {
		return e
	}
	var o offer
	if json.NewDecoder(io.LimitReader(c, 4096)).Decode(&o) != nil {
		return refused
	}
	p, e := netip.ParsePrefix(o.CIDR)
	if e != nil || !p.Addr().Is4() || p != p.Masked() || !privateSubnet(p) || p.Bits() > 30 || !endpoint(v[0], p) || !validID(o.Host) || !validID(o.Guest) || !validText(o.Name, 64) || o.Name == "" || o.HostIP == o.GuestIP || !strings.HasPrefix(o.Network, "LNK-") || len(o.Network) != 20 {
		return refused
	}
	if _, e = strconv.ParseUint(o.Network[4:], 16, 64); e != nil {
		return refused
	}
	for _, ip := range []string{o.HostIP, o.GuestIP} {
		a, e := netip.ParseAddr(ip)
		if e != nil || !p.Contains(a) || !p.Contains(a.Next()) || a == p.Addr() {
			return refused
		}
	}
	if _, e = decode(o.Public); e != nil {
		return e
	}
	if e = checkRoutes(p); e != nil {
		return e
	}
	tx, e := s.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	existing, e := list(tx)
	if e != nil {
		return e
	}
	for _, n := range existing {
		q, e := netip.ParsePrefix(n.CIDR)
		if e != nil || p.Overlaps(q) || strings.EqualFold(n.Name, o.Name) {
			return errors.New("network already present or overlapping")
		}
	}
	_, e = tx.Exec("INSERT INTO networks(id,name,cidr,description) VALUES(?,?,?,'Joined via invitation')", o.Network, o.Name, o.CIDR)
	if e != nil {
		return e
	}
	for _, row := range [][3]string{{o.Host, "Host", o.HostIP}, {o.Guest, "Local", o.GuestIP}} {
		id := "MEM-" + row[0][4:]
		_, e = tx.Exec("INSERT INTO members(id,network,name,policy) VALUES(?,?,?,'none')", id, o.Network, row[1])
		if e != nil {
			return e
		}
		_, e = tx.Exec("INSERT INTO devices(id,network,member,name,ip) VALUES(?,?,?,?,?)", row[0], o.Network, id, row[1], row[2])
		if e != nil {
			return e
		}
	}
	_, e = tx.Exec("INSERT INTO identities(device,pub,secret,endpoint) VALUES(?,?,NULL,?),(?,?,?,'-')", o.Host, o.Public, v[0], o.Guest, enc(k.PublicKey().Bytes()), enc(k.Bytes()))
	if e != nil {
		return e
	}
	if e = json.NewEncoder(c).Encode(true); e != nil {
		return e
	}
	var ok bool
	if json.NewDecoder(io.LimitReader(c, 64)).Decode(&ok) != nil || !ok {
		return refused
	}
	if e = tx.Commit(); e != nil {
		return e
	}
	if os.Getenv("LINKA_ENROLL") == "1" {
		time.Sleep(1200 * time.Millisecond)
		fmt.Println(o.Network, "MEM-"+o.Guest[4:], o.Guest, o.GuestIP)
		return nil
	}
	fmt.Printf("Joined %s · %s · %s · host %s\n", o.Name, o.Guest, o.GuestIP, o.HostIP)
	// Allow the host watcher to install the new peer before the first handshake.
	time.Sleep(1200 * time.Millisecond)
	return s.watch(o.Guest, port)
}

func temporaryCert(addr netip.AddrPort, deadline time.Time) (tls.Certificate, error) {
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		return tls.Certificate{}, e
	}

	t := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Minute), NotAfter: deadline, IPAddresses: []net.IP{addr.Addr().AsSlice()}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, e := x509.CreateCertificate(rand.Reader, t, t, pub, key)
	if e != nil {
		return tls.Certificate{}, e
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}
func pinned(addr netip.AddrPort, pin string) *tls.Config { // The invitation pins the exact ephemeral certificate before any token is sent.
	return &tls.Config{MinVersion: tls.VersionTLS13, InsecureSkipVerify: true, VerifyConnection: func(cs tls.ConnectionState) error {
		if len(cs.PeerCertificates) != 1 {
			return refused
		}
		cert := cs.PeerCertificates[0]
		if fmt.Sprintf("%x", sha256.Sum256(cert.Raw)) != pin || cert.VerifyHostname(addr.Addr().String()) != nil || time.Now().After(cert.NotAfter) {
			return refused
		}
		return nil
	}}
}
