---
id: acnt-l-6.4
exam: hpe3-u01
exam_version: "Exam Preparation Guide Revision 6 (date shown as 'January 0001' in the PDF footer, to confirm)"
objective_ids: [u01-6.4]
lang: en
title: "Roaming, frames and the 802.11 header"
summary: "Clients reassociate from AP to AP as conditions change. Management frames run discovery and membership. Control frames reserve airtime and acknowledge delivery. 802.11 headers carry up to four addresses by direction. Fast handoff timing decides voice roaming quality."
origin: ai-draft
sources:
  - url: https://standards.ieee.org/ieee/802.11/7028/
    title: "IEEE 802.11, Wireless LAN (IEEE)"
    checked: 2026-12-09
    expect: ["Wireless LAN"]
  - url: https://www.wi-fi.org/discover-wi-fi/wi-fi-certified-7
    title: "Wi-Fi CERTIFIED 7 (Wi-Fi Alliance)"
    checked: 2026-12-09
    expect: ["Wi-Fi 7"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A nurse carries a VoIP handset through three hospital wards and calls drop at each doorway, although coverage surveys show signal everywhere. The handset reassociates late and the call cannot survive the gap. Fixing the experience needs roaming literacy: how clients scan, which frames negotiate the move, and how fast the target AP can take over from the old one.
:::

:::predict Roaming prompt: A handheld remains associated to the distant AP at −79 dBm while a nearer AP is available at −58 dBm. What evidence should be checked first?
Check client roaming behavior and the transition evidence, then verify overlap and AP reachability. The client commonly makes the roam decision.
:::


## What you need to know

### How roaming works

A client is normally associated to one AP at a time and moves by reassociation to a better AP as signal conditions change. The client scans channels for candidates, often using neighbour information supplied by the infrastructure, authenticates or reuses security context where fast transition methods apply, and sends a reassociation request to the new AP. The new AP notifies the distribution system, the wired switch relearns the client MAC on the new port, and traffic follows the client. Roaming quality depends on decision speed, authentication speed and controller or cloud coordination, with voice applications demanding handoffs in tens of milliseconds. Overlapping cells with matched channels and power cause midrange handoff zones where either AP serves well. Sticky clients that cling to a distant AP despite a near one ruin the experience because the infrastructure cannot force a well behaved client station to move. Exam stems describe drops at boundaries between good coverage areas, pointing to roaming timing rather than coverage absence.

### Management, control and data frames

802.11 divides frames into three families. Management frames run the cell: beacons advertise SSID, channel and capabilities, probing discovers networks, authentication and association negotiate membership, and disassociation ends it. Control frames run the medium politely: request to send and clear to send reserve the channel near hidden stations, acknowledgements confirm unicast data delivery at layer 2, and block acknowledgement agreements make modern exchanges efficient. Data frames carry user payloads between client, AP and the distribution system. Beacon intervals and probe behaviour explain why a client suddenly sees a new network. RTS and CTS exchanges explain virtual carrier sense. Acknowledgement absence explains fast retries after collisions. Exam stems name the frame family by job. Discovery and joining language points to management. Reservation and acknowledgement language points to control. User traffic language points to data. Knowing the families turns capture questions into vocabulary questions.

### The 802.11 header and addressing

The 802.11 MAC header carries frame control fields stating type and subtype, duration for virtual carrier sense, up to four address fields, a sequence control field, and payload. Addressing is richer than Ethernet because three parties participate: client station, AP and distribution system endpoint. Address 1 is usually the receiver, address 2 the transmitter, address 3 the final destination or source beyond the AP, and address 4 appears in wireless distribution system links between APs. From DS flags in frame control state whether addresses refer to the AP system or beyond. The AP translates between the wireless header world and Ethernet framing on its uplink, so wired switches see ordinary Ethernet destinated to the client MAC. Sequence numbers support duplicate filtering and fragment reassembly. Exam items ask which address holds a value in station to AP traffic or what the duration field reserves. Direction of travel decides the mapping, so draw the three party diagram before answering.

### Roaming failure patterns

Four patterns recur. One: coverage holes between cells produce drops with weak signal readings at the boundary. Two: sticky clients produce drops with strong old AP signal yet poor throughput, because distance and rate adaptation starve the link. Three: slow reauthentication produces silent gaps, where signal is fine and association returns late, a security method timing issue. Four: wired side learning lag, where the new AP association succeeds but switch MAC entries point at the old port until relearned, causing brief loss. Band steering and neighbour reports from 802.11k, voice enterprise extensions from 802.11r fast transition, and radio management from 802.11v all exist to shrink these gaps. Exam stems may name amendment letters in roaming context, expecting k for neighbour discovery assistance, r for fast transition, and v for management guidance. Even without letters, the exam expects the mechanism chain: scan, authenticate, reassociate, relearn, resume. Diagnose drops by locating the slow or missing link in that chain.

## How it works in practice

The ward handoff is timed against the frame exchange. The annotations mark where voice gaps form during a slow move.

```text
Roaming timeline (handset moving ward A to ward B)
 1. Signal from AP-A weakens at doorway, AP-B in range
 2. Handset scans, selects AP-B (neighbour data helps)
 3. Authentication to AP-B (fast transition if supported)
 4. Reassociation request to AP-B, old link released
 5. AP-B notifies distribution system
 6. Wired switch relearns handset MAC on AP-B port
 7. Voice stream resumes
Gap risks: slow scan, slow auth, sticky client,
 MAC relearn lag on the wired side
Fix levers: overlap cells, neighbour reports,
 fast transition, matched power and channels
```

The hospital fix combined overlapping cell design at doorways with fast transition support, shrinking the silent gap until voice tolerated it. Signal surveys alone would never have found the problem, because coverage at each desk was already good. Roaming literacy, meaning frame families plus handoff sequence, turns doorway drops into a named and fixable mechanism. Amendment letters reward one more sentence of precision. 802.11k neighbour reports tell clients where to look next, 802.11r fast transition shrinks reauthentication time, and 802.11v management frames steer capable clients toward better APs. Naming the letter that matches the mechanism earns the mark when stems offer all three.

### Comparison

| Frame family | Jobs | Examples seen in captures |
| --- | --- | --- |
| Management | Discover, join, leave, advertise | Beacons, probes, authentication, association |
| Control | Reserve medium, acknowledge delivery | RTS, CTS, ACK, block ACK |
| Data | Carry user payloads | Voice, web, file frames client to AP |
| Header fields | Type, duration, addresses, sequence | Frame control, Addr1 to Addr4, Seq Ctrl |

Family by job, address by direction. Draw client, AP and distribution system before mapping header fields.

:::warning Common pitfalls
- Blaming coverage for drops that happen between two good coverage areas.
- Forgetting the wired switch must relearn the client MAC after a move.
- Expecting the infrastructure to force a sticky client to roam promptly.
- Confusing RTS and CTS control frames with data exchange.
- Mapping 802.11 addresses without fixing travel direction first.
:::

:::exam-lens Exam focus
- Sequence scan, authentication, reassociation and relearn.
- Classify management, control and data frame jobs.
- Map header addresses by direction of travel.
- Diagnose sticky clients and slow handoff gaps.
:::

### Evidence review: sticky client roaming
A support ticket reports dropped calls while a scanner remains attached to AP-East. At the same timestamp, the client log shows −79 dBm from AP-East and −58 dBm from AP-West. Both APs are operational, and a stationary test beside AP-West associates normally. These facts weaken the outage and authentication explanations. They point toward client roaming behavior, insufficient overlap at the travel path, or a transition issue. Check the client capability and roam log, then walk the route while recording signal and association changes. If another client roams correctly over the same route, focus on the scanner configuration and supported roaming behavior. If several clients hesitate at the same doorway, revisit cell overlap and placement. Avoid changing frame handling or forcing a roam based only on one signal sample.

## Summary

- Clients reassociate from AP to AP as conditions change.
- Management frames run discovery and membership.
- Control frames reserve airtime and acknowledge delivery.
- 802.11 headers carry up to four addresses by direction.
- Fast handoff timing decides voice roaming quality.
