---
id: aplus-l-2-4.5
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-4.5]
lang: en
title: "Environmental impacts and local environmental controls"
summary: "How temperature, humidity, ventilation and power affect IT equipment, how UPS units, surge protectors and air quality controls protect it, and how to dispose of electronics, batteries and toner according to local rules."
origin: ai-draft
sources:
  - url: https://environment.ec.europa.eu/topics/waste-and-recycling/waste-electrical-and-electronic-equipment-weee_en
    title: "Waste from electrical and electronic equipment (European Commission)"
    checked: 2026-11-24
    expect: ["weee"]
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
A small manufacturing company keeps its server, NAS and network rack in a storeroom next to the workshop. In summer, the room reaches 35 C, and a fine dust from the workshop coats everything. The NAS failed twice this year, the UPS beeps several times a week, and a pile of old monitors, batteries and toner cartridges sits in the corner waiting "for someone to deal with it". The owner asks what to fix first.
:::

## What you need to know

### Temperature and humidity

Electronics produce heat and fail faster when hot. Keep equipment rooms within the manufacturer's operating ranges; many organizations aim for roughly 18 to 27 C at the equipment air intake. Watch for **hot spots** near racks and closed cabinets.

**Humidity** matters too:
- **Too low** humidity increases static electricity and ESD risk.
- **Too high** humidity causes condensation and corrosion.
Keep relative humidity in a moderate range and avoid rapid changes.

### Ventilation and airflow

- Equipment draws air from the front and exhausts it at the back. Arrange racks in **hot aisle / cold aisle** rows in larger rooms.
- Use **blanking panels** in empty rack spaces so hot air does not recirculate.
- Keep vents and filters clean; do not stack devices on top of each other.
- Small rooms need dedicated cooling, not just an open door.

### Air quality

Dust, smoke and particles clog fans and heat sinks, and some dust is conductive. Use **air filters**, enclosures and regular cleaning with compressed air or an electronics vacuum. Keep equipment rooms away from workshops, kitchens and printers where possible.

### Power protection

| Device | Protects against |
|---|---|
| Surge protector | Spikes and surges (rated in joules) |
| Line conditioner | Noise and minor voltage variation |
| Uninterruptible power supply (UPS) | Outages, brownouts, sags; gives time to shut down |
| Generator | Long outages (with a UPS to bridge the start-up time) |
| Power distribution unit (PDU) | Distributes power in racks, sometimes with monitoring |

A UPS that beeps often is switching to battery because of sags or outages, or is warning of a failing battery. Check its event log and battery age (batteries usually last a few years). Do not plug laser printers into a UPS; their fusers draw too much current.

### Monitoring

Environmental sensors report temperature, humidity, water leaks and door status, and send alerts by email or to a monitoring system. Many UPS units and PDUs include network cards with logging.

### Disposal and the environment

Electronic waste contains hazardous materials and valuable metals. Follow local rules:

- **Electrical and electronic equipment**: use certified e-waste recyclers or manufacturer take-back schemes (for example, under the EU WEEE rules).
- **Batteries**: collect separately; lithium-ion batteries are a fire risk in general waste.
- **Toner and ink cartridges**: return through vendor recycling programs.
- **Monitors and older displays**: some contain hazardous substances and need specialist recycling.
- **Data-bearing devices**: sanitize or destroy data before recycling.
- Check the **safety data sheet (SDS)** for chemicals and consumables.

### Energy efficiency

Choose efficient equipment (high-efficiency power supplies), power-management settings, and virtualization to reduce the number of physical servers. Lower energy use reduces cost and heat.

### Responding to environmental alarms

Decide in advance what happens when a sensor alerts. For high temperature: check the cooling unit, reduce load by shutting down non-essential systems, open a ticket with the facilities team and, if temperatures keep rising, shut down servers in a controlled order before they overheat. For water leaks: cut power to affected equipment if it is safe to do so and call facilities. For long power outages: follow the UPS shutdown order (applications, then servers, then storage, then network). Write these steps in a short runbook stored where on-call staff can reach it even if the network is down.

## How it works in practice

```text
Priority 1: Heat and dust (equipment failures)
  - Move rack to a cleaner room or add a sealed enclosure with filtered cooling
  - Add a small dedicated air conditioning unit; target about 22 C at intakes
  - Install blanking panels; clean filters monthly
  - Add a temperature and humidity sensor with email alerts
Priority 2: Power (UPS beeping)
  - UPS log: 14 transfers to battery in a month, battery 5 years old
  - Replace battery; ask the electrician to check the supply for sags (workshop machines)
  - Configure automatic shutdown of server and NAS on low battery
Priority 3: E-waste corner
  - Inventory items; wipe or destroy any drives
  - Keep batteries separate only under the approved handling procedure; arrange certified recycler collection
  - Return toner through the vendor program; keep collection receipts
```

### Planning for growth

When adding equipment, check that cooling and power capacity still cover the load. A small rack with a few servers, a NAS and switches can produce more heat than an office air conditioner can remove. Add up the equipment's power draw, check the UPS's rated capacity and runtime, and leave headroom. Record the room's temperature trends after each addition.

Test the runbook once a year, for example by simulating a cooling failure on a weekend, and update it with what you learn. Include contact numbers for facilities, the electrician and the cooling contractor, and the location of the room's power isolation switch.

Store a printed copy of the runbook and the contact list inside the equipment room door, because the digital copy may be unreachable during the very outage it describes. Check the copy matches the current version whenever the runbook changes.

Note the date of the last test on the printed copy.

Treat an alert as evidence to investigate, not as a diagnosis by itself. Compare the sensor reading with its recent history and the location of the sensor. A single high reading near a warm exhaust may not describe the air entering every device, while a rising intake temperature across several sensors points to a broader cooling problem. Check whether a sensor is reporting a stale value or a communication failure before making a facility change. Record the time, location, reading and actions in the ticket so the facilities team can correlate it with cooling and power events.

Use the equipment manufacturer's operating limits for each device. The general target in this lesson is a planning example, not permission to exceed a product limit or a building rule. If temperatures continue to rise, follow the approved runbook and escalation path. A technician should not improvise electrical work, move a loaded rack, or change building cooling controls without authorization. Ask facilities to assess the room and the equipment load, and document any temporary operating decision.

When an alert and an equipment symptom occur together, separate the possibilities before changing several things at once. For example, an audible UPS alarm may be related to a power event or a battery condition; its event log and status help narrow the cause. A hot rack may also have blocked airflow or dusty filters. Preserve the observed readings and timestamps, check the documented indicators, and make one authorized change at a time. This leaves a useful record and makes it easier to tell whether the change helped.

Waste handling also needs a documented owner. Keep discarded equipment in a controlled area until an approved collection is arranged, and track any device that may contain storage. Sanitization or destruction must match the organization's policy and the device's condition. Separate batteries from general equipment according to local rules, and keep collection receipts with the asset record. If the correct route is unclear, hold the item securely and ask the environmental or facilities contact instead of guessing.

```oca-lab
{
  "id": "aplus-l-2-4-5-environment-triage",
  "type": "branch",
  "title": "Triage an equipment-room alert",
  "prompt": "Use the recorded evidence to choose the next safe, useful action.",
  "start": "heat",
  "nodes": {
    "heat": {
      "prompt": "The intake sensor has risen across several readings. A technician also finds a dusty filter. What should happen first?",
      "choices": [
        {"label": "Record the readings, check the approved cooling runbook, and contact facilities while reducing nonessential load only as authorized.", "next": "ups", "verdict": "best", "outcome": "Investigate the supported cooling risk", "explain": "A trend at the intake plus a dusty filter supports a cooling investigation. Follow local authority and escalation rules."},
        {"label": "Move the loaded rack and change the building thermostat without asking facilities.", "verdict": "avoid", "outcome": "Make uncontrolled facility changes", "explain": "The evidence does not authorize moving a loaded rack or changing building controls. Use the runbook and facilities contact."}
      ]
    },
    "ups": {
      "prompt": "The UPS log shows recent transfers to battery and an old battery. What should the technician do next?",
      "choices": [
        {"label": "Save the event log, check the documented status, and ask the qualified owner or electrician to assess the power issue and replacement procedure.", "verdict": "best", "outcome": "Preserve evidence and escalate safely", "explain": "The log supports investigation but does not identify a single cause. Do not open the UPS; follow the approved service route."},
        {"label": "Open the UPS enclosure to inspect the battery and internal wiring.", "verdict": "avoid", "outcome": "Enter an unsafe service boundary", "explain": "The lesson's safety guidance says not to open UPS battery compartments unless trained and authorized. Escalate through the approved procedure."}
      ]
    }
  },
  "trademark": "Illustrative equipment-room troubleshooting exercise."
}
```

:::warning Common pitfalls
- **Server rooms that double as storerooms or workshops.**
- **Ignoring UPS alarms** until the battery fails during an outage.
- **No environmental monitoring**, so heat problems are found only after failures.
- **Laser printers on UPS outlets.**
- **Throwing batteries and electronics in general waste.**
- **Recycling devices without sanitizing their storage.**
:::

:::predict Several temperature sensors show a rising intake trend, and a UPS log records repeated transfers to battery. Which evidence should guide the first response, and what should remain with the qualified facilities or electrical contact?
Record the readings, sensor locations, timestamps and UPS events. Follow the runbook and notify facilities about cooling, while the qualified electrical contact assesses the supply and UPS service path. Do not open the UPS or alter building controls based on an alert alone.
:::

:::exam-lens Exam focus
- Explain the effects of temperature, humidity, ventilation and air quality on equipment.
- Choose power protection: surge protectors, line conditioners, UPS, generators, PDUs.
- Use environmental monitoring and maintenance.
- Dispose of equipment, batteries and consumables according to local regulations and SDS guidance.
:::

## Summary

- Keep equipment cool, at moderate humidity and in clean air.
- Use proper airflow: front to back, blanking panels, clean filters.
- Protect power with surge protection and UPS units; replace UPS batteries on time.
- Monitor temperature, humidity and power with alerts.
- Recycle e-waste, batteries and toner through approved channels after sanitizing data.

The order is a local decision based on risk and the available evidence. The failed NAS and dusty, hot room support an early review of cooling and airflow. The UPS log and battery age support a separate power investigation, but they do not prove that the building supply is the only cause. Keep the log, ask the qualified electrician to assess the supply, and do not open the UPS. Before changing the backup power arrangement, confirm the equipment load and shutdown requirements with the system owner.

After the corrective work, compare readings and event logs with the original ticket. Confirm that alerts arrive at the right on-call contact, that the runbook identifies who may shut down equipment, and that recovery steps do not depend on network access during an outage. Close the ticket only after the owner has reviewed the evidence and any remaining risk has an assigned follow-up.
