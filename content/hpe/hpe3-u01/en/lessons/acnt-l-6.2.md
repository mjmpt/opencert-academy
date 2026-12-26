---
id: acnt-l-6.2
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-6.2]
lang: en
title: "RF propagation, channels and interference"
summary: "Radio weakens with distance, obstacles and reflections. Channels are shared airtime slots needing reuse distance. Same channel causes CCI; overlapping channels cause ACI. Power sets cell size and therefore reuse safety. Surveys measure signal, interference and utilisation together."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.11/7028/
    title: "IEEE 802.11, Wireless LAN (IEEE)"
    checked: 2026-12-09
    expect: ["Wireless LAN"]
  - url: https://www.wi-fi.org/discover-wi-fi/wi-fi-certified-6
    title: "Wi-Fi CERTIFIED 6 (Wi-Fi Alliance)"
    checked: 2026-12-09
    expect: ["Wi-Fi 6"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A warehouse WiFi survey shows strong signal at the scanner but terrible throughput, and the spectrum view reveals three neighbouring networks sharing the same channel through thin walls. Signal bars look perfect while applications stall. The technician must explain propagation losses, channel reuse and interference types before the redesign can move a single access point.
:::

:::predict RF review prompt: At position A, signal is −52 dBm, throughput is poor, channel utilisation is 85 percent, and three audible networks use channel 6. Which fault best fits the evidence?
Co-channel contention is the leading explanation. Strong signal confirms coverage, while shared airtime and high utilisation explain poor throughput.
:::


## What you need to know

### How radio signals travel and weaken

Radio waves spread and lose strength with distance in a predictable pattern often summarised by the inverse square relationship, so doubling distance quarters received power in free space before obstacles enter the picture. Indoor propagation adds absorption by walls, floors and furniture, reflection off metal shelving and glass, refraction and diffraction around edges, and scattering from clutter. Multipath results when copies of the same signal arrive by different reflected paths and interfere with each other at the receiver. Frequency matters: lower bands such as 2.4 GHz travel farther through obstacles, while 5 and 6 GHz signals attenuate faster but offer more spectrum. Human bodies absorb signal too, which is why a crowded hall surveys worse than an empty one. Exam stems cue propagation by naming materials, distances or reflections. Metal racking, reinforced concrete and long paths all predict weaker, multipath rich coverage. Signal strength alone never guarantees throughput, because interference and multipath damage the usable signal to noise ratio.

### Channels and reuse planning

WiFi bands divide into channels, each a frequency slot with a centre and a width such as 20 or 40 MHz. Clients and APs on the same channel within earshot must share airtime by polite contention rules, similar to a meeting where only one person speaks at a time. Channel reuse planning assigns different channels to nearby APs so conversations proceed in parallel, reusing the same channel only at safe distance. In 2.4 GHz only three channels, commonly 1, 6 and 11 in regulatory domains that permit them, are non overlapping at 20 MHz width, which forces reuse discipline. The 5 GHz band offers many more channels, and 6 GHz offers a large clean block with wide channels. Wider channels raise peak rates but consume more spectrum and invite more neighbours into earshot. Exam counting questions ask how many non overlapping channels a band provides at a stated width. The design answer always pairs channel assignment with transmit power, because reuse distance and power together decide interference.

### Co-channel and adjacent-channel interference

Co-channel interference (CCI) occurs when two transmitters use the same channel within hearing range. Devices defer to each other, airtime is shared or wasted waiting, and throughput falls even with excellent signal strength. The warehouse survey showed classic CCI: three networks, one channel, thin walls. Adjacent channel interference (ACI) occurs when nearby but offset channels leak energy into each other, especially when wide channels overlap partially or channel plans place busy APs side by side on neighbouring slots. ACI produces corrupted frames and retries without polite deferral, so it often hurts more per incident. Non-WiFi interferers add a third family: microwave ovens in 2.4 GHz, Bluetooth devices, wireless cameras, radar detection rules in some 5 GHz channels, and noisy neighbours in shared buildings. Exam stems distinguish the families by channel relationship. Same channel and contention points to CCI. Overlapping offset channels and corruption point to ACI. External noise sources point to non-WiFi interference.

### RF survey and design basics

WLAN design starts from requirements: where clients are, how many per cell, which applications, and what minimum signal and signal to noise ratio they need. A predictive survey models coverage from floor plans and materials before installation. A validation survey after installation measures real signal, channel utilisation and interference at the places clients actually sit. An active survey also runs traffic to measure throughput and roaming. Designers then set AP locations, channels and power together, aiming for cells sized to client density rather than maximum range. Lower power with more APs shrinks cells, increases reuse, and raises capacity, at the cost of more hardware and wired drops. DFS channels in 5 GHz must respect radar detection and channel availability checks after events. Exam stems present survey snippets, such as received signal at minus 67 dBm in a classroom corner, and ask the design implication. Read coverage, interference and client density as a triple, exactly as address plans pair subnet, mask and gateway.

## How it works in practice

The warehouse findings are converted into a channel and power plan. The numbers below are the survey readings the redesign acts on.

```text
Survey readings (warehouse, before fix)
 Scanner position A: signal -52 dBm, throughput poor
 Spectrum view: three networks on channel 6 through walls
 Channel utilisation: 85 percent, retries high
 Diagnosis: co-channel interference, excellent signal

Redesign actions
 AP1 channel 1 power low, AP2 channel 6 power low,
 AP3 channel 11 power low (spacing inside building)
 5 GHz preferred for scanners, 2.4 GHz kept for legacy
 Re-survey after move: utilisation 35 percent,
 retries low, throughput matches signal strength
Rule applied: same channel needs distance,
 adjacent channels need separation, power sets cell size
```

Moving APs by metres and lowering power fixed what signal strength could not. Scanners now associate to the intended AP on a quieter channel and throughput matches the radio conditions. The redesign cost came from survey time rather than new hardware. That ordering, measure interference before buying equipment, is the professional habit behind every RF stem. One survey discipline prevents most RF surprises. Measure at client height, in occupied rooms, during busy periods, and record channel utilisation beside signal strength for every reading. A quiet Sunday survey of an empty hall certifies a design for conditions that never occur during teaching or trading hours.

### Comparison

| Interference | Channel relation | Effect | First remedy |
| --- | --- | --- | --- |
| Co-channel (CCI) | Same channel in earshot | Airtime sharing, deferral delays | Reuse distance, lower power, replan channels |
| Adjacent channel (ACI) | Overlapping offset channels | Corruption, retries, lost frames | Use non overlapping channels, narrower widths |
| Non-WiFi | Other radio devices in band | Noise floor rises, SNR falls | Identify source, change band or channel |
| Multipath | Reflected copies interfere | Fading spots at fixed positions | Move AP or client position, antenna choice |

Channel relationship names the interference family. Remedies follow the family, not the signal meter.

:::warning Common pitfalls
- Trusting signal strength alone while channel utilisation sits at 85 percent.
- Placing neighbouring APs on overlapping adjacent channels with wide widths.
- Raising transmit power to fix coverage, worsening co-channel interference everywhere.
- Surveying an empty building and missing body absorption at peak occupancy.
- Forgetting non-WiFi sources such as ovens and cameras in 2.4 GHz.
:::

:::exam-lens Exam focus
- Explain distance loss, absorption and multipath in indoor propagation.
- Count non overlapping channels and plan reuse with power.
- Distinguish CCI, ACI and non-WiFi interference by symptoms.
- Read survey data as signal, interference and density together.
:::

### Evidence review: warehouse channel contention
The warehouse ticket includes four independent observations: −52 dBm at the scanner, 85 percent channel utilisation, repeated retries, and three audible networks on channel 6. A weak signal explanation conflicts with the strong received level. A faulty scanner remains possible, but the retries occur across multiple devices and align with the busy channel measurement. A throughput test at a quiet time would help separate contention from a persistent client defect. The remediation should be tested at the same busy location and time. If utilisation falls and retries drop while signal remains similar, the channel plan was the useful change. Raising power alone would enlarge the contention area and would not create additional airtime. Record before and after readings so the change can be reviewed against user impact.

## Summary

- Radio weakens with distance, obstacles and reflections.
- Channels are shared airtime slots needing reuse distance.
- Same channel causes CCI; overlapping channels cause ACI.
- Power sets cell size and therefore reuse safety.
- Surveys measure signal, interference and utilisation together.
