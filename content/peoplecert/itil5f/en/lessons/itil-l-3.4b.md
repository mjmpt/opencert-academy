---
id: itil-l-3.4b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.4]
lang: en
title: "Operate, deliver, and support activities"
summary: "Explain operating, delivering, and supporting services after transition."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["management practices", "official practice guides support consistent"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A water utility operates leakage alerts, customer messaging, and field crew coordination through one platform. During a storm week, alert volume triples, message templates confuse residents, and crews receive duplicate jobs from two queues. The platform itself stayed available, yet customers judged the service by missed visits and vague messages. The duty manager must separate operating the platform from delivering the outcome and supporting the people who depend on both.

## What you need to know

### Operation keeps capabilities running

Operation covers the daily running of capabilities: monitoring, capacity, reliability, security, and routine administration. Availability metrics live here, along with patching, backup verification, and supplier performance checks. Operation is necessary and often invisible when it works. Its measures describe platform health, which is important evidence but never the whole service story.

When a scenario praises uptime during a poor outcome week, classify uptime as operation evidence and keep looking for delivery and support evidence beside it.

### Delivery creates the consumer outcome

Delivery is the ongoing provision of the service outcome to consumers: alerts sent correctly, jobs coordinated once, messages understood, and commitments met at the promisedfied times. Delivery measures outcome timeliness, accuracy, and experience under normal and peak conditions. Duplicate jobs and vague templates are delivery failures even when servers hum contentedly in the background.

Judge delivery by consumer outcome records, not by internal activity counts. Crews receiving one correct job on time proves more than a dashboard full of green platform checks.

### Boundaries between operate, deliver, and support

Operate keeps the capability running: capacity, availability, and platform health. Deliver puts value into consumers hands: provisioning, fulfilment, and outcome handover. Support helps people succeed and recovers them when things fail. Confusing these duties produces familiar errors, such as support teams tuned for tickets while delivery defects keep creating them. Clear boundaries let each activity measure what it owns: health, outcome receipt, and recovery quality respectively.

Classify the work by its object: the running capability, the consumer outcome, or the person needing help. The three measures differ.

### Support insight must reach design

Support teams hear the first honest version of every service. When tickets, complaints, and workarounds stay inside support metrics, design and build repeat the same defects in the next release. Structured hand-back routes recurring themes into problem management and product backlog items with evidence attached. The support desk then becomes a sensor for the lifecycle rather than a sink for its defects, and consumers feel fixes instead of explanations.

Track how many support themes become backlog items. A support organisation whose insights never reach design is a dead end for learning.

### Support restores and guides people

Support helps consumers recover value when something fails or confuses them. It includes incident handling, request fulfilment, guidance, workarounds, and honest communication until resolution. Support quality shapes trust as strongly as the original failure. A clear message during a storm can preserve confidence while repair crews work, which is why communication templates belong in support readiness.

In scenarios, separate fixing the technical cause from supporting the affected people. The right answer often does both, in that order of visibility to the consumer.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the storm week service review and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Run the storm week review across operation, delivery, and support, then fix the duplicate job cause.

1. Confirm operation facts: availability, capacity headroom, and supplier performance during the storm peak.
2. Measure delivery facts: alert accuracy, duplicate job rate, message clarity complaints, and visit completion.
3. Review support facts: contact wait, template clarity, resolution updates, and repeat contacts.
4. Trace duplicate jobs to the two queues and assign one queue owner with a merge rule.
5. Rewrite resident templates for storm conditions with plain next step and timing information.
6. Set peak mode triggers so staffing, templates, and queue rules change together before the next storm.

```text
operation: platform available, capacity held
 delivery: duplicate jobs, vague templates, missed visits
support: waits, updates, repeat contacts
fix: single job queue, storm templates, peak triggers
proof: visits completed once, messages understood
```

The review honours operation without letting it claim the whole verdict. Delivery evidence names the consumer harm, and support evidence names the trust harm. Fixing queues and templates together shows why the three activities need one duty manager during peak events instead of three separate reports.

| Activity | Core question | Storm week evidence |
|---|---|---|
| Operate | Are capabilities running? | Platform stayed available |
| Deliver | Is the outcome reaching people? | Duplicate jobs and missed visits |
| Support | Are people guided to recovery? | Vague templates and repeat calls |

## Common pitfalls

- **Reporting uptime as service success.** Customers judge visits and messages, not server health alone.
- **Counting internal activity as delivery.** Jobs created twice look busy while outcomes fail.
- **Fixing technology without templates.** Residents need guidance while crews travel to repairs.
- **Running peak mode by habit.** Storm triggers must change staffing, queues, and messages together.
- **Overlooking duplicate queues.** Two correct looking queues can still break one outcome.

## Exam focus

- Separate operate, deliver, and support measures in incident reviews.
- Judge delivery by consumer outcome timeliness, accuracy, and experience.
- Treat communication quality as support work with readiness needs.
- Use peak triggers that adjust operation, delivery, and support together.

## Summary

- the storm week service review Start from the stated outcome, name the owner, and check the record that proves the result.
- **Operation keeps capabilities running**: Operation covers the daily running of capabilities: monitoring, capacity, reliability, security, and routine administration.
- **Delivery creates the consumer outcome**: Delivery is the ongoing provision of the service outcome to consumers: alerts sent correctly, jobs coordinated once, messages understood, and commitments met at the promisedfied times.
- **Boundaries between operate, deliver, and support**: Operate keeps the capability running: capacity, availability, and platform health.
- **Support insight must reach design**: Support teams hear the first honest version of every service.
- **Support restores and guides people**: Support helps consumers recover value when something fails or confuses them.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
