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

## Scenario

A clinic complains that Wi-Fi is fine in the morning and unusable by noon. A site survey shows every access point on channel 6 in the 2.4 GHz band, 40 MHz wide, in a building where the neighbor's network also uses channel 6. You must rebuild the channel plan, decide what to do with each band, and explain to the clinic manager why more transmit power would have made things worse.

## What you need to know

### Radio basics

Wi-Fi is defined by the IEEE 802.11 family. Access points (APs) and clients share a radio channel using carrier sense with collision avoidance (CSMA/CA): a station listens, waits for the channel to be free and then transmits. Only one station transmits at a time on a channel, so Wi-Fi behaves like a shared half-duplex medium. More devices on one channel means less airtime for each.

### Bands

| Band | Channels (20 MHz) | Strengths | Weaknesses |
|---|---|---|---|
| **2.4 GHz** | 1 to 13 (1 to 11 in the US). Only 1, 6 and 11 do not overlap | Longer range, goes through walls well, supported by old devices | Only three clean channels, crowded, shared with Bluetooth, microwave ovens and cordless devices |
| **5 GHz** | Many 20 MHz channels, grouped in sub-bands. Some need radar detection (DFS) | More channels, less noise, higher speed | Shorter range, weaker through walls |
| **6 GHz** | Many channels, only for Wi-Fi 6E and newer | Clean spectrum, wide channels | Shortest range, needs newer clients, WPA3 required |

Use the 5 and 6 GHz bands for capable clients and leave 2.4 GHz for legacy devices and coverage. Many designs use **band steering** to nudge dual-band clients to 5 GHz.

### Channel width

A channel is 20 MHz wide by default. 802.11n and later can bond channels into 40, 80 and (802.11ac and ax) 160 MHz for more speed. Wider channels need more spectrum, so fewer non-overlapping channels remain and more neighbors collide. In enterprise cells, 20 or 40 MHz in 5 GHz is common. 80 MHz is reserved for low-density areas. In 2.4 GHz, always use 20 MHz.

### Channel planning

APs that are close and on the same channel are **co-channel** neighbors. They do not interfere in the radio sense, but they share the same airtime, so capacity drops (co-channel contention). APs on partly overlapping channels, such as channels 1 and 3 in 2.4 GHz, corrupt each other's frames. That is **adjacent-channel interference** and it is worse than co-channel sharing. This is why only 1, 6 and 11 are used.

A good plan places the same channel as far apart as possible and keeps neighbors on different channels. Reduce transmit power on APs so cells shrink instead of overlapping.

### Standards in practice

| Name | Standard | Bands |
|---|---|---|
| Wi-Fi 4 | 802.11n | 2.4 and 5 GHz |
| Wi-Fi 5 | 802.11ac | 5 GHz |
| Wi-Fi 6 | 802.11ax | 2.4 and 5 GHz |
| Wi-Fi 6E | 802.11ax | adds 6 GHz |
| Wi-Fi 7 | 802.11be | 2.4, 5 and 6 GHz |

Newer standards add higher modulation, more spatial streams and multi-user features. A client can only use what both ends support, so one old client does not slow others as much as it did, but it still consumes more airtime at a low rate.

### Components and names

- **SSID**: the network name that clients see. One AP can broadcast several SSIDs, each mapped to a VLAN.
- **BSSID**: the MAC address of an SSID on one radio. The radio-level identity.
- **ESS (extended service set)**: several APs with the same SSID that clients can roam between.
- **Autonomous AP**: configured on its own, used in very small networks.
- **Lightweight AP with a wireless LAN controller (WLC)**: the controller holds the configuration and policy, and the AP builds a CAPWAP tunnel to it. Cloud-managed APs get configuration from a cloud service instead.

## How it works in practice

Rebuild the clinic plan. The floor has six APs along a corridor.

```
Band   AP1   AP2   AP3   AP4   AP5   AP6
2.4G   1     6     11    1     6     11    (20 MHz, power low, only for legacy devices)
5G     36    52    100   149   44    60    (20 MHz, power medium)
```

Changes made in the controller or AP: set 2.4 GHz width to 20 MHz, spread channels so no two neighbors share one, drop the minimum data rates so slow legacy rates are not offered (this shrinks the cell and keeps slow clients out of the airtime), and enable band steering. On an access port for an AP that is controller-managed, the switch only needs power and a VLAN:

```
SW1(config)# interface GigabitEthernet1/0/21
SW1(config-if)# description AP-CLINIC-1
SW1(config-if)# switchport mode access
SW1(config-if)# switchport access vlan 50
SW1(config-if)# spanning-tree portfast
SW1(config-if)# power inline auto
```

Check the AP is powered and linked:

```
SW1# show power inline GigabitEthernet1/0/21
Interface Admin  Oper       Power(Watts)   Device              Class Max
Gi1/0/21  auto   on         15.4           AIR-AP2802I         4     30.0
```

If the AP shows `off` or draws less than it requests, the switch budget or the cable is the issue, not the radio.

### Why more power failed

Raising AP transmit power makes the cell larger, but the client's transmit power is fixed and lower. The client hears the AP, while the AP cannot hear the client. The link becomes lopsided, retries rise and more cells overlap. Match AP power to the weakest important client.

## Common pitfalls

- **Using channels 2 to 5 or 7 to 10 in 2.4 GHz.** They overlap with the three clean channels.
- **Wide channels everywhere.** 80 MHz everywhere leaves too few channels and causes contention in dense areas.
- **Assuming 5 GHz covers as far as 2.4 GHz.** It does not, so plan more APs or check cell edges.
- **Maximum power on every AP.** It creates large overlapping cells and sticky clients.
- **Ignoring DFS.** A 5 GHz channel that must yield to radar can change without warning. Check the controller log when clients drop at the same time.
- **One SSID per use case without VLAN mapping.** The SSID should land in the intended VLAN and policy.

## Exam focus

- Compare 2.4, 5 and 6 GHz in range, channel count and interference.
- Pick non-overlapping channels and an appropriate channel width.
- Name the roles of SSID, BSSID, ESS, autonomous AP, controller and CAPWAP.
- Explain why a bigger channel or more power can lower, not raise, user experience.

## Summary

- Wi-Fi is shared half-duplex airtime governed by CSMA/CA.
- In 2.4 GHz, use channels 1, 6 and 11 at 20 MHz. 5 and 6 GHz offer more channels.
- Wider channels give speed in quiet places and contention in crowded ones.
- Lower transmit power and a good channel plan beat high power and a poor plan.
- Controller-based APs use CAPWAP. The switch gives them a VLAN, PoE and a PortFast access port.
