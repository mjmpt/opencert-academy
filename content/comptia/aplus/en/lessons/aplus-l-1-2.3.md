---
id: aplus-l-1-2.3
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-2.3]
lang: en
title: "Wireless protocols: Wi-Fi standards, bands, channels, Bluetooth, NFC and RFID"
summary: "How the 802.11 Wi-Fi generations compare, what the 2.4, 5 and 6 GHz bands mean for range and speed, how channels avoid interference, and where Bluetooth, NFC and RFID fit."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/11/
    title: "IEEE 802.11 Wireless LAN Working Group"
    checked: 2026-11-24
    expect: ["802.11"]
  - url: https://www.wi-fi.org/discover-wi-fi/wi-fi-certified-6
    title: "Wi-Fi CERTIFIED 6 (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wi-fi 6"]
  - url: https://www.wi-fi.org/discover-wi-fi/wi-fi-certified-7
    title: "Wi-Fi CERTIFIED 7 (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wi-fi 7"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A co-working space has complaints that Wi-Fi is "slow and drops" on the upper floor. A site survey shows the access points run only on 2.4 GHz, all on channel 6, at full power. Thirty laptops and dozens of phones fight for airtime, and a neighbor's network is also on channel 6. The manager asks whether buying "Wi-Fi 7" access points will fix it. You need to explain the standards, bands and channels before anyone spends money.
:::

## What you need to know

### 802.11 generations

The IEEE 802.11 working group writes the Wi-Fi standards; the Wi-Fi Alliance certifies products and gave the newer ones generation names.

| Standard | Name | Bands | Notes |
|---|---|---|---|
| 802.11a | (none) | 5 GHz | Early 5 GHz standard |
| 802.11b | (none) | 2.4 GHz | Early, slow |
| 802.11g | (none) | 2.4 GHz | Faster successor to b |
| 802.11n | Wi-Fi 4 | 2.4 and 5 GHz | Introduced MIMO |
| 802.11ac | Wi-Fi 5 | 5 GHz | Wider channels, MU-MIMO downlink |
| 802.11ax | Wi-Fi 6 / 6E | 2.4, 5 GHz; 6E adds 6 GHz | OFDMA, better in dense areas |
| 802.11be | Wi-Fi 7 | 2.4, 5 and 6 GHz | Multi-link operation, 320 MHz channels |

The headline speeds are theoretical maximums. Real throughput depends on distance, interference, channel width, client capability and how many devices share the airtime. A Wi-Fi 7 AP gives no benefit to a Wi-Fi 5 laptop beyond what Wi-Fi 5 supports.

### Bands: range versus capacity

- **2.4 GHz**: longest range and best wall penetration, but only three non-overlapping 20 MHz channels in most regions (**1, 6 and 11**) and lots of interference from microwaves, Bluetooth and neighbors.
- **5 GHz**: many more channels and higher speed, shorter range. Some channels require **DFS** (dynamic frequency selection) to avoid radar, so APs may change channel suddenly.
- **6 GHz** (Wi-Fi 6E and 7): a large block of clean spectrum, highest capacity, shortest range, requires WPA3.

### Channels and channel width

APs near each other should use different, non-overlapping channels. Wider channels (40, 80, 160, 320 MHz) give more speed per client but use up more spectrum, so in busy areas 20 or 40 MHz on 5 GHz often performs better overall. Setting all APs to maximum power causes more interference and makes clients "stick" to a distant AP; lower power with more APs gives better coverage.

### Other wireless protocols

- **Bluetooth**: short-range personal area networking in 2.4 GHz for headsets, keyboards and wearables. Bluetooth Low Energy (LE) suits battery-powered sensors.
- **NFC**: near-field communication at a few centimeters for payments, badges and pairing.
- **RFID**: radio-frequency identification tags for inventory and access cards. Passive tags are powered by the reader's signal.
- **Zigbee and Z-Wave**: low-power mesh protocols for smart home and building sensors.

### Wireless site surveys and roaming

A **site survey** measures signal strength, noise and channel use across a building. A predictive survey uses floor plans and wall materials to plan AP placement before installation. A passive survey walks the site with a laptop or phone app and records what clients actually see. Plan for a minimum signal level that suits the use, often around -67 dBm for voice and video, with enough overlap between APs for clients to move without dropping. The client, not the AP, decides when to roam, so overlap matters: too little and calls drop between rooms, too much and clients cling to a far AP. Features such as 802.11k, v and r help clients find neighbor APs and roam faster. Materials affect range. Concrete, brick, metal shelving, mirrors, water tanks and elevator shafts block or reflect signal, and 5 and 6 GHz lose more through walls than 2.4 GHz. After changes, survey again and keep the heat maps with the network documentation.

### Wi-Fi for different needs

Not every network needs the newest standard. A warehouse with handheld scanners needs reliable 2.4 or 5 GHz coverage in every aisle more than peak speed. A meeting room full of laptops benefits from 5 and 6 GHz capacity and more APs. Guest Wi-Fi should be a separate SSID on its own VLAN with client isolation, so guests reach the internet but not each other or staff systems. Keep the number of SSIDs low, because each one adds beacon traffic that uses airtime. Three SSIDs (staff, guest, IoT) is a common, workable design for a small office.

## How it works in practice

Plan for the co-working space:

```text
Current: 3 APs, 2.4 GHz only, all on channel 6, max power, 20 MHz
Plan:
  1. Enable 5 GHz on all APs (band steering on)
  2. 2.4 GHz: AP1 ch 1, AP2 ch 6, AP3 ch 11, power medium
  3. 5 GHz: 40 MHz channels, different non-DFS channels where possible
  4. Add one AP upstairs after a survey, wired with PoE
  5. Consider Wi-Fi 6E/7 APs at next refresh; 6 GHz helps newer clients
```

On a Windows laptop, check what the client sees:

```text
C:\> netsh wlan show interfaces
    Radio type             : 802.11ax
    Band                   : 5 GHz
    Channel                : 44
    Receive rate (Mbps)    : 573.5
    Signal                 : 82%
```

`netsh wlan show networks mode=bssid` lists nearby networks with their channels, which helps spot channel overlap with neighbors. On macOS, holding Option while clicking the Wi-Fi icon shows similar details.

After the change, ask the same users to test from the same desks at a busy time of day, and record signal, channel and speed results in the ticket so you can compare them with the original survey.

### Run a controlled check during the busy hour

At 08:00 a technician stands beside the upstairs access point and records a strong signal. The complaints start at 12:30 when the meeting rooms fill up. Before ordering hardware, repeat the test from the desk where calls drop. Use the same laptop, meeting application and destination. Record the associated access point, band, channel and time for each run. Confirm that the installed radios support the proposed bands before attempting the change.

:::predict A wired call stays clear at lunch. A nearby wireless laptop shows a strong signal but the call breaks up. What should the technician measure next?
Check how busy the channel is during the call and whether frames need repeated transmission. The client can hear its access point clearly and still spend much of the call waiting for other devices to finish. A quiet morning test misses that condition.
:::

Change one setting in the pilot area and repeat the lunchtime route. Keep the wired call as a comparison. If both calls now fail together, investigate the shared path before attributing the result to radio settings.

:::warning Common pitfalls
- **Overlapping 2.4 GHz channels.** Use only 1, 6 and 11 for 20 MHz channels.
- **Maximum transmit power everywhere.** It increases interference and sticky clients.
- **Expecting new APs to fix old clients.** Clients limit what you get.
- **Using 160 MHz channels in a crowded building.** Fewer channels mean more contention.
- **Forgetting DFS channel changes.** Radar detection can move an AP off a channel, briefly dropping clients.
:::

:::exam-lens Exam focus
- Compare 802.11 standards and their bands, and match Wi-Fi generation names.
- Explain 2.4, 5 and 6 GHz trade-offs and non-overlapping channels.
- Choose channel width and placement to reduce interference.
- Identify Bluetooth, NFC, RFID and other short-range protocols and their uses.
:::

## Summary

- Wi-Fi 4, 5, 6, 6E and 7 map to 802.11n, ac, ax, ax with 6 GHz, and be.
- 2.4 GHz has range; 5 and 6 GHz have capacity.
- Use channels 1, 6 and 11 on 2.4 GHz and plan 5 GHz channels by AP.
- Lower power and more APs beat one loud AP.
- Bluetooth, NFC and RFID cover short-range needs.
