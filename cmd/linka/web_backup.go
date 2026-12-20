package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type backupConfig struct {
	Enabled       bool   `json:"enabled"`
	ScheduleHours int    `json:"schedule_hours"`
	Passphrase    string `json:"passphrase,omitempty"`
	SendTelegram  bool   `json:"send_telegram"`
	KeepLocal     int    `json:"keep_local"`
}

type backupRecord struct {
	ID           string `json:"id"`
	Filename     string `json:"filename"`
	At           string `json:"at"`
	SizeBytes    int64  `json:"size_bytes"`
	FileCount    int    `json:"file_count"`
	TelegramSent bool   `json:"telegram_sent"`
}

type backupStatusDTO struct {
	Enabled       bool           `json:"enabled"`
	ScheduleHours int            `json:"schedule_hours"`
	HasPassphrase bool           `json:"has_passphrase"`
	SendTelegram  bool           `json:"send_telegram"`
	KeepLocal     int            `json:"keep_local"`
	LastRunAt     string         `json:"last_run_at,omitempty"`
	Records       []backupRecord `json:"records"`
}

type backupManager struct {
	mu      sync.RWMutex
	cfgPath string
	recPath string
	bkDir   string
	cfg     backupConfig
	records []backupRecord
	lastRun time.Time
	srv     *webServer
	stopCh  chan struct{}
	once    sync.Once
}

func newBackupManager(dir string, srv *webServer) *backupManager {
	root := filepath.Dir(dir)
	bm := &backupManager{
		cfgPath: filepath.Join(root, "backup-cfg.json"),
		recPath: filepath.Join(root, "backup-records.json"),
		bkDir:   filepath.Join(root, "backups"),
		srv:     srv,
		records: []backupRecord{},
		stopCh:  make(chan struct{}),
		cfg: backupConfig{
			Enabled:       false,
			ScheduleHours: 24,
			KeepLocal:     5,
		},
	}
	var loaded backupConfig
	if readJSON(bm.cfgPath, &loaded) == nil {
		if loaded.ScheduleHours < 1 {
			loaded.ScheduleHours = 24
		}
		if loaded.KeepLocal < 1 {
			loaded.KeepLocal = 5
		}
		bm.cfg = loaded
	}
	var recs []backupRecord
	if readJSON(bm.recPath, &recs) == nil && recs != nil {
		bm.records = recs
	}
	bm.startScheduler()
	return bm
}

func (bm *backupManager) Close() {
	bm.once.Do(func() { close(bm.stopCh) })
}

func (bm *backupManager) RunNow(passOverride string) (backupRecord, error) {
	bm.mu.RLock()
	cfg := bm.cfg
	srv := bm.srv
	bm.mu.RUnlock()

	pass := strings.TrimSpace(passOverride)
	if pass == "" {
		pass = cfg.Passphrase
	}
	if len(pass) < 8 {
		return backupRecord{}, errors.New("backup encryption passphrase must be at least 8 characters")
	}
	if srv == nil || srv.vault == nil {
		return backupRecord{}, errors.New("vault engine unavailable")
	}
	env, err := srv.vault.Seal(pass)
	if err != nil {
		return backupRecord{}, err
	}
	raw, err := os.ReadFile(srv.vault.vaultPath)
	if err != nil {
		return backupRecord{}, err
	}
	if err := os.MkdirAll(bm.bkDir, 0700); err != nil {
		return backupRecord{}, err
	}
	id := randomHex(4)
	fname := fmt.Sprintf("linka-backup-%s-%s.enc", time.Now().Format("20060102-150405"), id)
	full := filepath.Join(bm.bkDir, fname)
	if err := os.WriteFile(full, raw, 0600); err != nil {
		return backupRecord{}, err
	}

	tgSent := false
	if cfg.SendTelegram && srv.tgbot != nil {
		st := srv.tgbot.Status()
		if st.HasToken && len(st.AdminChatIDs) > 0 {
			capStr := fmt.Sprintf("🔐 LINKA Encrypted Backup (%d files · AES-256-GCM)\n%s", env.FileCount, fname)
			if srv.tgbot.SendDocument(st.AdminChatIDs[0], fname, raw, capStr) == nil {
				tgSent = true
			}
		}
	}

	rec := backupRecord{
		ID:           id,
		Filename:     fname,
		At:           time.Now().Format("2006-01-02 15:04"),
		SizeBytes:    int64(len(raw)),
		FileCount:    env.FileCount,
		TelegramSent: tgSent,
	}
	bm.mu.Lock()
	bm.lastRun = time.Now()
	bm.records = append([]backupRecord{rec}, bm.records...)
	keep := bm.cfg.KeepLocal
	if keep < 1 {
		keep = 5
	}
	for len(bm.records) > keep {
		old := bm.records[len(bm.records)-1]
		_ = os.Remove(filepath.Join(bm.bkDir, old.Filename))
		bm.records = bm.records[:len(bm.records)-1]
	}
	_ = writeJSON(bm.recPath, bm.records)
	_ = os.Chmod(bm.recPath, 0600)
	bm.mu.Unlock()
	return rec, nil
}

func (bm *backupManager) RestoreByID(id, passphrase string) (int, error) {
	bm.mu.RLock()
	var fname string
	for _, r := range bm.records {
		if r.ID == id {
			fname = r.Filename
			break
		}
	}
	pass := strings.TrimSpace(passphrase)
	if pass == "" {
		pass = bm.cfg.Passphrase
	}
	srv := bm.srv
	bm.mu.RUnlock()

	if fname == "" {
		return 0, errors.New("backup snapshot not found")
	}
	if srv == nil || srv.vault == nil {
		return 0, errors.New("vault unavailable")
	}
	raw, err := os.ReadFile(filepath.Join(bm.bkDir, fname))
	if err != nil {
		return 0, err
	}
	if err := os.WriteFile(srv.vault.vaultPath, raw, 0600); err != nil {
		return 0, err
	}
	return srv.vault.Restore(pass)
}

func (bm *backupManager) startScheduler() {
	go func() {
		t := time.NewTicker(10 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-bm.stopCh:
				return
			case <-t.C:
				bm.mu.RLock()
				en := bm.cfg.Enabled
				hrs := bm.cfg.ScheduleHours
				last := bm.lastRun
				hasPass := len(bm.cfg.Passphrase) >= 8
				bm.mu.RUnlock()
				if !en || !hasPass {
					continue
				}
				if hrs < 1 {
					hrs = 24
				}
				if last.IsZero() || time.Since(last) >= time.Duration(hrs)*time.Hour {
					_, _ = bm.RunNow("")
				}
			}
		}
	}()
}

func (bm *backupManager) Save(next backupConfig) error {
	if next.ScheduleHours < 1 {
		next.ScheduleHours = 24
	}
	if next.KeepLocal < 1 {
		next.KeepLocal = 5
	}
	bm.mu.Lock()
	if strings.TrimSpace(next.Passphrase) == "" {
		next.Passphrase = bm.cfg.Passphrase
	}
	bm.cfg = next
	err := writeJSON(bm.cfgPath, bm.cfg)
	_ = os.Chmod(bm.cfgPath, 0600)
	bm.mu.Unlock()
	return err
}

func (bm *backupManager) Status() backupStatusDTO {
	bm.mu.RLock()
	defer bm.mu.RUnlock()
	recs := make([]backupRecord, len(bm.records))
	copy(recs, bm.records)
	lastStr := ""
	if !bm.lastRun.IsZero() {
		lastStr = bm.lastRun.Format("2006-01-02 15:04")
	}
	return backupStatusDTO{
		Enabled:       bm.cfg.Enabled,
		ScheduleHours: bm.cfg.ScheduleHours,
		HasPassphrase: len(bm.cfg.Passphrase) >= 8,
		SendTelegram:  bm.cfg.SendTelegram,
		KeepLocal:     bm.cfg.KeepLocal,
		LastRunAt:     lastStr,
		Records:       recs,
	}
}

func (s *webServer) registerBackupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/backups", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		writeJSONResp(w, http.StatusOK, s.backups.Status())
	}))

	mux.HandleFunc("POST /api/backups/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req backupConfig
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if err := s.backups.Save(req); err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "backup_cfg_save", "ok", fmt.Sprintf("enabled=%t every=%dh tg=%t", req.Enabled, req.ScheduleHours, req.SendTelegram))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "status": s.backups.Status()})
	}))

	mux.HandleFunc("POST /api/backups/run", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Passphrase string `json:"passphrase"`
		}
		_ = readJSONBody(r, &req)
		rec, err := s.backups.RunNow(req.Passphrase)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "backup_run", "ok", rec.Filename)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "record": rec, "status": s.backups.Status()})
	}))

	mux.HandleFunc("GET /api/backups/download", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		id := strings.TrimSpace(r.URL.Query().Get("id"))
		var fname string
		for _, rec := range s.backups.Status().Records {
			if rec.ID == id {
				fname = rec.Filename
				break
			}
		}
		if fname == "" {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "backup not found"})
			return
		}
		raw, err := os.ReadFile(filepath.Join(s.backups.bkDir, fname))
		if err != nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fname))
		_, _ = w.Write(raw)
	}))

	mux.HandleFunc("POST /api/backups/restore", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID         string `json:"id"`
			Passphrase string `json:"passphrase"`
		}
		if err := readJSONBody(r, &req); err != nil || strings.TrimSpace(req.ID) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "backup id required"})
			return
		}
		n, err := s.backups.RestoreByID(strings.TrimSpace(req.ID), req.Passphrase)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "backup_restore", "ok", fmt.Sprintf("%s (%d files)", req.ID, n))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "restored": n})
	}))
}
