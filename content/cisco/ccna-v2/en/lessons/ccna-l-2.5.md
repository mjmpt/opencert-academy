---
id: ccna-l-2.5
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-2.5]
lang: en
title: "Spanning tree basics: why loops happen, root bridge election and Rapid PVST+ configuration"
summary: "What a Layer 2 loop does to a network, how a switch becomes the root bridge, how path cost and priority decide the topology, and how to configure and verify Rapid PVST+."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.1Q/10323/
    title: "IEEE 802.1Q, Bridges and Bridged Networks"
    checked: 2026-11-23
    expect: ["Bridges and Bridged Networks"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3, Standard for Ethernet"
    checked: 2026-11-23
    expect: ["Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Campus Outage Post-Mortem: Unmanaged Switch Loop & Closet Switch Elected Root Bridge
A school network ground to a halt when an unmanaged desktop switch was patched into two wall jacks, and post-mortem checks revealed that an 8-year-old 100 Mbps closet switch had silently become the STP Root Bridge simply because its aging MAC address was numerically lowest. Eliminating Layer 2 broadcast storms and steering traffic efficiently through core switches starts with **Rapid PVST+**, **Bridge ID priority**, and **path cost**.
:::

## Why Layer 2 loops melt networks and how STP versions compare

Unlike IP packets (which carry a TTL that decrements at every router hop), **Ethernet Layer 2 frames have no TTL**. In an unblocked redundant switch triangle, a single ARP broadcast circulates endlessly, multiplying at every switch until 100% of link bandwidth and switch CPU collapse (**broadcast storm**), while switches constantly overwrite their CAM tables as the same source MAC arrives on alternating ports (**MAC address flapping**). Spanning Tree computes a single loop-free logical tree by blocking redundant ports and unblocking them automatically if an active link fails.

| STP flavor | Basis | Instances | Typical failover speed |
|---|---|---|---|
| **PVST+** | Classic IEEE 802.1D (Cisco per-VLAN) | 1 tree per VLAN | Slow (**30 to 50 s** timers) |
| **Rapid PVST+** | **IEEE 802.1w RSTP** (Cisco per-VLAN, CCNA focus) | 1 tree per VLAN | **Sub-second to ~2 s** |
| **MSTP** | IEEE 802.1s (open standard) | Groups multiple VLANs per instance | Fast (scales to hundreds of VLANs) |

Enable Rapid PVST+ consistently across all switches with **`spanning-tree mode rapid-pvst`** (if a switch connects to a legacy PVST+ neighbor, that port falls back to slow 802.1D timers).

## Root Bridge election: Bridge ID, System ID Extension, and Path Cost

Every switch advertises **BPDUs** every **2 seconds** (Hello Time) containing its **Bridge ID (BID)** per VLAN:

$$\text{Bridge ID} = \text{Configured Priority (multiple of 4096)} + \text{VLAN ID (System ID Extension)} \mid \text{Base MAC Address}$$

- **Lowest Bridge ID wins Root Bridge** (priority compared first; lowest MAC address breaks ties).
- Default configured priority is **`32768`**, so VLAN 1 displays **`32769`** (`32768 + 1`) and VLAN 10 displays **`32778`** (`32768 + 10`).
- **Deterministic root placement**: never leave defaults. Assign explicit priorities (multiples of `4096`, e.g., `4096` for primary core `DS1`, `8192` for secondary core `DS2`) or use macro commands (`spanning-tree vlan 10 root primary` sets `24576` or lower; `root secondary` sets `28672`). Per-VLAN trees let you balance traffic: make `DS1` root for VLANs 10/20 and `DS2` root for VLAN 30.

### IEEE STP Path Cost (Short vs Long methods)

Non-root switches calculate total **Root Path Cost** by summing ingress port costs along the path to the root (lowest total cost wins; ties break by **lowest sender BID -> lowest sender port priority -> lowest sender port number**):

| Link bandwidth | Short cost (default) | Long cost (`spanning-tree pathcost method long`) |
|---|---|---|
| **10 Mbps** | `100` | `2,000,000` |
| **100 Mbps** | `19` | `200,000` |
| **1 Gbps** | **`4`** | `20,000` |
| **10 Gbps** | **`2`** | `2,000` |

Ensure every switch in the Layer 2 domain uses the **same** path-cost method (short or long), or path selection becomes inconsistent.

## Configuring balanced per-VLAN roots and verifying `show spanning-tree`

```text
! DS1: primary root for VLANs 10 & 20, secondary for VLAN 30
DS1(config)# spanning-tree mode rapid-pvst
DS1(config)# spanning-tree vlan 10,20 priority 4096
DS1(config)# spanning-tree vlan 30 priority 8192

! DS2: primary root for VLAN 30, secondary for VLANs 10 & 20
DS2(config)# spanning-tree mode rapid-pvst
DS2(config)# spanning-tree vlan 30 priority 4096
DS2(config)# spanning-tree vlan 10,20 priority 8192
```

Verify root ownership on `DS1` and path cost on access switch `SW-F2`:

```text
DS1# show spanning-tree vlan 10
VLAN0010
  Spanning tree enabled protocol rstp
  Root ID    Priority    4106
             Address     0cd2.9a41.1100
             This bridge is the root
  Bridge ID  Priority    4106   (priority 4096 sys-id-ext 10)
             Address     0cd2.9a41.1100

SW-F2# show spanning-tree vlan 10
  Root ID    Priority    4106
             Address     0cd2.9a41.1100
             Cost        4
             Port        49 (GigabitEthernet1/0/49)
```

Also use `show spanning-tree summary` to confirm `Switch is in rapid-pvst mode` and which VLANs each switch owns as root, and `show spanning-tree detail | include occurr|from` whenever repeated Topology Change Notifications (TCNs) flush MAC tables (most commonly caused by flapping host ports missing PortFast).

### How Root Path Cost and upstream tie-breakers select the winning path

When a non-root switch receives BPDUs on multiple uplinks for the same VLAN, it compares **four deterministic tie-breakers** in exact order:
1. **Lowest cumulative Root Path Cost** toward the Root Bridge: remember every switch adds the **ingress** port cost when a BPDU arrives. A direct 1 Gbps link (`cost 4`) to `DS1` beats a 10 Gbps link (`cost 2`) via `DS2` if `DS2` itself reaches `DS1` over a 100 Mbps link (`total = 2 + 19 = 21`).
2. **Lowest Sender Bridge ID (BID)**: if two paths tie on cumulative cost (for instance both cost `4` or both cost `6`), the switch picks the link connected to the neighbor advertising the lower BID.
3. **Lowest Sender Port Priority (`Prio.Nbr`)**: if two parallel cables connect to the **exact same upstream neighbor** (for instance `Gi1/0/49` and `Gi1/0/50` both wired to `DS1`), the neighbor's BID ties too, so the downstream switch inspects the **upstream sender's** port priority (default `128`, adjustable in multiples of `16`).
4. **Lowest Sender Port Number**: when upstream port priorities also tie at `128`, the downstream switch picks the upstream neighbor's lower port number (for example `Gi1/0/11` beats `Gi1/0/12`).

Notice also why mixing `short` (`1G = 4`, `10G = 2`) and `long` (`1G = 20,000`, `10G = 2,000`) path-cost modes breaks traffic engineering: a switch using `short` cost `4` looks vastly "cheaper" than a switch advertising `long` cost `2,000`, driving traffic across slower 1G backup links instead of 10G/100G cores.

### Change-window verification and exam-option differentiation

During a campus STP standardization window, verify three items across every VLAN before leaving: confirm `show spanning-tree summary` prints `Switch is in rapid-pvst mode` on every Catalyst switch (no fallback to legacy 802.1D), confirm `show spanning-tree vlan 10,20,30` prints `This bridge is the root` on `DS1` for VLANs 10 and 20 and on `DS2` for VLAN 30, and confirm `show spanning-tree detail | include occurr|from` shows zero rapid TCN spikes over a 5-minute soak. On CCNA exam questions, immediately rule out answers that suggest priorities not divisible by `4096` (such as `4000` or `5000`), that run `root primary` on two switches in the same VLAN expecting primary/backup redundancy, or that compare MAC addresses before Bridge Priority.

Three switches run Rapid PVST+ for VLAN 20: Switch A (`priority 32768`, MAC `0001.aaaa.1111`), Switch B (`priority 8192`, MAC `ffff.9999.8888`), Switch C (`priority 8192`, MAC `00aa.1111.2222`).

:::predict Determine the Root Bridge for VLAN 20 before checking:
**Switch C** wins Root Bridge. First compare priority: `8192 + 20 = 8212` (Switch B & C) beats `32788` (Switch A), even though Switch A has the lowest MAC. Between tied priority `8212` switches B and C, lowest MAC (`00aa...` < `ffff...`) elects **Switch C**.
:::

:::warning Common STP root election and configuration pitfalls
- **Leaving default priority `32768` everywhere**: lets the oldest access switch with the lowest factory MAC hijack Root Bridge and hairpin all campus traffic.
- **Entering a priority that is not a multiple of `4096` (such as `5000`)**: IOS XE rejects the command outright (`0, 4096, 8192, ... 61440`).
- **Forgetting the System ID Extension**: seeing `Priority 32778` on VLAN 10 means default `32768 + 10`, not a custom priority.
- **Checking only VLAN 1 in `show spanning-tree`**: in Rapid PVST+, every VLAN runs its own independent root election and blocked ports.
- **Running `spanning-tree vlan 10 root primary` on two switches thinking it builds HA**: the second switch lowers its priority below the first and steals root; configure `root primary` on one and `root secondary` on the other (or explicit `4096` / `8192`).
:::

:::exam-lens CCNA 200-301 v2.0 objective 2.5 STP basics checklist
- Explain why Layer 2 Ethernet frames lack TTL (broadcast storms, MAC flapping) and compare PVST+ (802.1D), Rapid PVST+ (802.1w), and MSTP (802.1s).
- Calculate Bridge IDs (`priority` multiple of 4096 + `sys-id-ext` VLAN ID + MAC), elect the Root Bridge, and apply STP path costs (`10G=2`, `1G=4`, `100M=19`, `10M=100`) and tie-breakers.
- Configure `spanning-tree mode rapid-pvst`, explicit priorities / `root primary` / `root secondary`, and verify root ownership via `show spanning-tree vlan <id>` and `show spanning-tree summary`.
:::
