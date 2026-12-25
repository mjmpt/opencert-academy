---
id: ccna-l-1.5b
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.5]
lang: en
title: "RF characteristics and causes of interference: signal strength, SNR, attenuation and common sources"
summary: "How to read signal strength and signal-to-noise ratio, what attenuates a signal, and how to recognize co-channel, adjacent-channel and non-Wi-Fi interference."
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

:::brief Warehouse Incident: Video Calls Freeze With "Full Signal Bars" Whenever Forklifts Pass
Warehouse supervisors report that voice and video calls freeze whenever electric forklifts pass the north aisle, even though handheld devices display full Wi-Fi bars (`-58 dBm`). Last year's site survey was conducted in an empty building before tall steel pallet racks were installed. Reading **dBm**, **noise floor**, **SNR**, **attenuation**, and **non-Wi-Fi interference** exposes everything those signal bars hide.
:::

## Decibel power scale (dBm), noise floor, and SNR

Received wireless signal strength (**RSSI**) is measured in **dBm** (decibels relative to 1 milliwatt), a **logarithmic** scale where values closer to `0` are stronger:

| Received signal (dBm) | Quality tier | Operational suitability |
|---|---|---|
| **`-30` to `-50 dBm`** | Excellent | Maximum modulation rates |
| **`-65` to `-67 dBm`** | Good (design edge) | Standard minimum target for **voice and real-time video** |
| **`-70 dBm`** | Fair | Acceptable edge for general web/data |
| **`-80 dBm`** | Weak | Severe rate drops and high frame retries |
| **`-90` to `-95 dBm`** | Noise floor | Unusable background RF energy |

**Rule of 3s and 10s** (memorize for CCNA):
- **`+3 dB`** = **2x** power; **`-3 dB`** = **1/2** power.
- **`+10 dB`** = **10x** power; **`-10 dB`** = **1/10** power (moving from `-60 dBm` to `-70 dBm` loses **90%** of received power).

### Why SNR beats RSSI alone

**Signal-to-Noise Ratio (SNR)** equals Signal (dBm) minus Noise Floor (dBm), expressed in **dB**:
- Signal `-65 dBm` over a clean `-92 dBm` noise floor -> **SNR = `27 dB`** (healthy for voice and high-speed data; common targets are `>= 20 to 25 dB` for data and `>= 25 dB` for voice).
- Signal `-60 dBm` ("strong bars") over a noisy `-72 dBm` floor -> **SNR = `12 dB`** (crippled throughput and constant retries despite strong bars).

## Attenuation, reflection, refraction, absorption, and multipath

Radio waves weaken naturally with distance (**Free-Space Path Loss**) and whenever they strike physical building materials (**attenuation**):

| Obstacle / Material | RF behavior | Impact on 2.4 / 5 / 6 GHz |
|---|---|---|
| **Drywall, clear glass** | Low attenuation (~3 to 4 dB) | Passes cleanly with minor loss |
| **Brick, concrete, cinderblock** | High attenuation (~8 to 15+ dB) | Strongly blocks 5 and 6 GHz cells |
| **Metal racks, elevator shafts, mirrors** | **Reflection** + severe blocking | Creates dead shadows and bounces signals into **multipath** echoes |
| **Water, fish tanks, human crowds** | **Absorption** (especially near 2.4 GHz) | Noticeably weakens coverage in crowded auditoriums/warehouses |

Higher frequencies suffer greater free-space path loss and wall attenuation, explaining why 5 GHz and 6 GHz cells shrink faster than 2.4 GHz. **Multipath** occurs when reflected copies of the same signal arrive out of phase; modern **MIMO** antennas leverage moderate multipath, yet heavy metallic reflections in narrow warehouse aisles still trigger CRC failures and retries.

### Directional vs omnidirectional antennas and minimum data rates

Two practical RF adjustments fix warehouse and auditorium instability faster than increasing transmit power:
- **Antenna selection**: standard indoor ceiling APs use **omnidirectional** antennas radiating in a wide donut pattern for open offices. Narrow warehouse pallet aisles or long corridors benefit from **patch / directional** antennas that focus RF energy straight down the aisle rather than reflecting off steel racking above and behind the AP.
- **Disabling slow legacy rates (`1, 2, 5.5, 11 Mbps`)**: because 802.11 uses shared half-duplex airtime, one distant client transmitting management beacons or retries at `1 Mbps` or `6 Mbps` occupies the channel far longer than a nearby client at `400 Mbps`. Disabling the lowest legacy data rates encourages sticky clients to roam smoothly to the closer AP.

## Separating interference types from controller telemetry

| Interference category | Root source | Exact controller / RF clue |
|---|---|---|
| **Co-channel contention** | Nearby APs on the **exact same channel** | High channel utilization, normal `-92 dBm` noise floor, lower throughput |
| **Adjacent-channel interference** | Overlapping channels (e.g., 2.4 GHz ch 1 & 4) | High frame corruption & retries |
| **Non-Wi-Fi interference** | **Microwave ovens (~2.45 GHz)**, Bluetooth, cordless phones, analog cameras, forklift/HVAC motors | **Raised noise floor** (`-80 dBm` or higher), sudden retry spikes at specific times/locations |
| **Hidden node** | Two clients hear the AP but cannot hear each other | Collisions invisible to transmitting clients |
| **Sticky client** | Client clings to a distant weak AP instead of roaming | Single client drops to 6 Mbps, burning huge airtime for the entire cell |

### Reading the warehouse controller diagnostics

```text
Client 4c:ab:11:22:33:44
  Connected AP: WH-AP-07  Band: 5 GHz  Channel: 100 (20 MHz)
  RSSI: -58 dBm   SNR: 34 dB   Data rate: 390 Mbps   Retries: 6%

AP WH-AP-07 radio 2.4 GHz
  Channel 6   Utilization: 78%   Noise floor: -81 dBm
  Interference: non-Wi-Fi 41% (suspected motor / microwave)
```

Notice the smoking gun: the 5 GHz radio is spotless (`SNR 34 dB`, `6%` retries), while the 2.4 GHz radio shows a **raised `-81 dBm` noise floor** and **41% non-Wi-Fi interference** triggered by forklift motors and a nearby microwave. Confirm the wired switch uplink first (`show interfaces Gi1/0/9` showing `0 CRC / 0 input errors`), then move voice/video SSIDs to 5 GHz, enable band steering, shift 2.4 GHz off channel 6 onto 1 or 11 at 20 MHz, and deploy directional/lower-power aisle APs designed for stocked metal racks. Raising **minimum mandatory data rates** also prevents distant low-rate clients (e.g., 6 Mbps frames consuming ~65x more airtime than 400 Mbps frames) from dragging down the entire cell.

### Change-window verification and exam-option differentiation

After re-tuning the warehouse RF profile, capture a post-change baseline during active forklift shifts rather than during an empty evening window: verify 5 GHz SNR stays at or above `25 dB` for voice scanners, confirm retries drop below `10%`, and check `show interfaces Gi1/0/9` on the wired switch for zero PoE resets or CRC growth. On CCNA scenario questions, match **raised noise floor (`-80 dBm` or worse)** directly to **non-Wi-Fi interference** (microwaves, motors, wireless cameras), whereas **high channel utilization with a normal `-92 dBm` noise floor** points to **co-channel contention** from overlapping APs on the same channel.

A voice handset measures RSSI `-62 dBm` on 2.4 GHz channel 6 while a nearby break-room microwave raises the local noise floor to `-76 dBm`.

:::predict Calculate SNR before checking: will voice calls stay stable here?
`SNR = (-62) minus (-76) =` **`14 dB`**. Even though `-62 dBm` passes the `-67 dBm` RSSI guideline and displays strong signal bars, an SNR of **`14 dB`** falls well below the `~25 dB` voice target, causing jitter, high retries, and dropped audio.
:::

:::warning Common RF and interference troubleshooting pitfalls
- **Trusting OS Wi-Fi signal bars alone**: bars measure RSSI only and completely ignore a high noise floor or 80% channel utilization.
- **Turning up AP transmit power to overcome non-Wi-Fi interference**: fails to improve client-to-AP SNR at the receiver and worsens co-channel overlap.
- **Running a site survey in an empty warehouse**: stocked metal racks, liquid inventory, and human bodies radically alter real attenuation and reflections.
- **Forgetting the dB math (`3 dB = 2x`, `10 dB = 10x`)**: `-60 dBm` is **10 times stronger** than `-70 dBm`, not 14% stronger.
- **Ignoring wired uplink counters before tuning RF**: always confirm `0 CRC` and healthy PoE on the switch port first.
:::

:::exam-lens CCNA 200-301 v2.0 objective 1.5 RF & interference checklist
- Interpret dBm signal thresholds (`-67 dBm` voice, `-70 dBm` data), apply the `3 dB` (2x) and `10 dB` (10x) power rules, and calculate SNR (RSSI minus Noise Floor).
- Match building materials (drywall, concrete, metal, water/people) to attenuation, reflection, absorption, and multipath behavior.
- Diagnose co-channel, adjacent-channel, non-Wi-Fi (microwave/Bluetooth/motors), hidden-node, and sticky-client symptoms from RSSI, SNR, noise floor, utilization, and retry metrics.
:::
