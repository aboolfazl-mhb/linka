package main

import (
	"fmt"
	"strings"
)

func (m model) analysisCard(h, w int) []string {
	a := m.usage
	u := m.ui()
	inner := w - 4
	rows := []string{u.accent(a.From + " → " + a.To), u.divider(inner)}
	if m.detail == "Compare" {
		c := a.Compare
		if c.Days == 0 {
			rows = append(rows, u.muted("No complete days yet"))
		} else if !c.HasPrevious {
			rows = append(rows, u.muted("No previous measurements"))
		} else {
			rows = append(rows,
				u.kv("Matched window", u.subtle(fmt.Sprintf("%d days", c.Days)), inner),
				u.kv("Selected period", u.bold(usageSize(c.Current)), inner),
				u.kv("Previous period", u.text(usageSize(c.Previous)), inner),
			)
			if c.Change != nil {
				chg := fmt.Sprintf("%+.1f%%", *c.Change)
				chgStyled := u.info(chg)
				if *c.Change > 15 {
					chgStyled = u.warning("▲ " + chg)
				} else if *c.Change < -5 {
					chgStyled = u.success("▼ " + chg)
				}
				rows = append(rows, u.kv("Delta", chgStyled, inner))
			} else {
				rows = append(rows, u.kv("Delta", u.muted("Previous total was zero"), inner))
			}
			rows = append(rows, u.kv("Baseline", u.muted(c.PreviousFrom+" → "+c.PreviousTo), inner))
		}
		rows = append(rows, u.divider(inner))
		if f := a.Forecast; f != nil {
			rows = append(rows,
				u.kv("Est. "+f.Month, u.accent(usageSize(f.Bytes)), inner),
				u.kv("Sample basis", u.muted(fmt.Sprintf("%d full days", f.Days)), inner),
			)
			if m.budget.Cap > 0 {
				diff := m.budget.Cap - f.Bytes
				if diff < 0 {
					rows = append(rows, u.kv("Budget status", u.danger("▲ Over by "+usageSize(-diff)), inner))
				} else {
					rows = append(rows, u.kv("Headroom", u.success("● "+usageSize(diff)), inner))
				}
			}
		} else if m.anchor == "" {
			rows = append(rows, u.muted("Forecast requires at least 3 full days"))
		} else {
			rows = append(rows, u.muted("Past period · actuals only"))
		}
	} else {
		if len(a.Devices) == 0 {
			rows = append(rows, u.muted("No device traffic recorded"))
		} else {
			i := min(m.deviceIndex, len(a.Devices)-1)
			limit := max(1, h-9)
			start := max(0, i-limit+1)
			barW := 0
			if inner >= 42 {
				barW = min(12, inner-28)
			}
			for j := start; j < min(start+limit, len(a.Devices)); j++ {
				v := a.Devices[j]
				pct := fmt.Sprintf("%5.1f%%", v.Percent)
				if j == i {
					rows = append(rows, u.selectRow(u.pair("▸ "+v.Name, pct, inner), inner))
				} else if barW > 0 {
					rows = append(rows, u.pair("  "+u.text(v.Name), u.bar(v.Percent/100.0, barW, u.p.Accent)+" "+u.subtle(pct), inner))
				} else {
					rows = append(rows, u.pair("  "+u.text(v.Name), u.subtle(pct), inner))
				}
			}
			v := a.Devices[i]
			rows = append(rows,
				u.divider(inner),
				u.pair(u.info("↓ RX "+usageSize(v.RX)), u.secondary("↑ TX "+usageSize(v.TX)), inner),
			)
			if v.ID == "" {
				rows = append(rows, u.kv("Device ID", u.muted("Unavailable in legacy data"), inner))
			} else {
				rows = append(rows, u.kv("Device ID", u.muted(v.ID), inner))
			}
			rows = append(rows, u.kv("Sessions", u.bold(fmt.Sprintf("%d starts", v.Starts))+u.muted(" · "+usageSize(v.RX+v.TX)), inner))
		}
	}
	return u.card(m.detail, strings.ToUpper(m.period), rows, h, w, true)
}
