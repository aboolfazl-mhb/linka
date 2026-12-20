package main

import (
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type benchmarkHopStat struct {
	Profile  string  `json:"profile"`
	Country  string  `json:"country"`
	Kind     string  `json:"kind"`
	AvgMS    float64 `json:"avg_ms"`
	JitterMS float64 `json:"jitter_ms"`
	LossPct  int     `json:"loss_pct"`
	Score    int     `json:"score"`
}

type benchmarkRecord struct {
	ID         string             `json:"id"`
	At         string             `json:"at"`
	Mode       string             `json:"mode"` // vpn_proxy, tor_proxy, direct, hops_matrix
	Target     string             `json:"target"`
	DownMbps   float64            `json:"down_mbps"`
	TTFBMS     int64              `json:"ttfb_ms"`
	JitterMS   float64            `json:"jitter_ms"`
	BytesRead  int64              `json:"bytes_read"`
	DurationMS int64              `json:"duration_ms"`
	Hops       []benchmarkHopStat `json:"hops,omitempty"`
	Error      string             `json:"error,omitempty"`
}

type benchmarkManager struct {
	mu      sync.RWMutex
	dir     string
	cfgPath string
	history []benchmarkRecord
}

func newBenchmarkManager(dir string) *benchmarkManager {
	bm := &benchmarkManager{
		dir:     dir,
		cfgPath: filepath.Join(filepath.Dir(dir), "benchmarks.json"),
		history: []benchmarkRecord{},
	}
	var loaded []benchmarkRecord
	if readJSON(bm.cfgPath, &loaded) == nil && loaded != nil {
		bm.history = loaded
	}
	return bm
}

func (bm *benchmarkManager) History() []benchmarkRecord {
	bm.mu.RLock()
	defer bm.mu.RUnlock()
	out := make([]benchmarkRecord, len(bm.history))
	copy(out, bm.history)
	return out
}

func (bm *benchmarkManager) appendRecord(rec benchmarkRecord) {
	bm.mu.Lock()
	bm.history = append([]benchmarkRecord{rec}, bm.history...)
	if len(bm.history) > 20 {
		bm.history = bm.history[:20]
	}
	_ = writeJSON(bm.cfgPath, bm.history)
	_ = os.Chmod(bm.cfgPath, 0600)
	bm.mu.Unlock()
}

func measureTCPJitter(host string, port int, samples int) (avgMS, jitterMS float64, lossPct int) {
	if samples < 3 {
		samples = 5
	}
	vals := []float64{}
	lost := 0
	for i := 0; i < samples; i++ {
		ms, err := tcpProbeHostPort(host, port, 2500*time.Millisecond)
		if err != nil {
			lost++
		} else {
			vals = append(vals, float64(ms))
		}
		time.Sleep(40 * time.Millisecond)
	}
	lossPct = (lost * 100) / samples
	if len(vals) == 0 {
		return -1, -1, 100
	}
	var sum float64
	for _, v := range vals {
		sum += v
	}
	avgMS = math.Round((sum/float64(len(vals)))*10) / 10
	if len(vals) >= 2 {
		var diffSum float64
		for i := 1; i < len(vals); i++ {
			diffSum += math.Abs(vals[i] - vals[i-1])
		}
		jitterMS = math.Round((diffSum/float64(len(vals)-1))*10) / 10
	}
	return avgMS, jitterMS, lossPct
}

// RunThroughput measures real download Mbps, TTFB, and jitter through the selected route.
func (bm *benchmarkManager) RunThroughput(mode string) (benchmarkRecord, error) {
	rec := benchmarkRecord{
		ID:   randomHex(4),
		At:   time.Now().Format("2006-01-02 15:04:05"),
		Mode: mode,
	}
	tr := &http.Transport{DisableKeepAlives: true, TLSHandshakeTimeout: 10 * time.Second}
	switch mode {
	case "tor_proxy":
		u, _ := url.Parse("socks5://127.0.0.1:9050")
		tr.Proxy = http.ProxyURL(u)
		rec.Target = "Tor SOCKS5 (127.0.0.1:9050)"
	case "direct":
		rec.Target = "Direct Server Internet"
	default:
		rec.Mode = "vpn_proxy"
		u, _ := url.Parse("http://127.0.0.1:17890")
		tr.Proxy = http.ProxyURL(u)
		rec.Target = "Active VPN / Chain (127.0.0.1:17890)"
	}

	cl := &http.Client{Timeout: 20 * time.Second, Transport: tr}
	// Download 1 MiB real payload from Cloudflare speed endpoint
	testURL := "https://speed.cloudflare.com/__down?bytes=1048576"
	if rec.Mode == "tor_proxy" {
		testURL = "https://speed.cloudflare.com/__down?bytes=262144" // 256 KiB for fast Tor benchmark
	}
	start := time.Now()
	resp, err := cl.Get(testURL)
	if err != nil {
		rec.Error = err.Error()
		bm.appendRecord(rec)
		return rec, err
	}
	ttfb := time.Since(start).Milliseconds()
	dlStart := time.Now()
	n, err := io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	dlDur := time.Since(dlStart)
	if err != nil || n == 0 {
		if err == nil {
			err = errors.New("zero bytes received")
		}
		rec.Error = err.Error()
		bm.appendRecord(rec)
		return rec, err
	}
	secs := dlDur.Seconds()
	if secs < 0.005 {
		secs = 0.005
	}
	mbps := (float64(n) * 8.0) / (secs * 1_000_000.0)
	rec.DownMbps = math.Round(mbps*100) / 100
	rec.TTFBMS = ttfb
	rec.BytesRead = n
	rec.DurationMS = time.Since(start).Milliseconds()

	// Measure 4-sample jitter to speed.cloudflare.com:443 or proxy
	if rec.Mode == "direct" {
		_, j, _ := measureTCPJitter("1.1.1.1", 443, 4)
		rec.JitterMS = j
	}
	bm.appendRecord(rec)
	return rec, nil
}

// RunHopsMatrix runs a 5-sample TCP latency + jitter + packet-loss benchmark on up to 12 VPN profiles in parallel.
func (bm *benchmarkManager) RunHopsMatrix() benchmarkRecord {
	smp := read(bm.dir, false)().(sample)
	type job struct {
		name, code, kind, host string
		port                   int
	}
	jobs := []job{}
	for _, it := range smp.items {
		if it.name == "tor-exit" || strings.HasPrefix(it.name, "chain-") {
			continue
		}
		host, port, kind := extractHopEndpoint(bm.dir, it.name)
		if host == "" || port <= 0 || strings.EqualFold(kind, "http") {
			continue
		}
		code, _ := country(it.title)
		jobs = append(jobs, job{it.name, code, kind, host, port})
		if len(jobs) >= 12 {
			break
		}
	}

	results := make([]benchmarkHopStat, len(jobs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for i, jb := range jobs {
		wg.Add(1)
		go func(idx int, j job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			avg, jit, loss := measureTCPJitter(j.host, j.port, 5)
			sc := 0
			if loss < 100 && avg > 0 {
				sc = 100 - loss - int(avg/10) - int(jit/2)
				if sc < 1 {
					sc = 1
				}
				if sc > 100 {
					sc = 100
				}
			}
			results[idx] = benchmarkHopStat{
				Profile:  j.name,
				Country:  j.code,
				Kind:     j.kind,
				AvgMS:    avg,
				JitterMS: jit,
				LossPct:  loss,
				Score:    sc,
			}
		}(i, jb)
	}
	wg.Wait()
	sort.Slice(results, func(i, j int) bool { return results[i].Score > results[j].Score })

	rec := benchmarkRecord{
		ID:     randomHex(4),
		At:     time.Now().Format("2006-01-02 15:04:05"),
		Mode:   "hops_matrix",
		Target: "Top VPN Servers (5-sample Jitter & Loss)",
		Hops:   results,
	}
	bm.appendRecord(rec)
	return rec
}

func (s *webServer) registerBenchmarkRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/benchmark", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, map[string]any{"history": s.bench.History()})
	}))

	mux.HandleFunc("POST /api/benchmark/run", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Mode string `json:"mode"` // vpn_proxy, tor_proxy, direct, hops_matrix
		}
		_ = readJSONBody(r, &req)
		if req.Mode == "hops_matrix" {
			rec := s.bench.RunHopsMatrix()
			writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "record": rec, "history": s.bench.History()})
			return
		}
		rec, err := s.bench.RunThroughput(req.Mode)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "record": rec})
			return
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "record": rec, "history": s.bench.History()})
	}))
}
