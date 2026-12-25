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

Notice how each of the five elements prevents a specific operational failure during payroll week:
- Naming the **target consumer group** stops unentitled requests from consuming peak-week support capacity without hiding legitimate regional offices.
- Defining the **intended outcome** forces Identity, Facilities, and the print vendor to optimize for timely payroll printing rather than closing isolated queue items.
- Bundling **included capabilities** into one offering ensures staff submit a single request instead of guessing whether a badge-reader fault belongs to IT Identity or Facilities.
- Publishing **explicit exclusions** (such as personal home printers or non-standard USB peripherals) gives the Service Desk clear authority to decline out-of-scope tickets politely in minutes.
- Specifying **conditions of use** (valid directory credentials, approved regional office hardware, escalation timers during payroll week) clarifies what the consumer must supply so the provider can deliver smoothly.

## Tracing service interactions and accountable handoffs

Value is not created by a static catalogue entry; it is realized through **service interactions** (requests, incident reports, changes, guidance, and daily usage) connecting the consumer, the provider, and supporting suppliers. Tickets bounce when each team optimizes its own box while nobody owns the handoff path.

In the regional office escalation, three interaction defects caused the 48-hour payroll delay even though every individual team met its internal ticket target:
1. **Unstructured intake**: Regional staff called Facilities directly for hardware while emailing IT Identity for login errors, splitting one incident into two disconnected tickets.
2. **Evidence loss at handoff**: When Facilities forwarded a ticket to the print vendor, printer asset IDs and badge-reader error codes were omitted, causing the vendor to reject the dispatch.
3. **Absent end-to-end timer**: The print vendor tracked its 4-hour hardware repair SLA from valid dispatch acceptance, while nobody tracked total elapsed consumer wait time from the moment payroll printing stalled.

Fixing service interactions requires assigning **one accountable handoff owner** (here, the Service Desk) to hold the consumer relationship from intake through verification, defining standard minimum evidence required before forwarding any ticket, and measuring total restoration time against the consumer's payroll deadline.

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

### Verifying the repaired offering during the next payroll week

Before declaring the regional printing escalation resolved, the Workplace IT service owner checks four concrete operational signals across the next monthly payroll window:
1. **Single-entry adherence**: Confirm that 100% of regional print-and-sign-in incidents enter through the single published workplace offering rather than bypassing to private team inboxes.
2. **Zero bounced tickets**: Audit handoffs between Service Desk, Identity Team, and the external print vendor to verify that user ID, printer asset ID, and error codes travel complete on the first transfer.
3. **End-to-end restoration time**: Compare the print vendor's 4-hour hardware repair clock against the consumer's total elapsed time from initial ticket submission to successful payroll packet printing.
4. **Exclusion clarity**: Check that any out-of-scope requests (such as home-office printers) were closed cleanly with reference to the published exclusion rather than debated ad hoc.

If vendor dispatch times meet contract terms while total consumer wait time still breaches payroll deadlines, the service owner adjusts internal Identity handoff timers rather than blaming the supplier.

### Differentiating similar exam options on itil-1.3

Exam questions on service offerings and interactions often test whether you confuse **internal organizational structure** with **consumer-facing roles**. Apply three rules when comparing answer choices:
- Prefer **bundled, outcome-complete service offerings** with explicit exclusions over catalogues organized strictly around internal IT team names.
- Place **end-to-end consumer outcome accountability** on the internal service provider, even when an external supplier performs part of the technical work under contract.
- Identify **provider**, **consumer**, and **supplier** dynamically for the specific interaction described in the question stem rather than treating a department's org-chart title as fixed.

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
