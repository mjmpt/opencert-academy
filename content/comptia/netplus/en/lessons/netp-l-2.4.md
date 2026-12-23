---
id: netp-l-2.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.4]
lang: en
title: "Physical installations: racks, cabling, power and environment"
summary: "What matters when installing network gear: IDF and MDF rooms, rack units and airflow, patch panels and cable management, power (UPS, PDU, circuits), environmental monitoring, fire suppression and physical security."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/af/
    title: "IEEE 802.3af DTE Power via MDI (IEEE 802.3 WG)"
    checked: 2026-11-24
    expect: ["power"]
  - url: https://csrc.nist.gov/glossary/term/availability
    title: "Availability (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["availability"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls"
    checked: 2026-11-24
    expect: ["security and privacy controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief IDF closet overheats after adding PoE switches to a closed rack
A growing law firm takes a second floor. The plan says "put the switches in the cleaning cupboard". During the walk-through, the network technician finds no cooling, a single wall socket shared with a vacuum cleaner, a water pipe across the ceiling and no lock on the door. Last year the main server room overheated in August and two switches failed. The partner in charge asks what a proper installation needs and what it will cost. This lesson covers the physical side of networks, which causes more outages than most configuration errors.
:::

## Plan rack airflow, cable management, UPS power, and grounding

### Rooms and distribution

- The **main distribution frame (MDF)** is the central room where the internet circuits, core switches, firewalls and servers usually sit.
- **Intermediate distribution frames (IDFs)** are smaller wiring closets on each floor or building section, connected to the MDF by backbone cabling (often fiber).
- **Demarcation point (demarc)**: where the provider's responsibility ends and yours begins. Know where it is and label it.
- Horizontal copper runs from IDF to wall outlets are limited to **100 meters** for twisted-pair Ethernet (90 m permanent link plus patch cords), so large floors need more than one IDF.

### Racks

- Rack equipment height is measured in **rack units (U)**: 1U = 1.75 inches (44.45 mm). Common racks are 42U.
- **Two-post** racks hold patch panels and light switches; **four-post** racks and enclosed cabinets hold servers and heavy gear.
- Plan **airflow**: most network and server gear pulls cold air in the front and exhausts hot air at the back. Arrange rows in **hot aisle / cold aisle** layout, use blanking panels in empty spaces, and keep switch airflow direction (front-to-back or back-to-front) consistent with the room.
- Heavy equipment goes low; leave space for cable management and growth.

### Cabling and labeling

- **Patch panels** terminate horizontal cables in the rack; short patch cords connect panels to switches.
- Use horizontal and vertical **cable managers**, keep power and data separated, respect bend radius (especially for fiber) and avoid tight cable ties that crush cables.
- **Label** both ends of every cable and every port, and keep the documentation (port maps, rack diagrams) current.
- Plenum-rated cable is required in air-handling spaces by building codes in many places.

### Power

| Component | Purpose |
|---|---|
| Dedicated circuit | Prevents other loads from tripping the network gear's breaker |
| UPS (uninterruptible power supply) | Keeps equipment running through short outages and lets it shut down cleanly in long ones; sized in VA/W and runtime |
| PDU (power distribution unit) | Distributes power in the rack; managed PDUs report load and can switch outlets remotely |
| Redundant power supplies | Dual PSUs on separate PDUs and circuits survive one failure |
| Generator | Long outages, with automatic transfer switch |
| PoE budget | Total power the switch can deliver to phones, APs and cameras |

Calculate the load: add the wattage of all devices, keep the UPS at a safe fraction of its capacity, and check runtime at that load.

### Environment

Monitor **temperature** and **humidity** with sensors that alert. Too much heat shortens hardware life; too little humidity raises static risk; too much causes condensation. Keep water pipes away or add leak detection. Rooms need **fire suppression** suited to electronics (clean agent systems are common in server rooms; sprinklers are often required by code), plus smoke detection.

### Physical security

Lock rooms and cabinets, control access with badges and logs, use cameras where justified, and never leave patch ports active in public areas. Physical access to a switch gives an attacker a console port and a way to bypass network controls.

### Documentation for the room

Every installation needs a small set of documents kept next to the rack and in the IT wiki: a **rack elevation** (what sits in each U), a **port map** from patch panel to wall outlet, a **power map** (which device sits on which PDU, UPS and circuit), and the contact details and circuit IDs for the provider at the demarc. When a technician is called at night, these documents decide whether the fix takes ten minutes or two hours. Update them as part of every change, not later.

## Audit physical installations for cooling and circuit capacity

The technician's recommendation for the new floor:

1. **Room**: convert a small office into an IDF instead of the cupboard. It gets a lockable door with badge access, a dedicated 20 A circuit, a small split air-conditioning unit and a temperature and humidity sensor that emails the IT inbox.
2. **Rack**: one 24U enclosed cabinet with front-to-back airflow, two 48-port patch panels, two 48-port PoE switches, horizontal managers between panels and switches, blanking panels in unused space.
3. **Backbone**: two strands of OM4 multimode fiber to the MDF on the floor below (about 40 m), with SFP+ modules for 10 Gbps uplinks.
4. **Power**: a 1500 VA line-interactive rack UPS. Load calculation:

```
2 x PoE switch (base)          2 x 60 W  = 120 W
PoE devices: 20 phones x 6 W            = 120 W
             6 APs x 15 W               =  90 W
Patch panel lights, sensor               =  10 W
Total                                    ≈ 340 W
UPS 1500 VA / 1000 W -> about 34 % load; vendor chart gives about 25 minutes runtime
```

5. **Documentation**: rack elevation diagram, port map and labels (`IDF2-PP1-24` on the panel, the same on the wall outlet).

The partner approves the office conversion after seeing that the cupboard plan would have repeated last summer's failure.

Verify total PoE watt budgets (including peak boot draw) alongside thermal limits and dual A/B power feeds before installing high-density switches in remote branch closets.

:::predict Why should server racks face front-to-front and back-to-back in hot/cold aisle layouts?
Matching intake fronts and exhaust backs stops hot exhaust air from recirculating into adjacent equipment intakes, maximizing cooling efficiency.
:::

:::warning Avoid overloading a single UPS circuit with dual-PSU core switches
- **Closets without cooling.** Switches and UPS batteries fail early in heat. Plan cooling from day one.
- **Sharing circuits with other loads.** A kettle or vacuum trips the breaker. Use a dedicated circuit.
- **Ignoring the 100 m copper limit.** Long runs cause errors that look like software problems. Add an IDF or use fiber.
- **No labels.** Every move turns into tracing cables by hand. Label both ends.
- **Mixed airflow directions.** Back-to-front switches in a front-to-back rack blow hot air into the intake. Match airflow.
- **Network rooms left open.** Physical access defeats most network security controls.
:::

:::exam-lens Verify physical rack standards, airflow, power budgets, and labeling
- Explain MDF, IDF, demarc and backbone versus horizontal cabling.
- Plan racks: rack units, airflow, hot and cold aisles, cable management and labeling.
- Choose power components: dedicated circuits, UPS, PDU, redundant PSUs, generators, PoE budget.
- Explain environmental controls (temperature, humidity, fire suppression) and physical security.

Key takeaways:

- The MDF holds core gear; IDFs serve floors through backbone links.
- Racks need planned airflow, cable management and labels.
- Dedicated circuits, UPS, PDUs and redundant supplies keep power stable.
- Monitor temperature and humidity and use suitable fire suppression.
- Lock network rooms; physical access bypasses logical controls.
:::
