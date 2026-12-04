---
id: jn-l-4.2b
exam: jncia-junos
exam_version: "Junos OS 21.2"
objective_ids: [jn-4.2]
lang: en
title: "Lab: configuring and verifying interfaces, units, VLAN tagging and loopback addresses"
summary: "Hands-on interface work: IPv4 and IPv6 addresses on units, more than one address per unit, 802.1Q subinterfaces with vlan-tagging, a loopback address, disabling a port, and the show commands that prove each step."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/interfaces-fundamentals/topics/topic-map/logical-interfaces.html
    title: "Logical interfaces (Juniper documentation)"
    checked: 2026-11-24
    expect: ["unit"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/interfaces-fundamentals/topics/topic-map/device-interfaces.html
    title: "Device interfaces (Juniper documentation)"
    checked: 2026-11-24
    expect: ["ge-"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/interfaces-fundamentals/topics/topic-map/monitoring-interfaces.html
    title: "Monitoring interfaces (Juniper documentation)"
    checked: 2026-11-24
    expect: ["interface"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A campus router, `cr-2`, gets a new trunk to a building distribution switch. The ticket says: "Carry VLAN 110 (staff, 10.110.0.0/24) and VLAN 120 (printers, 10.120.0.0/24) on ge-0/0/4 as tagged subinterfaces. Add IPv6 to the staff VLAN. Give the router a loopback address for OSPF and management. Shut ge-0/0/7, which faces a decommissioned lab, but keep its settings." The engineer must do it in one change window and attach proof that each part works.

## What you need to know

### Units and families recap

A Junos interface carries traffic through **logical units**. Each unit has one or more protocol **families**:

- `family inet`: IPv4 addresses and IPv4 filters;
- `family inet6`: IPv6 addresses and IPv6 filters;
- `family mpls`, `family iso`: for MPLS and IS-IS;
- `family ethernet-switching`: Layer 2 switching on switch platforms.

A single unit can carry both `inet` and `inet6`. A unit can also hold more than one address in the same family, for example during a renumbering.

### VLAN tagging on a routed interface

To carry several VLANs on one physical port as separate Layer 3 subinterfaces:

1. Enable 802.1Q on the physical interface with `vlan-tagging`.
2. Create a unit per VLAN and give it a `vlan-id`.
3. Put the family and address on each unit.

The unit number does not have to match the VLAN ID, but making them equal (`unit 110 vlan-id 110`) keeps the configuration readable. On switches with `family ethernet-switching`, VLANs are usually handled differently, with VLAN names and `irb` interfaces. That model is outside this lab.

### The loopback interface

`lo0` is always up as long as the device runs. An address on `lo0.0`, usually a /32 for IPv4 and /128 for IPv6, gives the device a stable identity that does not depend on any physical link. OSPF and BGP often use it as the router ID and as the source of sessions.

### Disable, deactivate or delete

| Action | Statement | Result |
|---|---|---|
| Disable | `set interfaces ge-0/0/7 disable` | Port administratively down; configuration stays active |
| Deactivate | `deactivate interfaces ge-0/0/7` | Configuration marked inactive and ignored; port returns to default behavior |
| Delete | `delete interfaces ge-0/0/7` | Configuration removed |

The ticket asks to "shut" the port and keep its settings, which is `disable`.

### Reading interface status

`show interfaces terse` prints one line per physical and logical interface with **Admin** and **Link** columns. Admin `down` means you disabled it. Admin `up` with Link `down` means a physical problem: cable, optic, far end shut. Other levels of detail are `brief`, `detail` and `extensive`; `extensive` includes error counters.

### Families and the commit check

Junos checks that an address matches its family when you commit. An IPv6 address under `family inet` or an IPv4 address under `family inet6` is rejected. A unit with a family but no address is allowed, and is common for families like `mpls` or `iso`, which only need to be enabled on the interface. If a unit should carry IPv4 and IPv6, list both families on the same unit rather than creating a second unit for the same VLAN.

### Descriptions as documentation

Every interface and unit in this lab has a description. During an outage, `show interfaces descriptions` is often the fastest way to find the port that faces a building or a provider, and the description is also visible to SNMP monitoring tools. Many teams add the circuit ID or ticket number to the description, so the next engineer can trace the link without opening a spreadsheet.

## How it works in practice

### The change

```text
[edit interfaces]
user@cr-2# set ge-0/0/4 description "trunk to bldg-C dist-1"
user@cr-2# set ge-0/0/4 vlan-tagging
user@cr-2# set ge-0/0/4 unit 110 description "staff"
user@cr-2# set ge-0/0/4 unit 110 vlan-id 110
user@cr-2# set ge-0/0/4 unit 110 family inet address 10.110.0.1/24
user@cr-2# set ge-0/0/4 unit 110 family inet6 address 2001:db8:110::1/64
user@cr-2# set ge-0/0/4 unit 120 description "printers"
user@cr-2# set ge-0/0/4 unit 120 vlan-id 120
user@cr-2# set ge-0/0/4 unit 120 family inet address 10.120.0.1/24
user@cr-2# set lo0 unit 0 family inet address 10.255.0.2/32
user@cr-2# set lo0 unit 0 family inet6 address 2001:db8:255::2/128
user@cr-2# set ge-0/0/7 disable
user@cr-2# top
user@cr-2# show interfaces ge-0/0/4
description "trunk to bldg-C dist-1";
vlan-tagging;
unit 110 {
    description staff;
    vlan-id 110;
    family inet {
        address 10.110.0.1/24;
    }
    family inet6 {
        address 2001:db8:110::1/64;
    }
}
unit 120 {
    description printers;
    vlan-id 120;
    family inet {
        address 10.120.0.1/24;
    }
}
user@cr-2# commit confirmed 10 comment "CHG-4120 bldg-C trunk"
```

### The proof for the ticket

```text
user@cr-2> show interfaces terse | match "ge-0/0/4|ge-0/0/7|lo0"
ge-0/0/4                up    up
ge-0/0/4.110            up    up   inet     10.110.0.1/24
                                   inet6    2001:db8:110::1/64
                                            fe80::5668:a3ff:fe12:3404/64
ge-0/0/4.120            up    up   inet     10.120.0.1/24
ge-0/0/7                down  down
lo0                     up    up
lo0.0                   up    up   inet     10.255.0.2
                                   inet6    2001:db8:255::2

user@cr-2> show interfaces descriptions
user@cr-2> ping 10.110.0.20 count 3
user@cr-2> ping inet6 2001:db8:110::20 count 3
```

The `fe80::` line is the IPv6 link-local address, created automatically on every IPv6-enabled unit. `ge-0/0/7` shows Admin `down`, proving the disable worked. After the tests pass, the engineer confirms with `commit` and saves the output to the ticket with `| save`.

### If a VLAN does not come up

Check that the switch side tags the same VLAN IDs on the trunk. A unit with a `vlan-id` that the other side does not send stays up in `terse` but has no traffic and no ARP entries. `show arp interface ge-0/0/4.110` shows whether hosts on that VLAN answer.

## Common pitfalls

- **Adding units with `vlan-id` but no `vlan-tagging`.** The commit fails, because the physical interface must enable tagging first.
- **Putting the address on the physical interface.** Addresses always go on a unit.
- **Using `deactivate` when the port should be shut but kept.** Deactivated configuration is ignored entirely; `disable` is the explicit shutdown.
- **Giving the loopback a /24.** Use /32 (IPv4) and /128 (IPv6) for a device identity address.
- **Reading Admin up, Link down as a configuration problem.** It is usually physical or on the far end.
- **Forgetting that IPv6 creates a link-local address.** It is normal, and routing protocols use it as the next hop.

## Exam focus

- Configure IPv4 and IPv6 addresses on interface units with correct syntax.
- Configure 802.1Q subinterfaces with `vlan-tagging` and `vlan-id`.
- Choose between `disable`, `deactivate` and `delete` for an interface.
- Interpret Admin and Link status in `show interfaces terse`.
- Configure and explain a loopback address.

## Summary

- Units carry families; one unit can hold both `inet` and `inet6` and several addresses.
- `vlan-tagging` on the interface plus `vlan-id` per unit creates tagged subinterfaces.
- `lo0` addresses (/32, /128) give the device a stable identity for routing and management.
- `disable` shuts a port but keeps its configuration active; `deactivate` ignores it; `delete` removes it.
- `show interfaces terse` shows Admin and Link status per physical and logical interface.
- Prove each part of a change with show and ping output saved to the ticket.
