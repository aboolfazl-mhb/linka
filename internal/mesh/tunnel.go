package mesh

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const tunnelHelp = "linka mesh tunnel key DEVICE | peer DEVICE PUBLIC_KEY IP:PORT|- | forget DEVICE | run LOCAL_DEVICE UDP_PORT | status LOCAL_DEVICE"

type state struct {
	Report            bool
	ID, IP, CIDR, Key string
	Port              int
	Peers             []peer
}
type peer struct{ IP, Key, Endpoint, Policy string }

func iface(id string) string { return "lk" + strings.ToLower(id[4:16]) }
func validID(id string) bool {
	if len(id) != 20 || !strings.HasPrefix(id, "DEV-") {
		return false
	}
	_, e := strconv.ParseUint(id[4:], 16, 64)
	return e == nil
}
func decode(k string) ([]byte, error) {
	b, e := base64.StdEncoding.Strict().DecodeString(k)
	if e != nil || len(b) != 32 || base64.StdEncoding.EncodeToString(b) != k || k == "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=" {
		return nil, errors.New("invalid WireGuard key")
	}
	return b, nil
}
func endpoint(a string, p netip.Prefix) bool {
	if a == "-" {
		return true
	}
	v, e := netip.ParseAddrPort(a)
	return e == nil && v.Port() > 0 && v.Addr().Is4() && v.Addr().IsGlobalUnicast() && !p.Contains(v.Addr())
}
func (s *Store) tunnel(a []string) error {
	bad := errors.New(tunnelHelp)
	if len(a) < 2 || !validID(a[1]) {
		return bad
	}
	id := a[1]
	var cidr string
	if e := s.db.QueryRow("SELECT n.cidr FROM devices d JOIN networks n ON d.network=n.id WHERE d.id=?", id).Scan(&cidr); e != nil {
		return e
	}
	p, e := netip.ParsePrefix(cidr)
	if e != nil {
		return e
	}
	switch a[0] {
	case "status":
		return commandWG("show", iface(id))
	case "key":
		k, e := ecdh.X25519().GenerateKey(rand.Reader)
		if e != nil {
			return e
		}
		enc := base64.StdEncoding.EncodeToString
		_, e = s.db.Exec("INSERT INTO identities(device,secret,pub) VALUES(?,?,?) ON CONFLICT(device) DO NOTHING", id, enc(k.Bytes()), enc(k.PublicKey().Bytes()))
		if e != nil {
			return e
		}
		var pub string
		if e = s.db.QueryRow("SELECT pub FROM identities WHERE device=? AND secret IS NOT NULL", id).Scan(&pub); e != nil {
			return errors.New("already registered as remote peer")
		}
		fmt.Println(pub)
		return nil
	case "forget":
		r, e := s.db.Exec("DELETE FROM identities WHERE device=? AND secret IS NULL", id)
		if e != nil {
			return e
		}
		if n, _ := r.RowsAffected(); n == 0 {
			return errors.New("remote peer not found")
		}
		return nil
	case "peer":
		if len(a) != 4 || !endpoint(a[3], p) {
			return bad
		}
		if _, e = decode(a[2]); e != nil {
			return e
		}
		r, e := s.db.Exec("INSERT INTO identities(device,pub,endpoint) VALUES(?,?,?) ON CONFLICT(device) DO UPDATE SET pub=excluded.pub,endpoint=excluded.endpoint WHERE secret IS NULL", id, a[2], a[3])
		if e != nil {
			return e
		}
		if n, _ := r.RowsAffected(); n == 0 {
			return errors.New("local identity protected")
		}
		return nil
	case "run":
		if len(a) != 3 {
			return bad
		}
		port, e := strconv.Atoi(a[2])
		if e != nil || port < 1024 || port > 65535 {
			return bad
		}
		if e = checkRoutes(p); e != nil {
			return e
		}
		return s.watch(id, port)
	}
	return bad
}
func commandWG(a ...string) error {
	path := "/usr/bin/wg"
	if os.Geteuid() != 0 {
		a = append([]string{"--", path}, a...)
		path = "/usr/bin/sudo"
	}
	c := exec.Command(path, a...)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}
func (s *Store) snapshot(id string, port int) (state, error) {
	v := state{ID: id, Port: port}
	rows, e := s.db.Query(`SELECT d.ip,n.cidr,i.secret,r.ip,j.pub,j.endpoint,b.policy
 FROM devices d JOIN networks n ON d.network=n.id JOIN members m ON m.id=d.member JOIN identities i ON i.device=d.id
 LEFT JOIN (devices r JOIN members b ON b.id=r.member JOIN identities j ON j.device=r.id) ON r.network=d.network AND r.enabled=1 AND b.enabled=1 AND j.secret IS NULL
 WHERE d.id=? AND d.enabled=1 AND m.enabled=1 AND i.secret IS NOT NULL ORDER BY r.ip`, id)
	if e != nil {
		return v, e
	}
	defer rows.Close()
	for rows.Next() {
		var ip, key, ep, policy *string
		if e = rows.Scan(&v.IP, &v.CIDR, &v.Key, &ip, &key, &ep, &policy); e != nil {
			return v, e
		}
		if ip != nil {
			v.Peers = append(v.Peers, peer{*ip, *key, *ep, *policy})
		}
	}
	if e = rows.Err(); e != nil {
		return v, e
	}
	if v.Key == "" {
		return v, errors.New("local device disabled, deleted or missing key")
	}
	return v, nil
}
func (s *Store) watch(id string, port int) error {
	return s.watchBridge(id, port, bridge{})
}
func (s *Store) watchBridge(id string, port int, relay bridge) error {
	v, e := s.snapshot(id, port)
	if e != nil {
		return e
	}
	path, e := os.Executable()
	if e != nil {
		return e
	}
	args := []string{"mesh-worker"}
	if os.Geteuid() != 0 {
		args = []string{"--", path, "mesh-worker"}
		path = "/usr/bin/sudo"
		if os.Getenv("LINKA_PANEL") == "1" {
			args = append([]string{"-n"}, args...)
		}
	}
	c := exec.Command(path, args...)
	c.Stderr = os.Stderr
	rec, e := s.recorder(id, relay.pub != "")
	if e != nil {
		return e
	}
	c.Stdout = rec
	w, e := c.StdinPipe()
	if e != nil {
		return e
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if e = c.Start(); e != nil {
		return e
	}
	defer rec.finish()
	enc := json.NewEncoder(w)
	for {
		if relay.pub != "" {
			for i, r := range v.Peers {
				if r.Key == relay.pub {
					v.Peers[i].Endpoint = relay.ep
				}
			}
		}
		v.Report = true
		if e = enc.Encode(v); e != nil {
			break
		}
		select {
		case <-ctx.Done():
			w.Close()
			return c.Wait()
		case <-relay.done:
			w.Close()
			c.Wait()
			return errors.New("relay disconnected")
		case <-time.After(time.Second):
		}
		v, e = s.snapshot(id, port)
		if e != nil {
			break
		}
	}
	w.Close()
	c.Wait()
	return e
}
func apply(input, path string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, path, args...)
	c.Stdin = strings.NewReader(input)
	c.Env = []string{"PATH=/usr/sbin:/usr/bin"}
	if c.Run() != nil {
		return fmt.Errorf("%s %s failed", path, args[0])
	}
	return nil
}
func Worker() (err error) {
	if os.Geteuid() != 0 {
		return errors.New("network privileges required")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	ch := make(chan state)
	go func() {
		defer close(ch)
		dec := json.NewDecoder(os.Stdin)
		for {
			var v state
			if dec.Decode(&v) != nil {
				return
			}
			select {
			case ch <- v:
			case <-ctx.Done():
				return
			}
		}
	}()
	var name, last, addr, previous string
	var nextStats time.Time
	learned := map[string]string{}
	ip := func(a ...string) error { return apply("", "/usr/sbin/ip", a...) }
	for {
		var v state
		var ok bool
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(8 * time.Second):
			return errors.New("control timeout")
		case v, ok = <-ch:
			if !ok {
				return nil
			}
		}
		bad := errors.New("invalid tunnel state")
		p, e := netip.ParsePrefix(v.CIDR)
		if e != nil || !p.Addr().Is4() || !privateSubnet(p) || p != p.Masked() || !validID(v.ID) || v.Port < 1024 || v.Port > 65535 {
			return bad
		}
		local, e := netip.ParseAddr(v.IP)
		if e != nil || !p.Contains(local) {
			return bad
		}
		if _, e = decode(v.Key); e != nil {
			return e
		}
		address := fmt.Sprintf("%s/%d", local, p.Bits())
		var b strings.Builder
		fmt.Fprintf(&b, "[Interface]\nPrivateKey = %s\nListenPort = %d\n", v.Key, v.Port)
		for _, r := range v.Peers {
			a, e := netip.ParseAddr(r.IP)
			if e != nil || !p.Contains(a) || a == local || (!endpoint(r.Endpoint, p) && !loopRelay(r.Endpoint)) {
				return bad
			}
			if _, e = decode(r.Key); e != nil {
				return e
			}
			fmt.Fprintf(&b, "[Peer]\nPublicKey = %s\nAllowedIPs = %s/32\n", r.Key, a)
			if ep := learned[r.Key]; r.Endpoint == "-" && endpoint(ep, p) {
				r.Endpoint = ep
			}
			if loopRelay(r.Endpoint) {
				fmt.Fprintf(&b, "Endpoint = %s\n", r.Endpoint)
			} else if r.Endpoint != "-" {
				fmt.Fprintf(&b, "Endpoint = %s\nPersistentKeepalive = 25\n", r.Endpoint)
			}
		}
		if name == "" {
			name = iface(v.ID)
			addr = address
			if e = checkRoutes(p); e != nil {
				return e
			}
			if exec.Command("/usr/sbin/nft", "list", "table", "ip", name).Run() == nil {
				return errors.New("filter table already exists")
			}
			if e = ip("link", "add", name, "type", "wireguard"); e != nil {
				return e
			}
			defer func() {
				if e := ip("link", "delete", name); err == nil {
					err = e
				}
			}()
			if e = ip("address", "add", address, "dev", name); e != nil {
				return e
			}
		} else if name != iface(v.ID) || addr != address {
			return bad
		}
		acl, e := filter(name, v)
		if e != nil {
			return e
		}
		if acl != previous {
			batch := acl
			if previous != "" {
				batch = "delete table ip " + name + "\n" + acl
			}
			if e = apply(batch, "/usr/sbin/nft", "-f", "-"); e != nil {
				return e
			}
			if previous == "" {
				defer func() {
					if errDown := ip("link", "set", name, "down"); errDown != nil {
						err = errDown
						return
					}
					if e := apply("", "/usr/sbin/nft", "delete", "table", "ip", name); err == nil {
						err = e
					}
				}()
			}
			previous = acl
		}
		if last != "" {
			emitMeter(name)
		}
		if v.Report && last != "" && time.Now().After(nextStats) {
			emitPeers(name)
			nextStats = time.Now().Add(2 * time.Second)
		}
		if b.String() == last {
			continue
		}
		if last != "" {
			out, err := exec.Command("/usr/bin/wg", "show", name, "endpoints").Output()
			if err != nil {
				return err
			}
			for _, line := range strings.Split(string(out), "\n") {
				f := strings.Fields(line)
				if len(f) == 2 && endpoint(f[1], p) && !strings.Contains(b.String(), f[0]) {
					learned[f[0]] = f[1]
				}
			}
		}
		if e = apply(b.String(), "/usr/bin/wg", "syncconf", name, "/dev/stdin"); e != nil {
			return e
		}
		if last == "" {
			if e = ip("link", "set", name, "mtu", "1380", "up"); e != nil {
				return e
			}
		}
		if last == "" {
			emitMeter(name)
			defer emitMeter(name)
		}
		if v.Report {
			emitPeers(name)
		}
		last = b.String()
		fmt.Printf("%s %s · UDP %d · %d peers\n", name, addr, v.Port, len(v.Peers))
	}
}

func loopRelay(ep string) bool {
	a, e := netip.ParseAddrPort(ep)
	return e == nil && a.Port() >= 1024 && a.Addr() == netip.MustParseAddr("127.0.0.1")
}

func emitPeers(name string) {
	out, e := exec.Command("/usr/bin/wg", "show", name, "latest-handshakes").Output()
	if e == nil {
		fmt.Println("HS " + strings.Join(strings.Fields(string(out)), " "))
	}
}
