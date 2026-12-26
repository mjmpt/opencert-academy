---
id: aplus-l-2-4.4
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-4.4]
lang: en
title: "Safety procedures for IT work"
summary: "How to protect yourself and equipment: electrical safety, ESD protection, safe lifting, handling batteries and toner, fire safety, personal protective equipment and compliance with local safety rules."
origin: ai-draft
sources:
  - url: https://osha.europa.eu/en/themes/musculoskeletal-disorders
    title: "Musculoskeletal disorders (EU-OSHA)"
    checked: 2026-11-24
    expect: ["musculoskeletal"]
  - url: https://environment.ec.europa.eu/topics/waste-and-recycling/batteries_en
    title: "Batteries (European Commission)"
    checked: 2026-11-24
    expect: ["batteries"]
  - url: https://csrc.nist.gov/glossary/term/uninterruptible_power_supply
    title: "Uninterruptible power supply (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["uninterruptible power supply"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A technician is asked to service a server power supply, move three 30 kg UPS units to the second floor, clean a laser printer that spilled toner and assess a swollen laptop battery, all before lunch. Each task has a safety risk: electric shock, back injury, toner exposure and battery fire. Following approved procedures protects the technician, colleagues and the equipment.
:::

## What you need to know

### Electrical safety

- **Disconnect power** before opening equipment: shut down, switch off and unplug. For servers with redundant PSUs, unplug all cords.
- **Never open power supplies, monitors with high-voltage parts, or UPS battery compartments** unless trained; capacitors can hold a dangerous charge after unplugging.
- Use equipment with intact cords and plugs; do not use damaged cables.
- Remove jewelry such as rings and watches when working inside equipment.
- Follow **lockout/tagout** procedures in facilities that use them, so nobody restores power while you work.
- Report damaged outlets, overloaded power strips and daisy-chained extension cords.

### ESD protection

Electrostatic discharge damages components even when you do not feel it.

- Wear an **antistatic wrist strap** connected to ground or the equipment chassis.
- Work on an **antistatic mat**; keep components in **antistatic bags**.
- Touch a grounded metal surface before handling parts if no strap is available.
- Avoid carpet and wool clothing; keep humidity reasonable.
- Hold boards by the edges and do not touch contacts.

Do not wear a wrist strap when working on high-voltage equipment such as power supplies or CRT monitors.

### Equipment handling and lifting

- **Lift with the legs**, keep the back straight and the load close to the body.
- Know your limit and the workplace rules; use a **cart or dolly** and **team lifts** for heavy items such as UPS units, servers and printers.
- Plan the route: clear obstacles, use lifts rather than stairs.
- Mount heavy equipment low in racks; use rack rails and get help when installing servers.

### Batteries, toner and chemicals

- **Swollen or damaged lithium-ion batteries**: do not charge, bend, puncture, compress or casually remove them. Stop using the device and follow the incident procedure and manufacturer guidance. Use a fire-resistant container or approved collection method only as directed by the trained, authorized handling procedure.
- **Toner** is a fine powder: clean spills with a **toner vacuum** or damp cloth, not a normal vacuum; wear a mask and gloves for large spills; wash with cold water.
- **Cleaning chemicals**: use the right product (isopropyl alcohol for contacts and print heads); read the **safety data sheet (SDS)** for handling, protective equipment, first aid and disposal.

### Fire safety

- Know where extinguishers are and which type to use. Electrical fires need extinguishers rated for electrical equipment (such as CO2 or clean agent); never use water on powered equipment.
- Keep exits and walkways clear of cables and boxes.
- Server rooms may have special suppression systems; know the evacuation procedure.

### Personal protective equipment (PPE)

Safety glasses when cutting cable or working with compressed air, gloves for sharp edges and chemicals, masks for dust and toner, and hearing protection in loud data centers.

### Compliance

Follow local government and workplace health and safety regulations, building codes for cabling and power, and company policies. Report incidents and near misses.

### Workplace ergonomics and travel

Technicians often carry equipment between sites. Use bags with wheels for heavy kits, secure equipment in vehicles so it does not move during braking, and never leave devices visible in parked cars. When working in customer premises, follow their safety rules and sign-in procedures, and ask where the nearest exits and first aid kits are. In data centers, follow the site's rules for raised floors, cold aisles and hearing protection, and never prop open doors that are part of the fire suppression design.

### Reporting incidents and near misses

Report injuries, electrical shocks, battery incidents and near misses through the company's process, even when nobody was hurt. Near-miss reports show risks before they cause harm, such as a frayed cable at a desk or a rack that wobbles. Fixing them is cheap compared with an injury or an equipment fire.

If a task falls outside your training, the equipment procedure or local policy, stop and ask the responsible supervisor. A familiar-looking chassis does not establish that its internal parts are safe to service. Record the model and the reported symptom, keep people away from an immediate hazard, and use the approved escalation route. Do not bypass an interlock, defeat a safety device or improvise a repair to meet a deadline.

Treat a swollen or damaged battery as a hazard that needs controlled handling. Do not charge, bend, puncture, compress or casually remove it. Stop using the device, keep it away from combustible materials when that can be done without handling the battery, and follow the organization's incident procedure and the manufacturer's instructions. Removal should be attempted only when the design, training and approved procedure allow it. Arrange an approved collection route; do not put the battery in ordinary waste or a general recycling bin.

The safest lifting decision may be to delay the move. Check the route and destination first, consider the equipment's shape as well as its weight, and use a cart, lift or trained helpers when required by workplace rules. Do not lift an awkward load alone just because its weight seems manageable. If the route is blocked or the equipment cannot be controlled, stop and get help. A team lift needs a clear lead person and a shared plan for setting the load down.

For electrical work, distinguish a routine external check from internal service. A technician can report a damaged cord or move a device only when the action is safe under local procedure. Internal work must follow the equipment guide and site isolation rules. Disconnecting power does not make every component immediately safe, so do not open a power supply or battery enclosure to inspect it. Keep the work area clear and report any shock, smoke, unusual heat or damaged insulation through the incident process.

## How it works in practice

```text
Server PSU service:
  - Confirm the exact model and approved vendor procedure with the server owner
  - If the procedure requires shutdown, schedule downtime, shut down and disconnect all power cords
  - Service only a hot-swappable unit when the equipment is designed for it and you are authorized; never open the PSU
  - Follow the vendor procedure for ESD protection and verify status after the work
UPS units (3 x 30 kg):
  - Use a cart and the lift; team lift onto the rack shelf; mount at the bottom of the rack
Toner spill:
  - Printer off and cool; mask and gloves; toner vacuum; damp cloth for residue; bag waste
Swollen laptop battery:
  - Stop using the device; do not charge, press or casually remove the battery
  - Follow the incident procedure and vendor guidance; arrange approved handling and collection, then log the incident
```

### Safety in the workplace

Most IT injuries are not shocks but strains, trips and cuts: lifting equipment badly, tripping on cables across walkways, cutting fingers on sharp case edges. Route cables in trays or under covers, keep work areas tidy, close rack doors and cabinets, and take breaks during long cabling jobs. Ergonomics matter too for technicians who spend hours at a desk: a screen at eye level, a supportive chair and regular movement reduce long-term injury.

Keep a small safety kit in the IT room: antistatic straps and bags, nitrile gloves, safety glasses, dust masks, a fire-resistant battery container, a toner vacuum and the SDS folder for chemicals and consumables. Check it every quarter and restock what has been used.

Make sure every new technician knows where the kit is, how to use the fire extinguisher, and who to call after an incident, as part of their first-week induction.

:::warning Common pitfalls
- **Opening a PSU or UPS** to "have a look".
- **Wearing a wrist strap while working on high-voltage parts.**
- **Lifting heavy equipment alone** or with a bent back.
- **Using a normal vacuum on toner.**
- **Charging or storing swollen batteries** in a drawer.
- **Water on electrical fires.**
:::

:::predict A laptop battery is visibly swollen, and the user asks you to remove it quickly so the laptop can be returned to service. What is the safe next step?
Stop using the device and do not charge, press, puncture or casually remove the battery. Keep people away from the hazard, follow the site's incident procedure and the manufacturer's guidance, and arrange approved handling and collection. Only remove it if the device design, your training and the approved procedure all permit that work.
:::

:::exam-lens Exam focus
- Apply electrical safety: disconnect power, avoid opening PSUs, lockout/tagout, remove jewelry.
- Use ESD protection: wrist strap, mat, bags, grounding.
- Use safe lifting techniques and equipment.
- Handle batteries, toner and chemicals with SDS guidance and PPE.
- Know fire safety basics and comply with local regulations.
:::

## Summary

- Unplug before opening; never open PSUs or UPS battery units.
- Wrist straps and mats protect components from ESD.
- Lift with your legs; use carts and team lifts.
- Stop using a device with a swollen battery. Follow manufacturer guidance and arrange approved collection by trained staff.
- Read the SDS and wear the right PPE.
