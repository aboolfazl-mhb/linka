# Linka 1.10.0

<div dir="rtl">

**لینکا** یک پنل ترمینالی برای اوبونتو است. با آن می‌توانید کانفیگ‌ها و اشتراک‌های sing-box را مدیریت کنید، کیفیت اتصال سرورها را بسنجید و با WireGuard بین دستگاه‌ها شبکهٔ خصوصی بسازید.

برای شروع، دستور `linka` را اجرا کنید. در هر صفحه با `?` فهرست عملیات همان صفحه را می‌بینید.

**[راهنمای فارسی نصب و استفاده](README.fa.md)** · [شبکهٔ خصوصی و گزارش مصرف](README.fa.md#mesh) · [رفع مشکلات رایج](README.fa.md#help)

</div>

## English

Terminal dashboard and CLI for sing-box and WireGuard Mesh on Ubuntu.

- [Mesh setup and usage reports](MESH.md)
- [Traffic Insights](INSIGHTS.md)

Build with Go 1.24+, GCC and CGO enabled. Run `go test ./...` and `go build -o linka .`. The systemd, polkit and routing files in `tun/` and `insights/` are examples. Adapt the username, UID, GID and interface to the target machine. Run network lab scripts only on a disposable Ubuntu test machine.

## CLI

Run `linka` for the version, engine, service state, running profile, saved profiles and commands. Active means the service is running. It does not verify upstream connectivity.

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

The service runs as the current user, without sudo, and is not enabled at boot. Its lifetime follows the systemd user manager. This version does not configure system proxy settings, TUN, routes or DNS. Starting the process does not prove upstream connectivity. Use your config's local proxy address explicitly in applications.

example-direct.json is a smoke-test configuration: local HTTP/SOCKS proxy on 127.0.0.1:17890 with DIRECT outbound. It does not connect to a VPN server.

```sh
linka import smoke example-direct.json
linka connect smoke
curl --proxy http://127.0.0.1:17890 https://example.com
linka disconnect
```

## Import links in 0.3.0

Press A, enter a short profile name, then paste a link in Source and press Enter. The field is masked. Pick a server and press Enter to switch. Generated profiles listen on 127.0.0.1:17890 (HTTP/SOCKS). The CLI accepts linka import NAME SOURCE and linka import NAME - for stdin.

VLESS, classic Base64 JSON VMess, Trojan and Shadowsocks without plugins are supported for common TCP, WS and gRPC configurations. HTTP(S) subscriptions must contain a plain or Base64 list of links (up to 500 entries, 4 MiB). Subscription entries use stable numbered names. See 0.6.0 below.

## Flags (0.4.0)
Automatic detection uses terminal version and primary device attributes. WezTerm uses native emoji. Terminals advertising SIXEL use embedded Flagpack images (16x12 pixels). Recognized MobaXterm without SIXEL uses names only. Unknown terminals default to emoji. Check Settings for the selected mode. Override on launch with LINKA_FLAGS=emoji linka, LINKA_FLAGS=text linka or LINKA_FLAGS=sixel linka (only with SIXEL enabled). Images use flagpack-core 2.1.0, MIT, copyright 2021 Yummygum. License included in flags.zip.

## 0.5.0
S / linka smart starts a user systemd monitor. S again / linka manual stops monitoring but leaves the proxy running. D / linka disconnect stops both. Manual selection exits smart mode.
H / linka test NAME checks an imported proxy in isolation. linka test checks all eligible profiles, four at a time. HTTPS checks require a 204 from https://www.gstatic.com/generate_204. Direct and arbitrary custom profiles are excluded. Results depend on that endpoint. linka history NAME lists up to 20 checks (0 ms means failure). Scores use 60% success rate and 40% response time. Smart mode tests all supported profiles and selects the highest scoring successful one. It checks the active proxy every 30 seconds, retries after two misses and tests alternatives after three. Monitoring follows the user systemd session.
From 0.7.0 dashboard traffic covers the managed proxy. Groups are inferred from numbered names. Provider quota and expiry are not collected.

## 0.6.0
Press P for Subscriptions. Up/down choose a group. E links an existing numbered group to a URL or replaces its source. A adds a new source. Enter opens the matching category under VPN. U refreshes, N changes the display name, X requires typing the key to remove the source. Removed profiles are hidden and retained on disk. Existing sessions are not restarted. For trusted feeds only, URLs are stored in ~/.config/linka/subscriptions.json (0600, plaintext). A source change cannot restore URLs discarded by earlier versions. Quota and expiry depend on Subscription-Userinfo.
I sets hours (0 disables). A user systemd timer checks due groups every five minutes during the user systemd session. CLI: linka sub list, linka sub update [KEY], linka sub interval KEY HOURS, linka sub rename KEY NAME, linka sub delete KEY. Settings and stars are local in appearance.json. F stars the selected server, * filters favorites. Settings: Enter cycles themes, G logo, B motion, M mouse navigation and scrolling. Tab switches pages.

## 0.7.0
linka stats shows per-profile totals and daily data. Statistics uses the authenticated loopback Clash API of the managed sing-box process. No destination list is saved. The meter runs alongside the user service, even with the panel closed. Keep meter-api.json private. Totals start at activation and include requests through the proxy. The 7-day window includes today. Month starts on the first day of the Ubuntu system calendar month. CPU and memory refer to the sing-box service. Stops count service ends including switches. Failed exits refer to systemd failures, not all network interruptions. TCP latency uses successful samples of supported profiles at roughly 60-second intervals. Abrupt termination may lose the last sample.

## 0.8.0 · Ubuntu host
V toggles system TUN. CLI: linka tun on, linka tun off, linka tun status. Off keeps the local proxy running. Disconnect stops both. TUN is not enabled at boot. It routes ordinary public traffic through the mixed proxy on 127.0.0.1:17890. Private LAN, Docker subnets and local DNS remain outside. If the listener disappears for four consecutive 3-second checks the guard stops the tunnel. This is not a kill switch. Health probes and upstream connections bind to eth0 on this host. The system service runs a separate sing-box with CAP_NET_ADMIN under DynamicUser. The installed polkit rule allows linkauser to start and stop only this unit. Files under tun/ are host-specific deployment references. The main CLI now requires /etc/linka/uplink.json on this deployment.

## 0.9.0
Dashboard checks the default system route and, when active, the local HTTP proxy on 127.0.0.1:17890. I toggles details, Z reveals or masks addresses, U refreshes on the dashboard. Automatic refresh every 60 seconds while the dashboard is open. IPinfo receives the HTTPS requests; ipify is the IP-only fallback. Location is approximate and reflects the exit address. Addresses are masked by default and kept in memory.

## Webshare and HTTP / SOCKS5 proxies

In Import press A, choose a group name and paste the HTTPS download URL into Source. Plain `host:port:username:password` rows default to HTTP CONNECT. Prefix the URL with `socks5+` for SOCKS5, including on refresh. Each feed supports up to 500 rows and 4 MiB.

For a single proxy paste one row, `http://user:pass@host:port` or `socks5://user:pass@host:port`. Percent-encode special characters in URI credentials. Select the server and press Enter in VPN → Proxies. Keep local profiles and subscription files private as they contain credentials.

### Proxy location and latency

VPN → Proxies stores the first TCP ping and country per endpoint in `~/.config/linka/proxy-info.json`. Press T in Proxies to refresh. Country labels use the server IP and an offline [DB-IP Country Lite](https://db-ip.com/db/download/ip-to-country-lite) CSV. Install the uncompressed start-IP,end-IP,country-code file at `~/.config/linka/dbip-country.csv` and press T after updating it. Hostnames and addresses outside the dataset retain their original titles.

## Routing (Ubuntu, v1.16)

Run the panel as a regular user with a systemd user session, cgroup v2, iproute2, nftables and sing-box. Use Routing → B for offline bulk assignment or A to select a profile. Press Enter to focus the list. Edit with E, bind a Linux account with U, an executable with P, or a registered Mesh peer with G. A single dash clears a rule. S starts/stops the selected route with sudo authorization. H checks the exit address. L runs a fresh app instance in the route scope. X removes an inactive mapping only.

Each active /32 has a local mixed HTTP/SOCKS endpoint on port 17890. App scopes take precedence over UID rules. Automatic policies only affect new public IPv4 TCP flows except ports 22 and 53. Private/local, UDP (including QUIC) and IPv6 traffic can use the normal path. There is no kill switch. Mesh peers use an explicit proxy on the host Mesh IP and displayed port, subject to the existing Mesh ACL. Global TUN and Routing are mutually exclusive. Rules persist in SQLite. User services restart on failure, while reboot requires manual activation. Stop routes with S before ending the Linux session.

## Access Server (1.22)

Use A to create a draft. Choose OpenVPN TCP, OpenVPN UDP or WireGuard with the arrow keys, then review the subnet and port. Enter opens the selected plan's client reservations. A reserves an address, X releases it after name confirmation, E edits a plan and R reloads. Release reservations before deleting or resizing a network. Run `linka access list` to inspect saved plans. The SQLite records do not start listeners, create credentials or authorize clients.

OpenVPN TCP, UDP and WireGuard are available. WireGuard uses wireguard-tools and qrencode. O exports a private linka.conf and linka.png. G displays the private QR for 45 seconds. R checks handshakes within three minutes. D resets the peer. Reconnect the client if needed. Export again after changing LAN targets. Stop the server before switching transports and export fresh client profiles. Match firewall and NAT rules to the selected transport. Without client policies, press S and enter one directly attached private LAN host. This starts a listener on all IPv4 interfaces and permits all ports on the chosen destination subject to existing firewall rules. Requires sudo, the selected protocol tools, iproute2, nftables and IPv4 forwarding. Open clients with Enter and use O with the reachable server IPv4. Keep the .ovpn file in ~/.config/linka/exports private. R refreshes, D disconnects and B permanently blocks the selected client. S stops the server. Closing the UI leaves it running. Start manually after reboot. PKI and block state persist in /var/lib/linka-access separately from SQLite.

Stop the server and press P on a reservation to set up to 16 comma-separated grants, e.g. 192.168.66.2:tcp:8080,192.168.66.3:udp:9001. IP:ping allows echo and IP:* allows all traffic. A single dash denies LAN access. With any policy present, unassigned clients have no LAN access. Ctrl+U then Enter clears a policy. Clearing the last one restores shared-host mode. Gateway ping remains available. Re-export WireGuard after destination changes.

With the listener stopped, select a client and press L. Use total MiB, KiB/s per direction, UTC expiry (e.g. 1024,256,2027-12-31T23:59Z). 0,0,- is unrestricted. R reads usage. The counters cover permitted LAN IP traffic. Rate policing drops excess packets and allows short bursts. Increase the cumulative quota to renew. A background worker checks every two seconds. Limits reside in SQLite and usage snapshots in /var/lib/linka-access per server. Abrupt shutdown may lose usage since the last snapshot.
