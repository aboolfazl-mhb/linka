package mesh

import (
	"database/sql"
	"fmt"
	"net"
	"os"
	"strings"
)

func (s *Store) Identity(id string) (pub, ep string, local bool, e error) {
	e = s.db.QueryRow("SELECT pub,endpoint,secret IS NOT NULL FROM identities WHERE device=?", id).Scan(&pub, &ep, &local)
	if e == sql.ErrNoRows {
		e = nil
	}
	return
}
func LinkStats(id string) string {
	if !validID(id) {
		return "Invalid device"
	}
	name := iface(id)
	dev, e := net.InterfaceByName(name)
	if e != nil || dev.Flags&net.FlagUp == 0 {
		return "Interface DOWN"
	}
	read := func(k string) string {
		b, e := os.ReadFile("/sys/class/net/" + name + "/statistics/" + k + "_bytes")
		if e != nil {
			return "?"
		}
		return strings.TrimSpace(string(b))
	}
	return fmt.Sprintf("Interface UP · RX %s B · TX %s B", read("rx"), read("tx"))
}

func (s *Store) Counts() (map[string][3]int, error) {
	out := map[string][3]int{}
	rows, e := s.db.Query("SELECT m.network,count(DISTINCT m.id),count(d.id),count(i.device) FROM members m LEFT JOIN devices d ON d.member=m.id LEFT JOIN identities i ON i.device=d.id GROUP BY m.network")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var c [3]int
		if e = rows.Scan(&id, &c[0], &c[1], &c[2]); e != nil {
			return nil, e
		}
		out[id] = c
	}
	return out, rows.Err()
}
