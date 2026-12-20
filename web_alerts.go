package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type alertsConfig struct {
	Enabled       bool   `json:"enabled"`
	TelegramToken string `json:"telegram_token,omitempty"`
	TelegramChat  string `json:"telegram_chat,omitempty"`
	WebhookURL    string `json:"webhook_url,omitempty"`
	GotifyURL     string `json:"gotify_url,omitempty"`
	GotifyToken   string `json:"gotify_token,omitempty"`
	OnPanic       bool   `json:"on_panic"`
	OnBruteForce  bool   `json:"on_brute_force"`
	OnVPNChange   bool   `json:"on_vpn_change"`
	OnSiteChange  bool   `json:"on_site_change"`
}

type alertManager struct {
	mu   sync.RWMutex
	path string
	cfg  alertsConfig
}

func newAlertManager(dir string) *alertManager {
	am := &alertManager{
		path: filepath.Join(filepath.Dir(dir), "alerts.json"),
		cfg:  alertsConfig{OnPanic: true, OnBruteForce: true, OnVPNChange: true},
	}
	_ = readJSON(am.path, &am.cfg)
	return am
}

func (am *alertManager) GetPublic() map[string]any {
	am.mu.RLock()
	c := am.cfg
	am.mu.RUnlock()
	return map[string]any{
		"enabled":            c.Enabled,
		"telegram_chat":      c.TelegramChat,
		"has_telegram_token": c.TelegramToken != "",
		"webhook_url":        c.WebhookURL,
		"gotify_url":         c.GotifyURL,
		"has_gotify_token":   c.GotifyToken != "",
		"on_panic":           c.OnPanic,
		"on_brute_force":     c.OnBruteForce,
		"on_vpn_change":      c.OnVPNChange,
		"on_site_change":     c.OnSiteChange,
	}
}

func (am *alertManager) Save(upd alertsConfig) error {
	am.mu.Lock()
	defer am.mu.Unlock()
	next := am.cfg
	next.Enabled = upd.Enabled
	next.TelegramChat = strings.TrimSpace(upd.TelegramChat)
	if strings.TrimSpace(upd.TelegramToken) != "" {
		if upd.TelegramToken == "-" {
			next.TelegramToken = ""
		} else {
			next.TelegramToken = strings.TrimSpace(upd.TelegramToken)
		}
	}
	next.WebhookURL = strings.TrimSpace(upd.WebhookURL)
	next.GotifyURL = strings.TrimRight(strings.TrimSpace(upd.GotifyURL), "/")
	if strings.TrimSpace(upd.GotifyToken) != "" {
		if upd.GotifyToken == "-" {
			next.GotifyToken = ""
		} else {
			next.GotifyToken = strings.TrimSpace(upd.GotifyToken)
		}
	}
	next.OnPanic = upd.OnPanic
	next.OnBruteForce = upd.OnBruteForce
	next.OnVPNChange = upd.OnVPNChange
	next.OnSiteChange = upd.OnSiteChange

	if err := writeJSON(am.path, next); err != nil {
		return err
	}
	am.cfg = next
	return nil
}

func (am *alertManager) shouldFire(kind string) bool {
	am.mu.RLock()
	c := am.cfg
	am.mu.RUnlock()
	if !c.Enabled {
		return false
	}
	switch kind {
	case "panic":
		return c.OnPanic
	case "brute_force":
		return c.OnBruteForce
	case "vpn":
		return c.OnVPNChange
	case "site":
		return c.OnSiteChange
	default:
		return true
	}
}

func (am *alertManager) SendSync(title, body string) map[string]string {
	am.mu.RLock()
	c := am.cfg
	am.mu.RUnlock()

	results := map[string]string{}
	client := &http.Client{Timeout: 6 * time.Second}
	text := fmt.Sprintf("[LINKA] %s\n%s\n%s", title, body, time.Now().UTC().Format("2006-01-02 15:04:05 UTC"))

	if c.TelegramToken != "" && c.TelegramChat != "" {
		endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", url.PathEscape(c.TelegramToken))
		payload, _ := json.Marshal(map[string]string{"chat_id": c.TelegramChat, "text": text})
		resp, err := client.Post(endpoint, "application/json", bytes.NewReader(payload))
		if err != nil {
			results["telegram"] = "error: " + err.Error()
		} else {
			resp.Body.Close()
			if resp.StatusCode/100 == 2 {
				results["telegram"] = "ok"
			} else {
				results["telegram"] = fmt.Sprintf("http %d", resp.StatusCode)
			}
		}
	}

	if c.WebhookURL != "" {
		payload, _ := json.Marshal(map[string]any{
			"source":  "linka",
			"title":   title,
			"message": body,
			"at":      time.Now().UTC().Format(time.RFC3339),
		})
		resp, err := client.Post(c.WebhookURL, "application/json", bytes.NewReader(payload))
		if err != nil {
			results["webhook"] = "error: " + err.Error()
		} else {
			resp.Body.Close()
			if resp.StatusCode/100 == 2 {
				results["webhook"] = "ok"
			} else {
				results["webhook"] = fmt.Sprintf("http %d", resp.StatusCode)
			}
		}
	}

	if c.GotifyURL != "" && c.GotifyToken != "" {
		endpoint := c.GotifyURL + "/message?token=" + url.QueryEscape(c.GotifyToken)
		payload, _ := json.Marshal(map[string]any{"title": "LINKA · " + title, "message": body, "priority": 6})
		resp, err := client.Post(endpoint, "application/json", bytes.NewReader(payload))
		if err != nil {
			results["gotify"] = "error: " + err.Error()
		} else {
			resp.Body.Close()
			if resp.StatusCode/100 == 2 {
				results["gotify"] = "ok"
			} else {
				results["gotify"] = fmt.Sprintf("http %d", resp.StatusCode)
			}
		}
	}

	return results
}

func (am *alertManager) NotifyAsync(kind, title, body string) {
	if am == nil || !am.shouldFire(kind) {
		return
	}
	go func() {
		_ = am.SendSync(title, body)
	}()
}

func (s *webServer) registerAlertRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/alerts", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, s.alerts.GetPublic())
	}))

	mux.HandleFunc("POST /api/alerts/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req alertsConfig
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if err := s.alerts.Save(req); err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "alerts_save", "ok", fmt.Sprintf("enabled=%t", req.Enabled))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "config": s.alerts.GetPublic()})
	}))

	mux.HandleFunc("POST /api/alerts/test", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		res := s.alerts.SendSync("Test Notification", "Alert pipeline verified by "+sess.Username)
		if len(res) == 0 {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "configure at least one channel (Telegram, Webhook, or Gotify) first"})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "alerts_test", "ok", fmt.Sprintf("%v", res))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "results": res})
	}))
}
