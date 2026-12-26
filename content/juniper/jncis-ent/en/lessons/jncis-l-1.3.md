---
id: jncis-l-1.3
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-1.3]
lang: en
title: "Configuring, monitoring, and troubleshooting Layer 2 switching and VLANs"
summary: "Configure access and trunk ports and VLANs in Junos, then monitor with show commands and troubleshoot common Layer 2 faults in order."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/multicast-l2/topics/topic-map/bridging-and-vlans.html
    title: "Bridging and VLANs (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Ethernet switching table"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/multicast-l2/topics/topic-map/layer-2-understanding.html
    title: "Layer 2 Networking (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Layer 2"]
  - url: https://networking-training.hpe.com/content/user_activity_info.aspx?id=14355
    title: "JNCIS-ENT certification overview (HPE Juniper Networking)"
    checked: 2026-12-10
    expect: ["JNCIS-ENT"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A new EX switch must replace a failed access switch before students arrive, and the replacement has to reproduce the VLAN layout exactly. The engineer configures interfaces and VLANs, commits, then verifies membership, link state, and the MAC table before handing over. During verification one classroom port shows no link and another sits in the wrong VLAN, so the ticket requires the standard troubleshooting order rather than random changes.
:::

## What you need to know

### Core ideas for this ticket

**Interface mode statements**: Interface mode is set per logical interface under family ethernet-switching, with access for one VLAN and trunk for many. The mode statement and the members statement work together: mode declares the intent, members lists the VLANs, and omitting either leaves the port half configured. Mode plus members, always as a pair.

**VLAN definition statements**: The vlans hierarchy defines each VLAN by name and vlan-id, optionally with l3-interface, aging, or limits. Defining the VLAN before referencing it in members keeps names and IDs consistent across every switch in the design. Define first, reference second, verify third.

**Monitoring commands**: show vlans lists membership per VLAN, show ethernet-switching table lists learned MAC addresses, show interfaces reports link and error state, and show spanning-tree bridge reports the protocol view. Each command owns one layer of the ticket, so run all four before changing anything. Four commands, four layers, no guessing.

### How the pieces fit together

**Link and error checks**: show interfaces extensive exposes CRC errors, input drops, and framing problems that point at cabling, optics, or duplex trouble. A port with errors never learns correctly, so physical evidence outranks table theory in the troubleshooting order. Error counters first when a source will not learn.

**Common Layer 2 faults**: The recurring faults are wrong VLAN membership, native VLAN mismatch on trunks, a port left in access mode where a trunk is needed, and dead links. Each fault produces a distinct signature in the four monitoring commands, which is why the exam tests signature to cause mapping. Match the signature to the fault before editing.

**Commit discipline**: Junos separates candidate from committed configuration, and commit check validates before activation. On a replacement switch the safe sequence is configure, commit check, commit, then verify with operational commands from a fresh session. Candidate correctness never proves running correctness.

### Reading output and choosing safely

Treat the replacement switch as an inventory exercise with a proof step for every port. Before the window, export the old port list: interface, mode, VLAN members, trunk native VLAN, and any IRB address. During the window, configure from that list in the same order, VLAN definitions first and interface bindings second, then commit check and commit. After the window, prove each layer separately: link state and error counters for physical health, show vlans for membership, the trunk detail for the carry list, and the MAC table after hosts transmit for learning. A classroom port with no link fails the first layer, so no VLAN change will fix it. A port with link but wrong membership fails the second layer, so the fix is one members statement. Mixing the layers wastes the window and creates new faults. Keep the before and after outputs with the ticket, one command per layer, so a reviewer can see which layer moved. That discipline also answers exam scenarios: they present the same four outputs and ask which layer the evidence condemns.

A replacement window also needs a rollback point stated before the first set command. Save the candidate diff, keep a second session open to the old switch where possible, and commit check before commit so syntax errors cost a keystroke rather than a window. After commit, the four layer reads become the handover record: link and error counters, VLAN listing, trunk detail, and MAC table after real traffic. If all four agree, the ticket closes on evidence. If one disagrees, the disagreement names the only hierarchy to reopen, which protects the rest of an already replaced access layer from fresh risk. That restraint is the professional habit the exam models in every scenario: prove the layer, change the layer, prove it again, and stop.

Apply the distinctions in this order. Mode plus members, always as a pair. Define first, reference second, verify third. Four commands, four layers, no guessing. Error counters first when a source will not learn. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Define both VLANs, configure one access port and one trunk with the correct modes and members, validate with commit check, then commit.

```text
set vlans staff vlan-id 10
set vlans students vlan-id 20
set interfaces ge-0/0/1 unit 0 family ethernet-switching interface-mode access
set interfaces ge-0/0/1 unit 0 family ethernet-switching vlan members staff
set interfaces xe-0/0/0 unit 0 family ethernet-switching interface-mode trunk
set interfaces xe-0/0/0 unit 0 family ethernet-switching vlan members [ staff students ]
commit check
commit
```

The two vlans statements create staff on ID 10 and students on ID 20 before any interface references them, so names and IDs cannot drift. The access port ge-0/0/1 joins staff alone, while the trunk xe-0/0/0 carries both VLANs to the next switch or router. Commit check catches hierarchy and syntax errors while the candidate is still reversible, and commit activates the design. Verification then runs show vlans to confirm ge-0/0/1 sits in staff and xe-0/0/0 appears under both VLANs, show interfaces for link state, and the table command once hosts transmit. The classroom port with no link fails the interface check before any VLAN theory applies, and the port in the wrong VLAN fails the membership check, so each fault is closed by its own layer of evidence. That order is the whole troubleshooting method the exam expects.

### Comparison

| Check | Command | Healthy sign |
|---|---|---|
| Membership | show vlans | Port listed in correct VLAN |
| Learning | show ethernet-switching table | Host MAC on correct interface |
| Link health | show interfaces extensive | Up, no rising CRC errors |
| Trunk carry list | show interfaces trunk detail | Expected VLANs listed |

:::warning Common pitfalls
- **Configuring members without defining the VLAN.** The reference resolves, but the ID and domain remain wrong.
- **Leaving a port in the default mode.** Access and trunk intent must be stated explicitly per port.
- **Committing without check on a live switch.** A syntax error found by commit check costs nothing; a bad commit costs a window.
- **Troubleshooting VLANs before link state.** Dead ports explain missing MAC entries without any table work.
- **Verifying in the configuration session.** Operational commands from a fresh view prove the running state.
:::

:::predict After switch replacement, the classroom uplink is up with zero errors, show vlans lists the expected VLAN, but no classroom source is learned after a test frame. Is the cable the leading explanation?
No. Link and clean counters lower the probability of a physical fault. Check operational port mode and trunk carry list, then verify the test frame VLAN at the adjacent switch. A locally defined VLAN does not prove that the trunk carries it. Correct membership only if those outputs show a mismatch.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Mode plus members, always as a pair.
- Use the evidence field that proves the step you changed: Four commands, four layers, no guessing.
- Reject options that fix the wrong layer when the output points here: Error counters first when a source will not learn.
- Sequence observation, one change, commit, and fresh verification: Candidate correctness never proves running correctness.
:::

## Summary

- Interface mode statements: Mode plus members, always as a pair.
- VLAN definition statements: Define first, reference second, verify third.
- Monitoring commands: Four commands, four layers, no guessing.
- Link and error checks: Error counters first when a source will not learn.
- Common Layer 2 faults: Match the signature to the fault before editing.
- Commit discipline: Candidate correctness never proves running correctness.
