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

## Scenario

A hotel's IT technician has five open tickets on one shift: a guest says "connected, no internet"; the front desk printer is unreachable since a new laptop joined; conference room users get addresses from an unknown 192.168.0.x range; the new VLAN for smart TVs has no connectivity at all; and remote staff can reach the booking system by IP but not by name. Each ticket is a different service problem. This lesson walks through how to identify them quickly.

## What you need to know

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

## How it works in practice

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

## Common pitfalls

- **Assuming "no internet" means the internet link.** Check the client's address first.
- **Static addresses inside DHCP ranges.** Conflicts follow. Exclude or reserve.
- **Forgetting the trunk when adding a VLAN.** The VLAN works on one switch only.
- **Testing only with ping.** ICMP may pass while the application port is blocked. Test the port.
- **Flushing DNS on the client only.** Stale records may be on the server or in a resolver cache with a long TTL.
- **Ignoring the return path.** A route that exists one way is not enough; check both directions.
- **Changing several settings at once.** When a VLAN, a route and a DNS record are all edited together, you cannot tell which one fixed or broke the service. Make one change, test it, then move on.

## Exam focus

- Diagnose APIPA addresses, wrong masks or gateways, IP conflicts, rogue DHCP and scope exhaustion.
- Diagnose DNS issues: wrong server, missing record, stale cache, split tunnel DNS.
- Diagnose VLAN problems: wrong access VLAN, trunk allowed lists, native VLAN mismatch.
- Diagnose routing problems: missing routes, loops, asymmetric paths.
- Recognize ACL, NTP, certificate and NAT exhaustion issues.

## Summary

- Start with the client's own configuration: address, mask, gateway, DNS.
- DHCP problems show as APIPA addresses, odd ranges or no address for new clients.
- DNS problems show as "works by IP, not by name".
- VLAN problems often hide in trunk configuration.
- Routing problems appear in traceroute; check both directions.
