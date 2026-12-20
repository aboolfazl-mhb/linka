package main

import (
	"fmt"
	"net/http"
	"strings"
)

type geoCoord struct {
	Lat  float64
	Lon  float64
	Name string
}

// Offline built-in country centroids (zero external GeoIP/tile/CDN requests)
var countryCoords = map[string]geoCoord{
	"US": {39.8, -98.5, "United States"}, "CA": {56.1, -106.3, "Canada"}, "GB": {55.3, -3.4, "United Kingdom"},
	"UK": {55.3, -3.4, "United Kingdom"}, "DE": {51.1, 10.4, "Germany"}, "FR": {46.2, 2.2, "France"},
	"NL": {52.1, 5.2, "Netherlands"}, "CH": {46.8, 8.2, "Switzerland"}, "AT": {47.5, 14.5, "Austria"},
	"SE": {60.1, 18.6, "Sweden"}, "NO": {60.4, 8.4, "Norway"}, "FI": {61.9, 25.7, "Finland"},
	"IS": {64.9, -19.0, "Iceland"}, "IT": {41.8, 12.5, "Italy"}, "ES": {40.4, -3.7, "Spain"},
	"PL": {51.9, 19.1, "Poland"}, "RO": {45.9, 24.9, "Romania"}, "BE": {50.5, 4.4, "Belgium"},
	"CZ": {49.8, 15.4, "Czechia"}, "IE": {53.1, -7.6, "Ireland"}, "TR": {38.9, 35.2, "Turkey"},
	"IR": {32.4, 53.6, "Iran"}, "AE": {23.4, 53.8, "UAE"}, "RU": {61.5, 105.3, "Russia"},
	"SG": {1.3, 103.8, "Singapore"}, "JP": {36.2, 138.2, "Japan"}, "KR": {35.9, 127.7, "South Korea"},
	"HK": {22.3, 114.1, "Hong Kong"}, "IN": {20.5, 78.9, "India"}, "AU": {-25.2, 133.7, "Australia"},
	"BR": {-14.2, -51.9, "Brazil"}, "ZA": {-30.5, 22.9, "South Africa"}, "UA": {48.3, 31.1, "Ukraine"},
	"BG": {42.7, 25.4, "Bulgaria"}, "HU": {47.1, 19.5, "Hungary"}, "DK": {56.2, 9.5, "Denmark"},
	"LU": {49.8, 6.1, "Luxembourg"}, "LV": {56.8, 24.6, "Latvia"}, "EE": {58.6, 25.0, "Estonia"},
}

type geoPoint struct {
	ID      string  `json:"id"`
	Kind    string  `json:"kind"` // server, hop, tor, user, attacker
	Label   string  `json:"label"`
	Sub     string  `json:"sub"`
	Country string  `json:"country"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
}

type geoArc struct {
	FromLat float64 `json:"from_lat"`
	FromLon float64 `json:"from_lon"`
	ToLat   float64 `json:"to_lat"`
	ToLon   float64 `json:"to_lon"`
	Kind    string  `json:"kind"` // chain, tor, attack
	Label   string  `json:"label"`
}

func lookupCoord(code string) (geoCoord, bool) {
	c, ok := countryCoords[strings.ToUpper(strings.TrimSpace(code))]
	return c, ok
}

func (s *webServer) registerGeoMapRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/geomap", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		points := []geoPoint{}
		arcs := []geoArc{}

		// 1. Local LINKA Server Anchor
		srvCC := "DE"
		s.idCache.mu.Lock()
		if s.idCache.system.Country != "" {
			srvCC = s.idCache.system.Country
		}
		s.idCache.mu.Unlock()
		srvCoord, ok := lookupCoord(srvCC)
		if !ok {
			srvCoord = countryCoords["DE"]
			srvCC = "DE"
		}
		points = append(points, geoPoint{
			ID: "srv", Kind: "server", Label: "LINKA Server", Sub: srvCoord.Name,
			Country: srvCC, Lat: srvCoord.Lat, Lon: srvCoord.Lon,
		})

		// 2. Active VPN / Multi-Hop Chain -> Tor Route Arcs
		smp := read(s.dir, false)().(sample)
		prevLat, prevLon := srvCoord.Lat, srvCoord.Lon

		if smp.state == "active" && smp.active != "" && smp.active != "tor-exit" {
			itemByName := map[string]item{}
			for _, it := range smp.items {
				itemByName[it.name] = it
			}
			var hops []string
			if s.chains != nil {
				if ac := s.chains.FindByProfile(smp.active); ac != nil {
					hops = ac.Hops
				}
			}
			if len(hops) == 0 {
				hops = []string{smp.active}
			}
			for i, h := range hops {
				cc := "NL"
				title := h
				if it, ok := itemByName[h]; ok {
					code, ct := country(it.title)
					if code != "" {
						cc = code
					}
					if ct != "" {
						title = ct
					}
				}
				c, ok := lookupCoord(cc)
				if !ok {
					c = countryCoords["NL"]
				}
				// Slight offset if two hops share same country so both dots stay visible
				lat := c.Lat + float64(i)*0.7
				lon := c.Lon + float64(i)*0.9
				points = append(points, geoPoint{
					ID: fmt.Sprintf("hop-%d", i), Kind: "hop",
					Label: fmt.Sprintf("Hop %d: %s", i+1, title), Sub: cc + " · " + h,
					Country: cc, Lat: lat, Lon: lon,
				})
				arcs = append(arcs, geoArc{
					FromLat: prevLat, FromLon: prevLon, ToLat: lat, ToLon: lon,
					Kind: "chain", Label: fmt.Sprintf("Hop %d", i+1),
				})
				prevLat, prevLon = lat, lon
			}
		}

		if s.tor != nil {
			tst := s.tor.Status()
			if tst.Running {
				torCC := "CH"
				if len(tst.Config.ExitNodes) >= 4 && strings.HasPrefix(tst.Config.ExitNodes, "{") {
					torCC = strings.ToUpper(tst.Config.ExitNodes[1:3])
				}
				tc, ok := lookupCoord(torCC)
				if !ok {
					tc = countryCoords["CH"]
				}
				points = append(points, geoPoint{
					ID: "tor", Kind: "tor", Label: "Tor Exit Node", Sub: tst.ExitIP,
					Country: torCC, Lat: tc.Lat - 1.2, Lon: tc.Lon + 1.5,
				})
				arcs = append(arcs, geoArc{
					FromLat: prevLat, FromLon: prevLon, ToLat: tc.Lat - 1.2, ToLon: tc.Lon + 1.5,
					Kind: "tor", Label: "Tor 3-Hop",
				})
			}
		}

		// 3. Blocked IDS / Honeypot Attackers
		atkCount := 0
		if s.honeypot != nil {
			for i, h := range s.honeypot.Status().Hits {
				if i >= 6 {
					break
				}
				atkCount++
				// Deterministic spread on map for visual threat indicator
				lat := 20.0 + float64((i*17)%40)
				lon := -80.0 + float64((i*47)%180)
				points = append(points, geoPoint{
					ID: fmt.Sprintf("atk-hp-%d", i), Kind: "attacker",
					Label: "Honeypot: " + h.IP, Sub: h.Target, Lat: lat, Lon: lon,
				})
				arcs = append(arcs, geoArc{
					FromLat: lat, FromLon: lon, ToLat: srvCoord.Lat, ToLon: srvCoord.Lon,
					Kind: "attack", Label: h.Target,
				})
			}
		}

		writeJSONResp(w, http.StatusOK, map[string]any{
			"points":          points,
			"arcs":            arcs,
			"attacker_count":  atkCount,
			"server_country":  srvCC,
		})
	}))
}
