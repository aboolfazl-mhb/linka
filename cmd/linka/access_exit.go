package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/sys/unix"
	"hash/crc32"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const directExit = "@direct"
const exitEngine = "/usr/local/lib/linka/sing-box"
const privateDestinations = "{ 0.0.0.0/8, 10.0.0.0/8, 100.64.0.0/10, 127.0.0.0/8, 169.254.0.0/16, 172.16.0.0/12, 192.0.0.0/24, 192.0.2.0/24, 192.168.0.0/16, 198.18.0.0/15, 198.51.100.0/24, 203.0.113.0/24, 224.0.0.0/3 }"

func (c reservation) viaProfile() bool { return c.Exit != "" && c.Exit != directExit }
func exitDev(dev string) string        { return "ex" + dev[2:] }
func exitTable(dev string) string {
	return strconv.Itoa(200000 + int(crc32.ChecksumIEEE([]byte(dev))%1000000))
}
func (j tcpJob) hasExitEngine() bool {
	for _, c := range j.Clients {
		if c.viaProfile() {
			return true
		}
	}
	return false
}

// Only public IPv4 arriving from this server's tunnel may use its exit table.
// A missing or stopped TUN must never turn a profile into direct access.
func (j tcpJob) internetRules(dev string) string {
	var b strings.Builder
	if j.hasExitEngine() {
		fmt.Fprintf(&b, "add chain inet %s select_exit { type filter hook prerouting priority -90; policy accept; }\n", dev)
	}
	for _, c := range j.Clients {
		if c.Exit == "" {
			continue
		}
		match := ""
		back := ""
		if c.viaProfile() {
			fmt.Fprintf(&b, "add rule inet %s select_exit iifname %q ip saddr %s ip daddr != %s meta mark set %s\n", dev, dev, c.IP, privateDestinations, exitTable(dev))
			match = fmt.Sprintf("oifname %q ", exitDev(dev))
			back = fmt.Sprintf("iifname %q ", exitDev(dev))
		} else {
			fmt.Fprintf(&b, "add rule inet %s lan_nat iifname %q ip saddr %s ip daddr != %s masquerade\n", dev, dev, c.IP, privateDestinations)
		}
		fmt.Fprintf(&b, "add rule inet %s transit iifname %q %sip saddr %s ip daddr != %s accept\n", dev, dev, match, c.IP, privateDestinations)
		fmt.Fprintf(&b, "add rule inet %s transit oifname %q %sip daddr %s ip saddr != %s ct state established,related accept\n", dev, dev, back, c.IP, privateDestinations)
	}
	return b.String()
}
func resolveChainExit(dir, id string) (obj, bool) {
	if !strings.HasPrefix(id, "chain-") || !validName.MatchString(id) {
		return nil, false
	}
	var chains []vpnChain
	_ = readJSON(filepath.Join(filepath.Dir(dir), "chains.json"), &chains)
	var matched *vpnChain
	for i := range chains {
		if chains[i].ProfileName == id {
			matched = &chains[i]
			break
		}
	}
	if matched != nil && matched.EndWithTor {
		socksPort, dnsPort := 9050, 9053
		var tc torConfig
		if readJSON(filepath.Join(filepath.Dir(dir), "tor.json"), &tc) == nil {
			if tc.SocksPort > 0 {
				socksPort = tc.SocksPort
			}
			if tc.DNSPort > 0 {
				dnsPort = tc.DNSPort
			}
		}
		return obj{"type": "__chain_tor__", "socks_port": socksPort, "dns_port": dnsPort}, true
	}
	raw, err := os.ReadFile(filepath.Join(dir, id+".json"))
	if err != nil {
		return nil, false
	}
	var doc struct {
		Outbounds []obj `json:"outbounds"`
	}
	if json.Unmarshal(raw, &doc) != nil || len(doc.Outbounds) < 2 {
		return nil, false
	}
	chainOuts := make([]obj, 0, len(doc.Outbounds))
	for _, ob := range doc.Outbounds {
		if ob["type"] == "direct" {
			continue
		}
		chainOuts = append(chainOuts, ob)
	}
	if len(chainOuts) < 2 {
		return nil, false
	}
	return obj{"type": "__chain_vpn__", "outbounds": chainOuts}, true
}
func (j *tcpJob) resolveExits(dir string) error {
	j.Out = map[string]obj{}
	var opts []exitChoice
	for i, c := range j.Clients {
		if !c.viaProfile() {
			continue
		}
		if strings.HasPrefix(c.Exit, "@") && opts == nil {
			opts = exitOptions(dir)
		}
		id, err := selectExit(c.Exit, opts)
		if err != nil {
			return err
		}
		j.Clients[i].Exit = id
		out := eligible(dir, id)
		if out == nil {
			if cout, ok := resolveChainExit(dir, id); ok {
				out = cout
			}
		}
		if out == nil || catalogFor(dir).Hidden[id] {
			return fmt.Errorf("exit %s missing or unsupported; select another with E", id)
		}
		j.Out[id] = out
	}
	return nil
}
func (j tcpJob) exitConfig(dev, addr string) ([]byte, error) {
	var rules, outs, dnsRules, dnsServers []obj
	tags := map[string]string{}
	isTorExit := map[string]bool{}
	for _, c := range j.Clients {
		if !c.viaProfile() {
			continue
		}
		tag := tags[c.Exit]
		if tag == "" {
			out := j.Out[c.Exit]
			if out == nil {
				return nil, errors.New("missing exit profile")
			}
			tag = fmt.Sprintf("profile%d", len(tags))
			tags[c.Exit] = tag
			switch out["type"] {
			case "__chain_tor__":
				sp, dp := 9050, 9053
				if v, ok := out["socks_port"].(float64); ok && v > 0 {
					sp = int(v)
				} else if v, ok := out["socks_port"].(int); ok && v > 0 {
					sp = v
				}
				if v, ok := out["dns_port"].(float64); ok && v > 0 {
					dp = int(v)
				} else if v, ok := out["dns_port"].(int); ok && v > 0 {
					dp = v
				}
				outs = append(outs, obj{"type": "socks", "tag": tag, "server": "127.0.0.1", "server_port": sp})
				dnsServers = append(dnsServers, obj{"type": "udp", "tag": "dns" + tag, "server": "127.0.0.1", "server_port": dp})
				isTorExit[c.Exit] = true
			case "__chain_vpn__":
				var hopList []obj
				switch raw := out["outbounds"].(type) {
				case []obj:
					hopList = raw
				case []any:
					for _, item := range raw {
						if m, ok := item.(map[string]any); ok {
							hopList = append(hopList, obj(m))
						}
					}
				}
				if len(hopList) < 2 {
					return nil, errors.New("invalid chain outbounds")
				}
				for _, ho := range hopList {
					cp := obj{}
					for k, v := range ho {
						cp[k] = v
					}
					if hoTag, _ := cp["tag"].(string); hoTag == "proxy" {
						cp["tag"] = tag
					} else {
						cp["tag"] = tag + "-" + hoTag
					}
					if det, _ := cp["detour"].(string); det != "" {
						cp["detour"] = tag + "-" + det
					}
					outs = append(outs, cp)
				}
				dnsServers = append(dnsServers, obj{"type": "https", "tag": "dns" + tag, "server": "1.1.1.1", "detour": tag})
			case "vless", "vmess", "shadowsocks", "trojan", "http", "socks":
				copyOut := obj{}
				for k, v := range out {
					copyOut[k] = v
				}
				copyOut["tag"] = tag
				outs = append(outs, copyOut)
				if c.Exit == "tor-exit" {
					dnsServers = append(dnsServers, obj{"type": "udp", "tag": "dns" + tag, "server": "127.0.0.1", "server_port": 9053})
					isTorExit[c.Exit] = true
				} else {
					dnsServers = append(dnsServers, obj{"type": "https", "tag": "dns" + tag, "server": "1.1.1.1", "detour": tag})
				}
			default:
				return nil, errors.New("unsupported exit")
			}
		}
		src := c.IP + "/32"
		dnsRules = append(dnsRules, obj{"source_ip_cidr": src, "action": "route", "server": "dns" + tag})
		rules = append(rules, obj{"source_ip_cidr": src, "port": 53, "action": "hijack-dns"})
		if isTorExit[c.Exit] {
			rules = append(rules, obj{"source_ip_cidr": src, "network": "udp", "action": "reject"})
		}
		rules = append(rules, obj{"source_ip_cidr": src, "action": "route", "outbound": tag})
	}
	rules = append(rules, obj{"action": "reject"})
	dnsServers = append(dnsServers, obj{"type": "local", "tag": "bootstrap"})
	return json.Marshal(obj{
		"log":       obj{"level": "error"},
		"inbounds":  []obj{{"type": "tun", "interface_name": exitDev(dev), "address": []string{addr}, "auto_route": false, "stack": "gvisor", "mtu": 1400, "dns_mode": "disabled"}},
		"outbounds": outs,
		"dns":       obj{"servers": dnsServers, "rules": dnsRules, "disable_cache": true},
		"route":     obj{"rules": rules, "default_domain_resolver": "bootstrap"},
	})
}
func exitAddress() (string, error) {
	addrs, e := net.InterfaceAddrs()
	if e != nil {
		return "", e
	}
	for i := 0; i < 512; i++ {
		ip := net.IPv4(198, 18, byte(i/4), byte(1+(i%4)*64))
		free := true
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.Contains(ip) {
				free = false
				break
			}
		}
		if free {
			return ip.String() + "/30", nil
		}
	}
	return "", errors.New("no free transit address")
}
func exitIPRule(dev, op string) []string {
	// Match only marked packets from this listener before system TUN priority 9000.
	priority := "8900"
	if op == "del" && ovRead("exit.rule") == dev {
		priority = "10900"
	}
	return []string{"-4", "rule", op, "pref", priority, "iif", dev, "fwmark", exitTable(dev), "lookup", exitTable(dev)}
}
func exitPID(pid int) string {
	fields := strings.Fields(ovRead(fmt.Sprintf("/proc/%d/stat", pid)))
	if len(fields) < 22 {
		return ""
	}
	return fmt.Sprintf("%d %s", pid, fields[21])
}
func stopExit(dev string) error {
	if err := removeProfileForward(dev); err != nil {
		return err
	}
	token := ovRead("exit.pid")
	if token == "" {
		return nil
	}
	var pid int
	if _, e := fmt.Sscan(token, &pid); e != nil || pid <= 1 {
		return errors.New("invalid exit state")
	}
	if marker := ovRead("exit.rule"); marker == dev || marker == dev+":8900" {
		if err := ovRun("", "ip", exitIPRule(dev, "del")...); err != nil {
			out, e := exec.Command("ip", "-4", "rule", "list", "table", exitTable(dev)).Output()
			if e != nil || len(bytes.TrimSpace(out)) > 0 {
				return err
			}
		}
		os.Remove("exit.rule")
	}
	fd, e := unix.PidfdOpen(pid, 0)
	if e == nil {
		defer unix.Close(fd)
		if exitPID(pid) == token {
			if err := unix.PidfdSendSignal(fd, unix.SIGTERM, nil, 0); err != nil && err != unix.ESRCH {
				return err
			}
			unix.Poll([]unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}, 1500)
			if exitPID(pid) == token {
				unix.PidfdSendSignal(fd, unix.SIGKILL, nil, 0)
			}
		}
	} else if e != unix.ESRCH {
		return e
	}
	return os.Remove("exit.pid")
}
func (j tcpJob) startExit(dev string) error {
	if !j.hasExitEngine() {
		return nil
	}
	if _, err := net.InterfaceByName(exitDev(dev)); err == nil {
		return errors.New("exit interface already in use")
	}
	if b, _ := exec.Command("ip", "-4", "route", "list", "table", exitTable(dev)).Output(); len(bytes.TrimSpace(b)) != 0 {
		return errors.New("exit table in use")
	}
	if b, _ := exec.Command("ip", "-4", "rule", "list", "table", exitTable(dev)).Output(); len(bytes.TrimSpace(b)) != 0 {
		return errors.New("exit rule already in use")
	}
	addr, e := exitAddress()
	if e != nil {
		return e
	}
	data, e := j.exitConfig(dev, addr)
	if e != nil {
		return e
	}
	if _, e = os.Stat(exitEngine); e != nil {
		return errors.New("install sing-box at " + exitEngine)
	}
	cmd := exec.Command("/usr/bin/setpriv", "--reuid=nobody", "--regid=nogroup", "--clear-groups", "--inh-caps=+net_admin", "--ambient-caps=+net_admin", "--no-new-privs", exitEngine, "run", "-c", "stdin")
	cmd.Dir = "/"
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin", "HOME=/nonexistent"}
	cmd.Stdin = bytes.NewReader(data)
	log, e := os.OpenFile("exit.log", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer log.Close()
	cmd.Stdout = log
	cmd.Stderr = log
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if e = cmd.Start(); e != nil {
		return e
	}
	ready := false
	defer func() {
		if !ready {
			cmd.Process.Kill()
			cmd.Wait()
			os.Remove("exit.pid")
		}
	}()
	for i := 0; i < 60; i++ {
		time.Sleep(100 * time.Millisecond)
		it, err := net.InterfaceByName(exitDev(dev))
		if err != nil || it.Flags&net.FlagUp == 0 {
			continue
		}
		marker := exitPID(cmd.Process.Pid)
		if marker == "" {
			break
		}
		if e = ovWrite("exit.pid", marker); e != nil {
			return e
		}
		if e = os.WriteFile("/proc/sys/net/ipv4/conf/"+exitDev(dev)+"/rp_filter", []byte("2"), 0600); e != nil {
			return e
		}
		if e = ovRun("", "ip", "-4", "route", "add", "table", exitTable(dev), "default", "dev", exitDev(dev)); e != nil {
			return e
		}
		if e = ovWrite("exit.rule", dev+":8900"); e != nil {
			return e
		}
		if e = ovRun("", "ip", exitIPRule(dev, "add")...); e != nil {
			os.Remove("exit.rule")
			return e
		}
		if e = addProfileForward(dev, j.Server.Subnet); e != nil {
			stopExit(dev)
			return e
		}
		ready = true
		cmd.Process.Release()
		return nil
	}
	return errors.New("exit engine failed; check private exit.log")
}
