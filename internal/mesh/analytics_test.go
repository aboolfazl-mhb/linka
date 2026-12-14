package mesh

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestAnalytics(t *testing.T) {
	s, e := Open(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	n, e := s.Save(Network{Name: "test", CIDR: "10.96.77.0/24"})
	must(e)
	must(s.account(n.ID, "2024-02-01", 100, 0, 1))
	must(s.account(n.ID, "2024-03-01", 120, 30, 1, "DEV-1", "=unsafe"))
	must(s.account(n.ID, "2024-03-30", 25, 0, 1, "DEV-2", "Phone"))
	must(s.account(n.ID, "2024-03-31", 25, 0, 0))
	a, e := s.Usage(n.ID, "month", "2024-03-10")
	must(e)
	if a.Compare.Days != 29 || a.Compare.Change == nil || *a.Compare.Change != 50 || a.Compare.Current != 150 || a.Forecast != nil {
		t.Fatal(a)
	}
	if len(a.Devices) != 3 || a.Devices[0].Percent != 75 || a.Devices[2].Name != "Unattributed" {
		t.Fatal(a.Devices)
	}
	var b bytes.Buffer
	must(a.DeviceCSV(&b))
	if !strings.Contains(b.String(), "'=unsafe") {
		t.Fatal(b.String())
	}
	d := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
	if forecast(d.AddDate(0, 0, 2), d, 200, 200) != nil {
		t.Fatal("too soon")
	}
	if f := forecast(d.AddDate(0, 0, 3), d, 300, 350); f.Bytes != 2900 {
		t.Fatal(f)
	}
	if f := forecast(d.AddDate(0, 0, 3), d, 300, 4000); f.Bytes != 4000 {
		t.Fatal(f)
	}
	must(s.Delete(n))
	var count int
	must(s.db.QueryRow("select count(*) from device_daily").Scan(&count))
	if count != 0 {
		t.Fatal(count)
	}
}
