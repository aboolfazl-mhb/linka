package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type fleetNode struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URL         string `json:"url"` // e.g. https://89.46.217.13:8787
	APIKey      string `json:"api_key,omitempty"`
	Role        string `json:"role"` // hub, edge, exit
	Country     string `json:"country,omitempty"`
	AddedAt     string `json:"added_at"`
	Online      bool   `json:"online"`
	LatencyMS   int64  `json:"latency_ms"`
	Version     string `json:"version,omitempty"`
	State       string `json:"state,omitempty"`
	ExitMode    string `json:"exit_mode,omitempty"`
	TorExitIP   string `json:"tor_exit_ip,omitempty"`
	OnlineUsers int    `json:"online_users"`
	TotalUsers  int    `json:"total_users"`
	LastProbeAt string `json:"last_probe_at,omitempty"`
	LastErr     string `json:"last_err,omitempty"`
}

type fleetNodePublic struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	HasAPIKey   bool   `json:"has_api_key"`
	Role        string `json:"role"`
	Country     string `json:"country,omitempty"`
	AddedAt     string `json:"added_at"`
	Online      bool   `json:"online"`
	LatencyMS   int64  `json:"latency_ms"`
	Version     string `json:"version,omitempty"`
	State       string `json:"state,omitempty"`
	ExitMode    string `json:"exit_mode,omitempty"`
	TorExitIP   string `json:"tor_exit_ip,omitempty"`
	OnlineUsers int    `json:"online_users"`
	TotalUsers  int    `json:"total_users"`
	LastProbeAt string `json:"last_probe_at,omitempty"`
	LastErr     string `json:"last_err,omitempty"`
}

type fleetManager struct {
	mu      sync.RWMutex
	cfgPath string
	nodes   []fleetNode
	client  *http.Client
}

func newFleetManager(dir string) *fleetManager {
	fm := &fleetManager{
		cfgPath: filepath.Join(filepath.Dir(dir), "fleet.json"),
		nodes:   []fleetNode{},
		client: &http.Client{
			Timeout: 8 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		},
	}
	var loaded []fleetNode
	if readJSON(fm.cfgPath, &loaded) == nil && loaded != nil {
		fm.nodes = loaded
	}
	return fm
}

func (fm *fleetManager) saveLocked() error {
	if err := writeJSON(fm.cfgPath, fm.nodes); err != nil {
		return err
	}
	_ = os.Chmod(fm.cfgPath, 0600)
	return nil
}

func (fm *fleetManager) ListPublic() []fleetNodePublic {
	fm.mu.RLock()
	defer fm.mu.RUnlock()
	out := make([]fleetNodePublic, 0, len(fm.nodes))
	for _, n := range fm.nodes {
		out = append(out, fleetNodePublic{
			ID:          n.ID,
			Name:        n.Name,
			URL:         n.URL,
			HasAPIKey:   n.APIKey != "",
			Role:        n.Role,
			Country:     n.Country,
			AddedAt:     n.AddedAt,
			Online:      n.Online,
			LatencyMS:   n.LatencyMS,
			Version:     n.Version,
			State:       n.State,
			ExitMode:    n.ExitMode,
			TorExitIP:   n.TorExitIP,
			OnlineUsers: n.OnlineUsers,
			TotalUsers:  n.TotalUsers,
			LastProbeAt: n.LastProbeAt,
			LastErr:     n.LastErr,
		})
	}
	return out
}

func (fm *fleetManager) Add(name, rawURL, apiKey, role, country string) (fleetNodePublic, error) {
	name = strings.TrimSpace(name)
	rawURL = strings.TrimRight(strings.TrimSpace(rawURL), "/")
	apiKey = strings.TrimSpace(apiKey)
	if name == "" || len(name) > 48 {
		return fleetNodePublic{}, errors.New("node name must be 1–48 characters")
	}
	if !strings.HasPrefix(rawURL, "https://") && !strings.HasPrefix(rawURL, "http://") {
		return fleetNodePublic{}, errors.New("URL must start with https:// or http://")
	}
	if apiKey == "" {
		return fleetNodePublic{}, errors.New("remote LINKA API Key is required (create one in Settings -> API Keys on remote node)")
	}
	if role != "hub" && role != "edge" && role != "exit" {
		role = "edge"
	}
	n := fleetNode{
		ID:      randomHex(4),
		Name:    name,
		URL:     rawURL,
		APIKey:  apiKey,
		Role:    role,
		Country: strings.ToUpper(strings.TrimSpace(country)),
		AddedAt: time.Now().Format("2006-01-02 15:04"),
	}
	fm.mu.Lock()
	fm.nodes = append(fm.nodes, n)
	err := fm.saveLocked()
	fm.mu.Unlock()
	if err != nil {
		return fleetNodePublic{}, err
	}
	_ = fm.ProbeNode(n.ID)
	for _, p := range fm.ListPublic() {
		if p.ID == n.ID {
			return p, nil
		}
	}
	return fleetNodePublic{ID: n.ID, Name: n.Name, URL: n.URL, HasAPIKey: true, Role: n.Role}, nil
}

func (fm *fleetManager) Delete(id string) error {
	fm.mu.Lock()
	defer fm.mu.Unlock()
	for i, n := range fm.nodes {
		if n.ID == id {
			fm.nodes = append(fm.nodes[:i], fm.nodes[i+1:]...)
			return fm.saveLocked()
		}
	}
	return errors.New("fleet node not found")
}

func (fm *fleetManager) ClearAll() {
	fm.mu.Lock()
	fm.nodes = []fleetNode{}
	_ = os.Remove(fm.cfgPath)
	fm.mu.Unlock()
}

func (fm *fleetManager) remoteCall(n fleetNode, method, path string, body any) (map[string]any, int64, error) {
	var rdr *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	} else {
		rdr = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(method, n.URL+path, rdr)
	if err != nil {
		return nil, -1, err
	}
	req.Header.Set("Authorization", "Bearer "+n.APIKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	start := time.Now()
	resp, err := fm.client.Do(req)
	ms := time.Since(start).Milliseconds()
	if ms < 1 {
		ms = 1
	}
	if err != nil {
		return nil, -1, err
	}
	defer resp.Body.Close()
	var parsed map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&parsed)
	if resp.StatusCode >= 400 {
		msg := fmt.Sprintf("HTTP %d", resp.StatusCode)
		if e, ok := parsed["error"].(string); ok && e != "" {
			msg = e
		}
		return parsed, ms, errors.New(msg)
	}
	return parsed, ms, nil
}

func (fm *fleetManager) ProbeNode(id string) error {
	fm.mu.RLock()
	var target *fleetNode
	for i := range fm.nodes {
		if fm.nodes[i].ID == id {
			cp := fm.nodes[i]
			target = &cp
			break
		}
	}
	fm.mu.RUnlock()
	if target == nil {
		return errors.New("fleet node not found")
	}

	ov, ms, err := fm.remoteCall(*target, "GET", "/api/overview", nil)
	nowStr := time.Now().Format("15:04:05")

	var onUsers, totUsers int
	if err == nil {
		if tp, _, terr := fm.remoteCall(*target, "GET", "/api/topology", nil); terr == nil {
			if v, ok := tp["online_users"].(float64); ok {
				onUsers = int(v)
			}
			if v, ok := tp["total_users"].(float64); ok {
				totUsers = int(v)
			}
		}
	}

	fm.mu.Lock()
	for i := range fm.nodes {
		if fm.nodes[i].ID == id {
			fm.nodes[i].LastProbeAt = nowStr
			if err != nil {
				fm.nodes[i].Online = false
				fm.nodes[i].LatencyMS = -1
				fm.nodes[i].LastErr = err.Error()
			} else {
				fm.nodes[i].Online = true
				fm.nodes[i].LatencyMS = ms
				fm.nodes[i].LastErr = ""
				fm.nodes[i].Version, _ = ov["version"].(string)
				fm.nodes[i].State, _ = ov["state"].(string)
				fm.nodes[i].ExitMode, _ = ov["exit_mode"].(string)
				fm.nodes[i].TorExitIP, _ = ov["tor_exit_ip"].(string)
				fm.nodes[i].OnlineUsers = onUsers
				fm.nodes[i].TotalUsers = totUsers
			}
			_ = fm.saveLocked()
			break
		}
	}
	fm.mu.Unlock()
	return err
}

func (fm *fleetManager) ProbeAll() {
	fm.mu.RLock()
	ids := make([]string, 0, len(fm.nodes))
	for _, n := range fm.nodes {
		ids = append(ids, n.ID)
	}
	fm.mu.RUnlock()
	var wg sync.WaitGroup
	for _, id := range ids {
		wg.Add(1)
		go func(nid string) {
			defer wg.Done()
			_ = fm.ProbeNode(nid)
		}(id)
	}
	wg.Wait()
}

func (fm *fleetManager) RemoteAction(id, action string) (map[string]any, error) {
	fm.mu.RLock()
	var target *fleetNode
	for i := range fm.nodes {
		if fm.nodes[i].ID == id {
			cp := fm.nodes[i]
			target = &cp
			break
		}
	}
	fm.mu.RUnlock()
	if target == nil {
		return nil, errors.New("fleet node not found")
	}
	switch action {
	case "rotate_tor":
		res, _, err := fm.remoteCall(*target, "POST", "/api/chains/rotate", map[string]any{})
		if err == nil {
			go fm.ProbeNode(id)
		}
		return res, err
	case "panic":
		res, _, err := fm.remoteCall(*target, "POST", "/api/panic", map[string]any{})
		if err == nil {
			go fm.ProbeNode(id)
		}
		return res, err
	case "probe":
		err := fm.ProbeNode(id)
		return map[string]any{"ok": err == nil}, err
	default:
		return nil, errors.New("unsupported fleet action")
	}
}

func (s *webServer) registerFleetRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/fleet", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, map[string]any{"nodes": s.fleet.ListPublic()})
	}))

	mux.HandleFunc("POST /api/fleet/add", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Name    string `json:"name"`
			URL     string `json:"url"`
			APIKey  string `json:"api_key"`
			Role    string `json:"role"`
			Country string `json:"country"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		n, err := s.fleet.Add(req.Name, req.URL, req.APIKey, req.Role, req.Country)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "fleet_add", "ok", n.Name+" ("+n.URL+")")
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "node": n})
	}))

	mux.HandleFunc("POST /api/fleet/probe", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID string `json:"id"`
		}
		_ = readJSONBody(r, &req)
		if strings.TrimSpace(req.ID) != "" {
			_ = s.fleet.ProbeNode(strings.TrimSpace(req.ID))
		} else {
			s.fleet.ProbeAll()
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "nodes": s.fleet.ListPublic()})
	}))

	mux.HandleFunc("POST /api/fleet/action", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID     string `json:"id"`
			Action string `json:"action"`
		}
		if err := readJSONBody(r, &req); err != nil || strings.TrimSpace(req.ID) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		res, err := s.fleet.RemoteAction(strings.TrimSpace(req.ID), strings.TrimSpace(req.Action))
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "fleet_"+req.Action, "ok", req.ID)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "result": res, "nodes": s.fleet.ListPublic()})
	}))

	mux.HandleFunc("POST /api/fleet/delete", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID string `json:"id"`
		}
		if err := readJSONBody(r, &req); err != nil || strings.TrimSpace(req.ID) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "id required"})
			return
		}
		if err := s.fleet.Delete(strings.TrimSpace(req.ID)); err != nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "fleet_delete", "warn", req.ID)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))
}
