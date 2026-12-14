package main

import (
	"app/linka/internal/mesh"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type usagePanel struct {
	detail                   string
	deviceIndex              int
	period, anchor, exported string
	usage                    mesh.Usage
	budget                   mesh.Budget
	dayIndex                 int
}
type usageResult struct {
	epoch int
	u     mesh.Usage
	b     mesh.Budget
	err   error
}

func (m *model) usagePoll(delay time.Duration) tea.Cmd {
	epoch, id, dir, p, d := m.epoch, m.nets[m.pick].ID, filepath.Dir(m.dir), m.period, m.anchor
	return func() tea.Msg {
		time.Sleep(delay)
		if d == "" {
			d = mesh.Day(0)
		}
		r := usageResult{epoch: epoch}
		s, e := mesh.Open(dir)
		if e == nil {
			defer s.Close()
			r.u, e = s.Usage(id, p, d)
			if e == nil {
				r.b, e = s.Budget(id, "")
			}
		}
		r.err = e
		return r
	}
}
func (m *model) usageStart(p string) tea.Cmd {
	m.usagePanel = usagePanel{period: p}
	m.ops = "Usage"
	m.problem = ""
	m.epoch++
	return m.usagePoll(0)
}
func (m *model) usageKey(v tea.KeyMsg) tea.Cmd {
	k := strings.ToLower(v.String())
	m.problem = ""
	m.exported = ""
	if m.mode == "Monthly cap" {
		switch k {
		case "esc":
			m.mode = ""
			m.input = ""
		case "backspace":
			if len(m.input) > 0 {
				m.input = m.input[:len(m.input)-1]
			}
		case "enter":
			if strings.TrimSpace(m.input) == "" {
				m.problem = "Enter 5GiB or off"
				return nil
			}
			s, e := mesh.Open(filepath.Dir(m.dir))
			if e == nil {
				defer s.Close()
				m.budget, e = s.Budget(m.nets[m.pick].ID, m.input)
			}
			if e != nil {
				m.problem = e.Error()
				return nil
			}
			m.mode = ""
			m.input = ""
			m.epoch++
			return m.usagePoll(0)
		default:
			if v.Type == tea.KeyRunes {
				for _, c := range v.Runes {
					if c >= 32 && c <= 126 && len(m.input) < 30 {
						m.input += string(c)
					}
				}
			}
		}
		return nil
	}
	switch k {
	case "a", "d":
		target := "Compare"
		if k == "d" {
			target = "Devices"
		}
		if m.detail == target {
			target = ""
		}
		m.detail = target
		m.deviceIndex = 0
		return nil
	case "esc":
		if m.detail != "" {
			m.detail = ""
			return nil
		}
		m.epoch++
		m.ops = ""
		return nil
	case "q":
		return tea.Quit
	case "w":
		return m.usageStart("week")
	case "m":
		return m.usageStart("month")
	case "l":
		m.mode = "Monthly cap"
		m.input = ""
		m.msg = ""
		return nil
	case "up", "k":
		if m.detail == "Devices" {
			m.deviceIndex = max(0, m.deviceIndex-1)
			return nil
		}
		m.dayIndex = max(0, m.dayIndex-1)
		return nil
	case "down", "j":
		if m.detail == "Devices" {
			m.deviceIndex = max(0, min(m.deviceIndex+1, len(m.usage.Devices)-1))
			return nil
		}
		m.dayIndex = max(0, min(m.dayIndex+1, len(m.usage.Days)-1))
		return nil
	case "c":
		if m.usage.From == "" {
			return nil
		}
		dir := filepath.Join(filepath.Dir(m.dir), "exports")
		if e := os.MkdirAll(dir, 0700); e != nil {
			m.problem = e.Error()
			return nil
		}
		f, e := os.CreateTemp(dir, m.nets[m.pick].ID+"-"+m.usage.From+"-*.csv")
		if e == nil {
			if m.detail == "Devices" {
				e = m.usage.DeviceCSV(f)
			} else {
				e = m.usage.CSV(f)
			}
			if closeErr := f.Close(); e == nil {
				e = closeErr
			}
			if e == nil {
				m.exported = filepath.Base(f.Name())
			} else {
				os.Remove(f.Name())
			}
		}
		if e != nil {
			m.problem = e.Error()
		}
		return nil
	case "left", "p", "right", "n":
		d := m.anchor
		if d == "" {
			d = mesh.Day(0)
		}
		a, b, _ := mesh.Bounds(d, m.period)
		if k == "left" || k == "p" {
			m.anchor = a.AddDate(0, 0, -1).Format(time.DateOnly)
		} else {
			if b.Format(time.DateOnly) >= mesh.Day(0) {
				return nil
			}
			m.anchor = b.AddDate(0, 0, 1).Format(time.DateOnly)
			_, end, _ := mesh.Bounds(m.anchor, m.period)
			if end.Format(time.DateOnly) >= mesh.Day(0) {
				m.anchor = ""
			}
		}
	case "t":
		m.anchor = ""
	case "r":
	default:
		return nil
	}
	m.epoch++
	m.deviceIndex = 0
	m.dayIndex = 0
	m.usage = mesh.Usage{}
	return m.usagePoll(0)
}
func usageSize(n int64) string {
	for _, v := range []struct {
		n     int64
		label string
	}{{1 << 40, "TiB"}, {1 << 30, "GiB"}, {1 << 20, "MiB"}, {1 << 10, "KiB"}} {
		if n >= v.n {
			return fmt.Sprintf("%.1f %s", float64(n)/float64(v.n), v.label)
		}
	}
	return fmt.Sprintf("%d B", n)
}
func (m model) usageCard(h, w int) []string {
	u := m.ui()
	a := m.usage
	b := m.budget
	inner := w - 4
	var rows []string
	if m.detail != "" && a.From != "" && m.mode == "" {
		return m.analysisCard(h, w)
	}
	if a.From == "" {
		rows = []string{"Loading…"}
	} else {
		rows = []string{u.accent(a.From + " → " + a.To), u.pair("Total", u.bold(usageSize(a.RX+a.TX)), inner), u.pair("RX "+usageSize(a.RX), "TX "+usageSize(a.TX), inner)}
		vals := []float64{}
		for _, v := range a.Days {
			vals = append(vals, float64(v.RX+v.TX))
		}
		rows = append(rows, u.sparkline(vals, inner, u.p.Accent))
		if b.Cap > 0 {
			ratio := float64(b.Used) / float64(b.Cap)
			color := u.p.Success
			if ratio >= .8 {
				color = u.p.Warning
			}
			if ratio >= 1 {
				color = u.p.Danger
			}
			rows = append(rows, u.pair(b.Month+" cap", usageSize(b.Cap), inner), u.pair(u.bar(ratio, inner-10, color), fmt.Sprintf("%.1f%%", 100*ratio), inner))
		} else {
			rows = append(rows, u.muted("L  Monthly budget off"))
		}
		if m.mode == "Monthly cap" {
			rows = append(rows, "Example: 500MiB or 5GiB", "off = disable alerts", "Alerts at 80% and 100%")
		} else {
			limit := max(1, h-3-len(rows))
			start := max(0, m.dayIndex-limit+1)
			for i := start; i < min(start+limit, len(a.Days)); i++ {
				v := a.Days[i]
				row := u.pair(v.Day, usageSize(v.RX+v.TX), inner)
				if i == m.dayIndex {
					row = u.selectRow(row, inner)
				}
				rows = append(rows, row)
			}
		}
	}
	return u.card("Usage", m.period+" · Tehran", rows, h, w, true)
}
