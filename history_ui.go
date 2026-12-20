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
	inner := w - 4
	rows := []string{u.pair(u.accent(r.Day), u.muted("Tehran"), inner)}
	if m.problem != "" {
		rows = append(rows, u.danger("✗ "+m.problem))
	} else if r.Day == "" {
		rows = append(rows, u.muted("↻ Loading daily history…"))
	} else {
		rows = append(rows,
			u.pair(u.bold(fmt.Sprintf("%d starts", r.Starts)), u.muted(fmt.Sprintf("%d events", len(r.Events))), inner),
			u.pair(u.info("↓ RX "+usageSize(r.RX)), u.secondary("↑ TX "+usageSize(r.TX)), inner),
			u.divider(inner),
		)
		if len(r.Events) == 0 {
			rows = append(rows, u.muted("No activity recorded for this day"))
		} else {
			limit := max(1, h-7)
			start := max(0, m.row-limit+1)
			for i := start; i < min(start+limit, len(r.Events)); i++ {
				ev := r.Events[i]
				ts := ev.At.Format("15:04:05")
				if i == m.row {
					rows = append(rows, u.selectRow("▸ "+ts+"  "+ev.Kind+" · "+ev.Device, inner))
				} else {
					kindStyled := u.info(ev.Kind)
					if ev.Kind == "stop" || ev.Kind == "error" || ev.Kind == "alert" {
						kindStyled = u.warning(ev.Kind)
					} else if ev.Kind == "start" {
						kindStyled = u.success(ev.Kind)
					}
					rows = append(rows, "  "+u.muted(ts)+"  "+kindStyled+u.muted(" · ")+u.text(ev.Device))
				}
			}
		}
	}
	return u.card("History", m.nets[m.pick].Name, rows, h, w, true)
}
