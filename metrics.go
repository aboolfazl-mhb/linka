package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type usage struct{ Down, Up, Seconds, Stops, Faults, Latency, Tests int64 }
type metrics struct {
	Days, Servers  map[string]usage
	Total          usage
	LastRun        string
	ID, Run        string
	Last           time.Time
	RX, TX, Memory int64
	CPU            float64
	Count          int
	Online         bool
}

func (m metrics) live() bool        { return m.Online && time.Since(m.Last) < 5*time.Second }
func metricsFile(dir string) string { return file(dir, "metrics") }
func getMetrics(dir string) metrics {
	m := metrics{}
	readJSON(metricsFile(dir), &m)
	if m.Days == nil {
		m.Days = map[string]usage{}
	}
	if m.Servers == nil {
		m.Servers = map[string]usage{}
	}
	return m
}
func (m *metrics) add(now time.Time, id string, d usage) {
	if id == "" {
		return
	}
	day := now.Format("2006-01-02")
	sum := func(v usage) usage {
		v.Down += d.Down
		v.Up += d.Up
		v.Seconds += d.Seconds
		v.Stops += d.Stops
		v.Faults += d.Faults
		v.Latency += d.Latency
		v.Tests += d.Tests
		return v
	}
	m.Days[day] = sum(m.Days[day])
	m.Servers[id] = sum(m.Servers[id])
	m.Total = sum(m.Total)
}

type apiConfig struct {
	Experimental struct {
		API struct {
			Address string `json:"external_controller"`
			Secret  string `json:"secret"`
		} `json:"clash_api"`
	} `json:"experimental"`
}

func prepare(dir string) (string, error) {
	path := file(dir, "meter-api")
	var cfg apiConfig
	if readJSON(path, &cfg) == nil && cfg.Experimental.API.Secret != "" {
		return path, nil
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return "", e
	}
	defer ln.Close()
	cfg.Experimental.API.Address = ln.Addr().String()
	var key [32]byte
	if _, e = rand.Read(key[:]); e != nil {
		return "", e
	}
	cfg.Experimental.API.Secret = hex.EncodeToString(key[:])
	return path, writeJSON(path, cfg)
}

type snapshot struct {
	DownloadTotal, UploadTotal int64
	Connections                []struct{}
}

func counters(cfg apiConfig) (snapshot, bool) {
	var v snapshot
	api := cfg.Experimental.API
	req, e := http.NewRequest("GET", "http://"+api.Address+"/connections", nil)
	if e != nil {
		return v, false
	}
	req.Header.Set("Authorization", "Bearer "+api.Secret)
	client := http.Client{Timeout: 800 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := client.Do(req)
	if e != nil {
		return v, false
	}
	defer res.Body.Close()
	ok := res.StatusCode == 200 && json.NewDecoder(res.Body).Decode(&v) == nil
	return v, ok
}
func meter(dir string) error {
	var cfg apiConfig
	if e := readJSON(file(dir, "meter-api"), &cfg); e != nil {
		return e
	}
	m := getMetrics(dir)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, os.Interrupt)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	var prevCPU int64
	var lastCPU, lastPing time.Time
	latency := make(chan int64, 1)
	tick := func() {
		b, e := exec.Command("systemctl", "--user", "show", "linka.service", "-p", "MainPID,InvocationID,MemoryCurrent,CPUUsageNSec,ActiveState").Output()
		if e != nil {
			return
		}
		x := map[string]string{}
		for _, line := range strings.Split(string(b), "\n") {
			k, v, _ := strings.Cut(line, "=")
			x[k] = v
		}
		pid := x["MainPID"]
		run := x["InvocationID"]
		now := time.Now()
		if pid == "0" || run == "" {
			return
		}
		if run != m.Run {
			if m.Run != "" && m.ID != "" {
				m.add(now, m.ID, usage{Stops: 1})
			}
			m.ID = ""
			cmd, _ := os.ReadFile("/proc/" + pid + "/cmdline")
			for _, p := range strings.Split(string(cmd), "\x00") {
				if filepath.Dir(p) == dir {
					m.ID = strings.TrimSuffix(filepath.Base(p), ".json")
				}
			}
			if m.ID == "" {
				return
			}
			notify(dir, "Connected · "+m.ID)
			m.Run = run
			if run != m.LastRun {
				m.RX = 0
				m.TX = 0
			}
			m.LastRun = ""
			m.Last = now
			lastCPU = time.Time{}
			lastPing = time.Time{}
		}
		cpu, _ := strconv.ParseInt(x["CPUUsageNSec"], 10, 64)
		m.Memory, _ = strconv.ParseInt(x["MemoryCurrent"], 10, 64)
		if !lastCPU.IsZero() {
			m.CPU = 100 * float64(max(0, cpu-prevCPU)) / float64(now.Sub(lastCPU))
		}
		lastCPU = now
		prevCPU = cpu
		d := usage{Seconds: max(0, int64(now.Sub(m.Last).Round(time.Second)/time.Second))}
		if d.Seconds > 5 {
			d.Seconds = 1
		}
		v, ok := counters(cfg)
		m.Online = ok
		if ok {
			d.Down = max(0, v.DownloadTotal-m.RX)
			d.Up = max(0, v.UploadTotal-m.TX)
			m.RX = v.DownloadTotal
			m.TX = v.UploadTotal
			m.Count = len(v.Connections)
		}
		if time.Since(lastPing) >= time.Minute {
			lastPing = now
			if o := eligible(dir, m.ID); o != nil {
				addr := net.JoinHostPort(fmt.Sprint(o["server"]), fmt.Sprint(o["server_port"]))
				go func() {
					n := latencyValue(probe(addr))
					if n < 1<<30 {
						latency <- int64(max(1, n))
					}
				}()
			}
		}
		select {
		case n := <-latency:
			d.Latency = n
			d.Tests = 1
		default:
		}
		m.add(now, m.ID, d)
		m.Last = now
		if err := writeJSON(metricsFile(dir), m); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
	tick()
	for {
		select {
		case <-ticker.C:
			tick()
		case <-signals:
			tick()
			if m.Run != "" {
				d := usage{Stops: 1}
				if exec.Command("systemctl", "--user", "is-failed", "--quiet", "linka.service").Run() == nil {
					d.Faults = 1
				}
				m.add(time.Now(), m.ID, d)
			}
			notify(dir, "Stopped · "+m.ID)
			m.LastRun = m.Run
			m.Run = ""
			m.Online = false
			m.Count = 0
			m.CPU = 0
			m.Memory = 0
			return writeJSON(metricsFile(dir), m)
		}
	}
}
func average(u usage) string {
	if u.Tests == 0 {
		return "—"
	}
	return fmt.Sprintf("%d ms", u.Latency/u.Tests)
}
func (m metrics) summary() []string {
	now := time.Now()
	var week, month int64
	for date, u := range m.Days {
		if date >= now.AddDate(0, 0, -6).Format("2006-01-02") {
			week += u.Down + u.Up
		}
		if strings.HasPrefix(date, now.Format("2006-01")) {
			month += u.Down + u.Up
		}
	}
	t := m.Days[now.Format("2006-01-02")]
	rows := []string{fmt.Sprintf("Today %s   7d %s   Month %s", volume(t.Down+t.Up), volume(week), volume(month))}
	if m.live() {
		rows = append(rows, fmt.Sprintf("CPU %.1f%%   RAM %s   Open %d", m.CPU, volume(m.Memory), m.Count))
	} else {
		rows = append(rows, "Meter offline")
	}
	u := m.Servers[m.ID]
	rows = append(rows, fmt.Sprintf("%s · %s · avg TCP %s", m.ID, time.Duration(u.Seconds)*time.Second, average(u)), fmt.Sprintf("Stops %d   Failed exits %d", u.Stops, u.Faults))
	return rows
}
func printStats(dir string) error {
	m := getMetrics(dir)
	for _, line := range m.summary() {
		fmt.Println(line)
	}
	fmt.Println("Last seven days · download / upload")
	for j := 6; j >= 0; j-- {
		day := time.Now().AddDate(0, 0, -j).Format("2006-01-02")
		v := m.Days[day]
		fmt.Println(day, volume(v.Down), volume(v.Up))
	}
	var ids []string
	for id := range m.Servers {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		u := m.Servers[id]
		fmt.Printf("%s  ↓ %s  ↑ %s  %s  TCP %s  stops %d  failures %d\n", id, volume(u.Down), volume(u.Up), time.Duration(u.Seconds)*time.Second, average(u), u.Stops, u.Faults)
	}
	return nil
}
