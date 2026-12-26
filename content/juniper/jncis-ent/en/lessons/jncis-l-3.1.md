---
id: jncis-l-3.1
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-3.1]
lang: en
title: "Layer 2 protection features: root guard, BPDU protection, and loop protection"
summary: "Explain BPDU protection, root protection, loop protection, and how each Junos feature reacts to attacks or faults on access ports."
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
A user plugs a small switch into a classroom port and the tree reconverges around the new device, displacing the intended root. Separately a port with a cable loop keeps the CPU busy with BPDUs. The engineer must deploy the Junos protection statements that block or disable affected ports and explain what each reaction means for monitoring.
:::

## What you need to know

### Core ideas for this ticket

**BPDU protection on edge ports**: When an edge port receives a BPDU, Junos can transition it to a normal port or, with bpdu-block-on-edge under rstp, disable it. Disabling is the stronger policy for host ports, because any BPDU source there is either a fault or an unauthorised bridge. Edge BPDU handling is a policy choice, not a default to assume.

**Root protection**: Root protection keeps a designated port designated. A superior BPDU arriving there moves the port to a root prevented state and discards traffic except BPDUs, so an upstream claim cannot re root the tree through this port. Superior BPDU on a protected port means block, not re root.

**Loop protection**: Loop protection detects BPDU loops on a port by watching for its own BPDUs returning on the same interface. When detected, Junos disables the affected ports and logs the event. It catches Layer 2 loops created by patching both ends of one cable into the same switch. Own BPDU returning means disable and alarm.

### How the pieces fit together

**Reaction differences**: Root protection preserves the tree by sidelining one port, BPDU block on edge disables on any BPDU, and loop protection disables only on proven loops. Choosing the wrong reaction either leaves a takeover open or shuts down harmless port moves. Match reaction to threat: takeover, violation, or loop.

**Monitoring and recovery**: Protection events move ports to recognisable states visible in show spanning-tree interface, and counters rise in statistics. Disabled ports need manual clearing after the cause is removed, while root prevented ports recover when superior BPDUs stop arriving. Read the state word to learn which protection fired.

**Placement rules**: Root protection belongs on designated ports toward access switches. Loop protection belongs on access and edge facing ports where patch loops occur. BPDU block on edge belongs on host ports in sensitive areas. Placing any of them on uplinks toward the real root breaks the tree by design. Place protection where the threat faces, never toward the root.

### Reading output and choosing safely

Work the rogue switch incident in trigger order and the right protection names itself. A classroom port plugged into a small switch starts sending BPDUs. With BPDU block on edge, that port disables on the first BPDU, so the illicit bridge never joins the tree. Without the block, an edge port simply becomes a normal port and the new bridge can compete for root if its priority is low. Root protection answers a different attack: a superior BPDU arriving on a designated port that faces downstream must not re-root the tree toward the access layer, so the port enters a prevented state and passes only BPDUs. A cable loop is a third pattern: the switch sees its own BPDUs return on the same port, loop protection disables the affected ports, and the event is logged. Clearing a disabled port before removing the cause just recreates the fault and destroys evidence. In the ticket, quote the trigger (any BPDU, superior BPDU, or returned own BPDU), the resulting port state, and the counter or log line. Exam scenarios give you the trigger and expect the matching reaction.

Recovery wording matters in the incident record, because three protections clear in three different ways. A root prevented port recovers when superior BPDUs stop arriving and normal election resumes its place. An edge port disabled by BPDU block stays disabled until an operator clears the error condition after the unauthorised bridge is removed. A loop protected port disabled by returned own BPDUs needs the cable loop physically removed before clearing, or the fault returns on the next hello. Statistics counters distinguish the three histories after the fact: topology changes, protection events, and BPDU counts move differently for each trigger. Quote the clearing command and the post clear state in the ticket. Exam scenarios often ask what happens next after the trigger stops, and the recovery rule per feature is the discriminating detail.

Apply the distinctions in this order. Edge BPDU handling is a policy choice, not a default to assume. Superior BPDU on a protected port means block, not re root. Own BPDU returning means disable and alarm. Match reaction to threat: takeover, violation, or loop. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Enable BPDU block on edge globally, add loop protection with a timeout on a host port, protect an uplink designated port, then inspect states and counters.

```text
set protocols rstp bpdu-block-on-edge
set protocols rstp interface ge-0/0/10 loop-protection
set protocols rstp interface xe-0/0/1 root-protection
show spanning-tree interface ge-0/0/10 detail
show spanning-tree statistics
```

The bpdu-block-on-edge statement under rstp makes every edge port disable on BPDU receipt, which suits classroom ports where no bridge should ever appear. Loop protection on ge-0/0/10 watches for the switch own BPDUs returning, the signature of a patch loop, and the port stays disabled until an operator clears it after fixing the cable. Root protection on xe-0/0/1 preserves designated status against superior BPDUs from downstream. Verification reads the interface detail for the resulting state and the statistics for protection counters and topology changes. Clearing a disabled port after removing the cause is an operational command, not a configuration change, which matters during incident response. Exam scenarios name the trigger first and expect the matching reaction, so learn the three triggers as a set.

### Comparison

| Feature | Trigger | Reaction |
|---|---|---|
| Root protection | Superior BPDU on designated port | Root prevented state |
| BPDU block on edge | Any BPDU on edge port | Port disabled |
| Loop protection | Own BPDU returns on same port | Ports disabled, event logged |

:::warning Common pitfalls
- **Root protecting a root port.** The real root path then blocks itself.
- **Leaving loop protection timeouts at defaults unknowingly.** Ports may re-enable into the same loop.
- **Expecting BPDU block to catch loops by itself.** Loop protection watches for returned BPDUs, a different trigger.
- **Clearing disabled ports before removing the cause.** The fault returns immediately and evidence is lost.
- **Placing edge mode on switch links.** BPDU block then disables real infrastructure.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Edge BPDU handling is a policy choice, not a default to assume.
- Use the evidence field that proves the step you changed: Own BPDU returning means disable and alarm.
- Reject options that fix the wrong layer when the output points here: Match reaction to threat: takeover, violation, or loop.
- Sequence observation, one change, commit, and fresh verification: Place protection where the threat faces, never toward the root.
:::

```oca-lab
{
  "id": "jncis-ent-31-edge-bpdu-branch",
  "type": "branch",
  "title": "Restore a protected classroom edge",
  "prompt": "Use the event record and interface role to choose a safe response.",
  "start": "event",
  "nodes": {
    "event": {
      "prompt": "An access port marked as an edge port enters its BPDU protection disabled state after a small switch is connected. Logs confirm received BPDUs. What is the next administrative action?",
      "choices": [
        {
          "label": "Check the endpoint inventory and port role, then keep the port protected until an unauthorized bridge is removed or an approved downstream design is confirmed.",
          "next": "restore",
          "verdict": "best",
          "outcome": "The BPDU event is handled against the documented port role",
          "explain": "The log and disabled state establish the trigger. Checking the approved attachment distinguishes an accidental bridge from an authorized design before service is restored."
        },
        {
          "label": "Disable BPDU protection on all classroom ports so that the connected switch can negotiate freely.",
          "verdict": "avoid",
          "outcome": "The protection boundary is removed without identifying the device",
          "explain": "A broad change discards the evidence from the affected port and exposes other edge ports to the same topology change. Resolve this attachment on its own interface."
        }
      ]
    },
    "restore": {
      "prompt": "Inventory confirms the device was an unauthorized desk switch. It has been disconnected, and the port is still administratively disabled by the protection event. How should the team return the endpoint port to service?",
      "choices": [
        {
          "label": "Leave the unauthorized switch connected and repeatedly clear the interface state until it stays up.",
          "verdict": "avoid",
          "outcome": "The triggering topology remains in place",
          "explain": "Resetting a protection state does not correct a device that continues sending BPDUs. The port can immediately retrigger and destabilize service."
        },
        {
          "label": "Follow the platform’s documented recovery procedure for the disabled interface, verify the expected edge and protection configuration, then monitor for a clean link-up without BPDUs.",
          "verdict": "best",
          "outcome": "Recovery follows cause removal and confirms the edge condition",
          "explain": "Removing the source addresses the observed trigger. A controlled recovery and fresh operational check establish that the edge is stable while protection remains enabled."
        }
      ]
    }
  },
  "trademark": "Illustrative Junos administration exercise. Juniper Networks and Junos are trademarks of Juniper Networks, Inc. OpenCert Academy is not affiliated with or endorsed by Juniper Networks."
}
```

:::predict A classroom edge interface configured for BPDU protection is disabled after a newly attached device sends BPDUs; the port log records the protection event, while the distribution root and other access ports remain stable. What should the administrator verify before restoring service?
Treat the received BPDU and protection event as evidence that the endpoint side is behaving as a bridge, not as an ordinary host. Confirm the interface role, attachment inventory, and whether an approved downstream switch is expected. If no bridge is authorized, leave the protection in place and remove or replace the device. Restore the port only after the cause is resolved and the expected edge configuration is confirmed.
:::

## Summary

- BPDU protection on edge ports: Edge BPDU handling is a policy choice, not a default to assume.
- Root protection: Superior BPDU on a protected port means block, not re root.
- Loop protection: Own BPDU returning means disable and alarm.
- Reaction differences: Match reaction to threat: takeover, violation, or loop.
- Monitoring and recovery: Read the state word to learn which protection fired.
- Placement rules: Place protection where the threat faces, never toward the root.
