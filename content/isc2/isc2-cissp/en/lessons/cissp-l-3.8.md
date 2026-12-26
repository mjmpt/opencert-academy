---
id: cissp-l-3.8
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-3.8]
lang: en
title: "Apply security principles to site and facility design"
summary: "Choosing and laying out a site with hazard analysis, CPTED, security zones, layered barriers and life safety in mind, before a single wall is built."
origin: ai-draft
sources:
  - url: https://www.cisa.gov/topics/physical-security
    title: "Physical Security (CISA)"
    checked: 2026-11-25
    expect: ["physical security"]
  - url: https://csrc.nist.gov/glossary/term/defense_in_depth
    title: "Defense-in-depth (NIST CSRC glossary)"
    checked: 2026-11-25
    expect: ["defense-in-depth"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional insurer plans a new data center and operations building. The facilities team shortlists three plots. The cheapest sits on a river flood plain, next to a chemical plant, with a public car park running right up to the building wall. The second is on an industrial estate with one access road. The third costs more but sits on higher ground, near two power substations and two fiber routes. The CFO asks the security architect for a one-page recommendation by Friday: "Which plot, and what must the design include so that we do not pay for security twice?" The answer starts long before locks and cameras. Site selection and facility design are the cheapest physical security decisions an organization ever makes, because everything added later costs more and works less well.
:::

## What you need to know

### Why design comes first

Physical controls that are built into a site, such as distance, terrain, walls and the layout of rooms, work every day without staff, power or software. Controls added later, such as guards and extra cameras, cost money every year and depend on people paying attention. A good design also makes later controls cheaper: a building with one public entrance needs one reception desk, not three. The principle behind this lesson is the same **defense in depth** used everywhere in security: several independent layers, so that the failure of one layer does not expose the asset.

### Site selection factors

A site survey looks at threats and dependencies, not only price.

- **Natural hazards**: flood zones, earthquake faults, wildfire risk, severe storms, landslides. Public hazard maps and insurance data help here.
- **Human and industrial hazards**: neighbors that store chemicals or fuel, airports and flight paths, rail lines carrying hazardous cargo, high-crime areas.
- **Access and response**: distance to fire, police and medical services; more than one access road, so a single blocked road does not cut the site off.
- **Utilities**: power from more than one substation, water supply, and diverse telecom paths that do not share one trench or bridge.
- **Visibility**: a sensitive facility usually benefits from a low profile. No large signs announcing "Data Center".
- **Distance from other sites**: a recovery site must be far enough away not to share the same regional disaster, yet close enough for staff and data replication needs.

### Crime Prevention Through Environmental Design

**CPTED** uses the physical environment to discourage crime, rather than relying only on guards or technology. It has four core ideas:

- **Natural surveillance**: open sightlines, good lighting and windows overlooking paths, so people who approach feel seen.
- **Natural access control**: walkways, landscaping, fences and building shape guide people to a few controlled entrances and away from sensitive areas.
- **Territorial reinforcement**: clear boundaries, signs, paving changes and gates show where public space ends and private space begins.
- **Maintenance**: well-kept spaces signal that someone cares and is watching. Broken lights and overgrown hedges signal the opposite.

CPTED is cheap when done at design time and expensive to retrofit. It also complements technical controls: a camera works better when the area it watches is lit and the path past it is the only path.

### Zones and layers

A facility is easier to protect when it is divided into **zones** of increasing sensitivity, each with its own control.

| Layer | Examples of controls | Purpose |
|---|---|---|
| Perimeter | Fences, gates, bollards, berms, lighting, cameras | Deter and delay; define the boundary |
| Grounds | Controlled parking, distance between car park and building, landscaping that leaves no hiding places | Keep vehicles and loiterers away from walls |
| Building exterior | Few entrances, reinforced doors, no ground-floor windows near sensitive rooms, roof access control | Make entry slow and visible |
| Reception and lobby | Visitor registration, turnstiles, guard desk | Identify everyone who enters |
| Interior work areas | Badge zones, clean desk, locked offices | Limit movement to need |
| Core | Server room, vaults, network rooms with no external walls | Protect the most valuable assets deepest inside |

The most sensitive rooms belong in the center of the building: no exterior walls, no windows, no shared false ceilings or raised floors with public areas, and their own environmental systems. An intruder must then pass through several layers, each of which can detect and delay.

### Deter, detect, delay, respond

Physical security is often described as a sequence. **Deter** attackers with visible controls. **Detect** them with sensors, cameras and alert staff. **Delay** them with barriers long enough for the **response** to arrive. A design check is simple to state: is the delay at each layer longer than the time the response needs? If the guard force needs ten minutes to arrive, a door that delays a determined intruder for two minutes is not enough on its own.

### Life safety comes first

Human life always takes priority over assets. Fire and building codes require emergency exits, lit evacuation routes and doors that let people out in an emergency. That creates a classic tension: a door that must keep intruders out must also let staff escape. The answer is design, such as doors that are locked from the outside but always open from the inside with an alarm on use, and **fail-safe** electric locks on egress doors that release when power fails. **Fail-secure** locks, which stay locked without power, belong on doors where nobody needs to escape through them, such as a cage inside a data hall.

## How it works in practice

### Scoring the three plots

The architect builds a simple scoring table and attaches it to the recommendation.

```text
Factor (weight)                Plot A (cheap)   Plot B (estate)  Plot C (high ground)
Flood and natural hazard (3)   1                3                5
Industrial neighbors (2)       1                3                4
Access roads and response (2)  3                2                4
Power and fiber diversity (3)  2                2                5
Perimeter and setback (2)      1                3                4
Weighted total (max 60)        19               31               54
```

Plot C wins on risk even though it costs more. The note to the CFO explains that Plot A's car park against the wall would require blast-resistant walls or permanent guards, and its flood risk would require raising the whole data hall: both cost more over ten years than the price difference.

### Design requirements for the chosen plot

The recommendation lists design rules the architects must follow:

1. Vehicle setback: no parking within a set distance of the building, enforced with bollards and landscaping.
2. One staffed public entrance; staff entrance with badge readers and turnstiles; deliveries through a separate dock with its own holding area.
3. Data hall in the building core, no exterior walls, own HVAC and fire zone.
4. Lighting and camera coverage on every approach, with no blind corners near doors.
5. Emergency exits that open outward from the inside, alarmed, and fail-safe on power loss.

### Mapping controls to layers

| Requirement | Layer | Function |
|---|---|---|
| Bollards and setback | Grounds | Delay vehicles |
| Lighting and open landscaping | Grounds | Deter and detect |
| Turnstiles and badges | Building entry | Detect and delay |
| Core data hall | Interior | Delay |
| Alarmed fail-safe exits | Building | Life safety, detect misuse |

:::predict Evidence: the least expensive plot is flood-prone, beside a chemical plant, and exposed to public parking; another has one access road. Which site should lead the recommendation?
Lead with the higher-ground site, subject to confirming hazard exposure, access, emergency response, and utility resilience. The cheaper flood-prone plot beside a chemical plant adds avoidable external dependencies. The one-road site needs a documented access and continuity assessment. Compare residual risks and lifecycle costs, then design layered barriers and response delays around the selected site.
:::

:::warning Common pitfalls
- **Choosing a site on price alone.** Hazards and missing utility diversity cost more over the life of the building than the land saving.
- **Adding security after construction.** Retrofitting walls, setbacks and room layout is slow and expensive; design it in.
- **Putting the server room against an outside wall or under a roof.** Water, vehicles and intruders all reach it more easily.
- **Making exits fail-secure.** Egress doors must let people out when power fails; life safety wins.
- **Advertising the facility.** Large signs and visible equipment tell attackers what is inside.
- **Ignoring the response time.** Barriers that delay less than the response needs only slow the intruder down a little.
:::

:::exam-lens Exam focus
- Explain how site selection reduces risk from natural, human and utility threats.
- Describe the CPTED principles and give examples of each.
- Apply layered zones with the most sensitive assets at the core.
- Relate deter, detect, delay and respond to design choices.
- Choose fail-safe or fail-secure locking and explain why life safety comes first.
:::

## Summary

- Site selection and layout are the cheapest and longest-lasting physical controls.
- Assess hazards, neighbors, access, utilities, visibility and distance from other sites.
- CPTED uses natural surveillance, natural access control, territorial reinforcement and maintenance.
- Layer the facility from perimeter to core, with the most sensitive rooms deepest inside.
- Delay at each layer must cover the time the response needs.
- Life safety always comes first: egress doors open in emergencies and fail safe.
