package main

import (
	"app/linka/internal/mesh"
	"bytes"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

type handshakeLog struct {
	mu      sync.Mutex
	partial string
	values  map[string]int64
}

func (h *handshakeLog) Write(b []byte) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	lines := strings.Split(h.partial+string(b), "\n")
	h.partial = lines[len(lines)-1]
	for _, line := range lines[:len(lines)-1] {
		if !strings.HasPrefix(line, "HS ") {
			continue
		}
		h.values = map[string]int64{}
		fields := strings.Fields(line)
		for i := 1; i+1 < len(fields); i += 2 {
			ts, _ := strconv.ParseInt(fields[i+1], 10, 64)
			h.values[fields[i]] = ts
		}
	}
	return len(b), nil
}
func (h *handshakeLog) summary(pub string) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if pub != "" {
		ts, ok := h.values[pub]
		if !ok {
			return "Peer not in active tunnel"
		}
		if ts == 0 {
			return "No handshake yet"
		}
		return fmt.Sprintf("Last handshake: %ds ago", max(int64(0), time.Now().Unix()-ts))
	}
	recent := 0
	for _, ts := range h.values {
		if ts > 0 && time.Now().Unix()-ts <= 180 {
			recent++
		}
	}
	return fmt.Sprintf("Handshake <3 min: %d / %d", recent, len(h.values))
}

type inviteEnded struct{ err error }
type joinedPanel struct{ network, member, id, ip, problem string }

func enrollPanel(link string) tea.Cmd {
	return func() tea.Msg {
		path, e := os.Executable()
		if e != nil {
			return joinedPanel{problem: e.Error()}
		}
		cmd := exec.Command(path, "mesh", "join")
		cmd.Env = append(os.Environ(), "LINKA_ENROLL=1")
		cmd.Stdin = strings.NewReader(link + "\n")
		var b bytes.Buffer
		cmd.Stderr = &b
		out, e := cmd.Output()
		if e != nil {
			return joinedPanel{problem: clean(strings.TrimSpace(strings.TrimPrefix(b.String(), "Paste trusted linka:// invitation:")))}
		}
		f := strings.Fields(string(out))
		if len(f) != 4 {
			return joinedPanel{problem: "Check the saved network"}
		}
		return joinedPanel{f[0], f[1], f[2], f[3], ""}
	}
}
func (m *model) joined(v joinedPanel) tea.Cmd {
	m.mode = ""
	m.input = ""
	if v.problem != "" {
		m.meshError = v.problem
		return nil
	}
	m.reloadMesh()
	for i, n := range m.nets {
		if n.ID == v.network {
			m.pick = i
			m.label = n.Name
		}
	}
	m.group = v.network
	m.member = v.member
	m.owner = "Local"
	m.rosterAction("")
	m.wireID = v.id
	m.wireName = "Local"
	m.wireIP = v.ip
	m.wireLoad()
	if os.Geteuid() == 0 {
		return m.wireStart(wireReady{v.id, "51828", nil})
	}
	return tea.ExecProcess(exec.Command("/usr/bin/sudo", "-v"), func(e error) tea.Msg { return wireReady{v.id, "51828", e} })
}
func (m *model) invitePanel() tea.Cmd {
	host, guest := m.wireRunning, m.wireID
	if !strings.HasPrefix(mesh.LinkStats(host), "Interface UP") {
		m.wireError = "Start the host tunnel in this panel first"
		return nil
	}
	path, e := os.Executable()
	if e != nil {
		m.wireError = e.Error()
		return nil
	}
	addr := strings.TrimSpace(m.input) + ":" + m.wirePort
	m.input = ""
	m.mode = ""
	return tea.ExecProcess(exec.Command(path, "mesh", "invite", host, guest, addr), func(e error) tea.Msg { return inviteEnded{e} })
}
