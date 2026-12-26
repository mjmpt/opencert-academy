---
id: jncis-l-3.2
exam: jncis-ent
exam_version: "Junos 23.1 (software version listed on the page); news list shows a JNCIS-ENT exam update on 2026-04-13"
objective_ids: [ent-3.2]
lang: en
title: "Layer 2 firewall filters: types, order, match criteria, and actions"
summary: "Explain Junos forwarding options family ethernet-switching filters, their input and output placement, match fields, and verdict actions."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos/multicast-l2/topics/topic-map/bridging-and-vlans.html
    title: "Bridging and VLANs (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Ethernet switching table"]
  - url: https://www.juniper.net/documentation/us/en/software/junos/multicast-l2/topics/topic-map/layer-2-understanding.html
    title: "Layer 2 Networking (Juniper Networks)"
    checked: 2026-12-10
    expect: ["Layer 2"]
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-12-10
    expect: ["Internet Protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
The security team wants switch ports to drop frames from a rogue device range before they flood the VLAN, without adding a firewall appliance. The engineer must explain where Layer 2 filters run in Junos, which fields a filter can match, and how input versus output placement changes what the filter sees. The lesson ends with a working filter and its attachment to a VLAN.
:::

## What you need to know

### Core ideas for this ticket

**Filter placement**: Layer 2 filters on Junos EX switches live under forwarding-options family ethernet-switching, and they attach at interface, VLAN, or routing instance level with input or output direction. Input filters judge frames arriving, output filters judge frames leaving, and the attachment point decides the scope of every match. Direction plus attachment point define scope.

**Processing order**: Port filters run before switching decisions on ingress, while interface and VLAN filters have their own order relative to learning and forwarding. Filters attached to a VLAN see all member ports, while interface filters see one port only. Knowing the order predicts whether a frame is learned before it is dropped. Narrow attachments run by their own rules; VLAN filters judge the domain.

**Match criteria**: Terms match on fields such as source and destination MAC, EtherType, VLAN ID, and ingress interface. Ethernet switching filters work at Layer 2, so IP aware matching belongs to family inet filters on Layer 3 interfaces instead. MAC and EtherType for Layer 2 filters; IP fields need inet filters.

### How the pieces fit together

**Actions and verdicts**: Actions include accept, discard, count, log, and next term continuation. Discard drops the frame silently unless logging or policing is added, accept ends filter evaluation for that term set, and default behaviour without a matching term forwards the frame. Counters prove hits in operation. Discard is silent by default; counters make it visible.

**VLAN attachment**: Attaching a filter to a VLAN under vlans applies it to every port in that domain in the chosen direction. That suits a domain wide rogue device ban, at the cost of judging all traffic in the VLAN at that point. VLAN filters are domain wide by construction.

**Limits of Layer 2 filtering**: Ethernet switching filters cannot see IP addresses, ports, or TCP flags, and they run only where the platform supports them at the chosen attachment. Requirements beyond MAC scope belong on IRB inet filters or a firewall, a distinction exam options probe. Match the family to the fields the policy needs.

### Reading output and choosing safely

Follow one rogue frame through the filter to see what each statement bought. The frame arrives on a staff port. The VLAN input filter judges it before the switching decision for that domain, matches the source MAC term, and discards it. Non matching frames fall to the default term and are accepted, which makes the policy explicit instead of relying on implicit forwarding. Per term counters then prove whether discards are happening and at what rate, which a silent discard alone never shows. Move the same requirement to routed traffic and the design changes family: IP addresses, protocols, and ports need an inet filter on the IRB interface, because an ethernet-switching filter only sees Layer 2 fields such as MAC addresses and EtherType. Direction is the other trap. Input judges arriving frames, output judges leaving frames, and a filter attached to the wrong direction or scope judges the wrong traffic. In the ticket, state family, attachment point, direction, terms, counters, and default action. Those six items fully describe a Layer 2 filter answer.

Attachment scope deserves one more pass with concrete cases, because filter tickets fail on scope more than on terms. A filter on one interface input judges only frames arriving on that port, so a rogue device moving to the next wall jack escapes it. A filter on the VLAN input judges every arriving frame in the domain, which matches a domain wide ban and costs a judgement on all ingress traffic. An output filter judges leaving frames, useful for egress control per domain but blind to learning side effects of malicious sources. Counters must be read at the same scope as the attachment, otherwise a quiet interface counter hides loud VLAN drops. State scope, direction, family, terms, default action, and counter location as one six part sentence in the ticket, and most filter scenarios resolve without further debate.

Apply the distinctions in this order. Direction plus attachment point define scope. Narrow attachments run by their own rules; VLAN filters judge the domain. MAC and EtherType for Layer 2 filters; IP fields need inet filters. Discard is silent by default; counters make it visible. When output disagrees with the configuration, trust the layer closest to the symptom and change only that hierarchy, then re-run the same read only command. A committed statement proves intent, protocol state proves operation, and forwarding behaviour proves the user visible result, and the three are not interchangeable.

## How it works in practice

Create an input filter that discards frames from one rogue source MAC, accepts everything else by default term, attach it to the staff VLAN, then inspect counters and logs.

```text
set forwarding-options family ethernet-switching filter block-rogue input term rogue-src from source-mac-address 00:11:22:33:44:55
set forwarding-options family ethernet-switching filter block-rogue input term rogue-src then discard
set forwarding-options family ethernet-switching filter block-rogue input term default then accept
set vlans staff filter input block-rogue
show firewall filter block-rogue
show firewall log
```

The filter defines one term matching the rogue source MAC address and discarding those frames before learning or forwarding in the staff VLAN. The default term accepts all other frames, making the policy explicit instead of relying on implicit forwarding. Attaching the filter to the staff VLAN judges every ingress port in that domain with one statement, which is the correct scope for a domain wide ban. show firewall filter reports per term packet and byte counters, proving whether the rogue source still transmits, and the log view shows logged events when logging actions are added. Moving the same protection to routed traffic means recreating the policy as a family inet filter on the IRB interface, because Layer 2 fields cannot express IP criteria. Exam questions hinge on that family and attachment logic.

### Comparison

| Attachment | Scope | Typical use |
|---|---|---|
| Interface input | One port arriving | Rogue device on one port |
| VLAN input | Whole VLAN arriving | Domain wide frame ban |
| VLAN output | Whole VLAN leaving | Egress control per domain |
| inet on IRB | Routed packets | IP policy after routing |

:::warning Common pitfalls
- **Writing IP matches in an ethernet-switching filter.** Layer 2 filters see MAC and EtherType fields only.
- **Attaching to the wrong direction.** Input judges arriving frames; output judges leaving frames.
- **Omitting a default term and guessing.** Implicit forwarding then surprises during audits.
- **Expecting discard to log.** Logging needs an explicit action or counter review.
- **Applying a VLAN filter to fix one port.** Interface attachment narrows the scope correctly.
:::

:::exam-lens Exam focus
- Decide which Junos hierarchy owns the symptom in this ticket: Direction plus attachment point define scope.
- Use the evidence field that proves the step you changed: MAC and EtherType for Layer 2 filters; IP fields need inet filters.
- Reject options that fix the wrong layer when the output points here: Discard is silent by default; counters make it visible.
- Sequence observation, one change, commit, and fresh verification: Match the family to the fields the policy needs.
:::

```oca-lab
{
  "id": "jncis-ent-32-filter-counter-branch",
  "type": "branch",
  "title": "Trace the Layer 2 filter path",
  "prompt": "Use the attachment and packet evidence to isolate the filter behavior.",
  "start": "counter",
  "nodes": {
    "counter": {
      "prompt": "An ingress filter counter rises, but a prohibited frame is seen at egress. The capture has a VLAN and timestamp. What should be compared first?",
      "choices": [
        {
          "label": "Match the capture’s VLAN, addresses, ingress interface, and timestamp to the exact attached filter instance, then inspect term order and actions.",
          "next": "path",
          "verdict": "best",
          "outcome": "Counter evidence is tied to the captured frame path",
          "explain": "A nonzero counter only proves that some traffic matched that filter instance. Correlation establishes whether the captured frame entered there and whether an earlier term determined its disposition."
        },
        {
          "label": "Treat the counter as proof that the captured frame was dropped and remove the egress interface from the VLAN.",
          "verdict": "avoid",
          "outcome": "A broad topology change is proposed without matching the frame",
          "explain": "The counter may reflect a different packet or attachment. Removing VLAN membership changes service scope without identifying where this frame was filtered."
        }
      ]
    },
    "path": {
      "prompt": "The capture’s frame entered through a different member interface from the one carrying the counted filter. What is the useful next check?",
      "choices": [
        {
          "label": "Add a duplicate deny term to the filter with the rising counter and assume it covers every member.",
          "verdict": "avoid",
          "outcome": "The observed attachment mismatch remains unresolved",
          "explain": "Duplicating a term at the wrong attachment leaves the actual ingress path unchanged and can create misleading counters."
        },
        {
          "label": "Inspect the filter attachment and counters on the actual ingress member and verify whether the VLAN-level policy applies on that platform and configuration.",
          "verdict": "best",
          "outcome": "The unfiltered ingress path is investigated directly",
          "explain": "The attachment point determines what traffic the filter sees. Evidence from another member cannot establish policy enforcement on this path."
        }
      ]
    }
  },
  "trademark": "Illustrative Junos administration exercise. Juniper Networks and Junos are trademarks of Juniper Networks, Inc. OpenCert Academy is not affiliated with or endorsed by Juniper Networks."
}
```

:::predict A Layer 2 filter counter increments on ingress for the intended VLAN, but the prohibited frame still appears at an egress capture on a different member interface. What should the engineer establish next?
First verify that the counter belongs to the exact filter instance attached to the ingress interface or VLAN carrying the captured frame, and inspect term order and terminal actions. A counter proves a match at that attachment, not that every frame in the capture matched or that a later path uses the same filter. Correlate source, destination, VLAN, and timestamp, then check whether the frame was already switched before the filter point or entered through another interface.
:::

## Summary

- Filter placement: Direction plus attachment point define scope.
- Processing order: Narrow attachments run by their own rules; VLAN filters judge the domain.
- Match criteria: MAC and EtherType for Layer 2 filters; IP fields need inet filters.
- Actions and verdicts: Discard is silent by default; counters make it visible.
- VLAN attachment: VLAN filters are domain wide by construction.
- Limits of Layer 2 filtering: Match the family to the fields the policy needs.
