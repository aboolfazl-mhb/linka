package main

import (
	"app/linka/internal/mesh"
	"bytes"

	tea "github.com/charmbracelet/bubbletea"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

type wirePanel struct {
	wirePort                                                                string
	stats                                                                   *handshakeLog
	wireID, wireName, wireIP, wirePub, wireEndpoint, wirePending, wireError string
	wireLocal                                                               bool
	wireJob                                                                 *exec.Cmd
	wireRunning                                                             string
}
type wireReady struct {
	id, port string
	err      error
}
type wireExit struct {
	job *exec.Cmd
	msg string
}

func (m *model) wireLoad() {
	s, e := mesh.Open(filepath.Dir(m.dir))
	if e == nil {
		defer s.Close()
		m.wirePub, m.wireEndpoint, m.wireLocal, e = s.Identity(m.wireID)
	}
	m.wireError = ""
	if e != nil {
		m.wireError = e.Error()
	}
}
func (m *model) wireDo(op string, args ...string) {
	path, e := os.Executable()
	if e != nil {
		m.wireError = e.Error()
		return
	}
	c := exec.Command(path, append([]string{"mesh", "tunnel", op, m.wireID}, args...)...)
	var errout bytes.Buffer
	c.Stderr = &errout
	if e = c.Run(); e != nil {
		m.wireError = strings.TrimSpace(errout.String())
		if m.wireError == "" {
			m.wireError = e.Error()
		}
		return
	}
	m.mode = ""
	m.input = ""
	m.wireLoad()
}
func (m *model) wireStart(v wireReady) tea.Cmd {
	ticket := m.ticket
	m.ticket = ""
	if v.err != nil {
		m.wireError = "Authorization cancelled"
		return nil
	}
	if m.wireJob != nil || (ticket == "" && v.id != m.wireID) {
		return nil
	}
	path, e := os.Executable()
	if e != nil {
		m.wireError = e.Error()
		return nil
	}
	c := exec.Command(path, "mesh", "tunnel", "run", v.id, v.port)
	if ticket != "" {
		c = exec.Command(path, "mesh", "via", v.id, m.wireID, v.port)
		c.Stdin = strings.NewReader(ticket + "\n")
		m.viaID = m.wireID
	}
	m.wireNetwork = m.group
	c.Env = append(os.Environ(), "LINKA_PANEL=1")
	var buf bytes.Buffer
	c.Stderr = &buf
	m.stats = &handshakeLog{}
	c.Stdout = m.stats
	m.wirePort = v.port
	if e = c.Start(); e != nil {
		m.wireError = e.Error()
		return nil
	}
	m.wireJob = c
	m.wireRunning = v.id
	return func() tea.Msg {
		err := c.Wait()
		msg := strings.TrimSpace(buf.String())
		if err != nil && msg == "" {
			msg = err.Error()
		}
		return wireExit{c, msg}
	}
}
func (m *model) wireStop() {
	if m.wireJob != nil {
		m.wireJob.Process.Signal(syscall.SIGTERM)
	}
}
func (m *model) wireKey(v tea.KeyMsg) tea.Cmd {
	k := strings.ToLower(v.String())
	m.wireError = ""
	if m.mode != "" {
		switch k {
		case "esc":
			m.mode = ""
			m.input = ""
		case "backspace":
			if len(m.input) > 0 {
				r := []rune(m.input)
				m.input = string(r[:len(r)-1])
			}
		case "enter":
			switch m.mode {
			case "Host LAN IPv4":
				return m.invitePanel()
			case "Public key":
				if len(strings.TrimSpace(m.input)) != 44 {
					m.wireError = "Expected a 44-character public key"
					return nil
				}
				m.wirePending = strings.TrimSpace(m.input)
				m.input = ""
				m.mode = "IPv4:port or -"
			case "IPv4:port or -":
				m.wireDo("peer", m.wirePending, strings.TrimSpace(m.input))
			case "Type FORGET":
				if m.input == "FORGET" {
					m.wireDo("forget")
				} else {
					m.wireError = "Type FORGET to confirm"
				}
			case "UDP port":
				port := m.input
				if port == "" {
					port = "51828"
				}
				n, e := strconv.Atoi(port)
				if e != nil || n < 1024 || n > 65535 {
					m.wireError = "UDP port must be 1024–65535"
					return nil
				}
				m.mode = ""
				m.input = ""
				id := m.wireID
				if os.Geteuid() == 0 {
					return m.wireStart(wireReady{id, port, nil})
				}
				return tea.ExecProcess(exec.Command("/usr/bin/sudo", "-v"), func(e error) tea.Msg { return wireReady{id, port, e} })
			}
		default:
			if v.Type == tea.KeyRunes && len(m.input)+len(string(v.Runes)) <= 128 {
				m.input += clean(string(v.Runes))
			}
		}
		return nil
	}
	switch k {
	case "esc", "left":
		m.wireID = ""
		m.rosterAction("")
	case "i":
		if m.wirePub == "" {
			if m.wireJob == nil {
				m.wireError = "Start the host tunnel in this panel first"
			} else {
				m.mode = "Host LAN IPv4"
				m.input = ""
			}
		}
	case "v":
		if !m.wireLocal && m.wirePub != "" {
			m.chooseVia()
		}
	case "g":
		if m.wirePub == "" {
			m.wireDo("key")
		}
	case "p":
		if !m.wireLocal {
			m.mode = "Public key"
			m.input = ""
		}
	case "f":
		if !m.wireLocal && m.wirePub != "" {
			m.mode = "Type FORGET"
			m.input = ""
		}
	case "r":
		m.wireLoad()
	case "enter":
		if !m.wireLocal {
			m.wireError = "Generate a local key first"
		} else if m.wireJob != nil {
			m.wireError = "Stop the running tunnel first"
		} else {
			m.mode = "UDP port"
			m.input = ""
		}
	case "d":
		if m.wireRunning == m.wireID || m.viaID == m.wireID {
			m.wireStop()
		} else {
			m.wireError = "No tunnel started here for this device"
		}
	case "q":
		return tea.Quit
	}
	return nil
}
func (m model) wireCard(h, w int) []string {
	u := m.ui()
	status := "Unconfigured"
	if m.wireLocal {
		status = "Local"
	} else if m.wirePub != "" {
		status = "Remote"
	}
	rows := []string{u.accent(m.wireName + "   " + m.wireIP), m.wireID}
	if m.wireError != "" {
		rows = append(rows, u.danger(m.wireError))
	}
	if m.stats != nil && m.wireJob != nil {
		if m.wireRunning == m.wireID {
			rows = append(rows, m.stats.summary(""))
		} else if !m.wireLocal && m.wirePub != "" {
			rows = append(rows, m.stats.summary(m.wirePub))
		}
	}
	if m.wirePub == "" {
		rows = append(rows, "G  Generate local identity", "P  Register remote public key", "I  Invite using active host")
	} else {
		if m.wireLocal {
			rows = append(rows, mesh.LinkStats(m.wireID), "Enter  Start (default UDP 51828)", "D  Stop this panel's tunnel", "Closing Linka stops this session.")
		} else {
			if m.viaID == m.wireID && m.wireJob != nil {
				rows = append(rows, "Relay · "+mesh.LinkStats(m.wireRunning))
			}
			rows = append(rows, "Endpoint  "+m.wireEndpoint, "P  Replace peer   F  Forget", "V  Via relay   D  Stop")
		}
		rows = append(rows, u.muted("Public key"))
		for key := m.wirePub; len(key) > 0; {
			n := min(len(key), max(1, w-4))
			rows = append(rows, key[:n])
			key = key[n:]
		}
	}
	return u.card("WireGuard", status, rows, h, w, true)
}
