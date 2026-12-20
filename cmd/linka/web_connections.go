package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type liveConnDTO struct {
	ID       string   `json:"id"`
	Host     string   `json:"host"`
	DstIP    string   `json:"dst_ip"`
	DstPort  string   `json:"dst_port"`
	SrcIP    string   `json:"src_ip"`
	Network  string   `json:"network"`
	Type     string   `json:"type"`
	Chains   []string `json:"chains"`
	Rule     string   `json:"rule"`
	Upload   int64    `json:"upload"`
	Download int64    `json:"download"`
	Start    string   `json:"start"`
}

func (s *webServer) clashAPIClient() (baseURL, secret string, err error) {
	var cfg apiConfig
	if readJSON(file(s.dir, "meter-api"), &cfg) != nil || cfg.Experimental.API.Address == "" {
		return "", "", errors.New("sing-box Clash API unavailable (connect VPN first)")
	}
	addr := strings.TrimSpace(cfg.Experimental.API.Address)
	if !strings.HasPrefix(addr, "http://") && !strings.HasPrefix(addr, "https://") {
		addr = "http://" + addr
	}
	return strings.TrimRight(addr, "/"), cfg.Experimental.API.Secret, nil
}

func (s *webServer) fetchLiveConnections() ([]liveConnDTO, int64, int64, error) {
	base, secret, err := s.clashAPIClient()
	if err != nil {
		return []liveConnDTO{}, 0, 0, err
	}
	req, err := http.NewRequest("GET", base+"/connections", nil)
	if err != nil {
		return nil, 0, 0, err
	}
	if secret != "" {
		req.Header.Set("Authorization", "Bearer "+secret)
	}
	cl := &http.Client{Timeout: 3 * time.Second}
	resp, err := cl.Do(req)
	if err != nil {
		return []liveConnDTO{}, 0, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return []liveConnDTO{}, 0, 0, fmt.Errorf("clash API HTTP %d", resp.StatusCode)
	}
	var raw struct {
		DownloadTotal int64 `json:"downloadTotal"`
		UploadTotal   int64 `json:"uploadTotal"`
		Connections   []struct {
			ID       string   `json:"id"`
			Upload   int64    `json:"upload"`
			Download int64    `json:"download"`
			Start    string   `json:"start"`
			Chains   []string `json:"chains"`
			Rule     string   `json:"rule"`
			Metadata struct {
				Network         string `json:"network"`
				Type            string `json:"type"`
				SourceIP        string `json:"sourceIP"`
				DestinationIP   string `json:"destinationIP"`
				DestinationPort string `json:"destinationPort"`
				Host            string `json:"host"`
			} `json:"metadata"`
		} `json:"connections"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return []liveConnDTO{}, 0, 0, err
	}
	out := make([]liveConnDTO, 0, len(raw.Connections))
	for _, c := range raw.Connections {
		host := c.Metadata.Host
		if host == "" {
			host = c.Metadata.DestinationIP
		}
		out = append(out, liveConnDTO{
			ID:       c.ID,
			Host:     host,
			DstIP:    c.Metadata.DestinationIP,
			DstPort:  c.Metadata.DestinationPort,
			SrcIP:    c.Metadata.SourceIP,
			Network:  strings.ToUpper(c.Metadata.Network),
			Type:     c.Metadata.Type,
			Chains:   c.Chains,
			Rule:     c.Rule,
			Upload:   c.Upload,
			Download: c.Download,
			Start:    c.Start,
		})
	}
	return out, raw.DownloadTotal, raw.UploadTotal, nil
}

func (s *webServer) killLiveConnection(id string) error {
	base, secret, err := s.clashAPIClient()
	if err != nil {
		return err
	}
	target := base + "/connections"
	if strings.TrimSpace(id) != "" && id != "all" {
		target += "/" + strings.TrimSpace(id)
	}
	req, err := http.NewRequest("DELETE", target, nil)
	if err != nil {
		return err
	}
	if secret != "" {
		req.Header.Set("Authorization", "Bearer "+secret)
	}
	cl := &http.Client{Timeout: 3 * time.Second}
	resp, err := cl.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("kill connection HTTP %d", resp.StatusCode)
	}
	return nil
}

func (s *webServer) registerConnectionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/connections", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		conns, dl, ul, err := s.fetchLiveConnections()
		errStr := ""
		if err != nil {
			errStr = err.Error()
		}
		writeJSONResp(w, http.StatusOK, map[string]any{
			"connections":    conns,
			"count":          len(conns),
			"download_total": dl,
			"upload_total":   ul,
			"error":          errStr,
		})
	}))

	mux.HandleFunc("POST /api/connections/kill", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID string `json:"id"` // specific connection ID or "all"
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if err := s.killLiveConnection(req.ID); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "conn_kill", "warn", req.ID)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/connections/block-domain", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Domain string `json:"domain"`
			ConnID string `json:"conn_id"`
		}
		if err := readJSONBody(r, &req); err != nil || strings.TrimSpace(req.Domain) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "domain required"})
			return
		}
		dom := strings.ToLower(strings.TrimSpace(req.Domain))
		cfg := loadSplitConfig(s.dir)
		exists := false
		for _, rl := range cfg.Rules {
			if strings.EqualFold(rl.Value, dom) && rl.Action == "block" {
				exists = true
				break
			}
		}
		if !exists {
			cfg.Rules = append(cfg.Rules, splitRule{
				ID:     randomHex(4),
				Kind:   "domain_suffix",
				Value:  dom,
				Action: "block",
				Note:   "Blocked from Live Connections Inspector",
			})
			_ = writeJSON(splitConfigPath(s.dir), cfg)
			_, _ = compileSplitOverlay(s.dir, cfg)
		}
		if req.ConnID != "" {
			_ = s.killLiveConnection(req.ConnID)
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "conn_block_domain", "warn", dom)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "domain": dom})
	}))
}
