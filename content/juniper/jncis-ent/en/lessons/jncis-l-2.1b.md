---
id: jncis-l-2.1b
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-2.1]
lang: en
title: "Spanning tree variants and timers: STP, RSTP, MSTP, and VSTP choices"
summary: "Compare STP, RSTP, MSTP, and VSTP on Junos, and explain hello, max age, and forward delay timers and their effects."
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
A campus with forty VLANs runs one spanning tree for all VLANs and load balancing is poor, while a partner site still runs classic STP on old switches. The engineer must compare RSTP, MSTP, and VSTP for this design, explain what each timer controls, and recommend a variant that keeps legacy neighbours working without slowing the whole tree.
:::

## What you need to know

### Core ideas for this ticket

**Classic STP**: STP is the original IEEE 802.1D protocol with listening and learning states and timer driven convergence that can take tens of seconds. Junos runs RSTP in force version 0 mode when STP compatibility is configured, so old bridges interwork while new features stay off on those ports. STP means compatibility mode; timers dominate convergence.

**RSTP single instance**: RSTP runs one instance for all VLANs, so every VLAN shares the same root and blocked ports. That simplicity converges rapidly and supports many ports, but traffic for all VLANs follows the same active paths, limiting load balancing across redundant trunks. One tree for all VLANs is the RSTP trade off.

**VSTP per VLAN trees**: VSTP runs a separate spanning tree instance per VLAN, allowing different VLANs to block different links and balance across trunks. Cost grows with VLAN count, and Junos guidance on EX platforms warns against very large instance counts because churn multiplies. VSTP balances by VLAN at the cost of instance count.

### How the pieces fit together

**MSTP regions**: MSTP maps many VLANs onto a small set of instances inside a region with matching configuration revision, digest, and name. Regions interconnect as one logical bridge to neighbouring regions, giving load balancing without per VLAN instance explosion. Region members must match name, revision, and VLAN mapping.

**Timers**: Hello time sets how often the root sends BPDUs, default 2 seconds. Max age sets how long BPDU information is remembered, default 20 seconds. Forward delay sets listening and learning waits in classic STP, default 15 seconds each, and is largely bypassed by RSTP on point to point links. Hello paces BPDUs, max age bounds memory, forward delay paces classic transitions.

**Choosing a variant**: Choose RSTP for simple networks, VSTP for per VLAN load balancing with moderate VLAN counts, and MSTP for many VLANs that must scale inside regions. Legacy STP neighbours force force-version settings on their ports regardless of the campus choice. Match the variant to VLAN count and balancing needs.

### Reading output and choosing safely

Do the timer arithmetic once and the variant choice becomes mechanical. With a two second hello time, a bridge needs about three missing hellos to suspect a failure, well before the twenty second max age expires or old information is forgotten. Forward delay, fifteen seconds by default in each classic state, is the wait that RSTP largely bypasses on point to point links through the handshake. Shortening hello time detects failures slightly sooner but multiplies BPDU traffic on every link, so timer tuning is rarely the right first move. Variant choice follows VLAN count and balancing needs. One RSTP instance for all VLANs is simple and fast. VSTP gives each VLAN its own tree, so different VLANs can block different links, at the cost of instance churn that grows with VLAN count. MSTP maps many VLANs into a few instances inside a region, but region members must match name, revision and VLAN mapping or the region splits. Legacy STP neighbours need force-version handling on their ports. Choose the variant from those constraints, state timers explicitly, and verify roles before the failure test.

Timer and variant changes deserve a before and after role dump, because small numbers move large trees. Record root ID, each root port, and each alternate port before tuning hello, max age, or forward delay, then repeat the same reads after commit. A hello change that barely moves detection time but doubles BPDU load is visible only in that comparison. A variant change from RSTP to VSTP or MSTP changes which ports block for which VLAN, so the comparison must be per VLAN or per instance, not a single global list. Legacy neighbours complicate the picture: a port forced to classic STP behaviour will converge by timers while its RSTP neighbours propose and agree around it. Naming those slow ports in advance prevents a false declaration that the whole tree is slow.

Apply the distinctions in this order. STP means compatibility mode; timers dominate convergence. One tree for all VLANs is the RSTP trade off. VSTP balances by VLAN at the cost of instance count. Region members must match name, revision, and VLAN mapping. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Set RSTP point to point mode on all interfaces, state the timers explicitly, lower bridge priority to claim root, then verify bridge and roles.

```text
set protocols rstp interface all mode p2p
set protocols rstp hello-time 2
set protocols rstp max-age 20
set protocols rstp bridge-priority 4096
show spanning-tree bridge
show spanning-tree interface all detail | match Role
```

Point to point mode enables the proposal agreement handshake so alternate ports forward quickly after failures, which shared media links cannot do. Stating hello-time and max-age explicitly documents the detection window: missing BPDUs for three hellos trigger reaction, and stale information expires at max age. Bridge priority 4096 makes this switch root in ID increments of 4096, shaping every root port choice downstream. The verify commands confirm the claimed root and show each port role, so the ticket can name blocked ports before a failure test. For VSTP the same timers sit under the vlan spanning tree hierarchy per VLAN, and for MSTP under the mstp hierarchy inside a region, but the timer meanings do not change. Exam options often swap those scopes, so name the hierarchy with the timer every time.

### Comparison

| Variant | Instances | Strength |
|---|---|---|
| STP | One | Works with 802.1D 1998 bridges |
| RSTP | One | Fast reconvergence, simple |
| VSTP | One per VLAN | Per VLAN load balancing |
| MSTP | Mapped instances per region | Scales many VLANs |

:::warning Common pitfalls
- **Running VSTP for hundreds of VLANs.** Instance churn and CPU load grow with VLAN count.
- **Mismatching MSTP region settings.** Name, revision, or mapping differences split one region into separate bridges.
- **Lowering hello time to fix convergence.** Detection improves slightly while BPDU load rises on every link.
- **Forgetting force version for legacy bridges.** Classic neighbours then slow the ports they touch.
- **Expecting RSTP to balance VLANs.** One instance means one active path set for all VLANs.
:::

:::predict Forty VLANs share one RSTP tree and use the same blocked uplink. Only the partner link shows timer-based recovery; other links recover rapidly. Should you lower hello time across campus?
No. A slow partner link fits classic STP compatibility there, while a shared blocked uplink follows from one RSTP instance. Lowering hello globally adds BPDU load and does not provide per-VLAN path selection. Inspect migration and instance scope, then choose a compatible design and verify each relevant port before timer changes.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: STP means compatibility mode; timers dominate convergence.
- Use the evidence field that proves the step you changed: VSTP balances by VLAN at the cost of instance count.
- Reject options that fix the wrong layer when the output points here: Region members must match name, revision, and VLAN mapping.
- Sequence observation, one change, commit, and fresh verification: Match the variant to VLAN count and balancing needs.
:::

## Summary

- Classic STP: STP means compatibility mode; timers dominate convergence.
- RSTP single instance: One tree for all VLANs is the RSTP trade off.
- VSTP per VLAN trees: VSTP balances by VLAN at the cost of instance count.
- MSTP regions: Region members must match name, revision, and VLAN mapping.
- Timers: Hello paces BPDUs, max age bounds memory, forward delay paces classic transitions.
- Choosing a variant: Match the variant to VLAN count and balancing needs.
