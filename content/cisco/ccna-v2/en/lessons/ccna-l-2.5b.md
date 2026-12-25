---
id: ccna-l-2.5b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.5]
lang: en
title: "Rapid PVST+ port roles and states: root, designated, alternate and backup ports"
summary: "How each port gets a role, how RSTP states differ from classic 802.1D, how link types speed convergence, and how to read the roles in show spanning-tree output."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-12/configuration_guide/lyr2/b_1712_lyr2_9300_cg/configuring_spanning_tree_protocol.html
    title: "Layer 2 Configuration Guide, Cisco IOS XE Dublin 17.12.x (Catalyst 9300 Switches), Configuring Spanning Tree Protocol"
    checked: 2026-12-25
    expect: ["alternate path to the root bridge", "backup role"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Failover Discrepancy: Sub-Second Recovery on Floor 2 vs 30-Second Voice Drop on Floor 5
Every access switch has dual uplinks to `DS1` and `DS2`. During a fiber cut drill, Floor 2 switches over to its alternate uplink in milliseconds with zero dropped VoIP calls, while Floor 5 drops calls for 30 seconds. Understanding **RSTP port roles**, **3 port states**, **Proposal/Agreement synchronization**, and why a **half-duplex `Shr` link** forces RSTP back to legacy timers explains the difference immediately.
:::

## Rapid PVST+ port roles vs port states

Never conflate **Role** (the port's job in the tree) with **State** (whether it forwards frames right now):

| RSTP Port Role | Where it exists | Active function |
|---|---|---|
| **Root (`Root`)** | **Exactly 1 per non-root switch** (Root Bridge has ZERO root ports) | Lowest-cost best path toward the Root Bridge (`FWD`) |
| **Designated (`Desg`)** | **Exactly 1 per Layer 2 segment** (**ALL** ports on Root Bridge are `Desg`) | Forwards BPDUs and frames away from the root onto that segment (`FWD`) |
| **Alternate (`Altn`)** | Non-root switch with redundant uplink | Backup path to the root receiving superior BPDUs from **another switch** (`BLK` / Discarding) |
| **Backup (`Back`)** | Switch patched twice into the **same** shared hub/segment | Backup to a Designated port receiving superior BPDUs from **itself** (`BLK` / Discarding) |

| Classic 802.1D State | Rapid PVST+ (802.1w) State | CLI `Sts` column | Learns MACs? | Forwards data? |
|---|---|---|---|---|
| Disabled / Blocking / Listening | **Discarding** | `BLK` (display alias) | No | No |
| Learning | **Learning** | `LRN` | **Yes** | No |
| Forwarding | **Forwarding** | `FWD` | **Yes** | **Yes** |

## Animated RSTP failover: Root, Designated, Alternate, and Proposal/Agreement

```oca-walkthrough
{
  "id": "ccna-l-2-5b-rstp-flow",
  "mode": "flow",
  "title": "Rapid PVST+ Port Role Election and Instant Alternate-Port Failover",
  "caption": "Watch how SW-F2 elects Gi1/0/49 as Root (FWD), holds Gi1/0/50 as Alternate (Discarding), and promotes Gi1/0/50 to Root (FWD) in sub-second time when the primary fiber fails.",
  "trademark": "Original OpenCert Academy instructional diagram based on IEEE 802.1w Rapid Spanning Tree and Cisco Rapid PVST+. Cisco and CCNA are registered trademarks of Cisco Systems, Inc.",
  "nodes": [
    { "id": "ds1", "label": "DS1 (Root Bridge)", "sub": "Priority 4106 | All ports Desg FWD" },
    { "id": "ds2", "label": "DS2 (Secondary)", "sub": "Priority 8202 | Root via DS1" },
    { "id": "swf2", "label": "SW-F2 (Access)", "sub": "Priority 32778 | P2p uplinks" },
    { "id": "edge", "label": "Host Edge Ports", "sub": "Gi1/0/1-2 Desg FWD (P2p Edge)" }
  ],
  "edges": [
    { "from": "ds1", "to": "ds2" },
    { "from": "ds1", "to": "swf2" },
    { "from": "ds2", "to": "swf2" },
    { "from": "swf2", "to": "edge" }
  ],
  "steps": [
    {
      "active": ["ds1"],
      "label": "Step 1: DS1 wins Root Bridge; all DS1 ports are Designated FWD",
      "note": "DS1 has the lowest Bridge ID (4106). A Root Bridge never has a Root Port; every active port on DS1 is Designated Forwarding."
    },
    {
      "active": ["ds1", "ds2", "swf2"],
      "label": "Step 2: SW-F2 picks Gi1/0/49 (Root FWD) and Gi1/0/50 (Altn BLK)",
      "note": "Gi1/0/49 reaches DS1 at cost 4, while Gi1/0/50 via DS2 costs 4 + 2 = 6. SW-F2 elects Gi1/0/49 as Root (FWD) and parks Gi1/0/50 as Alternate (Discarding/BLK)."
    },
    {
      "active": ["swf2", "edge"],
      "label": "Step 3: Host ports run PortFast (P2p Edge)",
      "note": "Access ports Gi1/0/1-2 carry Edge (PortFast) so they stay FWD immediately and never trigger STP sync or Topology Change flushes when PCs reboot."
    },
    {
      "active": ["ds2", "swf2"],
      "label": "Step 4: Primary fiber cut -> Altn Gi1/0/50 becomes Root FWD instantly",
      "note": "When Gi1/0/49 drops (or misses 3 consecutive 2-second BPDUs = 6 s), RSTP immediately promotes Alternate port Gi1/0/50 to Root FWD without waiting 30 seconds for 802.1D timers."
    }
  ]
}
```

## Link types: why Floor 5 fell back to 30-second timers

Rapid PVST+ achieves sub-second **Proposal / Agreement** convergence **only on `P2p` (point-to-point) full-duplex links** (or `Edge` PortFast host ports):

| Link type (`Type` column) | Auto-detection rule | Convergence behavior |
|---|---|---|
| **`P2p`** (Point-to-Point) | **Full-duplex** switch-to-switch link | Instant RSTP Proposal/Agreement handshake |
| **`Shr`** (Shared) | **Half-duplex** link | **Falls back to slow 30 s 802.1D Listening/Learning timers** |
| **`P2p Edge`** | Access port with **PortFast** | Forwards immediately; excluded from RSTP sync |

Inspecting Floor 5 immediately revealed the root cause:

```text
SW-F5# show spanning-tree vlan 10 | include Shr
Gi1/0/49            Root FWD 4         128.49   Shr
```

Because `Gi1/0/49` negotiated half duplex, RSTP marked it **`Shr`** and disabled Proposal/Agreement. Fixing the duplex mismatch to full duplex (or overriding with `spanning-tree link-type point-to-point`) restores `P2p` sub-second failover.

### Reading `show spanning-tree vlan 10` and steering paths

```text
SW-F2# show spanning-tree vlan 10
Interface           Role Sts Cost      Prio.Nbr Type
------------------- ---- --- --------- -------- --------------------
Gi1/0/1             Desg FWD 4         128.1    P2p Edge
Gi1/0/49            Root FWD 4         128.49   P2p
Gi1/0/50            Altn BLK 4         128.50   P2p
```

To prefer a specific uplink on a non-root switch, lower **`spanning-tree vlan 10 cost <val>`** on the **local receiving port** (or raise cost on the less-preferred port). To break a tie between two equal-cost parallel links to the **same upstream switch** (when not using EtherChannel), lower **`spanning-tree vlan 10 port-priority <val>`** (multiple of 16, default 128) on the **upstream sender's** port.

### Proposal/Agreement sync and why PortFast protects edge stability

Understanding how RSTP synchronizes links in milliseconds explains both its speed and why host edge ports need PortFast:
- **Proposal/Agreement handshake**: when two full-duplex switches (`P2p`) bring up a link, they exchange Proposal and Agreement BPDUs, temporarily blocking other non-edge designated ports for a split second (**sync** operation) to guarantee no transient loop can form before entering `FWD` immediately without any 15-second Listening + 15-second Learning timer.
- **Why `P2p Edge` (PortFast) matters during sync**: edge ports connected to PCs or servers are **excluded from the sync block** and never lose forwarding during an upstream link switchover. Even better, edge ports do **not** generate Topology Change Notifications (TCNs) when a user reboots or unplugs a laptop, preventing unnecessary MAC-table flushes across the entire campus VLAN.
- **Backup (`Back`) vs Alternate (`Altn`) in practice**: `Altn` is common in every dual-homed access closet because `SW-F2` connects to two different upstream switches (`DS1` and `DS2`). `Back` only appears when two ports on the **same switch** hear each other's BPDUs through an unmanaged hub or a looped patch panel, putting the higher-numbered port into `Back BLK`.
- **What happens to MAC tables during an RSTP failover**: when `Gi1/0/49` drops and `Gi1/0/50` jumps immediately from `Altn BLK` to `Root FWD`, RSTP only sends **Topology Change (TC)** flags on non-edge links to age out stale CAM entries on `DS1`, `DS2`, and `SW-F2` without waiting 300 seconds. Compare that with `sh spanning-tree detail` (`Number of topology changes`): if an access switch forgets `portfast` on 40 desk ports, every PC sleep/wake cycle triggers a TCN flood that wipes upstream CAM tables and causes temporary unknown-unicast flooding across the whole floor.
- **Direct link loss vs indirect 6-second BPDU expiration**: when fiber breaks locally on `Gi1/0/49` (loss of signal), IOS XE withdraws `Root` instantaneously (sub-second). When an inline media converter keeps `Gi1/0/49` electrically `up/up` while dropping BPDUs, RSTP waits **3 x Hello (6 seconds)** instead of classic 802.1D's 20-second `Max Age` before promoting `Gi1/0/50` to `Root FWD`.

### Change-window verification and exam-option differentiation

After correcting Floor 5's duplex mismatch on `SW-F5`'s uplink `Gi1/0/49`, run `show interfaces Gi1/0/49 status` to confirm `full` duplex, then run `show spanning-tree vlan 10` on `SW-F5` to confirm `Type` changed from `Shr` to **`P2p`**, `Gi1/0/49` holds **`Root FWD`**, and `Gi1/0/50` holds **`Altn BLK`**. Always verify both primary and secondary VLANs separately (for example VLAN 10 vs VLAN 30) because per-VLAN RSTP may hold opposite uplink ports as Root and Alternate across balanced VLANs. On CCNA exam questions, reject answers claiming the Root Bridge has a Root Port, claiming `BLK` in `show spanning-tree` means 802.1D instead of RSTP Discarding, or configuring `port-priority` on the local downstream switch rather than the upstream sender.

On `SW-A` (non-root), `Gi1/0/49` connects to Root Bridge `DS1` (1 Gbps, cost 4), and `Gi1/0/50` connects to `DS2` (1 Gbps, total cost to root = 6). On `SW-A`, what are the exact RSTP roles and states of `Gi1/0/49` and `Gi1/0/50`?

:::predict Predict the port role and state before checking:
`Gi1/0/49` is **Root Port (`Root`) in Forwarding (`FWD`)** state (lowest cost `4`), and `Gi1/0/50` is **Alternate Port (`Altn`) in Discarding (`BLK`)** state (backup path to root).
:::

:::warning Common Rapid PVST+ port role & state pitfalls
- **Assuming the Root Bridge has a Root Port**: a Root Bridge has **zero** Root Ports; **every** active port on the Root Bridge is **Designated (`Desg FWD`)**.
- **Thinking `BLK` in `show spanning-tree` means the switch is stuck in legacy 802.1D**: IOS XE prints `BLK` in the `Sts` column even in Rapid PVST+ to represent the **Discarding** state.
- **Confusing Alternate Port with Backup Port**: Alternate = backup path to the root via a **different switch**; Backup = redundant link from the **same switch** into a shared hub/segment.
- **Forgetting why a half-duplex uplink (`Shr`) converges slowly**: half duplex disables RSTP's Proposal/Agreement handshake and forces legacy 30-second timers.
- **Changing `port-priority` on the local downstream switch instead of the upstream sender**: Root Port tie-breaking compares the **upstream sender's** port priority (`Prio.Nbr`), not the local port's.
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.5 RSTP roles & states checklist
- Assign exact RSTP port roles (`Root`, `Desg`, `Altn`, `Back`) across multi-switch topologies using lowest root path cost, lowest sender BID, lowest sender port priority, and lowest port number.
- Map the 3 RSTP states (Discarding/`BLK`, Learning/`LRN`, Forwarding/`FWD`) to classic 802.1D states and explain Proposal/Agreement vs 3-BPDU (6 s) neighbor loss detection.
- Interpret `show spanning-tree vlan <id>` (`P2p`, `Shr`, `P2p Edge`) and diagnose slow failover caused by half-duplex `Shr` links.
:::
