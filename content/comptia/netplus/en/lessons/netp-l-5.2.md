---
id: netp-l-5.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.2]
lang: en
title: "Troubleshooting cabling and physical interface issues"
summary: "How to find and fix layer 1 problems: cable faults and categories, attenuation, crosstalk and interference, fiber issues, transceiver mismatches, interface counters (CRC, runts, giants), PoE problems and port status."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3 Standard for Ethernet"
    checked: 2026-11-24
    expect: ["ethernet"]
  - url: https://www.ieee802.org/3/bt/
    title: "IEEE 802.3bt DTE Power via MDI over 4-Pair (IEEE 802.3 WG)"
    checked: 2026-11-24
    expect: ["4-pair"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A warehouse office reports that three PCs near the loading dock "keep dropping off the network" during the day, and a new security camera on the dock wall does not power up at all. The switch shows the PCs' ports going up and down. The warehouse manager says the cables "worked fine for years", but last month forklifts were moved and a new conveyor motor was installed. The technician suspects physical problems and must prove it.

## What you need to know

### Signs of a layer 1 problem

- Link lights off, amber or flapping.
- Interface **up/down** cycling in switch logs.
- Speed negotiated lower than expected (100 Mbps instead of 1 Gbps).
- Growing **error counters** on the interface.
- Problems that depend on time, weather, motion or nearby machines.

### Interface counters

| Counter | Meaning | Common cause |
|---|---|---|
| CRC errors / FCS errors | Frames arrived damaged | Bad cable, interference, bad connector, duplex mismatch |
| Runts | Frames smaller than 64 bytes | Collisions, duplex mismatch, bad NIC |
| Giants | Frames larger than the allowed size | MTU mismatch, jumbo frames on one side only |
| Late collisions | Collisions after the first 64 bytes | Duplex mismatch, cable too long |
| Input or output drops / discards | Frames dropped in buffers | Congestion (not physical), QoS |
| Link flaps | Port changes state repeatedly | Loose connector, damaged cable, power problems at the device |

Clear the counters, wait, and check again: old errors from a past event can mislead you.

### Copper cable problems

- **Wrong category**: Cat 5e supports 1 Gbps up to 100 m; Cat 6 supports 10 Gbps up to about 55 m; Cat 6A supports 10 Gbps up to 100 m.
- **Length over 100 m** for twisted-pair Ethernet causes errors and failed links.
- **Attenuation**: signal weakens with distance.
- **Crosstalk**: signal from one pair leaks into another (near-end crosstalk NEXT, far-end FEXT), often from untwisted pairs at terminations.
- **EMI and interference**: motors, fluorescent lights and power cables near data cables corrupt signals. Keep distance or use shielded cable (STP) grounded correctly.
- **Bad terminations**: wrong pinout (T568A at one end, T568B at the other makes a crossover), split pairs, damaged pins.
- **Physical damage**: crushed, kinked or cut cables, water ingress.

### Fiber problems

- **Dirty connectors**: the most common fiber fault. Inspect and clean before anything else.
- **Bend radius** exceeded: light leaks out.
- **Wrong type**: single-mode and multimode do not mix; OM3 and OM4 multimode have different reach.
- **TX/RX reversed**: one strand transmits into the other device's transmitter.
- **Transceiver mismatch**: SFP modules with different wavelengths or standards at each end (for example 10GBASE-SR at one end and LR at the other), or unsupported third-party optics.
- **Signal loss**: check **dB loss** budgets and light levels (DOM readings in `show interfaces transceiver`).

### PoE problems

- **Budget exceeded**: the switch cannot power all devices.
- **Wrong standard**: a camera that needs 802.3at (PoE+, up to about 30 W at the source) or 802.3bt (4-pair, higher power) on a port that only provides 802.3af.
- **Long or poor cables** increase voltage drop.

### Tools

Cable testers and **certifiers** (wiremap, length, NEXT, pass or fail against a category), **toner and probe** to trace cables, **time-domain reflectometer (TDR)** to find the distance to a fault, **optical TDR (OTDR)** for fiber, **light meters** and **fiber inspection scopes**, **loopback plugs**, and the switch's own cable diagnostics.

### A layer 1 checklist

Before deeper tests: check the link light and port status; reseat both ends; try a known-good patch cord; try another switch port; check speed and duplex; read and clear the error counters; for fiber, inspect and clean both connectors and confirm the transceiver types match. These checks take minutes and solve a large share of physical problems.

## How it works in practice

The technician's investigation:

1. **Interface counters** on the three PC ports:

```
switch# show interfaces GigabitEthernet1/0/14 counters errors
Port    Align-Err  FCS-Err  Xmit-Err  Rcv-Err  UnderSize
Gi1/0/14     212     4180         0     4392        37
switch# show logging | include 1/0/14
%LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to down
%LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to up
```

High FCS errors and flaps on all three ports, which share one cable tray.

2. **Walk the path**: the tray now runs alongside the new conveyor motor's power cable for 8 meters. The cables are unshielded Cat 5e.
3. **Test**: a cable certifier shows failing NEXT values on two of the three runs. A TDR test on the third shows a fault at 63 m, where a forklift crushed the tray.
4. **Fix**: reroute the cables in a separate tray at least 30 cm from the motor power line, replace the damaged run with Cat 6A, re-terminate following T568B at both ends, then recertify all three.
5. **Camera**: `show power inline` shows the port giving 15.4 W (802.3af class), but the camera needs PoE+ at about 25 W. The port is moved to a PoE+ capable switch.

```
switch# show power inline GigabitEthernet1/0/22
Interface Admin  Oper   Power  Device  Class  Max
Gi1/0/22  auto   faulty 0.0    n/a     n/a    15.4
```

6. **Verify**: counters cleared, no new errors after a full working day, camera streaming.

## Common pitfalls

- **Replacing switches before testing cables.** Most flapping links are cable or connector problems.
- **Ignoring old counters.** Clear them and measure fresh errors.
- **Data cables next to power cables or motors.** Keep separation or use shielded cable correctly grounded.
- **Not cleaning fiber.** A dirty connector looks fine and fails. Inspect and clean first.
- **Mixed transceiver types.** Both ends of a fiber link must use matching optics and fiber type.
- **Underpowered PoE ports.** Check device class and the port's PoE standard.
- **Forgetting the patch cord and the device end.** Technicians often test the permanent link in the wall and skip the short cords and the device NIC. Test the whole channel from switch port to device, and swap the patch cords first because they fail most often.

## Exam focus

- Interpret interface status and counters: CRC, runts, giants, late collisions, drops, flaps.
- Identify copper issues: category and length limits, attenuation, crosstalk, EMI, wrong pinout, damage.
- Identify fiber issues: dirty connectors, bend radius, TX/RX swap, mismatched transceivers and fiber types.
- Diagnose PoE budget and standard mismatches.
- Choose the right tool: certifier, tester, toner, TDR, OTDR, light meter.

## Summary

- Layer 1 problems show as flapping links, low speeds and error counters.
- Copper fails from length, category, crosstalk, interference and bad terminations.
- Fiber fails from dirt, bends, swapped strands and mismatched optics.
- PoE problems come from budgets and standards.
- Test with the right tool before replacing hardware.
