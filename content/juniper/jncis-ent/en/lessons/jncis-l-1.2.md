---
id: jncis-l-1.2
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-1.2]
lang: en
title: "VLAN concepts: ports, tagging, native and voice VLANs"
summary: "Explain access and trunk ports, 802.1Q tagging, the native VLAN, voice VLANs, and how Junos assigns logical interfaces to VLANs."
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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A classroom building needs separate VLANs for student PCs, staff PCs, and telephones, with phone traffic kept apart from data on the same wall ports. The engineer must decide which ports are access and which are trunks, where tags appear and disappear, what untagged traffic means on a trunk, and how a telephone passes voice frames while the attached PC uses data. The ticket ends with Junos interface statements for access, trunk, native, and voice VLAN roles.
:::

## What you need to know

### Core ideas for this ticket

**Access ports**: An access port belongs to exactly one VLAN and carries untagged frames for a single end device such as a PC or printer. Junos binds the logical interface to that VLAN through the vlan members statement, and frames arrive and leave without an 802.1Q tag on the access link. Access means one VLAN and no tag on the wire to the host.

**Trunk ports**: A trunk port carries frames for several VLANs between switches or to a router, tagging each frame with its VLAN ID so the receiver can sort it. Members lists identify which VLANs the trunk may carry, and any frame for a VLAN outside that list is not forwarded on that link. Trunk means many VLANs distinguished by tags.

**802.1Q tagging**: The 802.1Q tag carries a 12 bit VLAN ID, giving IDs 1 through 4094 for assignment, with 0 and 4095 reserved. Tagging lets one physical link serve several broadcast domains while keeping their frames separable at every hop. IDs 1 to 4094 are assignable; 0 and 4095 are reserved.

### How the pieces fit together

**Native VLAN**: On a trunk, the native VLAN is the VLAN whose frames travel untagged. Junos calls this the native-vlan-id, and both ends of the trunk must agree on it, because untagged frames are assigned to the native VLAN by the receiver. A mismatch quietly merges or misplaces traffic. Native means untagged on that trunk, and both ends must match.

**Voice VLAN**: A voice VLAN separates telephone traffic from data while sharing one physical access port, with the phone tagging voice frames and passing data frames untagged. Junos supports this through the voice vlan interface mode on EX switches, keeping calls in their own broadcast domain. Voice VLAN rides the access port; the phone does the tagging.

**Logical interfaces and members**: Assignment happens at the logical interface (unit) level: the unit joins a VLAN by name under family ethernet-switching, and on routers the unit also binds a VLAN ID for tagged Layer 3 traffic. Naming the VLAN in members and creating it with its vlan-id are two separate statements that must agree. Members joins the unit; the vlans hierarchy defines the VLAN.

### Reading output and choosing safely

Follow one wall port from the phone to the switch to see why the design works. The PC sends untagged data frames. The phone, sitting between the wall jack and the PC, passes data untagged and sends its own voice frames with an 802.1Q tag for the voice VLAN. The switch access port therefore receives two kinds of traffic on one physical link but keeps them in two broadcast domains, because the tag decides the voice domain and untagged traffic falls into the assigned data VLAN. On the trunk to the next switch, both VLANs travel tagged, so the receiver can separate them at the far end. Untagged frames on that trunk belong to the native VLAN, and if the two ends disagree on the native VLAN, untagged traffic silently lands in different domains at each side. That mismatch is the classic trunk fault: tagged VLANs work, untagged traffic vanishes or appears in the wrong VLAN. In the ticket, record per physical port whether it is access or trunk, which VLAN carries untagged traffic, and which VLAN IDs the trunk lists. Those three facts predict every tagging question the exam can ask from the same diagram.

Apply the distinctions in this order. Access means one VLAN and no tag on the wire to the host. Trunk means many VLANs distinguished by tags. IDs 1 to 4094 are assignable; 0 and 4095 are reserved. Native means untagged on that trunk, and both ends must match. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Configure one access port for staff, one trunk carrying three VLANs with VLAN 999 as native, then define two of the VLANs with their IDs.

```text
set interfaces ge-0/0/10 unit 0 family ethernet-switching interface-mode access
set interfaces ge-0/0/10 unit 0 family ethernet-switching vlan members staff
set interfaces xe-0/0/0 unit 0 family ethernet-switching interface-mode trunk
set interfaces xe-0/0/0 unit 0 family ethernet-switching vlan members [ staff students voice ]
set interfaces xe-0/0/0 unit 0 family ethernet-switching native-vlan-id 999
set vlans staff vlan-id 10
set vlans voice vlan-id 20
```

The access statements put ge-0/0/10 in a single VLAN, staff, so the attached PC sends and receives untagged frames in that domain. The trunk statements on xe-0/0/0 allow staff, students, and voice, and the native-vlan-id statement declares that untagged frames on this trunk belong to VLAN 999, which both ends must share. Defining staff with vlan-id 10 and voice with vlan-id 20 completes the mapping that members references by name. Verification reads the interface configuration and the VLAN definitions, then checks show vlans for the port list of each VLAN. The voice arrangement on a wall port uses interface-mode access with a voice statement naming the voice VLAN, so the phone tags its own frames while the PC stays untagged in the data VLAN. In the ticket, state access versus trunk per port and the native VLAN per trunk, because those three facts predict every tagging decision the exam may ask about.

### Comparison

| Port type | VLANs carried | Tags on wire |
|---|---|---|
| Access | One | None to the end device |
| Trunk | Many, per members list | 802.1Q tag per VLAN |
| Trunk native VLAN | The untagged member | None for native frames |
| Access with voice | Data untagged, voice tagged | Phone adds voice tag |

:::warning Common pitfalls
- **Calling every uplink a trunk by habit.** A trunk must list its member VLANs; unlisted VLANs do not cross.
- **Mismatching native VLAN between trunk ends.** Untagged frames then land in different VLANs at each side.
- **Using reserved IDs 0 or 4095.** Junos reserves both, and commits that try them fail.
- **Putting a voice phone in the data VLAN.** Calls then share the data broadcast domain and its policies.
- **Forgetting the vlans definition.** Members can name a VLAN that still needs its vlan-id statement.
:::

:::predict A host reaches its gateway but not a remote subnet. Its gateway ARP entry is complete and the switch learns the host MAC in the expected VLAN. Should you replace the host VLAN configuration?
No. Gateway ARP and correct local MAC learning show that the access VLAN and local Layer 2 path work. Investigate the gateway route or upstream policy next. Verify gateway interface and route state before changing the port; a VLAN change would destroy evidence that currently works.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Access means one VLAN and no tag on the wire to the host.
- Use the evidence field that proves the step you changed: IDs 1 to 4094 are assignable; 0 and 4095 are reserved.
- Reject options that fix the wrong layer when the output points here: Native means untagged on that trunk, and both ends must match.
- Sequence observation, one change, commit, and fresh verification: Members joins the unit; the vlans hierarchy defines the VLAN.
:::

## Summary

- Access ports: Access means one VLAN and no tag on the wire to the host.
- Trunk ports: Trunk means many VLANs distinguished by tags.
- 802.1Q tagging: IDs 1 to 4094 are assignable; 0 and 4095 are reserved.
- Native VLAN: Native means untagged on that trunk, and both ends must match.
- Voice VLAN: Voice VLAN rides the access port; the phone does the tagging.
- Logical interfaces and members: Members joins the unit; the vlans hierarchy defines the VLAN.
