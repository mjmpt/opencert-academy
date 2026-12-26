---
id: jsec-l-027
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-ha-2
lang: en
title: Validate chassis cluster prerequisites before a maintenance window
summary: Compare cluster members, links, licenses, and interface requirements before forming an SRX chassis
  cluster.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/junos/chassis-cluster-security-devices/topics/concept/chassis-cluster-formation-understanding.html
  title: Preparing Your Equipment for Chassis Cluster Formation (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - Both the devices must be running the same Junos OS version
  - licenses are unique to each device
- url: https://www.juniper.net/documentation/us/en/software/junos/chassis-cluster-security-devices/topics/topic-map/configure-chassis-cluster.html
  title: Prepare for Chassis Cluster Formation (Juniper Networks)
  checked: '2026-12-13'
  expect:
  - same Junos OS version
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional healthcare provider plans to replace its standalone perimeter firewall with an SRX chassis cluster during a Saturday change window. The proposed peer has a different Junos release and one fewer licensed security feature. The network team must catch compatibility gaps before connecting control links or moving production traffic.
:::

## What you need to know

### A cluster is a supported pair, not just two firewalls

Chassis clustering combines two supported firewalls of the same kind so they operate as one system for network node redundancy. The pair must meet the platform and release requirements published for the specific model. Do not infer support from the fact that both units have the SRX name. Check the exact product model and Junos release in Juniper Feature Explorer and the platform guidance for chassis cluster formation.

The software version must match across members. Version alignment matters because the devices exchange control information and synchronize state. A release mismatch can prevent formation or cause behavior that is difficult to diagnose. Record the output of `show version` from each unit before the change. Compare the release string, platform, and installed packages using the vendor's platform-specific process.

Hardware parity is also model dependent. For applicable SRX platforms, service processing cards, network processing cards, and input/output cards must use matching types and corresponding slot positions. Some branch devices allow differing physical module layouts even though the chassis models match. Treat the platform-specific table as authoritative. `show chassis hardware` gives the inventory needed for the comparison.

Licensing is per device. A license installed on one member is not shared with its peer. Juniper notes that both members should have the same features enabled and the same license keys installed. An unequal license set can leave a licensed feature unavailable after failover or interfere with configuration synchronization. Include licensing in the compatibility review, rather than assuming a shared cluster identity makes licensing common.

### Control and fabric links serve different purposes

The control connection carries cluster control-plane communication. It supports synchronization of configuration and kernel state. The fabric connection joins the data planes and supports cross-node flow processing and session redundancy. Both are part of the design, but they solve different problems. A healthy control link does not replace a failed fabric link, and a fabric link does not carry the cluster's control function.

Use the platform documentation to select physical ports. Juniper's preparation workflow says that on most firewalls, the fabric interfaces must be supported Ethernet interfaces of the same stated speed class. The exact available interfaces and restrictions depend on the platform. Some platforms support dual fabric links. If using the dual-link feature, connect both interface pairs as documented. A second cable in an unsupported port is not a valid resilience design.

The control and fabric paths should be treated as change dependencies. Confirm cabling, optics, port mapping, and switch dependencies before enabling cluster mode. A wrong connection can interrupt the current standalone service or prevent cluster formation. For a production change, label both ends and document which member and port each cable reaches.

### Decide whether the target is ready

Build a comparison record for each candidate pair. Include chassis model, Junos release, card inventory where applicable, license set, intended control ports, fabric ports, and management access. Mark each item as matching, platform exception confirmed, or unresolved. An unresolved requirement is a stop condition for the change window.

Readiness includes operational access. The formation workflow uses console access while assigning node and cluster identities and rebooting devices. Keep a direct console route for both members, especially while the second device is introduced. An out-of-band management path reduces the chance that a mistaken interface conversion removes the only access route.

| Review item | What to compare | Why it matters |
|---|---|---|
| Platform | Exact supported firewall model and cluster capability | Similar product names do not prove feature support |
| Software | Junos OS release on both members | Juniper requires the same version |
| Hardware | Applicable card types and positions | Platform rules can require matching inventory |
| Licensing | Feature set and license keys per device | Licenses are not shared across members |
| Control link | Correct supported control ports and path | Carries cluster coordination and synchronization |
| Fabric link | Correct supported data ports and path | Carries cross-node flow and session functions |

## How it works in practice

For the healthcare provider, the engineer opens a change record and gathers evidence before touching cables. The first check is the exact platform and Junos release on each firewall. The next check is the hardware inventory and licenses, followed by the physical link plan. Use read-only operational commands to collect the inventory:

```text
show version
show chassis hardware
```

Save the output under the change record with the device serial numbers. Compare the release strings character by character. For a platform with matching card requirements, compare each relevant card's type and slot. If a hardware difference appears, resolve it against the model-specific documentation instead of assuming it is harmless.

Then verify licenses independently on both devices using the supported license display commands for the Junos release. Record which features are enabled and whether each expected key is installed. Do not paste license keys into a broadly accessible ticket. Record status and license identifiers according to the organization's secret-handling policy.

Create a link worksheet. Name each control and fabric interface at both ends, identify any intermediate patch panel or switch, and verify transceiver compatibility. The link worksheet should distinguish the control path from the fabric path. If dual fabric is planned, list both pairs separately. Ask a second engineer to trace the patching before the window.

The resulting go/no-go review might look like this:

```text
Node 0 and node 1 model: same supported SRX model
Junos release: matching on both nodes
Applicable card types and positions: verified against platform guide
Required licenses: enabled on both devices
Control path: mapped, console access tested
Fabric path: mapped, interface support verified
Open blockers: none
```

This record is not a substitute for testing. It establishes that the documented prerequisites have been checked. During the window, follow the current cluster formation procedure in order. Connect and initialize the first node, assign its cluster and node identity, then prepare the second node with the same cluster ID and its unique node ID. Follow the platform's stated power and cabling sequence. Do not improvise around the workflow if the live device behavior differs from the plan.

After formation, verify status before moving traffic. Confirm that the nodes appear as node 0 and node 1, check cluster status, and validate the expected control and fabric interfaces. The review objective concerns deployment requirements, so the important decision is to identify prerequisites and platform-specific exceptions before the disruptive procedure begins.

### Interpreting a mismatch

Suppose the second firewall has the correct model but runs a newer Junos release. The pair is not ready because the documentation requires the same release. Schedule an upgrade or downgrade using the supported upgrade path, then repeat the readiness comparison. Suppose instead that one unit has a different module but the platform documentation explicitly permits that arrangement. Record the exact exception and its source. A documented exception is materially different from an undocumented assumption.

If the license inventory differs, find the appropriate license for the second member before production use. Do not rely on the primary unit's license to cover a failover. If the fabric port mapping is unclear, stop and trace it. Failure to establish the data plane relationship may affect sessions even when the control relationship appears healthy.

```oca-lab
{
  "id": "jsec-cluster-readiness-review",
  "title": "Resolve cluster readiness gaps",
  "prompt": "Assess interface and platform readiness before the approved cluster change window.",
  "start": "interface_roles",
  "nodes": {
    "interface_roles": {
      "prompt": "Inventory confirms matching model and release. Node1 has a control link speed mismatch and a proposed fabric port still carries a production service. What is the correct readiness decision?",
      "choices": [
        {
          "label": "Defer formation and verify supported link requirements and an approved service move for the fabric port.",
          "verdict": "best",
          "outcome": "The pair remains unchanged until prerequisites are met.",
          "explain": "Both observations are unresolved prerequisites. Confirm the vendor requirements and service migration plan before assigning cluster roles.",
          "next": "change_window"
        },
        {
          "label": "Form the cluster and investigate link behavior after traffic has moved.",
          "verdict": "avoid",
          "outcome": "The change introduces known link and service risks.",
          "explain": "Known interface and service conflicts should be resolved before formation. Post-change troubleshooting would add avoidable impact."
        }
      ]
    },
    "change_window": {
      "prompt": "The vendor procedure confirms the link speed requirement, and the service owner approves moving the production service to a free port. What must be recorded before proceeding?",
      "choices": [
        {
          "label": "Record node mapping, control and fabric cabling, interface assignments, out-of-band access, and rollback steps against the approved topology.",
          "verdict": "best",
          "outcome": "The implementation and recovery path are reviewable.",
          "explain": "These details let the operator verify the actual pair against the supported design and recover safely if formation does not match expectations."
        },
        {
          "label": "Record only the planned start time because the device pair already has matching model numbers.",
          "verdict": "avoid",
          "outcome": "Essential implementation and recovery evidence is missing.",
          "explain": "Model matching does not document node identity, interface roles, physical links, or how to regain access during recovery."
        }
      ]
    }
  },
  "type": "branch"
}
```

:::warning Common pitfalls
- **Matching only the product family.** Compare exact supported models and platform requirements.
- **Checking only the active firewall.** Collect software, hardware, and license evidence from both members.
- **Treating licenses as cluster-wide.** Confirm required licenses independently on each device.
- **Confusing control and fabric connections.** Document their distinct roles and physical ports.
- **Assuming every platform has identical module rules.** Check the specific platform behavior before declaring a mismatch or exception.
:::

:::predict The proposed cluster pair has matching Junos releases and model numbers, but the node1 inventory lists a different control link speed and one fabric port is occupied by a production service. What must the change owner resolve before the maintenance window?
Confirm the exact model and release support requirements, the approved control and fabric interface assignments, and whether the production service can be safely moved. Matching software and chassis labels do not establish that the required links are correctly provisioned. The speed mismatch and occupied fabric port are concrete readiness gaps. Hold cluster formation until cabling, interface roles, node identity, and rollback access match the vendor procedure and the approved topology.
:::

:::exam-lens Exam focus
- Identify matching software requirements for cluster members.
- Recognize per-device licensing requirements and the effects of unequal feature sets.
- Distinguish control-plane connections from fabric data-plane connections.
- Apply platform-specific hardware and interface requirements instead of generalizing across SRX models.
:::

## Summary

- A cluster uses two supported firewalls that meet model-specific requirements.
- Juniper requires the same Junos OS version on both devices.
- Applicable card types and placements must be checked for the platform.
- Licenses remain unique to each device, so compare both feature sets.
- Control and fabric links have separate roles and must be planned separately.
- Resolve every mismatch or documented exception before the production change.
