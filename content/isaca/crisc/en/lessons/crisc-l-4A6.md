---
id: crisc-l-4A6
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-4A6]
title: "Portfolio and project management: funding risk work in the right place"
summary: "Shows how portfolio, program, and project decisions shape which risks get funded, and how to keep risk ownership and control evidence intact in waterfall and agile delivery."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["portfolio and project management (e.g. agile)"]
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "agile with scrum"
      - "investment portfolio"
      - "project management"
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls"
    checked: 2027-01-01
    expect:
      - "catalog of security and privacy controls for information systems and organizations"
      - "controls are flexible and customizable"
      - "program management"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief A utility's project list has no risk column

A regional utility plans 34 projects for the next year, ranked by business case value and cost. Two projects would replace end-of-life network devices and add multi-factor authentication to the control room, but neither ranks in the top ten because they show cost avoidance rather than new revenue. A customer mobile app ranks second and depends on an identity platform that the security team says is overdue for replacement. The chief risk officer asks where the risk reduction work is in the list, and who decides if it is not funded. The portfolio office has no risk column and no owner for the dependency.

:::

## Portfolio, program, project: three levels of decision

The words are not synonyms. A project is a temporary effort with a defined outcome, schedule, and budget. A program is a group of related projects managed together to reach a business outcome. A portfolio is the collection of investments and work the organization chooses to manage as a set, and the ISACA glossary describes a portfolio as a grouping of objects of interest managed and monitored to optimize business value.

Risk is managed differently at each level. A project manages delivery risk: scope, schedule, cost, and whether the solution meets its requirements. A program manages dependency and benefit risk across projects. A portfolio manages concentration and allocation risk, including whether mandatory risk work is funded.

At project level, ask whether the risk register is real and treatment actions have owners. At program level, ask whether shared dependencies are visible. At portfolio level, ask whether the risk profile of the investment set matches appetite.

## The portfolio is where risk work competes for money

Risk treatment is not free. A control project, a patch automation program, a data cleanup, and a vendor replacement all compete with revenue projects for the same capital and the same delivery teams. If risk work is not in the portfolio, it is funded from someone's operating budget until that budget runs out, or it is not funded at all.

A practical portfolio view adds three columns: the risk addressed, the risk owner, and the consequence of not funding. The last changes the conversation. "This project reduces risk" is easy to defer. "If it is deferred, the control room keeps single-factor access and the risk owner accepts that exposure in writing" is a decision.

| Project | Business case | Risk addressed | Risk owner | If deferred |
|---|---|---|---|---|
| Customer mobile app | Revenue growth | Depends on aging identity platform | Chief digital officer | Launch slips or inherits the platform risk |
| Network device replacement | Cost avoidance | End-of-life devices without vendor support | Infrastructure manager | Failure risk grows each quarter |
| Multi-factor authentication for control room | Cost avoidance (safety and compliance) | Single-factor access to operational technology | Operations director | Exposure accepted by operations |
| Data retention cleanup | Cost avoidance | Old records widen breach scope | Data protection officer | Breach cost and disclosure scope stay high |

The ranking changes when the dependency and the risk owner are visible. The mobile app cannot be approved without a decision on the identity platform. The control room access project moves up because the risk owner is willing to state the exposure in writing. Portfolio management makes those trade-offs explicit.

## Project management: the risk register has to be used

A project risk register that is created for the charter and never reviewed is a document, not a control. A working project risk process has entries with a cause, an event, an effect, an owner, a response, and a date. It is reviewed at a cadence that matches the project's pace. In a waterfall project, that may be a weekly meeting. In an agile project, it may be a standing item in planning and review.

Two failures are common. The register lists only threats to schedule and budget, not threats to the control environment. A project can deliver on time and leave an unpatched platform or untested control. Or the risk owner has no authority to fund the response, which makes the entry an observation rather than an owner.

NIST SP 800-53 Revision 5 offers a collection of controls covering security and privacy, intended for use across information systems and the organizations that run them, and notes that the controls are flexible and customizable. Projects select and tailor controls, and the risk process should record why, and who accepted the residual risk.

## Agile changes the cadence, not the accountability

Agile is a delivery approach in which work is divided into short phases, the customer is closely involved, and plans are reassessed often. The ISACA glossary includes agile with scrum, a framework where small teams break work into time-boxed sprints and track progress.

It does not remove the need for a risk owner, a control requirement, or evidence. The risk practitioner adapts in four ways:

1. Put security and control acceptance criteria in the definition of done so a story is not complete without them.
2. Keep risk items in the same backlog as delivery work, with an owner and a review date, so risk work is visible and prioritized.
3. Use sprint reviews and retrospectives as evidence of control operation, not just demos of features.
4. Confirm that the product owner has authority to accept residual risk, or route that acceptance to the proper owner.

The failure mode is invisible risk work: a security task in a separate tracker, a control assumed to be covered by a pipeline, or an acceptance made by a team that does not own the risk.

## Investment portfolio and concentration risk

The glossary describes an investment portfolio as the collection of investments being considered or made. At the enterprise level, concentration is a risk in itself. A portfolio that depends on one cloud provider, one integration platform, or one supplier carries correlated risk. A portfolio that funds only new revenue and no resilience work carries deferred risk.

The portfolio office and the risk function should share one view: which investments depend on which assets, which assets have gaps, and what the organization would lose if a shared dependency failed. That is risk aggregation applied to the project list. It answers a board question: if we approve this plan, what risk are we concentrating?

## Worked example: the utility's funding decision

The utility's portfolio committee meets with the risk columns in place. The mobile app depends on the identity platform, so the committee splits the decision: approve the app, and fund the identity platform replacement as a prerequisite. The network device replacement moves into the plan because the end-of-life date creates a hard constraint. The control room authentication project is approved with an operations owner who accepts the residual risk until completion. The data cleanup is folded into the platform project so the migration does not copy old records.

The committee sets a rule for the next cycle: every project above a cost threshold must name the risk it addresses or the risk it creates, and every dependency on an asset with a known gap must have an owner.

:::predict A project team reports that its risk register has 40 open risks, all rated medium, and none has a response owner. The project is on schedule. Is project risk being managed?

No. A risk register with no owners and no responses is a list, not a management process. The ratings also carry little information if every entry is medium. The practitioner should test a sample of entries for a cause, an effect, an owner with authority, and a dated response, then ask which risks the project sponsor has accepted. Schedule performance does not show whether the project is creating a control gap or leaving a dependency unresolved.

:::

:::exam-lens Connecting portfolio and project decisions to risk

Portfolio and project management connect to risk decisions through funding, ownership, and acceptance. Check that you can separate a project risk from a portfolio concentration risk, a program from a portfolio, a product owner's acceptance from the risk owner's acceptance, and agile cadence from agile accountability. A scenario may describe risk work that is not funded, a project register with no owners, or a dependency that appears only when two projects are viewed together. The decision is usually to make the risk visible at the level where the money and authority sit, assign the right owner, and record the acceptance. Common confusions include treating the portfolio as a bigger project list, treating an agile team as exempt from control evidence, and treating a medium rating as a substitute for a response.

:::

## Back to the utility's project list

The next portfolio review shows 34 projects, three of them newly labeled as risk treatment, and one dependency flagged before approval. The chief risk officer can point to the control room project in the plan and to the operations director who owns the remaining exposure. The mobile app proceeds with a funded prerequisite instead of an inherited gap.

Portfolio and project management do not make risk disappear. They decide which risks get money, which get accepted, and which get hidden in a dependency. The practitioner's job is to make those choices visible before the year starts, not after the first outage.
