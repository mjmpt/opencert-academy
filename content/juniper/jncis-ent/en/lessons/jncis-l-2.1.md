---
id: jncis-l-2.1
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-2.1]
lang: en
title: "STP and RSTP concepts: port roles, states, BPDUs, and convergence"
summary: "Explain why loops need spanning tree, how root election works, the RSTP port roles and states, BPDU contents, and reconvergence."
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
A wiring change creates a second path between two access switches and the network floods with broadcast traffic until spanning tree blocks one link. The ticket asks the engineer to explain loop danger, root bridge election, and why voice calls survive a link failure with RSTP but stalled under classic STP. The answer must walk through port roles, states, timers, and the proposal agreement handshake in work terms.
:::

## What you need to know

### Core ideas for this ticket

**Why loops break Layer 2**: Ethernet frames have no TTL, so a looped broadcast circulates forever and multiplies, while a looped unknown unicast floods every port repeatedly. Spanning tree exists to keep redundant links available yet inactive, forming one active path per VLAN or instance. Tree keeps redundancy without forwarding loops.

**Root bridge election**: Every bridge advertises its bridge ID, priority first then MAC address, in configuration BPDUs. The lowest bridge ID wins the root role, every other bridge picks a root port toward it by lowest path cost, and each segment elects a designated port. Lowering priority on a chosen switch is how engineers control the outcome. Lowest priority, then lowest MAC, wins root.

**Port roles in RSTP**: RSTP uses root, designated, alternate, backup, edge, and disabled roles. The root port is the forwarding path to the root, designated ports forward away from the root, and alternate ports stand ready toward the root in discarding state. Edge ports serve end devices and forward immediately. Role tells direction; state tells forwarding.

### How the pieces fit together

**Port states**: RSTP ports are discarding, learning, or forwarding. Discarding ports pass only BPDUs, learning ports build the MAC table without forwarding data, and forwarding ports carry traffic. Classic STP added listening, so RSTP states are fewer and transitions faster on point to point links. Learning before forwarding protects the table from loops.

**BPDUs and timers**: Bridge Protocol Data Units carry root ID, bridge ID, path cost, port ID, timers, and flags. The root sends hello BPDUs every hello time, default 2 seconds, and neighbours age out missing BPDUs after max age. Proposal and agreement BPDUs drive the rapid handshake on point to point links. BPDU fields are the election ballot; timers pace it.

**Convergence and reconvergence**: Convergence is the move from link up to a stable tree with forwarding ports chosen. Reconvergence after a failure uses the handshake so an alternate port can forward quickly, while classic STP waits through listening and learning timers. A topology change flushes stale MAC entries so traffic relearns on the new path. Handshake speeds reconvergence after a failure.

### Reading output and choosing safely

Replay a failure to see why RSTP feels fast and classic STP feels slow. The root sends hello BPDUs every hello time, two seconds by default, and every bridge refreshes its view of root, costs, and designated ports. When a link fails, bridges stop hearing hellos on that segment. RSTP bridges with an alternate port toward the root already have a backup path identified, and the proposal agreement handshake on point to point links moves it to forwarding without waiting out listening and learning timers. A topology change notification then flushes stale MAC entries in the affected VLAN, so traffic relearns on the new path instead of following old entries to a dead port. Classic STP reaches the same tree through timers, which is why voice calls stall. Edge ports are the exception that proves the rule: they forward immediately because no BPDU is expected, and the first BPDU revokes edge status. In the ticket, name the root bridge, each root port, each alternate port, and the topology change count. Those four facts describe both the fault and the recovery.

A second worked pass helps the edge case, because host ports confuse role vocabulary. When a PC link comes up on an edge port, the port forwards immediately and the first frames carry user traffic, not BPDUs. If that PC is replaced by a switch, the first BPDU arriving revokes edge status and the port joins normal election as a designated or alternate candidate according to costs. Operators who treat edge as a permanent label miss that transition in logs. The same discipline applies at the root: after any priority change, read the bridge view on the intended root and on one access switch, and confirm that root IDs match before declaring success. Roles are a distributed agreement, so one local read never proves the tree.

Apply the distinctions in this order. Tree keeps redundancy without forwarding loops. Lowest priority, then lowest MAC, wins root. Role tells direction; state tells forwarding. Learning before forwarding protects the table from loops. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Read the bridge claim first, then one interface in detail, then counters, then the migration state between STP and RSTP neighbours.

```text
show spanning-tree bridge
show spanning-tree interface ge-0/0/1 detail
show spanning-tree statistics
show spanning-tree protocol-migration
```

show spanning-tree bridge reports the local bridge ID, the root ID it believes in, and the spanning tree mode, which together prove whether this switch thinks it is root or subordinate. The interface detail view shows role, state, designated bridge, and path cost for one port, the exact fields that decide forwarding. Statistics expose BPDU counts and topology changes that reveal flapping segments. Protocol migration output shows ports still running the classic version for older neighbours, which explains slow spots in an otherwise rapid tree. In the ticket, name the root bridge, the root port on each non root switch, and the blocked alternate ports, because those three facts describe the active tree completely. Exam questions test that vocabulary plus the election tie break and the handshake advantage over timer based STP.

### Comparison

| Item | STP behaviour | RSTP behaviour |
|---|---|---|
| Convergence | Tens of seconds with timers | Seconds via handshake on point to point links |
| States | Discarding, listening, learning, forwarding | Discarding, learning, forwarding |
| Backup readiness | Blocked port waits out timers | Alternate port ready in discarding |
| Default on Junos EX | RSTP capable | RSTP enabled by default |

```oca-lab
{
  "id": "jncis-ent-21-rstp-recovery",
  "type": "branch",
  "title": "Read the RSTP recovery sequence",
  "prompt": "Choose the next evidence-based administrative action at each stage.",
  "start": "rstp-recovery",
  "nodes": {
    "rstp-recovery": {
      "prompt": "After uplink failure, root ID remains unchanged, alternate enters forwarding, and topology change count increments once. Choose the interpretation.",
      "choices": [
        {
          "label": "Raise bridge priority so another switch becomes root.",
          "verdict": "avoid",
          "outcome": "Root election not implicated",
          "explain": "Stable root ID is direct evidence against a root election fault. The alternate transition indicates local reconvergence."
        },
        {
          "label": "Confirm forwarding and MAC relearning, then compare interruption with the service target.",
          "next": "rstp-recovery-confirm",
          "verdict": "best",
          "outcome": "Validate forwarding after convergence",
          "explain": "The tree retained its root and activated a prepared alternate. Confirm user traffic before tuning."
        }
      ]
    },
    "rstp-recovery-confirm": {
      "prompt": "The alternate forwards, root stays stable, and the endpoint MAC is learned on the new path. What belongs in the incident record?",
      "choices": [
        {
          "label": "Record successful reconvergence and measured interruption; investigate further only if it exceeds target.",
          "verdict": "best",
          "outcome": "Recovery demonstrated",
          "explain": "Role, root, and MAC evidence agree. Measured pause determines whether further service action is needed."
        },
        {
          "label": "Change root priority because any interruption proves election failure.",
          "verdict": "avoid",
          "outcome": "Evidence contradicts diagnosis",
          "explain": "Root identity did not change. Priority adjustment would introduce a topology change without explaining this recovery."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Expecting the highest priority to win.** The lowest bridge priority value wins the root role.
- **Confusing role with state.** Alternate is a role; discarding is its usual state.
- **Treating edge ports as trunks.** Edge ports face end devices and forward immediately.
- **Blaming STP for a slow trunk.** Shared media links cannot use the rapid handshake.
- **Forgetting table flush on topology change.** Stale MAC entries misdeliver until relearned.
:::

:::predict During a link failure, voice traffic pauses briefly. The bridge output retains its root, an alternate port changes from discarding to forwarding, and topology change count rises once. Is root election failure the best diagnosis?
No. The unchanged root and one alternate transition show that the tree retained its root and reconverged through the backup path. The pause can reflect MAC relearning after topology change. Confirm the endpoint MAC on the new port and compare measured recovery with the service target before changing priority.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Tree keeps redundancy without forwarding loops.
- Use the evidence field that proves the step you changed: Role tells direction; state tells forwarding.
- Reject options that fix the wrong layer when the output points here: Learning before forwarding protects the table from loops.
- Sequence observation, one change, commit, and fresh verification: Handshake speeds reconvergence after a failure.
:::

## Summary

- Why loops break Layer 2: Tree keeps redundancy without forwarding loops.
- Root bridge election: Lowest priority, then lowest MAC, wins root.
- Port roles in RSTP: Role tells direction; state tells forwarding.
- Port states: Learning before forwarding protects the table from loops.
- BPDUs and timers: BPDU fields are the election ballot; timers pace it.
- Convergence and reconvergence: Handshake speeds reconvergence after a failure.
