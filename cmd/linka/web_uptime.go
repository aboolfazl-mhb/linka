package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type uptimeBeat struct {
	At     string `json:"at"`
	OK     bool   `json:"ok"`
	MS     int64  `json:"ms"`
	Status int    `json:"status,omitempty"`
	Err    string `json:"err,omitempty"`
}

type uptimeTarget struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Kind        string       `json:"kind"`   // http | tcp
	Target      string       `json:"target"` // URL or host:port
	IntervalSec int          `json:"interval_sec"`
	Enabled     bool         `json:"enabled"`
	LastOK      *bool        `json:"last_ok,omitempty"`
	LastMS      int64        `json:"last_ms"`
	LastAt      string       `json:"last_at,omitempty"`
	LastErr     string       `json:"last_err,omitempty"`
	Beats       []uptimeBeat `json:"beats"`
}

type uptimeManager struct {
	mu      sync.RWMutex
	path    string
	alerts  *alertManager
	sites   *siteManager
	targets map[string]*uptimeTarget
	lastRun map[string]time.Time
	stop    chan struct{}
}

func newUptimeManager(dir string, alerts *alertManager, sites *siteManager) *uptimeManager {
	um := &uptimeManager{
		path:    filepath.Join(filepath.Dir(dir), "uptime.json"),
		alerts:  alerts,
		sites:   sites,
		targets: map[string]*uptimeTarget{},
		lastRun: map[string]time.Time{},
		stop:    make(chan struct{}),
	}
	var list []*uptimeTarget
	if readJSON(um.path, &list) == nil {
		for _, t := range list {
			if t.ID != "" {
				if t.IntervalSec < 10 {
					t.IntervalSec = 30
				}
				um.targets[t.ID] = t
			}
		}
	}
	go um.loop()
	return um
}

func (um *uptimeManager) Close() {
	select {
	case <-um.stop:
	default:
		close(um.stop)
	}
}

func (um *uptimeManager) saveLocked() error {
	list := make([]*uptimeTarget, 0, len(um.targets))
	for _, t := range um.targets {
		list = append(list, t)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	err := writeJSON(um.path, list)
	_ = os.Chmod(um.path, 0600)
	return err
}

func (um *uptimeManager) loop() {
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-um.stop:
			return
		case <-tick.C:
			now := time.Now()
			um.mu.RLock()
			var due []string
			for id, t := range um.targets {
				if !t.Enabled {
					continue
				}
				iv := time.Duration(max(10, t.IntervalSec)) * time.Second
				if prev, ok := um.lastRun[id]; !ok || now.Sub(prev) >= iv {
					due = append(due, id)
				}
			}
			um.mu.RUnlock()
			for _, id := range due {
				go um.Probe(id)
			}
		}
	}
}

func (um *uptimeManager) Probe(id string) (uptimeBeat, error) {
	um.mu.RLock()
	t, ok := um.targets[id]
	if !ok {
		um.mu.RUnlock()
		return uptimeBeat{}, errors.New("monitor not found")
	}
	kind, target, name := t.Kind, t.Target, t.Name
	um.mu.RUnlock()

	started := time.Now()
	beat := uptimeBeat{At: started.Format("15:04:05")}

	if kind == "tcp" {
		conn, err := net.DialTimeout("tcp", target, 4*time.Second)
		beat.MS = time.Since(started).Milliseconds()
		if err != nil {
			beat.OK = false
			beat.Err = err.Error()
		} else {
			conn.Close()
			beat.OK = true
		}
	} else {
		cl := &http.Client{
			Timeout: 5 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		}
		resp, err := cl.Get(target)
		beat.MS = time.Since(started).Milliseconds()
		if err != nil {
			beat.OK = false
			beat.Err = err.Error()
		} else {
			resp.Body.Close()
			beat.Status = resp.StatusCode
			beat.OK = resp.StatusCode >= 200 && resp.StatusCode < 400
			if !beat.OK {
				beat.Err = fmt.Sprintf("HTTP %d", resp.StatusCode)
			}
		}
	}

	um.mu.Lock()
	cur, exists := um.targets[id]
	var transitioned bool
	if exists {
		prevOK := cur.LastOK
		if prevOK != nil && *prevOK != beat.OK {
			transitioned = true
		}
		okVal := beat.OK
		cur.LastOK = &okVal
		cur.LastMS = beat.MS
		cur.LastAt = beat.At
		cur.LastErr = beat.Err
		cur.Beats = append(cur.Beats, beat)
		if len(cur.Beats) > 48 {
			cur.Beats = cur.Beats[len(cur.Beats)-48:]
		}
		um.lastRun[id] = time.Now()
		_ = um.saveLocked()
	}
	um.mu.Unlock()

	if transitioned && um.alerts != nil {
		if beat.OK {
			um.alerts.NotifyAsync("site", "Monitor RECOVERED: "+name, fmt.Sprintf("%s is UP (%dms)", target, beat.MS))
		} else {
			um.alerts.NotifyAsync("site", "Monitor DOWN: "+name, fmt.Sprintf("%s failed (%s)", target, beat.Err))
		}
	}
	return beat, nil
}

func (um *uptimeManager) Add(name, kind, target string, intervalSec int) (*uptimeTarget, error) {
	name = strings.TrimSpace(name)
	target = strings.TrimSpace(target)
	kind = strings.ToLower(strings.TrimSpace(kind))
	if name == "" || target == "" {
		return nil, errors.New("name and target are required")
	}
	if kind != "tcp" {
		kind = "http"
		if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
			target = "http://" + target
		}
	}
	if intervalSec < 10 {
		intervalSec = 30
	}
	id := randomHex(6)
	t := &uptimeTarget{
		ID:          id,
		Name:        name,
		Kind:        kind,
		Target:      target,
		IntervalSec: intervalSec,
		Enabled:     true,
		Beats:       []uptimeBeat{},
	}
	um.mu.Lock()
	um.targets[id] = t
	err := um.saveLocked()
	um.mu.Unlock()
	if err != nil {
		return nil, err
	}
	go um.Probe(id)
	return t, nil
}

func (um *uptimeManager) Delete(id string) {
	um.mu.Lock()
	delete(um.targets, id)
	delete(um.lastRun, id)
	_ = um.saveLocked()
	um.mu.Unlock()
}

type uptimeDTO struct {
	uptimeTarget
	UptimePct float64 `json:"uptime_pct"`
	AvgMS     int64   `json:"avg_ms"`
}

func (um *uptimeManager) List() []uptimeDTO {
	um.mu.RLock()
	defer um.mu.RUnlock()
	out := make([]uptimeDTO, 0, len(um.targets))
	for _, t := range um.targets {
		cp := *t
		cp.Beats = append([]uptimeBeat{}, t.Beats...)
		okCnt := 0
		var sumMS int64
		for _, b := range cp.Beats {
			if b.OK {
				okCnt++
			}
			sumMS += b.MS
		}
		pct := 0.0
		var avg int64
		if len(cp.Beats) > 0 {
			pct = float64(okCnt) * 100.0 / float64(len(cp.Beats))
			avg = sumMS / int64(len(cp.Beats))
		}
		out = append(out, uptimeDTO{uptimeTarget: cp, UptimePct: pct, AvgMS: avg})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (s *webServer) registerUptimeRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/uptime", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, map[string]any{"monitors": s.uptime.List()})
	}))

	mux.HandleFunc("POST /api/uptime/add", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Name        string `json:"name"`
			Kind        string `json:"kind"`
			Target      string `json:"target"`
			IntervalSec int    `json:"interval_sec"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		t, err := s.uptime.Add(req.Name, req.Kind, req.Target, req.IntervalSec)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "uptime_add", "ok", t.Name+" -> "+t.Target)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "monitor": t})
	}))

	mux.HandleFunc("POST /api/uptime/sync-sites", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		added := 0
		existing := map[string]bool{}
		for _, m := range s.uptime.List() {
			existing[m.Target] = true
		}
		for _, st := range s.sites.List() {
			if !existing[st.URL] {
				if _, err := s.uptime.Add("Site: "+st.Name, "http", st.URL, 30); err == nil {
					added++
				}
			}
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "added": added})
	}))

	mux.HandleFunc("POST /api/uptime/probe", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID string `json:"id"`
		}
		if err := readJSONBody(r, &req); err != nil || req.ID == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "id required"})
			return
		}
		b, err := s.uptime.Probe(req.ID)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "beat": b})
	}))

	mux.HandleFunc("POST /api/uptime/delete", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID string `json:"id"`
		}
		if err := readJSONBody(r, &req); err != nil || req.ID == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "id required"})
			return
		}
		s.uptime.Delete(req.ID)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))
}
