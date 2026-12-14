package main

import (
	"app/linka/internal/mesh"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"path/filepath"
	"time"
)

type historyPanel struct {
	report      mesh.Report
	offset, row int
	toast       string
	toastUntil  time.Time
}
type dailyResult struct {
	epoch  int
	report mesh.Report
	err    error
}

func (m *model) dailyPoll(wait time.Duration) tea.Cmd {
	epoch, dir, id, offset := m.epoch, filepath.Dir(m.dir), m.nets[m.pick].ID, m.offset
	return func() tea.Msg {
		time.Sleep(wait)
		var r mesh.Report
		s, e := mesh.Open(dir)
		if e == nil {
			defer s.Close()
			r, e = s.History(id, mesh.Day(offset))
		}
		return dailyResult{epoch, r, e}
	}
}
func (m *model) dailyKey(k string) tea.Cmd {
	switch k {
	case "up", "k":
		m.row = max(0, m.row-1)
		return nil
	case "down", "j":
		m.row = max(0, min(m.row+1, len(m.report.Events)-1))
		return nil
	case "esc":
		m.epoch++
		m.ops = ""
		return nil
	case "q":
		return tea.Quit
	case "left", "p":
		m.offset = max(-36500, m.offset-1)
	case "right", "n":
		m.offset = min(0, m.offset+1)
	case "t":
		m.offset = 0
	case "r":
	default:
		return nil
	}
	m.row = 0
	m.problem = ""
	m.epoch++
	m.report = mesh.Report{}
	return m.dailyPoll(0)
}
func (m model) dailyCard(h, w int) []string {
	u := m.ui()
	r := m.report
	rows := []string{u.pair(u.accent(r.Day), u.muted("Tehran"), w-4)}
	if m.problem != "" {
		rows = append(rows, u.danger(m.problem))
	} else if r.Day == "" {
		rows = append(rows, "Loading…")
	} else {
		rows = append(rows, u.pair(fmt.Sprintf("%d starts", r.Starts), fmt.Sprintf("%d events", len(r.Events)), w-4), u.pair(u.info(fmt.Sprintf("RX %d B", r.RX)), u.success(fmt.Sprintf("TX %d B", r.TX)), w-4), u.divider(w-4))
		if len(r.Events) == 0 {
			rows = append(rows, "No activity recorded")
		} else {
			limit := max(1, h-7)
			start := max(0, m.row-limit+1)
			for i := start; i < min(start+limit, len(r.Events)); i++ {
				ev := r.Events[i]
				line := ev.At.Format("15:04:05") + "  " + ev.Kind + " · " + ev.Device
				if i == m.row {
					line = u.selectRow(line, w-4)
				}
				rows = append(rows, line)
			}
		}
	}
	return u.card("History", m.nets[m.pick].Name, rows, h, w, true)
}
