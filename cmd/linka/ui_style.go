package main

import (
	"fmt"
	l "github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"os"
	"strings"
)

type palette struct {
	Accent      l.Color
	Secondary   l.Color
	Border      l.Color
	BorderFocus l.Color
	Text        l.Color
	Subtle      l.Color
	Muted       l.Color
	Success     l.Color
	Warning     l.Color
	Danger      l.Color
	Info        l.Color
	SelectBg    l.Color
	SelectFg    l.Color
	PillBg      l.Color
}

var themePalettes = []palette{
	// 0: Tokyo Night
	{
		Accent: "#7AA2F7", Secondary: "#BB9AF7",
		Border: "#3B4261", BorderFocus: "#7AA2F7",
		Text: "#C0CAF5", Subtle: "#9AA5CE", Muted: "#565F89",
		Success: "#9ECE6A", Warning: "#E0AF68", Danger: "#F7768E", Info: "#7DCFFF",
		SelectBg: "#283457", SelectFg: "#E2E8FF", PillBg: "#24283B",
	},
	// 1: Catppuccin Mocha
	{
		Accent: "#CBA6F7", Secondary: "#89B4FA",
		Border: "#45475A", BorderFocus: "#CBA6F7",
		Text: "#CDD6F4", Subtle: "#A6ADC8", Muted: "#6C7086",
		Success: "#A6E3A1", Warning: "#F9E2AF", Danger: "#F38BA8", Info: "#89DCEB",
		SelectBg: "#313244", SelectFg: "#F5E0DC", PillBg: "#252536",
	},
	// 2: Dracula
	{
		Accent: "#FF79C6", Secondary: "#BD93F9",
		Border: "#44475A", BorderFocus: "#FF79C6",
		Text: "#F8F8F2", Subtle: "#BFBFBF", Muted: "#6272A4",
		Success: "#50FA7B", Warning: "#F1FA8C", Danger: "#FF5555", Info: "#8BE9FD",
		SelectBg: "#383A59", SelectFg: "#FFFFFF", PillBg: "#282A36",
	},
	// 3: Nord
	{
		Accent: "#88C0D0", Secondary: "#81A1C1",
		Border: "#434C5E", BorderFocus: "#88C0D0",
		Text: "#ECEFF4", Subtle: "#D8DEE9", Muted: "#616E88",
		Success: "#A3BE8C", Warning: "#EBCB8B", Danger: "#BF616A", Info: "#8FBCBB",
		SelectBg: "#3B4252", SelectFg: "#ECEFF4", PillBg: "#2E3440",
	},
	// 4: OLED Black
	{
		Accent: "#FFFFFF", Secondary: "#A1A1AA",
		Border: "#2E2E32", BorderFocus: "#FFFFFF",
		Text: "#F4F4F5", Subtle: "#A1A1AA", Muted: "#52525B",
		Success: "#4ADE80", Warning: "#FACC15", Danger: "#F87171", Info: "#38BDF8",
		SelectBg: "#27272A", SelectFg: "#FFFFFF", PillBg: "#18181B",
	},
	// 5: Monochrome (plain)
	{
		Accent: "7", Secondary: "7",
		Border: "7", BorderFocus: "7",
		Text: "7", Subtle: "7", Muted: "7",
		Success: "7", Warning: "7", Danger: "7", Info: "7",
		SelectBg: "0", SelectFg: "7", PillBg: "0",
	},
	// 6: Ubuntu
	{
		Accent: "#E95420", Secondary: "#F39C6B",
		Border: "#5E2750", BorderFocus: "#E95420",
		Text: "#F7F7F7", Subtle: "#D5C9D1", Muted: "#9A7D92",
		Success: "#73D216", Warning: "#FCE94F", Danger: "#EF2929", Info: "#729FCF",
		SelectBg: "#4A1F3F", SelectFg: "#FFFFFF", PillBg: "#300A24",
	},
}

type uiTheme struct {
	scroll int
	p      palette
	color  bool
}

func (m model) ui() uiTheme {
	_, noColor := os.LookupEnv("NO_COLOR")
	idx := m.Theme
	if idx < 0 || idx >= len(themePalettes) {
		idx = 0
	}
	hasColor := !noColor && !m.plain && idx != 5 && os.Getenv("TERM") != "dumb"
	return uiTheme{scroll: m.scroll, p: themePalettes[idx], color: hasColor}
}

func (u uiTheme) accent(s string) string {
	st := l.NewStyle().Bold(true)
	if u.color {
		st = st.Foreground(u.p.Accent)
	}
	return st.Render(s)
}

func (u uiTheme) secondary(s string) string {
	st := l.NewStyle()
	if u.color {
		st = st.Foreground(u.p.Secondary)
	}
	return st.Render(s)
}

func (u uiTheme) text(s string) string {
	if !u.color {
		return s
	}
	return l.NewStyle().Foreground(u.p.Text).Render(s)
}

func (u uiTheme) bold(s string) string {
	st := l.NewStyle().Bold(true)
	if u.color {
		st = st.Foreground(u.p.Text)
	}
	return st.Render(s)
}

func (u uiTheme) subtle(s string) string {
	if !u.color {
		return s
	}
	return l.NewStyle().Foreground(u.p.Subtle).Render(s)
}

func (u uiTheme) muted(s string) string {
	if !u.color {
		return s
	}
	return l.NewStyle().Foreground(u.p.Muted).Render(s)
}

func (u uiTheme) success(s string) string {
	st := l.NewStyle().Bold(true)
	if u.color {
		st = st.Foreground(u.p.Success)
	}
	return st.Render(s)
}

func (u uiTheme) warning(s string) string {
	st := l.NewStyle().Bold(true)
	if u.color {
		st = st.Foreground(u.p.Warning)
	}
	return st.Render(s)
}

func (u uiTheme) danger(s string) string {
	st := l.NewStyle().Bold(true)
	if u.color {
		st = st.Foreground(u.p.Danger)
	}
	return st.Render(s)
}

func (u uiTheme) info(s string) string {
	if !u.color {
		return s
	}
	return l.NewStyle().Foreground(u.p.Info).Render(s)
}

func (u uiTheme) pill(s string, fg l.Color) string {
	if !u.color {
		return "[" + s + "]"
	}
	return l.NewStyle().Bold(true).Foreground(fg).Background(u.p.PillBg).Render(" " + s + " ")
}

func (u uiTheme) selectRow(s string, width int) string {
	padded := fit(s, width)
	if !u.color {
		return l.NewStyle().Reverse(true).Render(padded)
	}
	return l.NewStyle().Background(u.p.SelectBg).Foreground(u.p.SelectFg).Bold(true).Render(padded)
}

func (u uiTheme) borderStr(s string, focused bool) string {
	if !u.color {
		return s
	}
	c := u.p.Border
	if focused {
		c = u.p.BorderFocus
	}
	return l.NewStyle().Foreground(c).Render(s)
}

// card draws a rounded box with optional right-aligned title metadata and focus-aware borders.
func (u uiTheme) card(title, meta string, body []string, n, width int, focused bool) []string {
	if width < 6 {
		width = 6
	}
	if n < 2 {
		n = 2
	}
	titleRendered := u.accent(title)
	if !focused && u.color {
		titleRendered = l.NewStyle().Bold(true).Foreground(u.p.Subtle).Render(title)
	}
	leftHead := u.borderStr("╭─ ", focused) + titleRendered + u.borderStr(" ", focused)
	rightHead := u.borderStr("╮", focused)
	if meta != "" {
		metaPlain := " " + meta + " ─"
		if l.Width(leftHead)+l.Width(metaPlain)+2 < width {
			rightHead = u.borderStr(" ", focused) + u.muted(meta) + u.borderStr(" ─╮", focused)
		}
	}
	dashCount := max(0, width-l.Width(leftHead)-l.Width(rightHead))
	top := leftHead + u.borderStr(strings.Repeat("─", dashCount), focused) + rightHead

	vbar := u.borderStr("│", focused)
	inner := width - 4
	out := make([]string, 0, n)
	out = append(out, top)
	if title != "Navigation" && len(body) > n-2 && n >= 7 {
		offset := min(u.scroll, len(body)-(n-3))
		body = append([]string{}, body[offset:offset+n-3]...)
		hint := "PgDn  More"
		if offset > 0 {
			hint = "PgUp  Top"
		}
		body = append(body, u.muted(hint))
	}
	for j := 0; j < n-2; j++ {
		s := ""
		if j < len(body) {
			s = body[j]
		}
		out = append(out, vbar+" "+fit(s, inner)+" "+vbar)
	}
	bot := u.borderStr("╰"+strings.Repeat("─", max(0, width-2))+"╯", focused)
	out = append(out, bot)
	return out
}

func (u uiTheme) kv(label, value string, width int) string {
	if width < 4 {
		return fit(value, width)
	}
	val := ansi.Truncate(value, max(1, width-2), "…")
	lblWidth := max(0, width-l.Width(val))
	return fit(u.muted(label), lblWidth) + val
}

func (u uiTheme) pair(a, b string, width int) string {
	if width < 4 {
		return fit(a, width)
	}
	b = ansi.Truncate(b, max(1, width-2), "…")
	return fit(a, max(0, width-l.Width(b))) + b
}

func (u uiTheme) divider(width int) string {
	if width <= 0 {
		return ""
	}
	return u.borderStr(strings.Repeat("─", width), false)
}

func (u uiTheme) keycap(key, label string) string {
	if !u.color {
		return key + " " + label
	}
	k := l.NewStyle().Bold(true).Foreground(u.p.Accent).Background(u.p.PillBg).Render(" " + key + " ")
	return k + " " + u.muted(label)
}

func (u uiTheme) keys(width int, pairs ...[2]string) string {
	var out string
	for _, p := range pairs {
		part := u.keycap(p[0], p[1])
		sep := "  "
		if out == "" {
			sep = ""
		}
		if out != "" && l.Width(out)+len(sep)+l.Width(part) > width {
			break
		}
		out += sep + part
	}
	return out
}

func (u uiTheme) bar(ratio float64, width int, fg l.Color) string {
	if width <= 0 {
		return ""
	}
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	filled := int(float64(width)*ratio + 0.5)
	if filled > width {
		filled = width
	}
	empty := width - filled
	fStr := strings.Repeat("█", filled)
	eStr := strings.Repeat("░", empty)
	if !u.color {
		return fStr + eStr
	}
	return l.NewStyle().Foreground(fg).Render(fStr) + u.muted(eStr)
}

func (u uiTheme) sparkline(a []float64, w int, fg l.Color) string {
	if w < 4 {
		w = 4
	}
	if len(a) == 0 {
		return u.muted("sampling…")
	}
	a = a[max(0, len(a)-w):]
	peak := 1.0
	for _, x := range a {
		peak = max(peak, x)
	}
	blocks := []rune("·▁▂▃▄▅▆▇█")
	var sb strings.Builder
	activeStyle := l.NewStyle().Foreground(fg)
	for _, x := range a {
		idx := int(x / peak * 8)
		if idx < 0 {
			idx = 0
		}
		if idx > 8 {
			idx = 8
		}
		ch := string(blocks[idx])
		if !u.color {
			sb.WriteString(ch)
		} else if idx == 0 {
			sb.WriteString(u.muted(ch))
		} else {
			sb.WriteString(activeStyle.Render(ch))
		}
	}
	x := a[len(a)-1]
	unit := "B/s"
	for _, un := range []string{"KiB/s", "MiB/s", "GiB/s"} {
		if x < 1024 {
			break
		}
		x /= 1024
		unit = un
	}
	rate := fmt.Sprintf("%6.1f %-5s", x, unit)
	if u.color {
		rate = l.NewStyle().Foreground(u.p.Text).Bold(true).Render(rate)
	}
	pad := strings.Repeat(" ", max(0, w-len(a)))
	return rate + "  " + pad + sb.String()
}

func (u uiTheme) scoreBadge(score int) string {
	s := fmt.Sprintf("%d", score)
	if !u.color {
		return s
	}
	if score >= 80 {
		return u.success(s)
	}
	if score >= 50 {
		return u.warning(s)
	}
	return u.danger(s)
}

func (u uiTheme) togglePill(on bool) string {
	if on {
		return u.success("● ON")
	}
	return u.muted("○ OFF")
}

func (u uiTheme) logLine(s string) string {
	s = clean(s)
	if !u.color {
		return s
	}
	up := strings.ToUpper(s)
	switch {
	case strings.Contains(up, "ERROR") || strings.Contains(up, "FATAL") || strings.Contains(up, "FAIL"):
		return u.danger(s)
	case strings.Contains(up, "WARN"):
		return u.warning(s)
	case strings.Contains(up, "DEBUG"):
		return u.muted(s)
	case strings.Contains(up, "INFO"):
		return u.info(s)
	default:
		return u.subtle(s)
	}
}

func (u uiTheme) swatches() string {
	if !u.color {
		return "Monochrome · no ANSI color"
	}
	cols := []l.Color{u.p.Accent, u.p.Secondary, u.p.Info, u.p.Success, u.p.Warning, u.p.Danger}
	var b strings.Builder
	for i, c := range cols {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(l.NewStyle().Foreground(c).Render("██"))
	}
	return b.String()
}

// signalBars renders a 4-bar latency quality indicator (guaranteed 4 cells wide).
func (u uiTheme) signalBars(ping string) string {
	if ping == "—" || ping == "…" {
		return u.muted("····")
	}
	n := latencyValue(ping)
	switch {
	case n < 100:
		if !u.color {
			return "▂▄▆█"
		}
		return l.NewStyle().Foreground(u.p.Success).Render("▂▄▆█")
	case n < 150:
		if !u.color {
			return "▂▄▆·"
		}
		return l.NewStyle().Foreground(u.p.Info).Render("▂▄▆") + u.muted("·")
	case n < 220:
		if !u.color {
			return "▂▄··"
		}
		return l.NewStyle().Foreground(u.p.Warning).Render("▂▄") + u.muted("··")
	case n < 1<<29:
		if !u.color {
			return "▂···"
		}
		return l.NewStyle().Foreground(u.p.Danger).Render("▂") + u.muted("···")
	default:
		if !u.color {
			return "····"
		}
		return l.NewStyle().Foreground(u.p.Danger).Render("····")
	}
}

// hjoin joins two equal-height card slices side-by-side with a 1-space gap.
func hjoin(left, right []string) []string {
	n := max(len(left), len(right))
	out := make([]string, n)
	for i := 0; i < n; i++ {
		var a, b string
		if i < len(left) {
			a = left[i]
		}
		if i < len(right) {
			b = right[i]
		}
		out[i] = a + " " + b
	}
	return out
}

// scrollChar returns a 1-cell scrollbar character for row idx in a viewport of vis rows.
func (u uiTheme) scrollChar(idx, vis, start, total int) string {
	if total <= vis || vis <= 0 {
		return " "
	}
	thumbSize := max(1, vis*vis/total)
	maxStart := max(1, total-vis)
	thumbTop := start * (vis - thumbSize) / maxStart
	if idx >= thumbTop && idx < thumbTop+thumbSize {
		if !u.color {
			return "┃"
		}
		return l.NewStyle().Foreground(u.p.Accent).Render("┃")
	}
	return u.muted("│")
}

// badge renders a compact colored tag without spaces if needed, or with subtle pill background.
func (u uiTheme) tag(s string, fg l.Color) string {
	if !u.color {
		return "[" + s + "]"
	}
	return l.NewStyle().Bold(true).Foreground(fg).Background(u.p.PillBg).Render(" " + s + " ")
}
