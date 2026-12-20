package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

var validDockerID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$`)
var hostPortRe = regexp.MustCompile(`(?:0\.0\.0\.0|127\.0\.0\.1|\[::\]):(\d+)->`)

type dockerContainerDTO struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Image    string `json:"image"`
	State    string `json:"state"`
	Status   string `json:"status"`
	Ports    string `json:"ports"`
	HostPort string `json:"host_port"`
	Networks string `json:"networks"`
	CPU      string `json:"cpu"`
	Mem      string `json:"mem"`
}

type dockerNetworkDTO struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Driver string `json:"driver"`
	Scope  string `json:"scope"`
}

func runDockerCmd(timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "docker", args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func (s *webServer) registerDockerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/docker", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		psOut, err := runDockerCmd(6*time.Second, "ps", "-a", "--format", "{{json .}}")
		if err != nil {
			hint := ""
			if strings.Contains(strings.ToLower(psOut), "permission denied") {
				hint = "Run on server: sudo usermod -aG docker $USER && systemctl --user restart linka-web.service"
			}
			writeJSONResp(w, http.StatusOK, map[string]any{
				"available":  false,
				"error":      psOut,
				"hint":       hint,
				"containers": []dockerContainerDTO{},
				"networks":   []dockerNetworkDTO{},
			})
			return
		}

		// Optional live CPU/Mem stats for running containers
		statsMap := map[string][2]string{}
		if stOut, serr := runDockerCmd(5*time.Second, "stats", "--no-stream", "--format", "{{json .}}"); serr == nil {
			for _, ln := range strings.Split(stOut, "\n") {
				ln = strings.TrimSpace(ln)
				if ln == "" {
					continue
				}
				var st struct {
					Name    string `json:"Name"`
					CPUPerc string `json:"CPUPerc"`
					MemUsage string `json:"MemUsage"`
				}
				if json.Unmarshal([]byte(ln), &st) == nil && st.Name != "" {
					statsMap[st.Name] = [2]string{st.CPUPerc, st.MemUsage}
				}
			}
		}

		containers := []dockerContainerDTO{}
		for _, ln := range strings.Split(psOut, "\n") {
			ln = strings.TrimSpace(ln)
			if ln == "" {
				continue
			}
			var raw struct {
				ID       string `json:"ID"`
				Names    string `json:"Names"`
				Image    string `json:"Image"`
				State    string `json:"State"`
				Status   string `json:"Status"`
				Ports    string `json:"Ports"`
				Networks string `json:"Networks"`
			}
			if json.Unmarshal([]byte(ln), &raw) != nil {
				continue
			}
			hp := ""
			if m := hostPortRe.FindStringSubmatch(raw.Ports); len(m) > 1 {
				hp = m[1]
			}
			st := statsMap[raw.Names]
			containers = append(containers, dockerContainerDTO{
				ID:       raw.ID,
				Name:     raw.Names,
				Image:    raw.Image,
				State:    raw.State,
				Status:   raw.Status,
				Ports:    raw.Ports,
				HostPort: hp,
				Networks: raw.Networks,
				CPU:      st[0],
				Mem:      st[1],
			})
		}

		networks := []dockerNetworkDTO{}
		if netOut, nerr := runDockerCmd(4*time.Second, "network", "ls", "--format", "{{json .}}"); nerr == nil {
			for _, ln := range strings.Split(netOut, "\n") {
				ln = strings.TrimSpace(ln)
				if ln == "" {
					continue
				}
				var raw struct {
					ID     string `json:"ID"`
					Name   string `json:"Name"`
					Driver string `json:"Driver"`
					Scope  string `json:"Scope"`
				}
				if json.Unmarshal([]byte(ln), &raw) == nil && raw.Name != "" {
					networks = append(networks, dockerNetworkDTO{
						ID: raw.ID, Name: raw.Name, Driver: raw.Driver, Scope: raw.Scope,
					})
				}
			}
		}

		writeJSONResp(w, http.StatusOK, map[string]any{
			"available":  true,
			"containers": containers,
			"networks":   networks,
		})
	}))

	mux.HandleFunc("POST /api/docker/action", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			ID     string `json:"id"`
			Action string `json:"action"` // start | stop | restart
		}
		if err := readJSONBody(r, &req); err != nil || !validDockerID.MatchString(req.ID) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid container id"})
			return
		}
		switch req.Action {
		case "start", "stop", "restart":
		default:
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid action"})
			return
		}
		out, err := runDockerCmd(20*time.Second, req.Action, req.ID)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "docker_"+req.Action, "ok", req.ID)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": fmt.Sprintf("Container %s: %sed", req.ID, req.Action)})
	}))

	mux.HandleFunc("GET /api/docker/logs", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		id := r.URL.Query().Get("id")
		if !validDockerID.MatchString(id) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid container id"})
			return
		}
		out, err := runDockerCmd(8*time.Second, "logs", "--tail", "150", id)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		lines := []string{}
		for _, ln := range strings.Split(out, "\n") {
			if strings.TrimSpace(ln) != "" {
				lines = append(lines, clean(ln))
			}
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"lines": lines})
	}))

	mux.HandleFunc("POST /api/docker/publish", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Name     string `json:"name"`
			HostPort string `json:"host_port"`
			UseTLS   bool   `json:"use_tls"`
		}
		if err := readJSONBody(r, &req); err != nil || strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.HostPort) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "name and host_port required"})
			return
		}
		site, err := s.sites.Create(siteCreateOpts{
			Name:        req.Name,
			Mode:        "proxy",
			ProxyTarget: "http://127.0.0.1:" + strings.TrimSpace(req.HostPort),
			UseTLS:      req.UseTLS,
		})
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "docker_publish_site", "ok", fmt.Sprintf("%s -> :%s", site.ID, req.HostPort))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "site": site})
	}))
}
