---
id: ccna-l-1.7
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.7]
lang: en
title: "DHCPv4 on IOS: DORA, server pools, relay agents and troubleshooting"
summary: "How a client gets an IPv4 address, how to configure an IOS DHCP server and relay, and how to find why a client did not get a lease."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-23
    expect: ["DHCPDISCOVER"]
  - url: https://www.rfc-editor.org/rfc/rfc2132
    title: "RFC 2132, DHCP Options and BOOTP Vendor Extensions"
    checked: 2026-11-23
    expect: ["DHCP Options"]
  - url: https://www.rfc-editor.org/rfc/rfc3046
    title: "RFC 3046, DHCP Relay Agent Information Option"
    checked: 2026-11-23
    expect: ["Relay Agent Information"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Warehouse Cutover Alert: New VLAN 40 Scanners Stuck on `169.254.x.x`
Warehouse VLAN 40 (`10.40.0.0/24`) just came online, yet every barcode scanner boots with a `169.254.x.x` APIPA address. The corporate DHCP server (`10.10.10.5`) lives in the central data center across a Layer 3 router boundary, and `Vlan40` has no relay configured. Meanwhile, a small branch router acting as its own DHCP server reports IP conflicts after someone gave a printer a static IP inside the dynamic pool.
:::

## The 4-step DORA exchange and cross-subnet DHCP relay (`giaddr`)

DHCPv4 (RFC 2131) uses **UDP port 67** (server and relay) and **UDP port 68** (client). Because a newly booted client broadcasts `DHCPDISCOVER` to `255.255.255.255` and **routers never forward Layer 3 broadcasts**, any remote DHCP server requires a **DHCP relay agent (`ip helper-address`)** on the client's gateway interface:

```oca-walkthrough
{
  "id": "ccna-l-1-7-dhcp-dora-flow",
  "mode": "flow",
  "title": "Relayed DHCPv4 DORA Exchange Across a Layer 3 Router",
  "caption": "Watch how ip helper-address on Vlan40 converts a local broadcast DHCPDISCOVER into a unicast packet carrying giaddr=10.40.0.1 so the remote server selects the exact 10.40.0.0/24 scope.",
  "trademark": "Original OpenCert Academy instructional diagram based on RFC 2131 DHCPv4 and Cisco IOS XE relay behavior. Cisco and CCNA are registered trademarks of Cisco Systems, Inc.",
  "nodes": [
    { "id": "cli", "label": "Scanner (VLAN 40)", "sub": "0.0.0.0 -> UDP 68" },
    { "id": "rel", "label": "SW-CORE SVI Vlan40", "sub": "10.40.0.1 + helper-address" },
    { "id": "srv", "label": "DHCP Server", "sub": "10.10.10.5 (UDP 67)" },
    { "id": "lease", "label": "Active Lease", "sub": "10.40.0.37/24 + GW + DNS" }
  ],
  "edges": [
    { "from": "cli", "to": "rel" },
    { "from": "rel", "to": "srv" },
    { "from": "srv", "to": "rel" },
    { "from": "rel", "to": "lease" }
  ],
  "steps": [
    {
      "active": ["cli", "rel"],
      "label": "1. D - Discover (Broadcast on VLAN 40)",
      "note": "Client sends DHCPDISCOVER from 0.0.0.0 (UDP 68) to 255.255.255.255 (UDP 67). Without a relay, the router SVI would drop this broadcast."
    },
    {
      "active": ["rel", "srv"],
      "label": "2. Relay converts to Unicast & stamps giaddr = 10.40.0.1",
      "note": "ip helper-address 10.10.10.5 rewrites dst IP to 10.10.10.5, sets src IP and the giaddr field to 10.40.0.1, so the server knows to allocate from the 10.40.0.0/24 pool."
    },
    {
      "active": ["srv", "rel"],
      "label": "3. O - Offer returned to relay (10.40.0.1)",
      "note": "DHCP server checks giaddr, picks free address 10.40.0.37 + options (Option 3 gateway, Option 6 DNS, Option 51 lease), and unicasts DHCPOFFER back to 10.40.0.1, which delivers it onto VLAN 40."
    },
    {
      "active": ["cli", "lease"],
      "label": "4. R & A - Request (Broadcast) -> Acknowledge (Lease active)",
      "note": "Client broadcasts DHCPREQUEST accepting 10.40.0.37 (informing any other DHCP servers it declined theirs); server confirms with DHCPACK. Renewal begins at 50% lease (T1) and rebind at 87.5% (T2)."
    }
  ]
}
```

Key DHCPv4 options to know for CCNA:
- **Option 3**: Default router (gateway)
- **Option 6**: DNS servers
- **Option 15**: DNS domain name
- **Option 43**: Wireless AP discovery of WLC IP
- **Option 51**: Lease time (Cisco IOS default = **1 day**; T1 renew = **50%**, T2 rebind = **87.5%**)
- **Option 82** (RFC 3046): Relay Agent Information (switch port/circuit ID)
- **Option 150**: Cisco IP phone TFTP server IP

## Configuring Cisco IOS XE as Relay, Server, and Client

### 1. DHCP Relay (`ip helper-address` on the client-facing SVI)

```text
SW-CORE(config)# interface Vlan40
SW-CORE(config-if)# ip address 10.40.0.1 255.255.255.0
SW-CORE(config-if)# ip helper-address 10.10.10.5
SW-CORE(config-if)# no shutdown
```

Note that `ip helper-address` forwards **eight** default UDP broadcast services (including DHCP 67/68, TFTP 69, DNS 53, NetBIOS 137/138, TACACS 49, Time 37); harden unused ports with `no ip forward-protocol udp <port>` if security policy requires DHCP-only forwarding.

### Relay agent `giaddr`, multiple scopes, and DHCP Snooping interaction

Two architectural details explain why cross-subnet DHCP works reliably in large campuses:
- **How `giaddr` selects the exact pool**: a single central DHCP server (`10.10.10.5`) can serve dozens of VLANs (`10.20.0.0/24`, `10.30.0.0/24`, `10.40.0.0/24`) simultaneously because the relay router stamps the incoming client SVI address (`10.40.0.1`) into the **`giaddr` (Gateway IP Address)** field of the relayed `DHCPDISCOVER`. The server matches `10.40.0.1` against its scopes and reserves `10.40.0.37/24` before unicasting `DHCPOFFER` back to `10.40.0.1`.
- **Order of exclusions vs pool creation**: on an IOS XE router acting as a local DHCP server, always configure **`ip dhcp excluded-address`** *before* defining the `ip dhcp pool` network range (or clear conflicting dynamic bindings afterward) so the router never hands out its own SVI gateway `.1` or static server `.10` during initial startup.
- **DHCP Snooping trust boundary**: access switches running `ip dhcp snooping` inspect client ports as **untrusted** and drop any `DHCPOFFER` or `DHCPACK` arriving on an untrusted port to block rogue DHCP servers. Forgetting **`ip dhcp snooping trust`** on the uplink port toward `SW-CORE` breaks legitimate leases even when `ip helper-address` is configured properly.

### 2. IOS XE Local DHCP Server (Exclusions FIRST, then Pool)

```text
BR1(config)# ip dhcp excluded-address 192.168.40.1 192.168.40.20
BR1(config)# ip dhcp pool USERS
BR1(dhcp-config)# network 192.168.40.0 255.255.255.0
BR1(dhcp-config)# default-router 192.168.40.1
BR1(dhcp-config)# dns-server 10.10.10.53 10.10.10.54
BR1(dhcp-config)# domain-name corp.example
BR1(dhcp-config)# lease 3
```

For static printer reservations without risking pool conflicts, create a **manual host binding** (`host 192.168.40.15 255.255.255.0` + `hardware-address` or `client-identifier`). To make a router WAN interface acquire its own IP via DHCP, configure **`ip address dhcp`** on that interface.

### 3. Essential verification & conflict diagnostics

```text
BR1# show ip dhcp binding
IP address      Client-ID/Hardware address   Lease expiration        Type
192.168.40.21   0100.1a2b.3c4d.5e            Dec 02 2026 08:14 AM    Automatic

BR1# show ip dhcp pool USERS
 Total addresses : 254   Leased : 2   Excluded : 20

BR1# show ip dhcp conflict
```

Before offering an IP, an IOS DHCP server pings it; if a static device replies, IOS logs the IP in **`show ip dhcp conflict`** and stops leasing it until cleared. Remember two operational details about conflict recovery: first, move the static printer outside the dynamic pool (or configure an explicit `ip dhcp excluded-address` range plus a host reservation), and second, run **`clear ip dhcp conflict *`** (or specific IP) in privileged EXEC mode once the duplicate device is removed so the pool can reuse healthy addresses cleanly.

### Lease timers (`T1` and `T2`) and Option verification

During normal operations, clients avoid hitting broadcast `DHCPDISCOVER` at every interval by following two renewal timers:
- **At 50% of lease duration (`T1`)**: the client sends a **unicast `DHCPREQUEST`** directly to the DHCP server IP that issued the lease to extend the timer silently.
- **At 87.5% of lease duration (`T2`)**: if `T1` received no reply (for example because the primary DHCP server went offline), the client broadcasts **`DHCPREQUEST`** to locate any surviving server holding a synchronized scope before the lease expires completely at 100%.

### Exam-option differentiation: isolating the broken link in DORA

When a CCNA question states that clients in one VLAN pull `169.254.x.x` while another VLAN works normally, check the option clues carefully:
- **Server works locally on VLAN 10, fails on VLAN 40 across an L3 boundary**: missing **`ip helper-address`** on `interface Vlan40` (or mistakenly placed on the server-facing uplink instead of the client-facing SVI).
- **Clients receive an IP and ping local peers, yet cannot reach any remote subnet**: missing **`default-router`** (Option 3) in the DHCP pool.
- **Clients get an IP from a rogue laptop instead of the corporate server**: missing **`ip dhcp snooping`** on the access VLAN, or missing **`ip dhcp snooping trust`** on the server/relay uplink if legitimate offers are dropped silently.
- **Pool shows `Leased = 234` out of `254` with `Excluded = 20` and `show ip dhcp conflict` lists 5 entries**: scope exhaustion or conflict exhaustion; reclaim expired leases/conflicts or expand the subnet cleanly.

## Systematic 5-point DHCP outage checklist

1. **Access VLAN & trunk path**: `show vlan brief`, `show interfaces trunk` (does `DHCPDISCOVER` even reach the SVI?).
2. **Relay placement**: `show running-config interface Vlan40` (is `ip helper-address` on the **client-facing** interface, not the uplink?).
3. **Server scope & exhaustion**: `show ip dhcp pool` (matching scope for `giaddr`? free addresses left? `show ip dhcp conflict`?).
4. **Routing back to `giaddr`**: does the remote DHCP server have a return route to `10.40.0.1`?
5. **Hidden L2 blocker (DHCP Snooping)**: if DHCP Snooping is active on an access switch and the uplink port toward the DHCP server/relay was not marked **`ip dhcp snooping trust`**, the switch silently drops every `DHCPOFFER` and `DHCPACK`.

You configured `ip helper-address 10.10.10.5` on `SW-CORE`'s uplink interface `Gi1/0/48` (facing the data center) instead of on `interface Vlan40`.

:::predict Diagnose before checking: why does every scanner still get `169.254.x.x` after adding `ip helper-address`?
`DHCPDISCOVER` broadcasts arrive on **`Vlan40`** and are dropped right there before ever reaching `Gi1/0/48`. Always configure **`ip helper-address`** on the **client-facing** router interface or SVI (`interface Vlan40`).
:::

:::warning Common DHCPv4 pitfalls on CCNA 200-301 v2.0
- **Placing `ip helper-address` on the server-facing uplink**: it must live on the **client-facing** interface/SVI where broadcasts arrive.
- **Forgetting `ip dhcp excluded-address` for gateways and static servers**: causes duplicate-IP outages and fills `show ip dhcp conflict`.
- **Omitting `default-router` in an IOS DHCP pool**: clients receive valid IPs and ping local hosts, yet cannot reach any remote subnet.
- **Overlooking untrusted uplinks under DHCP Snooping**: an untrusted trunk drops legitimate `DHCPOFFER` packets silently.
- **Mixing up UDP 67 and UDP 68**: **Server = UDP 67**, **Client = UDP 68**.
:::

:::exam-lens CCNA 200-301 v2.0 objective 1.7 DHCPv4 checklist
- Trace the 4-step **DORA** sequence (Discover broadcast, Offer, Request broadcast, Ack), UDP ports (`67` server / `68` client), lease timers (`T1=50%`, `T2=87.5%`), and key options (`3, 6, 15, 43, 51, 82, 150`).
- Configure IOS XE DHCP server (`ip dhcp excluded-address`, `ip dhcp pool`, `network`, `default-router`, `dns-server`), relay (`ip helper-address` + `giaddr` role), and client (`ip address dhcp`).
- Diagnose failures using `show ip dhcp binding`, `show ip dhcp pool`, `show ip dhcp conflict`, trunk checks, and DHCP Snooping trust verification.
:::
