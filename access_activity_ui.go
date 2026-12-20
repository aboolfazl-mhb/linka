package main

import (
	"encoding/json"
	"errors"
	"fmt"
	tea "github.com/charmbracelet/bubbletea"
	"os"
	"strconv"
	"strings"
	"time"
)

type clientMonitor struct {
	clientDetail, clientMonthly, revealAddress bool
	clientOffset                               int
	book                                       activityBook
	bookID, trendID                            int64
	upTrend, downTrend                         []float64
	clientLive                                 bool
}

func (m *model) refreshClients() {
	if !m.clientsOpen || len(m.servers) == 0 || m.serverPos >= len(m.servers) || m.clientPos >= len(m.reserved) {
		return
	}
	id := m.servers[m.serverPos].ID
	client := m.reserved[m.clientPos].ID
	if m.bookID != id || m.trendID != client {
		m.clientMonitor = clientMonitor{bookID: id, trendID: client, clientDetail: m.clientDetail}
	}
	m.clientLive = tcpLive(id)
	raw, e := os.ReadFile(activityPath(tcpID(id)))
	if e != nil {
		m.book = activityBook{}
		return
	}
	var b activityBook
	if json.Unmarshal(raw, &b) != nil || b.At == m.book.At {
		return
	}
	delta := float64(b.At-m.book.At) / 1000
	prev, ok := m.book.Clients[client]
	cur, found := b.Clients[client]
	if ok && found && m.clientLive && delta > 0 && delta < 10 {
		push := func(series []float64, d int64) []float64 {
			series = append(series, max(0, float64(d)/delta))
			return series[max(0, len(series)-60):]
		}
		m.upTrend = push(m.upTrend, cur.Total.Up-prev.Total.Up)
		m.downTrend = push(m.downTrend, cur.Total.Down-prev.Total.Down)
	} else {
		m.upTrend = nil
		m.downTrend = nil
	}
	m.book = b
}
func (m model) clientState(c reservation) string {
	a, ok := m.book.Clients[c.ID]
	if a.State == "BLOCKED" {
		return "BLOCKED"
	}
	if why := c.restriction(time.Now()); why != "" {
		return why
	}
	l, _ := parseLimits(c.Limits)
	if reason := l.reason(a.Total, time.Now().Unix()); reason != "" {
		return reason
	}
	if !m.clientLive {
		return "OFFLINE"
	}
	if !ok {
		return "WAITING"
	}
	if time.Now().UnixMilli()-m.book.At > 9000 {
		return "STALE"
	}
	return clean(a.State)
}
func allowanceText(l accessLimit, total int64, width int) string {
	if l.MiB == 0 {
		return volume(total) + " / Unlimited"
	}
	ratio := min(1.0, max(0.0, float64(total)/float64(l.MiB<<20)))
	n := min(24, max(4, width-36))
	filled := int(ratio * float64(n))
	return fmt.Sprintf("%s%s %.1f%%  %s / %s", strings.Repeat("█", filled), strings.Repeat("░", n-filled), ratio*100, volume(total), volume(l.MiB<<20))
}
func expiryText(l accessLimit, now time.Time) string {
	if l.Expiry == 0 {
		return "No expiry"
	}
	expiry := time.Unix(l.Expiry, 0).UTC()
	if !expiry.After(now) {
		return "Expired | " + expiry.Format(limitTime)
	}
	minutes := (l.Expiry - now.Unix() + 59) / 60
	return fmt.Sprintf("%dd %02dh %02dm | %s", minutes/1440, minutes/60%24, minutes%60, expiry.Format(limitTime))
}
func renewSpec(raw, extra string, now time.Time) (string, error) {
	l, e := parseLimits(raw)
	if e != nil {
		return "", e
	}
	f := strings.Split(extra, ",")
	if len(f) != 2 {
		return "", errors.New("enter added MiB,days")
	}
	size, e := strconv.ParseInt(strings.TrimSpace(f[0]), 10, 32)
	days, err := strconv.ParseInt(strings.TrimSpace(f[1]), 10, 32)
	if e != nil || err != nil || size < 0 || days < 0 || days > 36500 || size+days == 0 {
		return "", errors.New("use nonnegative MiB,days with at least one increase")
	}
	if size > 0 && l.MiB == 0 || days > 0 && l.Expiry == 0 {
		return "", errors.New("already unlimited; set a base limit with L")
	}
	expiry := "-"
	if l.Expiry > 0 {
		start := l.Expiry
		if days > 0 && start < now.Unix() {
			start = (now.Unix() + 59) / 60 * 60
		}
		expiry = time.Unix(start+days*86400, 0).UTC().Format(limitTime)
	}
	spec := fmt.Sprintf("%d,%d,%s", l.MiB+size, l.Rate, expiry)
	_, e = parseLimits(spec)
	return spec, e
}
func (m *model) monitorKey(k string, a accessServer) (bool, tea.Cmd) {
	if !m.clientsOpen || len(m.reserved) == 0 {
		return false, nil
	}
	if k == "u" {
		if tcpLive(a.ID) {
			m.msg = "Stop the listener with S before renewing"
			m.notice = time.Now().Add(5 * time.Second)
			return true, nil
		}
		m.revealAddress = false
		m.mode = "Renew"
		m.input = ""
		m.msg = ""
		return true, nil
	}
	if !m.clientDetail {
		if k != "enter" {
			return false, nil
		}
		m.clientDetail = true
		m.focus = true
		m.msg = ""
		m.refreshClients()
		return true, nil
	}
	switch k {
	case "esc", "enter":
		m.clientDetail = false
		m.revealAddress = false
		m.clientOffset = 0
	case "z":
		m.revealAddress = !m.revealAddress
	case "t":
		m.clientMonthly = !m.clientMonthly
		m.clientOffset = 0
	case "left":
		now := time.Now().UTC()
		first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -11, 0)
		m.clientOffset = min(int(now.Sub(first).Hours()/24), m.clientOffset+1)
		if m.clientMonthly {
			m.clientOffset = min(m.clientOffset, 11)
		}
	case "right":
		m.clientOffset = max(0, m.clientOffset-1)
	case "home":
		m.clientOffset = 0
	case "up", "k", "down", "j":
		step := 1
		if k == "up" || k == "k" {
			step = -1
		}
		m.clientPos = max(0, min(len(m.reserved)-1, m.clientPos+step))
		m.refreshClients()
	case "r":
		m.refreshClients()
	case "l", "d", "b", "o", "g", "q", "ctrl+c":
		return false, nil
	}
	return true, nil
}
func (m model) monitorCard(h, w int) []string {
	u := m.ui()
	in := w - 4
	c := m.reserved[m.clientPos]
	a, known := m.book.Clients[c.ID]
	now := time.Now().UTC()
	state := m.clientState(c)
	l, _ := parseLimits(c.Limits)
	stamp, addr := "No recorded connection", "—"
	if a.Last > 0 {
		stamp = time.Unix(a.Last, 0).UTC().Format("2006-01-02 15:04:05 UTC")
	}
	if a.Endpoint != "" {
		addr = "Hidden (Z)"
		if m.revealAddress {
			addr = clean(a.Endpoint)
		}
	}
	lastLabel := "Last login"
	if m.servers[m.serverPos].Protocol == "WireGuard" {
		lastLabel = "Last handshake"
	}
	traffic := u.muted("No samples yet")
	if known {
		tot := a.Total.Up + a.Total.Down
		if l.MiB == 0 {
			traffic = u.bold(volume(tot)) + u.muted(" / Unlimited")
		} else {
			ratio := min(1.0, max(0.0, float64(tot)/float64(l.MiB<<20)))
			col := u.p.Success
			if ratio >= 0.9 {
				col = u.p.Danger
			} else if ratio >= 0.7 {
				col = u.p.Warning
			}
			bw := min(18, max(4, in-36))
			traffic = u.bar(ratio, bw, col) + " " + u.bold(fmt.Sprintf("%.1f%%", ratio*100)) + u.muted(" · "+volume(tot)+"/"+volume(l.MiB<<20))
		}
	}
	expStr := expiryText(l, now)
	expStyled := u.text(expStr)
	if strings.HasPrefix(expStr, "Expired") {
		expStyled = u.danger("▲ " + expStr)
	} else if expStr == "No expiry" {
		expStyled = u.muted(expStr)
	} else {
		expStyled = u.success(expStr)
	}
	rows := []string{
		u.pair(u.accent(c.Name), u.info(c.IP), in),
		u.kv(lastLabel, u.subtle(stamp), in),
		u.kv("Source IP", u.text(addr), in),
		u.divider(in),
		u.kv("Quota", traffic, in),
		u.kv("Validity", expStyled, in),
	}

	if m.clientLive && state != "STALE" && known {
		sw := max(6, in-18)
		rows = append(rows,
			u.info("↓ ")+u.sparkline(m.downTrend, sw, u.p.Info),
			u.secondary("↑ ")+u.sparkline(m.upTrend, sw, u.p.Secondary),
		)
	} else {
		rows = append(rows, u.muted("○ Live traffic unavailable"))
	}
	period := "Daily"
	key := now.AddDate(0, 0, -m.clientOffset).Format("2006-01-02")
	if m.clientMonthly {
		period = "Monthly"
		key = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -m.clientOffset, 0).Format("2006-01")
	}
	divider := len(rows)
	rows = append(rows, u.divider(in), u.pair(u.bold(period+" · UTC"), u.info(key), in))
	sum := a.period(key)
	found := false
	for d := range a.Days {
		if strings.HasPrefix(d, key) {
			found = true
			break
		}
	}
	if found {
		rows = append(rows, u.pair(u.info("↓ "+volume(sum.Down)), u.secondary("↑ "+volume(sum.Up)), in), u.kv("Total", u.bold(volume(sum.Up+sum.Down)), in))
	} else {
		rows = append(rows, u.muted("No samples in this period"))
	}
	if h < 16 {
		compact := rows[:0]
		for i, line := range rows {
			if i != 3 && i != divider {
				compact = append(compact, line)
			}
		}
		rows = compact
	}
	if h >= 18 {
		rows = append(rows, u.kv("Exit route", u.accent(m.selectedExit(c)), in))
	}
	if h >= 19 {
		rows = append(rows, u.keys(in, [2]string{"↑↓", "User"}, [2]string{"←→", "Period"}, [2]string{"Z", "IP"}, [2]string{"U", "Renew"}))
	}
	return u.card("Client dashboard", state, rows, h, w, true)
}
