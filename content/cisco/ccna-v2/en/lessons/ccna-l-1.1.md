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
  - url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-18/configuration_guide/int_hw/b_1718_int_and_hw_9300_cg/configuring_interface_characteristics.html
    title: "Configuring Interface Characteristics (Cisco Catalyst 9300, IOS XE 17.18)"
    checked: 2026-12-25
    expect: ["show interfaces", "Displays speed and duplex on the interface"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Change-Window Incident: Finance Printer Stalls Under Large PDF Jobs
Users in Finance report that single-page receipts print fine, yet multi-page PDF reports stall or time out. The switch port feeding the printer was left on auto-negotiation while the printer NIC was manually forced to `100 Mbps full duplex` months ago. You have a 10-minute maintenance window to read Cisco IOS XE interface counters, prove whether the root cause is a duplex mismatch or bad patch cord, and resolve the fault cleanly.
:::

## Reading interface status: Layer 1 line vs Layer 2 protocol

Every Cisco IOS XE interface reports two states (`GigabitEthernet1/0/5 is up, line protocol is up`): the **line state** reflects Layer 1 physical carrier/signal, while the **line protocol state** reflects Layer 2 framing/keepalives:

| Status pair | Layer implicated | Common root causes |
|---|---|---|
| **`up / up`** | Healthy L1 & L2 | Link is operational (counters may still reveal duplex/cable errors) |
| **`up / down`** | Layer 2 protocol | Encapsulation or clocking mismatch (serial), keepalive loss |
| **`down / down`** | Layer 1 physical | Unplugged patch cord, damaged cable, remote port shut down, wrong SFP optic |
| **`administratively down / down`** | Local configuration | `shutdown` configured directly on the interface |
| **`err-disabled`** | Switch protection | Port security violation, BPDU Guard trigger, UDLD, loopback, or link flap |

Use **`show interfaces status`** on Catalyst switches for a fast single-line overview showing port state, VLAN, duplex, speed, and transceiver type (`a-half` / `a-100` means auto-negotiated; `full` / `100` without `a-` means manually forced).

## IEEE 802.3 auto-negotiation and why duplex mismatches cripple load

- **1000BASE-T (Gigabit copper) requires auto-negotiation**: both sides advertise capabilities and converge on the highest common mode.
- **Mixed hard-set + auto rule**: if one end is manually hard-set to `100 / full` and the other stays on `auto`, the auto side detects **speed (`100`)** via parallel detection from physical link pulses, but receives **no duplex advertisement** and falls back to **half duplex (`a-half`)** per IEEE 802.3.
- **Exact symptom signature**: light pings succeed cleanly, while heavy bidirectional transfers collapse because the full-duplex side transmits freely while the half-duplex side interprets simultaneous traffic as **late collisions** and **CRC errors**.
- **Rule of thumb**: set **both** ends to `auto` (preferred), or manually match speed and duplex on **both** ends. Never mix.

## Mapping IOS XE error counters to root causes

| Counter in `show interfaces` | What it counts | Primary fault signature |
|---|---|---|
| **CRC** | Frames failing FCS checksum | Bad cable, EMI, dirty/failing optic, or duplex mismatch |
| **runts** | Frames `< 64` bytes (with bad FCS) | Collisions on half-duplex link or duplex mismatch |
| **giants** | Frames `> 1518` bytes (excluding 802.1Q tag) | MTU / jumbo-frame mismatch or faulty NIC |
| **input errors** | Aggregate sum of runts, giants, CRC, frame, overrun, ignored | Starting headline counter; drill into sub-counters next |
| **collisions** | CSMA/CD collisions during first 512 bit times | Normal on shared half-duplex; **never** expected on full-duplex |
| **late collisions** | Collisions **after** the 512th bit time | **Duplex mismatch** or copper run **exceeding 100 m** |
| **output drops** | Frames dropped because egress queue is full | Interface bandwidth congestion / microbursts |
| **interface resets** | Controller hardware reinitializations | Carrier flaps, failing transceiver, or persistent keepalive loss |

Always capture and record a **baseline `show interfaces <id>` snapshot with timestamps BEFORE clearing anything**: large historical numbers from six months ago do not prove a live outage, yet **clearing CLI counters (`clear counters <id>`) wipes your pre-change baseline** and differs from **SNMP `ifInErrors` / `ifOutErrors` counters** (which continue incrementing monotonically since device reload). Record the pre-change figures in your maintenance ticket first, clear CLI counters only after preserving that baseline, pass controlled sample traffic, and take a timed second read to prove whether CRC or late collisions are actively climbing.

### Operational comparison: CLI counters vs SNMP polling vs interface descriptions

When diagnosing intermittent slowdowns during a 10-minute change window, keep three operational facts separate:
- **Pre-change baseline discipline**: copy `show interfaces Gi1/0/5` input/output rates, CRC, runts, giants, collisions, and `Last clearing of "show interface" counters` into the ticket before running `clear counters Gi1/0/5`. Without that pre-change record, you cannot compare error rates across the maintenance boundary.
- **CLI counter clearing vs SNMP telemetry**: `clear counters` resets only the IOS XE CLI display baseline (`Last clearing` timestamp updates to `00:00:00`), whereas external NMS/SNMP pollers still read cumulative 32-bit or 64-bit hardware MIB counters from uptime. Never confuse a cleared CLI counter with zero hardware errors in NMS graphs.
- **Reading duplex and speed clues cleanly**: in `show interfaces status`, an `a-` prefix (`a-full`, `a-1000`) confirms IEEE 802.3 auto-negotiation succeeded. Seeing `a-half` beside `a-100` on a gigabit switch port almost always points to a hard-set `100/full` endpoint on the far side rather than a broken switch ASIC.

## Interactive Cisco IOS XE CLI console: diagnose and fix `Gi1/0/5`

The printer technician confirms that the NIC is fixed at 100/full. Save the first read from `SW1#`. The lab then advances to a second capture after the approved switch change and a large PDF test. Reading counters does not change a real port. Compare both snapshots without clearing the totals.

```oca-lab
{
  "id": "ccna-l-1-1-ios-cli",
  "type": "terminal",
  "title": "Cisco IOS XE Interface Counter Triage on SW1",
  "prompt": "SW1#",
  "welcome": "Catalyst 9300 IOS XE 17.9 (lab console)\nTicket: Finance printer on Gi1/0/5 stalls on large PDFs. Printer is hard-set to 100/full.\nTry real IOS XE commands: show interfaces status, show interfaces Gi1/0/5, show interfaces status err-disabled",
  "trademark": "Simulated Cisco IOS XE CLI exercise. Cisco, Catalyst, IOS XE, and CCNA are registered trademarks of Cisco Systems, Inc. OpenCert Academy is not affiliated with or endorsed by Cisco Systems, Inc.",
  "commands": {
    "show interfaces status err-disabled": "Port      Name               Status       Reason               Err-disabled Vlans\n(none currently err-disabled)",
    "show interfaces status": "Port      Name           Status       Vlan       Duplex  Speed Type\nGi1/0/4   ap-finance     connected    10         a-full a-1000 10/100/1000BaseTX\nGi1/0/5   printer-3F     connected    20         a-half  a-100 10/100/1000BaseTX\nGi1/0/6   workstation-8  connected    20         a-full a-1000 10/100/1000BaseTX",
    "show int status": "Port      Name           Status       Vlan       Duplex  Speed Type\nGi1/0/4   ap-finance     connected    10         a-full a-1000 10/100/1000BaseTX\nGi1/0/5   printer-3F     connected    20         a-half  a-100 10/100/1000BaseTX\nGi1/0/6   workstation-8  connected    20         a-full a-1000 10/100/1000BaseTX",
    "show interfaces GigabitEthernet1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Half-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     26400 packets output, 33260000 bytes, 0 underruns",
    "show interfaces Gi1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Half-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     26400 packets output, 33260000 bytes, 0 underruns",
    "show int Gi1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Half-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     26400 packets output, 33260000 bytes, 0 underruns",
    "show int GigabitEthernet1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Half-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     26400 packets output, 33260000 bytes, 0 underruns"
  },
  "tasks": [
    {
      "prompt": "List switch port speed and duplex summary with show interfaces status",
      "accept": [
        "^show\\s+int(erfaces)?\\s+status$"
      ],
      "hint": "Run: show interfaces status",
      "success": "Spotted Gi1/0/5 running at a-half / a-100 while neighboring ports run a-full / a-1000."
    },
    {
      "prompt": "Inspect detailed error counters on GigabitEthernet1/0/5 (or Gi1/0/5)",
      "accept": [
        "^show\\s+int(erfaces)?\\s+(GigabitEthernet|Gi)1/0/5$"
      ],
      "hint": "Run: show interfaces Gi1/0/5",
      "success": "09:00 baseline: 26,400 output packets, 1,867 CRC errors and 812 late collisions. The switch is half duplex while the printer is full. The lab now advances to 09:05 after the technician sets the switch to 100/full and prints a test PDF.",
      "afterCommands": {
        "show interfaces status": "Port      Name           Status       Vlan       Duplex  Speed Type\nGi1/0/4   ap-finance     connected    10         a-full a-1000 10/100/1000BaseTX\nGi1/0/5   printer-3F     connected    20           full    100 10/100/1000BaseTX\nGi1/0/6   workstation-8  connected    20         a-full a-1000 10/100/1000BaseTX",
        "show int status": "Port      Name           Status       Vlan       Duplex  Speed Type\nGi1/0/4   ap-finance     connected    10         a-full a-1000 10/100/1000BaseTX\nGi1/0/5   printer-3F     connected    20           full    100 10/100/1000BaseTX\nGi1/0/6   workstation-8  connected    20         a-full a-1000 10/100/1000BaseTX",
        "show interfaces GigabitEthernet1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Full-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     28600 packets output, 36460000 bytes, 0 underruns",
        "show interfaces Gi1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Full-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     28600 packets output, 36460000 bytes, 0 underruns",
        "show int Gi1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Full-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     28600 packets output, 36460000 bytes, 0 underruns",
        "show int GigabitEthernet1/0/5": "GigabitEthernet1/0/5 is up, line protocol is up (connected)\n  Full-duplex, 100Mb/s, media type is 10/100/1000BaseTX\n  5 minute input rate 412000 bits/sec, 380 packets/sec\n     14 runts, 0 giants, 0 throttles\n     1867 input errors, 1867 CRC, 0 frame, 0 overrun, 0 ignored\n     0 output errors, 3411 collisions, 0 interface resets\n     812 late collision, 0 deferred\n     28600 packets output, 36460000 bytes, 0 underruns"
      }
    },
    {
      "prompt": "Confirm the switch now matches the printer at 100/full.",
      "accept": [
        "^show\\s+int(erfaces)?\\s+status$"
      ],
      "hint": "Run: show interfaces status",
      "success": "Gi1/0/5 now reports full duplex at 100 Mb/s. Check whether traffic actually crossed the port."
    },
    {
      "prompt": "Read Gi1/0/5 again and compare output packets, CRC and late collisions with 09:00.",
      "accept": [
        "^show\\s+int(erfaces)?\\s+(GigabitEthernet|Gi)1/0/5$"
      ],
      "hint": "Run: show interfaces Gi1/0/5",
      "success": "28,600 minus 26,400 gives 2,200 additional packets. CRC stayed at 1,867 and late collisions at 812. Neither error counter grew during the test."
    }
  ]
}
```

## Resolving the mismatch and verifying zero recurring errors

When the printer must stay fixed at 100/full, confirm the maintenance window and scope the approved change to its switch interface. After the test job, check that the packet count rose while CRC and late collisions stayed at their recorded values.

```text
SW1# configure terminal
SW1(config)# interface GigabitEthernet1/0/5
SW1(config-if)# speed 100
SW1(config-if)# duplex full
SW1(config-if)# end
SW1# show interfaces GigabitEthernet1/0/5
```

If CRC errors continue climbing **after** both sides confirm full duplex (with zero collisions), move down to Layer 1: inspect cabling length (`<= 100 m`), replace the patch cord, clean/swap the SFP transceiver, and check `show logging` for link flaps. For an `err-disabled` port, always identify and resolve the underlying cause first using `show interfaces status err-disabled` before bouncing the port (`shutdown` followed by `no shutdown`).

### Exam-option differentiation: matching counter patterns to fixes

When an exam question presents `show interfaces` output and asks for the **next best action**, separate these four patterns immediately:
- **Climbing `CRC` + `late collisions` + `runts` on a `Half-duplex, 100Mb/s` port**: duplex mismatch (usually one side auto, one side forced `100/full`). Set both ends to `auto` (preferred) or match `speed 100` and `duplex full` on both sides.
- **Climbing `CRC` + `0 collisions` + `0 late collisions` on a `Full-duplex, 1000Mb/s` port**: physical Layer 1 fault (damaged patch cord, excessive length over `100 m`, EMI near motors/ballasts, dirty fiber ferrule, or failing SFP).
- **Climbing `giants` with `0 collisions`**: MTU mismatch between switch trunks or routed links (for example one switch sending 9000-byte jumbo frames into a 1500-byte default port).
- **Climbing `output drops` with `0 input errors` and `0 CRC`**: healthy physical wire experiencing egress congestion or bursty microbursts exceeding port bandwidth or QoS queue depth.

A port reports `Full-duplex, 1000Mb/s`, `0 collisions`, `0 late collisions`, `0 runts`, `0 giants`, and `4,210 CRC` errors climbing steadily every minute.

:::predict Diagnose before checking: what fault do these counters indicate?
Because collisions and late collisions are **`0`** on a full-duplex link, this is **not** a duplex mismatch. Steady CRC growth without collisions points straight to a **Layer 1 physical fault**: damaged or over-length (>100 m) copper cable, EMI interference, dirty fiber connector, or failing SFP transceiver.
:::

:::warning Common Layer 1 / Layer 2 interface troubleshooting traps
- **Hard-setting speed/duplex on only one side**: triggers parallel-detection fallback to `a-half` on the auto end, creating the exact duplex mismatch you wanted to prevent.
- **Treating old totals as current errors**: compare two timestamped readings under load. A zero delta with no test traffic proves nothing.
- **Confusing CRC + late collisions with CRC alone**: CRC + late collisions/runts points to duplex mismatch or cable >100 m; CRC alone without collisions points to bad cabling, EMI, or optics.
- **Bouncing an `err-disabled` port without fixing the trigger**: `shutdown` / `no shutdown` brings it up briefly before Port Security or BPDU Guard shuts it right back down.
- **Forgetting that `giants` indicate MTU mismatch**: mismatched jumbo-frame settings between two switches produce incrementing giant counters.
:::

:::exam-lens CCNA 200-301 v2.0 objective 1.1 interface diagnostics checklist
- Interpret `up/up`, `up/down`, `down/down`, `administratively down`, and `err-disabled` states across Layer 1 and Layer 2.
- Read `show interfaces status` (`a-half`, `a-100`) and `show interfaces <id>` counters (CRC, runts, giants, collisions, late collisions, output drops) to pinpoint duplex mismatch vs physical cable/optic faults vs MTU mismatch.
- Match both endpoints, preserve the original counters and verify the error delta under load.
:::
