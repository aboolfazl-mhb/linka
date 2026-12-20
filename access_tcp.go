package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type tcpJob struct {
	Services      []webService
	Out           map[string]obj
	Base          usageBook
	Token, Device string
	Action, Host  string
	Server        accessServer
	Clients       []reservation
	Client        int64
}

func tcpID(id int64) string { return fmt.Sprintf("lk%x_%x", os.Getuid(), id) }
func tcpLive(id int64) bool { _, e := net.InterfaceByName(tcpID(id)); return e == nil }
func ovRun(input, bin string, args ...string) error {
	cmd := exec.Command(bin, args...)
	cmd.Stdin = strings.NewReader(input)
	if out, e := cmd.CombinedOutput(); e != nil {
		return fmt.Errorf("%s: %w %.160s", bin, e, out)
	}
	return nil
}
func ovWrite(path, content string) error { return os.WriteFile(path, []byte(content), 0600) }
func ovRead(path string) string          { b, _ := os.ReadFile(path); return string(b) }
func ovCert(name, role string) error {
	if ovRun("", "openssl", "verify", "-CAfile", "ca.crt", name+".crt") == nil && ovRead(name+".key") != "" {
		return nil
	}
	if e := ovRun("", "openssl", "req", "-new", "-newkey", "ec", "-pkeyopt", "ec_paramgen_curve:P-256", "-nodes", "-subj", "/CN="+name, "-keyout", name+".key", "-out", "req"); e != nil {
		return e
	}
	if e := ovWrite("ext", "basicConstraints=critical,CA:FALSE\nkeyUsage=critical,digitalSignature\nextendedKeyUsage="+role+"Auth\n"); e != nil {
		return e
	}
	return ovRun("", "openssl", "x509", "-req", "-in", "req", "-CA", "ca.crt", "-CAkey", "ca.key", "-CAcreateserial", "-days", "365", "-extfile", "ext", "-out", name+".crt")
}
func ovMgmt(cmd string) (string, error) {
	c, e := net.DialTimeout("unix", "control", time.Second)
	if e != nil {
		return "", e
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, e = fmt.Fprintln(c, cmd); e != nil {
		return "", e
	}
	scan := bufio.NewScanner(c)
	var result []string
	for scan.Scan() {
		line := scan.Text()
		if strings.HasPrefix(line, "SUCCESS:") || line == "END" {
			return strings.Join(result, " "), nil
		}
		if strings.HasPrefix(line, "ERROR:") {
			return "", errors.New(line)
		}
		if fields := strings.Split(line, "\t"); len(fields) > 3 && fields[0] == "CLIENT_LIST" && net.ParseIP(fields[3]) != nil {
			result = append(result, fields[1])
		}
	}
	return "", errors.New("management unavailable")
}
func (a accessServer) openVPN() bool {
	return a.Protocol == "OpenVPN TCP" || a.Protocol == "OpenVPN UDP"
}
func (a accessServer) ovProto(server bool) string {
	if a.Protocol == "OpenVPN UDP" {
		return "udp4"
	}
	if server {
		return "tcp4-server"
	}
	return "tcp-client"
}
func (j tcpJob) validate() error {
	a := j.Server
	if a.ID < 1 || (!a.openVPN() && a.Protocol != "WireGuard") {
		return errors.New("select OpenVPN or WireGuard")
	}
	if e := accessConflict(a, nil); e != nil {
		return e
	}
	p, _ := accessPrefix(a.Subnet)
	if j.Action == "start" && (hasPolicies(j.Clients) || len(j.Services) > 0) {
		if j.Host != "" {
			return errors.New("per-client rules enabled; reload the plan")
		}
		for _, c := range j.Clients {
			if _, e := parseLAN(c.Policy, a.Subnet); e != nil {
				return e
			}
		}
	} else if (j.Action == "start" && j.Host != "") || j.Action == "export" {
		h, e := netip.ParseAddr(j.Host)
		if e != nil || !h.Is4() || !h.IsGlobalUnicast() || p.Contains(h) || j.Action == "start" && !h.IsPrivate() {
			return errors.New("invalid IPv4 address or conflict with VPN pool")
		}
	}
	found := false
	for _, c := range j.Clients {
		ip, e := netip.ParseAddr(c.IP)
		if c.ID < 1 || e != nil || !p.Contains(ip) || ip.Compare(p.Addr().Next()) <= 0 || !p.Contains(ip.Next()) {
			return errors.New("invalid client")
		}
		if c.ID == j.Client {
			found = true
		}
	}
	if (j.Action == "export" || j.Action == "block" || j.Action == "disconnect") && !found {
		return errors.New("select client")
	}
	return nil
}
func (j tcpJob) start(dev string) error {
	a := j.Server
	if len(j.Clients) == 0 {
		return errors.New("reserve a client first")
	}
	if strings.TrimSpace(ovRead("/proc/sys/net/ipv4/ip_forward")) != "1" {
		return errors.New("IPv4 forwarding disabled")
	}
	if len(j.Services) > 0 {
		if e := j.checkServices(); e != nil {
			return e
		}
		used, e := systemRanges(".", nil)
		if e != nil {
			return e
		}
		for _, s := range j.Services {
			if !freeVIP(s.VIP, used) {
				return fmt.Errorf("Service VIP %s conflicts with a local route", s.VIP)
			}
		}
	}
	if busy, e := portUsed(a.transport(), a.Port); e != nil || busy {
		return fmt.Errorf("%s port unavailable", a.Protocol)
	}
	seen := map[string]bool{}
	for _, c := range j.Clients {
		for _, host := range j.destinations(c) {
			if seen[host] {
				continue
			}
			seen[host] = true
			route, e := exec.Command("ip", "-4", "route", "get", host).Output()
			if e != nil || !bytes.HasPrefix(route, []byte(host+" dev ")) || bytes.Contains(route, []byte(" via ")) {
				return fmt.Errorf("%s is not a directly attached LAN host", host)
			}
		}
	}
	if a.Protocol == "WireGuard" {
		return wgAccessStart(j, dev)
	}
	if ovRead("ca.crt") == "" {
		if e := ovRun("", "openssl", "req", "-x509", "-newkey", "ec", "-pkeyopt", "ec_paramgen_curve:P-256", "-nodes", "-days", "3650", "-subj", "/CN=Linka-"+dev, "-addext", "basicConstraints=critical,CA:TRUE", "-keyout", "ca.key", "-out", "ca.crt"); e != nil {
			return e
		}
	}
	if e := ovCert("server", "server"); e != nil {
		return e
	}
	if ovRead("tls.key") == "" {
		if e := ovRun("", "openvpn", "--genkey", "secret", "tls.key"); e != nil {
			return e
		}
	}
	if e := os.RemoveAll("ccd"); e != nil {
		return e
	}
	if e := os.Mkdir("ccd", 0700); e != nil {
		return e
	}
	p, _ := accessPrefix(a.Subnet)
	mask := net.IP(net.CIDRMask(p.Bits(), 32)).String()
	gw, _ := accessRange(a.Subnet)
	for _, c := range j.Clients {
		name := fmt.Sprintf("c%d", c.ID)
		if ovRead(name+".blocked") != "" || c.restriction(time.Now()) != "" || c.effectiveReason(j.Base) != "" {
			continue
		}
		if e := ovWrite("ccd/"+name, "ifconfig-push "+c.IP+" "+mask+"\n"+j.pushes(c)); e != nil {
			return e
		}
	}
	cfg := fmt.Sprintf("proto "+a.ovProto(true)+`
port %d
dev %s
dev-type tun
disable-dco
topology subnet
server %s %s nopool
max-routes-per-client 1
ca ca.crt
cert server.crt
key server.key
dh none
tls-crypt tls.key
tls-version-min 1.2
data-ciphers AES-256-GCM:AES-128-GCM:CHACHA20-POLY1305
allow-compression no
verb 3
remote-cert-tls client
verify-client-cert require
client-config-dir /var/lib/linka-access/%[2]s/ccd
ccd-exclusive
keepalive 10 60
management control unix
status clients.status 2
status-version 3
log vpn.log
`, a.Port, dev, p.Addr(), mask)
	os.Remove("clients.status")
	if e := ovWrite("vpn.conf", cfg); e != nil {
		return e
	}
	if ovRead("owns-table") == dev && ovRun("", "nft", "list", "table", "inet", dev) == nil {
		if e := ovRun("", "nft", "delete", "table", "inet", dev); e != nil {
			return e
		}
	}
	if e := ovRun(j.lanRules(dev, gw), "nft", "-f", "-"); e != nil {
		return e
	}
	if e := ovWrite("owns-table", dev); e != nil {
		ovRun("", "nft", "delete", "table", "inet", dev)
		return e
	}
	if e := ovRun("", "openvpn", "--config", "vpn.conf", "--daemon"); e == nil {
		for i := 0; i < 60; i++ {
			time.Sleep(100 * time.Millisecond)
			if strings.Contains(ovRead("vpn.log"), "Initialization Sequence Completed") {
				if _, err := ovMgmt("status 3"); err == nil {
					return nil
				}
			}
		}
	}
	ovMgmt("signal SIGTERM")
	if _, e := net.InterfaceByName(dev); e != nil {
		ovRun("", "nft", "delete", "table", "inet", dev)
	}
	return errors.New("OpenVPN failed; check vpn.log")
}
func (j tcpJob) worker() error {
	if os.Geteuid() != 0 {
		return errors.New("requires sudo")
	}
	os.Setenv("PATH", "/usr/sbin:/usr/bin")
	os.Setenv("TZ", "UTC")
	syscall.Umask(0077)
	if e := j.validate(); e != nil {
		return e
	}
	uid := os.Getenv("SUDO_UID")
	if uid == "" {
		uid = "0"
	}
	var n int
	if _, e := fmt.Sscanf(uid, "%d", &n); e != nil {
		return e
	}
	dev := fmt.Sprintf("lk%x_%x", n, j.Server.ID)
	if len(dev) > 15 {
		return errors.New("invalid interface")
	}
	dir := "/var/lib/linka-access/" + dev
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	if e := os.Chdir(dir); e != nil {
		return e
	}
	lock, e := os.Open(".")
	if e != nil {
		return e
	}
	defer lock.Close()
	if e = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); e != nil {
		return e
	}
	j.Device = dev
	if j.Action == "usage" {
		u, err := loadUsage()
		if err != nil {
			return err
		}
		j.showUsage(u)
		return nil
	}
	if j.Action == "start" {
		for _, c := range j.Clients {
			if _, err := parseLimits(c.GroupLimits); err != nil {
				return err
			}
			if _, err := parseLimits(c.Limits); err != nil {
				return err
			}
		}
		j.Base, e = loadUsage()
		if e != nil {
			return e
		}
		j.Token = fmt.Sprint(time.Now().UnixNano())
	} else if ovRead("meter.token") != "" {
		var saved tcpJob
		if e = json.Unmarshal([]byte(ovRead("meter.job")), &saved); e != nil {
			return e
		}
		j.Services = saved.Services
		j.Base = saved.Base
		ids := map[int64]string{}
		for _, c := range saved.Clients {
			ids[c.ID] = c.Exit
		}
		for i, c := range j.Clients {
			if exit, ok := ids[c.ID]; ok {
				j.Clients[i].Exit = exit
			}
		}
		j.Token = saved.Token
		if j.Action == "status" || j.Action == "export" || j.Action == "disconnect" {
			u, err := j.snapshot(dev, true)
			if err != nil {
				return err
			}
			if j.Action == "status" {
				j.showUsage(u)
			} else {
				for _, c := range j.Clients {
					if c.ID == j.Client && (c.effectiveReason(u) != "" || c.restriction(time.Now()) != "") {
						return errors.New("device disabled, outside schedule or limit reached")
					}
				}
			}
		}
	}
	if j.Server.Protocol == "WireGuard" && j.Action != "start" {
		return j.wgAccess(dev)
	}
	name := fmt.Sprintf("c%d", j.Client)
	switch j.Action {
	case "start":
		if _, e := net.InterfaceByName(dev); e == nil {
			return errors.New("already active")
		}
		if err := stopExit(dev); err != nil {
			return err
		}
		if e = j.start(dev); e != nil {
			return e
		}
		if err := j.startExit(dev); err != nil {
			e = err
		} else if err := j.startWeb(dev); err != nil {
			e = err
		} else if _, err := j.snapshot(dev, true); err != nil {
			e = err
		} else {
			j.Out = nil
			e = j.startMeter()
		}
		if e == nil {
			return nil
		}
		stopExit(dev)
		if j.Server.Protocol == "WireGuard" {
			ovRun("", "ip", "link", "del", dev)
		} else {
			ovMgmt("signal SIGTERM")
			time.Sleep(time.Second)
		}
		if _, err := net.InterfaceByName(dev); err != nil {
			ovRun("", "nft", "delete", "table", "inet", dev)
		}
		return fmt.Errorf("startup failed: %w", e)
	case "stop":
		if _, e := net.InterfaceByName(dev); e == nil {
			if _, e = ovMgmt("signal SIGTERM"); e != nil {
				return e
			}
			for i := 0; i < 50; i++ {
				time.Sleep(100 * time.Millisecond)
				if _, e = net.InterfaceByName(dev); e != nil {
					break
				}
			}
			if e == nil {
				return errors.New("still running")
			}
		}
		if j.Token != "" {
			if err := j.finalMeter(dev); err != nil {
				return err
			}
		}
		if ovRead("owns-table") != dev {
			return errors.New("missing table marker")
		}
		if e := ovRun("", "nft", "delete", "table", "inet", dev); e != nil {
			return e
		}
		return os.Remove("owns-table")
	case "status":
		result, e := ovMgmt("status 3")
		fmt.Print(result)
		for _, c := range j.Clients {
			if ovRead(fmt.Sprintf("c%d.blocked", c.ID)) != "" {
				fmt.Printf(" blocked%d", c.ID)
			}
		}
		return e
	case "disconnect":
		_, e := ovMgmt("kill " + name)
		return e
	case "block":
		if e := ovWrite(name+".blocked", "1"); e != nil {
			return e
		}
		if e := os.Remove("ccd/" + name); e != nil && !os.IsNotExist(e) {
			return e
		}
		if _, e := net.InterfaceByName(dev); e == nil {
			if _, e := ovMgmt("kill " + name); e != nil && !strings.Contains(e.Error(), "not found") {
				return e
			}
		}
		return nil
	case "export":
		if ovRead(name+".blocked") != "" || ovRead("ccd/"+name) == "" {
			return errors.New("blocked or absent from active server")
		}
		if _, e := ovMgmt("status 3"); e != nil {
			return e
		}
		if e := ovCert(name, "client"); e != nil {
			return e
		}
		fmt.Printf("client\ndev tun\nproto %s\nremote %s %d\nnobind\nremote-cert-tls server\nverify-x509-name server name\ntls-version-min 1.2\n", j.Server.ovProto(false), j.Host, j.Server.Port)
		for _, v := range [][2]string{{"ca", "ca.crt"}, {"cert", name + ".crt"}, {"key", name + ".key"}, {"tls-crypt", "tls.key"}} {
			fmt.Printf("<%s>\n%s\n</%s>\n", v[0], ovRead(v[1]), v[0])
		}
		return nil
	}
	return errors.New("unknown operation")
}
func (j tcpJob) invoke() (string, error) {
	exe, e := os.Executable()
	if e != nil {
		return "", e
	}
	data, e := json.Marshal(j)
	if e != nil {
		return "", e
	}
	cmd := exec.Command("/usr/bin/sudo", "-n", exe, "access-worker")
	cmd.Stdin = bytes.NewReader(data)
	out, e := cmd.Output()
	if err, ok := e.(*exec.ExitError); ok {
		return "", errors.New(strings.TrimSpace(string(err.Stderr)))
	}
	if e != nil {
		return "", e
	}
	if j.Action != "export" {
		return string(out), nil
	}
	home, e := os.UserHomeDir()
	if e != nil {
		return "", e
	}
	dir := filepath.Join(home, ".config", "linka", "exports")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return "", e
	}
	if j.Server.Protocol == "WireGuard" {
		return wgAccessExport(dir, out)
	}
	f, e := os.CreateTemp(dir, fmt.Sprintf("server%d-client%d-*.ovpn", j.Server.ID, j.Client))
	if e != nil {
		return "", e
	}
	_, e = f.Write(out)
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(f.Name())
		return "", e
	}
	return f.Name(), nil
}
