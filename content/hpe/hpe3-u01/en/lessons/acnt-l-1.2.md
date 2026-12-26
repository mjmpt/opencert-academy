---
id: acnt-l-1.2
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-1.2]
lang: en
title: "Media types: copper, fiber and wireless"
summary: "Copper twisted pair serves short desk runs and carries PoE. Fiber serves long, noisy and high capacity backbone runs. Radio serves mobile clients and places where cabling is impractical. Distance, interference, power and cost decide the medium. A defensible choice names the factor that ruled the alternatives out."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.3/6047/
    title: "IEEE 802.3, Ethernet (IEEE)"
    checked: 2026-12-09
    expect: ["Ethernet"]
  - url: https://standards.ieee.org/ieee/802.11/7028/
    title: "IEEE 802.11, Wireless LAN (IEEE)"
    checked: 2026-12-09
    expect: ["Wireless LAN"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A clinic adds a wing and the cabling contractor offers three choices for the backbone between the old building and the new wing: copper Ethernet, fiber optic cable, or a wireless bridge between rooftops. The clinic manager asks why fiber costs more per metre yet the contractor recommends it for the longest run, and why the wireless option worries the technician during thunderstorm season. The technician must justify each media choice with distance, speed, interference and cost, and pick one for the inter building link.
:::

## What you need to know

### Twisted pair copper

Twisted pair copper is the workhorse of the office LAN. Two wires twisted together carry one signal, and four pairs in a Category 5e or Category 6 cable serve one Ethernet link. Twisting matters because the pair picks up less interference from neighbours and from itself, a property called balance. Modern Ethernet over copper reaches 1 Gbps over 100 metres easily and 10 Gbps over shorter runs on better cable categories. Copper is cheap, easy to terminate with small tools, and it can carry Power over Ethernet to access points, phones and cameras on the same cable that carries data. Its limits are distance and electrical noise. Beyond about 100 metres the signal weakens and errors rise, so buildings use switches to regenerate it. Copper also conducts electricity, so runs between buildings with different ground potentials are a poor idea. When a question mentions a desk drop, a patch panel, PoE powered access point or a 100 metre channel limit, the intended medium is twisted pair copper.

### Fiber optic cable

Fiber carries light through glass or plastic strands instead of electricity through copper. That one change removes whole classes of problems. Fiber ignores electrical interference from motors, lifts and fluorescent lights. It reaches kilometres rather than metres, which suits backbones between buildings and floors. It offers very high bandwidth with room to grow, and multimode fiber serves campus backbones while single mode fiber serves longer provider runs. Fiber does not conduct electricity, so it avoids ground loop problems between buildings. The trade offs are cost and handling. Fiber cable and transceivers cost more than copper, connectors demand clean end faces, and field termination needs care and test equipment. Bending fiber too sharply can break the glass. In exam terms, fiber answers any stem that stresses distance, interference immunity, security against tapping, or a backbone that must outgrow today. Copper answers stems that stress PoE, low cost desk connections or easy moves and changes.

### Wireless radio media

Wireless media carry signals as radio waves, most commonly in the 2.4 GHz, 5 GHz and 6 GHz bands for WiFi. Radio needs no cable, so it serves mobile clients, historic buildings where drilling is banned, and temporary links. The price is a shared, variable medium. Signal strength falls with distance and obstacles such as walls, metal, water and people. Other networks and devices share the same bands, so interference and contention reduce throughput in ways a cable never shows. Weather can affect long outdoor radio links, and security depends on encryption because anyone in range can listen. Wireless is therefore excellent for access at the edge, where users move, and risky as the only backbone between buildings. A wireless bridge can be the right answer for a short rooftop hop or a listed building, provided the designer budgets for rain fade and interference. Exam stems that mention mobility, no cable path, or signal blocked by walls point to radio, and they expect you to name interference as its weakness.

### Choosing a medium with reasons

Media choice is a four factor decision: distance, speed, environment and cost, with power as a fifth factor for endpoints. Short desk runs with PoE endpoints favour copper. Long inter building runs, noisy electrical environments and high capacity backbones favour fiber. Mobile clients and hard to cable spots favour radio. Cost cuts both ways: copper media is cheap but distance limited, fiber media costs more yet avoids repeated rebuilds, and wireless avoids trenching while adding spectrum risk. Standards set the hard limits. Copper Ethernet channels are engineered around 100 metres end to end. Fiber spans depend on fiber type and transceiver, from hundreds of metres to tens of kilometres. Radio range depends on band, antennas and transmit power, with no fixed number worth memorising. A strong exam answer states the factor that decides the case, not just the medium name. If the stem gives one extreme value, such as 400 metres between buildings, that extreme is the hint the question writer planted.

## How it works in practice

The contractor quote lists the runs that must be decided. Work through the factors for each run before looking at price.

```text
Run list for the clinic wing
  Desk drops in new wing (each under 60 m): copper, PoE for APs and phones
  Old building to new wing backbone (320 m, separate electrical rooms):
    fiber multimode pair, two strands active, spare strands dark
  Rooftop link option: wireless bridge 180 m, clear line of sight
    risk noted: thunderstorms, interference budget unknown
Decision rule written on the quote:
  under 100 m plus PoE      -> copper
  over 100 m or noisy plant -> fiber
  no cable path allowed     -> radio, with risks recorded
```

The backbone becomes fiber because 320 metres exceeds the copper channel limit and the runs cross electrical rooms. Desk drops stay copper because they are short and need PoE. The wireless bridge stays as a documented fallback only, because its risks are weather and interference rather than distance. Recording the deciding factor for each run, not just the medium, is what makes the quote defensible when the manager asks why the most expensive option won one line and lost the others.

### Comparison

| Factor | Copper twisted pair | Fiber optic | Radio (WiFi) |
| --- | --- | --- | --- |
| Typical reach | About 100 m channel | Hundreds of m to many km | Varies with band and obstacles |
| Carries PoE? | Yes, on the same cable | No, separate power needed | No, AP needs wired power |
| Interference behaviour | Sensitive to strong electrical noise | Immune to electrical noise | Shares spectrum with others |
| Relative media cost | Low | Higher | Low to medium, no trenching |
| Best fit | Desk drops and access ports | Backbones between buildings | Mobile access and odd links |

Read the factor column named in the stem first. Distance stems, interference stems and PoE stems each select a different row winner.

:::warning Common pitfalls
- Specifying copper for a run longer than the 100 metre channel limit.
- Expecting fiber to power an access point, when PoE only works over copper.
- Treating wireless range as fixed, ignoring walls, band and interference.
- Choosing fiber for a single desk drop where copper with PoE is cheaper and simpler.
- Forgetting that bending or dirty fiber connectors cause faults that look like switch problems.
:::

:::exam-lens Exam focus
- Match distance, interference and PoE requirements to copper, fiber or radio.
- State the deciding factor behind a media choice, not only its name.
- Recall the 100 metre copper channel limit and why fiber suits backbones.
- Describe radio weakness as shared spectrum and obstacle loss.
:::

```oca-lab
{
  "type": "branch",
  "id": "hpe3u01-12-clinic-backbone-branch",
  "title": "Choose the clinic wing backbone",
  "prompt": "Use the measured route and service constraints to select a medium and validate the handoff.",
  "start": "route",
  "nodes": {
    "route": {
      "prompt": "The clinic wing is 128 m from the network room. The path runs beside imaging equipment, and the design requires a stable 1 Gb/s link. What should the technician recommend?",
      "choices": [
        {
          "label": "Use a fiber backbone with compatible optics, then verify the actual installed path and link budget against the selected equipment specifications.",
          "verdict": "best",
          "next": "handoff",
          "outcome": "Distance and interference constraints are addressed",
          "explain": "The measured path exceeds the standard copper channel distance and the nearby equipment makes copper noise susceptibility a concern. Fiber is a defensible backbone choice, subject to confirming optics and the installed path."
        },
        {
          "label": "Use one continuous copper Ethernet run and rely on the nominal port speed to meet the distance requirement.",
          "verdict": "avoid",
          "outcome": "The physical channel limit is ignored",
          "explain": "A 128 m channel exceeds the usual 100 m Ethernet twisted-pair channel limit. Port speed does not extend the documented channel distance."
        }
      ]
    },
    "handoff": {
      "prompt": "The fiber option is approved, but the existing switch inventory lists two different connector types and only one optic model. What is the next action?",
      "choices": [
        {
          "label": "Install the available optic and use a passive coupler to make the connector fit, then troubleshoot if the link stays down.",
          "verdict": "avoid",
          "outcome": "The interface compatibility is assumed",
          "explain": "Connector fit does not establish optical compatibility. Wavelength, fiber type, connector, and supported optic must match at both ends before installation."
        },
        {
          "label": "Confirm both endpoint optic support, fiber type, connector, and required distance, then procure a matching pair and record the interface plan.",
          "verdict": "best",
          "outcome": "The complete optical path is checked before work",
          "explain": "The handoff must be compatible at both endpoints. Checking supported optics and the fiber plant prevents a no-link event and gives the change record a verifiable design."
        }
      ]
    }
  }
}
```

:::predict The new wing is beyond the documented copper Ethernet channel distance and has electrical equipment near the route. Which medium best fits the backbone, and which remaining check could still block deployment?
Fiber is the best fit because the run exceeds the copper channel limit and electrical noise is present. Verify compatible transceivers and connector type at both ends before ordering or installing the link.
:::

## Summary

- Copper twisted pair serves short desk runs and carries PoE.
- Fiber serves long, noisy and high capacity backbone runs.
- Radio serves mobile clients and places where cabling is impractical.
- Distance, interference, power and cost decide the medium.
- A defensible choice names the factor that ruled the alternatives out.
