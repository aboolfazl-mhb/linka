package main

import (
	"fmt"
	"strings"
)

func (m model) analysisCard(h, w int) []string {
	a := m.usage
	u := m.ui()
	inner := w - 4
	rows := []string{u.accent(a.From + " → " + a.To)}
	if m.detail == "Compare" {
		c := a.Compare
		if c.Days == 0 {
			rows = append(rows, "No complete days yet")
		} else if !c.HasPrevious {
			rows = append(rows, "No previous measurements")
		} else {
			rows = append(rows, u.muted(fmt.Sprintf("%d matched days", c.Days)), u.pair("Selected", usageSize(c.Current), inner), u.pair("Previous", usageSize(c.Previous), inner))
			if c.Change != nil {
				rows = append(rows, u.pair("Change", fmt.Sprintf("%+.1f%%", *c.Change), inner))
			} else {
				rows = append(rows, "Previous total was zero")
			}
			rows = append(rows, u.muted(c.PreviousFrom+" → "+c.PreviousTo))
		}
		rows = append(rows, u.divider(inner))
		if f := a.Forecast; f != nil {
			rows = append(rows, u.pair("Est. "+f.Month, u.accent(usageSize(f.Bytes)), inner), fmt.Sprintf("Based on %d full days", f.Days))
			if m.budget.Cap > 0 {
				diff := m.budget.Cap - f.Bytes
				if diff < 0 {
					rows = append(rows, u.warning("Over budget by "+usageSize(-diff)))
				} else {
					rows = append(rows, "Headroom "+usageSize(diff))
				}
			}
		} else if m.anchor == "" {
			rows = append(rows, "Estimate needs 3 full days")
		} else {
			rows = append(rows, "Past period · actuals only")
		}
	} else {
		if len(a.Devices) == 0 {
			rows = append(rows, "No device traffic recorded")
		} else {
			i := min(m.deviceIndex, len(a.Devices)-1)
			limit := max(1, h-8)
			start := max(0, i-limit+1)
			for j := start; j < min(start+limit, len(a.Devices)); j++ {
				v := a.Devices[j]
				line := u.pair(v.Name, fmt.Sprintf(" %.1f%%", v.Percent), inner)
				if j == i {
					line = u.selectRow(line, inner)
				}
				rows = append(rows, line)
			}
			v := a.Devices[i]
			rows = append(rows, u.divider(inner), u.pair("RX "+usageSize(v.RX), "TX "+usageSize(v.TX), inner))
			if v.ID == "" {
				rows = append(rows, "No device ID in old data")
			} else {
				rows = append(rows, v.ID)
			}
			rows = append(rows, fmt.Sprintf("%d starts · %s", v.Starts, usageSize(v.RX+v.TX)))
		}
	}
	return u.card(m.detail, strings.ToUpper(m.period), rows, h, w, true)
}
