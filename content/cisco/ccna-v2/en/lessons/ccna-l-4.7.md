---
id: ccna-l-4.7
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-4.7]
lang: en
title: "Layer 2 security: DHCP snooping, dynamic ARP inspection, storm control, RA guard and port security"
summary: "The switch features that stop rogue DHCP servers, ARP spoofing, broadcast storms, rogue IPv6 routers and unauthorized devices, how they depend on each other, and how to verify and recover from violations."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-25
  - url: https://www.juniper.net/documentation/us/en/software/junos/security-services/topics/concept/port-security-dhcp-snooping.html
    title: "DHCP snooping (Juniper documentation, vendor-neutral concepts)"
    checked: 2026-11-25
    expect: ["DHCP snooping"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/security-services/topics/example/port-security-protect-from-arp-spoofing.html
    title: "Protecting against ARP spoofing (Juniper documentation)"
    checked: 2026-11-25
    expect: ["ARP"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/security-services/topics/concept/rate-limiting-storm-control-understanding.html
    title: "Understanding storm control (Juniper documentation)"
    checked: 2026-11-25
    expect: ["storm control"]
  - url: https://www.rfc-editor.org/rfc/rfc6105
    title: "RFC 6105, IPv6 Router Advertisement Guard (IETF)"
    checked: 2026-11-25
    expect: ["Router Advertisement Guard"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/security-services/topics/concept/port-security-mac-limiting-and-mac-move-limiting.html
    title: "MAC limiting (Juniper documentation, the equivalent of port security)"
    checked: 2026-11-25
    expect: ["MAC limiting"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

In one month at a university the network team handles five incidents. A student's home router plugged into a dorm port hands out wrong addresses, and a whole floor loses access. Someone runs an ARP spoofing tool in a lab to read other students' traffic. A looped cable under a desk floods a building with broadcasts. Laptops in the library pick up a rogue IPv6 router and send traffic to it. Unknown devices appear on lecture hall ports. The security manager asks for one change plan that prevents all five, with the features in the right order so one does not break another.

## What you need to know

### Why Layer 2 needs its own protection

Switches trust what hosts send by default. Any device on an access port can answer DHCP requests, send ARP replies, advertise itself as an IPv6 router or flood the VLAN. Firewalls and ACLs at Layer 3 do not see these problems, because the traffic never leaves the VLAN. Each attack has a switch feature that stops it.

| Attack or fault | Feature |
|---|---|
| Rogue DHCP server | DHCP snooping |
| ARP spoofing (man in the middle) | Dynamic ARP inspection |
| Broadcast or multicast storm | Storm control |
| Rogue IPv6 router advertisements | RA guard |
| Unknown or too many devices on a port | Port security |

### DHCP snooping

DHCP snooping divides ports into **trusted** ports, toward real DHCP servers and uplinks, and **untrusted** ports, everything else. DHCP server messages such as Offer and Ack arriving on untrusted ports are dropped. Snooping also builds a **binding table** that records the MAC address, IP address, VLAN, port and lease time of each client. Other features use that table. A rate limit on untrusted ports stops a client from flooding DHCP requests.

By default, Cisco switches with snooping insert DHCP option 82 into client requests. Some DHCP servers drop requests that carry option 82 from an untrusted relay. If clients stop getting addresses after snooping is turned on, `no ip dhcp snooping information option` is a common fix.

### Dynamic ARP inspection

**Dynamic ARP inspection (DAI)** checks ARP packets on untrusted ports. An ARP reply that claims an IP and MAC pair not found in the DHCP snooping binding table is dropped. DAI therefore depends on DHCP snooping. Hosts with static addresses need ARP ACLs, or they will be blocked. Uplinks toward other switches and routers are set as trusted. Untrusted ports also have a default ARP rate limit, and a port that exceeds it is err-disabled.

### Storm control

Storm control measures broadcast, multicast or unknown unicast traffic on a port. Above a threshold, given as a percentage of bandwidth or a packet rate, the switch drops the excess for the rest of the interval. With `storm-control action shutdown` it err-disables the port, and with `action trap` it also sends an SNMP trap.

### RA guard

IPv6 hosts learn their default gateway and prefixes from **Router Advertisements**. A device that sends false advertisements becomes a rogue router for everyone in the VLAN. **RA guard** blocks advertisements on ports facing hosts and allows them only on ports toward real routers.

### Port security

Port security limits which MAC addresses, and how many, can use an access port. Addresses can be static, learned dynamically, or **sticky**: learned and written into the running configuration.

| Violation mode | Traffic from violating MAC | Log and counter | Port state |
|---|---|---|---|
| **Protect** | Dropped | No | Stays up |
| **Restrict** | Dropped | Yes | Stays up |
| **Shutdown** (default) | Dropped | Yes | Err-disabled |

### Basic hygiene that supports these features

The features above work best on top of simple access port hygiene. Shut down ports that are not in use and put them in an unused VLAN, so a cable plugged into an empty wall jack gives no access. Set host ports to `switchport mode access` and use `switchport nonegotiate` so they never form a trunk with a device that speaks DTP. Do not use VLAN 1 for users, and set the trunk native VLAN to a VLAN that carries no hosts. These steps cost nothing and close several easy attack paths.

## How it works in practice

The change plan applies features in dependency order: DHCP snooping first, then DAI, then the rest.

```text
! 1. DHCP snooping
ip dhcp snooping
ip dhcp snooping vlan 10,20
no ip dhcp snooping information option
interface TenGigabitEthernet1/1/1
 description Uplink to distribution
 ip dhcp snooping trust
interface range GigabitEthernet1/0/1 - 48
 ip dhcp snooping limit rate 10
!
! 2. Dynamic ARP inspection (needs the snooping table)
ip arp inspection vlan 10,20
interface TenGigabitEthernet1/1/1
 ip arp inspection trust
!
! 3. Storm control on access ports
interface range GigabitEthernet1/0/1 - 48
 storm-control broadcast level 5.00
 storm-control action trap
!
! 4. RA guard on host ports
ipv6 nd raguard policy HOSTS
 device-role host
interface range GigabitEthernet1/0/1 - 48
 ipv6 nd raguard attach-policy HOSTS
!
! 5. Port security on lecture hall ports
interface GigabitEthernet1/0/20
 switchport mode access
 switchport port-security
 switchport port-security maximum 2
 switchport port-security mac-address sticky
 switchport port-security violation restrict
```

Port security requires the port to be a static access (or trunk) port, which is why `switchport mode access` comes first.

### Verifying

```text
show ip dhcp snooping
show ip dhcp snooping binding
show ip arp inspection statistics
show storm-control
show port-security interface GigabitEthernet1/0/20
show interfaces status err-disabled
```

The binding table should list each client before DAI is turned on in a VLAN. The team checks it on a pilot switch for a day before enabling DAI everywhere, so clients with long leases are learned first.

### Recovering a port

A port shut down by port security, DAI rate limiting or storm control shows as err-disabled. After removing the cause, the engineer enters `shutdown` and then `no shutdown` on the interface, or enables automatic recovery with `errdisable recovery cause` for that cause.

## Common pitfalls

- **Turning on snooping without trusting the uplink.** Every client loses DHCP.
- **Enabling DAI before the binding table is populated**, or without ARP ACLs for static hosts.
- **Forgetting option 82 behavior** when clients stop getting addresses.
- **Applying RA guard to router-facing ports**, which blocks the real router.
- **Expecting port security on a dynamic port.** Set the port mode first.

## Exam focus

- Match each Layer 2 attack to the feature that prevents it.
- Explain trusted and untrusted ports and the DHCP snooping binding table.
- Know that DAI depends on DHCP snooping.
- Configure port security with maximum addresses, sticky learning and violation modes.
- Verify features and recover err-disabled ports.

## Summary

- DHCP snooping blocks rogue DHCP servers and builds the binding table.
- DAI uses the binding table to drop forged ARP packets.
- Storm control limits broadcast, multicast and unknown unicast floods.
- RA guard stops rogue IPv6 router advertisements on host ports.
- Port security limits MAC addresses per port; the default violation mode err-disables the port.
