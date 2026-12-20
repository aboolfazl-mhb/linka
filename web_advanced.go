package main

import (
	"app/linka/internal/mesh"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type clientRateSample struct {
	Down int64
	Up   int64
	At   time.Time
}

func readServerActivity(serverID int64) activityBook {
	dev := fmt.Sprintf("lk0_%d", serverID)
	var book activityBook
	for _, p := range []string{
		activityPath(dev),
		filepath.Join("/var/lib/linka-access", dev, "activity.json"),
	} {
		if b, err := os.ReadFile(p); err == nil && len(b) > 0 {
			if json.Unmarshal(b, &book) == nil && book.Clients != nil {
				return book
			}
		}
	}
	return book
}

func fmtHumanTime(unixSec int64) string {
	if unixSec <= 0 {
		return "—"
	}
	return time.Unix(unixSec, 0).Format("2006-01-02 15:04:05")
}

func (s *webServer) registerAdvancedRoutes(mux *http.ServeMux) {
	// --- ROUTING ADVANCED CRUD ---
	mux.HandleFunc("GET /api/routing/candidates", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		smp := read(s.dir, false)().(sample)
		plan, _ := loadRoutes()
		assigned := map[string]bool{}
		for _, rv := range plan {
			assigned[rv.Profile] = true
		}
		used, _ := unavailable(s.dir, plan)
		type candDTO struct {
			Name  string `json:"name"`
			Title string `json:"title"`
			Kind  string `json:"kind"`
		}
		cands := []candDTO{}
		for _, it := range smp.items {
			if !assigned[it.name] && routingOutbound(s.dir, it.name) != nil {
				_, cleanTitle := country(it.title)
				cands = append(cands, candDTO{Name: it.name, Title: cleanTitle, Kind: it.kind})
			}
		}
		writeJSONResp(w, http.StatusOK, map[string]any{
			"candidates":    cands,
			"suggested_vip": nextVIP(used),
		})
	}))

	mux.HandleFunc("POST /api/routing/add", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Profile string `json:"profile"`
			IP      string `json:"ip"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.Profile) || strings.TrimSpace(req.IP) == "" {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "valid profile and virtual IP required"})
			return
		}
		out, err := s.execSelf("", "routing", "add", req.Profile, strings.TrimSpace(req.IP))
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "routing_add", "ok", req.Profile+" -> "+req.IP)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": out})
	}))

	mux.HandleFunc("POST /api/routing/edit", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Profile string `json:"profile"`
			Field   string `json:"field"` // ip, user, app, mesh
			Value   string `json:"value"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.Profile) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid request"})
			return
		}
		switch req.Field {
		case "ip", "user", "app", "mesh":
		default:
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "field must be ip, user, app, or mesh"})
			return
		}
		val := strings.TrimSpace(req.Value)
		if val == "" {
			val = "-"
		}
		out, err := s.execSelf("", "routing", req.Field, req.Profile, val)
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "routing_edit", "ok", fmt.Sprintf("%s %s=%s", req.Profile, req.Field, val))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": out})
	}))

	mux.HandleFunc("POST /api/routing/remove", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		var req struct {
			Profile string `json:"profile"`
		}
		if err := readJSONBody(r, &req); err != nil || !validName.MatchString(req.Profile) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid profile"})
			return
		}
		out, err := s.execSelf("", "routing", "remove", req.Profile, "REMOVE")
		if err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": out})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "routing_remove", "warn", req.Profile)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true, "message": out})
	}))

	// --- ACCESS SERVER ADVANCED CRUD ---
	mux.HandleFunc("GET /api/access/exits", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		if s.tor != nil {
			_, _ = s.tor.CreateSingBoxProfile()
		}
		opts := exitOptions(s.dir)
		type optDTO struct {
			Key   string `json:"key"`
			Label string `json:"label"`
			Code  string `json:"code"`
		}
		out := make([]optDTO, 0, len(opts)+1)
		torLabel := "🧅 VPN → Tor / Tor Exit (tor-exit · 127.0.0.1:9050)"
		torAdded := false
		for i, o := range opts {
			if o.key == "tor-exit" {
				continue
			}
			out = append(out, optDTO{Key: o.key, Label: o.label, Code: o.code})
			// Place Tor / VPN->Tor prominently right after Direct IPv4
			if i == 1 && !torAdded {
				out = append(out, optDTO{Key: "tor-exit", Label: torLabel, Code: "TOR"})
				torAdded = true
			}
		}
		if !torAdded {
			out = append(out, optDTO{Key: "tor-exit", Label: torLabel, Code: "TOR"})
		}
		// Include all saved Multi-Hop VPN / VPN->Tor Chains right near the top
		if s.chains != nil {
			chains := s.chains.List()
			chainOpts := make([]optDTO, 0, len(chains))
			for _, ch := range chains {
				torPart := ""
				if ch.EndWithTor {
					torPart = " → 🧅 Tor"
				}
				chainOpts = append(chainOpts, optDTO{
					Key:   ch.ProfileName,
					Label: fmt.Sprintf("🔗 Chain: %s (%s%s)", ch.Name, strings.Join(ch.Hops, " → "), torPart),
					Code:  fmt.Sprintf("%d-HOP", len(ch.Hops)),
				})
			}
			if len(chainOpts) > 0 {
				insertAt := min(3, len(out))
				merged := make([]optDTO, 0, len(out)+len(chainOpts))
				merged = append(merged, out[:insertAt]...)
				merged = append(merged, chainOpts...)
				merged = append(merged, out[insertAt:]...)
				out = merged
			}
		}
		writeJSONResp(w, http.StatusOK, map[string]any{"exits": out})
	}))

	mux.HandleFunc("POST /api/access/delete", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		if db == nil {
			writeJSONResp(w, http.StatusServiceUnavailable, map[string]any{"error": "store unavailable"})
			return
		}
		var req struct {
			ServerID int64 `json:"server_id"`
		}
		if err := readJSONBody(r, &req); err != nil || req.ServerID <= 0 {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid server_id"})
			return
		}
		servers, err := accessList(db)
		if err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		for _, srv := range servers {
			if srv.ID == req.ServerID {
				if tcpLive(srv.ID) {
					writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "stop listener before deleting server"})
					return
				}
				if srv.Count > 0 {
					writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "remove client reservations first"})
					return
				}
				if err := deleteAccess(srv); err != nil {
					writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
					return
				}
				s.auth.Audit(clientIPKey(r), sess.Username, "access_delete", "warn", srv.Name)
				writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
				return
			}
		}
		writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "server not found"})
	}))

	mux.HandleFunc("POST /api/access/client/config", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		if db == nil {
			writeJSONResp(w, http.StatusServiceUnavailable, map[string]any{"error": "store unavailable"})
			return
		}
		var req struct {
			ServerID int64   `json:"server_id"`
			ClientID int64   `json:"client_id"`
			Exit     *string `json:"exit"`
			Limits   *string `json:"limits"`
			Policy   *string `json:"policy"`
			Disabled *bool   `json:"disabled"`
		}
		if err := readJSONBody(r, &req); err != nil || req.ServerID <= 0 || req.ClientID <= 0 {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid server_id or client_id"})
			return
		}
		servers, err := accessList(db)
		if err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		var srv *accessServer
		for i := range servers {
			if servers[i].ID == req.ServerID {
				srv = &servers[i]
				break
			}
		}
		if srv == nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "server not found"})
			return
		}
		if tcpLive(srv.ID) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "stop listener before editing client"})
			return
		}
		clients, err := accessClients(db, srv.ID)
		if err != nil {
			writeJSONResp(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		var cli *reservation
		for i := range clients {
			if clients[i].ID == req.ClientID {
				cli = &clients[i]
				break
			}
		}
		if cli == nil {
			writeJSONResp(w, http.StatusNotFound, map[string]any{"error": "client not found"})
			return
		}
		if req.Exit != nil {
			ex := strings.TrimSpace(*req.Exit)
			if ex == "tor-exit" && s.tor != nil {
				_, _ = s.tor.CreateSingBoxProfile()
				if !s.tor.Status().Running {
					_ = s.tor.Start()
				}
			} else if strings.HasPrefix(ex, "chain-") && s.chains != nil {
				if ch := s.chains.FindByProfile(ex); ch != nil && ch.EndWithTor {
					_, _ = s.chains.Activate(ch.ID, s)
				}
			}
			if err := changed(db.Exec("INSERT INTO access_exits(client,selection) SELECT id,? FROM access_reservations WHERE id=? AND server=? ON CONFLICT(client) DO UPDATE SET selection=excluded.selection", ex, cli.ID, srv.ID)); err != nil {
				writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
		}
		if req.Limits != nil {
			if err := saveLimits(*srv, *cli, strings.TrimSpace(*req.Limits)); err != nil {
				writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
		}
		if req.Policy != nil {
			if err := saveLAN(*srv, *cli, strings.TrimSpace(*req.Policy)); err != nil {
				writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
		}
		if req.Disabled != nil {
			dis := 0
			if *req.Disabled {
				dis = 1
			}
			if _, err := db.Exec("INSERT INTO device_policy(client,disabled) VALUES(?,?) ON CONFLICT(client) DO UPDATE SET disabled=excluded.disabled", cli.ID, dis); err != nil {
				writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "access_client_config", "ok", srv.Name+"/"+cli.Name)
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	mux.HandleFunc("POST /api/access/client/delete", s.requireWrite(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		if db == nil {
			writeJSONResp(w, http.StatusServiceUnavailable, map[string]any{"error": "store unavailable"})
			return
		}
		var req struct {
			ServerID int64 `json:"server_id"`
			ClientID int64 `json:"client_id"`
		}
		if err := readJSONBody(r, &req); err != nil || req.ServerID <= 0 || req.ClientID <= 0 {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "invalid ids"})
			return
		}
		if tcpLive(req.ServerID) {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": "stop listener before removing client"})
			return
		}
		if err := changed(db.Exec("DELETE FROM access_reservations WHERE id=? AND server=?", req.ClientID, req.ServerID)); err != nil {
			writeJSONResp(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		s.auth.Audit(clientIPKey(r), sess.Username, "access_client_delete", "warn", fmt.Sprintf("server=%d client=%d", req.ServerID, req.ClientID))
		writeJSONResp(w, http.StatusOK, map[string]any{"ok": true})
	}))

	// --- NETWORK TOPOLOGY GRAPH API ---
	mux.HandleFunc("GET /api/topology", s.requireRead(func(w http.ResponseWriter, r *http.Request, sess webSession) {
		type topoNode struct {
			ID         string            `json:"id"`
			Layer      int               `json:"layer"` // 0=users, 1=host/access/mesh, 2=core, 3..N=vpn/chain/tor/internet
			Kind       string            `json:"kind"`  // client, host, core, vpn, route, access, mesh, site, internet
			Label      string            `json:"label"`
			Sub        string            `json:"sub"`
			Status     string            `json:"status"` // ok, warn, off
			Online     bool              `json:"online,omitempty"`
			HasTraffic bool              `json:"has_traffic,omitempty"`
			Bps        float64           `json:"bps,omitempty"`
			ServerID   string            `json:"server_id,omitempty"`
			ExitTarget string            `json:"exit_target,omitempty"`
			Meta       map[string]string `json:"meta"`
		}
		type topoEdge struct {
			From    string  `json:"from"`
			To      string  `json:"to"`
			Label   string  `json:"label"`
			Active  bool    `json:"active"`
			Kind    string  `json:"kind"` // client, vpn, route, access, mesh
			Bps     float64 `json:"bps"`
			DownBps float64 `json:"down_bps"`
			UpBps   float64 `json:"up_bps"`
		}
		type topoUserDTO struct {
			ID         string  `json:"id"`
			Name       string  `json:"name"`
			ServerID   int64   `json:"server_id"`
			ServerNode string  `json:"server_node"`
			ServerName string  `json:"server_name"`
			Protocol   string  `json:"protocol"`
			IP         string  `json:"ip"`
			Online     bool    `json:"online"`
			HasTraffic bool    `json:"has_traffic"`
			DownBps    float64 `json:"down_bps"`
			UpBps      float64 `json:"up_bps"`
			TotalDown  int64   `json:"total_down"`
			TotalUp    int64   `json:"total_up"`
			TodayDown  int64   `json:"today_down"`
			TodayUp    int64   `json:"today_up"`
			Endpoint   string  `json:"endpoint"`
			Exit       string  `json:"exit"`
			ExitLabel  string  `json:"exit_label"`
			Since      string  `json:"since"`
			LastSeen   string  `json:"last_seen"`
		}

		smp := read(s.dir, false)().(sample)
		snap := s.tel.Snapshot()
		hostBps := snap.HostDownBps + snap.HostUpBps
		vpnBps := snap.VPNDownBps + snap.VPNUpBps
		if tunSt, ok := snap.Interfaces["linka0"]; ok && vpnBps == 0 && smp.state == "active" {
			vpnBps = tunSt.RXBps + tunSt.TXBps
		}
		nodes := []topoNode{}
		edges := []topoEdge{}
		users := []topoUserDTO{}

		// Local Host (Layer 1)
		hostSub := snap.PrimaryIface
		if hostSub == "" {
			hostSub = "127.0.0.1:17890"
		} else if smp.tun {
			hostSub = "TUN linka0 · " + snap.PrimaryIface
		}
		hostSt := "ok"
		if snap.PrimaryIface == "" && smp.state != "active" {
			hostSt = "off"
		}
		nodes = append(nodes, topoNode{
			ID: "host", Layer: 1, Kind: "host", Label: "Local Host", Sub: hostSub, Status: hostSt,
			Online: hostSt == "ok", HasTraffic: hostBps > 0, Bps: hostBps,
			Meta: map[string]string{
				"Primary NIC": snap.PrimaryIface,
				"NIC RX":      usageSize(snap.HostTotalDown),
				"NIC TX":      usageSize(snap.HostTotalUp),
				"Proxy":       "127.0.0.1:17890",
				"TUN":         fmt.Sprintf("%t", smp.tun),
				"Smart":       fmt.Sprintf("%t", smp.smart),
			},
		})

		// Core Engine (Layer 2)
		coreSt := "off"
		if smp.state == "active" || hostBps > 0 {
			coreSt = "ok"
		}
		nodes = append(nodes, topoNode{
			ID: "core", Layer: 2, Kind: "core", Label: "LINKA Core", Sub: "sing-box · v" + version, Status: coreSt,
			Online: coreSt == "ok", HasTraffic: (vpnBps + hostBps) > 0, Bps: max(vpnBps, hostBps),
			Meta: map[string]string{
				"State":        smp.state,
				"Telemetry":    snap.Source,
				"Active Conns": fmt.Sprintf("%d", snap.VPNConns),
				"Profiles":     fmt.Sprintf("%d", len(smp.items)),
				"Uptime":       smp.since,
			},
		})
		hostEdgeDown, hostEdgeUp := snap.HostDownBps, snap.HostUpBps
		if snap.VPNLive {
			hostEdgeDown, hostEdgeUp = snap.VPNDownBps, snap.VPNUpBps
		}
		edges = append(edges, topoEdge{
			From: "host", To: "core",
			Label:   map[bool]string{true: "TUN", false: snap.PrimaryIface}[smp.tun],
			Active:  smp.state == "active" || (hostEdgeDown+hostEdgeUp) > 0,
			Kind:    "vpn",
			Bps:     hostEdgeDown + hostEdgeUp,
			DownBps: hostEdgeDown,
			UpBps:   hostEdgeUp,
		})

		// Determine exact Tor & VPN chain mode
		var torSt torStatusDTO
		torRunning := false
		if s.tor != nil {
			torSt = s.tor.Status()
			torRunning = torSt.Running
		}
		hasRealVPN := smp.state == "active" && smp.active != "" && smp.active != "—" && smp.active != "tor-exit"
		var activeChain *vpnChain
		if hasRealVPN && s.chains != nil {
			activeChain = s.chains.FindByProfile(smp.active)
		}
		isVPNToTor := hasRealVPN && torRunning && torSt.Config.Mode == "vpn_tor"
		isDirectTor := (smp.state == "active" && smp.active == "tor-exit") || (!hasRealVPN && torRunning)

		hopCount := 1
		if activeChain != nil && len(activeChain.Hops) >= 2 {
			hopCount = len(activeChain.Hops)
		}

		inetLayer := 4
		if activeChain != nil && len(activeChain.Hops) >= 2 {
			inetLayer = 3 + hopCount
			if isVPNToTor {
				inetLayer = 4 + hopCount
			}
		} else if isVPNToTor {
			inetLayer = 5
		}

		// Public Internet Egress (dynamic last layer)
		inetMode := "Direct"
		if activeChain != nil && len(activeChain.Hops) >= 2 {
			if isVPNToTor {
				inetMode = fmt.Sprintf("Chain (%d-Hop VPN) → Tor", hopCount)
			} else {
				inetMode = fmt.Sprintf("Chain (%d-Hop: %s)", hopCount, activeChain.Name)
			}
		} else if isVPNToTor {
			inetMode = "VPN → Tor (Onion-over-VPN)"
		} else if isDirectTor {
			inetMode = "Tor (3-Hop)"
		} else if hasRealVPN {
			inetMode = "VPN (" + smp.active + ")"
		}
		nodes = append(nodes, topoNode{
			ID: "inet", Layer: inetLayer, Kind: "internet", Label: "Public Internet", Sub: inetMode, Status: "ok",
			Online: true, HasTraffic: (vpnBps + hostBps) > 0, Bps: max(vpnBps, hostBps),
			Meta: map[string]string{
				"Exit Mode": inetMode,
				"Egress RX": usageSize(snap.HostTotalDown),
				"Egress TX": usageSize(snap.HostTotalUp),
			},
		})

		// Active VPN Node(s) — either N-Hop Chain (Layers 3..3+N-1) or Single VPN (Layer 3)
		lastVPNNodeID := "vpn-active"
		if hasRealVPN && activeChain != nil && len(activeChain.Hops) >= 2 {
			itemByName := map[string]item{}
			for _, it := range smp.items {
				itemByName[it.name] = it
			}
			prevID := "core"
			for idx, hopName := range activeChain.Hops {
				hopID := fmt.Sprintf("chain-hop-%d", idx)
				hKind := "VPN"
				hTitle := hopName
				if it, ok := itemByName[hopName]; ok {
					hKind = it.kind
					_, ct := country(it.title)
					if ct != "" {
						hTitle = ct
					}
				}
				nodes = append(nodes, topoNode{
					ID: hopID, Layer: 3 + idx, Kind: "vpn",
					Label: fmt.Sprintf("Hop %d: %s", idx+1, hTitle),
					Sub:   fmt.Sprintf("%s · %s", hKind, hopName),
					Status: "ok", Online: true, HasTraffic: max(vpnBps, hostBps) > 0, Bps: max(vpnBps, hostBps),
					Meta: map[string]string{
						"Chain":       activeChain.Name,
						"Hop":         fmt.Sprintf("%d of %d", idx+1, len(activeChain.Hops)),
						"Profile":     hopName,
						"Protocol":    hKind,
						"Connections": fmt.Sprintf("%d", snap.VPNConns),
						"Tunnel RX":   usageSize(snap.VPNTotalDown),
						"Tunnel TX":   usageSize(snap.VPNTotalUp),
						"Uptime":      smp.since,
					},
				})
				edges = append(edges, topoEdge{
					From: prevID, To: hopID,
					Label:   fmt.Sprintf("Hop %d · %s", idx+1, hKind),
					Active:  true, Kind: "vpn",
					Bps:     max(vpnBps, hostBps),
					DownBps: snap.VPNDownBps, UpBps: snap.VPNUpBps,
				})
				prevID = hopID
			}
			lastVPNNodeID = prevID
			if !isVPNToTor {
				edges = append(edges, topoEdge{
					From: lastVPNNodeID, To: "inet", Label: "Chain Exit", Active: true, Kind: "vpn",
					Bps: max(vpnBps, hostBps), DownBps: snap.VPNDownBps, UpBps: snap.VPNUpBps,
				})
			}
		} else if hasRealVPN {
			activeKind := "VPN"
			activeTitle := smp.active
			for _, it := range smp.items {
				if it.name == smp.active {
					activeKind = it.kind
					_, activeTitle = country(it.title)
					break
				}
			}
			nodes = append(nodes, topoNode{
				ID: "vpn-active", Layer: 3, Kind: "vpn", Label: "VPN: " + activeTitle, Sub: activeKind + " · " + smp.active, Status: "ok",
				Online: true, HasTraffic: max(vpnBps, hostBps) > 0, Bps: max(vpnBps, hostBps),
				Meta: map[string]string{
					"Profile":     smp.active,
					"Protocol":    activeKind,
					"Hop Order":   map[bool]string{true: "Hop 1 (VPN → Tor)", false: "Direct Exit"}[isVPNToTor],
					"Connections": fmt.Sprintf("%d", snap.VPNConns),
					"Tunnel RX":   usageSize(snap.VPNTotalDown),
					"Tunnel TX":   usageSize(snap.VPNTotalUp),
					"Uptime":      smp.since,
				},
			})
			edges = append(edges, topoEdge{
				From: "core", To: "vpn-active", Label: "1. " + activeKind, Active: true, Kind: "vpn",
				Bps: max(vpnBps, hostBps), DownBps: snap.VPNDownBps, UpBps: snap.VPNUpBps,
			})
			if !isVPNToTor {
				edges = append(edges, topoEdge{
					From: "vpn-active", To: "inet", Label: "VPN Exit", Active: true, Kind: "vpn",
					Bps: max(vpnBps, hostBps), DownBps: snap.VPNDownBps, UpBps: snap.VPNUpBps,
				})
			}
		}

		// Tor Network (3-Hop) Node
		if torRunning {
			torLayer := 3
			if isVPNToTor {
				torLayer = 3 + hopCount
			}
			torSub := fmt.Sprintf("Bootstrap %d%% · :%d", torSt.Bootstrap, torSt.Config.SocksPort)
			if torSt.ExitIP != "" {
				torSub = "Exit " + torSt.ExitIP
			}
			chainDesc := "Direct Tor"
			if isVPNToTor {
				chainDesc = fmt.Sprintf("Hop %d (Final Tor Exit)", hopCount+1)
			}
			nodes = append(nodes, topoNode{
				ID: "tor-engine", Layer: torLayer, Kind: "vpn", Label: "Tor Network (3-Hop)", Sub: torSub,
				Status: map[bool]string{true: "ok", false: "warn"}[torSt.Bootstrap >= 100],
				Online: torSt.Bootstrap >= 100, HasTraffic: max(vpnBps, hostBps) > 0, Bps: max(vpnBps, hostBps),
				Meta: map[string]string{
					"Chain":       chainDesc,
					"Bootstrap":   fmt.Sprintf("%d%% (%s)", torSt.Bootstrap, torSt.Summary),
					"SOCKS5":      fmt.Sprintf("127.0.0.1:%d", torSt.Config.SocksPort),
					"Exit IP":     torSt.ExitIP,
					"Auto-Rotate": fmt.Sprintf("%t (%ds)", torSt.Config.AutoRotate, torSt.Config.RotateIntervalSec),
					"Tor RX":      usageSize(torSt.ReadBytes),
					"Tor TX":      usageSize(torSt.WriteBytes),
				},
			})
			if isVPNToTor {
				edges = append(edges,
					topoEdge{From: lastVPNNodeID, To: "tor-engine", Label: fmt.Sprintf("%d. → Tor", hopCount+1), Active: true, Kind: "mesh", Bps: max(vpnBps, hostBps)},
					topoEdge{From: "tor-engine", To: "inet", Label: "Tor Exit", Active: torSt.Bootstrap >= 100, Kind: "mesh", Bps: max(vpnBps, hostBps)},
				)
			} else {
				edges = append(edges,
					topoEdge{From: "core", To: "tor-engine", Label: "Tor SOCKS5", Active: true, Kind: "mesh", Bps: hostBps},
					topoEdge{From: "tor-engine", To: "inet", Label: "3-Hop Onion", Active: torSt.Bootstrap >= 100, Kind: "mesh", Bps: hostBps},
				)
			}
		} else if !hasRealVPN {
			edges = append(edges, topoEdge{
				From: "core", To: "inet", Label: "Direct (" + snap.PrimaryIface + ")",
				Active: hostBps > 0, Kind: "vpn", Bps: hostBps, DownBps: snap.HostDownBps, UpBps: snap.HostUpBps,
			})
		}

		// Routing VIPs (Layer 3)
		for i, rv := range routeViews(false) {
			if i >= 6 {
				break
			}
			id := "route-" + rv.Profile
			st := "off"
			if rv.State == "UP" {
				st = "ok"
			} else if rv.State == "CHECK" {
				st = "warn"
			}
			nodes = append(nodes, topoNode{
				ID: id, Layer: 3, Kind: "route", Label: "VIP " + rv.IP, Sub: rv.Profile + " · " + rv.State, Status: st,
				Online: rv.State == "UP",
				Meta: map[string]string{
					"Listener": rv.IP + ":17890",
					"Profile":  rv.Profile,
					"State":    rv.State,
					"User":     rv.User,
					"App":      rv.App,
				},
			})
			edges = append(edges,
				topoEdge{From: "core", To: id, Label: "VIP", Active: rv.State == "UP", Kind: "route"},
				topoEdge{From: id, To: "inet", Label: "Exit", Active: rv.State == "UP", Kind: "route"},
			)
		}

		// Access Servers (Layer 1 -> Core) + Live Individual Clients (Layer 0 -> Access Server)
		now := time.Now()
		todayKey := now.Format("2006-01-02")
		onlineUsers, activeTrafficUsers := 0, 0
		var usersDownBps, usersUpBps float64

		if db != nil {
			if srvs, err := accessList(db); err == nil {
				for i, srv := range srvs {
					if i >= 6 {
						break
					}
					live := tcpLive(srv.ID)
					sid := fmt.Sprintf("access-%d", srv.ID)
					cls, _ := accessClients(db, srv.ID)
					actBook := readServerActivity(srv.ID)

					srvOnlineCnt := 0
					var srvDownBps, srvUpBps float64

					for _, cl := range cls {
						act := actBook.Clients[cl.ID]
						isOnline := live && strings.EqualFold(act.State, "ONLINE")

						// Compute real per-client live B/s from Total.Down / Total.Up deltas
						rKey := fmt.Sprintf("%d:%d", srv.ID, cl.ID)
						var cDownBps, cUpBps float64
						s.mu.Lock()
						if s.clientRates == nil {
							s.clientRates = map[string]clientRateSample{}
						}
						if prev, ok := s.clientRates[rKey]; ok {
							dt := now.Sub(prev.At).Seconds()
							if dt >= 0.4 && dt <= 60 {
								if act.Total.Down > prev.Down {
									cDownBps = float64(act.Total.Down-prev.Down) / dt
								}
								if act.Total.Up > prev.Up {
									cUpBps = float64(act.Total.Up-prev.Up) / dt
								}
							}
						}
						s.clientRates[rKey] = clientRateSample{Down: act.Total.Down, Up: act.Total.Up, At: now}
						s.mu.Unlock()

						cBps := cDownBps + cUpBps
						hasTraf := isOnline && cBps > 0
						if isOnline {
							srvOnlineCnt++
							onlineUsers++
							srvDownBps += cDownBps
							srvUpBps += cUpBps
							usersDownBps += cDownBps
							usersUpBps += cUpBps
						}
						if hasTraf {
							activeTrafficUsers++
						}

						exitLabel := cl.Exit
						if exitLabel == "" {
							exitLabel = "LAN only"
						} else if exitLabel == directExit {
							exitLabel = "Direct IPv4"
						} else if exitLabel == "tor-exit" {
							exitLabel = "🧅 VPN → Tor"
						} else if strings.HasPrefix(exitLabel, "chain-") && s.chains != nil {
							if ch := s.chains.FindByProfile(exitLabel); ch != nil {
								exitLabel = "🔗 " + ch.Name
								if ch.EndWithTor {
									exitLabel += " → Tor"
								}
							}
						}

						today := act.Days[todayKey]
						cNodeID := fmt.Sprintf("client-%d-%d", srv.ID, cl.ID)
						cStatus := "off"
						stateText := "OFFLINE"
						if isOnline {
							cStatus = "ok"
							if hasTraf {
								stateText = "ONLINE (Active Traffic)"
							} else {
								stateText = "ONLINE (Idle)"
							}
						}
						cSub := fmt.Sprintf("%s · %s", map[bool]string{true: "ONLINE", false: "OFFLINE"}[isOnline], cl.IP)
						if hasTraf {
							cSub = fmt.Sprintf("LIVE %s/s · %s", usageSize(int64(cBps)), cl.IP)
						}

						nodes = append(nodes, topoNode{
							ID: cNodeID, Layer: 0, Kind: "client",
							Label:      "👤 " + cl.Name,
							Sub:        cSub,
							Status:     cStatus,
							Online:     isOnline,
							HasTraffic: hasTraf,
							Bps:        cBps,
							ServerID:   sid,
							ExitTarget: cl.Exit,
							Meta: map[string]string{
								"User":            cl.Name,
								"Status":          stateText,
								"Access Server":   srv.Name + " (" + srv.Protocol + ")",
								"Tunnel IP":       cl.IP,
								"Client Real IP":  act.Endpoint,
								"Assigned Exit":   exitLabel,
								"Live Speed":      fmt.Sprintf("↓ %s/s · ↑ %s/s", usageSize(int64(cDownBps)), usageSize(int64(cUpBps))),
								"Today Traffic":   fmt.Sprintf("↓ %s · ↑ %s", usageSize(today.Down), usageSize(today.Up)),
								"Total Traffic":   fmt.Sprintf("↓ %s · ↑ %s", usageSize(act.Total.Down), usageSize(act.Total.Up)),
								"Connected Since": fmtHumanTime(act.Since),
								"Last Seen":       fmtHumanTime(act.Last),
								"Owner":           cl.Owner,
								"LAN Policy":      cl.Policy,
								"Limits":          cl.Limits,
							},
						})
						edges = append(edges, topoEdge{
							From: cNodeID, To: sid,
							Label:   map[bool]string{true: "Online", false: "Offline"}[isOnline],
							Active:  isOnline,
							Kind:    "client",
							Bps:     cBps,
							DownBps: cDownBps,
							UpBps:   cUpBps,
						})
						users = append(users, topoUserDTO{
							ID:         cNodeID,
							Name:       cl.Name,
							ServerID:   srv.ID,
							ServerNode: sid,
							ServerName: srv.Name,
							Protocol:   srv.Protocol,
							IP:         cl.IP,
							Online:     isOnline,
							HasTraffic: hasTraf,
							DownBps:    cDownBps,
							UpBps:      cUpBps,
							TotalDown:  act.Total.Down,
							TotalUp:    act.Total.Up,
							TodayDown:  today.Down,
							TodayUp:    today.Up,
							Endpoint:   act.Endpoint,
							Exit:       cl.Exit,
							ExitLabel:  exitLabel,
							Since:      fmtHumanTime(act.Since),
							LastSeen:   fmtHumanTime(act.Last),
						})
					}

					st := "off"
					if live {
						st = "ok"
					}
					srvBps := srvDownBps + srvUpBps
					nodes = append(nodes, topoNode{
						ID: sid, Layer: 1, Kind: "access", Label: srv.Name,
						Sub:        fmt.Sprintf("%s :%d · %d/%d online", srv.Protocol, srv.Port, srvOnlineCnt, len(cls)),
						Status:     st,
						Online:     live,
						HasTraffic: srvBps > 0,
						Bps:        srvBps,
						Meta: map[string]string{
							"Protocol":     srv.Protocol,
							"Subnet":       srv.Subnet,
							"Port":         fmt.Sprintf("%d", srv.Port),
							"Online Users": fmt.Sprintf("%d / %d", srvOnlineCnt, len(cls)),
							"Live Speed":   fmt.Sprintf("↓ %s/s · ↑ %s/s", usageSize(int64(srvDownBps)), usageSize(int64(srvUpBps))),
							"Listener":     map[bool]string{true: "Listening", false: "Stopped"}[live],
						},
					})
					edges = append(edges, topoEdge{
						From: sid, To: "core", Label: srv.Protocol, Active: live, Kind: "access",
						Bps: srvBps, DownBps: srvDownBps, UpBps: srvUpBps,
					})
				}
			}
		}

		// Mesh Networks (Layer 1 -> Core)
		if ms, err := mesh.Open(filepath.Dir(s.dir)); err == nil {
			if nets, err := ms.List(); err == nil {
				counts, _ := ms.Counts()
				for i, n := range nets {
					if i >= 5 {
						break
					}
					c := counts[n.ID]
					mid := "mesh-" + n.ID
					nodes = append(nodes, topoNode{
						ID: mid, Layer: 1, Kind: "mesh", Label: n.Name, Sub: fmt.Sprintf("%s · %d dev", n.CIDR, c[1]), Status: map[bool]string{true: "ok", false: "off"}[c[2] > 0],
						Online: c[2] > 0,
						Meta: map[string]string{
							"CIDR":    n.CIDR,
							"Members": fmt.Sprintf("%d", c[0]),
							"Devices": fmt.Sprintf("%d", c[1]),
							"Keys":    fmt.Sprintf("%d", c[2]),
						},
					})
					edges = append(edges, topoEdge{From: mid, To: "core", Label: "WireGuard Mesh", Active: c[2] > 0, Kind: "mesh"})
				}
			}
			ms.Close()
		}

		// Hosted Internal Websites (Layer 3)
		if s.sites != nil {
			for i, st := range s.sites.List() {
				if i >= 5 {
					break
				}
				sid := "site-" + st.ID
				status := "off"
				if st.Running {
					status = "ok"
				}
				edgeProto := "HTTP"
				if st.UseTLS {
					edgeProto = "HTTPS"
				}
				if st.Mode == "proxy" {
					edgeProto += " Proxy"
				}
				nodes = append(nodes, topoNode{
					ID: sid, Layer: 3, Kind: "site", Label: "Site: " + st.Name, Sub: fmt.Sprintf("%s:%d · %d reqs", st.BindIP, st.Port, st.TotalReqs), Status: status,
					Online: st.Running, HasTraffic: st.Bps > 0, Bps: st.Bps,
					Meta: map[string]string{
						"URL":         st.URL,
						"Mode":        st.Mode,
						"HTTPS":       fmt.Sprintf("%t", st.UseTLS),
						"Auth":        map[bool]string{true: "Basic Auth", false: "Open"}[st.Protected],
						"VIP":         st.VIP,
						"Traffic":     usageSize(st.TotalBytes),
						"Requests":    fmt.Sprintf("%d", st.TotalReqs),
						"Connections": fmt.Sprintf("%d", st.ActiveConns),
					},
				})
				edges = append(edges, topoEdge{
					From: "core", To: sid, Label: edgeProto, Active: st.Running, Kind: "route",
					Bps: st.Bps, DownBps: st.Bps,
				})
			}
		}

		liveDown, liveUp := snap.HostDownBps, snap.HostUpBps
		if snap.VPNLive {
			liveDown, liveUp = snap.VPNDownBps, snap.VPNUpBps
		}

		writeJSONResp(w, http.StatusOK, map[string]any{
			"nodes":                nodes,
			"edges":                edges,
			"users":                users,
			"online_users":         onlineUsers,
			"total_users":          len(users),
			"active_traffic_users": activeTrafficUsers,
			"users_down_bps":       usersDownBps,
			"users_up_bps":         usersUpBps,
			"telemetry_source":     snap.Source,
			"primary_iface":        snap.PrimaryIface,
			"vpn_conns":            snap.VPNConns,
			"live_down_bps":        liveDown,
			"live_up_bps":          liveUp,
			"host_down_bps":        snap.HostDownBps,
			"host_up_bps":          snap.HostUpBps,
		})
	}))
}
