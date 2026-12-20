![LINKA network manager](docs/linka.svg)

# LINKA 1.28.3

[فارسی](README.md) · [CLI](#cli) · [Mesh](MESH.md) · [Traffic Insights](INSIGHTS.md) · [Access Server](#access-server)

Terminal dashboard and CLI for sing-box and WireGuard Mesh on Ubuntu.

- [Mesh setup and usage reports](MESH.md)
- [Traffic Insights](INSIGHTS.md)

Build with Go 1.24+, GCC and CGO enabled. Run `go test ./...` and `go build -o linka .`. The systemd, polkit and routing files in `tun/` and `insights/` are examples. Adapt the username, UID, GID and interface to the target machine. Run network lab scripts only on a disposable Ubuntu test machine.

## CLI

Run `linka` to open the interactive dashboard. Press ? for contextual actions or Ctrl+P to find a command. Non-interactive output summarizes the engine, service and profiles. Active means the service is running. It does not verify upstream connectivity.

Requires Go 1.24+, sing-box on PATH, and a working systemd user session.

```sh
go build -o linka .
install -Dm755 linka "$HOME/.local/bin/linka"
linka import my-server /path/to/sing-box.json
linka list
linka connect my-server
linka status
linka logs
linka disconnect
```

Profiles are stored in ~/.config/linka/profiles with mode 0600. Existing names are not overwritten. Imports are checked using sing-box. Use trusted local sing-box JSON or the links below. Xray JSON is unsupported.

The service runs as the current user, without sudo, and is not enabled at boot. Its lifetime follows the systemd user manager. The default local mode does not change the system proxy. Routing and TUN require separate activation. Starting the process does not prove upstream connectivity. Use your config's local proxy address explicitly in applications.

example-direct.json is a smoke-test configuration: local HTTP/SOCKS proxy on 127.0.0.1:17890 with DIRECT outbound. It does not connect to a VPN server.

```sh
linka import smoke example-direct.json
linka connect smoke
curl --proxy http://127.0.0.1:17890 https://example.com
linka disconnect
```

## Import links

Press A, enter a short profile name, then paste a link in Source and press Enter. The field is masked. Pick a server and press Enter to switch. Generated profiles listen on 127.0.0.1:17890 (HTTP/SOCKS). The CLI accepts linka import NAME SOURCE and linka import NAME - for stdin.

VLESS, classic Base64 JSON VMess, Trojan and Shadowsocks without plugins are supported for common TCP, WS and gRPC configurations. HTTP(S) subscriptions must contain a plain or Base64 list of links (up to 500 entries, 4 MiB). Subscription entries use stable numbered names. See [Subscriptions](#subscriptions-and-preferences).

## Terminal flags
Automatic detection uses terminal version and primary device attributes. WezTerm uses native emoji. Terminals advertising SIXEL use embedded Flagpack images (16x12 pixels). Recognized MobaXterm without SIXEL uses names only. Unknown terminals default to emoji. Check Settings for the selected mode. Override on launch with LINKA_FLAGS=emoji linka, LINKA_FLAGS=text linka or LINKA_FLAGS=sixel linka (only with SIXEL enabled). Images use flagpack-core 2.1.0, MIT, copyright 2021 Yummygum. License included in flags.zip.

## Smart connection
S / linka smart starts a user systemd monitor. S again / linka manual stops monitoring but leaves the proxy running. D / linka disconnect stops both. Manual selection exits smart mode.
H / linka test NAME checks an imported proxy in isolation. linka test checks all eligible profiles, four at a time. HTTPS checks require a 204 from https://www.gstatic.com/generate_204. Direct and arbitrary custom profiles are excluded. Results depend on that endpoint. linka history NAME lists up to 20 checks (0 ms means failure). Scores use 60% success rate and 40% response time. Smart mode tests all supported profiles and selects the highest scoring successful one. It checks the active proxy every 30 seconds, retries after two misses and tests alternatives after three. Monitoring follows the user systemd session.
Dashboard traffic covers the managed proxy. Groups are inferred from numbered names. Provider quota and expiry are not collected.

## Subscriptions and preferences
Press P for Subscriptions. Up/down choose a group. E links an existing numbered group to a URL or replaces its source. A adds a new source. Enter opens the matching category under VPN. U refreshes, N changes the display name, X requires typing the key to remove the source. Removed profiles are hidden and retained on disk. Existing sessions are not restarted. For trusted feeds only, URLs are stored in ~/.config/linka/subscriptions.json (0600, plaintext). A source change cannot restore URLs discarded by earlier versions. Quota and expiry depend on Subscription-Userinfo.
I sets hours (0 disables). A user systemd timer checks due groups every five minutes during the user systemd session. CLI: linka sub list, linka sub update [KEY], linka sub interval KEY HOURS, linka sub rename KEY NAME, linka sub delete KEY. Settings and stars are local in appearance.json. F stars the selected server, * filters favorites. Settings: Enter cycles themes, G logo, B motion, M mouse navigation and scrolling. Tab switches pages.

## Statistics
linka stats shows per-profile totals and daily data. Statistics uses the authenticated loopback Clash API of the managed sing-box process. No destination list is saved. The meter runs alongside the user service, even with the panel closed. Keep meter-api.json private. Totals start at activation and include requests through the proxy. The 7-day window includes today. Month starts on the first day of the Ubuntu system calendar month. CPU and memory refer to the sing-box service. Stops count service ends including switches. Failed exits refer to systemd failures, not all network interruptions. TCP latency uses successful samples of supported profiles at roughly 60-second intervals. Abrupt termination may lose the last sample.

## System TUN
V toggles system TUN. CLI: linka tun on, linka tun off, linka tun status. Off keeps the local proxy running. Disconnect stops both. TUN is not enabled at boot. It routes ordinary public traffic through the mixed proxy on 127.0.0.1:17890. Private LAN, Docker subnets and local DNS remain outside. If the listener disappears for four consecutive 3-second checks the guard stops the tunnel. This is not a kill switch. Health probes and upstream connections bind to eth0 on this host. The system service runs a separate sing-box with CAP_NET_ADMIN under DynamicUser. The installed polkit rule allows linkauser to start and stop only this unit. Files under tun/ are host-specific deployment references. The main CLI loads /etc/linka/uplink.json when present. The sample TUN deployment depends on that file.

## Network identity
Dashboard checks the default system route and, when active, the local HTTP proxy on 127.0.0.1:17890. I toggles details, Z reveals or masks addresses, U refreshes on the dashboard. Automatic refresh every 60 seconds while the dashboard is open. IPinfo receives the HTTPS requests; ipify is the IP-only fallback. Location is approximate and reflects the exit address. Addresses are masked by default and kept in memory.

## Webshare and HTTP / SOCKS5 proxies

In Import press A, choose a group name and paste the HTTPS download URL into Source. Plain `host:port:username:password` rows default to HTTP CONNECT. Prefix the URL with `socks5+` for SOCKS5, including on refresh. Each feed supports up to 500 rows and 4 MiB.

For a single proxy paste one row, `http://user:pass@host:port` or `socks5://user:pass@host:port`. Percent-encode special characters in URI credentials. Select the server and press Enter in VPN → Proxies. Keep local profiles and subscription files private as they contain credentials.

### Proxy location and latency

VPN → Proxies stores the first TCP ping and country per endpoint in `~/.config/linka/proxy-info.json`. Press T in Proxies to refresh. Country labels use the server IP and an offline [DB-IP Country Lite](https://db-ip.com/db/download/ip-to-country-lite) CSV. Install the uncompressed start-IP,end-IP,country-code file at `~/.config/linka/dbip-country.csv` and press T after updating it. Hostnames and addresses outside the dataset retain their original titles.

## Routing on Ubuntu

Run the panel as a regular user with a systemd user session, cgroup v2, iproute2, nftables and sing-box. Use Routing → B for offline bulk assignment or A to select a profile. Press Enter to focus the list. Edit with E, bind a Linux account with U, an executable with P, or a registered Mesh peer with G. A single dash clears a rule. S starts/stops the selected route with sudo authorization. H checks the exit address. L runs a fresh app instance in the route scope. X removes an inactive mapping only.

Each active /32 has a local mixed HTTP/SOCKS endpoint on port 17890. App scopes take precedence over UID rules. Automatic policies only affect new public IPv4 TCP flows except ports 22 and 53. Private/local, UDP (including QUIC) and IPv6 traffic can use the normal path. There is no kill switch. Mesh peers use an explicit proxy on the host Mesh IP and displayed port, subject to the existing Mesh ACL. Global TUN and Routing are mutually exclusive. Rules persist in SQLite. User services restart on failure, while reboot requires manual activation. Stop routes with S before ending the Linux session.

## Access Server

Use A to create a draft. Choose OpenVPN TCP, OpenVPN UDP or WireGuard with the arrow keys, then review the subnet and port. Enter opens the selected plan's client reservations. A reserves an address, X releases it after name confirmation, E edits a plan and R reloads. Release reservations before deleting or resizing a network. Run `linka access list` to inspect saved plans. The SQLite records do not start listeners, create credentials or authorize clients.

OpenVPN TCP, UDP and WireGuard are available. WireGuard uses wireguard-tools and qrencode. O exports a private linka.conf and linka.png. G displays the private QR for 45 seconds. R checks handshakes within three minutes. D resets the peer. Reconnect the client if needed. Export again after changing LAN targets. Stop the server before switching transports and export fresh client profiles. Match firewall and NAT rules to the selected transport. Without client policies, press S and enter one directly attached private LAN host. This starts a listener on all IPv4 interfaces and permits all ports on the chosen destination subject to existing firewall rules. Requires sudo, the selected protocol tools, iproute2, nftables and IPv4 forwarding. Open clients with Enter and use O with the reachable server IPv4. Keep the .ovpn file in ~/.config/linka/exports private. R refreshes, D disconnects and B permanently blocks the selected client. S stops the server. Closing the UI leaves it running. Start manually after reboot. PKI and block state persist in /var/lib/linka-access separately from SQLite.

Stop the server and press P on a reservation to set up to 16 comma-separated grants, e.g. 192.168.66.2:tcp:8080,192.168.66.3:udp:9001. IP:ping allows echo and IP:* allows all traffic. A single dash denies LAN access. With any policy present, unassigned clients have no LAN access. Ctrl+U then Enter clears a policy. Clearing the last one restores shared-host mode. Gateway ping remains available. Re-export WireGuard after destination changes.

With the listener stopped, select a client and press L. Use total MiB, KiB/s per direction, UTC expiry (e.g. 1024,256,2027-12-31T23:59Z). 0,0,- is unrestricted. R reads usage. The counters cover permitted LAN IP traffic. Rate policing drops excess packets and allows short bursts. Increase the cumulative quota to renew. A background worker checks every two seconds. Limits reside in SQLite and usage snapshots in /var/lib/linka-access per server. Abrupt shutdown may lose usage since the last snapshot.

### Client dashboard

In Access Server, open a server and press Enter on a client. Use Up/Down to select a client, Z to show the observed endpoint, T for daily or monthly totals in UTC, Left/Right to browse and Home to return to today. The meter records the latest login or WireGuard handshake and endpoint IP. It retains the current month and 11 previous months of daily traffic from 1.23 onward. Prior traffic stays in cumulative usage. A private report is available to the owner under /var/lib/linka-reports/. Stop the listener before using U to add MiB and days (1024,30). Zero leaves a field unchanged. Use L for unlimited fields. Restart the listener with S.

### Per-client IPv4 exits

Stop the listener, open Clients and press E. Choose LAN only, Direct, a supported imported profile or an Auto country choice. Auto selects by saved health at startup, using cached country metadata or the profile flag. This is not verification of the actual egress country. Grant LAN destinations explicitly with P whenever Internet exits are enabled. Restart the listener and re-export WireGuard clients. Reconnect OpenVPN clients. Quotas include forwarded Internet traffic. IPv6 and more specific routes may remain local. Clients receive 1.1.1.1 as DNS. Public DNS on port 53 through a profile uses Cloudflare DoH through that profile. Profile exits require a trusted root-owned /usr/local/lib/linka/sing-box with gVisor, setpriv and TUN. Tested on sing-box 1.14.9.

### Access Server groups

Open Clients with Enter, then F. Stop the listener before edits. A creates a group, E renames it and X deletes an empty group after name confirmation. P sets LAN grants (default deny). L sets shared total MiB, aggregate KiB/s per direction and UTC expiry, e.g. `1024,256,2027-12-31T23:59Z`. Use Ctrl+U to replace values. Use `0,0,-` for unlimited service.

Enter opens membership. Mark clients with Space, then Enter to move or X to remove and Enter to confirm. R reloads and clears marks. Esc goes back. Group LAN replaces personal permissions until removal. With any policy, clients without grants lose shared LAN access. Individual exits and limits remain in effect. Past usage stays with the original group. Increase the total to renew. GROUP-QUOTA and GROUP-EXPIRED disconnect the whole group.

### Security and maintenance

Access Server → Clients → K opens Security Center. Each device uses its own reservation and profile. Set the same owner with U, then L for the device/session cap (4,2). T and G set device and group UTC hours (12345 08:00-17:00, Monday=1). Both must allow access. X toggles a device. Stop the server before editing. D disconnects or resets a peer. V shows events. Export with linka security --csv or --json. Sessions are sampled every two seconds. WireGuard counts recent handshakes (180s). Shared copies of a profile do not identify physical devices.

Run ./linka maintenance install for the user binary. Requires Python 3 and python3-cryptography. Run linka maintenance enable with backup, recover or update separately for user timers (02:30, hourly, 04:30 local). Use disable to stop each timer. Run linka maintenance status to inspect. Backup keeps seven encrypted user configuration snapshots with a local key at ~/.local/state/linka-maint. System keys and services are excluded. Close LINKA and stop Access Server before restore. Use linka maintenance list and linka maintenance restore NAME --confirm. Automatic recovery only replaces corrupt databases. Review permissions after recovery.

Use linka maintenance stage VERSION FILE SHA256 for a trusted local tar.gz containing linka, or linka maintenance update to install a staged package or a newer public GitHub release with a matching asset digest. Use linka maintenance rollback --confirm to revert the binary.

### Clickable terminal workspace

Mouse controls start enabled on terminals that forward mouse events. Menu opens navigation and Quit. Actions lists operations for the current selection. Manage opens snapshots, scheduler settings, updates, rollback and security exports. Click a row to select, scroll to browse, and use Confirm or Cancel in forms. In Access Server, choose Clients, then Security or Groups. Click individual members to mark them. Restoring a snapshot closes the panel before replacing settings. Start LINKA again after recovery. Keyboard shortcuts remain available.

### Private Services

Use Up/Down or Tab/Shift+Tab to reach Private Services. Press Enter, choose a server with the arrows and press Enter again. Esc goes back.

Choose Private Services in the sidebar or Menu → Private Services → server, or select Services in Access Server (W). Stop the server before editing. New service takes a name and a directly attached private IPv4 HTTP target such as 192.168.1.20:8080. LINKA reserves a free VIP and starts with no grants and the service disabled. Select Access, mark clients or groups and choose Save access. Either grant permits access. Enable, go back and start the server. Remove conflicting direct LAN grants for the same target first. Reconnect OpenVPN clients or re-export and replace WireGuard profiles after changes. Open the exact Private URL from the authorized device. Edit retains the VIP. Disable retains the record. Delete requires the exact name.

The listener serves HTTP on port 80 on the VPN interface only. Backend HTTP is unencrypted. Independent LAN access to the origin is outside LINKA's control. READY and ENABLED describe configuration, not backend health. Hostnames, HTTPS and local static hosting are outside this phase.
