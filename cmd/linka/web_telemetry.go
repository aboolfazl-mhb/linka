package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ifaceStats struct {
	Name    string  `json:"name"`
	RXBytes int64   `json:"rx_bytes"`
	TXBytes int64   `json:"tx_bytes"`
	RXPkts  int64   `json:"rx_pkts"`
	TXPkts  int64   `json:"tx_pkts"`
	RXBps   float64 `json:"rx_bps"`
	TXBps   float64 `json:"tx_bps"`
}

type telemetrySnapshot struct {
	Source        string                `json:"source"`
	PrimaryIface  string                `json:"primary_iface"`
	HostDownBps   float64               `json:"host_down_bps"`
	HostUpBps     float64               `json:"host_up_bps"`
	HostTotalDown int64                 `json:"host_total_down"`
	HostTotalUp   int64                 `json:"host_total_up"`
	VPNLive       bool                  `json:"vpn_live"`
	VPNDownBps    float64               `json:"vpn_down_bps"`
	VPNUpBps      float64               `json:"vpn_up_bps"`
	VPNTotalDown  int64                 `json:"vpn_total_down"`
	VPNTotalUp    int64                 `json:"vpn_total_up"`
	VPNConns      int                   `json:"vpn_conns"`
	DownSeries    []float64             `json:"down_series"`
	UpSeries      []float64             `json:"up_series"`
	Interfaces    map[string]ifaceStats `json:"interfaces"`
}

type realTelemetry struct {
	dir  string
	mu   sync.RWMutex
	stop chan struct{}

	lastAt       time.Time
	prevIfaces   map[string]ifaceStats
	curIfaces    map[string]ifaceStats
	primaryIface string

	prevVPNDown  int64
	prevVPNUp    int64
	vpnInit      bool
	vpnLive      bool
	vpnDownBps   float64
	vpnUpBps     float64
	vpnTotalDown int64
	vpnTotalUp   int64
	vpnConns     int

	downPts []float64
	upPts   []float64
}

func newRealTelemetry(dir string) *realTelemetry {
	rt := &realTelemetry{
		dir:        dir,
		stop:       make(chan struct{}),
		prevIfaces: map[string]ifaceStats{},
		curIfaces:  map[string]ifaceStats{},
	}
	rt.sampleOnce()
	go rt.loop()
	return rt
}

func (rt *realTelemetry) Close() {
	select {
	case <-rt.stop:
	default:
		close(rt.stop)
	}
}

func (rt *realTelemetry) loop() {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-rt.stop:
			return
		case <-tick.C:
			rt.sampleOnce()
		}
	}
}

func detectDefaultIface() string {
	f, err := os.Open("/proc/net/route")
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	if !sc.Scan() {
		return ""
	}
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) >= 3 && fields[1] == "00000000" {
			return fields[0]
		}
	}
	return ""
}

func readProcNetDev() map[string]ifaceStats {
	out := map[string]ifaceStats{}
	f, err := os.Open("/proc/net/dev")
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		colon := strings.IndexByte(line, ':')
		if colon <= 0 {
			continue
		}
		name := strings.TrimSpace(line[:colon])
		fields := strings.Fields(line[colon+1:])
		if len(fields) < 10 {
			continue
		}
		rxB, _ := strconv.ParseInt(fields[0], 10, 64)
		rxP, _ := strconv.ParseInt(fields[1], 10, 64)
		txB, _ := strconv.ParseInt(fields[8], 10, 64)
		txP, _ := strconv.ParseInt(fields[9], 10, 64)
		out[name] = ifaceStats{
			Name:    name,
			RXBytes: rxB,
			TXBytes: txB,
			RXPkts:  rxP,
			TXPkts:  txP,
		}
	}
	return out
}

func pickPrimaryIface(ifaces map[string]ifaceStats) string {
	if def := detectDefaultIface(); def != "" {
		if _, ok := ifaces[def]; ok {
			return def
		}
	}
	// Fallback: highest traffic non-loopback, non-docker/veth physical NIC
	best := ""
	var bestBytes int64 = -1
	for name, st := range ifaces {
		if name == "lo" || strings.HasPrefix(name, "docker") || strings.HasPrefix(name, "br-") || strings.HasPrefix(name, "veth") {
			continue
		}
		tot := st.RXBytes + st.TXBytes
		if tot > bestBytes {
			bestBytes = tot
			best = name
		}
	}
	return best
}

func (rt *realTelemetry) sampleOnce() {
	now := time.Now()
	rawIfaces := readProcNetDev()
	primary := pickPrimaryIface(rawIfaces)

	// Query real sing-box Clash API if meter-api exists and sing-box is responding
	var cfg apiConfig
	var snap snapshot
	vpnOK := false
	if readJSON(file(rt.dir, "meter-api"), &cfg) == nil && cfg.Experimental.API.Address != "" {
		snap, vpnOK = counters(cfg)
	}

	rt.mu.Lock()
	defer rt.mu.Unlock()

	dt := 0.0
	if !rt.lastAt.IsZero() {
		dt = now.Sub(rt.lastAt).Seconds()
	}

	nextCur := make(map[string]ifaceStats, len(rawIfaces))
	for name, st := range rawIfaces {
		if dt >= 0.2 {
			if prev, ok := rt.prevIfaces[name]; ok {
				if st.RXBytes >= prev.RXBytes {
					st.RXBps = float64(st.RXBytes-prev.RXBytes) / dt
				}
				if st.TXBytes >= prev.TXBytes {
					st.TXBps = float64(st.TXBytes-prev.TXBytes) / dt
				}
			}
		}
		nextCur[name] = st
	}
	rt.prevIfaces = rawIfaces
	rt.curIfaces = nextCur
	rt.primaryIface = primary

	if vpnOK {
		rt.vpnLive = true
		rt.vpnTotalDown = snap.DownloadTotal
		rt.vpnTotalUp = snap.UploadTotal
		rt.vpnConns = len(snap.Connections)
		if rt.vpnInit && dt >= 0.2 {
			if snap.DownloadTotal >= rt.prevVPNDown {
				rt.vpnDownBps = float64(snap.DownloadTotal-rt.prevVPNDown) / dt
			} else {
				rt.vpnDownBps = 0
			}
			if snap.UploadTotal >= rt.prevVPNUp {
				rt.vpnUpBps = float64(snap.UploadTotal-rt.prevVPNUp) / dt
			} else {
				rt.vpnUpBps = 0
			}
		}
		rt.prevVPNDown = snap.DownloadTotal
		rt.prevVPNUp = snap.UploadTotal
		rt.vpnInit = true
	} else {
		rt.vpnLive = false
		rt.vpnDownBps = 0
		rt.vpnUpBps = 0
		rt.vpnConns = 0
		rt.vpnInit = false
	}

	// Pick live series source: VPN tunnel if live, otherwise real kernel primary NIC
	var dRate, uRate float64
	if rt.vpnLive {
		dRate = rt.vpnDownBps
		uRate = rt.vpnUpBps
	} else if st, ok := nextCur[primary]; ok {
		dRate = st.RXBps
		uRate = st.TXBps
	}

	if dt >= 0.2 {
		rt.downPts = append(rt.downPts, dRate)
		rt.upPts = append(rt.upPts, uRate)
		if len(rt.downPts) > 60 {
			rt.downPts = rt.downPts[len(rt.downPts)-60:]
			rt.upPts = rt.upPts[len(rt.upPts)-60:]
		}
	}
	rt.lastAt = now
}

func (rt *realTelemetry) Snapshot() telemetrySnapshot {
	rt.mu.RLock()
	defer rt.mu.RUnlock()

	ifaces := make(map[string]ifaceStats, len(rt.curIfaces))
	for k, v := range rt.curIfaces {
		ifaces[k] = v
	}
	host := rt.curIfaces[rt.primaryIface]
	source := "NIC " + rt.primaryIface + " (/proc/net/dev)"
	if rt.primaryIface == "" {
		source = "kernel /proc/net/dev"
	}
	if rt.vpnLive {
		source = "VPN Tunnel (sing-box)"
	}

	return telemetrySnapshot{
		Source:        source,
		PrimaryIface:  rt.primaryIface,
		HostDownBps:   host.RXBps,
		HostUpBps:     host.TXBps,
		HostTotalDown: host.RXBytes,
		HostTotalUp:   host.TXBytes,
		VPNLive:       rt.vpnLive,
		VPNDownBps:    rt.vpnDownBps,
		VPNUpBps:      rt.vpnUpBps,
		VPNTotalDown:  rt.vpnTotalDown,
		VPNTotalUp:    rt.vpnTotalUp,
		VPNConns:      rt.vpnConns,
		DownSeries:    append([]float64{}, rt.downPts...),
		UpSeries:      append([]float64{}, rt.upPts...),
		Interfaces:    ifaces,
	}
}
