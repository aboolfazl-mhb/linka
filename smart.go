package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

type check struct {
	At        time.Time
	MS, Score int
}
type history map[string][]check

func (h history) last(id string) check {
	a := h[id]
	if len(a) == 0 {
		return check{}
	}
	return a[len(a)-1]
}
func (h history) rate(id string) int {
	a := h[id]
	n := 0
	for _, v := range a {
		if v.MS > 0 {
			n++
		}
	}
	return 100 * n / max(1, len(a))
}
func (h history) add(id string, ms int) check {
	a := append(h[id], check{At: time.Now(), MS: ms})
	h[id] = a[max(0, len(a)-20):]
	v := &a[len(a)-1]
	if ms > 0 {
		v.Score = h.rate(id)*6/10 + 40000/(1000+ms)
	}
	return *v
}
func histPath(dir string) string { return filepath.Join(filepath.Dir(dir), "health.json") }
func loadHist(dir string) history {

	var h history
	if readJSON(histPath(dir), &h) != nil || h == nil {
		return history{}
	}
	return h
}
func record(dir, id string, ms int) check {
	f, e := os.OpenFile(histPath(dir)+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return history{}.add(id, ms)
	}
	defer f.Close()
	syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
	h := loadHist(dir)
	v := h.add(id, ms)
	if ms == 0 || ms > 2500 {
		notify(dir, "Quality drop · "+id)
	}
	if e := writeJSON(histPath(dir), h); e != nil {
		fmt.Fprintln(os.Stderr, e)
	}
	return v
}
func eligible(dir, id string) obj {
	if !validName.MatchString(id) {
		return nil
	}
	b, _ := os.ReadFile(filepath.Join(dir, id+".json"))
	var c struct{ Inbounds, Outbounds []obj }
	if json.Unmarshal(b, &c) != nil || len(c.Inbounds) != 1 || len(c.Outbounds) != 1 {
		return nil
	}
	i, o := c.Inbounds[0], c.Outbounds[0]
	if i["type"] != "mixed" || i["listen"] != "127.0.0.1" || i["listen_port"] != float64(17890) || o["tag"] != "proxy" {
		return nil
	}
	switch o["type"] {
	case "vless", "vmess", "trojan", "shadowsocks", "http", "socks":
		return o
	}
	return nil
}
func request(addr string) int {
	u := &url.URL{Scheme: "http", Host: addr}
	tr := &http.Transport{Proxy: http.ProxyURL(u), DisableKeepAlives: true}
	defer tr.CloseIdleConnections()
	client := http.Client{Transport: tr, Timeout: 6 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	start := time.Now()
	res, e := client.Get("https://www.gstatic.com/generate_204")
	if e != nil {
		return 0
	}
	res.Body.Close()
	if res.StatusCode != 204 {
		return 0
	}
	return max(1, int(time.Since(start).Milliseconds()))
}
func trial(o obj) int { return withProxy(o, request) }
func withProxy(o obj, callback func(string) int) int {
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return 0
	}
	addr := ln.Addr().String()
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	b, _ := json.Marshal(obj{"route": portableRoute(), "inbounds": []obj{{"type": "mixed", "listen": "127.0.0.1", "listen_port": port}}, "outbounds": []obj{o}})
	f, e := os.CreateTemp("", "linka-*.json")
	if e != nil {
		return 0
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	f.Close()
	if e != nil {
		return 0
	}
	cmd := exec.Command("sing-box", "run", "-c", f.Name())
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	if cmd.Start() != nil {
		return 0
	}
	defer func() { cmd.Process.Kill(); cmd.Wait() }()
	for j := 0; j < 60; j++ {
		time.Sleep(25 * time.Millisecond)
		c, e := net.DialTimeout("tcp", addr, 80*time.Millisecond)
		if e == nil {
			c.Close()
			return callback(addr)
		}
	}
	return 0
}
func best(dir, only, skip string) (string, check) {
	files, _ := os.ReadDir(dir)
	hidden := catalogFor(dir).Hidden
	jobs := make(chan string, len(files))
	for _, f := range files {
		id := strings.TrimSuffix(f.Name(), ".json")
		if !hidden[id] && id != f.Name() && id != skip && (only == "" || only == id) {
			jobs <- id
		}
	}
	close(jobs)
	var winner string
	var high check
	var mu sync.Mutex
	var wg sync.WaitGroup
	for j := 0; j < 4; j++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				o := eligible(dir, id)
				if o == nil {
					continue
				}
				v := record(dir, id, trial(o))
				mu.Lock()
				if v.MS > 0 && (v.Score > high.Score || v.Score == high.Score && v.MS < high.MS) {
					winner, high = id, v
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return winner, high
}

const monitor = "linka-smart.service"

func stopSmart() { exec.Command("systemctl", "--user", "stop", monitor).Run() }
func watching() bool {
	return exec.Command("systemctl", "--user", "is-active", "--quiet", monitor).Run() == nil
}
func startSmart() error {
	path, e := os.Executable()
	if e != nil {
		return e
	}
	stopSmart()
	return command("systemd-run", "--user", "--quiet", "--collect", "--unit="+monitor, "--property=Restart=on-failure", "--property=RestartSec=10", path, "watch")
}
func watch(dir string) error {
	id := ""
	fails := 0
	for {
		if id == "" {
			winner, _ := best(dir, "", "")
			if winner == "" {
				fmt.Println("No verified server; retry in 60s")
				time.Sleep(time.Minute)
				continue
			}
			if e := run([]string{"auto-connect", winner}); e != nil {
				return e
			}
			id = winner
			fails = 0
			time.Sleep(2 * time.Second)
		}
		ms := 0
		if exec.Command("systemctl", "--user", "is-active", "--quiet", "linka.service").Run() == nil {
			ms = request("127.0.0.1:17890")
		}
		record(dir, id, ms)
		if ms > 0 {
			fails = 0
		} else {
			fails++
			if fails == 2 {
				fmt.Println("Retrying", id)
				exec.Command("systemctl", "--user", "restart", "linka.service").Run()
			}
			if fails >= 3 {
				next, _ := best(dir, "", id)
				if next != "" {
					if e := run([]string{"auto-connect", next}); e != nil {
						return e
					}
					id = next
				}
				fails = 0
			}
		}
		time.Sleep(30 * time.Second)
	}
}
func healthCommand(dir string, args []string) error {
	if len(args) > 1 && !validName.MatchString(args[1]) {
		return errors.New("invalid profile")
	}
	id := ""
	if len(args) > 1 {
		id = args[1]
	}
	if args[0] == "history" {
		for _, v := range loadHist(dir)[id] {
			fmt.Printf("%s  %d ms  %d/100\n", v.At.Local().Format("01-02 15:04:05"), v.MS, v.Score)
		}
		return nil
	}
	if id != "" && eligible(dir, id) == nil {
		return errors.New("select an imported proxy link")
	}
	name, v := best(dir, id, "")
	if name == "" {
		return errors.New("no successful HTTPS check")
	}
	fmt.Printf("%s · HTTPS %d ms · %d/100\n", name, v.MS, v.Score)
	return nil
}
