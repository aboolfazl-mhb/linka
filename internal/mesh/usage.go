package mesh

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

const usageHelp = "linka mesh usage NETWORK_ID week|month [YYYY-MM-DD] [--csv|--devices-csv|--json]\nlinka mesh budget NETWORK_ID [off|100MiB|5GiB]"
const schema6 = `
CREATE TABLE budgets(network TEXT PRIMARY KEY NOT NULL REFERENCES networks(id) ON DELETE CASCADE, cap INTEGER NOT NULL CHECK(cap>0), period TEXT NOT NULL DEFAULT '',level INTEGER NOT NULL DEFAULT 0);
PRAGMA user_version=6;`

type UsageDay struct {
	Day            string
	RX, TX, Starts int64
}
type Usage struct {
	Analytics
	From, To       string
	RX, TX, Starts int64
	Days           []UsageDay
}

func Bounds(day, period string) (time.Time, time.Time, error) {
	d, e := time.Parse(time.DateOnly, day)
	if e != nil {
		return d, d, e
	}
	switch period {
	case "week":
		d = d.AddDate(0, 0, -(int(d.Weekday())+1)%7)
		return d, d.AddDate(0, 0, 6), nil
	case "month":
		d = d.AddDate(0, 0, 1-d.Day())
		return d, d.AddDate(0, 1, -1), nil
	}
	return d, d, errors.New(usageHelp)
}
func (s *Store) Usage(id, period, day string) (Usage, error) {
	var u Usage
	a, b, e := Bounds(day, period)
	if e != nil {
		return u, e
	}
	if _, e = s.Get(id); e != nil {
		return u, e
	}
	u.From = a.Format(time.DateOnly)
	u.To = b.Format(time.DateOnly)
	today, _ := time.Parse(time.DateOnly, Day(0))
	tx, e := s.db.Begin()
	if e != nil {
		return u, e
	}
	defer tx.Rollback()
	rows, e := tx.Query("SELECT day,rx,tx,starts FROM daily WHERE network=? AND day BETWEEN ? AND ?", id, u.From, min(u.To, today.Format(time.DateOnly)))
	if e != nil {
		return u, e
	}
	defer rows.Close()
	data := map[string]UsageDay{}
	for rows.Next() {
		var v UsageDay
		if e = rows.Scan(&v.Day, &v.RX, &v.TX, &v.Starts); e != nil {
			return u, e
		}
		data[v.Day] = v
		u.RX += v.RX
		u.TX += v.TX
		u.Starts += v.Starts
	}
	if e = rows.Err(); e != nil {
		return u, e
	}
	for t := a; !t.After(b) && !t.After(today); t = t.AddDate(0, 0, 1) {
		day := t.Format(time.DateOnly)
		v := data[day]
		v.Day = day
		u.Days = append(u.Days, v)
	}
	if len(u.Days) == 0 {
		return u, errors.New("future period")
	}
	if e = u.analyze(tx, id, period, a, b, today); e != nil {
		return u, e
	}
	return u, tx.Commit()
}
func (u Usage) CSV(out io.Writer) error {
	w := csv.NewWriter(out)
	w.Write([]string{"date_tehran", "rx_bytes", "tx_bytes", "total_bytes", "starts"})
	for _, d := range u.Days {
		w.Write([]string{d.Day, fmt.Sprint(d.RX), fmt.Sprint(d.TX), fmt.Sprint(d.RX + d.TX), fmt.Sprint(d.Starts)})
	}
	w.Flush()
	return w.Error()
}

type Budget struct {
	Cap, Used int64
	Month     string
}

func parseCap(raw string) (int64, error) {
	v := strings.ToLower(strings.TrimSpace(raw))
	if v == "off" {
		return 0, nil
	}
	for suffix, m := range map[string]int64{"kib": 1 << 10, "mib": 1 << 20, "gib": 1 << 30, "tib": 1 << 40} {
		if strings.HasSuffix(v, suffix) {
			n, e := strconv.ParseInt(strings.TrimSpace(strings.TrimSuffix(v, suffix)), 10, 64)
			if e == nil && n > 0 && n <= (1<<60)/m {
				return n * m, nil
			}
		}
	}
	return 0, errors.New("use a positive integer with KiB, MiB, GiB, TiB or off")
}
func budgetAt(tx *sql.Tx, id, day string, update bool) (Budget, error) {
	b := Budget{Month: day[:7]}
	var period string
	var level int
	e := tx.QueryRow(`SELECT coalesce(b.cap,0),coalesce(b.period,''),coalesce(b.level,0),coalesce((SELECT sum(rx+tx) FROM daily WHERE network=n.id AND day BETWEEN ? AND ?),0) FROM networks n LEFT JOIN budgets b ON n.id=b.network WHERE n.id=?`, b.Month+"-01", b.Month+"-31", id).Scan(&b.Cap, &period, &level, &b.Used)
	if e != nil || !update || b.Cap == 0 {
		return b, e
	}
	if period != b.Month {
		level = 0
	}
	next := 0
	if b.Used >= b.Cap {
		next = 100
	} else if b.Used >= b.Cap-b.Cap/5 {
		next = 80
	}
	if next <= level {
		return b, nil
	}
	_, e = tx.Exec("UPDATE budgets SET period=?,level=? WHERE network=?", b.Month, next, id)
	if e != nil {
		return b, e
	}
	_, e = tx.Exec("INSERT INTO mesh_events(network,at,day,device,kind) VALUES(?,?,?,?,?)", id, time.Now().Unix(), day, b.Month, fmt.Sprintf("Budget %d%%", next))
	return b, e
}
func (s *Store) Budget(id, raw string) (Budget, error) {
	tx, e := s.db.Begin()
	if e != nil {
		return Budget{}, e
	}
	defer tx.Rollback()
	if raw != "" {
		cap, e := parseCap(raw)
		if e != nil {
			return Budget{}, e
		}
		if cap == 0 {
			_, e = tx.Exec("DELETE FROM budgets WHERE network=?", id)
		} else {
			_, e = tx.Exec("INSERT INTO budgets(network,cap) VALUES(?,?) ON CONFLICT(network) DO UPDATE SET cap=excluded.cap,period='',level=0 WHERE cap!=excluded.cap", id, cap)
		}
		if e != nil {
			return Budget{}, e
		}
	}
	b, e := budgetAt(tx, id, Day(0), raw != "")
	if e != nil {
		return b, e
	}
	return b, tx.Commit()
}
func (s *Store) account(id, day string, rx, txBytes int64, starts int, device ...string) error {
	tx, e := s.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	_, e = tx.Exec("INSERT INTO daily VALUES(?,?,?,?,?) ON CONFLICT(network,day) DO UPDATE SET rx=rx+excluded.rx,tx=tx+excluded.tx,starts=starts+excluded.starts", id, day, rx, txBytes, starts)
	if e != nil {
		return e
	}
	if len(device) == 2 && device[0] != "" {
		_, e = tx.Exec("INSERT INTO device_daily VALUES(?,?,?,?,?,?,?) ON CONFLICT(network,day,device) DO UPDATE SET rx=rx+excluded.rx,tx=tx+excluded.tx,starts=starts+excluded.starts,label=excluded.label", id, day, device[0], device[1], rx, txBytes, starts)
		if e != nil {
			return e
		}
	}
	if _, e = budgetAt(tx, id, day, true); e != nil {
		return e
	}
	return tx.Commit()
}
func (s *Store) usageCLI(a []string) error {
	bad := errors.New(usageHelp)
	if len(a) < 2 {
		return bad
	}
	if a[0] == "budget" {
		raw := ""
		if len(a) > 3 {
			return bad
		}
		if len(a) == 3 {
			raw = a[2]
			if raw == "" {
				return bad
			}
		}
		b, e := s.Budget(a[1], raw)
		if e != nil {
			return e
		}
		fmt.Printf("%s Tehran · used %d B · ", b.Month, b.Used)
		if b.Cap == 0 {
			fmt.Println("budget off")
		} else {
			fmt.Printf("cap %d B (%.1f%%)\n", b.Cap, 100*float64(b.Used)/float64(b.Cap))
		}
		return nil
	}
	format := a[len(a)-1]
	if format == "--devices-csv" || format == "--csv" || format == "--json" {
		a = a[:len(a)-1]
	}
	if len(a) != 3 && len(a) != 4 {
		return bad
	}
	day := Day(0)
	if len(a) == 4 {
		day = a[3]
	}
	u, e := s.Usage(a[1], a[2], day)
	if e != nil {
		return e
	}
	switch format {
	case "--devices-csv":
		return u.DeviceCSV(os.Stdout)
	case "--csv":
		return u.CSV(os.Stdout)
	case "--json":
		return json.NewEncoder(os.Stdout).Encode(u)
	}
	fmt.Printf("%s – %s Tehran · %d starts · RX %d B · TX %d B · total %d B\n", u.From, u.To, u.Starts, u.RX, u.TX, u.RX+u.TX)
	if c := u.Compare; c.HasPrevious {
		fmt.Printf("Matched %d days: %d B vs %d B", c.Days, c.Current, c.Previous)
		if c.Change != nil {
			fmt.Printf(" (%+.1f%%)", *c.Change)
		}
		fmt.Println()
	} else {
		fmt.Println("No comparable baseline")
	}
	if f := u.Forecast; f != nil {
		fmt.Printf("Estimated %s total: %d B (%d complete days)\n", f.Month, f.Bytes, f.Days)
	}
	for _, v := range u.Devices {
		fmt.Printf("%s %s %.2f%% · RX %d B · TX %d B\n", v.ID, v.Name, v.Percent, v.RX, v.TX)
	}
	for _, v := range u.Days {
		fmt.Println(v.Day, v.RX+v.TX, "B")
	}
	return nil
}
