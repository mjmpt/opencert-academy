---
id: ccna-l-1.5
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.5]
lang: en
title: "Wireless principles: bands, channels and channel width, standards and network components"
summary: "How Wi-Fi uses the 2.4, 5 and 6 GHz bands, why channel plans matter, what channel width costs, and how access points, SSIDs and controllers fit together."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.11/7028/
    title: "IEEE 802.11, Wireless LAN"
    checked: 2026-11-23
    expect: ["Wireless LAN"]
  - url: https://csrc.nist.gov/pubs/sp/800/153/final
    title: "NIST SP 800-153, Guidelines for Securing Wireless Local Area Networks"
    checked: 2026-11-23
    expect: ["wireless"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Clinic Wi-Fi Escalation: Every AP Set to 2.4 GHz Channel 6 at 40 MHz Width
Clinic staff report crisp Wi-Fi at 08:00 and complete stalls by noon when patient tablets fill the waiting room. A quick survey shows every access point blasted at maximum transmit power on **2.4 GHz channel 6 (40 MHz wide)** right next to a neighboring tenant also on channel 6. Fixing the design requires understanding IEEE 802.11 CSMA/CA shared airtime, band trade-offs across 2.4 / 5 / 6 GHz, non-overlapping channel reuse, and CAPWAP controller architecture.
:::

## Shared half-duplex airtime (CSMA/CA) and Wi-Fi bands

Unlike full-duplex switched Ethernet, IEEE 802.11 wireless behaves like a **half-duplex shared medium** regulated by **CSMA/CA (Carrier Sense Multiple Access with Collision Avoidance)**. Only one radio (AP or client) transmits on a channel at any instant; every additional station competing on the same channel shrinks available airtime.

| Frequency band | Non-overlapping 20 MHz channels | Coverage & penetration | Key operational trade-offs |
|---|---|---|---|
| **2.4 GHz** | **Only 3 (`1, 6, 11`)** | Longest range, penetrates walls best | Severely crowded; shared with Bluetooth, microwaves, cordless devices; **always use 20 MHz width** |
| **5 GHz** | **20+ clean channels** (some require DFS radar detection) | Medium range, faster attenuation through walls | Primary enterprise workhorse; **20 or 40 MHz** typical in dense offices |
| **6 GHz** | Dozens of wide clean channels (Wi-Fi 6E / Wi-Fi 7 only) | Shortest range | Zero legacy clients; **WPA3 mandatory**; supports clean 80 / 160 MHz channels |

| Marketing name | IEEE 802.11 amendment | Supported bands |
|---|---|---|
| Wi-Fi 4 | **802.11n** | 2.4 and 5 GHz |
| Wi-Fi 5 | **802.11ac** | **5 GHz only** |
| Wi-Fi 6 | **802.11ax** | 2.4 and 5 GHz |
| Wi-Fi 6E | **802.11ax** (6 GHz extension) | 2.4, 5, and **6 GHz** |
| Wi-Fi 7 | **802.11be** | 2.4, 5, and 6 GHz |

## Channel width, co-channel contention, and adjacent-channel interference

- **Channel bonding (20 -> 40 -> 80 -> 160 MHz)**: doubles peak theoretical throughput per step, yet consumes twice as much spectrum and cuts the number of independent non-overlapping channels in half. Using 40 MHz in 2.4 GHz swallows two-thirds of the entire band; using 80 MHz in dense offices forces neighboring APs onto the same frequencies.
- **Co-channel contention (CCI)**: two nearby APs on the **exact same channel** hear each other politely via CSMA/CA and take turns, reducing throughput.
- **Adjacent-channel interference (ACI)**: two nearby APs on **partially overlapping channels** (such as 2.4 GHz channels 1 and 3) **cannot decode each other's preambles** and transmit on top of one another, corrupting frames and causing severe retries. **ACI is far worse than CCI**, which is why 2.4 GHz plans must stick strictly to channels **`1, 6, and 11`** at `20 MHz`.
- **Why cranking AP power backfires**: client phones and tablets transmit at fixed lower power (`12 to 15 dBm`). Turning AP power up to maximum (`23 dBm`) creates **asymmetric links** (client hears AP beacons clearly, AP cannot hear weak client replies), sticky clients that refuse to roam, and oversized overlapping cells.

### Local mode vs FlexConnect and roaming domains

Enterprise WLC deployments also distinguish how APs forward user traffic once associated:
- **Local mode (central switching)**: every wireless frame travels inside the **CAPWAP data tunnel (UDP 5247)** from the AP to the WLC before reaching the wired LAN. Because the switch port only carries the AP's management IP and CAPWAP packets, the Catalyst port stays a simple **access port** with PoE and `spanning-tree portfast`.
- **FlexConnect (local switching at remote branches)**: control frames still terminate on the central WLC over WAN (`UDP 5246`), yet user data switches locally onto branch VLANs straight from the AP's switch port. Remote FlexConnect ports therefore require an **802.1Q trunk** carrying every SSID VLAN plus a matching native management VLAN, allowing branch users to stay online even if the WAN link to the WLC drops temporarily.

## Core Wi-Fi architecture components

| Component / Term | Operational definition |
|---|---|
| **SSID** | Human-readable wireless network name (`CORP`, `GUEST`); one AP broadcasts multiple SSIDs mapped to separate VLANs |
| **BSSID** | Layer 2 **MAC address of one SSID on one specific AP radio** |
| **ESS (Extended Service Set)** | Multiple APs sharing the **same SSID** across separate non-overlapping channels to enable smooth client roaming |
| **Autonomous AP** | Standalone AP configured individually; suits tiny 1-to-3 AP sites |
| **Lightweight AP + WLC (CAPWAP)** | Thin APs form **CAPWAP** tunnels (UDP **5246** control, UDP **5247** data) to a central Wireless LAN Controller (WLC) for unified RF, security, and roaming policy |
| **Cloud-managed AP** | Receives policy and monitoring over HTTPS from a cloud dashboard while switching user traffic locally |

## Rebuilding the clinic channel plan and Catalyst switch port

```text
Band   AP1   AP2   AP3   AP4   AP5   AP6
2.4G   1     6     11    1     6     11    (20 MHz, low power, legacy clients only)
5G     36    52    100   149   44    60    (20 MHz, medium power, band steering on)
```

For a local-mode lightweight AP tunneling all SSIDs via CAPWAP back to a WLC, the Catalyst access switch only needs a single access VLAN, PortFast, and PoE:

```text
SW1(config)# interface GigabitEthernet1/0/21
SW1(config-if)# description AP-CLINIC-1
SW1(config-if)# switchport mode access
SW1(config-if)# switchport access vlan 50
SW1(config-if)# spanning-tree portfast
SW1(config-if)# power inline auto

SW1# show power inline GigabitEthernet1/0/21
Interface Admin  Oper       Power(Watts)   Device              Class Max
Gi1/0/21  auto   on         15.4           AIR-AP2802I         4     30.0
```

Verify `Oper` is `on` and drawn wattage matches the AP's PoE class (`Class 4` = 802.3at PoE+ up to 30 W); insufficient PoE budget causes radios to disable spatial streams or boot-loop.

### Change-window verification and exam-option differentiation

After updating the clinic's channel plan and switch PoE budgets, validate three operational checks before signing off:
1. Run `show power inline` on the access switch and confirm total chassis PoE budget has comfortable headroom so all APs negotiate full radio chains (`30 W` PoE+ or higher for modern Wi-Fi 6/6E APs).
2. Confirm on the WLC RF summary that neighboring 2.4 GHz APs sit strictly on channels `1, 6, 11` at `20 MHz`, while 5 GHz cells reuse non-overlapping `20 MHz` or `40 MHz` channels without relying on DFS channels next to helipads or coastal radar.
3. On CCNA scenario questions, keep **SSID** (network name), **BSSID** (single AP radio MAC for that SSID), and **ESS** (multiple APs sharing one SSID for roaming) cleanly separated, and remember **802.11ac (Wi-Fi 5)** operates exclusively in **5 GHz** while **6 GHz** mandates **WPA3**.

AP3 is operating on 5 GHz channel `52` (a **DFS** channel) near a hospital helipad, and the WLC log shows a channel move to channel `149` at 14:05.

:::predict Diagnose before changing RF settings: why did all clients on AP3 drop simultaneously at 14:05?
Channel `52` lies in the **Dynamic Frequency Selection (DFS)** sub-band shared with weather/aviation radar. When AP3 detected a radar pulse, regulatory rules forced it to immediately vacate channel `52` and shift clients to a non-DFS channel (`149`).
:::

:::warning Common wireless design and CCNA pitfalls
- **Choosing channels 2, 3, 4, 5, 7, 8, 9, or 10 in 2.4 GHz**: causes destructive adjacent-channel interference; stick strictly to **`1, 6, 11`** at `20 MHz`.
- **Setting 80 MHz channels across a crowded office**: eliminates non-overlapping channel reuse and drives up co-channel contention.
- **Maximizing AP transmit power to "fix" dead zones**: produces asymmetric links and sticky clients; add APs at lower matched power instead.
- **Forgetting `802.11ac` (Wi-Fi 5) is 5 GHz only**: 2.4 GHz support exists in 802.11n (Wi-Fi 4), 802.11ax (Wi-Fi 6), and 802.11be (Wi-Fi 7), not 802.11ac.
- **Forgetting CAPWAP ports**: UDP **5246** carries CAPWAP control traffic and UDP **5247** carries CAPWAP data traffic.
:::

:::exam-lens CCNA 200-301 v2.0 objective 1.5 wireless principles checklist
- Compare 2.4 GHz (`1, 6, 11`, 20 MHz), 5 GHz (more channels, DFS), and 6 GHz (Wi-Fi 6E/7, WPA3 required) across range, wall penetration, and channel availability.
- Contrast co-channel contention (same channel, polite sharing) vs adjacent-channel interference (overlapping channels, frame corruption) and explain channel width and transmit-power trade-offs.
- Define SSID, BSSID, ESS, Autonomous AP, Lightweight AP + WLC (CAPWAP UDP 5246/5247), and verify AP PoE status with `show power inline`.
:::
