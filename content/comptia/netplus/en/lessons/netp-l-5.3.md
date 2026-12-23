---
id: netp-l-5.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.3]
lang: en
title: "Troubleshooting network services: addressing, DHCP, DNS, routing and VLAN issues"
summary: "How to diagnose common service problems: IP conflicts, wrong masks and gateways, DHCP exhaustion and rogue servers, DNS failures, VLAN and trunk mistakes, routing loops and missing routes, ACL blocks and NTP issues."
origin: ai-draft
sources:
  - url: https://bind9.readthedocs.io/en/v9.20.19/manpages.html
    title: "ISC BIND 9 dig command reference"
    checked: 2026-12-23
    expect: ["dig", "timeout for a query"]
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-24
    expect: ["dynamic host configuration protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc1035
    title: "RFC 1035, Domain names: implementation and specification"
    checked: 2026-11-24
    expect: ["domain names"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/nslookup
    title: "nslookup (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["nslookup"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ipconfig"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Users reach internal IPs directly yet fail to load domain names
A hotel's IT technician has five open tickets on one shift: a guest says "connected, no internet"; the front desk printer is unreachable since a new laptop joined; conference room users get addresses from an unknown 192.168.0.x range; the new VLAN for smart TVs has no connectivity at all; and remote staff can reach the booking system by IP but not by name. Each ticket is a different service problem. This lesson walks through how to identify them quickly.
:::

## Isolate DHCP exhaustion, DNS errors, gateway, and VLAN faults

### Addressing problems

| Symptom | Likely cause | Check |
|---|---|---|
| 169.254.x.x address | DHCP unreachable | DHCP server, relay, scope, VLAN |
| Can reach local hosts but not other subnets | Wrong or missing default gateway | `ipconfig`, gateway reachable |
| Some local hosts unreachable | Wrong subnet mask | Compare mask with the subnet plan |
| Intermittent connectivity, "duplicate IP" warnings | IP address conflict | ARP table, DHCP reservations, static assignments |
| Address from an unexpected range | Rogue DHCP server | DHCP snooping, find the device by MAC |
| New clients get no address, others are fine | DHCP scope exhausted | Scope usage, lease time |

### DNS problems

- Name fails but IP works: DNS server unreachable, wrong DNS server configured, missing record, or a stale cache.
- Wrong answer: outdated record, split-horizon misconfiguration, cache poisoning.
- Slow first access: timeouts on a dead primary DNS server before the secondary answers.
- Tools: `nslookup`, `dig`, `ipconfig /flushdns`, checking the TTL.

### VLAN and switching problems

- Port in the **wrong VLAN** (access port misconfigured): the device gets an address from another subnet or none.
- VLAN **missing from the trunk** allowed list: devices in that VLAN on a remote switch cannot reach the gateway.
- **Native VLAN mismatch**: traffic leaks between VLANs and switches log errors.
- VLAN not created on a switch, or the SVI is shut down.
- **Spanning tree** blocking the wrong port after a topology change, causing a suboptimal path.

### Routing problems

- **Missing route**: the router has no path to a subnet; traceroute stops at that router.
- **Routing loop**: traceroute shows the same hops repeating until TTL expires.
- **Asymmetric routing**: traffic goes out one path and returns on another, often breaking stateful firewalls.
- **Wrong default route** or a missing route back from the remote side.
- Dynamic routing neighbors not forming (mismatched area, timers, authentication).

### Other service problems

- **ACL or firewall rule** blocking a port: ping works, the application fails. Test the port with `Test-NetConnection` or `nc`.
- **NTP**: wrong time breaks Kerberos authentication, certificates and logs.
- **Certificate problems**: expired or mismatched names break HTTPS services.
- **Exhausted NAT or PAT pool**: new outbound sessions fail at busy times.

### A service troubleshooting sequence

When a user says "the network is down", walk the services in the order a client uses them:

1. **Link**: is the interface up, at the right speed?
2. **Address**: does the client have an address in the right subnet, with the right mask? An APIPA or unexpected range points to DHCP.
3. **Gateway**: can the client ping its default gateway? If not, check the VLAN, the SVI and ARP.
4. **Beyond the gateway**: can it reach an IP address in another subnet or on the internet? If not, check routes, ACLs and NAT.
5. **Names**: does name resolution work and return the right address? If not, check DNS settings, records and caches.
6. **Application**: is the port open and the service answering? Test the port and read the application logs.

The first step that fails tells you which service to examine. Write the result of each step into the ticket so an escalation starts from facts.

In this simulated hotel ticket, `198.51.100.10` is a reachability target in another subnet and `10.10.20.53` is the workstation’s internal resolver. Use the interface output to confirm the expected IPv4 address and prefix. Two replies from the numeric target show that ICMP to that address works without a DNS lookup. The BIND `dig` command then queries the named resolver directly. A timeout means no DNS response reached this client. An `NXDOMAIN` response would mean the server replied that the name does not exist. Share the target, resolver, and timeout with the network team to investigate resolver availability and DNS path policy.

```oca-lab
{
  "id": "netp-l-5-3-service-terminal",
  "type": "terminal",
  "title": "Isolate a DHCP and DNS service failure",
  "prompt": "Check addressing, numeric reachability, and the internal resolver on the training workstation.",
  "trademark": "Simulated browser lab aligned to the CompTIA Network+ (N10-009) exam domain topics. CompTIA and Network+ are registered trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with CompTIA.",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "ipaddr",
      "prompt": "Show the IPv4 address on eth0 and compare it with the expected 10.10.20.0/24 subnet.",
      "hint": "ip -4 addr show dev eth0",
      "accept": [
        "^ip \\-4 addr show dev eth0$"
      ],
      "output": "2: eth0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc fq_codel state UP group default qlen 1000\n    inet 10.10.20.45/24 brd 10.10.20.255 scope global dynamic eth0\n       valid_lft 3540sec preferred_lft 3540sec",
      "success": "eth0 has 10.10.20.45/24. That is within the expected subnet."
    },
    {
      "id": "pingip",
      "prompt": "Ping the numeric test address twice without asking the system to resolve a name.",
      "hint": "ping -n -c 2 198.51.100.10",
      "accept": [
        "^ping \\-n \\-c 2 198\\.51\\.100\\.10$"
      ],
      "output": "PING 198.51.100.10 (198.51.100.10) 56(84) bytes of data.\n64 bytes from 198.51.100.10: icmp_seq=1 ttl=60 time=12.4 ms\n64 bytes from 198.51.100.10: icmp_seq=2 ttl=60 time=12.8 ms\n\n--- 198.51.100.10 ping statistics ---\n2 packets transmitted, 2 received, 0% packet loss, time 1001ms\nrtt min/avg/max/mdev = 12.400/12.600/12.800/0.200 ms",
      "success": "Both ICMP requests reached the test address. This verifies IP reachability to that target.",
      "diagnostics": [
        {
          "match": "^ping \\-n \\-c 2 portal\\.example\\.com$",
          "why": "This hostname lookup failed before ping could test connectivity. Use the numeric IP to isolate ICMP reachability."
        }
      ]
    },
    {
      "id": "dig",
      "prompt": "Ask the internal resolver at 10.10.20.53 for the IPv4 record of portal.example.com. Set a one-second timeout and one attempt.",
      "hint": "dig @10.10.20.53 portal.example.com A +time=1 +tries=1",
      "accept": [
        "^dig @10\\.10\\.20\\.53 portal\\.example\\.com A \\+time=1 \\+tries=1$"
      ],
      "output": ";; communications error to 10.10.20.53#53: timed out\n\n; <<>> DiG 9.20.24 <<>> @10.10.20.53 portal.example.com A +time=1 +tries=1\n; (1 server found)\n;; global options: +cmd\n;; no servers could be reached",
      "success": "No reply arrived from the named DNS resolver. Check the resolver and its permitted network path before changing the workstation address."
    }
  ],
  "hostTitle": "hotel-frontdesk: Linux network diagnostics",
  "promptText": "netops@hotel-frontdesk$",
  "envBadge": "Linux / BIND dig",
  "welcome": "Simulated Linux workstation. The IP addresses, resolver and output describe the hotel training network.",
  "commands": {
    "ping -n -c 2 portal.example.com": "ping: portal.example.com: Temporary failure in name resolution"
  }
}
```

## Distinguish reachability failures from name-resolution failures

The technician's shift:

1. **Guest "no internet"**: the laptop shows `169.254.33.7`. Other guests are fine. The guest DHCP scope shows 250 of 250 addresses leased with a 7-day lease. **Cause**: scope exhaustion. **Fix**: lease time reduced to 4 hours and the scope widened to a /22.
2. **Front desk printer**: the new laptop was configured with the printer's static IP. `arp -a` on the switch's gateway shows the printer's IP flipping between two MAC addresses. **Cause**: IP conflict. **Fix**: laptop moved to DHCP, printer given a reservation and the address excluded from the scope.
3. **Conference room 192.168.0.x**: a guest plugged in a travel router. `show ip dhcp snooping binding` is empty because snooping is off on that switch. **Fix**: travel router removed, DHCP snooping enabled with only the uplink trusted.
4. **Smart TV VLAN**: the VLAN exists on the access switch, but:

```
switch# show interfaces trunk
Port      Vlans allowed on trunk
Gi1/0/48  10,20,30
```

VLAN 40 is missing from the trunk to the core. **Fix**: `switchport trunk allowed vlan add 40`.

5. **Remote staff by name**: on a remote laptop:

```
C:\> nslookup booking.hotel.example
Server:  dns.isp.example
*** dns.isp.example can't find booking.hotel.example: Non-existent domain
```

The VPN profile is split tunnel and does not push the internal DNS server. **Fix**: VPN profile updated to send internal DNS servers and the internal domain suffix.

Each fix is verified with the affected user, and the ticket notes the cause for the knowledge base.

Follow a repeatable service check: confirm IP/mask (`ip addr`), verify default gateway (`ip route`), test gateway ping, test external IP ping, then test DNS lookup (`dig` or `nslookup`).

:::predict A laptop pings `8.8.8.8` cleanly but cannot resolve `portal.example.com`. Which service should you inspect first?
IP routing and gateway connectivity work, so inspect DNS server configuration, reachability on port 53, and domain records first.
:::

:::warning Avoid blaming the ISP uplink when numeric IP pings already succeed
- **Assuming "no internet" means the internet link.** Check the client's address first.
- **Static addresses inside DHCP ranges.** Conflicts follow. Exclude or reserve.
- **Forgetting the trunk when adding a VLAN.** The VLAN works on one switch only.
- **Testing only with ping.** ICMP may pass while the application port is blocked. Test the port.
- **Flushing DNS on the client only.** Stale records may be on the server or in a resolver cache with a long TTL.
- **Ignoring the return path.** A route that exists one way is not enough; check both directions.
- **Changing several settings at once.** When a VLAN, a route and a DNS record are all edited together, you cannot tell which one fixed or broke the service. Make one change, test it, then move on.
:::

:::exam-lens Diagnose broken IP, DHCP, DNS, VLAN, and default-gateway configs
- Diagnose APIPA addresses, wrong masks or gateways, IP conflicts, rogue DHCP and scope exhaustion.
- Diagnose DNS issues: wrong server, missing record, stale cache, split tunnel DNS.
- Diagnose VLAN problems: wrong access VLAN, trunk allowed lists, native VLAN mismatch.
- Diagnose routing problems: missing routes, loops, asymmetric paths.
- Recognize ACL, NTP, certificate and NAT exhaustion issues.

Key takeaways:

- Start with the client's own configuration: address, mask, gateway, DNS.
- DHCP problems show as APIPA addresses, odd ranges or no address for new clients.
- DNS problems show as "works by IP, not by name".
- VLAN problems often hide in trunk configuration.
- Routing problems appear in traceroute; check both directions.
:::
