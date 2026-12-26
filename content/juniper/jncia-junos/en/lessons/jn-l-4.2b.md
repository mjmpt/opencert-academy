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

:::brief Scenario
A campus router, `cr-2`, gets a new trunk to a building distribution switch. The ticket says: "Carry VLAN 110 (staff, 10.110.0.0/24) and VLAN 120 (printers, 10.120.0.0/24) on ge-0/0/4 as tagged subinterfaces. Add IPv6 to the staff VLAN. Give the router a loopback address for OSPF and management. Shut ge-0/0/7, which faces a decommissioned lab, but keep its settings." The engineer must do it in one change window and attach proof that each part works.
:::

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

### Distinguish configuration state from forwarding evidence

The interface output gives several different clues. A physical interface that is `Admin up` and `Link up` has an enabled local configuration and a detected physical connection. The logical unit line shows whether the configured family and address are present. Those facts do not prove that the far end is tagging the same VLAN or that a host is responding. If VLAN 110 appears in `show interfaces terse` but the expected host is absent from `show arp interface ge-0/0/4.110`, inspect both ends of the trunk and compare the allowed VLAN IDs with the unit's `vlan-id`.

Keep the physical and logical changes together in review. `vlan-tagging` belongs on the physical interface, while each VLAN ID, family and address belongs on its logical unit. A `commit check` can catch unsupported combinations, but it cannot check the switch configuration on the other side. Coordinate any peer change under its own approved change record. Do not alter the local unit to match an assumption when the ticket defines which network belongs on VLAN 110 and which belongs on VLAN 120.

Use evidence from more than one command before declaring the work done. `show interfaces descriptions` helps map the interface to the building and circuit. `show interfaces terse` confirms the physical and unit states and addresses. `show arp` provides evidence that an IPv4 neighbor answered on the intended unit, while a source-specific ping tests reachability beyond the local interface. For IPv6, the link-local address is expected on an IPv6-enabled unit; its presence alone does not prove that the global address or the routed path works.

For `ge-0/0/7`, the ticket asks for an administrative shutdown while preserving its settings. `disable` expresses that intent and leaves the statements available for a later approved reactivation. Verify the Admin state after commit and record that the interface is intentionally down. A physical link-down reading on another enabled interface is a different condition and should be investigated at the cabling or far-end layer before changing configuration. Save the relevant output with the ticket so the next operator can distinguish the planned shutdown from an outage.

:::predict Evidence: unit `ge-0/0/4.110` is up with `vlan-id 110`, but its expected host is absent from ARP; the peer trunk currently allows VLAN 120 only. Which layer should be corrected first?
Answer: compare the approved VLAN plan with both trunk configurations and correct the peer allowance through its authorized change, then recheck ARP and reachability on unit 110.
:::

```oca-lab
{
  "id": "jn-l-4.2b-vlan-evidence",
  "type": "branch",
  "title": "Trace a tagged VLAN with no neighbor",
  "prompt": "Separate local interface state from evidence about the far-end trunk. Keep the approved VLAN plan as the authority.",
  "start": "local",
  "nodes": {
    "local": {
      "prompt": "`ge-0/0/4.110` is up with `vlan-id 110`, but no expected host appears in ARP. The peer trunk allows VLAN 120 only. What should the engineer do first?",
      "choices": [
        {
          "label": "Compare the approved VLAN plan with both ends and request the peer VLAN 110 allowance through its approved change.",
          "verdict": "best",
          "outcome": "The mismatch is addressed at the trunk that is not carrying the required tag.",
          "explain": "A local unit being up does not prove that the peer forwards its VLAN.",
          "next": "verify"
        },
        {
          "label": "Change the local unit to VLAN 120 so it matches the peer without checking the ticket.",
          "verdict": "avoid",
          "outcome": "Staff traffic could be mapped to the printer VLAN.",
          "explain": "The approved network purpose, not a convenient match, determines the VLAN ID."
        },
        {
          "label": "Delete unit 110 because the interface is already up.",
          "verdict": "avoid",
          "outcome": "The required staff gateway is removed while the trunk mismatch remains.",
          "explain": "An up state is not evidence that the unit is unnecessary."
        }
      ]
    },
    "verify": {
      "prompt": "After the approved peer change, VLAN 110 is allowed on both sides. Which evidence should close the ticket?",
      "choices": [
        {
          "label": "Check `show interfaces terse`, inspect ARP on `ge-0/0/4.110`, and run the approved reachability test.",
          "verdict": "best",
          "outcome": "The ticket includes interface state, neighbor evidence, and a path check.",
          "explain": "These observations answer different questions about the logical unit and forwarding."
        },
        {
          "label": "Use only `show interfaces descriptions`; the label proves the host path works.",
          "verdict": "avoid",
          "outcome": "The description identifies purpose but does not prove traffic.",
          "explain": "Use operational state and neighbor or reachability evidence."
        },
        {
          "label": "Disable the interface and report that the unit is down.",
          "verdict": "avoid",
          "outcome": "The required service is intentionally interrupted instead of verified.",
          "explain": "Do not change the service state to mask a forwarding fault."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Adding units with `vlan-id` but no `vlan-tagging`.** The commit fails, because the physical interface must enable tagging first.
- **Putting the address on the physical interface.** Addresses always go on a unit.
- **Using `deactivate` when the port should be shut but kept.** Deactivated configuration is ignored entirely; `disable` is the explicit shutdown.
- **Giving the loopback a /24.** Use /32 (IPv4) and /128 (IPv6) for a device identity address.
- **Reading Admin up, Link down as a configuration problem.** It is usually physical or on the far end.
- **Forgetting that IPv6 creates a link-local address.** It is normal, and routing protocols use it as the next hop.
:::

:::exam-lens Exam focus
- Configure IPv4 and IPv6 addresses on interface units with correct syntax.
- Configure 802.1Q subinterfaces with `vlan-tagging` and `vlan-id`.
- Choose between `disable`, `deactivate` and `delete` for an interface.
- Interpret Admin and Link status in `show interfaces terse`.
- Configure and explain a loopback address.
:::

## Summary

- Units carry families; one unit can hold both `inet` and `inet6` and several addresses.
- `vlan-tagging` on the interface plus `vlan-id` per unit creates tagged subinterfaces.
- `lo0` addresses (/32, /128) give the device a stable identity for routing and management.
- `disable` shuts a port but keeps its configuration active; `deactivate` ignores it; `delete` removes it.
- `show interfaces terse` shows Admin and Link status per physical and logical interface.
- Prove each part of a change with show and ping output saved to the ticket.
