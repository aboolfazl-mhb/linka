package main

import (
	"archive/zip"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type siteCronJob struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	IntervalMin int    `json:"interval_min"` // every N minutes (1..10080)
	Command     string `json:"command"`
	Enabled     bool   `json:"enabled"`
	LastRun     string `json:"last_run,omitempty"`
	LastStatus  string `json:"last_status,omitempty"` // ok | fail
	LastOutput  string `json:"last_output,omitempty"`
}

type siteRateLimiter struct {
	mu      sync.Mutex
	buckets map[string][]time.Time
}

func newSiteRateLimiter() *siteRateLimiter {
	return &siteRateLimiter{buckets: map[string][]time.Time{}}
}

func (rl *siteRateLimiter) Allow(ip string, rpm int) bool {
	if rpm <= 0 {
		return true
	}
	now := time.Now()
	cutoff := now.Add(-time.Minute)
	rl.mu.Lock()
	defer rl.mu.Unlock()
	list := rl.buckets[ip]
	kept := list[:0]
	for _, t := range list {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= rpm {
		rl.buckets[ip] = kept
		return false
	}
	rl.buckets[ip] = append(kept, now)
	return true
}

type gzipResponseWriter struct {
	http.ResponseWriter
	gz *gzip.Writer
}

func (g *gzipResponseWriter) Write(b []byte) (int, error) {
	return g.gz.Write(b)
}

func (sm *siteManager) backupDir(id string) string {
	return filepath.Join(filepath.Dir(sm.dir), "site-backups", id)
}

// CreateBackup zips the site's RootDir into ~/.config/linka/site-backups/<id>/<timestamp>.zip.
func (sm *siteManager) CreateBackup(id string) (string, int64, error) {
	sm.mu.RLock()
	site, ok := sm.sites[id]
	sm.mu.RUnlock()
	if !ok {
		return "", 0, errors.New("site not found")
	}
	bdir := sm.backupDir(id)
	if err := os.MkdirAll(bdir, 0700); err != nil {
		return "", 0, err
	}
	fname := fmt.Sprintf("%s-%s.zip", id, time.Now().Format("20060102-150405"))
	dst := filepath.Join(bdir, fname)
	if err := zipDirectory(site.RootDir, dst); err != nil {
		return "", 0, err
	}
	st, _ := os.Stat(dst)
	sz := int64(0)
	if st != nil {
		sz = st.Size()
	}
	return fname, sz, nil
}

func zipDirectory(srcDir, dstZip string) error {
	out, err := os.OpenFile(dstZip, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer out.Close()
	zw := zip.NewWriter(out)
	defer zw.Close()

	err = filepath.WalkDir(srcDir, func(p string, d os.DirEntry, werr error) error {
		if werr != nil {
			return nil
		}
		if p == srcDir {
			return nil
		}
		rel, err := filepath.Rel(srcDir, p)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			_, err := zw.Create(rel + "/")
			return err
		}
		info, err := d.Info()
		if err != nil || !info.Mode().IsRegular() {
			return nil
		}
		hdr, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		hdr.Name = rel
		hdr.Method = zip.Deflate
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		f, err := os.Open(p)
		if err != nil {
			return err
		}
		_, err = io.Copy(w, f)
		f.Close()
		return err
	})
	return err
}

func copyRecursive(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
			return err
		}
		in, err := os.Open(src)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	}
	if err := os.MkdirAll(dst, info.Mode().Perm()); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := copyRecursive(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

func isDotPath(urlPath string) bool {
	for _, seg := range strings.Split(urlPath, "/") {
		if strings.HasPrefix(seg, ".") && seg != "." && seg != ".." {
			return true
		}
	}
	return false
}

// Background per-site Cron scheduler (ticks every 60s).
func (sm *siteManager) startCronLoop() {
	go func() {
		tick := time.NewTicker(time.Minute)
		defer tick.Stop()
		lastTick := map[string]time.Time{}
		for range tick.C {
			now := time.Now()
			sm.mu.RLock()
			type jobRef struct {
				siteID string
				root   string
				job    siteCronJob
			}
			var due []jobRef
			for sid, s := range sm.sites {
				for _, j := range s.Crons {
					if !j.Enabled || j.IntervalMin <= 0 || strings.TrimSpace(j.Command) == "" {
						continue
					}
					key := sid + ":" + j.ID
					if prev, ok := lastTick[key]; !ok || now.Sub(prev) >= time.Duration(j.IntervalMin)*time.Minute {
						lastTick[key] = now
						due = append(due, jobRef{siteID: sid, root: s.RootDir, job: j})
					}
				}
			}
			sm.mu.RUnlock()
			for _, ref := range due {
				go sm.execCronJob(ref.siteID, ref.job.ID)
			}
		}
	}()
}

func (sm *siteManager) execCronJob(siteID, jobID string) (string, string, error) {
	sm.mu.RLock()
	site, ok := sm.sites[siteID]
	if !ok {
		sm.mu.RUnlock()
		return "", "fail", errors.New("site not found")
	}
	var job *siteCronJob
	for i := range site.Crons {
		if site.Crons[i].ID == jobID {
			j := site.Crons[i]
			job = &j
			break
		}
	}
	rootDir := site.RootDir
	sm.mu.RUnlock()
	if job == nil {
		return "", "fail", errors.New("cron job not found")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/bin/sh", "-c", job.Command)
	cmd.Dir = rootDir
	out, err := cmd.CombinedOutput()
	outStr := strings.TrimSpace(string(out))
	if len(outStr) > 600 {
		outStr = outStr[:600] + "…"
	}
	status := "ok"
	if err != nil {
		status = "fail"
		if outStr == "" {
			outStr = err.Error()
		}
	}

	sm.mu.Lock()
	if cur, exists := sm.sites[siteID]; exists {
		for i := range cur.Crons {
			if cur.Crons[i].ID == jobID {
				cur.Crons[i].LastRun = time.Now().Format("2006-01-02 15:04:05")
				cur.Crons[i].LastStatus = status
				cur.Crons[i].LastOutput = outStr
				break
			}
		}
		sm.sites[siteID] = cur
		_ = sm.saveLocked()
	}
	sm.mu.Unlock()
	return outStr, status, err
}

func (s *webServer) registerCPanelRoutes(mux *http.ServeMux) {
	// 1. Site Analytics (real status breakdown, top paths, top IPs, disk, traffic)
	mux.HandleFunc("GET /api/sites/analytics", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		id := r.URL.Query().Get("id")
		s.sites.mu.RLock()
		site, ok := s.sites.sites[id]
		rt := s.sites.running[id]
		s.sites.mu.RUnlock()
		if !ok {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "site not found"})
			return
		}
		var diskBytes int64
		fileCount := 0
		_ = filepath.WalkDir(site.RootDir, func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				fileCount++
				if info, e := d.Info(); e == nil {
					diskBytes += info.Size()
				}
			}
			return nil
		})

		c2, c3, c4, c5 := 0, 0, 0, 0
		pathHits := map[string]int{}
		ipHits := map[string]int{}
		var totalReqs, totalBytes, activeConns int64
		var bps float64
		uptime := "—"
		if rt != nil {
			totalReqs = rt.totalReqs.Load()
			totalBytes = rt.totalBytes.Load()
			activeConns = rt.activeConns.Load()
			bps = rt.sampleBps()
			uptime = time.Since(rt.startedAt).Round(time.Second).String()
			for _, lg := range rt.recentLogs() {
				switch {
				case lg.Status >= 500:
					c5++
				case lg.Status >= 400:
					c4++
				case lg.Status >= 300:
					c3++
				default:
					c2++
				}
				pathHits[lg.Path]++
				ipHits[lg.IP]++
			}
		}

		type kv struct {
			Key   string `json:"key"`
			Count int    `json:"count"`
		}
		topN := func(m map[string]int) []kv {
			arr := make([]kv, 0, len(m))
			for k, v := range m {
				arr = append(arr, kv{k, v})
			}
			sort.Slice(arr, func(i, j int) bool { return arr[i].Count > arr[j].Count })
			if len(arr) > 8 {
				arr = arr[:8]
			}
			return arr
		}

		writeJSONResp(w, http.StatusOK, map[string]any{
			"running":      rt != nil,
			"uptime":       uptime,
			"total_reqs":   totalReqs,
			"total_bytes":  totalBytes,
			"active_conns": activeConns,
			"bps":          bps,
			"disk_bytes":   diskBytes,
			"file_count":   fileCount,
			"maintenance":  site.Maintenance,
			"status_codes": map[string]int{"2xx": c2, "3xx": c3, "4xx": c4, "5xx": c5},
			"top_paths":    topN(pathHits),
			"top_ips":      topN(ipHits),
		})
	}))

	// 2. Pro File Operations: Search, Copy, Compress (.zip), Extract (.zip)
	mux.HandleFunc("GET /api/sites/file/search", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		id := r.URL.Query().Get("id")
		q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
		s.sites.mu.RLock()
		site, ok := s.sites.sites[id]
		s.sites.mu.RUnlock()
		if !ok {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "site not found"})
			return
		}
		type hitDTO struct {
			Name  string `json:"name"`
			Path  string `json:"path"`
			IsDir bool   `json:"is_dir"`
			Size  int64  `json:"size"`
			Perm  string `json:"perm"`
		}
		hits := []hitDTO{}
		_ = filepath.WalkDir(site.RootDir, func(p string, d os.DirEntry, err error) error {
			if err != nil || p == site.RootDir || len(hits) >= 100 {
				return nil
			}
			rel, _ := filepath.Rel(site.RootDir, p)
			relSlash := filepath.ToSlash(rel)
			if q == "" || strings.Contains(strings.ToLower(relSlash), q) {
				info, _ := d.Info()
				sz, perm := int64(0), "0600"
				if info != nil {
					sz = info.Size()
					perm = fmt.Sprintf("%04o", info.Mode().Perm())
				}
				hits = append(hits, hitDTO{Name: d.Name(), Path: relSlash, IsDir: d.IsDir(), Size: sz, Perm: perm})
			}
			return nil
		})
		writeJSONResp(w, http.StatusOK, map[string]any{"entries": hits})
	}))

	mux.HandleFunc("POST /api/sites/file/copy", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID   string `json:"id"`
			From string `json:"from"`
			To   string `json:"to"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		src, err := s.sites.jailPath(req.ID, req.From)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		dst, err := s.sites.jailPath(req.ID, req.To)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if err := copyRecursive(src, dst); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_copy", "ok", req.ID+": "+req.From+" -> "+req.To)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/sites/file/zip", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID     string `json:"id"`
			Dir    string `json:"dir"`
			Output string `json:"output"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		srcDir, _, err := s.sites.jailDir(req.ID, req.Dir)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		outRel := strings.TrimSpace(req.Output)
		if outRel == "" {
			outRel = fmt.Sprintf("archive-%s.zip", time.Now().Format("150405"))
		}
		if !strings.HasSuffix(strings.ToLower(outRel), ".zip") {
			outRel += ".zip"
		}
		dst, err := s.sites.jailPath(req.ID, outRel)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if err := zipDirectory(srcDir, dst); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_zip_create", "ok", req.ID+"/"+outRel)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "path": outRel})
	}))

	mux.HandleFunc("POST /api/sites/file/unzip", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID   string `json:"id"`
			Path string `json:"path"`
			Dir  string `json:"dir"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		full, err := s.sites.jailPath(req.ID, req.Path)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		raw, err := os.ReadFile(full)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		n, err := s.sites.DeployZip(req.ID, raw, req.Dir)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_unzip", "ok", fmt.Sprintf("%s/%s (%d files)", req.ID, req.Path, n))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "files": n})
	}))

	// 3. Backups & Snapshots (Create, List, Download, Restore, Delete)
	mux.HandleFunc("GET /api/sites/backups", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		id := r.URL.Query().Get("id")
		if !validName.MatchString(id) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid site id"})
			return
		}
		type bkpDTO struct {
			File string `json:"file"`
			Size int64  `json:"size"`
			Mod  string `json:"mod"`
		}
		out := []bkpDTO{}
		if entries, err := os.ReadDir(s.sites.backupDir(id)); err == nil {
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(e.Name(), ".zip") {
					continue
				}
				info, _ := e.Info()
				sz, mod := int64(0), ""
				if info != nil {
					sz = info.Size()
					mod = info.ModTime().Local().Format("2006-01-02 15:04:05")
				}
				out = append(out, bkpDTO{File: e.Name(), Size: sz, Mod: mod})
			}
		}
		sort.Slice(out, func(i, j int) bool { return out[i].File > out[j].File })
		writeJSONResp(w, http.StatusOK, map[string]any{"backups": out})
	}))

	mux.HandleFunc("POST /api/sites/backups/create", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID string `json:"id"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.ID) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid site id"})
			return
		}
		fname, sz, err := s.sites.CreateBackup(req.ID)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_backup_create", "ok", req.ID+"/"+fname)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "file": fname, "size": sz})
	}))

	mux.HandleFunc("GET /api/sites/backups/download", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		id := r.URL.Query().Get("id")
		file := filepath.Base(r.URL.Query().Get("file"))
		if !validName.MatchString(id) || !strings.HasSuffix(file, ".zip") {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		full := filepath.Join(s.sites.backupDir(id), file)
		if _, err := os.Stat(full); err != nil {
			http.Error(w, "backup not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", file))
		http.ServeFile(w, r, full)
	}))

	mux.HandleFunc("POST /api/sites/backups/restore", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID   string `json:"id"`
			File string `json:"file"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.ID) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		full := filepath.Join(s.sites.backupDir(req.ID), filepath.Base(req.File))
		raw, err := os.ReadFile(full)
		if err != nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "backup not found"})
			return
		}
		n, err := s.sites.DeployZip(req.ID, raw)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_backup_restore", "warn", fmt.Sprintf("%s <- %s (%d files)", req.ID, filepath.Base(req.File), n))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "files": n})
	}))

	mux.HandleFunc("POST /api/sites/backups/delete", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID   string `json:"id"`
			File string `json:"file"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.ID) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		full := filepath.Join(s.sites.backupDir(req.ID), filepath.Base(req.File))
		if err := os.Remove(full); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_backup_delete", "warn", req.ID+"/"+filepath.Base(req.File))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	// 4. Per-Site Cron Jobs (Save, Delete, Run Now)
	mux.HandleFunc("POST /api/sites/cron/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID          string `json:"id"`
			JobID       string `json:"job_id"`
			Name        string `json:"name"`
			IntervalMin int    `json:"interval_min"`
			Command     string `json:"command"`
			Enabled     bool   `json:"enabled"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.ID) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		if strings.TrimSpace(req.Command) == "" || req.IntervalMin < 1 || req.IntervalMin > 10080 {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "command and interval (1-10080 min) required"})
			return
		}
		s.sites.mu.Lock()
		site, ok := s.sites.sites[req.ID]
		if !ok {
			s.sites.mu.Unlock()
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "site not found"})
			return
		}
		jid := strings.TrimSpace(req.JobID)
		if jid == "" {
			jid = randomHex(6)
		}
		name := strings.TrimSpace(req.Name)
		if name == "" {
			name = "cron-" + jid[:4]
		}
		updated := false
		for i := range site.Crons {
			if site.Crons[i].ID == jid {
				site.Crons[i].Name = name
				site.Crons[i].IntervalMin = req.IntervalMin
				site.Crons[i].Command = strings.TrimSpace(req.Command)
				site.Crons[i].Enabled = req.Enabled
				updated = true
				break
			}
		}
		if !updated {
			site.Crons = append(site.Crons, siteCronJob{
				ID: jid, Name: name, IntervalMin: req.IntervalMin,
				Command: strings.TrimSpace(req.Command), Enabled: req.Enabled,
			})
		}
		s.sites.sites[req.ID] = site
		_ = s.sites.saveLocked()
		crons := append([]siteCronJob{}, site.Crons...)
		s.sites.mu.Unlock()

		s.auth.Audit(clientIPKey(r), sess.Username, "site_cron_save", "ok", req.ID+"/"+name)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "crons": crons})
	}))

	mux.HandleFunc("POST /api/sites/cron/delete", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID    string `json:"id"`
			JobID string `json:"job_id"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.ID) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		s.sites.mu.Lock()
		site, ok := s.sites.sites[req.ID]
		if !ok {
			s.sites.mu.Unlock()
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "site not found"})
			return
		}
		kept := make([]siteCronJob, 0, len(site.Crons))
		for _, j := range site.Crons {
			if j.ID != req.JobID {
				kept = append(kept, j)
			}
		}
		site.Crons = kept
		s.sites.sites[req.ID] = site
		_ = s.sites.saveLocked()
		s.sites.mu.Unlock()
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "crons": kept})
	}))

	mux.HandleFunc("POST /api/sites/cron/run", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID    string `json:"id"`
			JobID string `json:"job_id"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.ID) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		out, status, _ := s.sites.execCronJob(req.ID, req.JobID)
		s.auth.Audit(clientIPKey(r), sess.Username, "site_cron_run", status, req.ID+"/"+req.JobID)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": status == "ok", "status": status, "output": out})
	}))

	// 5. Per-Site .env Secrets Manager (stored 0600, blocked from HTTP with 403)
	mux.HandleFunc("GET /api/sites/env", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		id := r.URL.Query().Get("id")
		full, err := s.sites.jailPath(id, ".env")
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		raw, _ := os.ReadFile(full)
		type envPair struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		}
		pairs := []envPair{}
		for _, ln := range strings.Split(string(raw), "\n") {
			ln = strings.TrimSpace(ln)
			if ln == "" || strings.HasPrefix(ln, "#") {
				continue
			}
			if k, v, ok := strings.Cut(ln, "="); ok {
				pairs = append(pairs, envPair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)})
			}
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"pairs": pairs, "raw": string(raw)})
	}))

	mux.HandleFunc("POST /api/sites/env/save", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID    string `json:"id"`
			Pairs []struct {
				Key   string `json:"key"`
				Value string `json:"value"`
			} `json:"pairs"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		full, err := s.sites.jailPath(req.ID, ".env")
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		var b strings.Builder
		for _, p := range req.Pairs {
			k := strings.TrimSpace(p.Key)
			if k == "" || strings.ContainsAny(k, "\r\n=") {
				continue
			}
			v := strings.ReplaceAll(strings.ReplaceAll(p.Value, "\r", ""), "\n", "")
			b.WriteString(k + "=" + v + "\n")
		}
		if err := os.WriteFile(full, []byte(b.String()), 0600); err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "site_env_save", "ok", req.ID+"/.env")
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	// 6. Clear Live Access Logs
	mux.HandleFunc("POST /api/sites/logs/clear", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID string `json:"id"`
		}
		if err := readJSONBody(r, &req); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid body"})
			return
		}
		s.sites.mu.RLock()
		rt := s.sites.running[req.ID]
		s.sites.mu.RUnlock()
		if rt != nil {
			rt.logMu.Lock()
			rt.logs = nil
			rt.logMu.Unlock()
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	// Helper to ensure net package is referenced if needed
	_ = net.IPv4zero
}
