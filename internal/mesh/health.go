package mesh

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

type Health struct {
	Name, CIDR                                              string
	Members, Devices, Disabled, Unpaired, Local, Remote, Up int
	RX, TX                                                  uint64
	At                                                      time.Time
	Missing                                                 []string
	Issues                                                  []string
	Interfaces                                              string
}

func (s *Store) Health(id string) (Health, error) {
	h := Health{At: time.Now()}
	e := s.db.QueryRow("SELECT name,cidr,(SELECT count(*) FROM members WHERE network=networks.id) FROM networks WHERE id=?", id).Scan(&h.Name, &h.CIDR, &h.Members)
	if e != nil {
		return h, e
	}
	for _, f := range []string{"/usr/sbin/ip", "/usr/bin/wg", "/usr/sbin/nft"} {
		if st, e := os.Stat(f); e != nil || st.Mode()&0111 == 0 {
			h.Missing = append(h.Missing, f)
		}
	}
	rows, e := s.db.Query(`SELECT d.id,d.enabled AND m.enabled,i.pub IS NOT NULL,i.secret IS NOT NULL FROM devices d JOIN members m ON m.id=d.member LEFT JOIN identities i ON i.device=d.id WHERE d.network=? ORDER BY d.id`, id)
	if e != nil {
		return h, e
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var enabled, paired, local bool
		if e = rows.Scan(&id, &enabled, &paired, &local); e != nil {
			return h, e
		}
		h.Devices++
		if !enabled {
			h.Disabled++
		}
		if !paired {
			h.Unpaired++
			continue
		}
		if !local {
			h.Remote++
			continue
		}
		h.Local++
		if !validID(id) {
			return h, errors.New("invalid device ID")
		}
		name := iface(id)
		dev, e := net.InterfaceByName(name)
		if e != nil || dev.Flags&net.FlagUp == 0 {
			continue
		}
		h.Up++
		h.Interfaces += fmt.Sprint(dev.Index, "/")
		for _, k := range []string{"rx", "tx"} {
			data, e := os.ReadFile("/sys/class/net/" + name + "/statistics/" + k + "_bytes")
			n, err := strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64)
			if e != nil || err != nil {
				h.Issues = append(h.Issues, "Counter unavailable: "+k)
				continue
			}
			if k == "rx" {
				h.RX += n
			} else {
				h.TX += n
			}
		}
	}
	if e = rows.Err(); e != nil {
		return h, e
	}
	if len(h.Missing) > 0 {
		h.Issues = append(h.Issues, "Missing: "+strings.Join(h.Missing, " "))
	}
	if h.Members == 0 {
		h.Issues = append(h.Issues, "Add a member first")
	} else if h.Devices == 0 {
		h.Issues = append(h.Issues, "Add a device")
	} else {
		if h.Local == 0 {
			h.Issues = append(h.Issues, "Generate a local key in T")
		} else if h.Up == 0 {
			h.Issues = append(h.Issues, "Local tunnel is down")
		}
		if h.Remote == 0 {
			h.Issues = append(h.Issues, "No remote peer registered")
		}
		if h.Disabled > 0 {
			h.Issues = append(h.Issues, "Check disabled devices or members")
		}
	}
	return h, nil
}
func (h Health) Rates(prev Health) string {
	dt := h.At.Sub(prev.At).Seconds()
	if prev.At.IsZero() || h.Up == 0 || dt <= 0 || h.Interfaces != prev.Interfaces || h.RX < prev.RX || h.TX < prev.TX {
		return "RX / TX   —"
	}
	return fmt.Sprintf("RX %.1f KiB/s   TX %.1f KiB/s", float64(h.RX-prev.RX)/1024/dt, float64(h.TX-prev.TX)/1024/dt)
}

const healthHelp = "linka mesh health NETWORK_ID [--json]"

func (s *Store) healthCLI(a []string) error {
	if len(a) != 2 && (len(a) != 3 || a[2] != "--json") {
		return errors.New(healthHelp)
	}
	h, e := s.Health(a[1])
	if e != nil {
		return e
	}
	if len(a) == 3 {
		return json.NewEncoder(os.Stdout).Encode(h)
	}
	fmt.Printf("%s  %s\nMembers %d · Devices %d · Disabled %d · Unpaired %d\nInterfaces UP %d/%d · Registered peers %d\nRX %d B · TX %d B\n", h.Name, h.CIDR, h.Members, h.Devices, h.Disabled, h.Unpaired, h.Up, h.Local, h.Remote, h.RX, h.TX)
	for _, line := range h.Issues {
		fmt.Println("-", line)
	}
	return nil
}
func (s *Store) Locals(remote string) ([]Entry, error) {
	rows, e := s.db.Query("SELECT d.id,d.name,d.ip FROM devices d JOIN identities i ON i.device=d.id JOIN members m ON m.id=d.member WHERE i.secret IS NOT NULL AND m.enabled AND d.enabled AND d.network=(SELECT network FROM devices WHERE id=?) ORDER BY d.name,d.id", remote)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []Entry
	for rows.Next() {
		var v Entry
		if e = rows.Scan(&v.ID, &v.Name, &v.IP); e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
