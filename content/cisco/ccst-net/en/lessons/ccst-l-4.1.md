---
id: ccst-l-4.1
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-4.1]
lang: en
title: "Interpreting Cisco device status lights"
summary: "Identify status light colours and patterns on Cisco devices and explain when each indication should be reported to an engineer."
origin: ai-draft
sources:
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip(8) Linux manual page"
    checked: 2026-12-09
    expect: ["network devices", "routing"]
  - url: https://www.rfc-editor.org/rfc/rfc894.txt
    title: "Transmission of IP Datagrams over Ethernet Networks (RFC 894)"
    checked: 2026-12-09
    expect: ["Standard for the Transmission of IP Datagrams over Ethernet Networks", "Ethernet"]
  - url: https://www.kernel.org/doc/html/latest/networking/index.html
    title: "Networking (Linux Kernel Documentation)"
    checked: 2026-12-09
    expect: ["Networking", "Ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An engineer phones a site contact and asks a simple question: describe the lights on the switch without opening the cupboard. The contact reports one green light, one amber light blinking, and a dark port beside a busy PC. Within a minute the possibilities narrow to a healthy device with a port fault, a booting device, or a failing stack. Status lights are the front panel language of network hardware. Entry level staff pass useful evidence upward only when colour, pattern, and timing are described accurately. Vague reports waste the engineer visit that precise lights would have targeted.
:::

## What you need to know

### System, power, and stack indicators

Cisco switches and routers use light emitting diodes whose meanings depend on the model family. Common switch labels include PWR for power, SYS or SYSTEM for system health, MODE for port mode selection, STACK for stack membership, and MASTER for stack leadership. A steady green system light generally means the device passed power on self test and runs its operating software. Amber during boot is normal while tests run. Sustained amber, red on some families, or no light after power is applied signals a fault worth escalating with the exact label named.

Power indications separate dead hardware from dead configuration. No power light means check the feed, socket, power supply seating, and breaker before touching settings. A lit power indicator with a dark system indicator points inside the device at boot or hardware state. Redundant power supply models light each supply separately. Modular power supplies can be reseated by trained staff only where the vendor procedure allows it. Photographs of labels beat colour memory in tickets because model families reuse colours with different meanings.

Stack lights matter in stacked switch installations. Stack members chain through stacking cables, elect a master, and act as one logical switch. A stack light pattern showing a member isolated from the ring warns of a broken stack cable or a removed unit. Cabling a stack as a physical ring preserves service when one cable fails. Help desk staff should never unplug stack cables to tidy a rack without the change record that explains the topology.

### Port link and activity indicators

Port lights report link state, activity, speed, duplex, or PoE delivery depending on the mode button or model design. Steady green commonly means a live link. Blinking green means traffic activity. Amber steady on a port often means a fault such as a port error disabled state, a failed negotiation, or a port administratively shut down in some designs. Amber blinking can mean a link exists with errors or a port in a learning or blocked spanning tree state on access ports. No light on an occupied port means no physical link, a dead cable, a disabled port, or a powered off peer.

Speed indications vary. Some devices light one diode per port for link and activity, others encode 10, 100, 1000, or faster rates by colour or blink pattern, and managed models expose speed through the MODE button or management interface. Do not memorise one vendor image as universal law. Read the legend printed beside the lights or in the model documentation. Exam items use the common patterns: green steady link up, green flashing activity, amber fault, and dark no link. Answers that invent colour meanings beyond the legend lose marks.

PoE indicators on ports with power delivery show whether a phone, camera, or access point receives power. A dark PoE light beside a dead phone plus a dark link light concentrates checks on cable pairs, switch PoE budget, and port power state. A lit PoE light with no link moves suspicion to the phone cable beyond the first metres or the phone itself. Front panel evidence sequences the visit: power, link, activity, then configuration requests to the remote engineer.

### Reporting lights so an engineer can act

Useful light reports name the device, the label, the colour, and the pattern in words: steady, blinking slowly, blinking fast, or off. Add timing. Was amber present at power on and clear within two minutes as boot requires, or does it persist twenty minutes later. Add companions: which neighbouring ports look normal, whether the desk device behind the port has power, and whether the cable is seated at both ends. A photograph taken straight on, with labels legible, outperforms every verbal description and belongs in the ticket.

Safety boundaries come before curiosity. Status lights can be read through vents and door windows without opening energised equipment. Laser fibre ports must never be stared into. Damaged fans, burning smells, swelling capacitors, and repeated breaker trips stop the visit and escalate immediately. Entry level duties include observation and reporting, not board level repair. The exam phrase given instruction by an engineer reflects that boundary: observe accurately, relay exactly, and change nothing without direction.

Worked scenario logic ties lights to layers. Link light on with activity blinking and a user still offline moves the fault above physical layer. Link light off at switch and device excludes IP settings until the path is restored. System amber persisting after boot completion escalates hardware state. Port amber after an engineer shutdown command confirms administrative state rather than cable damage. Each pattern answers a different first question, which is why light literacy earns scenario marks.

## How it works in practice

A site contact photographs the switch front panel. Customers report one desk down. The engineer asks for PWR, SYS, and the affected port labels in that order.

```
Front panel reading pattern
PWR steady green: supply feed present
SYS steady green: boot completed, system healthy
Port 12 steady green: link up to desk PC
Port 13 dark: no link at switch
Port 13 desk PC shows no cable icon
Action: check patch cord seating, then wall plate, then in wall run
```

Power plus system green clears the device itself. Port 12 green proves switch operation for a neighbour. Port 13 dark at both ends localises the fault to the port path: cord, wall plate, horizontal run, or patch panel cross connect. No IP command can fix a dark link. A replacement patch cord test follows. If the link returns, the old cord is bagged and labelled. If it stays dark, the run is tested and the switch port config is checked with the engineer.

| Indicator | Common steady meaning | Common flashing meaning | First response |
| --- | --- | --- | --- |
| PWR | Power feed present | Varies by model | Check feed if dark |
| SYS green | Boot passed, healthy | Boot in progress on some models | Wait for boot if recent power on |
| Port green | Link up | Traffic activity | Test above layer 1 if user offline |
| Port amber | Fault or blocked state | Errors or learning state | Report label and pattern |
| Port dark | No link | Not applicable | Check cord and peer power |

:::predict The switch PWR and SYS indicators are steady green, port 12 blinks green, and the user's application still times out. Where should the next check focus?
The port has link and activity, so record the application error and test the path above the physical link.
:::
```oca-lab
{
  "id": "ccst-41-light-review",
  "type": "branch",
  "title": "Read the switch indicators",
  "start": "power",
  "nodes": {
    "power": {
      "prompt": "After boot, PWR is green, SYS is green, and one desk port is dark at both switch and PC. What should the site contact report first?",
      "choices": [
        {
          "label": "Report the port label and check the patch cord seating at both ends.",
          "verdict": "best",
          "outcome": "The device appears healthy and the dark link path is isolated for checking.",
          "explain": "A dark port indicates no link. The exact label and cord state guide the next physical check.",
          "next": "timing"
        },
        {
          "label": "Change the PC address and gateway settings.",
          "verdict": "avoid",
          "outcome": "The link remains down and the address change adds unrelated variables.",
          "explain": "Address settings cannot restore a physical link that is dark at both ends."
        }
      ]
    },
    "timing": {
      "prompt": "A SYS light was amber during startup and is now steady green. What should the ticket say?",
      "choices": [
        {
          "label": "Report a continuing system fault from the startup colour alone.",
          "verdict": "avoid",
          "outcome": "The report describes a state that is no longer present.",
          "explain": "The current steady green state and timing change the interpretation."
        },
        {
          "label": "Record the startup amber and current green state with elapsed time.",
          "verdict": "best",
          "outcome": "The engineer can distinguish a normal boot transition from a persistent indication.",
          "explain": "Colour, label, pattern, and timing make the observation useful across models."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Reporting a colour without the label beside the light.
- Assuming amber always means failure during the first boot minutes.
- Opening energised equipment to inspect boards.
- Unplugging stack cables during a cosmetic tidy.
- Chasing IP settings while the switch port shows no link.
:::

:::exam-lens Exam focus
- Steady green usually means healthy link or system.
- Blinking green usually means activity.
- Amber signals fault, block, or error states by model legend.
- Dark port means no link until proven otherwise.
- Report device, label, colour, pattern, and timing.
:::

## Summary

- Front panels compress layer 1 and boot state into evidence.
- Photographs preserve legends and patterns for engineers.
- Dark link evidence stops higher layer speculation.
- Stack and PoE lights extend the same reading skill.
- Observation stays within safety boundaries.
