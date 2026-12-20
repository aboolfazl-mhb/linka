package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	webCookieName  = "linka_session"
	webCSRFHeader  = "X-Linka-CSRF"
	webSessionTTL  = 12 * time.Hour
	webIdleTimeout = 45 * time.Minute
	webHashRounds  = 100000
	webAuditMax    = 200
)

type webAPIKey struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Role      string    `json:"role"` // "read" or "admin"
	Prefix    string    `json:"prefix"`
	Hash      string    `json:"hash"`
	CreatedAt time.Time `json:"created_at"`
	LastUsed  time.Time `json:"last_used,omitempty"`
}

type webAuthFile struct {
	Username    string      `json:"username"`
	Salt        string      `json:"salt"`
	Hash        string      `json:"hash"`
	DuressSalt  string      `json:"duress_salt,omitempty"`
	DuressHash  string      `json:"duress_hash,omitempty"`
	TOTPSecret  string      `json:"totp_secret,omitempty"`
	TOTPEnabled bool        `json:"totp_enabled,omitempty"`
	APIKeys     []webAPIKey `json:"api_keys,omitempty"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type webSession struct {
	Username string
	Role     string // "admin" or "read"
	CSRF     string
	IP       string
	ViaKey   bool
	Created  time.Time
	LastSeen time.Time
	Expires  time.Time
}

type webAuditEntry struct {
	At     time.Time `json:"at"`
	IP     string    `json:"ip"`
	User   string    `json:"user"`
	Action string    `json:"action"`
	Status string    `json:"status"` // ok, warn, fail
	Detail string    `json:"detail"`
}

type webAuthManager struct {
	mu        sync.RWMutex
	path      string
	auditPath string
	creds     webAuthFile
	sessions  map[string]webSession
	attempts  map[string][]time.Time
	auditMu   sync.Mutex
}

func webAuthPath(dir string) string {
	return filepath.Join(filepath.Dir(dir), "web-auth.json")
}

func webAuditPath(dir string) string {
	return filepath.Join(filepath.Dir(dir), "web-audit.jsonl")
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func randomPassword(n int) string {
	const chars = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, n)
	raw := make([]byte, n)
	if _, err := rand.Read(raw); err != nil {
		panic(err)
	}
	for i := range b {
		b[i] = chars[int(raw[i])%len(chars)]
	}
	return string(b)
}

func hashPassword(password, saltHex string) string {
	salt, _ := hex.DecodeString(saltHex)
	sum := sha256.Sum256(append(append([]byte{}, salt...), []byte(password)...))
	for i := 1; i < webHashRounds; i++ {
		buf := make([]byte, len(sum)+len(salt))
		copy(buf, sum[:])
		copy(buf[len(sum):], salt)
		sum = sha256.Sum256(buf)
	}
	return hex.EncodeToString(sum[:])
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// --- RFC 6238 TOTP (6-digit, 30s, SHA-1) ---
func generateTOTPSecret() string {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
}

func totpCodeAt(secret string, t time.Time) (string, error) {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(strings.TrimSpace(secret)))
	if err != nil {
		return "", err
	}
	counter := uint64(t.Unix() / 30)
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(buf[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	code := (uint32(sum[offset]&0x7f)<<24 |
		uint32(sum[offset+1])<<16 |
		uint32(sum[offset+2])<<8 |
		uint32(sum[offset+3])) % 1000000
	return fmt.Sprintf("%06d", code), nil
}

func verifyTOTP(secret, code string) bool {
	code = strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	if len(code) != 6 || secret == "" {
		return false
	}
	now := time.Now()
	for _, skew := range []time.Duration{-30 * time.Second, 0, 30 * time.Second} {
		expected, err := totpCodeAt(secret, now.Add(skew))
		if err == nil && subtle.ConstantTimeCompare([]byte(code), []byte(expected)) == 1 {
			return true
		}
	}
	return false
}

func totpURI(username, secret string) string {
	label := url.PathEscape("LINKA:" + username)
	return fmt.Sprintf("otpauth://totp/%s?secret=%s&issuer=LINKA&digits=6&period=30", label, url.QueryEscape(secret))
}

func newWebAuth(dir string) (*webAuthManager, string, error) {
	m := &webAuthManager{
		path:      webAuthPath(dir),
		auditPath: webAuditPath(dir),
		sessions:  map[string]webSession{},
		attempts:  map[string][]time.Time{},
	}
	if data, err := os.ReadFile(m.path); err == nil {
		if err := json.Unmarshal(data, &m.creds); err == nil && m.creds.Username != "" && m.creds.Hash != "" {
			return m, "", nil
		}
	}
	user := strings.TrimSpace(os.Getenv("LINKA_WEB_USER"))
	if user == "" {
		user = "admin"
	}
	pass := os.Getenv("LINKA_WEB_PASS")
	generated := ""
	if pass == "" {
		pass = randomPassword(14)
		generated = pass
	}
	if err := m.SetCredentials(user, pass); err != nil {
		return nil, "", err
	}
	return m, generated, nil
}

func (a *webAuthManager) SetCredentials(username, password string) error {
	username = strings.TrimSpace(username)
	if len(username) < 2 || len(username) > 64 {
		return errors.New("username must be 2–64 characters")
	}
	if len(password) < 6 || len(password) > 128 {
		return errors.New("password must be 6–128 characters")
	}
	salt := randomHex(16)
	a.mu.Lock()
	creds := a.creds
	creds.Username = username
	creds.Salt = salt
	creds.Hash = hashPassword(password, salt)
	creds.UpdatedAt = time.Now().UTC()
	if err := writeJSON(a.path, creds); err != nil {
		a.mu.Unlock()
		return err
	}
	a.creds = creds
	a.sessions = map[string]webSession{}
	a.mu.Unlock()
	return nil
}

func (a *webAuthManager) TOTPEnabled() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.creds.TOTPEnabled && a.creds.TOTPSecret != ""
}

func (a *webAuthManager) DuressEnabled() bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.creds.DuressHash != "" && a.creds.DuressSalt != ""
}

func (a *webAuthManager) VerifyDuress(username, password string) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.creds.DuressHash == "" || a.creds.DuressSalt == "" {
		return false
	}
	if strings.TrimSpace(username) != a.creds.Username {
		return false
	}
	got := hashPassword(password, a.creds.DuressSalt)
	return subtle.ConstantTimeCompare([]byte(got), []byte(a.creds.DuressHash)) == 1
}

func (a *webAuthManager) SetDuressPassword(password string) error {
	if len(password) < 6 || len(password) > 128 {
		return errors.New("duress password must be 6–128 characters")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if subtle.ConstantTimeCompare([]byte(hashPassword(password, a.creds.Salt)), []byte(a.creds.Hash)) == 1 {
		return errors.New("duress password must differ from primary admin password")
	}
	creds := a.creds
	salt := randomHex(16)
	creds.DuressSalt = salt
	creds.DuressHash = hashPassword(password, salt)
	creds.UpdatedAt = time.Now().UTC()
	if err := writeJSON(a.path, creds); err != nil {
		return err
	}
	_ = os.Chmod(a.path, 0600)
	a.creds = creds
	return nil
}

func (a *webAuthManager) ClearDuressPassword() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	creds := a.creds
	creds.DuressSalt = ""
	creds.DuressHash = ""
	creds.UpdatedAt = time.Now().UTC()
	if err := writeJSON(a.path, creds); err != nil {
		return err
	}
	a.creds = creds
	return nil
}

func (a *webAuthManager) SetupTOTP() (secret, uri string) {
	a.mu.RLock()
	user := a.creds.Username
	a.mu.RUnlock()
	secret = generateTOTPSecret()
	return secret, totpURI(user, secret)
}

func (a *webAuthManager) EnableTOTP(secret, code string) error {
	if !verifyTOTP(secret, code) {
		return errors.New("invalid 6-digit TOTP code")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	creds := a.creds
	creds.TOTPSecret = strings.ToUpper(strings.TrimSpace(secret))
	creds.TOTPEnabled = true
	creds.UpdatedAt = time.Now().UTC()
	if err := writeJSON(a.path, creds); err != nil {
		return err
	}
	a.creds = creds
	return nil
}

func (a *webAuthManager) DisableTOTP() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	creds := a.creds
	creds.TOTPSecret = ""
	creds.TOTPEnabled = false
	creds.UpdatedAt = time.Now().UTC()
	if err := writeJSON(a.path, creds); err != nil {
		return err
	}
	a.creds = creds
	return nil
}

func (a *webAuthManager) VerifyTOTPCode(code string) bool {
	a.mu.RLock()
	sec := a.creds.TOTPSecret
	en := a.creds.TOTPEnabled
	a.mu.RUnlock()
	if !en || sec == "" {
		return true
	}
	return verifyTOTP(sec, code)
}

func (a *webAuthManager) CreateAPIKey(name, role string) (rawKey string, meta webAPIKey, err error) {
	name = strings.TrimSpace(name)
	if len(name) < 2 || len(name) > 48 {
		return "", webAPIKey{}, errors.New("key name must be 2–48 characters")
	}
	if role != "read" && role != "admin" {
		return "", webAPIKey{}, errors.New("role must be 'read' or 'admin'")
	}
	rawKey = "lnk_" + randomHex(24)
	meta = webAPIKey{
		ID:        randomHex(6),
		Name:      name,
		Role:      role,
		Prefix:    rawKey[:12] + "…",
		Hash:      sha256Hex(rawKey),
		CreatedAt: time.Now().UTC(),
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	creds := a.creds
	creds.APIKeys = append(creds.APIKeys, meta)
	if err := writeJSON(a.path, creds); err != nil {
		return "", webAPIKey{}, err
	}
	a.creds = creds
	return rawKey, meta, nil
}

func (a *webAuthManager) ListAPIKeys() []webAPIKey {
	a.mu.RLock()
	defer a.mu.RUnlock()
	out := make([]webAPIKey, 0, len(a.creds.APIKeys))
	for _, k := range a.creds.APIKeys {
		k.Hash = ""
		out = append(out, k)
	}
	return out
}

func (a *webAuthManager) RevokeAPIKey(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	creds := a.creds
	kept := make([]webAPIKey, 0, len(creds.APIKeys))
	found := false
	for _, k := range creds.APIKeys {
		if k.ID == id {
			found = true
			continue
		}
		kept = append(kept, k)
	}
	if !found {
		return errors.New("API key not found")
	}
	creds.APIKeys = kept
	if err := writeJSON(a.path, creds); err != nil {
		return err
	}
	a.creds = creds
	return nil
}

func (a *webAuthManager) Verify(username, password string) bool {
	a.mu.RLock()
	c := a.creds
	a.mu.RUnlock()
	if c.Username == "" || c.Hash == "" {
		return false
	}
	uOK := subtle.ConstantTimeCompare([]byte(strings.TrimSpace(username)), []byte(c.Username)) == 1
	cand := hashPassword(password, c.Salt)
	pOK := subtle.ConstantTimeCompare([]byte(cand), []byte(c.Hash)) == 1
	return uOK && pOK
}

func clientIPKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (a *webAuthManager) CheckRateLimit(ip string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	cutoff := time.Now().Add(-5 * time.Minute)
	var recent []time.Time
	for _, t := range a.attempts[ip] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	a.attempts[ip] = recent
	return len(recent) < 8
}

func (a *webAuthManager) RecordFailure(ip string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.attempts[ip] = append(a.attempts[ip], time.Now())
}

func (a *webAuthManager) ClearFailures(ip string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.attempts, ip)
}

func (a *webAuthManager) CreateSession(username, ip string) (string, webSession) {
	tok := randomHex(32)
	now := time.Now()
	sess := webSession{
		Username: username,
		Role:     "admin",
		CSRF:     randomHex(24),
		IP:       ip,
		Created:  now,
		LastSeen: now,
		Expires:  now.Add(webSessionTTL),
	}
	a.mu.Lock()
	for k, s := range a.sessions {
		if now.After(s.Expires) || now.Sub(s.LastSeen) > webIdleTimeout {
			delete(a.sessions, k)
		}
	}
	a.sessions[tok] = sess
	a.mu.Unlock()
	return tok, sess
}

func (a *webAuthManager) Session(r *http.Request) (webSession, bool) {
	// Support Authorization: Bearer lnk_... API Keys
	if authHdr := strings.TrimSpace(r.Header.Get("Authorization")); strings.HasPrefix(authHdr, "Bearer lnk_") {
		raw := strings.TrimPrefix(authHdr, "Bearer ")
		h := sha256Hex(raw)
		a.mu.Lock()
		for i := range a.creds.APIKeys {
			if subtle.ConstantTimeCompare([]byte(h), []byte(a.creds.APIKeys[i].Hash)) == 1 {
				a.creds.APIKeys[i].LastUsed = time.Now().UTC()
				k := a.creds.APIKeys[i]
				a.mu.Unlock()
				return webSession{
					Username: "key:" + k.Name,
					Role:     k.Role,
					IP:       clientIPKey(r),
					ViaKey:   true,
				}, true
			}
		}
		a.mu.Unlock()
		return webSession{}, false
	}

	c, err := r.Cookie(webCookieName)
	if err != nil || c.Value == "" {
		return webSession{}, false
	}
	now := time.Now()
	a.mu.Lock()
	defer a.mu.Unlock()
	s, ok := a.sessions[c.Value]
	if !ok || now.After(s.Expires) || now.Sub(s.LastSeen) > webIdleTimeout {
		if ok {
			delete(a.sessions, c.Value)
		}
		return webSession{}, false
	}
	s.LastSeen = now
	a.sessions[c.Value] = s
	return s, true
}

func (a *webAuthManager) VerifyCSRF(r *http.Request, s webSession) bool {
	if s.ViaKey {
		return s.Role == "admin"
	}
	got := strings.TrimSpace(r.Header.Get(webCSRFHeader))
	if got == "" || s.CSRF == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(s.CSRF)) == 1
}

func (a *webAuthManager) DestroySession(r *http.Request) {
	if c, err := r.Cookie(webCookieName); err == nil && c.Value != "" {
		a.mu.Lock()
		delete(a.sessions, c.Value)
		a.mu.Unlock()
	}
}

func (a *webAuthManager) RevokeAll() int {
	a.mu.Lock()
	n := len(a.sessions)
	a.sessions = map[string]webSession{}
	a.mu.Unlock()
	return n
}

func (a *webAuthManager) Stats() (activeSessions int, recentFailures int) {
	now := time.Now()
	cutoff := now.Add(-5 * time.Minute)
	a.mu.RLock()
	for _, s := range a.sessions {
		if now.Before(s.Expires) && now.Sub(s.LastSeen) <= webIdleTimeout {
			activeSessions++
		}
	}
	for _, list := range a.attempts {
		for _, t := range list {
			if t.After(cutoff) {
				recentFailures++
			}
		}
	}
	a.mu.RUnlock()
	return
}

func (a *webAuthManager) Audit(ip, user, action, status, detail string) {
	entry := webAuditEntry{
		At:     time.Now().UTC(),
		IP:     ip,
		User:   user,
		Action: action,
		Status: status,
		Detail: clean(detail),
	}
	a.auditMu.Lock()
	defer a.auditMu.Unlock()

	var lines []string
	if raw, err := os.ReadFile(a.auditPath); err == nil {
		for _, ln := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			if ln != "" {
				lines = append(lines, ln)
			}
		}
	}
	b, err := json.Marshal(entry)
	if err != nil {
		return
	}
	lines = append(lines, string(b))
	if len(lines) > webAuditMax {
		lines = lines[len(lines)-webAuditMax:]
	}
	_ = os.MkdirAll(filepath.Dir(a.auditPath), 0700)
	_ = os.WriteFile(a.auditPath, []byte(strings.Join(lines, "\n")+"\n"), 0600)
}

func (a *webAuthManager) RecentAudit(limit int) []webAuditEntry {
	a.auditMu.Lock()
	raw, err := os.ReadFile(a.auditPath)
	a.auditMu.Unlock()
	if err != nil {
		return []webAuditEntry{}
	}
	var out []webAuditEntry
	for _, ln := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if ln == "" {
			continue
		}
		var e webAuditEntry
		if json.Unmarshal([]byte(ln), &e) == nil {
			out = append(out, e)
		}
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}
