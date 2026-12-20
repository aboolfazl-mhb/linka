package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type tgBotConfig struct {
	Enabled         bool    `json:"enabled"`
	BotToken        string  `json:"bot_token,omitempty"`
	AdminChatIDs    []int64 `json:"admin_chat_ids"`
	AllowUserPortal bool    `json:"allow_user_portal"`
	PublicPanelURL  string  `json:"public_panel_url,omitempty"`
}

type tgBotStatusDTO struct {
	Enabled         bool    `json:"enabled"`
	HasToken        bool    `json:"has_token"`
	BotUsername     string  `json:"bot_username,omitempty"`
	AdminChatIDs    []int64 `json:"admin_chat_ids"`
	AllowUserPortal bool    `json:"allow_user_portal"`
	PublicPanelURL  string  `json:"public_panel_url,omitempty"`
	CommandsHandled int64   `json:"commands_handled"`
	LastErr         string  `json:"last_err,omitempty"`
}

type tgBotManager struct {
	mu       sync.RWMutex
	cfgPath  string
	cfg      tgBotConfig
	srv      *webServer
	botUser  string
	handled  int64
	lastErr  string
	offset   int64
	stopCh   chan struct{}
	once     sync.Once
}

func newTGBotManager(dir string, srv *webServer) *tgBotManager {
	tm := &tgBotManager{
		cfgPath: filepath.Join(filepath.Dir(dir), "tgbot.json"),
		srv:     srv,
		stopCh:  make(chan struct{}),
		cfg: tgBotConfig{
			AllowUserPortal: true,
			AdminChatIDs:    []int64{},
		},
	}
	var loaded tgBotConfig
	if readJSON(tm.cfgPath, &loaded) == nil {
		if loaded.AdminChatIDs == nil {
			loaded.AdminChatIDs = []int64{}
		}
		tm.cfg = loaded
	}
	tm.startPoller()
	return tm
}

func (tm *tgBotManager) Close() {
	tm.once.Do(func() { close(tm.stopCh) })
}

func (tm *tgBotManager) httpClient(timeout time.Duration) *http.Client {
	tr := &http.Transport{DisableKeepAlives: true}
	// Route Telegram API via local VPN proxy if available (anti-censorship)
	if c, err := net.DialTimeout("tcp", "127.0.0.1:17890", 300*time.Millisecond); err == nil {
		_ = c.Close()
		if u, err := url.Parse("http://127.0.0.1:17890"); err == nil {
			tr.Proxy = http.ProxyURL(u)
		}
	}
	return &http.Client{Timeout: timeout, Transport: tr}
}

func (tm *tgBotManager) apiCall(token, method string, payload any, timeout time.Duration) (map[string]any, error) {
	if token == "" {
		return nil, errors.New("bot token not configured")
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", fmt.Sprintf("https://api.telegram.org/bot%s/%s", token, method), bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := tm.httpClient(timeout).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if ok, _ := out["ok"].(bool); !ok {
		desc, _ := out["description"].(string)
		if desc == "" {
			desc = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return out, errors.New(desc)
	}
	return out, nil
}

func (tm *tgBotManager) SendDocument(chatID int64, filename string, data []byte, caption string) error {
	tm.mu.RLock()
	tok := tm.cfg.BotToken
	tm.mu.RUnlock()
	if tok == "" {
		return errors.New("telegram bot token not configured")
	}
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("chat_id", strconv.FormatInt(chatID, 10))
	if caption != "" {
		_ = mw.WriteField("caption", caption)
	}
	fw, err := mw.CreateFormFile("document", filename)
	if err != nil {
		return err
	}
	_, _ = fw.Write(data)
	_ = mw.Close()

	req, err := http.NewRequest("POST", fmt.Sprintf("https://api.telegram.org/bot%s/sendDocument", tok), &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := tm.httpClient(25 * time.Second).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("telegram sendDocument HTTP %d", resp.StatusCode)
	}
	return nil
}

func (tm *tgBotManager) TestBot() (string, error) {
	tm.mu.RLock()
	tok := tm.cfg.BotToken
	tm.mu.RUnlock()
	res, err := tm.apiCall(tok, "getMe", map[string]any{}, 10*time.Second)
	if err != nil {
		tm.mu.Lock()
		tm.lastErr = err.Error()
		tm.mu.Unlock()
		return "", err
	}
	uname := ""
	if r, ok := res["result"].(map[string]any); ok {
		uname, _ = r["username"].(string)
	}
	tm.mu.Lock()
	tm.botUser = uname
	tm.lastErr = ""
	tm.mu.Unlock()
	return uname, nil
}

func (tm *tgBotManager) isAdmin(chatID int64) bool {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	for _, id := range tm.cfg.AdminChatIDs {
		if id == chatID {
			return true
		}
	}
	return false
}

func (tm *tgBotManager) handleCommand(chatID int64, text string) string {
	text = strings.TrimSpace(text)
	parts := strings.Fields(text)
	if len(parts) == 0 {
		return ""
	}
	cmd := strings.ToLower(strings.Split(parts[0], "@")[0])
	arg := ""
	if len(parts) > 1 {
		arg = strings.TrimSpace(parts[1])
	}

	// User Self-Service Portal command (does not require admin)
	if cmd == "/my" {
		tm.mu.RLock()
		allow := tm.cfg.AllowUserPortal
		pubURL := strings.TrimRight(tm.cfg.PublicPanelURL, "/")
		tm.mu.RUnlock()
		if !allow {
			return "پورتال کاربران در ربات غیرفعال است."
		}
		if arg == "" {
			return "استفاده: /my <PORTAL_TOKEN>"
		}
		if tm.srv != nil && tm.srv.portal != nil {
			info, err := tm.srv.portal.LookupByToken(arg)
			if err != nil {
				return "توکن نامعتبر است."
			}
			link := ""
			if pubURL != "" {
				link = fmt.Sprintf("\n🔗 پورتال: %s/u/%s", pubURL, arg)
			}
			quota := "نامحدود"
			if info.QuotaGB > 0 {
				quota = fmt.Sprintf("%.2f / %.2f GB", info.UsedGB, info.QuotaGB)
			}
			exp := info.ExpiresAt
			if exp == "" {
				exp = "نامحدود"
			}
			return fmt.Sprintf("👤 کاربر: %s\nوضعیت: %s\nخروجی: %s\nحجم مصرفی: %s\nانقضا: %s%s",
				info.ClientName, info.Status, info.ExitLabel, quota, exp, link)
		}
		return "سرویس پورتال در دسترس نیست."
	}

	if !tm.isAdmin(chatID) {
		return fmt.Sprintf("⛔ دسترسی غیرمجاز.\nChat ID شما: `%d`\n(این عدد را در Admin Chat IDs پنل LINKA اضافه کنید)", chatID)
	}

	tm.mu.Lock()
	tm.handled++
	tm.mu.Unlock()

	switch cmd {
	case "/start", "/help":
		return "🛡 LINKA Ops Bot\n\n/status — وضعیت لحظه‌ای سرور و Tor\n/users — لیست کاربران Access Server\n/rotate — تعویض آنی IP تور\n/heal — ترمیم خودکار زنجیره VPN\n/ban <IP> — مسدودسازی آنی IP\n/panic — قطع اضطراری کامل\n/my <token> — استعلام وضعیت کاربر"
	case "/status":
		if tm.srv == nil {
			return "server unavailable"
		}
		ov := tm.srv.buildOverview()
		return fmt.Sprintf("📡 LINKA v%v\nState: %v\nExit Mode: %v\nActive: %v\nTor Exit IP: %v (Bootstrap %v%%)\nProfiles: %v",
			ov["version"], ov["state"], ov["exit_mode"], ov["active_title"], ov["tor_exit_ip"], ov["tor_bootstrap"], ov["counts"].(map[string]int)["profiles"])
	case "/rotate":
		if tm.srv == nil || tm.srv.tor == nil || !tm.srv.tor.Status().Running {
			return "Tor engine is not running."
		}
		if err := tm.srv.tor.NewCircuit(); err != nil {
			return "Rotate failed: " + err.Error()
		}
		time.Sleep(1500 * time.Millisecond)
		ip, isTor, _ := tm.srv.tor.CheckExitIP()
		return fmt.Sprintf("🧅 مدار جدید Tor ساخته شد!\nNew Exit IP: %s (IsTor: %t)", ip, isTor)
	case "/heal":
		if tm.srv == nil || tm.srv.chains == nil {
			return "Chain manager unavailable."
		}
		smp := read(tm.srv.dir, false)().(sample)
		ac := tm.srv.chains.FindByProfile(smp.active)
		if ac == nil {
			return "هیچ زنجیره فعالی متصل نیست."
		}
		healed, evs, _, err := tm.srv.chains.HealChain(ac.ID, tm.srv)
		if err != nil {
			return "Heal error: " + err.Error()
		}
		if !healed {
			return fmt.Sprintf("✅ همه Hopهای زنجیره «%s» سالم هستند.", ac.Name)
		}
		return fmt.Sprintf("🩺 زنجیره «%s» ترمیم شد: Hop%d (%s -> %s · %dms)", ac.Name, evs[0].HopIndex, evs[0].OldHop, evs[0].NewHop, evs[0].NewPingMS)
	case "/ban":
		if arg == "" || tm.srv == nil || tm.srv.fw == nil {
			return "استفاده: /ban 1.2.3.4"
		}
		if err := tm.srv.fw.Ban(arg, "Telegram Ops Bot", "telegram"); err != nil {
			return "Ban error: " + err.Error()
		}
		return "🚫 IP مسدود شد: " + arg
	case "/panic":
		if tm.srv != nil {
			_, _ = tm.srv.execSelf("", "disconnect")
			if tm.srv.tor != nil {
				tm.srv.tor.Stop()
			}
		}
		return "🚨 قطع اضطراری (Panic) انجام شد: VPN و Tor متوقف شدند."
	case "/users":
		if db == nil {
			return "Database unavailable."
		}
		srvs, _ := accessList(db)
		var b strings.Builder
		b.WriteString("👥 Access Server Users:\n")
		for _, sv := range srvs {
			cls, _ := accessClients(db, sv.ID)
			book := readServerActivity(sv.ID)
			for _, cl := range cls {
				act := book.Clients[cl.ID]
				st := "⚪"
				if strings.EqualFold(act.State, "ONLINE") {
					st = "🟢"
				}
				fmt.Fprintf(&b, "%s %s (%s · %s) ↓%s\n", st, cl.Name, sv.Name, cl.IP, usageSize(act.Total.Down))
			}
		}
		return b.String()
	default:
		return "دستور ناشناخته. از /help استفاده کنید."
	}
}

func (tm *tgBotManager) startPoller() {
	go func() {
		for {
			tm.mu.RLock()
			en := tm.cfg.Enabled
			tok := tm.cfg.BotToken
			off := tm.offset
			tm.mu.RUnlock()

			if !en || tok == "" {
				select {
				case <-tm.stopCh:
					return
				case <-time.After(4 * time.Second):
					continue
				}
			}

			res, err := tm.apiCall(tok, "getUpdates", map[string]any{
				"offset":  off,
				"timeout": 15,
			}, 22*time.Second)
			if err != nil {
				tm.mu.Lock()
				tm.lastErr = err.Error()
				tm.mu.Unlock()
				select {
				case <-tm.stopCh:
					return
				case <-time.After(5 * time.Second):
					continue
				}
			}
			tm.mu.Lock()
			tm.lastErr = ""
			tm.mu.Unlock()

			if list, ok := res["result"].([]any); ok {
				for _, item := range list {
					m, ok := item.(map[string]any)
					if !ok {
						continue
					}
					if uid, ok := m["update_id"].(float64); ok {
						tm.mu.Lock()
						tm.offset = int64(uid) + 1
						tm.mu.Unlock()
					}
					msg, ok := m["message"].(map[string]any)
					if !ok {
						continue
					}
					txt, _ := msg["text"].(string)
					chat, ok := msg["chat"].(map[string]any)
					if !ok || txt == "" {
						continue
					}
					cidF, _ := chat["id"].(float64)
					cid := int64(cidF)
					if reply := tm.handleCommand(cid, txt); reply != "" {
						_, _ = tm.apiCall(tok, "sendMessage", map[string]any{
							"chat_id": cid,
							"text":    reply,
						}, 10*time.Second)
					}
				}
			}
		}
	}()
}

func (tm *tgBotManager) Save(next tgBotConfig) error {
	tm.mu.Lock()
	if strings.TrimSpace(next.BotToken) == "" {
		next.BotToken = tm.cfg.BotToken
	}
	if next.AdminChatIDs == nil {
		next.AdminChatIDs = []int64{}
	}
	tm.cfg = next
	err := writeJSON(tm.cfgPath, tm.cfg)
	_ = os.Chmod(tm.cfgPath, 0600)
	tm.mu.Unlock()
	return err
}

func (tm *tgBotManager) Status() tgBotStatusDTO {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	return tgBotStatusDTO{
		Enabled:         tm.cfg.Enabled,
		HasToken:        tm.cfg.BotToken != "",
		BotUsername:     tm.botUser,
		AdminChatIDs:    append([]int64{}, tm.cfg.AdminChatIDs...),
		AllowUserPortal: tm.cfg.AllowUserPortal,
		PublicPanelURL:  tm.cfg.PublicPanelURL,
		CommandsHandled: tm.handled,
		LastErr:         tm.lastErr,
	}
}

func (s *webServer) registerTGBotRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/tgbot", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, s.tgbot.Status())
	}))

	mux.HandleFunc("POST /api/tgbot/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Enabled         bool   `json:"enabled"`
			BotToken        string `json:"bot_token"`
			AdminChatIDs    string `json:"admin_chat_ids"` // comma-separated
			AllowUserPortal bool   `json:"allow_user_portal"`
			PublicPanelURL  string `json:"public_panel_url"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		ids := []int64{}
		for _, tok := range strings.Split(req.AdminChatIDs, ",") {
			if v, err := strconv.ParseInt(strings.TrimSpace(tok), 10, 64); err == nil && v != 0 {
				ids = append(ids, v)
			}
		}
		err := s.tgbot.Save(tgBotConfig{
			Enabled:         req.Enabled,
			BotToken:        strings.TrimSpace(req.BotToken),
			AdminChatIDs:    ids,
			AllowUserPortal: req.AllowUserPortal,
			PublicPanelURL:  strings.TrimSpace(req.PublicPanelURL),
		})
		if err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "tgbot_save", "ok", fmt.Sprintf("enabled=%t admins=%d", req.Enabled, len(ids)))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "status": s.tgbot.Status()})
	}))

	mux.HandleFunc("POST /api/tgbot/test", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		u, err := s.tgbot.TestBot()
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "username": u})
	}))
}
