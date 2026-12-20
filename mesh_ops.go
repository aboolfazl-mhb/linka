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
	inner := w - 4
	var rows []string
	if m.problem != "" {
		rows = append(rows, u.danger("✗ "+m.problem))
	}
	switch m.ops {
	case "Health":
		v := m.health
		if v.At.IsZero() {
			rows = append(rows, u.muted("↻ Reading local mesh state…"))
			break
		}
		ifStatus := u.muted(fmt.Sprintf("%d / %d", v.Up, v.Local))
		if v.Up > 0 {
			ifStatus = u.success(fmt.Sprintf("● %d / %d UP", v.Up, v.Local))
		}
		rows = append(rows,
			u.pair(u.accent(v.Name), u.info(v.CIDR), inner),
			u.divider(inner),
			u.kv("Interfaces", ifStatus+u.muted(fmt.Sprintf(" · %d peers", v.Remote)), inner),
		)
		if strings.TrimSpace(m.rate) != "" {
			rows = append(rows, u.kv("Live rate", u.info(m.rate), inner))
		}
		rows = append(rows,
			u.kv("Traffic", u.info("↓ "+usageSize(int64(v.RX)))+"  "+u.secondary("↑ "+usageSize(int64(v.TX))), inner),
			u.divider(inner),
			u.kv("Topology", u.bold(fmt.Sprintf("%d members", v.Members))+u.muted(" · ")+u.bold(fmt.Sprintf("%d devices", v.Devices)), inner),
		)
		dis := u.muted(fmt.Sprintf("%d disabled", v.Disabled))
		if v.Disabled > 0 {
			dis = u.warning(fmt.Sprintf("%d disabled", v.Disabled))
		}
		unp := u.muted(fmt.Sprintf("%d unpaired", v.Unpaired))
		if v.Unpaired > 0 {
			unp = u.warning(fmt.Sprintf("%d unpaired", v.Unpaired))
		}
		rows = append(rows, u.kv("Flags", dis+u.muted(" · ")+unp, inner))
		if m.stats != nil && m.wireJob != nil && m.wireNetwork == m.nets[m.pick].ID {
			rows = append(rows, u.kv("Handshake", u.success(m.stats.summary("")), inner))
		}
		for _, issue := range v.Issues {
			rows = append(rows, u.danger("▲ "+issue))
		}
		rows = append(rows, "", u.muted("Updated "+v.At.Format("15:04:05")))
	case "Relay":
		st := u.tag("○ STOPPED", u.p.Muted)
		if m.server != nil {
			st = u.tag("● RUNNING", u.p.Success)
		}
		rows = append(rows,
			u.pair(u.accent("Relay host"), st, inner),
			u.divider(inner),
		)
		if strings.TrimSpace(m.relayStatus) != "" {
			rows = append(rows, u.text(m.relayStatus))
		}
		if m.server == nil {
			rows = append(rows,
				"",
				u.pair(u.keycap("Enter", "Start relay"), u.muted("Bind local IPv4:port"), inner),
				u.kv("Example", u.info("192.168.1.5:44220"), inner),
			)
		} else {
			rows = append(rows, "", u.keys(inner, [2]string{"D", "Stop relay"}, [2]string{"Q", "Quit"}))
			if m.tickets[1] != "" {
				rows = append(rows, u.pair(u.keycap("1 / 2", "Private ticket"), u.muted("Show or hide"), inner))
			}
		}
	case "Via":
		rows = append(rows,
			u.pair(u.accent("Via relay"), u.tag("UDP 51828", u.p.Info), inner),
			u.kv("Remote peer", u.bold(m.wireName), inner),
			u.divider(inner),
		)
		if len(m.clients) == 0 {
			rows = append(rows, u.muted("No enabled local identity available"))
		}
		for i := max(0, m.client-max(1, h-8)); i < len(m.clients); i++ {
			v := m.clients[i]
			if i == m.client {
				rows = append(rows, u.selectRow(u.pair("▸ "+v.Name, v.IP, inner), inner))
			} else {
				rows = append(rows, u.pair("  "+u.text(v.Name), u.info(v.IP), inner))
			}
		}
	}
	return u.card(m.ops, "Mesh", rows, h, w, true)
}
