---
id: ccna-l-1.1
exam: ccna-v2
exam_version: "v2.0, first test date 2027-02-03"
objective_ids: [ccna2-1.1]
lang: en
title: "Diagnosing interface problems: error counters, duplex and speed mismatches, collisions and cable faults"
summary: "How to read interface status and counters on a Cisco switch, tell a duplex mismatch from a bad cable, and fix the most common Layer 1 and Layer 2 interface faults."
origin: ai-draft
sources:
  - url: https://learningcontent.cisco.com/documents/marketing/exam-topics/200-301_CCNA_v2.0_Exam_Topics_PDF.pdf
    title: "200-301 CCNA v2.0 exam topics (Cisco, PDF)"
    checked: 2026-11-23
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3, Standard for Ethernet"
    checked: 2026-11-23
    expect: ["Ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol"
    checked: 2026-11-23
    expect: ["Address Resolution"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A finance office complains that the shared printer is slow only when someone prints a large PDF. The switch port to the printer shows late collisions and CRC errors that climb during the print job. The printer was set by hand to 100 Mbps full duplex months ago, and the switch port was left on auto. You have a change window of ten minutes to prove the cause and fix it without touching the printer's firmware.

## What you need to know

### Interface status: the first two words

Every interface reports two states. The first is **line** (Layer 1): is a signal present? The second is **protocol** (Layer 2): are keepalives or frames being processed? `show interfaces` prints them as "GigabitEthernet1/0/5 is up, line protocol is up". The combinations point at different layers.

| Status shown | Meaning | Typical cause |
|---|---|---|
| up / up | Working | Nothing wrong at L1 or L2 |
| up / down | Signal present, protocol not working | Encapsulation or clocking mismatch (serial), keepalive failure |
| down / down | No signal | Unplugged, bad cable, far end shut down, wrong transceiver type |
| administratively down | Shut by an administrator | `shutdown` is in the configuration |
| err-disabled | The switch disabled the port itself | Port security, BPDU guard, loopback, link flap |

On a switch, `show interfaces status` prints one line per port with status, VLAN, duplex, speed and type. It is the fastest way to spot a port that negotiated 10 Mbps half duplex when its neighbors run 1000 full.

### Speed and duplex

Ethernet over copper negotiates speed and duplex with auto-negotiation (defined in IEEE 802.3). Both ends advertise their abilities and pick the best common mode. Rules worth knowing:

- Gigabit and faster copper requires auto-negotiation. You cannot disable it to force 1000 Mbps.
- If one side is hard-set and the other is on auto, the auto side can usually detect **speed** from the signal but cannot detect **duplex**. It falls back to half duplex.
- The result is a **duplex mismatch**: one side believes full duplex and transmits any time, while the half-duplex side expects to wait for a quiet wire. The half-duplex side sees collisions it did not cause. Throughput collapses under load, and small flows (ping) look fine.
- Hard-set both sides to the same values, or leave both on auto. Never mix.

### Counters that matter

`show interfaces <id>` lists counters. Learn what each one points to.

| Counter | What it means | Usual cause |
|---|---|---|
| **CRC** | Frame arrived with a bad checksum | Bad cable, EMI, bad transceiver, duplex mismatch |
| **runts** | Frame shorter than 64 bytes | Collisions, duplex mismatch |
| **giants** | Frame larger than the allowed maximum | Jumbo frames or MTU mismatch, bad NIC |
| **input errors** | Sum of runts, giants, CRC, frame, overrun, ignored | Start here, then look at each type |
| **collisions** | Collision during transmit | Half duplex only. Expected in half duplex |
| **late collisions** | Collision after the 512th bit time | Duplex mismatch or cable too long. Never normal |
| **output drops** | Output queue full | Congestion on the egress port |
| **interface resets** | Interface restarted | Keepalive loss, cable, carrier transitions |

Do not clear counters and assume the problem is gone. Clear them (`clear counters`), generate traffic, then read again. A counter that keeps growing is a live problem. A large old number is history.

### Distance, pin out and signal levels (introduction)

A copper run over 100 m exceeds the Ethernet limit and produces CRC errors that grow with load. Crossed or split pairs, a bad crimp, or a cable that is Cat 5 where 1000BASE-T is expected cause errors too. The next lesson covers cabling, optics and signal levels in detail.

## How it works in practice

You connect to the access switch and look at the printer port.

```
SW1# show interfaces status | include Gi1/0/5
Gi1/0/5   printer-3F     connected    20         a-half   a-100  10/100/1000BaseTX
```

The `a-` prefix means the value was learned by auto-negotiation. The port negotiated half duplex. Now read the counters:

```
SW1# show interfaces GigabitEthernet1/0/5
GigabitEthernet1/0/5 is up, line protocol is up (connected)
  Full-duplex? no. Half-duplex, 100Mb/s, media type is 10/100/1000BaseTX
  5 minute input rate 412000 bits/sec, 380 packets/sec
     0 runts, 0 giants, 0 throttles
     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored
     0 output errors, 3411 collisions, 0 interface resets
     812 late collision, 0 deferred
```

The printer is full duplex and the switch is half duplex. Late collisions and CRC errors confirm a mismatch. You have two options. The better one is to set the printer back to auto-negotiation. If the printer cannot do it, hard-set both ends:

```
SW1# configure terminal
SW1(config)# interface GigabitEthernet1/0/5
SW1(config-if)# speed 100
SW1(config-if)# duplex full
SW1(config-if)# end
SW1# clear counters GigabitEthernet1/0/5
```

After a few minutes of printing, read the counters again. Late collisions and CRC must stay at zero. If CRC still rises with full duplex on both sides, replace the patch cable and test again before blaming the printer.

### A short troubleshooting order

1. `show interfaces status` to see the state, speed and duplex of all ports.
2. `show interfaces <id>` for counters and error types.
3. Compare both ends of the link, not only one.
4. Check configuration for `speed`, `duplex`, `shutdown`.
5. Swap the cable, then the transceiver, then the port, one change at a time.
6. `show logs` (or `show logging`) for link up/down and err-disable messages.

## Common pitfalls

- **Hard-setting one end only.** This causes the mismatch you are trying to avoid. Change both ends or neither.
- **Forcing speed on gigabit copper.** Gigabit copper needs auto-negotiation, so a forced 1000 Mbps setting can leave the link down or unreliable.
- **Reading old counters.** Large counters from last year say nothing about now. Clear, wait, read.
- **Treating collisions as errors on a full-duplex port.** Full-duplex links should never show collisions. Any collision count means half duplex somewhere.
- **Ignoring err-disabled.** The switch shut the port on purpose. Find the cause with `show interfaces status err-disabled` before you run `shutdown` and `no shutdown`.
- **Blaming the cable first.** CRC with late collisions points at duplex. CRC without collisions, growing on all speeds, points at the cable or transceiver.

## Exam focus

- Read `show interfaces` and `show interfaces status` output and name the fault: duplex mismatch, bad cable, wrong speed, disabled port.
- Know which counters tie to which causes: late collisions to duplex or distance, CRC to the physical path, giants to MTU.
- Decide the fix with the least risk: restore auto on both ends, or match fixed settings on both ends.
- Recognize up/down, down/down, administratively down and err-disabled and what each says about the layer.

## Summary

- Interface status has a line part (Layer 1) and a protocol part (Layer 2).
- Auto-negotiation sets speed and duplex. A hard-set end next to an auto end often causes a duplex mismatch.
- Late collisions, runts and CRC together point at duplex or cable length.
- Clear counters, generate traffic, and read again to find live errors.
- Compare both ends. Swap cable, transceiver and port one at a time.
- Err-disabled means the switch protected itself. Find the cause first.
