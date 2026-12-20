package main

import (
	"errors"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"net"
	"os"
	"sort"
	"strings"
	"time"
)

type exitChoice struct {
	key, label, code string
	score            int
}

func exitTitle(value string) string {
	switch value {
	case "":
		return "LAN only"
	case directExit:
		return "Direct IPv4"
	}
	if strings.HasPrefix(value, "@") {
		return "Auto country | " + strings.TrimPrefix(value, "@")
	}
	return "Profile | " + value
}
func (m model) selectedExit(c reservation) string {
	title := exitTitle(c.Exit)
	if a, ok := m.book.Clients[c.ID]; ok && m.clientLive && c.viaProfile() {
		if a.SelectedExit != "" && a.SelectedExit != c.Exit {
			title += " > " + clean(a.SelectedExit)
		}
		if a.ExitDown {
			title += " | ENGINE DOWN"
		}
	}
	return title
}
func exitOptions(dir string) []exitChoice {
	entries, _ := os.ReadDir(dir)
	geo := loadProxyCache(dir)
	cat := catalogFor(dir)
	hist := loadHist(dir)
	var options []exitChoice
	codes := map[string]bool{}
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || cat.Hidden[id] {
			continue
		}
		out := eligible(dir, id)
		if out == nil {
			continue
		}
		title := titleFor(dir, id)
		code, title := country(title)
		addr := net.JoinHostPort(fmt.Sprint(out["server"]), fmt.Sprint(out["server_port"]))
		if local := geo[addr].Code; len(local) == 2 {
			code = local
		}
		if len(code) == 2 {
			codes[code] = true
		}
		sample := hist.last(id)
		score := sample.Score
		if sample.MS == 0 && !sample.At.IsZero() {
			score = -1
		}
		label := fmt.Sprintf("%s  %s  %s", code, id, strings.ToUpper(fmt.Sprint(out["type"])))
		if id != title {
			label += "  " + clean(title)
		}
		options = append(options, exitChoice{id, label, code, score})
	}
	sort.SliceStable(options, func(i, j int) bool {
		if options[i].code != options[j].code {
			return options[i].code < options[j].code
		}
		return options[i].score > options[j].score
	})
	list := []exitChoice{{key: "", label: "LAN only | no Internet route"}, {key: directExit, label: "Direct | server Internet (IPv4)"}}
	for _, opt := range options {
		if codes[opt.code] {
			list = append(list, exitChoice{key: "@" + opt.code, label: "Auto " + opt.code + " | best saved health at startup"})
			delete(codes, opt.code)
		}
	}
	return append(list, options...)
}
func selectExit(id string, options []exitChoice) (string, error) {
	if !strings.HasPrefix(id, "@") || id == directExit {
		return id, nil
	}
	for _, o := range options {
		if o.code != "" && "@"+o.code == id && o.score >= 0 {
			return o.key, nil
		}
	}
	return "", errors.New("no eligible country profile; refresh HTTPS checks or choose another exit")
}
func (m model) exitMatches() []exitChoice {
	var list []exitChoice
	query := strings.ToLower(strings.TrimSpace(m.input))
	for _, v := range m.exitMenu {
		if strings.Contains(strings.ToLower(v.label), query) {
			list = append(list, v)
		}
	}
	return list
}
func (m *model) exitKey(v tea.KeyMsg, a accessServer) bool {
	if !m.clientsOpen || len(m.reserved) == 0 {
		return false
	}
	c := m.reserved[m.clientPos]
	if m.mode == "" && strings.EqualFold(v.String(), "e") {
		if tcpLive(a.ID) {
			m.notice = time.Now().Add(5 * time.Second)
			m.msg = "Stop this listener before editing"
			return true
		}
		m.revealAddress = false
		m.exitMenu = exitOptions(m.dir)
		m.exitPos = 0
		for i, o := range m.exitMenu {
			if o.key == c.Exit {
				m.exitPos = i
			}
		}
		m.input = ""
		m.msg = ""
		m.mode = "Client exit"
		return true
	}
	if m.mode != "Client exit" {
		return false
	}
	list := m.exitMatches()
	m.msg = ""
	switch v.String() {
	case "esc":
	case "up", "down":
		step := 1
		if v.String() == "up" {
			step = -1
		}
		m.exitPos = max(0, min(len(list)-1, m.exitPos+step))
		return true
	case "enter":
		if len(list) == 0 || tcpLive(a.ID) {
			m.msg = "Stop server and select a valid exit"
			return true
		}
		choice := list[m.exitPos]
		if err := changed(db.Exec("INSERT INTO access_exits(client,selection) SELECT id,? FROM access_reservations WHERE id=? AND server=? ON CONFLICT(client) DO UPDATE SET selection=excluded.selection", choice.key, c.ID, a.ID)); err != nil {
			m.msg = err.Error()
			return true
		}
		m.qrFile = ""
		m.reloadAccess(a.ID)
	case " ":
		if len(m.input) < 80 {
			m.input += " "
		}
		m.exitPos = 0
		return true
	case "ctrl+u":
		m.input = ""
		m.exitPos = 0
		return true
	case "backspace":
		r := []rune(m.input)
		if len(r) > 0 {
			m.input = string(r[:len(r)-1])
		}
		m.exitPos = 0
		return true
	default:
		if v.Type == tea.KeyRunes && len(m.input) < 80 {
			m.input += clean(string(v.Runes))
			m.exitPos = 0
		}
		return true
	}
	m.input = ""
	m.mode = ""
	m.exitMenu = nil
	return true
}
func (m model) exitCard(h, w int) []string {
	u := m.ui()
	list := m.exitMatches()
	in := w - 4
	rows := []string{
		u.pair(u.accent(m.reserved[m.clientPos].Name), u.tag(exitTitle(m.reserved[m.clientPos].Exit), u.p.Info), in),
		u.muted("Type country or profile · ↑↓ select · Enter save"),
		u.divider(in),
	}
	n := max(1, h-9)
	for i := max(0, m.exitPos-n+1); i < len(list) && len(rows) < n+3; i++ {
		opt := list[i]
		if i == m.exitPos {
			rows = append(rows, u.selectRow("▸ "+opt.label, in))
			continue
		}
		switch {
		case opt.key == "":
			rows = append(rows, u.muted("○ ")+u.subtle(opt.label))
		case opt.key == directExit:
			rows = append(rows, u.info("◆ ")+u.text(opt.label))
		case strings.HasPrefix(opt.key, "@"):
			rows = append(rows, u.warning("★ ")+u.accent(opt.label))
		default:
			rows = append(rows, "  "+u.text(opt.label))
		}
	}
	if len(list) == 0 {
		rows = append(rows, u.warning("▲ No matching exit profile"))
	}
	rows = append(rows,
		u.divider(in),
		u.warning("Internet exits use IPv4 + 1.1.1.1 DNS · LAN needs P"),
		u.muted("Country is a profile hint · Re-export client config after changes"),
	)
	return u.card("Client exit", fmt.Sprintf("%d choices", len(list)), rows, h, w, true)
}
