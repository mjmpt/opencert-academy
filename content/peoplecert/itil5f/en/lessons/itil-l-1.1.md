---
id: itil-l-1.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.1]
lang: en
title: "Product and service management concepts"
summary: "Define product, service, and product and service management in plain operational terms."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A service desk manager opens a review after three teams describe the same platform in three different ways. The application team calls it a product because they build and release it. The support team calls it a service because users depend on it every day. Finance asks why licence cost is recorded under the product while staffing cost sits under the service. The manager needs one shared set of definitions that separates the thing built, the value experienced, and the management work that keeps both useful over time, without adding a new approval chain for every discussion.

## What you need to know

### Product, service, and outcome

A product is a tangible or digital offering that an organisation makes available, such as a software application, a device, or a managed platform. A service is a way of delivering value to a consumer through ongoing work, support, and access to capabilities the consumer does not need to own or run alone. Product and service management covers the full span from idea to retirement for both kinds of offering, so a release, a support rota, and a usage decision belong in one management conversation even when different teams do the work.

Name the offering first, then the outcome it enables. A payroll application is the product. Timely and correct payment each month is the outcome. The service includes hosting, support, access control, and recovery work that protect that outcome. Exam options often swap these layers on purpose, so anchor every later term to the layer it describes.

### Management across the full span

Management is not a single approval at launch. It includes deciding what to build or buy, designing and transitioning the offering, operating and supporting it, learning from use, and retiring or replacing it when value falls. Value creation sits inside that management work, because cost, risk, experience, and sustainability change at each stage. A cheap launch can create expensive support for years, and a strong support operation can protect value long after the build team has moved on.

Lifecycle thinking prevents the common split where builders judge success at go live and operators inherit every consequence. Ask who owns the outcome after release, which measures prove value month by month, and which decision would retire the offering. Those three questions expose missing ownership early.

### Goods, services, and resources in one picture

Many offerings mix goods and services. A laptop is a good, while provisioning, repair, and software distribution are services around it. Cloud capacity behaves similarly: the consumer rents access and skill rather than owning every server. Resources such as people, money, facilities, and information are consumed or applied during management, and each resource has a cost and a limit. Recording resources explicitly stops a plan that assumes unlimited expert time or free supplier capacity.

When a scenario mentions staff time, supplier charges, or data quality, treat that mention as a management fact, not background colour. The right answer usually protects the scarce resource, names its owner, and states the trade off that was accepted.

Verification needs a fresh observation, not a memory of the change just made. Reopen the ticket record for the product and service review and compare the before value, the action taken, and the after value in the same fields. Check persistence as well as the immediate result: a setting saved in the wrong place, a role granted to the wrong group, or a document linked from the wrong service record will pass a quick glance and fail at the next audit or the next incident. Look sideways at neighbours too. If a supplier record changed, confirm the service consumer record still points at the live contract. If a value stream map changed, confirm the owner and the current step counts still match the team board. If a practice guide was updated, confirm the local procedure points at the new version and not at a downloaded copy that nobody owns any more. Record the exact source you consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to log in again. That habit turns a plausible answer into evidence, and evidence is what exam options reward when two choices sound helpful but only one matches the stated goal, scope, and constraint.

## How it works in practice

Work the review as a short ticket exercise. The manager must produce one page that finance and support can both use, so every sentence needs a plain subject and a testable claim.

1. Open the service record and write the offering name, the consumer group, and the outcome in one line each.
2. List the product elements separately from the ongoing service elements that users experience.
3. Record the main resources consumed each month, with an owner for people, money, supplier, and information inputs.
4. State the current value signs: outcome achieved, cost incurred, risk carried, and experience reported.
5. Name the decision owner for continue, change, or retire, and write the next review date in the record.
6. Close by linking the page to the live ticket so the next reviewer reads evidence rather than opinion.

```text
offering: payroll platform
product: application, hosting tenant, reports
service: pay run support, access help, incident recovery
outcome: staff paid correctly on payday
owner: service owner
next review: end of quarter
```

The note separates layers that the review had blurred. Finance can see product cost and service cost in different rows. Support can see which outcome their rota protects. The owner line ends the habit of treating a popular product as if popularity alone proved value. A reviewer can now ask whether cost or risk has moved enough to change the decision.

| Layer | Example | Management question |
|---|---|---|
| Product | Payroll application and reports | What exactly was built or bought? |
| Service | Support, recovery, access help | What outcome is protected every week? |
| Outcome | Correct pay on payday | What value would users notice if it failed? |
| Resource | Specialist time, supplier fees | What scarce input limits delivery? |

## Common pitfalls

- **Calling the product the service.** The application can exist while the service fails, so judge each layer with its own evidence.
- **Judging value at launch only.** Cost, risk, and experience keep moving after release and can reverse the initial decision.
- **Ignoring resources.** A plan without named people, money, and supplier capacity is a wish, not a management record.
- **Treating popularity as value.** Heavy use can signal dependence, habit, or lack of an alternative rather than a good outcome.
- **Leaving ownership vague.** Shared interest is fine, but one named owner must carry the continue or retire decision.

## Exam focus

- Separate product, service, outcome, and resource in any definition question before choosing an option.
- Look for the full span from creation to retirement when an option describes management work.
- Reject answers that stop at launch, purchase, or popularity when the scenario asks about value over time.
- Choose the option that names an owner and a scarce resource when a plan sounds cost free.

## Summary

- the product and service review Start from the stated outcome, name the owner, and check the record that proves the result.
- **Product, service, and outcome**: A product is a tangible or digital offering that an organisation makes available, such as a software application, a device, or a managed platform.
- **Management across the full span**: Management is not a single approval at launch.
- **Goods, services, and resources in one picture**: Many offerings mix goods and services.
- Close the ticket only when a fresh check matches the goal and the evidence is written in the record.
