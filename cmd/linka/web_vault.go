package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	vaultMagic = "LINKAVAULT1"
	vaultIter  = 120000
)

type vaultEnvelope struct {
	Magic      string `json:"magic"`
	KDF        string `json:"kdf"`
	Iterations int    `json:"iterations"`
	SaltB64    string `json:"salt"`
	NonceB64   string `json:"nonce"`
	CipherB64  string `json:"ciphertext"`
	SealedAt   string `json:"sealed_at"`
	FileCount  int    `json:"file_count"`
}

type vaultPayload struct {
	SealedAt string            `json:"sealed_at"`
	Files    map[string]string `json:"files"` // relative path -> base64 content
}

// pbkdf2SHA256 implements RFC 2898 PBKDF2-HMAC-SHA256 using Go stdlib only.
func pbkdf2SHA256(password, salt []byte, iter, keyLen int) []byte {
	hashLen := sha256.Size
	numBlocks := (keyLen + hashLen - 1) / hashLen
	dk := make([]byte, 0, numBlocks*hashLen)
	var blockBuf [4]byte

	for block := 1; block <= numBlocks; block++ {
		binary.BigEndian.PutUint32(blockBuf[:], uint32(block))
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		mac.Write(blockBuf[:])
		u := mac.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)
		for i := 1; i < iter; i++ {
			mac2 := hmac.New(sha256.New, password)
			mac2.Write(u)
			u = mac2.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

type vaultManager struct {
	dir       string // profiles dir
	root      string // ~/.config/linka
	vaultPath string
}

func newVaultManager(dir string) *vaultManager {
	root := filepath.Dir(dir)
	return &vaultManager{
		dir:       dir,
		root:      root,
		vaultPath: filepath.Join(root, "vault.enc"),
	}
}

func (vm *vaultManager) collectSensitiveFiles() map[string]string {
	out := map[string]string{}
	topFiles := []string{
		"chains.json", "tor.json", "alerts.json", "sites.json",
		"split-rules.json", "fleet.json", "decoy.json", "reality.json",
		"anon.json", "dns.json", "uptime.json",
	}
	for _, f := range topFiles {
		if b, err := os.ReadFile(filepath.Join(vm.root, f)); err == nil && len(b) > 0 {
			out[f] = base64.StdEncoding.EncodeToString(b)
		}
	}
	if entries, err := os.ReadDir(vm.dir); err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
				continue
			}
			if b, err := os.ReadFile(filepath.Join(vm.dir, e.Name())); err == nil && len(b) > 0 {
				out["profiles/"+e.Name()] = base64.StdEncoding.EncodeToString(b)
			}
		}
	}
	return out
}

func (vm *vaultManager) Seal(passphrase string) (vaultEnvelope, error) {
	if len(passphrase) < 8 {
		return vaultEnvelope{}, errors.New("vault passphrase must be at least 8 characters")
	}
	files := vm.collectSensitiveFiles()
	payload := vaultPayload{
		SealedAt: time.Now().Format(time.RFC3339),
		Files:    files,
	}
	plain, err := json.Marshal(payload)
	if err != nil {
		return vaultEnvelope{}, err
	}
	salt := make([]byte, 16)
	nonce := make([]byte, 12)
	_, _ = rand.Read(salt)
	_, _ = rand.Read(nonce)

	key := pbkdf2SHA256([]byte(passphrase), salt, vaultIter, 32)
	block, err := aes.NewCipher(key)
	if err != nil {
		return vaultEnvelope{}, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return vaultEnvelope{}, err
	}
	ct := gcm.Seal(nil, nonce, plain, []byte(vaultMagic))

	env := vaultEnvelope{
		Magic:      vaultMagic,
		KDF:        "PBKDF2-HMAC-SHA256",
		Iterations: vaultIter,
		SaltB64:    base64.StdEncoding.EncodeToString(salt),
		NonceB64:   base64.StdEncoding.EncodeToString(nonce),
		CipherB64:  base64.StdEncoding.EncodeToString(ct),
		SealedAt:   payload.SealedAt,
		FileCount:  len(files),
	}
	if err := writeJSON(vm.vaultPath, env); err != nil {
		return vaultEnvelope{}, err
	}
	_ = os.Chmod(vm.vaultPath, 0600)
	return env, nil
}

func (vm *vaultManager) Decrypt(passphrase string) (vaultPayload, error) {
	var env vaultEnvelope
	if err := readJSON(vm.vaultPath, &env); err != nil {
		return vaultPayload{}, errors.New("no encrypted vault.enc found on disk")
	}
	if env.Magic != vaultMagic {
		return vaultPayload{}, errors.New("corrupt or unsupported vault format")
	}
	salt, err := base64.StdEncoding.DecodeString(env.SaltB64)
	if err != nil {
		return vaultPayload{}, err
	}
	nonce, err := base64.StdEncoding.DecodeString(env.NonceB64)
	if err != nil {
		return vaultPayload{}, err
	}
	ct, err := base64.StdEncoding.DecodeString(env.CipherB64)
	if err != nil {
		return vaultPayload{}, err
	}
	iter := env.Iterations
	if iter < 10000 {
		iter = vaultIter
	}
	key := pbkdf2SHA256([]byte(passphrase), salt, iter, 32)
	block, err := aes.NewCipher(key)
	if err != nil {
		return vaultPayload{}, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return vaultPayload{}, err
	}
	plain, err := gcm.Open(nil, nonce, ct, []byte(vaultMagic))
	if err != nil {
		return vaultPayload{}, errors.New("invalid vault passphrase or tampered ciphertext")
	}
	var payload vaultPayload
	if err := json.Unmarshal(plain, &payload); err != nil {
		return vaultPayload{}, err
	}
	return payload, nil
}

func (vm *vaultManager) Restore(passphrase string) (int, error) {
	payload, err := vm.Decrypt(passphrase)
	if err != nil {
		return 0, err
	}
	restored := 0
	for rel, b64 := range payload.Files {
		if strings.Contains(rel, "..") || strings.HasPrefix(rel, "/") {
			continue
		}
		data, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			continue
		}
		var dst string
		if strings.HasPrefix(rel, "profiles/") {
			name := filepath.Base(rel)
			_ = os.MkdirAll(vm.dir, 0700)
			dst = filepath.Join(vm.dir, name)
		} else {
			dst = filepath.Join(vm.root, filepath.Base(rel))
		}
		if os.WriteFile(dst, data, 0600) == nil {
			restored++
		}
	}
	return restored, nil
}

func (vm *vaultManager) Status() map[string]any {
	st := map[string]any{
		"exists":     false,
		"path":       vm.vaultPath,
		"cipher":     "AES-256-GCM + PBKDF2-SHA256",
		"file_count": 0,
		"size_bytes": int64(0),
		"sealed_at":  "",
	}
	if fi, err := os.Stat(vm.vaultPath); err == nil {
		st["exists"] = true
		st["size_bytes"] = fi.Size()
		var env vaultEnvelope
		if readJSON(vm.vaultPath, &env) == nil {
			st["file_count"] = env.FileCount
			st["sealed_at"] = env.SealedAt
		}
	}
	return st
}

// executeDuressWipe runs silently in the background when someone logs in with the Duress Password.
// The attacker sees a normal-looking dashboard while all sensitive configs, tunnels, and logs are wiped.
func (s *webServer) executeDuressWipe() {
	_, _ = s.execSelf("", "disconnect")
	if s.tor != nil {
		s.tor.Stop()
	}
	if s.reality != nil {
		s.reality.Stop()
	}
	if s.decoy != nil {
		_ = s.decoy.Save(decoyConfig{Enabled: false, Intensity: "low", RouteVia: "auto"})
	}
	if s.fleet != nil {
		s.fleet.ClearAll()
	}
	if s.chains != nil {
		for _, ch := range s.chains.List() {
			_ = s.chains.Delete(ch.ID)
		}
	}
	if s.auth != nil {
		_ = os.WriteFile(s.auth.auditPath, []byte{}, 0600)
	}
	s.idCache.mu.Lock()
	s.idCache.at = time.Time{}
	s.idCache.system = location{}
	s.idCache.proxy = location{}
	s.idCache.mu.Unlock()
	if s.alerts != nil {
		s.alerts.NotifyAsync("duress", "DURESS LOGIN TRIGGERED", "Duress password was entered — silent zero-trace wipe executed")
	}
}

func (s *webServer) registerVaultRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/opsec/vault", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, map[string]any{
			"vault":          s.vault.Status(),
			"duress_enabled": s.auth.DuressEnabled(),
		})
	}))

	mux.HandleFunc("POST /api/opsec/vault/seal", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Passphrase string `json:"passphrase"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		env, err := s.vault.Seal(req.Passphrase)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "vault_seal", "ok", fmt.Sprintf("%d files encrypted (AES-256-GCM)", env.FileCount))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "vault": s.vault.Status()})
	}))

	mux.HandleFunc("POST /api/opsec/vault/restore", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Passphrase string `json:"passphrase"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		n, err := s.vault.Restore(req.Passphrase)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "vault_restore", "ok", fmt.Sprintf("%d files decrypted & restored", n))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "restored": n})
	}))

	mux.HandleFunc("GET /api/opsec/vault/export", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		raw, err := os.ReadFile(s.vault.vaultPath)
		if err != nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "vault.enc not created yet"})
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", `attachment; filename="linka-vault.enc"`)
		_, _ = w.Write(raw)
	}))

	mux.HandleFunc("POST /api/opsec/duress/set", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			CurrentPassword string `json:"current_password"`
			DuressPassword  string `json:"duress_password"`
		}
		if err := readJSONBody(r, &req); err != nil || !s.auth.Verify(sess.Username, req.CurrentPassword) {
			writeJSONResp(w, http.StatusUnauthorized, map[string]any{"error": "current admin password is required"})
			return
		}
		if err := s.auth.SetDuressPassword(req.DuressPassword); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "duress_set", "ok", "duress emergency password configured")
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "duress_enabled": true})
	}))

	mux.HandleFunc("POST /api/opsec/duress/clear", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		if err := s.auth.ClearDuressPassword(); err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "duress_clear", "warn", "duress password cleared")
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "duress_enabled": false})
	}))
}
