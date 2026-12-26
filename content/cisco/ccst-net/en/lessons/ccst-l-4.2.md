---
id: ccst-l-4.2
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-4.2]
lang: en
title: "Cabling from a network diagram"
summary: "Use a provided network diagram to attach patch cables between switches and routers in small topologies including power and rack layout."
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
An engineer slides a one page diagram across the desk. Two access switches, one router, two patch panels, and a row of labelled wall points must become a working small network before staff arrive. Every cord has a named start and end. Power strips sit on the correct side of the rack. Nothing is improvised. Diagram literacy turns a tangle of blue cords into a sequence: power last, copper patch by label, fibre by labelled pair, patch panel connections by port map. The exam calls this attaching appropriate cables from an engineer diagram, and the marks reward order and labelling as much as speed.
:::

## What you need to know

### Reading the diagram before touching a cord

A small topology diagram shows devices, interfaces, cable types, and endpoints. Read device names first, such as SW1, SW2, and R1, then interface labels such as Gi1/0/1 or the router WAN named interface list supplied by the engineer. Trace each line from one device box to the next and note the medium on the line: copper patch, fibre pair, console, or power. Note ports that must stay empty for future growth. Note patch panel numbers and wall point labels. A diagram without interface labels still constrains device to device pairing, and the ticket should record the chosen ports.

Physical rack layout follows airflow and service logic. Ventilation spaces stay clear. Heavy switches sit low where rails and shelves support them. Patch panels sit near the switches they feed to keep cords short. Fibre distribution stays separated from copper patch cords where space allows. Power distribution runs to protected strips with slack for service loops. Cable managers hold bundles without crushing door closures. Photograph the finished front before closing doors so the next visit starts from evidence rather than memory.

Power planning precedes data cabling. Confirm voltage, socket count, breaker capacity, and uninterruptible supply coverage for network devices that phones and access points depend on. PoE switches feed phones and access points through data cords, so those cords carry power as well as traffic. Label power strips and record which devices share each circuit. A tidy rack on one overloaded circuit fails together during a fault that labelled strips would have localised in seconds.

### Patching copper, fibre, and console correctly

Copper patch cords join switch ports to patch panels, patch panels through horizontal runs to wall points, and wall points to devices. Short labelled cords reduce clutter and crosstalk risk. Dress cords with service loops instead of tight bends. Keep cords away from sharp metal edges. Test each new link for negotiation speed after seating. A link light without expected speed suggests category limits, damaged pairs, or a cord built for older signalling. Replace and retest before escalating configuration theories.

Fibre patching uses matched connector types and modes at both ends, respects polarity, and keeps protective caps on unused ends. Multimode cords connect multimode optics. Single mode cords connect single mode optics. Mixing modes and connectors invents loss. Bend radius limits prevent microbending signals out of the glass. Fibre work stops at cleaning, seating, and visual checks for entry level staff. Light measurement and splicing belong to trained fibre technicians with proper instruments.

Console cables provide out of band management when network access fails. A labelled console lead from a laptop to the switch console port allows recovery work without disturbing production links. Serial adapters and USB console leads are common in kits. Keep one tested console kit in the rack cabinet with a known working laptop profile. The diagram may omit console leads because they are temporary. The plan should still name which port belongs to which device so recovery starts in minutes.

### Small topologies and verification order

Star topologies hang every access device from a central switch or stack. Extended star designs cascade access switches from distribution switches in larger sites. Ring patterns appear in stack cabling and some resilient designs. Mesh patterns appear between core devices where multiple paths protect service. Reading the shape predicts failure scope. A failed central switch darkens the whole star. A failed access switch darkens one closet. A broken stack ring cable degrades redundancy before it breaks service.

Verification follows power order. Apply power to core devices first, wait for system indicators to pass boot, then patch uplinks, then access links, then endpoints. Confirm link lights against the diagram line by line. Confirm negotiated speeds on host facing links. Ask the engineer for show command output on uplinks when management access exists. Test one endpoint per switch and one endpoint per wall point group. Record actual ports used beside diagram labels so documentation ages gracefully.

Change discipline protects the next incident. Label both ends of every new cord. Update the port map. Bag removed cords with notes instead of losing fault evidence in a parts bin. Photograph the rack front and rear where relevant. Note spare ports and spare cords. The diagram ceases to be a project artefact and becomes the site memory that support staff consult years later when the original installer has moved on.

## How it works in practice

Cable switch SW1 port 24 to patch panel PP1 port 24 for wall point W24, then verify link and negotiated speed from the desk PC.

```
Diagram lines
SW1 Gi1/0/24 to PP1 port 24
PP1 port 24 to wall point W24 by fixed horizontal run
W24 to desk PC by short patch cord

Verification session
ip link show
ping -c 4 192.168.20.1
```

Link at the switch plus link at the PC proves cord seating and run continuity. Negotiated speed in the ip link detail or interface settings should match the design for that PC class. A 100 Mbit/s result where gigabit was designed sends the technician back to cord category and pair condition. Gateway ping then proves layer 2 and layer 3 paths through the new link. Diagram, lights, speed, ping: each verdict gates the next step.

| Diagram element | Meaning in practice | Cabling action | Verification |
| --- | --- | --- | --- |
| Device box with interface label | Named start or end point | Patch exactly that port | Link light at named port |
| Copper line between boxes | Eth patch path | Labelled straight through cord | Negotiated speed check |
| Fibre line with pair marks | Optical link | Matched mode cords, polarity kept | Link state, trained test if dark |
| Patch panel number | Fixed cabling cross connect | Short patch cord by port map | Wall point to PC link test |
| Power strip label | Feed and circuit scope | Load by plan, label output | Boot indicators pass |

:::predict The diagram maps SW1 Gi1/0/24 through PP1 port 24 to wall point W24, but the desk PC reports a 100 Mbit/s link where gigabit is expected. Which evidence should be checked first?
Confirm the patch cord category and pair condition, then compare both ends against the diagram before investigating configuration.
:::

:::warning Common pitfalls
- Patching by proximity instead of diagram labels.
- Bending fibre cords tighter than the bend radius allows.
- Powering everything at once before boot verification.
- Leaving old cords connected with no record of purpose.
- Forgetting console kits until management access is needed.
:::

:::exam-lens Exam focus
- Diagrams name devices, interfaces, media, and endpoints.
- Rack layout protects airflow, support, and service loops.
- Copper patches follow panel port maps. Fibre follows mode and polarity.
- Power order is core first, uplinks second, access last.
- Both ends of every cord get labels.
:::

## Summary

- Sequence beats speed in physical build work.
- Link and speed checks gate higher layer tests.
- Photographs and port maps preserve the build.
- Spare ports and cords are part of the design.
- Console access is planned before it is needed.
