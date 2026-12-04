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

## Scenario

Users in a warehouse report that video calls freeze when forklifts pass the north aisle. Wireless clients show full signal bars. The site survey from last year was done with an empty warehouse, and the new racks are metal. You must explain what the signal bars hide, measure the right values, and identify the interference.

## What you need to know

### Power, dBm and the decibel scale

Wireless signal strength is measured in **dBm**, decibels relative to 1 milliwatt. It is logarithmic and negative for received signals.

| Level | Meaning |
|---|---|
| -30 dBm | Extremely strong, client next to the AP |
| -50 dBm | Excellent |
| -67 dBm | A common minimum for voice and video |
| -70 dBm | Usable for data |
| -80 dBm | Weak, high retries |
| -90 dBm | Near the noise floor, unusable |

Every 3 dB change is a doubling or halving of power. Every 10 dB is ten times. So moving from -60 to -70 dBm cuts received power to a tenth.

### Noise floor and SNR

The **noise floor** is the background radio energy on the channel, typically around -90 to -95 dBm in a clean environment. **Signal-to-noise ratio (SNR)** is signal minus noise in dB. Signal -65 dBm with noise -90 dBm gives SNR 25 dB. SNR, not signal alone, decides the data rate a client can use. A common design target is 25 dB or more for data and higher for voice. A strong signal with a high noise floor still performs badly.

### Attenuation, reflection and multipath

Radio signals lose power with distance (**free-space path loss**) and with obstacles (**attenuation**).

| Material | Effect on 2.4 and 5 GHz |
|---|---|
| Drywall, glass | Small loss |
| Brick, concrete | Large loss |
| Metal, mirrors, water | Reflect or absorb strongly |
| People | Absorb noticeable power at 2.4 GHz (the body is mostly water) |

Higher frequency means more path loss and more absorption, which is why 5 GHz reaches less far than 2.4 GHz. **Reflection** bounces signals off metal and creates **multipath**: the same signal arrives several times with slightly different delays and can cancel or reinforce itself. Modern radios (MIMO) use multipath, but severe multipath in a metal warehouse causes retries and drops.

### Types of interference

| Type | Source | Typical symptom |
|---|---|---|
| **Co-channel** | Other APs or neighbor networks on the same channel | Low throughput, high channel utilization, no real noise |
| **Adjacent-channel** | Overlapping channels, such as 2.4 GHz channels 1 and 4 | High retries and corrupted frames |
| **Non-Wi-Fi** | Microwave ovens, Bluetooth, cordless phones, baby monitors, wireless cameras, motors | Noise floor rises, drops at specific times or places |
| **Hidden node** | Two clients cannot hear each other but both reach the AP | Collisions the clients do not see |
| **Roaming and sticky clients** | Client stays on a far AP | Low data rates for one client, wasted airtime |

Microwave ovens operate near 2.45 GHz and affect the upper 2.4 GHz channels when running. Industrial equipment and some machinery create bursts of broadband noise.

### Retries and data rates

Wi-Fi lowers its data rate when the signal is poor. A client at a low rate uses a lot of airtime per frame, which slows everyone else on the channel. A high **retry** percentage on an AP or client is the strongest sign of interference or poor SNR.

## How it works in practice

The warehouse case. On a controller you read the client and radio statistics. The values below are representative output; the exact fields differ by product.

```
Client 4c:ab:11:22:33:44
  Connected AP: WH-AP-07  Band: 5 GHz  Channel: 100 (20 MHz)
  RSSI: -58 dBm   SNR: 34 dB   Data rate: 390 Mbps
  Retries: 6 percent

AP WH-AP-07 radio 2.4 GHz
  Channel 6   Utilization: 78 percent   Noise floor: -81 dBm
  Interference: non-Wi-Fi 41 percent (suspected motor / microwave)
```

Reading this:

1. The 5 GHz client is healthy: SNR 34 dB, low retries.
2. The 2.4 GHz radio has a raised noise floor (-81 dBm instead of about -92 dBm) and 41 percent non-Wi-Fi interference. Forklift motors and the break-room microwave fit the timing.
3. The calls that freeze are on devices that stay on 2.4 GHz.

Actions: enable band steering and 5 GHz only SSIDs for voice and video, move the handheld scanners that support it to 5 GHz, set the 2.4 GHz radios to 20 MHz on channel 1 or 11 away from the microwave, move the break-room AP or the microwave, and add APs with lower power in the metal aisles so each cell is small.

On the switch, nothing changes for this fault, but you can confirm the AP port is not itself the issue:

```
SW2# show interfaces GigabitEthernet1/0/9 | include errors|duplex
  Full-duplex, 1000Mb/s, media type is 10/100/1000BaseTX
     0 input errors, 0 CRC, 0 frame, 0 overrun, 0 ignored
```

Zero errors rule out the wired side, so the investigation stays on the radio.

### Why retries and low rates hurt everyone

Airtime is the shared resource. A frame sent at 6 Mbps takes about 65 times longer on air than the same frame sent at 400 Mbps. One client with weak signal, sending at a low rate, can use a large share of the airtime of the cell. The effect is why an experienced designer sets a minimum (mandatory) data rate on the AP so that clients too far away cannot hold the channel at slow speeds, and let them roam to a closer AP instead. The same setting reduces the cell size seen by beacons, which makes co-channel overlap smaller.

### A repeatable method

1. Collect client RSSI, SNR, data rate and retries.
2. Collect channel utilization and noise floor from the AP.
3. Separate Wi-Fi (co-channel, adjacent) from non-Wi-Fi sources.
4. Change one thing: channel, width, power or placement.
5. Measure again at the same place and time of day.

## Common pitfalls

- **Trusting signal bars.** Bars come from RSSI only. A -55 dBm client in a noisy channel still fails.
- **Measuring once.** Interference is intermittent. Capture at the time of the complaint.
- **Raising power to fix noise.** More power does not raise SNR when the interference is at the receiver.
- **Surveying an empty building.** People, racks and stock change attenuation and reflection.
- **Moving every AP to a clean channel without a plan.** You may create adjacent-channel overlap elsewhere.
- **Blaming the AP for a sticky client.** Roaming thresholds and client drivers decide when a device moves.

## Exam focus

- Interpret RSSI in dBm and SNR in dB and judge whether a link supports voice or data.
- Name the causes of interference (co-channel, adjacent-channel, non-Wi-Fi) and the evidence for each.
- Explain how distance, materials and frequency affect coverage.
- Choose a fix that matches the cause: channel plan, band choice, power, placement or removing the source.

## Summary

- Signal is measured in dBm. Every 3 dB doubles or halves power.
- SNR is signal minus noise. It sets the usable data rate more than RSSI alone.
- Higher frequencies lose more power and penetrate less.
- Co-channel interference shares airtime. Adjacent-channel and non-Wi-Fi interference corrupt frames.
- Retries, utilization and noise floor tell you where the problem lies.
