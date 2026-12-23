---
id: itil-l-1.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.3]
lang: en
title: "Service offerings and service interactions"
summary: "Explain service offerings and the interactions that connect provider, consumer, and partners."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["Who is ITIL (Version 5) aimed at overall", "continual improvement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Workplace Operations Escalation
Regional office managers escalate a recurring payroll-week headache: staff cannot sign into shared printers, tickets bounce back and forth between Facilities, IT Identity, and an external print vendor, and the vendor insists its contract covers hardware repair only. Every group claims it completed its own queue, yet regional staff still cannot print payroll packets on time. Your task is to define a clear **service offering** with explicit boundaries and fix the broken **service interactions** between teams.
:::

## Packaging a service offering around consumer outcomes

A **service offering** is a formal description of one or more services packaged to address the needs of a specific consumer group. A well-written offering removes scope arguments before an outage hits by explicitly stating five items:

1. **Target consumer group**: who is entitled to use the offering (regional office staff).
2. **Intended outcome**: what the consumer achieves (reliable sign-in and printing during peak payroll week).
3. **Included capabilities**: goods, access to resources, and service actions bundled together (identity troubleshooting, print queue access, managed printer repair).
4. **Explicit exclusions**: what is NOT included (for example, personal home printer support).
5. **Conditions of use**: prerequisites and agreed escalation paths.

Design packaging around **outcome completeness for the consumer**, not around how internal IT departments happen to be organized. When an offering lacks exclusions, every unanticipated request sparks finger-pointing; when an offering splits tightly coupled steps across uncoordinated silos, consumers are left assembling the service themselves.

## Tracing service interactions and accountable handoffs

Value is not created by a static catalogue entry; it is realized through **service interactions** (requests, incident reports, changes, guidance, and daily usage) connecting the consumer, the provider, and supporting suppliers. Tickets bounce when each team optimizes its own box while nobody owns the handoff path.

```oca-walkthrough
{
  "id": "itil-l-1-3-interactions",
  "mode": "flow",
  "platform": "ITIL (Version 5) Service Interactions",
  "title": "Eliminating bounced tickets with an accountable service interaction path",
  "caption": "Value flows when roles, handoff evidence, and single-point user accountability connect provider, internal teams, and contracted suppliers.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "user", "role": "Consumer", "label": "Regional Staff" },
    { "id": "desk", "role": "Handoff Owner", "label": "Service Desk" },
    { "id": "idteam", "role": "Internal Provider", "label": "Identity Team" },
    { "id": "vendor", "role": "Supplier", "label": "Print Vendor" }
  ],
  "edges": [
    { "from": "user", "to": "desk", "label": "single intake" },
    { "from": "desk", "to": "idteam", "label": "auth check" },
    { "from": "idteam", "to": "vendor", "label": "device dispatch" }
  ],
  "steps": [
    {
      "label": "1. Consumer enters one clear offering boundary",
      "note": "Regional staff report a payroll-week print sign-in failure through one published workplace offering rather than guessing between IT and Facilities.",
      "activeNodes": ["user", "desk"],
      "activeEdge": "user->desk",
      "states": { "user": "Payroll blocked", "desk": "Owns user path" },
      "badge": "Service Desk stays accountable for the consumer path end to end"
    },
    {
      "label": "2. Structured evidence travels across internal handoff",
      "note": "Service Desk captures user ID, printer ID, and sign-in error code once and routes to Identity Team with a defined escalation timer.",
      "activeNodes": ["desk", "idteam"],
      "activeEdge": "desk->idteam",
      "states": { "idteam": "Verifies badge/SSO" },
      "badge": "Clear handoff evidence prevents repeating questions to frustrated staff"
    },
    {
      "label": "3. Contracted supplier executes scoped hardware repair",
      "note": "Once Identity confirms credentials are valid, the device fault dispatches under the supplier contract while Service Desk tracks total restoration time for the office.",
      "activeNodes": ["idteam", "vendor"],
      "activeEdge": "idteam->vendor",
      "states": { "vendor": "Repairs hardware" },
      "badge": "Device contract supports the offering; provider owns the consumer outcome"
    }
  ]
}
```

## Provider and consumer are interaction roles, not org-chart boxes

The same internal team routinely acts as a **provider** in one interaction and a **consumer** in another:

| Interaction context | Role of Workplace IT | Role of Identity Team | Role of External Print Vendor |
|---|---|---|---|
| **Delivering regional office printing** | **Provider** (owns assembled outcome) | Supporting internal provider | **Supplier** (delivers contracted hardware repair) |
| **Consuming SSO directory tokens** | **Consumer** | **Provider** | Not involved |
| **Provisioning vendor technician badges** | **Provider** (grants temporary access) | Access authorizer | **Consumer** (consumes credential access) |

Fixing roles per interaction clears up accountability instantly: the vendor supplies device repairs under contract, while the internal service provider remains accountable for assembling the complete workplace outcome for staff.

```text
Published offering record (Regional Workplace Sign-In & Printing):
- Consumer:       Regional office employees
- Outcome:        Staff sign in and print payroll packets without delay
- Included:       Identity troubleshooting, print queue access, vendor hardware dispatch
- Excluded:       Personal home printers (out of scope)
- Handoff owner:  Service Desk owns end-to-end user communication and escalation timers
```

:::predict Predict before checking: an external printer supplier fulfills its hardware repair SLA in 4 hours, yet regional staff still waited 2 days because the ticket bounced between IT and Facilities with missing printer IDs. Who owns fixing the assembled user experience?
**The internal service provider (and its named service owner).** The supplier fulfilled its scoped hardware deliverable, but assembling capabilities, handoffs, and end-to-end consumer outcomes belongs to the service provider offering the workplace service.
:::

:::warning Common service offering and interaction mistakes
- **Publishing offerings without explicit exclusions**: vague boundaries turn every edge case into a departmental turf war.
- **Designing boxes without handoffs**: individually fast teams still fail consumers when tickets bounce and drop context between queues.
- **Confusing org-chart labels with interaction roles**: a team can provide one service upward while consuming network or identity services downward.
- **Letting a narrow supplier contract define the consumer outcome**: hardware clauses do not substitute for end-to-end workplace accountability.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-1.3 checkpoints
- Define a **service offering** with clear consumer target, outcome, included capabilities, and **explicit exclusions**.
- Recognize that **value is realized through service interactions**; bouncing tickets and lost handoff evidence are interaction failures requiring an accountable owner.
- Assign **provider**, **consumer**, and **supplier** as dynamic **roles per interaction**, not permanent department titles.
:::
