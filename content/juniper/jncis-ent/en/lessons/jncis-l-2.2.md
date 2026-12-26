---
id: jncis-l-2.2
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-2.2]
lang: en
title: "Configuring and monitoring RSTP: root control, edge ports, and costs"
summary: "Configure RSTP on Junos switches, control root election with priority and cost, mark edge ports, and monitor with spanning tree commands."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/stp-l2/topics/topic-map/spanning-tree-configuring-rstp.html
    title: "Configuring RSTP (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Rapid Spanning Tree Protocol"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/stp-l2/topics/topic-map/spanning-tree-instances-interfaces.html
    title: "Spanning Tree Instances and Interfaces (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Spanning Tree"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
After a failure moved the root bridge to a closet switch and traffic took a slow path, the team must pin the root to the distribution pair, mark server and PC ports as edge ports, and prove the new tree. The ticket also covers a port that keeps receiving BPDUs from an illicit switch, so root protection enters the plan.
:::

## What you need to know

### Core ideas for this ticket

**Root control by priority**: Bridge priority is set in increments of 4096, from 0 to 61440, under the rstp hierarchy. Lowering the distribution switches to 4096 and leaving access switches at the default 32768 makes the intended root win deterministically instead of depending on MAC addresses. Priority is the steering wheel for root election.

**Interface cost**: Port cost feeds root port selection and can be set per interface. Raising cost on a slow uplink pushes the tree away from it, while lowering cost on a fast link attracts the root port. Default cost follows link speed unless configured. Cost steers which port faces the root.

**Edge ports**: An edge port faces an end device, forwards immediately, and does not expect BPDUs. If a BPDU arrives, the port becomes a normal port again. Junos auto detects edge ports by absence of BPDUs, and manual edge configuration removes the detection wait for known hosts. Edge means host facing; BPDU arrival revokes it.

### How the pieces fit together

**Root protection**: Root protection on a designated port blocks the port if a superior BPDU arrives, keeping an attached switch from claiming root downstream. It suits ports facing access switches that must never become root, and the port state shows the protection when it triggers. Root protect guards the designated side against takeover.

**Monitoring commands**: show spanning-tree bridge shows root and priority, show spanning-tree interface shows role and state per port, and show spanning-tree statistics shows topology change counts. Together they prove the intended tree and expose flapping ports. Three commands prove root, roles, and stability.

**BPDU guard behaviour**: Some designs block an edge port that receives a BPDU, treating it as a configuration violation. Junos edge ports transition to non edge on BPDU receipt, and bpdu-block-on-edge changes that reaction under rstp. Match the reaction to policy before enabling either. Guard reactions differ; read the setting, not the label.

### Reading output and choosing safely

Prove root control the way an auditor would, from the bridge view outward. After priority and cost changes commit, show spanning-tree bridge should report the intended root ID and this switch in its expected role. Then read one interface in detail for the port that faces the root: role root, state forwarding, and the expected path cost. Then read an edge port: role edge, state forwarding immediately after link up. If the root is still the closet switch, the priority change landed on the wrong device or a lower priority exists elsewhere. If the root port cost did not move the tree, the alternate uplink has equal or lower cost through another segment. If a host port waits before forwarding, it is not edge or it received a BPDU and lost edge status. Root protection adds one more proof: a superior BPDU on the protected designated port moves it to a prevented state instead of re-rooting the tree. Record priority, cost, role, and state in the ticket after each step, because exam options swap exactly those four fields.

Cost changes deserve the same before and after discipline as priority changes, because both move the tree without renaming it. After raising cost on a slow uplink, confirm on the access switch that the former root port is now alternate or discarding and that the fast uplink is root and forwarding. After marking a port edge, confirm immediate forwarding on link up and confirm that a test BPDU from a lab bridge revokes the status in the stage environment, not on production ports. Root protection proofs need a lab or maintenance window for the same reason: the triggered state is the success condition, and clearing it manually after removing the cause is part of the procedure record. Those proofs turn four statements into an auditable design.

Apply the distinctions in this order. Priority is the steering wheel for root election. Cost steers which port faces the root. Edge means host facing; BPDU arrival revokes it. Root protect guards the designated side against takeover. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Claim root with priority 4096, raise cost on one uplink, mark a host port as edge, protect the uplink facing access switches, then verify both views.

```text
set protocols rstp bridge-priority 4096
set protocols rstp interface ge-0/0/1 cost 2000
set protocols rstp interface ge-0/0/10 edge
set protocols rstp interface xe-0/0/0 root-protection
show spanning-tree bridge
show spanning-tree interface ge-0/0/10 detail
```

Priority 4096 on the distribution switch wins root election against default 32768 bridges, so root ports everywhere point toward the intended core. The cost change on ge-0/0/1 makes an alternate path less attractive for root port selection, which matters when two uplinks reach the same root. Marking ge-0/0/10 as edge forwards host traffic immediately and skips listening delays after link events. Root protection on xe-0/0/0 discards the port if a superior BPDU claims a better root beyond it, preventing an access switch takeover. Verification reads the bridge view for the root ID and the interface detail for role and state, confirming the edge port forwards and the protected port is designated. In the incident ticket, that evidence explains both the slow path fix and the illicit switch block without extra changes.

### Comparison

| Control | Statement location | Effect |
|---|---|---|
| Bridge priority | protocols rstp | Chooses root bridge |
| Interface cost | rstp interface | Chooses root port |
| Edge | rstp interface edge | Immediate forwarding to hosts |
| Root protect | rstp interface root-protection | Blocks superior BPDU takeover |

:::warning Common pitfalls
- **Setting priority in non multiples of 4096.** Junos accepts only 4096 increments and rejects other values.
- **Marking switch to switch links as edge.** Loops can form before BPDUs revoke the status.
- **Using cost to pick the root bridge.** Cost chooses ports; bridge priority chooses the root.
- **Enabling root protection on root ports.** Protection belongs on designated ports facing downstream switches.
- **Skipping the topology change counter.** Repeated changes signal a flapping link, not a stable tree.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Priority is the steering wheel for root election.
- Use the evidence field that proves the step you changed: Edge means host facing; BPDU arrival revokes it.
- Reject options that fix the wrong layer when the output points here: Root protect guards the designated side against takeover.
- Sequence observation, one change, commit, and fresh verification: Guard reactions differ; read the setting, not the label.
:::

:::predict On the access switch, the intended root remains reachable, but `show spanning-tree bridge` names a closet switch as root; the uplink is forwarding and its cost is lower than the distribution path. Which evidence should guide the first correction?
Compare the active bridge priorities and path costs on the relevant VLAN before changing port state. The closet can win because its bridge ID is preferred, while a lower-cost path can also explain the selection when priorities are equal. Confirm the root and root port from spanning-tree operational output, then adjust the intended root priority or the path cost that the measured topology identifies. Edge-port settings do not elect the root.
:::

## Summary

- Root control by priority: Priority is the steering wheel for root election.
- Interface cost: Cost steers which port faces the root.
- Edge ports: Edge means host facing; BPDU arrival revokes it.
- Root protection: Root protect guards the designated side against takeover.
- Monitoring commands: Three commands prove root, roles, and stability.
- BPDU guard behaviour: Guard reactions differ; read the setting, not the label.
