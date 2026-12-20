package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func accessWGKey(file string, create bool) (string, string, error) {
	data, e := os.ReadFile(file)
	if os.IsNotExist(e) && create {
		key, err := ecdh.X25519().GenerateKey(rand.Reader)
		if err != nil {
			return "", "", err
		}
		raw := key.Bytes()
		raw[0] &= 248
		raw[31] &= 127
		raw[31] |= 64
		data = []byte(base64.StdEncoding.EncodeToString(raw))
		e = os.WriteFile(file, data, 0600)
	}
	if e != nil {
		return "", "", e
	}
	raw, e := base64.StdEncoding.DecodeString(string(data))
	if e != nil {
		return "", "", errors.New("invalid WireGuard key")
	}
	key, e := ecdh.X25519().NewPrivateKey(raw)
	if e != nil {
		return "", "", e
	}
	return string(data), base64.StdEncoding.EncodeToString(key.PublicKey().Bytes()), nil
}
func wgAccessStart(j tcpJob, dev string) error {
	a := j.Server
	gw, _ := accessRange(a.Subnet)
	pool, _ := accessPrefix(a.Subnet)
	priv, _, e := accessWGKey("wg-server.key", true)
	if e != nil {
		return e
	}
	var cfg strings.Builder
	fmt.Fprintf(&cfg, "[Interface]\nPrivateKey = %s\nListenPort = %d\n", priv, a.Port)
	count := 0
	for _, c := range j.Clients {
		name := fmt.Sprintf("c%d", c.ID)
		if ovRead(name+".blocked") != "" {
			continue
		}
		_, pub, e := accessWGKey(name+".wg", true)
		if e != nil {
			return e
		}
		fmt.Fprintf(&cfg, "[Peer]\nPublicKey = %s\nAllowedIPs = %s/32\n", pub, c.IP)
		count++
	}
	if count == 0 {
		return errors.New("no unblocked clients")
	}
	for _, c := range j.Clients {
		if e = ovWrite(fmt.Sprintf("c%d.routes", c.ID), strings.Join(j.serviceRoutes(c), " ")); e != nil {
			return e
		}
	}
	if e = ovRun("", "ip", "link", "add", dev, "type", "wireguard"); e != nil {
		return e
	}
	ready, table := false, false
	defer func() {
		if !ready {
			if ovRun("", "ip", "link", "del", dev) == nil && table {
				ovRun("", "nft", "delete", "table", "inet", dev)
			}
		}
	}()
	if e = ovRun(j.lanRules(dev, gw), "nft", "-f", "-"); e != nil {
		return e
	}
	table = true
	if e = ovWrite("owns-table", dev); e != nil {
		return e
	}
	cmd := exec.Command("wg", "setconf", dev, "/dev/stdin")
	cmd.Stdin = strings.NewReader(cfg.String())
	if cmd.Run() != nil {
		return errors.New("WireGuard configuration failed")
	}
	if e = ovRun("", "ip", "address", "add", fmt.Sprintf("%s/%d", gw, pool.Bits()), "dev", dev); e != nil {
		return e
	}
	if e = ovRun("", "ip", "link", "set", dev, "mtu", "1380", "up"); e != nil {
		return e
	}
	ready = true
	return nil
}

func (j tcpJob) wgAccess(dev string) error {
	if ovRead("owns-table") != dev || ovRun("", "wg", "show", dev, "public-key") != nil {
		return errors.New("WireGuard listener not active")
	}
	switch j.Action {
	case "stop":
		if e := ovRun("", "ip", "link", "del", dev); e != nil {
			return e
		}
		if j.Token != "" {
			if err := j.finalMeter(dev); err != nil {
				return err
			}
		}
		if e := ovRun("", "nft", "delete", "table", "inet", dev); e != nil {
			return e
		}
		return os.Remove("owns-table")
	case "status":
		data, e := exec.Command("wg", "show", dev, "latest-handshakes").Output()
		if e != nil {
			return e
		}
		recent := map[string]bool{}
		for _, line := range strings.Split(string(data), "\n") {
			f := strings.Fields(line)
			if len(f) != 2 {
				continue
			}
			ts, _ := strconv.ParseInt(f[1], 10, 64)
			age := time.Now().Unix() - ts
			recent[f[0]] = ts > 0 && age >= 0 && age <= 180
		}
		for _, c := range j.Clients {
			name := fmt.Sprintf("c%d", c.ID)
			if ovRead(name+".blocked") != "" {
				fmt.Printf(" blocked%d", c.ID)
				continue
			}
			_, pub, e := accessWGKey(name+".wg", false)
			if e != nil {
				return e
			}
			if recent[pub] {
				fmt.Print(" " + name)
			}
		}
		return nil
	}
	name := fmt.Sprintf("c%d", j.Client)
	key, pub, e := accessWGKey(name+".wg", false)
	if e != nil {
		return e
	}
	if j.Action == "block" {
		if e = ovWrite(name+".blocked", "1"); e != nil {
			return e
		}
		return ovRun("", "wg", "set", dev, "peer", pub, "remove")
	}
	if ovRead(name+".blocked") != "" {
		return errors.New("client blocked")
	}
	var ip string
	for _, c := range j.Clients {
		if c.ID == j.Client {
			ip = c.IP
		}
	}
	if j.Action == "disconnect" {
		if e = ovRun("", "wg", "set", dev, "peer", pub, "remove"); e != nil {
			return e
		}
		return ovRun("", "wg", "set", dev, "peer", pub, "allowed-ips", ip+"/32")
	}
	if j.Action != "export" {
		return errors.New("unsupported WireGuard operation")
	}
	_, server, e := accessWGKey("wg-server.key", false)
	if e != nil {
		return e
	}
	gw, _ := accessRange(j.Server.Subnet)
	routes := []string{gw + "/32"}
	raw, e := os.ReadFile(name + ".routes")
	if e != nil {
		return e
	}
	for _, target := range strings.Fields(string(raw)) {
		host, e := netip.ParseAddr(target)
		if e != nil || !host.Is4() || !host.IsPrivate() {
			return errors.New("invalid LAN target")
		}
		if host.String() == j.Host {
			return errors.New("endpoint must differ from LAN target")
		}
		routes = append(routes, host.String()+"/32")
	}
	dns := ""
	for _, c := range j.Clients {
		if c.ID == j.Client && c.Exit != "" {
			routes = []string{"0.0.0.0/0"}
			dns = "DNS = 1.1.1.1\n"
		}
	}
	fmt.Printf(`[Interface]
PrivateKey = %s
Address = %s/32
%sMTU = 1380

[Peer]
PublicKey = %s
Endpoint = %s:%d
AllowedIPs = %s
PersistentKeepalive = 25
`, key, ip, dns, server, j.Host, j.Server.Port, strings.Join(routes, ", "))
	return nil
}

// Keep the tunnel name within Linux's 15-byte limit for wg-quick.
func wgAccessExport(dir string, data []byte) (string, error) {
	if e := os.MkdirAll(dir, 0700); e != nil {
		return "", e
	}
	bundle, e := os.MkdirTemp(dir, "wg-")
	if e != nil {
		return "", e
	}
	file := filepath.Join(bundle, "linka.conf")
	if e = os.WriteFile(file, data, 0600); e != nil {
		return "", e
	}
	qr := exec.Command("/usr/bin/qrencode", "-s", "8", "-o", "-")
	qr.Stdin = bytes.NewReader(data)
	png, e := qr.Output()
	if e != nil || os.WriteFile(filepath.Join(bundle, "linka.png"), png, 0600) != nil {
		return "", fmt.Errorf("saved %s but QR failed; check qrencode", file)
	}
	return file, nil
}
