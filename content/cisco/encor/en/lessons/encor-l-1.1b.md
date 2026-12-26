---
id: encor-l-1.1b
exam: encor
exam_version: "v1.2 (blueprint PDF footer 2025 Cisco Systems, Inc.; the Cisco exam page still titles it 'Implementing Cisco Enterprise Network Core Technologies')"
objective_ids: [encor-1.1]
lang: en
title: "High availability: redundancy, first hop protocols and SSO"
summary: "Redundancy must sit at the exact point of failure named in the stem. HSRP and VRRP keep one virtual gateway address across two routers. SSO checkpoints supervisor state so routing survives a switchover. Preempt decides whether a recovered router retakes the active role. Availability needs power, links, Layer 2 and Layer 3 chains tested together."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc5798.txt
    title: "RFC 5798, Virtual Router Redundancy Protocol for IPv6 (IETF)"
    checked: 2026-12-10
    expect: ["Virtual Router Redundancy Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc791.txt
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Internet Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
During a network review a hospital floor loses voice calls for ninety seconds when its main distribution switch reboots for a software upgrade. The access switches stay powered, the phones reconnect, yet calls drop because the default gateway and several routes vanish together. The change record shows one distribution device, one gateway address and no standby plan. The engineer must explain how redundant hardware, a first hop redundancy protocol and stateful switchover work together, and must state what each mechanism does not fix. The review board wants a design that survives a single device failure without pretending that every failure disappears.
:::

:::predict On the hospital floor, access switches remain up but one distribution reboot removes the gateway and routes for ninety seconds; which two availability layers address the evidence?
Pair distribution devices and provide a first hop redundancy protocol for the shared gateway. SSO can reduce supervisor switchover disruption on supported platforms, but it does not replace a second gateway device or diverse links.
:::

## What you need to know

### Redundancy starts with failure domains

High availability begins by naming what can fail: a cable, a line card, a power supply, a supervisor, a whole switch or the path to the next site. Redundant power supplies protect against one power failure. Stacked or paired devices protect against one chassis failure only if uplinks, gateways and configurations are also duplicated. A single device with two power supplies still owns the gateway address, the routing table and the spanning tree root, so its reboot still interrupts users. Exam stems test this layering by changing one element at a time. If the stem removes a cable and traffic moves at once, the answer is physical or link redundancy. If the stem reboots the gateway device and hosts must learn a new address, the answer relates to a first hop protocol. If the stem replaces a supervisor card and routing state must survive, the answer relates to stateful switchover. Keep the failure noun visible in your working notes. Many wrong options sound correct because they add redundancy somewhere, but not at the failure point the stem describes. The design habit that avoids the trap is to draw the failure first, then place the standby mechanism on that exact point

### First hop redundancy protocols

Hosts on a subnet need one stable gateway address even when two routers serve that subnet. First hop redundancy protocols give the subnet a virtual gateway address and a virtual MAC address shared by the active router, while a second router stands ready to take over. HSRP is the Cisco originated protocol most exam stems expect, with a priority value, a hello timer and a preempt setting that decides whether a recovered router retakes the active role. VRRP is the IETF standard counterpart with a virtual router identifier and an election based on priority and address ownership. GLBP adds load balancing across multiple forwarders so every standby router can forward some traffic. All three solve the same host problem: the host configuration never changes during a failover, because the gateway address stays constant while the device answering for that address changes. The protocol does not move user VLANs between switches, does not repair a failed access link and does not choose the best wide area path. Confusing a gateway failover with a spanning tree failover is a frequent error. Spanning tree protects Layer 2 paths between switches. A first hop protocol protects the Layer 3 next hop that hosts use to leave the subnet

### Stateful switchover and in service upgrade

Stateful switchover, usually shortened to SSO, protects routing and forwarding state when the active supervisor of a chassis fails or is replaced. The standby supervisor receives checkpoints of the routing table, ARP information and other protocol state from the active supervisor, so a switchover does not force every neighbor to relearn routes from zero. Line cards keep forwarding during the transition on platforms that support it, which shortens the interruption that users notice. SSO pairs naturally with an in service software upgrade process that upgrades the standby supervisor first, switches over, then upgrades the former active unit. The exam trap is to describe SSO as a gateway protocol. It is not. SSO moves control plane state between supervisors in one chassis or chassis pair. HSRP and VRRP move the gateway role between different Layer 3 devices. In service upgrade is a procedure that uses SSO and related features to reduce downtime during version changes. A stem that mentions supervisor, checkpoint or routing neighbors staying established points toward SSO. A stem that mentions a virtual gateway address points toward a first hop protocol. A stem that mentions two power supplies points toward hardware redundancy only

### Availability is a chain, not a feature

A highly available path needs every link in the chain to survive the same failure. Duplicated gateways do not help if both routers connect through one access switch. Duplicated core switches do not help if the firewall pair shares one power feed. Duplicated supervisors do not help if the configuration was never synchronized or the standby unit runs incompatible software. Design reviews therefore trace four chains in order: power, physical links, Layer 2 topology, Layer 3 gateway and routing state. Each chain gets its own protection mechanism and its own test. The failover test should remove the active element during a maintenance window, measure the interruption from a user perspective and confirm that routes, gateway reachability and application sessions return without manual edits. Exam questions often compress that test into one sentence such as priority 110 with preempt enabled. The underlying principle is deliberate takeover: a higher priority device that has recovered should retake the active role only when preempt is configured, otherwise the standby stays active and operators may face an unexpected second switchover later. Availability answers that name the mechanism, the trigger and the expected interruption are stronger than answers that only name a fashionable protocol

## How it works in practice

The hospital redesign pairs two distribution switches, keeps one gateway address per user VLAN and enables supervisor state synchronization on the core chassis. The checks below confirm the virtual gateway role, priority values and the state of the standby supervisor before the next upgrade window.

```text
DIST1# show standby brief
P   Primary      Standby        Preemption  Delay
 1140          10.30.10.3       10.30.10.2    enabled   None
     Group 110
       State is Active
         Priority 110
         Virtual IP 10.30.10.254
DIST2# show standby brief
P   Primary      Standby        Preemption  Delay
 1140          10.30.10.3       10.30.10.2    enabled   None
     Group 110
       State is Standby
         Priority 100
         Virtual IP 10.30.10.254
CORE# show redundancy states
        my state           = 13   standby hot
        peer state         = 8    active
CORE# show version | include Licensing|Uptime
```

The output shows one virtual gateway address, 10.30.10.254, configured on both distribution switches. DIST1 wins with priority 110 and preempt enabled, while DIST2 waits at priority 100. Hosts keep the same gateway address if DIST1 fails, because the standby router answers for the virtual address. The redundancy state output is a separate fact: standby hot means the backup supervisor holds checkpointed state and can take over control plane work quickly. Two different mechanisms are visible on two different lines, and the engineer records both in the upgrade plan instead of calling the whole design by one acronym.

During the controlled test the team shuts the active supervisor on the core and watches routing neighbors stay established while the standby becomes active. Voice registration survives because the gateway failover and the supervisor failover overlap in time but remain independent mechanisms. The after action note states the limits plainly: a double power failure, a shared fiber cut or a bad configuration pushed to both devices would still interrupt service. That honesty is the point of the exercise. High availability reduces the effect of single failures that the design explicitly covers, and the exam expects that boundary to be named rather than hidden.

### Comparison

| Mechanism | Protects against | Does not protect |
| --- | --- | --- |
| Redundant links and devices | One cable, port or chassis failure | A gateway address that exists on only one device |
| HSRP or VRRP | Failure of the active gateway router | Access switch or uplink failure below the gateway |
| SSO supervisor switchover | Active supervisor failure or replacement | Failure of the whole chassis or its power feeds |
| In service upgrade | Downtime during a planned version change | An unplanned hardware failure before the upgrade |

```oca-lab
{
  "id": "encor-11b-campus-ha-review",
  "title": "Trace the hospital gateway interruption",
  "type": "branch",
  "start": "gateway",
  "nodes": {
    "gateway": {
      "prompt": "During the floor outage, access switches stayed powered, but the distribution reboot removed the shared gateway and routes. What is the first design gap to resolve?",
      "choices": [
        {
          "label": "Enable preempt on the existing distribution device",
          "verdict": "avoid",
          "outcome": "Preempt controls role preference after recovery, not gateway survival during reboot.",
          "explain": "The device that owns the gateway is still unavailable during the observed interruption, so preempt alone changes no failover path."
        },
        {
          "label": "Add a peer distribution device and a first hop redundancy protocol for the gateway",
          "next": "switchover",
          "verdict": "best",
          "outcome": "A second gateway-capable device can own the virtual gateway after a peer failure.",
          "explain": "The ticket names loss of both gateway and routes with one chassis. Redundant power on that chassis would not remove this single-device failure domain."
        }
      ]
    },
    "switchover": {
      "prompt": "After adding the peer, a supervisor switchover still interrupts routing adjacencies. Which evidence should guide the next availability change?",
      "choices": [
        {
          "label": "Add another access switch because access devices stayed powered",
          "verdict": "avoid",
          "outcome": "Access redundancy does not preserve the supervisor state or routing process.",
          "explain": "The access layer remained available in the original event. The newly reported interruption follows a supervisor switchover, so the control plane is the relevant layer."
        },
        {
          "label": "Check platform support and configuration for SSO, then test routing and gateway behavior during a controlled switchover",
          "verdict": "best",
          "outcome": "SSO can preserve supervisor state on supported systems while the gateway peer covers chassis failure.",
          "explain": "The remaining evidence is a supervisor event on a surviving device. Verify actual platform capability and dependent protocols during the planned test."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Calling SSO a gateway protocol and expecting host gateway addresses to stay stable during a supervisor change.
- Adding a second gateway router while both routers still connect through one access switch or one powered feed.
- Enabling preempt without understanding that a recovered higher priority router will retake the active role.
- Assuming redundant power supplies alone satisfy a stem about gateway loss after a device reboot.
- Testing only the protocol state and never measuring the interruption from the user or voice phone view.
:::

:::exam-lens Exam focus
- Match a failure (cable, gateway, supervisor) to link redundancy, a first hop protocol or SSO.
- Read standby output and name the active device, priority, preempt state and virtual address.
- State what SSO preserves: routing and forwarding state between supervisors.
- Name a limit of every availability mechanism instead of claiming total protection.
:::

## Case decision lab

## Summary

- Redundancy must sit at the exact point of failure named in the stem.
- HSRP and VRRP keep one virtual gateway address across two routers.
- SSO checkpoints supervisor state so routing survives a switchover.
- Preempt decides whether a recovered router retakes the active role.
- Availability needs power, links, Layer 2 and Layer 3 chains tested together.
