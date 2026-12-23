---
id: netp-l-2.1b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.1]
lang: en
title: "Route selection, NAT in routers and first hop redundancy"
summary: "How routers choose between competing routes, how NAT and PAT are configured, and how HSRP and VRRP keep a default gateway alive."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc9568
    title: "RFC 9568, Virtual Router Redundancy Protocol Version 3 for IPv4 and IPv6 (IETF)"
    checked: 2026-12-23
    expect: ["Active Router"]
  - url: https://www.cisco.com/c/en/us/td/docs/routers/ios-xe/network-services/network-services/m_fhp-hsrp-0.html
    title: "Configuring HSRP (Cisco IOS XE)"
    checked: 2026-12-23
    expect: ["First Hop Redundancy Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc2663
    title: "RFC 2663, IP Network Address Translator Terminology and Considerations (IETF)"
    checked: 2026-12-23
    expect: ["nat"]
  - url: https://www.rfc-editor.org/rfc/rfc5880
    title: "RFC 5880, Bidirectional Forwarding Detection (BFD) (IETF)"
    checked: 2026-12-23
    expect: ["bidirectional forwarding detection"]
  - url: https://www.rfc-editor.org/rfc/rfc1812
    title: "RFC 1812, Requirements for IP Version 4 Routers (IETF)"
    checked: 2026-12-23
    expect: ["router"]
  - url: https://www.cisco.com/c/en/us/td/docs/routers/ios-xe/ip-addressing/ip-addressing/m_iadnat-stateful-int-chass.html
    title: "Configuring Stateful Interchassis Redundancy (Cisco IOS XE)"
    checked: 2026-12-23
    expect: ["NAT sessions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Router failover causes a 45-second outage without FHRP
At 03:12 the primary router at a branch loses power. The helpdesk phones light up: nobody can reach the Internet, even though a second router is installed next to it. Hosts have `192.168.10.1` configured as their default gateway, and that address lived on the dead router. The second router is healthy but idle. The branch needs a gateway address that moves automatically, and while the engineer is there, the NAT overload rule on the failed unit must be reproduced on the standby.
:::

## Configure gateway redundancy with HSRP, VRRP, and NAT pools

### Route selection in order

When a router has more than one candidate for a destination it applies these tests, in order:

1. **Longest prefix match.** `/28` beats `/24` beats `0.0.0.0/0`, regardless of protocol.
2. **Administrative distance.** Among routes with the same prefix length, the lowest AD wins.
3. **Metric.** Among routes from the same protocol, the lowest metric wins.
4. **Equal metrics.** The router may install several routes and load-balance.

An example table:

| Route | Source | AD | Metric |
|---|---|---|---|
| 10.5.0.0/16 | OSPF | 110 | 30 |
| 10.5.1.0/24 | RIP | 120 | 2 |
| 10.5.0.0/16 | Static (floating) | 200 | 0 |

A packet to `10.5.1.20` follows the `/24` RIP route because it is more specific, even though OSPF has a lower AD. A packet to `10.5.9.9` uses the OSPF `/16` route, since the static route has a higher AD and is not installed.

### Policy-based and source-based decisions

Normally routing uses only the destination address. **Policy-based routing** (PBR) can choose a next hop based on source address, port or protocol, for example sending guest traffic out a cheaper link. **Static routes to null** (`Null0`) drop traffic deliberately.

### NAT on a router

- **Inside local**: the private address of an internal host.
- **Inside global**: the public address that represents it.
- **Outside global**: the real address of the external host.

Configuration pattern, using overload on the outside interface:

```
interface GigabitEthernet0/0
 ip address 198.51.100.2 255.255.255.252
 ip nat outside
interface GigabitEthernet0/1
 ip address 192.168.10.2 255.255.255.0
 ip nat inside
access-list 1 permit 192.168.10.0 0.0.0.255
ip nat inside source list 1 interface GigabitEthernet0/0 overload
```

Port forwarding for a web server is a static entry:

```
ip nat inside source static tcp 192.168.10.50 443 198.51.100.2 443
```

### First hop redundancy protocols (FHRP)

Hosts have one default gateway address and cannot change it quickly. An FHRP gives two or more routers a shared **virtual IP** and **virtual MAC**. One router is active, the others stand by and take over if Hello messages stop.

| Protocol | Standard | Roles | Notes |
|---|---|---|---|
| HSRP | Cisco proprietary | Active, standby | Version 2 supports IPv6 |
| VRRP | Open (RFC 9568) | Active, backup | Multi-vendor, IP protocol 112 |
| GLBP | Cisco proprietary | Active virtual gateway plus forwarders | Load-balances by giving different virtual MACs |

Priority decides the active router (higher wins, default 100). **Preemption** lets a higher-priority router take the role back after recovery. Hosts keep the same gateway IP and MAC, so their ARP caches stay valid.

### Other redundancy and path tools

- **Multiple default routes** with different AD for a primary and secondary ISP.
- **Link aggregation** for redundant links between switches.
- **IP SLA or tracking** removes a static route when a remote target stops answering, so a floating route can take over (the link may be "up" while the ISP is dead).
- **BFD** (RFC 5880) detects failures in milliseconds and tells routing protocols.

## Prevent asymmetric routing and black-holed return paths

The engineer configures VRRP on both branch routers with virtual IP `192.168.10.1`. The real interface addresses become `.2` and `.3`.

```
R1(config)# interface GigabitEthernet0/1
R1(config-if)# ip address 192.168.10.2 255.255.255.0
R1(config-if)# vrrp 10 ip 192.168.10.1
R1(config-if)# vrrp 10 priority 110
R2(config)# interface GigabitEthernet0/1
R2(config-if)# ip address 192.168.10.3 255.255.255.0
R2(config-if)# vrrp 10 ip 192.168.10.1
```

Verification:

```
R1# show vrrp brief
Interface   Grp Pri Time Own Pre State   Master addr     Group addr
Gi0/1       10  110 3570      Y   Master  192.168.10.2    192.168.10.1
R2# show vrrp brief
Gi0/1       10  100 3609      Y   Backup  192.168.10.2    192.168.10.1
```

When R1 loses power, R2 stops receiving advertisements, waits about three times the advertisement interval and becomes master. On a PC the failover is almost invisible:

```
C:\> arp -a 192.168.10.1
  192.168.10.1   00-00-5e-00-01-0a   dynamic
```

The MAC `00-00-5e-00-01-0a` is the IPv4 VRRP virtual MAC for group 10. Clients keep the virtual gateway while the backup becomes active. Traffic can be interrupted during failure detection and the transition. Measure that interval and check whether existing NAT sessions survive.

The NAT configuration is copied to R2 as well, and a tracked static route is used for the ISP link:

```
ip sla 1
 icmp-echo 198.51.100.1 source-interface GigabitEthernet0/0
 frequency 5
ip sla schedule 1 life forever start-time now
track 1 ip sla 1 reachability
ip route 0.0.0.0 0.0.0.0 198.51.100.1 track 1
ip route 0.0.0.0 0.0.0.0 203.0.113.1 250
```

If the ISP's next hop stops answering pings for the configured period, the tracked route is withdrawn and the AD 250 route through the second ISP is installed. Remember that NAT must exist on both uplinks and both routers, because translations are not shared unless a stateful NAT feature is configured. Existing sessions break at failover, new ones work.

### FHRP at a glance

| Question | Answer |
|---|---|
| What do hosts use as gateway? | The virtual IP |
| Who answers ARP for it? | The active or master router |
| What triggers failover? | Missing Hello or advertisement messages, or tracked object failure |
| How to prefer one router? | Higher priority, with preemption |

Match HSRP/VRRP timers and tracking objects to real upstream reachability; otherwise a standby router can miss that its ISP uplink dropped while the LAN interface stayed up. During scheduled failover tests, verify that active NAT translation tables rebuild cleanly on the newly promoted router and that return packets exit and re-enter through symmetric paths without triggering stateful firewall drops.

### Verify failover as a whole path, not only a gateway state

During the branch test, the engineer records the active and standby roles before the change, then checks them again after the upstream probe fails. On IOS, `show standby brief` or `show vrrp brief` identifies the gateway owner; `show track` and `show ip route 0.0.0.0` show whether the tracked upstream path and default route changed as expected. A router may still report an active FHRP state when its LAN interface is up but the provider path is down, so track a real upstream condition and configure the platform’s supported priority decrement or route withdrawal. Test that in a scheduled window rather than relying on a cable pull during business hours. From a test client, verify DNS and an approved external application, then inspect `show ip nat translations` to confirm new sessions use the promoted router's translation policy. Existing PAT sessions may reset unless the platform has configured and validated stateful translation synchronization. Check return traffic and firewall state as well: a working outbound request with a failed reply can indicate an asymmetric route. Record outage duration, state transitions, failed and successful test flows, and rollback conditions. If the standby takes over but cannot forward, keep the old path isolated until the return route and NAT policy are corrected.

:::predict What is the primary goal of first-hop redundancy protocols such as HSRP and VRRP?
They share a virtual default gateway IP across two or more routers so endpoints keep forwarding without reconfiguration if the active router fails.
:::

:::warning Avoid forgetting return routes or NAT rules on the standby router
- **Pointing hosts at a physical router address.** Use the virtual IP, or failover will not help.
- **No preemption or tracking.** The router with the dead uplink can stay active and black-hole traffic.
- **Forgetting NAT on the standby.** Failover works but Internet access still fails.
- **Assuming NAT sessions survive failover.** Without state synchronization they reset.
- **Priority ties.** The router with the highest interface IP address wins, which may not be what you intended.
- **Mixing HSRP and VRRP.** They do not interoperate. Use VRRP across vendors.
:::

:::exam-lens Troubleshoot FHRP state transitions, preemption, and NAT behavior
- Apply the order of longest prefix, administrative distance and metric.
- Describe how a first hop redundancy protocol keeps a default gateway available.
- Distinguish HSRP, VRRP and GLBP and their terminology.
- Read a simple NAT configuration and identify inside local and inside global addresses.
- Describe the purpose of tracking and BFD.

Key takeaways:

- A router picks the most specific prefix first, then the lowest AD, then the lowest metric.
- NAT overload maps many inside hosts to one public address using ports.
- FHRPs share a virtual IP and MAC between routers so a gateway failure does not strand hosts.
- VRRP is the open standard, and HSRP and GLBP are Cisco protocols.
- Tracking and BFD make failover react to real path problems quickly.
:::
