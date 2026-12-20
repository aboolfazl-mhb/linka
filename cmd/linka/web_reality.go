package main

import (
	"bufio"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type realityClient struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	UUID      string `json:"uuid"`
	CreatedAt string `json:"created_at"`
}

type realityConfig struct {
	Enabled    bool            `json:"enabled"`
	ListenPort int             `json:"listen_port"`
	ServerHost string          `json:"server_host"` // Public/LAN IP for share URI
	SNI        string          `json:"sni"`         // e.g. www.microsoft.com
	PrivateKey string          `json:"private_key"`
	PublicKey  string          `json:"public_key"`
	ShortID    string          `json:"short_id"`
	ExitMode   string          `json:"exit_mode"` // active_chain_tor, vpn, direct
	Clients    []realityClient `json:"clients"`
}

type realityStatusDTO struct {
	Running    bool            `json:"running"`
	PID        int             `json:"pid"`
	LastErr    string          `json:"last_err,omitempty"`
	ListenPort int             `json:"listen_port"`
	ServerHost string          `json:"server_host"`
	SNI        string          `json:"sni"`
	PublicKey  string          `json:"public_key"`
	ShortID    string          `json:"short_id"`
	ExitMode   string          `json:"exit_mode"`
	Enabled    bool            `json:"enabled"`
	Clients    []realityClient `json:"clients"`
}

func randomUUIDv4() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func generateRealityKeypair() (privB64, pubB64 string, err error) {
	// Prefer sing-box native generator when available
	if sb, lerr := exec.LookPath("sing-box"); lerr == nil {
		if out, e := exec.Command(sb, "generate", "reality-keypair").Output(); e == nil {
			for _, ln := range strings.Split(string(out), "\n") {
				ln = strings.TrimSpace(ln)
				if strings.HasPrefix(ln, "PrivateKey:") {
					privB64 = strings.TrimSpace(strings.TrimPrefix(ln, "PrivateKey:"))
				} else if strings.HasPrefix(ln, "PublicKey:") {
					pubB64 = strings.TrimSpace(strings.TrimPrefix(ln, "PublicKey:"))
				}
			}
			if privB64 != "" && pubB64 != "" {
				return privB64, pubB64, nil
			}
		}
	}
	// Pure-Go X25519 fallback (exact same RawURLEncoding format sing-box uses)
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	privB64 = base64.RawURLEncoding.EncodeToString(priv.Bytes())
	pubB64 = base64.RawURLEncoding.EncodeToString(priv.PublicKey().Bytes())
	return privB64, pubB64, nil
}

func randomShortID() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

type realityManager struct {
	mu      sync.RWMutex
	dir     string
	root    string
	cfgPath string
	srvCfg  string
	cfg     realityConfig
	cmd     *exec.Cmd
	running bool
	lastErr string
	logsMu  sync.Mutex
	logs    []string
}

func newRealityManager(dir string) *realityManager {
	root := filepath.Dir(dir)
	rm := &realityManager{
		dir:     dir,
		root:    root,
		cfgPath: filepath.Join(root, "reality.json"),
		srvCfg:  filepath.Join(root, "reality-server.json"),
		cfg: realityConfig{
			Enabled:    false,
			ListenPort: 8443,
			SNI:        "www.microsoft.com",
			ExitMode:   "active_chain_tor",
			Clients:    []realityClient{},
		},
	}
	var loaded realityConfig
	if readJSON(rm.cfgPath, &loaded) == nil {
		if loaded.ListenPort < 1024 || loaded.ListenPort > 65535 {
			loaded.ListenPort = 8443
		}
		if loaded.SNI == "" {
			loaded.SNI = "www.microsoft.com"
		}
		if loaded.ExitMode == "" {
			loaded.ExitMode = "active_chain_tor"
		}
		if loaded.Clients == nil {
			loaded.Clients = []realityClient{}
		}
		rm.cfg = loaded
	}
	if rm.cfg.PrivateKey == "" || rm.cfg.PublicKey == "" {
		if priv, pub, err := generateRealityKeypair(); err == nil {
			rm.cfg.PrivateKey = priv
			rm.cfg.PublicKey = pub
		}
	}
	if rm.cfg.ShortID == "" {
		rm.cfg.ShortID = randomShortID()
	}
	if rm.cfg.ServerHost == "" {
		ips := listServerIPs()
		if len(ips) > 0 {
			rm.cfg.ServerHost = ips[0].IP
		}
	}
	if rm.cfg.Enabled && len(rm.cfg.Clients) > 0 {
		_ = rm.Start()
	}
	return rm
}

func (rm *realityManager) addLog(ln string) {
	ln = strings.TrimSpace(clean(ln))
	if ln == "" {
		return
	}
	rm.logsMu.Lock()
	rm.logs = append(rm.logs, ln)
	if len(rm.logs) > 80 {
		rm.logs = rm.logs[len(rm.logs)-80:]
	}
	rm.logsMu.Unlock()
}

func (rm *realityManager) RecentLogs() []string {
	rm.logsMu.Lock()
	defer rm.logsMu.Unlock()
	return append([]string{}, rm.logs...)
}

func (rm *realityManager) compileLocked() ([]byte, error) {
	if len(rm.cfg.Clients) == 0 {
		return nil, errors.New("add at least 1 Reality client before starting")
	}
	users := make([]map[string]any, 0, len(rm.cfg.Clients))
	for _, c := range rm.cfg.Clients {
		users = append(users, map[string]any{
			"name": c.Name,
			"uuid": c.UUID,
			"flow": "xtls-rprx-vision",
		})
	}

	var outbound map[string]any
	switch rm.cfg.ExitMode {
	case "direct":
		outbound = map[string]any{"type": "direct", "tag": "exit"}
	case "vpn":
		outbound = map[string]any{"type": "socks", "tag": "exit", "server": "127.0.0.1", "server_port": 17890}
	default: // active_chain_tor
		outbound = map[string]any{"type": "socks", "tag": "exit", "server": "127.0.0.1", "server_port": 9050}
	}

	doc := map[string]any{
		"log": map[string]any{"level": "info"},
		"inbounds": []map[string]any{{
			"type":        "vless",
			"tag":         "vless-reality-in",
			"listen":      "0.0.0.0",
			"listen_port": rm.cfg.ListenPort,
			"users":       users,
			"tls": map[string]any{
				"enabled":     true,
				"server_name": rm.cfg.SNI,
				"reality": map[string]any{
					"enabled": true,
					"handshake": map[string]any{
						"server":      rm.cfg.SNI,
						"server_port": 443,
					},
					"private_key": rm.cfg.PrivateKey,
					"short_id":    []string{rm.cfg.ShortID},
				},
			},
		}},
		"outbounds": []map[string]any{
			outbound,
			{"type": "direct", "tag": "direct"},
		},
		"route": map[string]any{
			"final": "exit",
		},
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	if sb, err := exec.LookPath("sing-box"); err == nil {
		tmp, err := os.CreateTemp("", "linka-reality-check-*.json")
		if err == nil {
			tp := tmp.Name()
			_, _ = tmp.Write(data)
			_ = tmp.Close()
			defer os.Remove(tp)
			if out, cerr := exec.Command(sb, "check", "-c", tp).CombinedOutput(); cerr != nil {
				return nil, fmt.Errorf("sing-box reality check failed: %s", strings.TrimSpace(clean(string(out))))
			}
		}
	}
	if err := os.WriteFile(rm.srvCfg, data, 0600); err != nil {
		return nil, err
	}
	return data, nil
}

func (rm *realityManager) Start() error {
	sb, err := exec.LookPath("sing-box")
	if err != nil {
		return errors.New("sing-box binary not found")
	}
	rm.mu.Lock()
	if rm.running && rm.cmd != nil && rm.cmd.Process != nil {
		rm.mu.Unlock()
		return nil
	}
	if _, err := rm.compileLocked(); err != nil {
		rm.lastErr = err.Error()
		rm.mu.Unlock()
		return err
	}
	cmd := exec.Command(sb, "run", "-c", rm.srvCfg)
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		rm.lastErr = err.Error()
		rm.mu.Unlock()
		return err
	}
	rm.cmd = cmd
	rm.running = true
	rm.lastErr = ""
	rm.cfg.Enabled = true
	_ = writeJSON(rm.cfgPath, rm.cfg)
	_ = os.Chmod(rm.cfgPath, 0600)
	rm.mu.Unlock()

	go func() {
		if stdout != nil {
			sc := bufio.NewScanner(stdout)
			for sc.Scan() {
				rm.addLog(sc.Text())
			}
		}
	}()
	go func() {
		if stderr != nil {
			sc := bufio.NewScanner(stderr)
			for sc.Scan() {
				rm.addLog(sc.Text())
			}
		}
	}()
	go func() {
		err := cmd.Wait()
		rm.mu.Lock()
		if rm.cmd == cmd {
			rm.running = false
			rm.cmd = nil
			if err != nil {
				rm.lastErr = err.Error()
			}
		}
		rm.mu.Unlock()
	}()
	return nil
}

func (rm *realityManager) Stop() {
	rm.mu.Lock()
	cmd := rm.cmd
	rm.cmd = nil
	rm.running = false
	rm.cfg.Enabled = false
	_ = writeJSON(rm.cfgPath, rm.cfg)
	rm.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

func (rm *realityManager) Save(enabled bool, port int, host, sni, exitMode string) error {
	if port < 1024 || port > 65535 {
		port = 8443
	}
	sni = strings.TrimSpace(sni)
	if sni == "" {
		sni = "www.microsoft.com"
	}
	if exitMode != "direct" && exitMode != "vpn" {
		exitMode = "active_chain_tor"
	}
	rm.mu.Lock()
	wasRunning := rm.running
	rm.cfg.Enabled = enabled
	rm.cfg.ListenPort = port
	if strings.TrimSpace(host) != "" {
		rm.cfg.ServerHost = strings.TrimSpace(host)
	}
	rm.cfg.SNI = sni
	rm.cfg.ExitMode = exitMode
	err := writeJSON(rm.cfgPath, rm.cfg)
	_ = os.Chmod(rm.cfgPath, 0600)
	rm.mu.Unlock()
	if err != nil {
		return err
	}
	if wasRunning {
		rm.Stop()
		time.Sleep(250 * time.Millisecond)
	}
	if enabled {
		return rm.Start()
	}
	return nil
}

func (rm *realityManager) AddClient(name string) (realityClient, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 40 {
		return realityClient{}, errors.New("client name must be 1–40 characters")
	}
	cl := realityClient{
		ID:        randomHex(4),
		Name:      name,
		UUID:      randomUUIDv4(),
		CreatedAt: time.Now().Format("2006-01-02 15:04"),
	}
	rm.mu.Lock()
	rm.cfg.Clients = append(rm.cfg.Clients, cl)
	wasRunning := rm.running
	err := writeJSON(rm.cfgPath, rm.cfg)
	_ = os.Chmod(rm.cfgPath, 0600)
	rm.mu.Unlock()
	if err != nil {
		return realityClient{}, err
	}
	if wasRunning {
		rm.Stop()
		time.Sleep(250 * time.Millisecond)
		_ = rm.Start()
	}
	return cl, nil
}

func (rm *realityManager) DeleteClient(id string) error {
	rm.mu.Lock()
	idx := -1
	for i, c := range rm.cfg.Clients {
		if c.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		rm.mu.Unlock()
		return errors.New("client not found")
	}
	rm.cfg.Clients = append(rm.cfg.Clients[:idx], rm.cfg.Clients[idx+1:]...)
	wasRunning := rm.running
	hasClients := len(rm.cfg.Clients) > 0
	err := writeJSON(rm.cfgPath, rm.cfg)
	rm.mu.Unlock()
	if wasRunning {
		rm.Stop()
		if hasClients {
			time.Sleep(250 * time.Millisecond)
			_ = rm.Start()
		}
	}
	return err
}

func (rm *realityManager) RegenKeys() error {
	priv, pub, err := generateRealityKeypair()
	if err != nil {
		return err
	}
	rm.mu.Lock()
	rm.cfg.PrivateKey = priv
	rm.cfg.PublicKey = pub
	rm.cfg.ShortID = randomShortID()
	wasRunning := rm.running
	err = writeJSON(rm.cfgPath, rm.cfg)
	_ = os.Chmod(rm.cfgPath, 0600)
	rm.mu.Unlock()
	if wasRunning {
		rm.Stop()
		time.Sleep(250 * time.Millisecond)
		_ = rm.Start()
	}
	return err
}

func (rm *realityManager) ExportURI(clientID, hostOverride string) (string, string, error) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	var cl *realityClient
	for i := range rm.cfg.Clients {
		if rm.cfg.Clients[i].ID == clientID {
			cl = &rm.cfg.Clients[i]
			break
		}
	}
	if cl == nil {
		return "", "", errors.New("client not found")
	}
	host := strings.TrimSpace(hostOverride)
	if host == "" {
		host = rm.cfg.ServerHost
	}
	if host == "" {
		host = "127.0.0.1"
	}
	q := url.Values{}
	q.Set("encryption", "none")
	q.Set("flow", "xtls-rprx-vision")
	q.Set("security", "reality")
	q.Set("sni", rm.cfg.SNI)
	q.Set("fp", "chrome")
	q.Set("pbk", rm.cfg.PublicKey)
	q.Set("sid", rm.cfg.ShortID)
	q.Set("type", "tcp")
	uri := fmt.Sprintf("vless://%s@%s:%d?%s#%s", cl.UUID, host, rm.cfg.ListenPort, q.Encode(), url.PathEscape("LINKA-Reality-"+cl.Name))
	return uri, qrSVG(uri), nil
}

func (rm *realityManager) Status() realityStatusDTO {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	pid := 0
	if rm.cmd != nil && rm.cmd.Process != nil {
		pid = rm.cmd.Process.Pid
	}
	cls := make([]realityClient, len(rm.cfg.Clients))
	copy(cls, rm.cfg.Clients)
	return realityStatusDTO{
		Running:    rm.running,
		PID:        pid,
		LastErr:    rm.lastErr,
		ListenPort: rm.cfg.ListenPort,
		ServerHost: rm.cfg.ServerHost,
		SNI:        rm.cfg.SNI,
		PublicKey:  rm.cfg.PublicKey,
		ShortID:    rm.cfg.ShortID,
		ExitMode:   rm.cfg.ExitMode,
		Enabled:    rm.cfg.Enabled,
		Clients:    cls,
	}
}

func (s *webServer) registerRealityRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/reality", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, map[string]any{
			"status": s.reality.Status(),
			"logs":   s.reality.RecentLogs(),
		})
	}))

	mux.HandleFunc("POST /api/reality/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Enabled    bool   `json:"enabled"`
			ListenPort int    `json:"listen_port"`
			ServerHost string `json:"server_host"`
			SNI        string `json:"sni"`
			ExitMode   string `json:"exit_mode"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if err := s.reality.Save(req.Enabled, req.ListenPort, req.ServerHost, req.SNI, req.ExitMode); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "reality_save", "ok", fmt.Sprintf("enabled=%t port=%d sni=%s exit=%s", req.Enabled, req.ListenPort, req.SNI, req.ExitMode))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "status": s.reality.Status()})
	}))

	mux.HandleFunc("POST /api/reality/client/add", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Name string `json:"name"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		cl, err := s.reality.AddClient(req.Name)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "reality_client_add", "ok", cl.Name)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "client": cl, "status": s.reality.Status()})
	}))

	mux.HandleFunc("POST /api/reality/client/delete", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID string `json:"id"`
		}
		if err := readJSONBody(r, &req); err != nil || strings.TrimSpace(req.ID) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "id required"})
			return
		}
		if err := s.reality.DeleteClient(strings.TrimSpace(req.ID)); err != nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "reality_client_delete", "warn", req.ID)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "status": s.reality.Status()})
	}))

	mux.HandleFunc("POST /api/reality/client/export", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID   string `json:"id"`
			Host string `json:"host"`
		}
		if err := readJSONBody(r, &req); err != nil || strings.TrimSpace(req.ID) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "id required"})
			return
		}
		uri, qr, err := s.reality.ExportURI(strings.TrimSpace(req.ID), req.Host)
		if err != nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "uri": uri, "qr_svg": qr})
	}))

	mux.HandleFunc("POST /api/reality/regen-keys", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		if err := s.reality.RegenKeys(); err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "reality_regen_keys", "warn", "X25519 Reality keypair regenerated")
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "status": s.reality.Status()})
	}))
}
