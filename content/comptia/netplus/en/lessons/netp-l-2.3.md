---
id: netp-l-2.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.3]
lang: en
title: "Wireless devices and technologies: 802.11 standards, channels, antennas and security"
summary: "How to select and configure Wi-Fi: 802.11 generations, 2.4, 5 and 6 GHz bands, channel width and planning, antennas, autonomous and controller-based access points, WPA2 and WPA3, and enterprise authentication."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/11/
    title: "IEEE 802.11 Wireless LAN Working Group"
    checked: 2026-11-24
    expect: ["802.11"]
  - url: https://www.wi-fi.org/discover-wi-fi/security
    title: "Wi-Fi security (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wpa3"]
  - url: https://www.wi-fi.org/discover-wi-fi/wi-fi-certified-6
    title: "Wi-Fi CERTIFIED 6 (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wi-fi 6"]
  - url: https://csrc.nist.gov/glossary/term/wpa3
    title: "WPA3 (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["wpa3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Conference room AP suffers co-channel interference on 2.4 GHz
A dental clinic complains that Wi-Fi in the treatment rooms drops every afternoon, and the guest network in the waiting room is "the same as ours". A site visit shows one consumer router in the office, set to channel 6 on 2.4 GHz with 40 MHz width, a shared WPA2 password printed on the wall, and a microwave in the staff kitchen next to it. The owner wants reliable coverage for tablets in five rooms, a separate guest network and better security. The technician must choose and configure the wireless equipment.
:::

## Compare 802.11 standards, channels, antennas, and WPA3 security

### 802.11 generations

| Standard | Wi-Fi name | Bands | Notes |
|---|---|---|---|
| 802.11n | Wi-Fi 4 | 2.4 and 5 GHz | MIMO, 40 MHz channels |
| 802.11ac | Wi-Fi 5 | 5 GHz | Wider channels (80/160 MHz), downlink MU-MIMO |
| 802.11ax | Wi-Fi 6 / 6E | 2.4, 5 GHz (6E adds 6 GHz) | OFDMA, target wake time, better in dense areas |
| 802.11be | Wi-Fi 7 | 2.4, 5 and 6 GHz | 320 MHz channels in 6 GHz, multi-link operation |

Older 802.11a, b and g are legacy. A network runs at the speed its slowest common features allow, and very old clients can slow an access point.

### Bands and channels

- **2.4 GHz**: longer range, better through walls, but crowded and only three non-overlapping 20 MHz channels in most regions (**1, 6 and 11**). Microwaves, Bluetooth and baby monitors interfere. Use 20 MHz width here.
- **5 GHz**: many more channels, less interference, shorter range. Some channels are **DFS** channels that must move if radar is detected.
- **6 GHz** (Wi-Fi 6E and 7): lots of clean spectrum and wide channels, shortest range, requires WPA3.
- **Channel width**: wider channels (40, 80, 160, 320 MHz) give more speed per client but fewer non-overlapping channels and more interference. In busy buildings, narrower channels on more APs usually work better.
- **Band steering** nudges dual-band clients to 5 or 6 GHz.

### Signal, coverage and antennas

Signal strength is measured in dBm (closer to 0 is stronger; about -67 dBm is a common target for voice and video). **Signal-to-noise ratio** matters as much as strength. **Omnidirectional** antennas cover all around the AP; **directional** antennas (patch, Yagi, parabolic) focus energy for corridors, warehouses or building-to-building links. A **site survey** (passive and active, often with heat maps) finds dead zones, interference and the right AP count before installation. Plan for **capacity** (number of clients and their traffic), not just coverage.

### Access point types

- **Autonomous** APs are configured one by one; fine for very small sites.
- **Controller-based** (lightweight) APs are managed by a wireless LAN controller, on-premises or in the cloud, for central configuration, roaming and channel and power planning.
- **Mesh** APs connect wirelessly to each other where cabling is impossible, at the cost of throughput.
- Most enterprise APs take **PoE** from the switch.

### SSIDs and security

- Each **SSID** is a separate wireless network, often mapped to its own VLAN (staff, guest, IoT). Too many SSIDs waste airtime on beacons.
- **WPA2-Personal** (pre-shared key, AES-CCMP) is common but a shared password is hard to rotate.
- **WPA3-Personal** replaces the PSK handshake with **SAE**, which resists offline password guessing.
- **WPA2 or WPA3-Enterprise** uses **802.1X** with a RADIUS server, so each user or device has its own credentials (EAP-TLS with certificates is the strongest common method).
- **Guest networks** use client isolation, a captive portal and a separate VLAN with internet-only access.
- Avoid WEP, WPA (TKIP) and WPS PIN, which are broken.

### Roaming and client behavior

Clients, not access points, decide when to roam. A laptop often stays connected to a distant AP until the signal is very weak, which is called a **sticky client**. Three amendments help: **802.11k** gives clients a list of neighbor APs, **802.11v** lets the network suggest a better AP, and **802.11r** (fast BSS transition) shortens re-authentication so voice calls survive the move. Set a sensible **minimum data rate** so far-away clients are pushed to closer APs, and keep cells overlapping by about 15 to 20 percent so there is always a next AP to move to. Test roaming by walking with a voice call active.

## Plan overlapping cell coverage without saturating airtime

The technician's plan for the clinic:

1. **Survey**: a quick walk with a survey app shows -78 dBm in treatment rooms 4 and 5, and heavy 2.4 GHz interference near the kitchen.
2. **Equipment**: three ceiling-mounted Wi-Fi 6 APs, managed from a cloud controller, powered by a small PoE switch.
3. **Channels**: 2.4 GHz on channels 1, 6 and 11 at 20 MHz with reduced transmit power; 5 GHz with 40 MHz channels, automatic channel and power assignment.
4. **SSIDs and VLANs**:

| SSID | Security | VLAN | Access |
|---|---|---|---|
| Clinic-Staff | WPA3/WPA2-Enterprise (802.1X, RADIUS) | 10 | Internal systems |
| Clinic-Devices | WPA3-Personal, unique key | 20 | Imaging tablets only |
| Clinic-Guest | Open with captive portal, client isolation | 30 | Internet only |

5. **Switch ports** to the APs are trunks carrying VLANs 10, 20 and 30, with the management VLAN native.

After installation, signal in every room is between -55 and -63 dBm, and the afternoon drops stop: the microwave still affects 2.4 GHz, but the tablets now use 5 GHz.

Prefer 5 GHz and 6 GHz channels with moderate transmit power for high-density offices, verify WPA3-Enterprise (802.1X) for corporate SSIDs, and isolate guest Wi-Fi on a separate VLAN.

:::predict Which three non-overlapping channels should you assign across adjacent 2.4 GHz access points?
Channels 1, 6, and 11 do not overlap in 20 MHz 2.4 GHz operation, minimizing adjacent-channel interference.
:::

:::warning Avoid setting maximum transmit power on dense indoor AP deployments
- **40 MHz channels on 2.4 GHz.** They overlap almost the whole band. Use 20 MHz there.
- **Channels other than 1, 6 and 11 on 2.4 GHz.** Partial overlap causes more interference than sharing a channel.
- **Maximum transmit power everywhere.** Clients stick to distant APs and roam poorly. Tune power with the survey.
- **One shared password for staff.** Leavers keep access. Use 802.1X or per-device keys.
- **Guest SSID on the internal VLAN.** Visitors reach internal systems. Separate and isolate.
- **Skipping the site survey.** Walls, glass, metal and water change coverage. Measure before and after.
:::

:::exam-lens Select wireless bands, channel widths, antennas, and auth methods
- Compare 802.11 standards, bands and channel widths, and choose them for a scenario.
- Plan channels (1, 6, 11 on 2.4 GHz), power and AP placement from a site survey.
- Choose antennas and AP types: autonomous, controller-based, mesh.
- Configure SSIDs, VLAN mapping, WPA2 and WPA3 Personal and Enterprise, guest isolation and captive portals.

Key takeaways:

- Wi-Fi 6, 6E and 7 add efficiency and spectrum; 6 GHz needs WPA3.
- 2.4 GHz has three clean channels; 5 and 6 GHz offer more capacity at shorter range.
- Site surveys, antenna choice and power tuning decide real coverage.
- Controller-based APs centralize configuration and roaming.
- Use WPA3 or 802.1X Enterprise, map SSIDs to VLANs and isolate guests.
:::
