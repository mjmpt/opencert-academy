---
id: itil-l-1.5
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.5]
lang: en
title: "Service relationships and stakeholder roles"
summary: "Explain service relationships and the roles that carry accountability inside them."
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

:::brief Post-Merger Clinic IT Audit
A hospital group merged three regional clinics into one shared IT service organization. Six months later, clinic superusers still bypass the service desk to phone their favourite local technician, finance asks who authorized a risky weekend database change that delayed Monday appointments, and an external vendor blames an unnamed "contract delay" with zero paper trail. Before another weekend change hits patient scheduling, the service director must map accountable **stakeholder roles** inside the service relationship.
:::

## How service relationships connect roles into one value flow

A **service relationship** is the ongoing cooperation between a **service provider** and a **service consumer** (often supported by internal teams, **suppliers**, and **partners**) to co-create value through service provision, service consumption, and relationship management.

Healthy relationships are managed actively like any organizational asset. When expectations, risk authority, and escalation paths stay unwritten, personal side-channels replace official workflows and nobody can explain who accepted a business risk after an incident.

## Core stakeholder roles and decision boundaries

One individual can wear more than one hat in a small clinic, yet writing down **which role** holds authority for each action prevents untraceable decisions:

| Stakeholder role | Primary duty in the relationship | Authority boundary | Common mix-up to avoid |
|---|---|---|---|
| **Service Consumer** | Uses the service, provides operational inputs, judges realized outcomes | Reports experience and outcome impact | Assuming every consumer also holds budget sign-off |
| **Service Provider** | Builds, operates, and supports the service capabilities | Delivers against agreed offerings and service levels | Assuming technicians can unilaterally accept clinical risk |
| **Supplier** | Furnishes contracted hardware, software, or specialist support | Performs defined contract deliverables and reports defects | Treating a contracted vendor as the owner of end-to-end consumer outcomes |
| **Sponsor** | Authorizes budget and champions strategic investment at executive level | Approves funding and strategic scope | Expecting the executive sponsor to manage daily operational risk |
| **Service Owner** | Carries end-to-end outcome and operational risk accountability for a named service | Accepts operational workarounds and authorizes service-level risk trade-offs | Letting risk acceptance vanish across informal side chats |
| **Business Relationship Role** | Translates between provider constraints and consumer priorities | Facilitates service reviews, demand alignment, and joint improvement plans | Turning reviews into one-way SLA defence sessions |

## Managing divergent interests actively

Different stakeholders naturally optimize different things: providers guard operational effort and stability, consumers push for faster outcomes and lower friction, and sponsors guard investment return. Those interests overlap, yet they rarely align automatically.

Active **relationship management** surfaces tensions early through:
- **Short, recurring service reviews** reading shared outcome evidence rather than once-a-year contract ceremonies.
- **Explicit risk-acceptance records** naming the Service Owner who approved a weekend workaround or change window.
- **Published relationship records** updated whenever clinic scope, supplier contracts, or key contacts change, ending the "private version of the truth" habit.

```text
Merged clinic scheduling service role map:
- Service:        Clinic Workplace & Patient Scheduling Support
- Consumer:       Regional clinic staff and clinic practice managers
- Provider:       Merged Hospital IT Service Organization
- Suppliers:      Network carrier and medical workstation vendor
- Sponsor:        Chief Operating Officer (authorizes annual funding)
- Service Owner:  Clinical Systems Service Owner (sole authority to accept operational change risk)
- Review cadence: Bi-weekly shared outcome review + logged weekend change sign-offs
```

:::predict Predict before checking: during a Friday afternoon outage, an external workstation vendor proposes a temporary workaround that bypasses normal audit logging until Monday morning. Can the vendor account manager authorize that workaround on behalf of the hospital?
**No.** The supplier can propose options and explain technical impact, but **only the accountable internal Service Owner** (with clinical/governance consultation where required) holds authority to accept operational and compliance risk on behalf of the consumer.
:::

:::warning Relationship governance failure patterns
- **Relying on "favourite technician" backchannels**: informal favours destroy visibility, starve trend data, and leave zero audit trail when something breaks.
- **Leaving risk acceptance anonymous**: weekend changes and temporary workarounds must name the accountable role that accepted consumer impact.
- **Confusing supplier deliverables with service ownership**: contracted elements support the service, while the internal provider owns the assembled outcome.
- **Holding annual-only reviews**: waiting twelve months to check expectations allows silent misalignment to harden into formal disputes.
:::

:::exam-lens ITIL Foundation (Version 5) objective itil-1.5 checkpoints
- Identify the exact **stakeholder roles** present in a scenario (consumer, provider, supplier, sponsor, service owner, business relationship role) before selecting an action.
- Assign **operational risk acceptance** for changes and workarounds to the named **Service Owner**, never to an informal contact or external supplier.
- Prefer active, regular **service reviews** backed by shared records over unwritten assumptions or yearly contract rituals.
:::
