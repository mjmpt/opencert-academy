---
id: ccna-l-1.6
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.6]
lang: en
title: "Troubleshooting client connectivity on Windows, macOS and Linux, wired and wireless"
summary: "A layered method and the commands on Windows, macOS and Linux to check IP configuration, gateway reachability, DNS and wireless security settings."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "Microsoft Learn, ipconfig"
    checked: 2026-11-23
    expect: ["ipconfig"]
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-23
    expect: ["DHCPDISCOVER"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol"
    checked: 2026-11-23
    expect: ["Address Resolution"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Help Desk Connectivity Alert
A remote office user reports that "the network is down." Their laptop shows connected to corporate Wi-Fi, websites fail to load, and a colleague sitting at the next desk on the same SSID works normally. Within minutes you must isolate whether the fault is wireless authentication, DHCP/subnet settings, gateway reachability, DNS resolution, or the remote application across Windows, macOS, or Linux.
:::

## Bottom-up isolation: prove each layer before testing the next

Layered troubleshooting saves time because every successful test rules out everything underneath it:

1. **Physical and wireless link (L1/L2)**: interface UP, valid SSID, matching WPA2/WPA3 security type and cipher, valid client clock for 802.1X certificates.
2. **IP addressing (L3 local)**: valid IPv4/IPv6 address, subnet mask, default gateway in the same subnet, and DNS server addresses (DHCP or static).
3. **Gateway reachability (ARP + local ICMP)**: ARP resolves the gateway's MAC address and pings to the gateway succeed.
4. **Remote IP reachability (L3 routed)**: pings to an external IP (such as `1.1.1.1`) succeed, proving routing and NAT work.
5. **Name resolution (DNS)**: `nslookup` or `dig` turns hostnames into IP addresses.
6. **Application / TCP port (L4 to L7)**: `Test-NetConnection host -Port 443` (Windows) or `nc -vz host 443` (macOS/Linux) confirms the service port is open.

```oca-walkthrough
{
  "id": "ccna-l-1-6-flow",
  "mode": "flow",
  "platform": "Cisco CCNA Client Connectivity Triage",
  "title": "Tracing a real client fault from Wi-Fi link to DNS failure",
  "caption": "Layered diagnostic sequence showing why pings to 1.1.1.1 prove L1 to L3 healthy and pinpoint DNS as the root cause.",
  "trademark": "Illustrative network troubleshooting diagram. Cisco and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "nodes": [
    { "id": "l2", "role": "Layer 1-2", "label": "Wi-Fi / Ethernet Link" },
    { "id": "ip", "role": "Layer 3", "label": "IP + Mask + Gateway" },
    { "id": "gw", "role": "Local Hop", "label": "ARP & Gateway Ping" },
    { "id": "dns", "role": "Name Service", "label": "DNS Lookup (UDP/53)" }
  ],
  "edges": [
    { "from": "l2", "to": "ip", "label": "DHCP lease" },
    { "from": "ip", "to": "gw", "label": "10.20.8.1" },
    { "from": "gw", "to": "dns", "label": "10.20.30.53" }
  ],
  "steps": [
    {
      "label": "1. Confirm link and DHCP lease",
      "note": "ipconfig /all shows 10.20.8.77 / 255.255.255.0 with gateway 10.20.8.1. Not a 169.254.x.x APIPA address, so Wi-Fi and DHCP succeeded.",
      "activeNodes": ["l2", "ip"],
      "activeEdge": "l2->ip",
      "states": { "l2": "Wi-Fi UP", "ip": "10.20.8.77/24" },
      "badge": "DHCP lease valid -> skip radio/cable checks"
    },
    {
      "label": "2. Verify gateway and external IP",
      "note": "ping 10.20.8.1 (3 ms) and ping 1.1.1.1 (18 ms) both reply, proving ARP, default route, and upstream routing all work.",
      "activeNodes": ["ip", "gw"],
      "activeEdge": "ip->gw",
      "states": { "gw": "Reply 3 ms" },
      "badge": "L1 through L3 verified end to end"
    },
    {
      "label": "3. Isolate DNS server timeout",
      "note": "nslookup www.example.com times out against 10.20.30.53, but succeeds immediately when queried against secondary server 10.20.30.54.",
      "activeNodes": ["gw", "dns"],
      "activeEdge": "gw->dns",
      "states": { "dns": "10.20.30.53 TIMEOUT" },
      "badge": "Root cause confirmed: primary DNS server unreachable"
    }
  ]
}
```

## Cross-platform command map (Windows, macOS, Linux)

| Diagnostic task | Windows | macOS | Linux |
|---|---|---|---|
| Show IP configuration | `ipconfig /all` | `ifconfig` or `networksetup -getinfo Wi-Fi` | `ip address` or `nmcli device show` |
| Renew DHCP lease | `ipconfig /release` then `ipconfig /renew` | `sudo ipconfig set en0 DHCP` | `sudo dhclient -r && sudo dhclient` or restart NetworkManager |
| Show routing table | `route print` | `netstat -rn` | `ip route` |
| Inspect DNS servers | `ipconfig /all` | `scutil --dns` | `resolvectl status` or `cat /etc/resolv.conf` |
| Query a DNS name | `nslookup name` | `dig name` or `nslookup name` | `dig name` or `host name` |
| Trace routing hops | `tracert` | `traceroute` | `traceroute` or `tracepath` |
| Inspect ARP cache | `arp -a` | `arp -a` | `ip neighbor` |
| Check Wi-Fi link | `netsh wlan show interfaces` | `wdutil info` | `iw dev wlan0 link` or `nmcli device wifi` |

### Interpreting symptoms accurately

| Observed clue | Most likely fault |
|---|---|
| `169.254.x.x` IPv4 (or link-local `fe80::` only) | DHCP discovery failed or no router advertisements |
| Valid IP, missing default gateway | DHCP option 3 missing or static entry omitted |
| Gateway outside host's subnet | Wrong subnet mask or wrong gateway IP |
| Ping gateway fails | L2 fault: wrong VLAN, bad cable, port shut, or ARP issue |
| Ping `1.1.1.1` works, domain names fail | Wrong DNS server or DNS server unreachable |
| DNS resolves, HTTPS fails | Firewall rule, proxy setting, VPN split-tunnel, or app outage |

### Client wireless profile, certificate clock skew, and VPN interference checks

Many help-desk tickets occur on a **single laptop** right beside a working colleague because of host-side profile or tunnel state rather than the switch or AP:
- **802.1X certificate clock skew**: EAP-TLS and PEAP validate X.509 certificate `Not Before` / `Not After` timestamps. A laptop whose CMOS clock drifted back to `2020` rejects a valid `2026` RADIUS certificate immediately, leaving the client unable to associate.
- **Cached WPA2 vs WPA3 profile mismatch**: after an SSID upgrades from WPA2-Personal to WPA3-SAE or 802.1X, Windows and macOS sometimes cling to a saved profile with the old cipher until the user clicks **Forget Network** and reconnects cleanly.
- **Client VPNs, split-tunnel DNS, and corporate proxies**: if `ping 10.20.8.1` and `ping 1.1.1.1` succeed yet internal intranet sites time out (or external sites fail DNS), inspect `route print` / `ip route` and `scutil --dns` / `resolvectl status` for an active VPN tunnel interface overriding the default gateway or forcing queries through an unreachable internal resolver.

## Verify subnet and gateway alignment (interactive lab)

Before blaming a router or switch, verify whether a host's IP address and default gateway actually sit in the same subnet. Complete the calculation for a client assigned `10.20.8.77/26`.

```oca-lab
{
  "id": "ccna-l-1-6-subnet",
  "type": "subnet",
  "title": "Check whether a client's gateway sits inside its /26 subnet",
  "prompt": "A workstation is statically configured with 10.20.8.77/26 and default gateway 10.20.8.1. Compute the subnet boundaries to prove why the host cannot reach its gateway.",
  "trademark": "Illustrative IPv4 subnetting drill. Cisco and CCNA are registered trademarks of Cisco Systems, Inc.",
  "cidr": "10.20.8.77/26",
  "questions": [
    { "field": "mask", "label": "Subnet mask (dotted decimal)", "answer": "255.255.255.192", "explain": "/26 sets 2 bits in the fourth octet (128 + 64 = 192), giving blocks of 64 addresses." },
    { "field": "network", "label": "Network address", "answer": "10.20.8.64", "explain": "77 falls inside the second /26 block (64 to 127), so the network ID is 10.20.8.64." },
    { "field": "broadcast", "label": "Broadcast address", "answer": "10.20.8.127", "explain": "64 + 63 = 127 is the broadcast address; usable hosts are .65 through .126." },
    { "field": "same", "label": "Is 10.20.8.1 in this subnet? (yes/no)", "answer": "no", "explain": "10.20.8.1 sits in 10.20.8.0/26, outside 10.20.8.64/26, so the host cannot ARP for its gateway." }
  ]
}
```

## Real command output across OSes and switch verification

On a Windows workstation with a broken primary DNS server:

```text
C:\> ipconfig /all
   IPv4 Address . . . . . . : 10.20.8.77(Preferred)
   Subnet Mask  . . . . . . : 255.255.255.0
   Default Gateway  . . . . : 10.20.8.1
   DNS Servers  . . . . . . : 10.20.30.53

C:\> ping 1.1.1.1
Reply from 1.1.1.1: bytes=32 time=18ms TTL=57

C:\> nslookup www.example.com 10.20.30.54
Name:    www.example.com
Address: 93.184.216.34
```

On Linux and macOS, check interfaces, routes, and resolvers with native commands:

```bash
ip -brief address
ip route
resolvectl status wlan0 | grep 'DNS Servers'
dig +short www.example.com @10.20.30.54
```

If a wired client cannot ping its gateway at all, inspect the access switch port, MAC table, and DHCP snooping bindings:

```text
SW1# show interfaces status | include Gi1/0/8
Gi1/0/8   user-205    connected    20         a-full a-1000 10/100/1000BaseTX
SW1# show mac address-table interface Gi1/0/8
SW1# show ip dhcp snooping binding
```

An empty MAC table points to cable, NIC, or port state; a MAC learned in the wrong VLAN points to a misconfigured access VLAN.

### Worked evidence preservation and exam-option differentiation

When a remote user reports "the Internet is broken," always capture current configuration state **before** running disruptive resets such as `ipconfig /release` or restarting NetworkManager:
1. Run `ipconfig /all` (Windows), `ifconfig` + `scutil --dns` (macOS), or `ip -brief address` + `ip route` + `resolvectl status` (Linux) to preserve the exact IP, mask, gateway, and DNS server evidence.
2. Walk the ping ladder strictly bottom-up: loopback -> own NIC IP -> default gateway (`10.20.8.1`) -> external IP (`1.1.1.1`) -> DNS name lookup (`nslookup`/`dig`) -> TCP port test (`Test-NetConnection -Port 443` or `nc -vz`).
3. On CCNA scenario questions, match symptoms cleanly: **`169.254.x.x`** = DHCP failed after L2 connected; **gateway ping fails while IP matches subnet** = check `arp -a`/`ip neighbor`, access VLAN (`show interfaces status`), or cable; **external IP ping works while hostname lookup fails** = DNS server unreachable or misconfigured; **DNS resolves while browser hangs** = firewall ACL, proxy, or TCP port 443 block. On Linux and macOS workstations, remember **`ip neighbor`** and **`arp -a`** verify whether Layer 2 MAC resolution succeeded for the local gateway before escalating to upstream routing teams, while **`netsh wlan show interfaces`** (Windows), **`wdutil info`** (macOS), and **`iw dev wlan0 link`** (Linux) prove wireless channel, band, and cipher alignment.

:::predict Predict before checking: a user gets IP `169.254.44.12` on corporate Wi-Fi. Which layer failed?
DHCP failed after the wireless link associated. Because the host has a link-local APIPA address (`169.254.0.0/16`), Wi-Fi association succeeded, so check the VLAN mapping on the WLAN/switch port, DHCP relay (`ip helper-address`), or DHCP pool exhaustion.
:::

:::warning Troubleshooting habits that waste time
- **Starting at the browser**: browser errors hide whether DNS, routing, or Wi-Fi broke. Always test IP reachability first.
- **Running `ipconfig /release` before reading the old lease**: capture the current IP, mask, gateway, and DNS before renewing so you preserve evidence.
- **Overlooking client VPNs or proxies**: a full-tunnel VPN overrides the default route and DNS servers even when local Wi-Fi is healthy.
- **Blaming Wi-Fi radio when a valid IP is already present**: receiving a DHCP lease proves L1/L2 wireless association and authentication worked.
- **Forgetting wireless client security mismatches**: case-sensitive SSIDs, WPA2 vs WPA3 profile cache, unsupported 6 GHz bands, or skewed system clocks break enterprise Wi-Fi joins.
:::

:::exam-lens CCNA 200-301 objective ccna2-1.6 criteria
- Pick the next diagnostic command in a bottom-up sequence and interpret `ipconfig /all`, `ip address`, `ip route`, `nslookup`/`dig`, and `arp -a`/`ip neighbor` outputs.
- Spot APIPA (`169.254.x.x`), missing default gateways, subnet/gateway mask mismatches, and DNS-only faults instantly.
- Match equivalent diagnostic commands across Windows, macOS, and Linux.
- Identify wireless client parameter mismatches (SSID, WPA2/WPA3 cipher, certificate clock skew, saved profile conflict).
:::
