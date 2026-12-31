---
id: cism-l-3.a6
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-3a6]
title: Select controls that address the risk and fit the service
summary: "Choose safeguards by risk, business impact, obligations, usability, and operating capability."
scenario: "A public benefits portal needs stronger identity checks after account takeover reports. Some applicants depend on assisted service, and an overly restrictive change could prevent them from completing enrollment."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["information security control design and selection"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["Security and Privacy Controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

## Start with the control objective

A control is a safeguard or process that helps manage risk. Control selection starts with the risk scenario and intended outcome. “Deploy stronger authentication” is a proposed method. “Reduce unauthorized account access while keeping an approved assisted enrollment path usable” is a control objective that can be evaluated.

The portal has reports of account takeover, but staff also know that some applicants need help. The service owner should describe the business process and affected users. Security should assess attack paths and possible safeguards. Accessibility, privacy, and operations teams should review the impact. A control that blocks legitimate applicants may reduce one risk while creating another business and equity issue.

Check obligations, risk appetite, service criticality, current controls, architecture, and workforce capability. If a legal or contractual requirement dictates a control outcome, identify it before comparing options. If the requirement leaves implementation flexibility, evaluate safeguards that meet the outcome with acceptable operational effect.

## Compare control choices

Control options can prevent, detect, respond to, or recover from a risk. They can be technical, procedural, physical, or managerial. Often a layered design works better than one control. For account takeover, options could include stronger verification for high-risk changes, staff-assisted identity checks, monitoring of unusual behavior, and clear recovery procedures. Each option has costs and failure modes.

| Option | Risk benefit | Operational question |
| --- | --- | --- |
| Step-up verification for risky activity | Adds assurance where exposure is higher | Can the service identify high-risk actions reliably? |
| Staff-assisted verification path | Supports applicants who need assistance | How are staff authorized and activity recorded? |
| Rate limits and monitoring | Can limit abuse and reveal patterns | Who reviews alerts and acts on them? |
| Recovery workflow changes | Reduces takeover persistence | Can legitimate users regain access promptly? |

Do not treat these as universal recommendations. The organization should test which measures fit its architecture and users. A step-up control may be appropriate for a sensitive profile change but burdensome at every visit. A staff path may need training and oversight. Monitoring can detect patterns only if data quality and response capacity are adequate.

## Design for the whole process

Controls interact. Stronger login checks can fail if account recovery is weak. A fraud signal can be useful only if staff know how to respond. An approval requirement can slow service if no alternate approver exists. Map the end-to-end user workflow, including enrollment, changes, support, recovery, and exceptions.

For assisted enrollment, define what staff can see and change, how they verify an applicant, and how the interaction is logged. Separate the staff role from the applicant’s identity. Limit access to the information needed for the task. Review whether staff can bypass controls or create accounts without a second check.

Consider accessibility and operational continuity. Offer an equivalent way to complete required steps where feasible. Test with users and staff who perform the process. A control should not create a hidden workaround where people share credentials or store information outside approved systems.

## Evaluate design evidence

Before broad rollout, test a representative design. Define scenarios that include a valid user, an attacker, a staff-assisted case, a service outage, and an account recovery event. Observe whether the control blocks or detects the intended behavior, preserves needed service, and records evidence.

Testing should include negative cases. Can a user bypass the additional check by changing a recovery channel? Can a staff member access unrelated applicant records? Does an outage make all users unable to proceed? Are alerts routed to an owner? These questions reveal design gaps that a successful happy-path demo will miss.

Use a pilot with bounded scope when it can reduce uncertainty. State which users and data are included, what measures will be collected, who can stop the pilot, and how results will be assessed. A pilot is not a waiver from obligations. Protect pilot data and keep the risk owner informed.

## Balance effectiveness and burden

A control may be effective but costly or disruptive. Compare the expected risk reduction with implementation and ongoing operation. Include staff training, support volume, false positives, supplier costs, maintenance, and recovery. The cheapest option may create unmanageable work. The strongest technical option may exceed the risk appetite and prevent the service from meeting its purpose.

Discuss residual risk explicitly. If a control reduces unauthorized access but cannot prevent every account takeover, state what remains and which additional response is planned. The business owner accepts residual exposure within delegated limits. Security advises and monitors. If the risk exceeds authority, escalate with options.

Avoid choosing controls only because they are familiar or included in a product package. Confirm that the proposed control applies to the actual system and threat. A vendor feature name is not an implementation plan. Define configuration, owner, evidence, and operational response.

## Govern selection and changes

Record why a control was selected and which alternatives were considered. Include risk scenario, intended outcome, scope, owner, dependencies, expected evidence, and any exception. This helps future managers understand why a measure exists and what conditions could make it unsuitable.

Review controls when threats, users, services, obligations, or architecture change. The portal may add a new applicant group or identity provider. A control tuned for the old workflow may no longer cover the path. Significant incidents and test failures should also trigger review.

Measure operating effectiveness after implementation. Check the right population and time period. Monitor both misuse and service impact. If the control creates excessive support calls, investigate whether the design or instructions need adjustment. Do not remove a safeguard based only on inconvenience; test alternative designs and risk.

## Apply the exam lens

When asked to select or design a control, anchor the answer to the risk and business objective. Consider effectiveness, feasibility, user impact, dependencies, and evidence. A control should be appropriate to risk and sustainable to operate.

The strongest answer considers the complete process and verifies results. It avoids deploying the most restrictive option without assessing business impact, and it avoids leaving a material exposure untreated because a control is inconvenient. Name the owner and define how the control will be reviewed.

:::brief Portal pilot
The portal tests step-up verification for sensitive account changes and keeps a staffed alternative for applicants who need assistance. The pilot measures takeover indicators, completion rates, staff exceptions, and support burden. The business owner reviews the results before expansion.
:::

## Keep control selection connected to ownership

A control can fail even when the design is sound if no team has the authority or time to operate it. For each selected measure, name the business owner, operator, reviewer, and escalation contact. Clarify who approves changes and which evidence supports review. For the portal, the service owner may own the user outcome, while the identity team maintains authentication and support supervisors review assisted sessions. These roles should appear in the operating procedure and service reporting. If a team cannot meet the assigned responsibility, resolve the resource gap before relying on the control. A control that exists only in a project plan does not reduce day-to-day exposure.


## Worked example: assign control ownership

A clinic network rolls out stronger authentication after an acquisition. The identity team configures the control, clinic managers decide which staff need assisted access, and the service owner is accountable for patient workflow. During the pilot, the help desk cannot meet the review target because no supervisor is assigned to validate assisted sessions. The security team records the operational gap instead of marking the control complete because the configuration is enabled. The service owner assigns a supervisor, sets a review schedule, and names an alternate. A small sample checks whether each session has a business reason, named user, and recorded outcome. If staffing still cannot support the review, the risk owner must approve a bounded exception with an expiry and interim monitoring. The control is accepted only after evidence shows the assigned roles can operate it during normal work and an outage.
