---
id: crisc-l-1A5
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-1A5]
title: "Resilience planning: business impact, continuity, and recovery"
summary: "Connects business impact analysis, business continuity, disaster recovery, and exercise programs into one chain, and shows how evidence from tests changes recovery targets."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["business processes and resilience (e.g., drp, bcp)"]
  - url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
    title: "NIST SP 800-34 Rev. 1, Contingency Planning Guide"
    checked: 2027-01-01
    expect:
      - "purpose, process, and format of information system contingency planning development"
      - "business impact analysis"
      - "contingency plan"
  - url: https://csrc.nist.gov/pubs/sp/800/84/final
    title: "NIST SP 800-84, Guide to Test, Training, and Exercise Programs"
    checked: 2027-01-01
    expect:
      - "designing, developing, conducting, and evaluating test, training, and exercise (tt&e) events"
      - "exercise it plans"
  - url: https://csrc.nist.gov/pubs/ir/8286/d/upd1/final
    title: "NIST IR 8286D, Using Business Impact Analysis to Inform Risk Prioritization"
    checked: 2027-01-01
    expect:
      - "business impact analysis (bia) has historically been used to determine availability requirements for business continuity"
      - "process can be extended to provide a broad understanding of the potential impacts of any type of loss on the enterprise mission"
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "business impact analysis (bia) the process of evaluating the criticality and sensitivity of information assets by determining the impact of losing the support of any resource to an enterprise"
      - "business continuity plan (bcp) a plan used by an enterprise to respond to the disruption of critical business processes"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Harborline Port Authority's storm closure

A coastal storm closes Harborline Port Authority's main gate for 14 hours. The container booking system stays up because it runs in a hosted data center inland. The gate control system is on site and loses power, and the staff who normally operate the manual fallback are at a safety briefing. The port's business continuity plan names the gate process as critical but does not say who authorizes manual release of containers or where the paper forms are stored. The recovery plan for the gate system has a documented recovery time objective of four hours that the business never signed off. The board asks why a system with a four-hour target was down for a full day.

:::

## Resilience is a chain, not a document

Resilience planning links four artifacts, and each one depends on the one before it.

1. The business impact analysis identifies critical business processes, the effect of losing them over time, and the resources needed to recover.
2. The business continuity plan sets how the organization continues those processes during a disruption.
3. The disaster recovery plan and system contingency plan set how technology and data are restored to support the continuity plan.
4. The exercise program tests all three and records the gaps.

If any link is missing, the chain fails in a predictable place. A recovery plan with a four-hour target and an untested dependency is a wish. A continuity plan that names a manual process without staffing it is a document. A business impact analysis that never reaches the technology team produces targets nobody designs for.

## The business impact analysis sets the targets

The ISACA glossary describes the business impact analysis as a way to judge how critical and sensitive information assets are, by working out what it would mean to the enterprise to lose support from any resource. The output is not a list of systems. It is a set of time-based targets for business processes.

| Process | Cost of downtime | Recovery time objective | Recovery point objective | Critical dependency |
|---|---|---|---|---|
| Gate container release | $40,000 per hour plus truck queue | 4 hours | 15 minutes | Gate control system, manual forms, trained staff |
| Customs reporting | Regulatory penalty per day | 8 hours | 4 hours | Interface to customs service |
| Billing and invoicing | Low per hour, high per month | 3 days | 1 day | Finance system |

The recovery time objective answers how long the process can be unavailable. The recovery point objective answers how much data loss is tolerable. Both are business decisions, not technical settings. The technology team can meet a target only after the process owner has chosen one.

The table also exposes a dependency that the gate plan missed: trained staff. The manual fallback existed on paper, but the people who knew it were in a briefing. A dependency map that lists only systems will miss people, facilities, and suppliers.

## A worked example: choosing what to restore first

Harborline has one generator and two systems competing for it after the storm. The recovery team must decide the restore order. Use the business impact data rather than the order of requests.

1. Gate container release has the highest hourly loss and a four-hour target. It gets power first, followed by the manual release procedure while the system boots.
2. Customs reporting has a regulatory deadline later in the day. It gets second priority and a manual filing fallback.
3. Billing waits until the next business day, within its three-day target.

The team writes the decision down before the event, in the plan, so that the choice is not made by whoever calls first at 2 a.m. The sequence also shows where a single generator is not enough: if the gate and customs systems both need power inside the same four hours, the plan needs a second power source or a documented order with a risk acceptance.

## BCP and DRP: different plans, different questions

The glossary defines a business continuity plan as the document an enterprise relies on to answer a disruption of its critical business processes. It depends on the contingency plan for restoring critical systems. That dependency is the cleanest way to separate the two.

| Question | Business continuity plan | Disaster recovery plan |
|---|---|---|
| What is being protected | The business process and its people | The technology service and its data |
| Typical content | Roles, manual workarounds, communication, supplier contacts | Recovery steps, backups, restore order, infrastructure |
| Owner | Process owner | Technology owner |
| Test | Tabletop or simulation with process staff | Restore test with technical staff |
| Failure sign | Staff do not know the workaround | Backups do not restore or targets are missed |

A plan that mixes both becomes hard to test. Keep the business decisions in one place and the technical steps in another, with an explicit cross-reference between the process target and the recovery capability.

## Exercising the plan is part of the plan

NIST SP 800-84 covers how to design, develop, run, and evaluate test, training, and exercise events, and its purpose includes exercising IT plans. An exercise is not a demonstration. It is a controlled way to find gaps before a real disruption does.

Useful exercise types, from least to most disruptive:

- A tabletop where participants talk through a scenario and name decisions.
- A walkthrough where the team follows the plan step by step without touching production.
- A simulation that runs the recovery in a test environment.
- A full failover that moves real or representative services.

After each exercise, record three things: what the scenario assumed, what actually happened, and which change to the plan or the capability follows. Assign the change to an owner with a date. An exercise with no follow-up action is training, not testing.

The Harborline storm is a live version of the gap a tabletop would have found: the manual fallback depended on staff who were unavailable. A 90-minute tabletop with the gate supervisors would have exposed it for far less than 14 hours of closure.

## Extending the analysis beyond availability

NIST IR 8286D notes that business impact analysis has traditionally served to set availability requirements for business continuity, and that it can also be broadened so the enterprise understands the possible effects of any kind of loss on its mission. That extension is useful for risk work.

Ask what a loss of confidentiality or integrity would do to the same process. A customs reporting error may not stop the port, but a false declaration can trigger penalties, audits, and reputational damage. A leak of customer booking data may not stop operations, but it creates notification costs and contractual claims.

The same impact table can carry these columns. Add a column for privacy impact, a column for regulatory impact, and a column for reputational impact. The process owner then sees that availability is one dimension, not the whole analysis.

:::predict Harborline's recovery plan says the gate system can be restored in four hours. The last three restore tests took nine, eleven, and seven hours. The technology team says the four-hour figure is what the vendor specifies. What should the risk team do?

Treat the vendor figure as an assumption, not evidence. The plan should use the measured restore time (nine hours on average and eleven in the worst test), or the target should be renegotiated with the process owner along with a compensating control such as a longer manual fallback or a warmer standby. Recording the four-hour target while the evidence says otherwise hides the gap from the board. Update the plan, state the evidence, and assign the fix.

:::

:::exam-lens Mapping BIA, continuity plan, and recovery plan roles

Three documents carry different jobs here: the business impact analysis, the business continuity plan, and the disaster recovery plan, and each has to connect to a test. A scenario may describe a disruption, a missed recovery target, or an exercise with no follow-up. The answer follows the chain: the process owner sets targets through impact analysis, the continuity plan covers the business workaround, the recovery plan covers technology, and exercises produce assigned actions. Common confusions include treating the recovery time objective as a technical choice, treating a plan that has never been exercised as evidence of capability, and assuming that a continuity plan covers data restoration. If an option describes a technical restore step as the answer to a business continuity question, it addresses the wrong plan.

:::

## Back to Harborline

The board gets a short answer and a longer plan. The gate process is still critical, and the four-hour business recovery target stays because the port can accept four hours with a manual fallback, not because the vendor said so. The manual release procedure now names two trained supervisors per shift and stores the paper forms in a sealed cabinet at the gate. The technical recovery plan records the measured restore time of nine hours on average and eleven hours in the worst test, and a funded standby controller project aims to close the gap to the four-hour target.

The next exercise is a tabletop in four weeks, with the gate supervisors, the customs liaison, and the generator vendor. The port did not eliminate the storm. It shortened the time it will spend guessing when the next one arrives.
