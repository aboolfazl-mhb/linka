# Linka Mesh 1.8
Use two Linux machines with wireguard-tools , nftables and iproute2. Choose a private range unused on both. Create the same network and device list in the same order on both, checking the assigned addresses match. IDs are local to each installation. Do not copy the database or private keys.

1. On A run `linka mesh tunnel key DEV_A`. On B run `linka mesh tunnel key DEV_B`. Exchange only the printed public keys and confirm them with the other operator.
2. On A enter `linka mesh tunnel peer DEV_B PUBLIC_B -`. On B enter `linka mesh tunnel peer DEV_A PUBLIC_A 192.0.2.1:51828`. Substitute A's reachable IPv4 address and local device IDs. A must accept UDP 51828. A dash means learn the remote address from authenticated traffic.
3. Start A with `linka mesh tunnel run DEV_A 51828` and B with `linka mesh tunnel run DEV_B 51828`. Keep both terminals open. The interface helper requests sudo. Only the chosen subnet is routed. Check `linka mesh tunnel status DEV_A` on A and ping B's reserved IP.
4. Toggle a remote peer or its member with S in Mesh. The local process checks SQLite every second. Turning off the local identity or its member stops the tunnel. Re-enable and rerun to restart. Ctrl+C tears down the interface. Use `linka mesh tunnel forget DEV_B` on A to remove its peer registration.

Direct peers by default. See optional relay below. A temporary nftables table filters inbound traffic on the Mesh interface and blocks forwarding through it. Protect ~/.config/linka/mesh.db and its backups as private key material.

## Panel
M → network → Enter → member → Enter → device → T. G generates a local identity, P registers a remote public key, F forgets a peer, Enter asks for the port and D stops a tunnel launched by this panel. Quit stops the panel session. UP describes the interface only. RX and TX are kernel byte counters.
On the members list, L edits access to this host for all devices of the highlighted member. Existing and manually created members default to all. Set a policy before sharing an invitation. Use none, all or a comma-separated list such as icmp,tcp:443,udp:53. Replies to locally initiated traffic remain permitted.

## Pairing
Create separate host and guest members and devices on the host. Generate the local key and start the host tunnel. Leave the guest device unpaired. Set its member policy using L or the command below. Substitute actual IDs and host LAN address. Open a second terminal.

    linka mesh access MEM_GUEST icmp,tcp:443
    linka mesh invite DEV_HOST DEV_GUEST 192.0.2.1:51828

Use the host tunnel UDP port. The same TCP port must be reachable for enrollment. Send the one-time link privately to the intended guest. It expires after five minutes. Run the following on a second Linka 1.5 Ubuntu system on a reachable network without a conflicting subnet or network name.

    linka mesh join

Paste the invitation at the prompt. The guest creates a local key, imports this pair and starts its foreground tunnel. Access from the host to services on the guest defaults to none. Both endpoints retain their keys. Reconnect with tunnel run or the panel. Local edits and new peers are not synchronized automatically. If enrollment is interrupted after the host saved the key, check both devices before forgetting the peer and reissuing. Never share mesh.db.

## Panel invitations and peer activity
Start a host tunnel in the panel. Pick a separate unpaired guest device in the same network, open T, press I and enter the host's reachable IPv4 address. The terminal shows the invitation for up to five minutes. Share it privately. On a guest without a conflicting network, open Mesh, press Shift+J and paste it. Enter enrolls and starts the tunnel. This direct enrollment needs TCP and UDP reachability on the host port. Use T on the remote peer to inspect last handshake age. The host summary counts handshakes within three minutes for the current panel session. An idle tunnel may have an older handshake.

## Optional two-party relay
Use a third reachable Linux machine running Linka. The two endpoints must already have matching network addresses and exchanged WireGuard public keys. For offline provisioning use the manual instructions above with a dash for both remote endpoints. Stop any direct tunnel before switching. The relay binds one TCP address and generates two separate private tickets.

    linka mesh relay BIND_IPV4:44220

Send one ticket privately to each endpoint. Each endpoint starts this command with its own local IDs and pastes its ticket on stdin.

    linka mesh via LOCAL_DEVICE REMOTE_DEVICE 51828

Tickets are bound to that session, with five minutes to connect. Each endpoint initiates outbound TLS. Only the chosen peer uses the bridge. The relay forwards WireGuard ciphertext. First traffic initiates a handshake. Disconnecting either endpoint ends the session. Restart with fresh tickets. There is no automatic failover, UDP hole punching or built-in public relay. Use a host whose bound address is reachable by both endpoints. Direct invites do not travel over this bridge.

## Health and Relay controls
Select a network on the Mesh list and press H for one-second snapshots. UP counts running local network interfaces. Registered peers include disabled devices. Throughput needs two samples from the same interfaces. Handshake counts are available for this panel's tunnel only. R refreshes and Esc returns. Use linka mesh health NETWORK_ID or append --json for a local diagnostic report.

On the relay machine enter Mesh and press Y, then Enter. Supply a reachable local IPv4:port. Press 1 or 2 to reveal one private ticket. Copy only its text and send each ticket to the corresponding endpoint privately. Press the same key to hide it. Esc leaves the host running. D on this page stops the host. Quitting the panel stops its sessions.

On each paired endpoint open its remote device with T, press V, choose the enabled local identity, press Enter, paste the ticket and press Enter again. The panel uses local UDP 51828. D on the peer page stops this tunnel. The CLI supports other ports.

## Terminal controls in 1.7.1
Use ? or F1 on a main page to open contextual actions. Move with arrows and press Enter, or click a row when mouse support is enabled. Esc closes the menu. Click shortcut labels in the footer to invoke the same actions. PgDn and PgUp expose additional card content in compact layouts. The Mesh header labels the proxy separately. Network totals include disabled members and devices. Keys counts registered identities.

## History and alerts
On the network list press B for daily history. Left/right change date, T returns to today, arrows scroll events, R refreshes. N shows notifications including the latest 20 Mesh events. Reports use Tehran time and contain the latest 100 events on the selected day. Interface byte deltas are attributed to the day of sampling, including tunnel overhead. Totals start when this version starts a tunnel. An abrupt kill can lose the last sample or down event. Peer removed means no longer configured in the running tunnel, including when disabled. Handshake stale means more than 180 seconds since the last handshake, which may simply mean idle. Notifications are in-app. Daily counters and events remain in mesh.db until network deletion.

    linka mesh history NETWORK_ID
    linka mesh history NETWORK_ID YYYY-MM-DD --json

## Usage and budgets
In Mesh select a network and press U. W selects Saturday–Friday and M the Gregorian month. Tehran time applies. Left/right move between periods, T returns to the current period and C exports CSV to ~/.config/linka/exports/. Days without measurements show zero. Current reports include days through today only. The chart plots daily RX plus TX. The budget always refers to the current month.

L sets an optional monthly alert, e.g. 5GiB or off. Usage includes both directions on the local machine. Crossing 80% or 100% adds a notification once per level and month for that budget. If both thresholds are crossed in one sample only the highest is emitted. Changing the cap recalculates alerts. No traffic is blocked.

    linka mesh usage NETWORK_ID week --csv
    linka mesh usage NETWORK_ID month YYYY-MM-DD --json
    linka mesh budget NETWORK_ID 5GiB
    linka mesh budget NETWORK_ID off

## Comparison and local device usage
In Mesh select U then A for the comparison or D for local device shares. C on Devices exports a device CSV. Esc returns to totals. In the CLI use mesh usage NETWORK_ID month --devices-csv or --json.
Comparisons use equal numbers of completed days from the start of each period. Missing days count as zero. A missing baseline or zero previous total has no percentage. The current month estimate extrapolates the mean of at least three full calendar days starting with the first recorded day this month. It includes idle days and never falls below actual usage. It is an estimate, not a budget setting.
Local interface totals are grouped by device ID from version 1.10. Earlier bytes appear as Unattributed. This is not a breakdown by remote peer. Historical totals retain the last recorded label after deletion of a device. Deleting the network removes these totals.

## Create a network from the panel (1.15)

In Mesh press A, type a name and press Enter. Review the proposed subnet and local IP. Press Enter to create the network, member, local device and WireGuard identity in one transaction. Tab customizes the defaults, E switches to empty network creation, and Esc cancels. On the local device press Enter and confirm a free UDP port to start a tunnel. Pair remote devices separately. Quitting stops tunnels started by this panel.
