package main

import (
	"errors"
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type clientPlan struct {
	ClientKey      string  `json:"client_key"` // "<serverID>:<clientID>"
	Token          string  `json:"token"`
	QuotaGB        float64 `json:"quota_gb"`   // 0 = unlimited
	ExpiresAt      string  `json:"expires_at"` // YYYY-MM-DD or ""
	AutoDisable    bool    `json:"auto_disable"`
	Note           string  `json:"note,omitempty"`
	DisabledByPlan bool    `json:"disabled_by_plan,omitempty"`
}

type portalClientInfo struct {
	ClientKey  string  `json:"client_key"`
	ServerID   int64   `json:"server_id"`
	ClientID   int64   `json:"client_id"`
	ServerName string  `json:"server_name"`
	Protocol   string  `json:"protocol"`
	ClientName string  `json:"client_name"`
	IP         string  `json:"ip"`
	Status     string  `json:"status"`
	ExitLabel  string  `json:"exit_label"`
	UsedGB     float64 `json:"used_gb"`
	QuotaGB    float64 `json:"quota_gb"`
	ExpiresAt  string  `json:"expires_at"`
	Expired    bool    `json:"expired"`
	Exceeded   bool    `json:"exceeded"`
	Token      string  `json:"token"`
	AutoDis    bool    `json:"auto_disable"`
	Note       string  `json:"note"`
}

type portalManager struct {
	mu      sync.RWMutex
	cfgPath string
	plans   map[string]clientPlan
	srv     *webServer
	stopCh  chan struct{}
	once    sync.Once
}

func newPortalManager(dir string, srv *webServer) *portalManager {
	pm := &portalManager{
		cfgPath: filepath.Join(filepath.Dir(dir), "plans.json"),
		plans:   map[string]clientPlan{},
		srv:     srv,
		stopCh:  make(chan struct{}),
	}
	var loaded map[string]clientPlan
	if readJSON(pm.cfgPath, &loaded) == nil && loaded != nil {
		pm.plans = loaded
	}
	pm.startEnforcer()
	return pm
}

func (pm *portalManager) Close() {
	pm.once.Do(func() { close(pm.stopCh) })
}

func (pm *portalManager) saveLocked() error {
	if err := writeJSON(pm.cfgPath, pm.plans); err != nil {
		return err
	}
	_ = os.Chmod(pm.cfgPath, 0600)
	return nil
}

func (pm *portalManager) ensurePlanLocked(key string) clientPlan {
	p, ok := pm.plans[key]
	if !ok || p.Token == "" {
		p.ClientKey = key
		p.Token = randomHex(12)
		p.AutoDisable = true
		pm.plans[key] = p
		_ = pm.saveLocked()
	}
	return p
}

func (pm *portalManager) SavePlan(serverID, clientID int64, quotaGB float64, expiresAt string, autoDisable bool, note string) (clientPlan, error) {
	if serverID <= 0 || clientID <= 0 {
		return clientPlan{}, errors.New("invalid server or client id")
	}
	expiresAt = strings.TrimSpace(expiresAt)
	if expiresAt != "" {
		if _, err := time.Parse("2006-01-02", expiresAt); err != nil {
			return clientPlan{}, errors.New("expires_at must be YYYY-MM-DD")
		}
	}
	if quotaGB < 0 {
		quotaGB = 0
	}
	key := fmt.Sprintf("%d:%d", serverID, clientID)
	pm.mu.Lock()
	p := pm.ensurePlanLocked(key)
	p.QuotaGB = quotaGB
	p.ExpiresAt = expiresAt
	p.AutoDisable = autoDisable
	p.Note = strings.TrimSpace(note)
	p.DisabledByPlan = false
	pm.plans[key] = p
	err := pm.saveLocked()
	pm.mu.Unlock()
	return p, err
}

func (pm *portalManager) RegenToken(serverID, clientID int64) (string, error) {
	key := fmt.Sprintf("%d:%d", serverID, clientID)
	pm.mu.Lock()
	p := pm.ensurePlanLocked(key)
	p.Token = randomHex(12)
	pm.plans[key] = p
	err := pm.saveLocked()
	pm.mu.Unlock()
	return p.Token, err
}

func (pm *portalManager) ListAll() []portalClientInfo {
	out := []portalClientInfo{}
	if db == nil {
		return out
	}
	srvs, err := accessList(db)
	if err != nil {
		return out
	}
	now := time.Now()
	for _, sv := range srvs {
		cls, _ := accessClients(db, sv.ID)
		book := readServerActivity(sv.ID)
		for _, cl := range cls {
			key := fmt.Sprintf("%d:%d", sv.ID, cl.ID)
			pm.mu.Lock()
			p := pm.ensurePlanLocked(key)
			pm.mu.Unlock()

			act := book.Clients[cl.ID]
			usedGB := float64(act.Total.Down+act.Total.Up) / (1024.0 * 1024.0 * 1024.0)
			expired := false
			if p.ExpiresAt != "" {
				if t, err := time.Parse("2006-01-02", p.ExpiresAt); err == nil && now.After(t.Add(24*time.Hour)) {
					expired = true
				}
			}
			exceeded := p.QuotaGB > 0 && usedGB >= p.QuotaGB
			status := "OFFLINE"
			if strings.EqualFold(act.State, "ONLINE") {
				status = "ONLINE"
			}
			if expired {
				status = "EXPIRED"
			} else if exceeded {
				status = "QUOTA_EXCEEDED"
			}
			exLabel := cl.Exit
			if exLabel == "" {
				exLabel = "LAN only"
			} else if exLabel == directExit {
				exLabel = "Direct IPv4"
			} else if exLabel == "tor-exit" {
				exLabel = "VPN → Tor"
			} else if strings.HasPrefix(exLabel, "chain-") && pm.srv != nil && pm.srv.chains != nil {
				if ch := pm.srv.chains.FindByProfile(exLabel); ch != nil {
					exLabel = ch.Name
					if ch.EndWithTor {
						exLabel += " → Tor"
					}
				}
			}
			out = append(out, portalClientInfo{
				ClientKey:  key,
				ServerID:   sv.ID,
				ClientID:   cl.ID,
				ServerName: sv.Name,
				Protocol:   sv.Protocol,
				ClientName: cl.Name,
				IP:         cl.IP,
				Status:     status,
				ExitLabel:  exLabel,
				UsedGB:     usedGB,
				QuotaGB:    p.QuotaGB,
				ExpiresAt:  p.ExpiresAt,
				Expired:    expired,
				Exceeded:   exceeded,
				Token:      p.Token,
				AutoDis:    p.AutoDisable,
				Note:       p.Note,
			})
		}
	}
	return out
}

func (pm *portalManager) LookupByToken(token string) (portalClientInfo, error) {
	token = strings.TrimSpace(token)
	if len(token) < 12 {
		return portalClientInfo{}, errors.New("invalid token")
	}
	for _, info := range pm.ListAll() {
		if info.Token == token {
			return info, nil
		}
	}
	return portalClientInfo{}, errors.New("portal token not found")
}

func (pm *portalManager) startEnforcer() {
	go func() {
		t := time.NewTicker(60 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-pm.stopCh:
				return
			case <-t.C:
				if db == nil {
					continue
				}
				for _, info := range pm.ListAll() {
					if !info.AutoDis || (!info.Expired && !info.Exceeded) {
						continue
					}
					pm.mu.Lock()
					p := pm.plans[info.ClientKey]
					already := p.DisabledByPlan
					if !already {
						p.DisabledByPlan = true
						pm.plans[info.ClientKey] = p
						_ = pm.saveLocked()
					}
					pm.mu.Unlock()
					if !already {
						_, _ = db.Exec("INSERT INTO device_policy(client,disabled) VALUES(?,1) ON CONFLICT(client) DO UPDATE SET disabled=1", info.ClientID)
						if pm.srv != nil && pm.srv.alerts != nil {
							pm.srv.alerts.NotifyAsync("plan_limit", "User Plan Limit Reached", fmt.Sprintf("Client %s (%s) auto-disabled: %s", info.ClientName, info.ServerName, info.Status))
						}
					}
				}
			}
		}
	}()
}

func (s *webServer) registerPortalRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/plans", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, map[string]any{"plans": s.portal.ListAll()})
	}))

	mux.HandleFunc("POST /api/plans/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ServerID    int64   `json:"server_id"`
			ClientID    int64   `json:"client_id"`
			QuotaGB     float64 `json:"quota_gb"`
			ExpiresAt   string  `json:"expires_at"`
			AutoDisable bool    `json:"auto_disable"`
			Note        string  `json:"note"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		p, err := s.portal.SavePlan(req.ServerID, req.ClientID, req.QuotaGB, req.ExpiresAt, req.AutoDisable, req.Note)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "plan_save", "ok", fmt.Sprintf("%s quota=%.2fGB exp=%s", p.ClientKey, p.QuotaGB, p.ExpiresAt))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "plan": p})
	}))

	mux.HandleFunc("POST /api/plans/regen-token", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ServerID int64 `json:"server_id"`
			ClientID int64 `json:"client_id"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		tok, err := s.portal.RegenToken(req.ServerID, req.ClientID)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "token": tok})
	}))

	// Public User Self-Service Portal (zero admin access, strictly scoped to token)
	mux.HandleFunc("GET /u/{token}", func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimSpace(r.PathValue("token"))
		info, err := s.portal.LookupByToken(tok)
		if err != nil {
			http.Error(w, "404 Invalid or revoked portal link", http.StatusNotFound)
			return
		}
		pct := 0.0
		quotaTxt := "نامحدود"
		if info.QuotaGB > 0 {
			pct = (info.UsedGB / info.QuotaGB) * 100
			if pct > 100 {
				pct = 100
			}
			quotaTxt = fmt.Sprintf("%.2f / %.2f GB (%.0f%%)", info.UsedGB, info.QuotaGB, pct)
		}
		expTxt := info.ExpiresAt
		if expTxt == "" {
			expTxt = "نامحدود"
		}
		stColor := "#94a3b8"
		if info.Status == "ONLINE" {
			stColor = "#10b981"
		} else if info.Expired || info.Exceeded {
			stColor = "#ef4444"
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprintf(w, `<!doctype html><html lang="fa" dir="rtl"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>LINKA User Portal</title>
<style>body{margin:0;background:#0b1120;color:#e2e8f0;font-family:system-ui,-apple-system,sans-serif;display:flex;align-items:center;justify-content:center;min-height:100vh;padding:16px}
.card{background:#111827;border:1px solid #1f2937;border-radius:14px;max-width:460px;width:100%%;padding:24px;box-shadow:0 20px 50px rgba(0,0,0,.4)}
.row{display:flex;justify-content:space-between;padding:8px 0;border-bottom:1px solid #1f2937;font-size:14px}.muted{color:#94a3b8}
.bar{height:8px;background:#1f2937;border-radius:99px;overflow:hidden;margin:12px 0}.fill{height:100%%;background:#38bdf8;width:%.1f%%}
.btn{display:inline-block;margin-top:14px;padding:10px 16px;background:#0ea5e9;color:#fff;text-decoration:none;border-radius:8px;font-weight:600;font-size:14px}
.pill{display:inline-block;padding:3px 10px;border-radius:99px;font-size:12px;font-weight:700;background:rgba(255,255,255,.06);color:%s}</style></head>
<body><div class="card">
<div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:14px"><h2 style="margin:0">👤 %s</h2><span class="pill">%s</span></div>
<div class="row"><span class="muted">سرور</span><span dir="ltr">%s (%s)</span></div>
<div class="row"><span class="muted">IP تونل</span><span dir="ltr">%s</span></div>
<div class="row"><span class="muted">مسیر خروج</span><span>%s</span></div>
<div class="row"><span class="muted">حجم مصرفی</span><span dir="ltr">%s</span></div>
<div class="row"><span class="muted">تاریخ انقضا</span><span dir="ltr">%s</span></div>
<div class="bar"><div class="fill"></div></div>
<div style="text-align:center"><a class="btn" href="/u/%s/config">⬇ دانلود فایل کانفیگ VPN</a></div>
</div></body></html>`,
			pct, stColor, html.EscapeString(info.ClientName), html.EscapeString(info.Status),
			html.EscapeString(info.ServerName), html.EscapeString(info.Protocol),
			html.EscapeString(info.IP), html.EscapeString(info.ExitLabel),
			html.EscapeString(quotaTxt), html.EscapeString(expTxt), html.EscapeString(tok))
	})

	mux.HandleFunc("GET /u/{token}/config", func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimSpace(r.PathValue("token"))
		info, err := s.portal.LookupByToken(tok)
		if err != nil || db == nil {
			http.Error(w, "404 Not found", http.StatusNotFound)
			return
		}
		if info.Expired || info.Exceeded {
			http.Error(w, "403 Plan expired or quota exceeded", http.StatusForbidden)
			return
		}
		servers, _ := accessList(db)
		var srv *accessServer
		for i := range servers {
			if servers[i].ID == info.ServerID {
				srv = &servers[i]
				break
			}
		}
		if srv == nil {
			http.Error(w, "404 Server missing", http.StatusNotFound)
			return
		}
		cls, _ := accessClients(db, srv.ID)
		var cli *reservation
		for i := range cls {
			if cls[i].ID == info.ClientID {
				cli = &cls[i]
				break
			}
		}
		if cli == nil {
			http.Error(w, "404 Client missing", http.StatusNotFound)
			return
		}
		host := strings.Split(r.Host, ":")[0]
		if host == "" {
			host = "127.0.0.1"
		}
		job := tcpJob{Action: "export", Server: *srv, Clients: cls, Client: cli.ID, Host: host}
		conf, err := job.invoke()
		if err != nil {
			http.Error(w, "Export failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		ext := ".ovpn"
		if strings.Contains(strings.ToLower(srv.Protocol), "wireguard") {
			ext = ".conf"
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-%s%s"`, srv.Name, cli.Name, ext))
		w.Header().Set("Content-Length", strconv.Itoa(len(conf)))
		_, _ = w.Write([]byte(conf))
	})
}
