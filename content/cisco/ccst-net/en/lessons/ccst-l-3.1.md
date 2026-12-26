---
id: ccst-l-3.1
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-3.1]
lang: en
title: "LAN cables and connectors"
summary: "Identify fiber, copper twisted pair, and coax cabling plus RJ-45, RJ-11, and common fiber connector types used in local area networks."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc894.txt
    title: "Transmission of IP Datagrams over Ethernet Networks (RFC 894)"
    checked: 2026-12-09
    expect: ["Standard for the Transmission of IP Datagrams over Ethernet Networks", "Ethernet"]
  - url: https://www.kernel.org/doc/html/latest/networking/index.html
    title: "Networking (Linux Kernel Documentation)"
    checked: 2026-12-09
    expect: ["Networking", "Ethernet"]
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip(8) Linux manual page"
    checked: 2026-12-09
    expect: ["network devices", "routing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A classroom refit leaves a box of mixed leads on the desk. Some ends click into laptop ports with eight spring contacts. Some thinner plugs fit only the old telephone wall plates. Some thick leads with bayonet style collars sit beside yellow fibre patch cords tipped with small square connectors. Students must sort copper Ethernet, telephone style wiring, coaxial television cabling, and fibre by sight before any troubleshooting starts. Cable identification is a physical skill. The wrong cord in the right hand creates faults that look exactly like network faults, from link down to one way traffic.
:::

## What you need to know

### Twisted pair copper and RJ-45

Unshielded twisted pair, UTP, dominates office Ethernet. Four twisted pairs carry differential signals that cancel interference. Categories such as Cat5e, Cat6, and Cat6A imply increasing bandwidth and crosstalk performance, with Cat5e commonly carrying gigabit Ethernet and higher categories supporting faster short links. Shielded twisted pair, STP, adds foil or braid shielding for electrically noisy spaces at higher cost and stricter grounding needs. Patch cords use stranded conductors for flexing. Solid conductors belong in permanent horizontal cabling terminated at wall plates and patch panels.

The connector on an Ethernet patch cord is commonly called RJ-45, an eight position modular plug with eight contacts. Modern gigabit and faster Ethernet use all four pairs. Older 10 and 100 Mbit/s signalling used two pairs, which is why a damaged pair can pass a link at reduced speed instead of failing completely in some cases. Jacks are wired to the T568A or T568B pinout standard. Colour order consistency matters more than choosing between the two standards, provided the whole link follows one pattern end to end for a straight through cable.

Cable choice follows distance and environment. Standards based Ethernet over twisted pair supports 100 metres of channel for common speeds, including patch cords at both ends. Runs beyond that distance need switches, fibre, or wireless links. Bend radius, tension, and terminations affect performance invisibly. A kinked or crushed cable may negotiate a low speed or drop intermittently under load. Replacing a suspect patch cord early is cheap diagnostics compared with hours of protocol analysis.

### Telephone wiring, coax, and fibre appear in the same buildings

RJ-11 is a smaller modular connector used for telephone handsets and analogue lines, commonly with four or six positions. An RJ-11 plug can physically fit into an RJ-45 style jack on some equipment, which creates a classic trap: the plug seats, pins misalign with the expected pairs, and the link fails or the telephone line damages assumptions about the port. Port labels and tester checks prevent the error. Never force a telephone plug into a data jack to test a hunch.

Coaxial cable carries signal on a central conductor surrounded by dielectric, shield, and jacket. Thicknet and thinnet Ethernet are museum history, while coax remains common for cable television, some broadband plant, and radio feeds with screw on F connectors. Coax impedance families such as 50 ohm and 75 ohm serve different systems. A television style coax run is not an Ethernet patch substitute despite a similar round shape.

Fibre carries light pulses through glass or plastic strands and ignores electrical interference and ground loops. Multimode fibre uses a wider core, usually with multiple light sources at LEDs, and serves shorter building runs. Single mode fibre uses a narrow core with laser sources and serves long campus and provider runs. Fibre connectors include LC small form factor plugs common in modern equipment, SC square plugs, ST bayonet plugs on older multimode plant, and MPO multi fibre connectors for parallel systems. Dirty fibre ends cause loss that no settings change can cure.

### Straight through, crossover thinking, and testing

Straight through cables connect pin 1 to pin 1 through pin 8 to pin 8 and suit host to switch links. Crossover cables swap transmit and receive pairs and historically joined two similar devices directly. Modern interfaces using auto MDIX detect the attached cable type and adjust, so one straight through cord usually serves every case. Exam items with older phrasing still expect the classic rule: like to like devices once needed crossover, unlike devices used straight through. Answer with the rule the scenario dates imply, and note auto MDIX in modern contexts.

Polarity matters on fibre pairs. Transmit must meet receive at the far end. Duplex fibre cords are labelled and often clipped so reversing is deliberate. A link that is dark at both ends may simply have crossed transmit and receive strands at a patch panel. Copper links show speed and duplex negotiation as first evidence. Fibre links need light level checks with proper testers by trained staff. Cleaning and inspection before measurement prevents chasing phantom loss from finger oil on a connector face.

Cable labelling is a support skill disguised as housekeeping. Label both ends, record patch panel and switch port numbers, and photograph untidy racks before disturbing them. Many classroom outages trace to a cord moved during cleaning. A five minute label check beats a five hour configuration hunt. When a replacement cord fixes a fault, keep the suspect cord bagged and labelled so the pattern can be studied instead of vanishing into a drawer.

## How it works in practice

Sort leads by connector and test the Ethernet run by negotiated speed. Interface speed falls from gigabit to 100 Mbit/s when one pair is damaged on older signalling, a clue explained below the commands.

```
Windows negotiated speed check
netsh interface show interface

Linux link check
ip link show
cat /sys/class/net/eth0/speed

Cable sorting notes
RJ-45: eight contacts, wider plug
RJ-11: four or six contacts, narrower plug
LC fibre: small square clip connector
SC fibre: larger square connector
```

ip link output includes link state and often negotiated details on the terminal line. The sysfs speed file reports the negotiated rate directly on Linux systems that expose it. A drop from 1000 to 100 on a known gigabit port points at pair damage, a poor termination, or a cord limited to older categories. Fibre leads sort by connector shape before any pairing decision. The physical layer verdict comes first because every higher layer inherits its defects.

| Medium or connector | Identifying feature | Common use | Watch point |
| --- | --- | --- | --- |
| UTP patch cord with RJ-45 | Wide plug, eight contacts | Host to switch Ethernet | Pair damage lowers speed |
| RJ-11 plug | Narrower modular plug | Telephone handset lines | Fits some data jacks wrongly |
| Coax with F connector | Round cable, screw collar | Cable television plant | Impedance families differ |
| Multimode fibre LC or SC | Light coloured jacket often | In building backbone | Mode and connector match |
| Single mode fibre | Narrow core, yellow jacket often | Campus and provider links | Laser grade equipment needed |

:::predict Evidence: the classroom cable seats in a data jack, but the endpoint reports link down; the cable has a narrow telephone style modular plug. What is the safest next check?
Read the port and cable labels, then use an appropriate cable tester or known correct Ethernet patch lead. A plug seating physically does not prove that its contacts match the Ethernet pairs. Do not force or repurpose the telephone lead in the data port. If a known good cable restores link, document and remove the mismatched lead; if not, continue with port status and the remaining physical path.
:::
```oca-lab
{
  "id": "ccst-31-cable-triage-v1",
  "type": "branch",
  "title": "Trace the classroom link fault",
  "start": "inspect",
  "nodes": {
    "inspect": {
      "prompt": "A classroom endpoint is link down and the installed lead has a telephone style plug. What is the first safe action?",
      "choices": [
        {
          "label": "Check labels and test with the correct Ethernet lead.",
          "verdict": "best",
          "outcome": "The technician can isolate a lead mismatch safely.",
          "explain": "Physical fit alone does not establish correct Ethernet wiring.",
          "next": "result"
        },
        {
          "label": "Push the plug harder until it locks into the jack.",
          "verdict": "avoid",
          "outcome": "The port or connector may be damaged.",
          "explain": "A connector mismatch is not fixed by force."
        }
      ]
    },
    "result": {
      "prompt": "A known good Ethernet patch cord restores link. What should the ticket record?",
      "choices": [
        {
          "label": "Record the mismatched lead and replace it with the correct cable.",
          "verdict": "best",
          "outcome": "The physical cause is documented and corrected.",
          "explain": "The successful substitution ties the symptom to the original lead."
        },
        {
          "label": "Replace the switch because the original link was down.",
          "verdict": "avoid",
          "outcome": "Healthy switching hardware may be replaced without cause.",
          "explain": "The known good cable restored link, identifying the lead as the issue."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Forcing an RJ-11 telephone plug into a data jack because it seats.
- Assuming a four pair gigabit link works at full speed with a damaged pair.
- Exceeding 100 metres of twisted pair without an active device or fibre.
- Mixing single mode fibre with multimode equipment at either end.
- Handling fibre connector faces and then blaming the far end for loss.
:::

:::exam-lens Exam focus
- RJ-45 serves Ethernet patch cords with eight contacts.
- RJ-11 serves telephone lines and must stay out of data jacks.
- Coax serves television and radio plant, not modern Ethernet drops.
- Multimode serves short runs. Single mode serves long runs.
- Straight through suits host to switch. Auto MDIX handles old crossover cases.
:::

## Summary

- Identify media by connector before debugging protocols.
- Category and length decide twisted pair capability.
- Fibre polarity and cleanliness decide fibre link health.
- Labels and port records turn cable faults into quick fixes.
- Negotiated speed is physical layer evidence.
