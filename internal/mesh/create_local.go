package mesh

import (
	"crypto/ecdh"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"net/netip"
	"strings"
)

type LocalNetwork struct {
	Network
	MemberID, DeviceID, Device, IP string
}

// Save the entire initial roster and identity in the same transaction as the network.
func (s *Store) CreateLocal(n Network, device string) (LocalNetwork, error) {
	device = strings.TrimSpace(device)
	if n.ID != "" || device == "" || !validText(device, 64) {
		return LocalNetwork{}, errors.New("use a device name of 1–64 printable characters")
	}
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return LocalNetwork{}, err
	}
	var id [16]byte
	if _, err = rand.Read(id[:]); err != nil {
		return LocalNetwork{}, err
	}
	out := LocalNetwork{Device: device, MemberID: fmt.Sprintf("MEM-%X", id[:8]), DeviceID: fmt.Sprintf("DEV-%X", id[8:])}
	out.Network, err = s.save(n, func(tx *sql.Tx, net Network) error {
		if _, e := tx.Exec("INSERT INTO members(id,network,name,policy) VALUES(?,?,?,'none')", out.MemberID, net.ID, device); e != nil {
			return e
		}
		ip, e := freeIP(tx, net.ID, net.CIDR)
		if e != nil {
			return e
		}
		out.IP = ip
		if _, e = tx.Exec("INSERT INTO devices(id,network,member,name,ip) VALUES(?,?,?,?,?)", out.DeviceID, net.ID, out.MemberID, device, ip); e != nil {
			return e
		}
		enc := base64.StdEncoding.EncodeToString
		_, e = tx.Exec("INSERT INTO identities(device,secret,pub) VALUES(?,?,?)", out.DeviceID, enc(key.Bytes()), enc(key.PublicKey().Bytes()))
		return e
	})
	if err != nil {
		return LocalNetwork{}, err
	}
	return out, nil
}

func SuggestSubnet(nets []Network, routes []netip.Prefix) string {
	used := append([]netip.Prefix(nil), routes...)
	for _, n := range nets {
		if p, err := netip.ParsePrefix(n.CIDR); err == nil {
			used = append(used, p)
		}
	}
	for i := 0; i < 256; i++ {
		p := netip.PrefixFrom(netip.AddrFrom4([4]byte{10, byte(77 + i), 0, 0}), 24)
		free := true
		for _, r := range used {
			if r.Bits() > 0 && p.Overlaps(r) {
				free = false
				break
			}
		}
		if free {
			return p.String()
		}
	}
	return ""
}
