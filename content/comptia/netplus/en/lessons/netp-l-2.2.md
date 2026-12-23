---
id: netp-l-2.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.2]
lang: en
title: "Switching technologies: VLANs, trunks, spanning tree and port settings"
summary: "How switches forward frames, how VLANs and 802.1Q trunks separate traffic, how spanning tree stops loops, and which port settings (speed, duplex, MTU, link aggregation, PoE) matter in real installs."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/1/pages/802.1Q.html
    title: "IEEE 802.1Q Bridges and Bridged Networks (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["802.1q"]
  - url: https://www.ieee802.org/1/pages/802.1w.html
    title: "IEEE 802.1w Rapid Reconfiguration of Spanning Tree (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["spanning tree"]
  - url: https://csrc.nist.gov/glossary/term/vlan
    title: "VLAN (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["virtual local area network"]
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Native VLAN mismatch triggers STP blocking on new trunk
A school's network team gets a ticket on Monday morning: "Whole second floor offline, switch lights blinking like crazy." Over the weekend, a teacher plugged a small desk switch into two wall ports to "get more speed". At the same time, the IT lead wants the student laptops, the staff PCs and the IP phones separated so that a student cannot reach the staff file server, but the building has only one cable run to each classroom. Both problems are about switching: a loop that spanning tree should have stopped, and a need for VLANs and trunks.
:::

## Configure VLANs, 802.1Q trunks, STP, LACP, and port security

### How a switch forwards frames

A layer 2 switch learns which **MAC address** sits behind which port by reading the source address of every frame and storing it in its **MAC address table** (also called the CAM table). When a frame arrives for a known destination, the switch sends it only out of that port. Frames for unknown destinations, and **broadcasts** such as ARP requests, are **flooded** out of every port in the same VLAN. Entries age out after a few minutes of silence. A switch port is its own **collision domain**; all ports in one VLAN form one **broadcast domain**.

### VLANs

A **virtual LAN** splits one physical switch (or a group of switches) into separate broadcast domains. Devices in VLAN 10 cannot talk to devices in VLAN 20 at layer 2; traffic between them must go through a router or a layer 3 switch, where you can filter it. Common designs give voice, data, guests, management and printers their own VLANs. A **switched virtual interface (SVI)** is a virtual interface on a layer 3 switch that acts as the default gateway for a VLAN.

### Access ports, trunks and 802.1Q

- An **access port** belongs to one VLAN and carries untagged frames. End devices plug in here.
- A **trunk port** carries several VLANs between switches, or to a router, an access point or a hypervisor. **IEEE 802.1Q** adds a 4-byte tag with a 12-bit VLAN ID (1 to 4094 usable) to each frame on the trunk.
- The **native VLAN** is the one VLAN whose frames cross the trunk untagged. Both ends must agree on it. Changing it from VLAN 1 to an unused VLAN and tagging everything is a common hardening step.
- **Voice VLAN**: many switches let an access port carry untagged data for the PC and tagged voice for an IP phone, so one cable serves both.

### Spanning tree

Redundant links between switches create **loops**. Ethernet frames have no hop limit, so a broadcast circles forever, MAC tables flap and the network collapses (a **broadcast storm**). The **Spanning Tree Protocol (STP, IEEE 802.1D)** prevents this: switches elect a **root bridge** (lowest bridge ID), each switch picks its best path to the root (**root port**), each segment gets one **designated port**, and the remaining ports are **blocked**. If an active link fails, a blocked port takes over. **Rapid Spanning Tree (RSTP, 802.1w)** converges in seconds instead of 30 to 50 seconds; **MSTP (802.1s)** runs separate trees for groups of VLANs. Edge ports facing end devices are set as **PortFast** or edge ports so they come up immediately, and **BPDU guard** shuts a port down if a switch appears on it.

### Port settings that cause trouble

| Setting | What it controls | Typical problem |
|---|---|---|
| Speed and duplex | 10/100/1000 Mbps and above, half or full duplex | A duplex mismatch causes late collisions and slow transfers |
| MTU and jumbo frames | Maximum frame payload (1500 bytes standard, about 9000 for jumbo) | Mismatched MTU drops large packets, common on storage networks |
| Link aggregation (LACP, IEEE 802.1AX) | Bundles several links into one logical link | One side bundled and the other not leads to loops or drops |
| Power over Ethernet (802.3af, at, bt) | Power to phones, APs, cameras | Power budget exceeded, devices reboot |
| Port security | Limits MAC addresses per port | Legitimate device blocked after a laptop dock change |

```oca-lab
{
  "id": "netp-l-2-2-vlan-triage",
  "type": "branch",
  "title": "Triage a broken VLAN trunk between two switches",
  "prompt": "Hosts on VLAN 20 moved to a new access switch cannot reach their default gateway across the uplink trunk.",
  "trademark": "Simulated browser lab aligned to the CompTIA Network+ (N10-009) exam domain topics. CompTIA and Network+ are registered trademarks of CompTIA, Inc. OpenCert Academy is not affiliated with CompTIA.",
  "start": "trunk",
  "nodes": {
    "trunk": {
      "prompt": "Logs report native VLAN mismatch and VLAN 20 missing from the uplink. What should you inspect first?",
      "choices": [
        {
          "label": "Check allowed VLAN lists and native VLAN IDs on both ends of the 802.1Q trunk",
          "next": "stp",
          "verdict": "best",
          "outcome": "Mismatched native VLAN and pruned VLAN 20 are identified cleanly",
          "explain": "Both ends of a trunk must agree on native VLAN and allow the required VLAN IDs."
        },
        {
          "label": "Disable Spanning Tree globally on both switches",
          "verdict": "avoid",
          "outcome": "Layer 2 loops can trigger a broadcast storm across the campus",
          "explain": "Never disable STP to troubleshoot VLAN tagging mismatches."
        }
      ]
    },
    "stp": {
      "prompt": "VLAN 20 is now allowed on both ends, and native VLANs match. What confirms healthy Layer 2 forwarding?",
      "choices": [
        {
          "label": "Verify STP forwarding state and MAC addresses learned on VLAN 20 across the trunk",
          "verdict": "best",
          "outcome": "Traffic flows without loops and hosts reach the gateway",
          "explain": "Confirmed STP state and MAC learning prove the trunk carries VLAN 20 cleanly."
        },
        {
          "label": "Convert both trunk ports to access VLAN 1",
          "verdict": "avoid",
          "outcome": "VLAN segmentation is broken and other VLANs drop offline",
          "explain": "Multi-VLAN uplinks must remain properly tagged 802.1Q trunks."
        }
      ]
    }
  }
}
```

## Prevent switching loops and unauthorized access-port swaps

**Fixing the loop.** The desk switch connected two wall ports, which created a loop through the floor switch. The floor switch had spanning tree disabled "to save time at boot". The team enables RSTP on all switches, sets the core switch as root, and turns on PortFast and BPDU guard on classroom ports:

```
spanning-tree mode rapid-pvst
spanning-tree vlan 10,20,30 root primary
interface range GigabitEthernet1/0/1 - 44
 spanning-tree portfast
 spanning-tree bpduguard enable
```

If anyone plugs in a switch again, the port goes into an error-disabled state instead of taking down the floor.

**Separating traffic with VLANs.** The plan: VLAN 10 staff, VLAN 20 students, VLAN 30 voice, VLAN 99 management. Classroom ports become access ports with a voice VLAN; the uplink becomes a trunk:

```
vlan 10
 name STAFF
vlan 20
 name STUDENTS
vlan 30
 name VOICE
interface GigabitEthernet1/0/5
 switchport mode access
 switchport access vlan 20
 switchport voice vlan 30
interface GigabitEthernet1/0/48
 switchport mode trunk
 switchport trunk allowed vlan 10,20,30,99
 switchport trunk native vlan 999
```

The core layer 3 switch has SVIs for each VLAN and an access list that blocks VLAN 20 from reaching the staff file server subnet. The team verifies with `show vlan brief`, `show interfaces trunk` and `show spanning-tree`, then tests from a student laptop that the file server no longer answers.

Shut down unused ports, place them in an isolated parking VLAN, change the native VLAN away from VLAN 1 on trunks, and enable BPDU Guard on edge access ports connected to end devices.

:::predict Why does Spanning Tree Protocol (STP) block redundant switch links?
Redundant Layer 2 links without STP create broadcast storms and MAC table flapping loops; STP elects a root bridge and blocks loop-forming ports.
:::

:::warning Avoid leaving unused access ports active on production VLANs
- **Disabling spanning tree.** It looks harmless until someone creates a loop. Keep RSTP on and protect edge ports with BPDU guard.
- **Native VLAN mismatch.** Frames land in the wrong VLAN and switches log errors. Match the native VLAN on both ends.
- **Allowing all VLANs on every trunk.** Broadcasts and risks travel further than needed. Prune trunks to the VLANs in use.
- **Expecting VLANs to stop traffic on their own between subnets.** A layer 3 switch routes between SVIs by default. Add access lists to block what should not pass.
- **Hard-coding speed and duplex on one side only.** The other side may fall back to half duplex. Use auto-negotiation on both sides or set both.
- **Exceeding the PoE budget.** Check the switch's total power and each device's class before adding cameras and access points.
:::

:::exam-lens Diagnose VLAN tagging, trunk pruning, STP roles, and LACP lags
- Explain MAC learning, flooding, broadcast domains and collision domains.
- Configure access ports, trunks, the native VLAN, voice VLANs and 802.1Q tagging in a scenario.
- Explain spanning tree roles, port states, RSTP and protection features such as BPDU guard.
- Choose port settings: speed, duplex, MTU, link aggregation, PoE and port security.

Key takeaways:

- Switches learn MAC addresses and flood unknown and broadcast frames within a VLAN.
- VLANs separate broadcast domains; trunks carry several VLANs with 802.1Q tags.
- Spanning tree blocks redundant paths to stop loops; RSTP converges quickly.
- Edge port features (PortFast, BPDU guard) protect access ports.
- Speed, duplex, MTU, link aggregation and PoE settings must match the connected device.
:::
