package main

import (
	"app/linka/internal/mesh"
	"bufio"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type operations struct {
	usagePanel
	historyPanel
	ops                string
	epoch              int
	health             mesh.Health
	rate, problem      string
	server             *exec.Cmd
	tickets            [2]string
	reveal             int
	relayStatus        string
	clients            []mesh.Entry
	client             int
	ticket             string
	viaID, wireNetwork string
}
type healthResult struct {
	epoch int
	h     mesh.Health
	err   error
}

func (m *model) healthPoll(delay time.Duration) tea.Cmd {
	id, epoch, dir := m.nets[m.pick].ID, m.epoch, filepath.Dir(m.dir)
	return func() tea.Msg {
		time.Sleep(delay)
		var h mesh.Health
		s, e := mesh.Open(dir)
		if e == nil {
			defer s.Close()
			h, e = s.Health(id)
		}
		return healthResult{epoch, h, e}
	}
}

type relayEvent struct {
	job      *exec.Cmd
	line     string
	finished bool
	next     chan relayEvent
}

func relayNext(ch chan relayEvent) tea.Cmd { return func() tea.Msg { return <-ch } }
func (m *model) stopHost() {
	if m.server != nil {
		m.server.Process.Signal(os.Interrupt)
	}
}
func (m *model) launchHost() tea.Cmd {
	path, e := os.Executable()
	if e != nil {
		m.problem = e.Error()
		return nil
	}
	c := exec.Command(path, "mesh", "relay", strings.TrimSpace(m.input))
	p, e := c.StdoutPipe()
	var errout strings.Builder
	c.Stderr = &errout
	if e == nil {
		e = c.Start()
	}
	if e != nil {
		m.problem = e.Error()
		return nil
	}
	m.server = c
	m.input = ""
	m.mode = ""
	m.relayStatus = "Starting"
	m.reveal = 0
	m.tickets = [2]string{}
	ch := make(chan relayEvent, 6)
	go func() {
		scan := bufio.NewScanner(p)
		for scan.Scan() {
			ch <- relayEvent{c, scan.Text(), false, ch}
		}
		e := c.Wait()
		line := "Stopped"
		if e != nil && !strings.Contains(e.Error(), "interrupt") {
			line = strings.TrimSpace(errout.String())
			if line == "" {
				line = "Relay exited"
			}
		}
		ch <- relayEvent{c, line, true, ch}
	}()
	return relayNext(ch)
}
func (m *model) hostEvent(v relayEvent) tea.Cmd {
	if m.server != v.job {
		return nil
	}
	if v.finished {
		m.server = nil
		m.tickets = [2]string{}
		m.reveal = 0
		m.relayStatus = clean(v.line)
		return nil
	}
	if strings.HasPrefix(v.line, "linka://relay/") {
		if m.tickets[0] == "" {
			m.tickets[0] = v.line
		} else {
			m.tickets[1] = v.line
		}
		m.relayStatus = "Waiting · tickets expire in 5 min"
	} else {
		m.relayStatus = clean(v.line)
		m.tickets = [2]string{}
		m.reveal = 0
	}
	return relayNext(v.next)
}
func (m *model) opsKey(v tea.KeyMsg) tea.Cmd {
	if m.ops == "Usage" {
		return m.usageKey(v)
	}
	k := strings.ToLower(v.String())
	if m.ops == "History" {
		return m.dailyKey(k)
	}
	m.problem = ""
	if m.mode != "" {
		switch k {
		case "esc":
			m.mode = ""
			m.input = ""
		case "backspace":
			r := []rune(m.input)
			if len(r) > 0 {
				m.input = string(r[:len(r)-1])
			}
		case "enter":
			if m.mode == "Bind IPv4:port" {
				return m.launchHost()
			}
			m.input = strings.Join(strings.Fields(m.input), "")
			if !strings.HasPrefix(strings.TrimSpace(m.input), "linka://relay/") {
				m.problem = "Paste a relay ticket"
				return nil
			}
			m.ticket = strings.TrimSpace(m.input)
			m.input = ""
			m.mode = ""
			m.ops = ""
			id := m.clients[m.client].ID
			if os.Geteuid() == 0 {
				return m.wireStart(wireReady{id, "51828", nil})
			}
			return tea.ExecProcess(exec.Command("/usr/bin/sudo", "-v"), func(e error) tea.Msg { return wireReady{id, "51828", e} })
		default:
			if v.Type == tea.KeyRunes && len(m.input)+len(string(v.Runes)) <= 512 {
				m.input += clean(string(v.Runes))
			}
		}
		return nil
	}
	switch k {
	case "esc", "left":
		m.epoch++
		m.ops = ""
		m.reveal = 0
	case "q":
		return tea.Quit
	case "r":
		if m.ops == "Health" {
			m.epoch++
			return m.healthPoll(0)
		}
	case "d":
		if m.ops == "Relay" {
			m.stopHost()
		}
	case "1", "2":
		if m.ops == "Relay" && m.tickets[1] != "" {
			n := int(k[0] - '0')
			if m.reveal == n {
				n = 0
			}
			m.reveal = n
		}
	case "up", "k":
		m.client = max(0, m.client-1)
	case "down", "j":
		m.client = max(0, min(len(m.clients)-1, m.client+1))
	case "enter":
		if m.ops == "Relay" && m.server == nil {
			m.mode = "Bind IPv4:port"
			m.input = ""
		}
		if m.ops == "Via" && len(m.clients) > 0 {
			m.mode = "Relay ticket"
			m.input = ""
		}
	}
	return nil
}
func (m *model) chooseVia() {
	if m.wireJob != nil {
		m.wireError = "Stop the existing panel tunnel first"
		return
	}
	s, e := mesh.Open(filepath.Dir(m.dir))
	if e == nil {
		defer s.Close()
		m.clients, e = s.Locals(m.wireID)
	}
	if e != nil {
		m.wireError = e.Error()
		return
	}
	m.ops = "Via"
	m.client = 0
	m.problem = ""
}
func (m model) opsCard(h, w int) []string {
	if m.ops == "Usage" {
		return m.usageCard(h, w)
	}
	if m.ops == "History" {
		return m.dailyCard(h, w)
	}
	u := m.ui()
	var rows []string
	if m.problem != "" {
		rows = append(rows, u.danger(m.problem))
	}
	switch m.ops {
	case "Health":
		v := m.health
		if v.At.IsZero() {
			rows = append(rows, "Reading local state…")
			break
		}
		rows = append(rows, u.accent(v.Name+"  "+v.CIDR), fmt.Sprintf("Interfaces UP %d/%d · Peers %d", v.Up, v.Local, v.Remote), m.rate, fmt.Sprintf("RX %d B · TX %d B", v.RX, v.TX), u.divider(w-4), fmt.Sprintf("%d members · %d devices", v.Members, v.Devices), fmt.Sprintf("%d disabled · %d unpaired", v.Disabled, v.Unpaired))
		if m.stats != nil && m.wireJob != nil && m.wireNetwork == m.nets[m.pick].ID {
			rows = append(rows, m.stats.summary(""))
		}
		for _, issue := range v.Issues {
			rows = append(rows, u.danger(issue))
		}
		rows = append(rows, u.muted("Updated "+v.At.Format("15:04:05")))
	case "Relay":
		rows = append(rows, u.accent("Relay host"), m.relayStatus)
		if m.server == nil {
			rows = append(rows, "Enter  Start on local IPv4:port", "Example: 192.168.1.5:44220")
		} else {
			rows = append(rows, "D Stop · Q Quit stops relay")
			if m.tickets[1] != "" {
				rows = append(rows, "1 / 2   Show or hide private ticket")

			}
		}
	case "Via":
		rows = append(rows, "Remote  "+m.wireName, "Select local device · UDP 51828")
		if len(m.clients) == 0 {
			rows = append(rows, "No enabled local identity")
		}
		for i := max(0, m.client-max(1, h-7)); i < len(m.clients); i++ {
			v := m.clients[i]
			line := u.pair(v.Name, v.IP, w-4)
			if i == m.client {
				line = u.selectRow(line, w-4)
			}
			rows = append(rows, line)
		}
	}
	return u.card(m.ops, "Mesh", rows, h, w, true)
}
