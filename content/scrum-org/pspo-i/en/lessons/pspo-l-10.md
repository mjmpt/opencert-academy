---
id: pspo-l-10
exam: pspo-i
exam_version: Current PSPO I assessment, based on the most recent English Scrum Guide
objective_ids:
- pspo-products-6
lang: en
title: Plan a release around usable value
summary: Choose release options that balance customer benefit, risk, and operational readiness.
origin: ai-draft
sources:
- url: https://scrumguides.org/scrum-guide.html
  title: The Scrum Guide
  checked: '2026-12-31'
  expect:
  - An Increment is a concrete stepping stone toward the Product Goal
  - Multiple Increments may be created within a Sprint
- url: https://www.scrum.org/pathway/product-owner-learning-path/managing-products-with-agility/forecasting-and-release-planning
  title: Product Owner Learning Path, Forecasting and Release Planning
  checked: '2026-12-31'
  expect:
  - Forecasting and Release Planning
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Replace the volunteer scheduler before the campaign
A nonprofit uses a scheduling application to coordinate 700 volunteers across 30 locations. A seasonal campaign begins in nine weeks. The Product Backlog includes a shift signup flow, notifications, reporting, data import, and accessibility fixes. The Product Owner must consider what could be released safely and usefully, while avoiding a big-bang scope promise based on the calendar alone.
:::

## Release planning connects product choices to use

A release makes product capability available to users or customers. Scrum does not prescribe a release cadence, nor does it require that a release occur only at the end of a Sprint. A usable Increment may be released when it meets the Definition of Done and the organization’s release needs. The Product Owner should work with the Scrum Team and stakeholders to evaluate value, risk, support, and timing.

The nonprofit has a fixed campaign date, but that does not mean every backlog item must be complete by then. The central question is which capability volunteers and coordinators need to run the campaign. If the current system can still handle schedules, a smaller release might improve signups and reduce coordinator effort. If the new system requires complete historical data, import could be necessary before any user can rely on it.

A release plan should state what product outcome is expected and what conditions must be true. “Launch the new scheduler by June 1” is incomplete. Does launch mean all locations use it, or one pilot group? Is training complete? Can volunteers change shifts? What happens if a notification fails? These questions expose operational readiness concerns that may not be visible in a backlog item count.

## Distinguish an Increment from a release

An Increment is a concrete, usable stepping stone toward the Product Goal. It must meet the Definition of Done. A release is a decision to make a product capability available. Multiple Increments can be created within a Sprint, and an Increment can be released before a Sprint Review. The team should not wait for a calendar boundary if a valuable, safe capability is ready and release conditions permit it.

For the volunteer scheduler, the team may create a usable signup flow, an import capability, or an accessibility improvement. If an Increment is Done, stakeholders can inspect it. Whether to release it depends on additional product and operational considerations. A feature that is technically Done may still require support documentation, data migration, or a staged rollout before broad use.

| Decision | Question | Example for the nonprofit |
|---|---|---|
| Increment | Does this meet the Definition of Done and provide a usable step? | Signup flow passes agreed quality checks |
| Release | Should users receive this capability now? | Pilot the flow at three locations |
| Scope | Which outcome must be available for campaign work? | Volunteer can select and confirm a shift |
| Readiness | Can the organization support its use? | Coordinators know how to resolve duplicate signups |

These decisions can happen at different times. Do not report a release as complete because code was merged. Do not hold a usable Increment from users only because a Sprint Review has not happened, unless a product or organizational constraint requires waiting. The relevant decision should be transparent.

## Compare release patterns

A single broad launch can simplify communication but concentrates risk. If data migration fails, many locations may be affected at once. A staged rollout gives the team feedback and limits exposure, but it may require operating two processes temporarily. A pilot can reveal local issues, but results from three locations may not represent every volunteer group.

The Product Owner should compare these options in context. A staged rollout is not automatically safer. If volunteer records are duplicated between systems, a partial migration could create more confusion. A single launch is not automatically faster if staff need substantial training. Identify the main failure mode and what evidence can reduce it.

A rough release scenario can make this concrete. If 30 locations each need 45 minutes of coordinator training, the organization needs about 22.5 hours of training time, before follow-up support. If two coordinators cover each location, training can be scheduled in parallel, but workload still needs coordination. These numbers help people plan. They do not prove that the product is ready.

## Keep scope tied to the campaign outcome

Stakeholders may request reporting because leaders want a campaign dashboard. Volunteers may need a simple way to claim a shift. Coordinators may need to resolve conflicts. The Product Owner should ask which capability most directly supports the campaign’s operation and what can be learned before expanding scope.

A thin release could allow one location to publish shifts and volunteers to confirm a signup. If the process is reliable, the team can expand. If notifications are not ready, the organization may need a manual communication path. That fallback should be explicit and tested. A “minimum viable” product that silently drops volunteer confirmations is not a responsible minimum.

The Product Owner can order backlog items by expected value and risk, then revisit the order as the team learns. The Developers determine how to create a usable Increment. The Product Owner should not dictate task assignments or lower quality to satisfy a release date. A scope discussion is about product tradeoffs, not about asking the team to absorb an impossible plan.

## Prepare users and operations

A release changes how people work. Volunteers may need accessible instructions. Coordinators may need an escalation path. Support staff may need to understand account recovery. These concerns can be product requirements or organizational activities. The Scrum Team and stakeholders should identify them early enough to make a useful release decision.

The Definition of Done describes the quality state of an Increment. It does not automatically include every organizational release activity. A product team may have additional release criteria such as privacy review, migration checks, or an operational rollback plan. Make the relationship clear. Do not use a local checklist to hide unfinished work or misrepresent the state of the Increment.

After a release, inspect how the product behaves. Compare signup completion, duplicate assignments, support requests, and coordinator workload. Include feedback from volunteers who have accessibility needs or less reliable internet. If the product creates new problems, adapt the next release and Product Backlog. A release is a chance to deliver and learn, not proof that the product has succeeded.

:::predict The signup flow meets the Definition of Done, but coordinators have no process for duplicate assignments. Should it be released to all locations?
Not automatically. The Increment is Done, but the release decision should consider operational readiness and product risk. A pilot, a documented fallback, or a support process may be needed before broad use.
:::

:::exam-lens Separate release cadence from Scrum requirements
Scrum does not require one release per Sprint or a release only at Sprint end. Use the Increment’s quality and usability, product value, and release conditions to reason about availability. A date alone does not establish that the full planned scope is ready.
:::
