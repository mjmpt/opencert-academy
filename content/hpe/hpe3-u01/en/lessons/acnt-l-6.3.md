---
id: acnt-l-6.3
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-6.3]
lang: en
title: "Antennas and transmit power"
summary: "Omni antennas serve surrounding areas from ceilings. Directional antennas concentrate energy toward a target. Gain reshapes energy; transmit power sets loudness. Oversized cells create one way links and interference. Design pattern, power and channel as one decision."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.11/7028/
    title: "IEEE 802.11, Wireless LAN (IEEE)"
    checked: 2026-12-09
    expect: ["Wireless LAN"]
  - url: https://www.wi-fi.org/discover-wi-fi/wi-fi-certified-6
    title: "Wi-Fi CERTIFIED 6 (Wi-Fi Alliance)"
    checked: 2026-12-09
    expect: ["Wi-Fi 6"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
An AP mounted high in a warehouse corner serves the nearby office beautifully while aisle ends fifty metres away see one bar. The installer proposes raising transmit power to maximum. The designer instead changes the antenna to a directional model aimed down the aisle and lowers power, achieving better coverage with less interference. Antenna choice and power together shape the cell, and either one alone misleads.
:::

:::predict Antenna decision prompt: A ceiling AP has a directional panel aimed at the corridor, but the adjacent meeting room has a coverage hole. What should the technician verify first?
Verify the panel orientation and its intended coverage footprint against the floor plan and client locations before increasing transmit power.
:::


## What you need to know

### Antenna patterns and gain

Antennas do not radiate equally in all directions. An omnidirectional antenna spreads signal around its sides in a doughnut pattern, strong horizontally and weak above and below, suiting ceiling mounted dots for surrounding rooms. A directional antenna concentrates energy into a sector or a beam, such as patch antennas on walls aiming across a hall, or Yagi style designs for longer point to point hops. Gain, measured in dBi, describes concentration relative to a reference isotropic radiator, not raw power creation. Higher gain narrows the pattern and extends reach in the favoured direction while starving other directions. Pattern shape depends on frequency band as well, so dual band designs show different footprints per band. Exam stems cue antenna type by placement and coverage goal. Ceiling centre of a room predicts omni. Wall aimed across a warehouse aisle or an outdoor building to building hop predicts directional. The trap answer treats gain as power amplification, when gain only redirects existing energy.

### Transmit power and cell sizing

Transmit power sets how loudly an AP speaks, commonly configured in milliwatts or dBm per radio. Raising power extends the nominal cell but also extends interference into neighbouring cells, breaking channel reuse. Lowering power shrinks cells, creating more capacity per area and safer reuse, at the cost of more APs and closer spacing. Clients do not transmit at AP power levels, so an oversized AP cell produces one way conversations: the client hears the AP far away, yet the AP cannot hear the client reply reliably. Balanced design matches AP power to client realities and uses the minimum power that meets coverage at cell edges. Regulatory limits cap power per band and channel in each country, with outdoor rules stricter for some bands. Exam stems give power values and ask about interference or cell overlap outcomes. High power plus same channel neighbours predicts CCI. Low power plus dense AP spacing predicts capacity. Power is a reuse control, not a coverage cure all.

### Placement, mounting and orientation

Mounting decides pattern usefulness. Ceiling omni APs belong above client areas, away from metal ducts and dense cable trays that shadow signal. Wall mounted directional units belong aimed at the seating or aisle they serve, with tilt considered so the main lobe lands on clients rather than the ceiling void. Floor counts: signal passes some materials better than others, and mounting on the wrong side of a reinforced core can waste an AP entirely. Outdoor links demand line of sight, correct polarity alignment between both ends, and weatherproof mounting with sight discipline around trees and structures that grow or sway. Antenna placement away from the AP body using external antennas also separates the radiation point from mounting constraints. Exam stems embed placement facts, such as AP behind a metal cabinet or omni antenna inside a duct, expecting the shadow or pattern mismatch diagnosis. Read placement as part of the radio design, not as facilities decoration.

### Power and antenna decisions together

Worked decisions combine pattern, power and channel in one pass. A lecture hall wants directional sector coverage from the front wall at moderate power, channels reused with distance at the rear. A warehouse aisle wants directional down the aisle so one radio serves length without shouting sideways into neighbouring aisles. An open office wants ceiling omnis at modest power on a clean channel plan. Changing one variable invalidates assumptions about the others, so redesigns restate all three. Client antenna reality also caps expectations: a phone with a small internal antenna cannot exploit an exotic AP pattern beyond its own hearing. Link budget thinking, power plus antenna gains minus losses at both ends, explains why directional pairs bridge buildings where omnis fail. Exam items may give power and gain figures for simple addition in dB. Keep the arithmetic simple: gains and losses in decibels add and subtract directly, and the side with the weaker sum limits the link.

## How it works in practice

The warehouse aisle design is rebuilt with pattern and power stated together. The before and after readings show why louder was the wrong fix.

```text
Before: ceiling corner omni at maximum power
 Office near AP: strong signal, works
 Aisle end 50 m away: weak signal, retries high
 Neighbouring aisles: interference from oversized cell

After: patch directional antenna aimed down the aisle,
 power reduced to an engineering setting for the footprint
 Aisle end: usable signal, low retries
 Side aisles: less interference, channels reusable
Budget check (dB additions):
 AP power setting + antenna gain - path loss
   compared against client hearing in both directions
Rule: shape first with the antenna, size second with power
```

Directional gain put energy where clients stand, so power could drop while aisle end coverage improved. Neighbouring aisles quietened because energy stopped spraying sideways. The original maximum power proposal would have enlarged the interference footprint without fixing the pattern gap. In exam stems, check pattern mismatch before recommending more power. Power settings also interact with data rates. A loud AP cell tempts distant clients to join at low rates, consuming disproportionate airtime for every frame they send. Shrinking the cell with lower power often raises aggregate throughput for everyone, even though the coverage contour on a map becomes smaller.

### Comparison

| Antenna | Pattern | Typical placement | Best exam cue |
| --- | --- | --- | --- |
| Omnidirectional | Around the sides, doughnut | Ceiling centre of a room | Surrounding floor area |
| Directional patch | One sector face | Wall aimed across a hall | Targeted seating or aisle |
| High gain directional | Narrow beam | Building to building hop | Long line of sight link |
| External on AP | Depends on element type | Shadowed mounting spots | Antenna separated from body |

Gain redirects energy; power creates it. Both are quoted in decibel terms and combine by addition.

:::warning Common pitfalls
- Treating antenna gain as amplification of transmit power.
- Raising AP power to fix a pattern gap in another direction.
- Mounting a ceiling omni beside metal that shadows half the room.
- Ignoring that clients transmit weaker than APs in oversized cells.
- Misaligning antennas on an outdoor directional bridge link.
:::

:::exam-lens Exam focus
- Match omni and directional patterns to placements.
- Explain gain as concentration, not created power.
- Use power to size cells for reuse and capacity.
- Combine power, gain and loss in simple link budgets.
:::

### Evidence review: directional coverage
The walk test records −54 dBm in the corridor and −76 dBm inside a room behind a concrete partition. A directional panel is installed above the corridor, and its marked front points toward the far end rather than the room. One explanation is attenuation through the partition. Another is that the antenna pattern excludes the room. Compare the room reading with the panel orientation and the documented pattern before changing power. A temporary survey from the intended mounting position can distinguish a pattern issue from material loss. If the required room is outside the designed footprint, repositioning or selecting an appropriate antenna is a design correction. If it is within the intended footprint but attenuated by the partition, evaluate placement and additional coverage using a survey. Do not infer success from the corridor reading alone.

```oca-lab
{
  "id": "hpe-u01-63-antenna-room-branch",
  "type": "branch",
  "title": "Resolve the meeting room coverage gap",
  "start": "orient",
  "nodes": {
    "orient": {
      "prompt": "A directional panel faces down a corridor. The room behind a concrete partition reads −76 dBm, while the corridor reads −54 dBm. What is the first useful check?",
      "choices": [
        {"label": "Compare the panel orientation and documented pattern with the room location, then verify with a walk test.", "next": "verify", "verdict": "best", "outcome": "The first check targets the measured coverage geometry.", "explain": "The readings differ by location and the panel faces along the corridor. Confirming pattern and orientation separates an antenna footprint issue from attenuation."},
        {"label": "Raise transmit power across all APs before checking the antenna footprint.", "verdict": "avoid", "outcome": "The change could enlarge cells without proving the cause.", "explain": "Higher power may increase interference and does not correct a panel pointed away from the required room."}
      ]
    },
    "verify": {
      "prompt": "The panel is correctly aimed, but the concrete partition still attenuates the signal. How should the design be closed?",
      "choices": [
        {"label": "Accept the corridor reading as proof that the room is covered.", "verdict": "avoid", "outcome": "The required client area remains unverified.", "explain": "A strong reading in the corridor says nothing conclusive about the room behind the partition."},
        {"label": "Evaluate a suitable placement or additional coverage, then survey the room at client height.", "verdict": "best", "outcome": "The decision is measured at the location that needs service.", "explain": "A post-placement survey tests the actual requirement and accounts for partition loss."}
      ]
    }
  }
}
```

## Summary

- Omni antennas serve surrounding areas from ceilings.
- Directional antennas concentrate energy toward a target.
- Gain reshapes energy; transmit power sets loudness.
- Oversized cells create one way links and interference.
- Design pattern, power and channel as one decision.
