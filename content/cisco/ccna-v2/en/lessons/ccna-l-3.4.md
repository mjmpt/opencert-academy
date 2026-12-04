---
id: ccna-l-3.4
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-3.4]
lang: en
title: "First hop redundancy: reading HSRP and VRRP status"
summary: "How a virtual gateway keeps hosts connected when a router fails, how HSRP and VRRP elect a forwarding router, and how to interpret active, standby, master and backup states in show output."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-24
  - url: https://www.rfc-editor.org/rfc/rfc2281
    title: "RFC 2281, Cisco Hot Standby Router Protocol (IETF, informational)"
    checked: 2026-11-24
    expect: ["Hot Standby Router Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc9568
    title: "RFC 9568, Virtual Router Redundancy Protocol Version 3 (IETF)"
    checked: 2026-11-24
    expect: ["Virtual Router Redundancy Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A hospital VLAN has two distribution switches, DS1 and DS2, both able to route. All PCs use 10.10.10.1 as their default gateway. During last night's change window DS1 rebooted for a software update, and the clinical staff noticed nothing, because DS2 took over. This morning a second building, which runs VRRP on a pair of routers from another vendor, reports that both routers claim to be forwarding. The network manager asks you to read the status output from both sites, explain what happened at each, and say what is wrong in the second building.

## What you need to know

### The problem FHRPs solve

A host has one default gateway address, set by DHCP or by hand. If that router fails, the host cannot leave its subnet, even if a second router sits on the same VLAN. A **first hop redundancy protocol (FHRP)** lets two or more routers share a **virtual IP address** and a **virtual MAC address**. One router forwards traffic sent to the virtual address. If it fails, another takes over the same addresses. Hosts keep the same gateway setting and the same ARP entry, so the failover is invisible to them.

### HSRP

The **Hot Standby Router Protocol (HSRP)** is a Cisco protocol, documented in an informational RFC.

| Item | HSRP behavior |
|---|---|
| Roles | **Active** forwards; **Standby** takes over; others **Listen** |
| Election | Highest priority (default 100), then highest interface IP address |
| Preemption | **Off** by default; a recovered higher-priority router does not take back the Active role unless preempt is configured |
| Timers | Hello 3 seconds, hold 10 seconds by default |
| Versions | HSRPv1 for IPv4; HSRPv2 adds a larger group range and IPv6 support |
| Virtual MAC | v1: `0000.0c07.acXX`; v2: `0000.0c9f.fXXX` (XX or XXX is the group number in hex) |

A typical interface configuration on DS1:

```text
interface Vlan10
 ip address 10.10.10.2 255.255.255.0
 standby version 2
 standby 1 ip 10.10.10.1
 standby 1 priority 110
 standby 1 preempt
```

DS2 has the same group and virtual IP, its own real address 10.10.10.3, and the default priority 100.

### VRRP

The **Virtual Router Redundancy Protocol (VRRP)** is an IETF standard. VRRP version 3 supports IPv4 and IPv6.

| Item | VRRP behavior |
|---|---|
| Roles | **Master** forwards; **Backup** takes over |
| Election | Highest priority (default 100); the router that owns the virtual IP as its real address uses priority 255 |
| Preemption | **On** by default |
| Advertisements | Sent by the master, every second by default |
| Virtual MAC | IPv4: `0000.5e00.01XX`, where XX is the virtual router ID |

### HSRP and VRRP compared

| | HSRP | VRRP |
|---|---|---|
| Standard | Cisco | IETF open standard |
| Forwarding role | Active | Master |
| Waiting role | Standby | Backup |
| Default priority | 100 | 100 |
| Preemption default | Off | On |
| Virtual IP may equal a real IP | No | Yes (the owner) |

### Load sharing between groups

One group has only one forwarding router. To use both routers, configure two groups on different VLANs, with DS1 Active for VLAN 10 and DS2 Active for VLAN 20. Each router backs up the other.

### Tracking

Both protocols can lower a router's priority when an uplink fails, so the other router becomes the forwarder. Tracking only works as intended if preemption is on, so the router with the now-higher priority takes over.

## How it works in practice

### Reading HSRP status in the hospital

```text
DS1# show standby brief
                     P indicates configured to preempt.
Interface   Grp  Pri P State   Active          Standby         Virtual IP
Vl10        1    110 P Active  local           10.10.10.3      10.10.10.1
```

Read across the line: group 1 on VLAN 10, priority 110, preempt configured, state Active. "local" in the Active column means DS1 itself. DS2 at 10.10.10.3 is Standby. The virtual IP is 10.10.10.1.

What happened last night, in order:

```text
22:01  DS1 reloads. DS2 misses hellos for 10 seconds (hold time).
22:01  DS2 becomes Active for 10.10.10.1. PCs keep the same gateway MAC.
22:09  DS1 returns with priority 110 and preempt.
22:09  DS1 takes the Active role back; DS2 returns to Standby.
```

Without `standby 1 preempt` on DS1, DS2 would have stayed Active after DS1 returned. That would also work, but the design expects DS1 to forward VLAN 10.

### Detailed HSRP output

```text
DS1# show standby Vlan10
Vlan10 - Group 1 (version 2)
  State is Active
  Virtual IP address is 10.10.10.1
  Active virtual MAC address is 0000.0c9f.f001
  Hello time 3 sec, hold time 10 sec
  Preemption enabled
  Active router is local
  Standby router is 10.10.10.3, priority 100
  Priority 110 (configured 110)
```

The virtual MAC ends in 001, the group number in hex, which matches HSRP version 2.

### Reading VRRP status in the second building

```text
R1# show vrrp brief
Interface  Grp  Pri  Time  Own Pre State   Master addr  Group addr
Gi0/0/1    10   120  3531       Y  Master  10.20.0.2    10.20.0.1

R2# show vrrp brief
Interface  Grp  Pri  Time  Own Pre State   Master addr  Group addr
Gi0/0/1    11   100  3609       Y  Master  10.20.0.3    10.20.0.1
```

Both routers are Master for the same virtual address, but R1 uses group 10 and R2 uses group 11. They are in different VRRP groups, so each thinks it is alone. The fix is to put both in the same group number. Other causes of two forwarders are an ACL or a VLAN mismatch that blocks the advertisements. Exact VRRP configuration syntax differs between IOS and IOS XE releases, so check the platform guide when you change it.

## Common pitfalls

- **Assuming HSRP preempts by default.** It does not; configure preempt where a router should reclaim the role.
- **Assuming VRRP does not preempt.** It does by default.
- **Two Active or two Master routers.** Hellos or advertisements are not being received: check group number, VLAN and ACLs.
- **Mismatched virtual IPs between peers.** Each router then serves a different gateway.
- **Tracking without preempt.** The priority drops, but no takeover happens.

## Exam focus

- Explain why hosts need an FHRP and what the virtual IP and MAC do.
- Interpret `show standby` and `show vrrp` output: state, priority, preemption, active and standby addresses.
- Compare HSRP (Active/Standby, preempt off) and VRRP (Master/Backup, preempt on).
- Predict the forwarding router after a failure and after recovery.
- Diagnose two forwarders as a communication or configuration mismatch.

## Summary

- An FHRP gives hosts one virtual gateway shared by several routers.
- HSRP uses Active and Standby roles and does not preempt unless configured.
- VRRP uses Master and Backup roles and preempts by default.
- Highest priority wins, default 100, with the interface address as a tie-breaker in HSRP.
- Two forwarders for one virtual IP mean the routers cannot hear each other or are in different groups.
