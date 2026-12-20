package mesh

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"strings"
	"time"
)

const schema7 = `CREATE TABLE device_daily(network TEXT NOT NULL REFERENCES networks(id) ON DELETE CASCADE, day TEXT NOT NULL,device TEXT NOT NULL,label TEXT NOT NULL,rx INTEGER NOT NULL,tx INTEGER NOT NULL,starts INTEGER NOT NULL,PRIMARY KEY(network,day,device));PRAGMA user_version=7;`

type Share struct {
	ID, Name       string
	RX, TX, Starts int64
	Percent        float64
}
type Comparison struct {
	Days                     int
	PreviousFrom, PreviousTo string
	Current, Previous        int64
	Change                   *float64
	HasPrevious              bool
}
type Projection struct {
	Month string
	Days  int
	Bytes int64
}
type Analytics struct {
	Compare  Comparison
	Forecast *Projection
	Devices  []Share
}

func forecast(today, first time.Time, completed, used int64) *Projection {
	days := int(today.Sub(first).Hours() / 24)
	if days < 3 {
		return nil
	}
	left := today.AddDate(0, 0, 1-today.Day()).AddDate(0, 1, -1).Day() - today.Day() + 1
	total := float64(completed) + float64(completed)*float64(left)/float64(days)
	if total >= math.MaxInt64 {
		return nil
	}
	return &Projection{today.Format("2006-01"), days, max(used, int64(math.Round(total)))}
}
func (u *Usage) analyze(tx *sql.Tx, id, period string, a, b, today time.Time) error {
	prev, last, e := Bounds(a.AddDate(0, 0, -1).Format(time.DateOnly), period)
	if e != nil {
		return e
	}
	count := min(int(today.Sub(a).Hours()/24), int(b.Sub(a).Hours()/24)+1, int(last.Sub(prev).Hours()/24)+1)
	c := Comparison{Days: count, PreviousFrom: prev.Format(time.DateOnly)}
	if count > 0 {
		c.PreviousTo = prev.AddDate(0, 0, count-1).Format(time.DateOnly)
		for _, v := range u.Days[:count] {
			c.Current += v.RX + v.TX
		}
		e = tx.QueryRow("SELECT coalesce(sum(rx+tx),0),count(*)>0 FROM daily WHERE network=? AND day BETWEEN ? AND ?", id, c.PreviousFrom, c.PreviousTo).Scan(&c.Previous, &c.HasPrevious)
		if e != nil {
			return e
		}
		if c.Previous > 0 {
			delta := 100 * float64(c.Current-c.Previous) / float64(c.Previous)
			c.Change = &delta
		}
	}
	u.Compare = c
	if !b.Before(today) {
		start := today.AddDate(0, 0, 1-today.Day())
		var first string
		var completed, used int64
		e = tx.QueryRow(`SELECT coalesce(min(day),''),coalesce(sum(CASE WHEN day<? THEN rx+tx ELSE 0 END),0),coalesce(sum(rx+tx),0) FROM daily WHERE network=? AND day BETWEEN ? AND ?`, today.Format(time.DateOnly), id, start.Format(time.DateOnly), today.Format(time.DateOnly)).Scan(&first, &completed, &used)
		if e != nil {
			return e
		}
		if first != "" {
			d, e := time.Parse(time.DateOnly, first)
			if e != nil {
				return e
			}
			u.Forecast = forecast(today, d, completed, used)
		}
	}
	rows, e := tx.Query(`SELECT t.device,coalesce(d.name,max(t.label)),sum(t.rx),sum(t.tx),sum(t.starts) FROM device_daily t LEFT JOIN devices d ON d.id=t.device AND d.network=t.network WHERE t.network=? AND t.day BETWEEN ? AND ? GROUP BY t.device ORDER BY sum(t.rx+t.tx) DESC,t.device`, id, u.From, u.To)
	if e != nil {
		return e
	}
	defer rows.Close()
	u.Devices = []Share{}
	other := Share{Name: "Unattributed", RX: u.RX, TX: u.TX, Starts: u.Starts}
	add := func(v Share) {
		if u.RX+u.TX > 0 {
			v.Percent = 100 * float64(v.RX+v.TX) / float64(u.RX+u.TX)
		}
		u.Devices = append(u.Devices, v)
	}
	for rows.Next() {
		var v Share
		if e = rows.Scan(&v.ID, &v.Name, &v.RX, &v.TX, &v.Starts); e != nil {
			return e
		}
		other.RX -= v.RX
		other.TX -= v.TX
		other.Starts -= v.Starts
		add(v)
	}
	if other.RX+other.TX > 0 || other.Starts > 0 {
		add(other)
	}
	return rows.Err()
}
func (u Usage) DeviceCSV(out io.Writer) error {
	w := csv.NewWriter(out)
	w.Write([]string{"from", "through", "device_id", "name", "rx_bytes", "tx_bytes", "starts", "percent"})
	for _, v := range u.Devices {
		name := v.Name
		if x := strings.TrimSpace(name); x != "" && strings.ContainsAny(x[:1], "=+-@") {
			name = "'" + name
		}
		w.Write([]string{u.From, u.Days[len(u.Days)-1].Day, v.ID, name, fmt.Sprint(v.RX), fmt.Sprint(v.TX), fmt.Sprint(v.Starts), fmt.Sprintf("%.2f", v.Percent)})
	}
	w.Flush()
	return w.Error()
}
