---
id: crisc-l-3C1
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-3C1]
title: "Risk action plans: from accepted response to dated evidence"
summary: "Shows how to turn a selected risk response into an actionable plan with owners, milestones, dependencies, and evidence, and how to validate the work before the risk is closed."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["risk action plans"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "NIST SP 800-37 Rev. 2, Risk Management Framework"
    checked: 2027-01-01
    expect:
      - "plan of action and milestones"
      - "disciplined, structured, and flexible process for managing security and privacy risk"
      - "risk executive function"
      - "authorizing official"
  - url: https://csrc.nist.gov/pubs/sp/800/39/final
    title: "NIST SP 800-39, Managing Information Security Risk"
    checked: 2027-01-01
    expect:
      - "integrated, organization-wide program for managing information security risk"
      - "structured, yet flexible approach for managing information security risk"
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "risk owner the person in whom the organization has invested the authority and accountability for making risk-based decisions"
      - "risk treatment the process of selection and implementation of measures to modify risk"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Lakeside Health Network's infusion pump commitment

Lakeside Health Network's risk register records that 400 infusion pumps run an unsupported operating system and cannot receive vendor security updates without a clinical validation. The risk owner selected mitigation and signed the entry six months ago, but the entry contains only one line: patch the pumps. The regulator asks for evidence that the plan is progressing, and the clinical operations director says no one has told her which pumps come first or who will take them offline. The risk team has two weeks to turn the decision into a plan the organization can execute and report.

:::

## A response decision is not yet a plan

The ISACA glossary defines risk treatment as choosing and applying measures that change risk. Many teams stop after selection. They record mitigate in the register and treat the work as done. Implementation is where the plan lives, and a plan needs more than a verb.

A risk action plan translates a chosen response into a sequence of commitments: what will be done, by whom, by when, with what resources, and how completion will be verified. It sits between the risk decision and the operating work. Without it, the risk owner has made a promise the organization cannot track, and the control owner has work that no one has scheduled.

For Lakeside, the response is mitigation through a vendor supported upgrade and a segmented network for the remaining pumps. That decision is reasonable. The plan must answer the questions the regulator is actually asking: how many pumps are in scope, what the sequence is, who owns each step, when each milestone lands, and what evidence will show the risk has fallen.

## The fields that make a plan actionable

A risk action plan can be one page or a set of linked records. The format matters less than the fields. The table below lists the minimum content.

| Field | Question it answers | Lakeside example |
|---|---|---|
| Risk reference | Which risk is being treated? | Risk register entry for unsupported pump operating systems |
| Response and scope | What treatment was chosen and what is covered? | Upgrade 280 pumps, segment 120 that cannot be upgraded |
| Actions and milestones | What steps lead to the outcome? | Vendor validation, pilot ward, clinical schedule, network segmentation |
| Owner per action | Who is accountable for each step? | Clinical engineering for upgrade, network team for segmentation |
| Due dates | When is each milestone due? | Pilot in 90 days, full upgrade in 9 months |
| Dependencies | What must happen first? | Vendor validation, clinical training, spare pump pool |
| Resources | What budget and staff are committed? | Capital request and backfill nursing hours |
| Evidence and closure criteria | How will completion be proved? | Inventory report, test records, segmentation scan |

A plan missing any of these fields tends to stall in a predictable way. No owner means no one schedules the work. No dependency means the team discovers too late that the vendor validation is not complete. No evidence means closure becomes an argument about whether the work happened.

## Milestones, dependencies, and the plan of action and milestones

NIST SP 800-37 describes a plan of action and milestones as a tool for tracking work that remains. In the risk management framework, the plan records a weakness or deficiency, the milestones to address it, the resources required, and the status. It supports the authorizing official and the risk executive function in deciding whether a system can continue to operate with known gaps.

Not every risk action is a formal plan of action and milestones. A plan of action and milestones is usually tied to a control deficiency or assessment finding, while a risk action plan can cover any selected response, including risk avoidance or transfer. The concepts overlap in practice: both turn a finding into dated work with an owner and a status.

The milestone is the unit that makes progress visible. Implement MFA is not a milestone; pilot MFA on 40 privileged accounts by 15 March, with a test record for each account is a milestone. Good milestones are binary and evidenced. They are either done or not done, and someone can check. A plan with ten vague actions cannot be reported, while a plan with four clear milestones can show exactly where it is stuck.

Dependencies deserve their own line because they are where plans slip. Lakeside's upgrade depends on vendor validation of the pump model, clinical training for ward staff, and a spare pump pool to cover downtime. Each dependency has a date and an owner. When the vendor validation slips two weeks, the plan shows whether the pilot date is affected instead of discovering it on the day.

## Ownership: risk owner, control owner, action owner

The ISACA glossary defines a risk owner as the individual the organization has entrusted with the authority to make risk-based decisions and with accountability for them. A control owner is the person assigned authority and accountability for control-related decisions. An action owner is the person who performs a task. The three roles can be held by the same person in a small organization, but the distinctions matter when a plan crosses departments.

The risk owner owns the decision and the residual risk. For Lakeside, that is the chief medical information officer, who can decide whether to accept the remaining risk on the 120 pumps that cannot be upgraded. The control owner owns the operating control, such as the network segmentation rule or the patch verification step. The action owner owns the milestone, such as the clinical engineering lead who schedules the pilot.

A plan without a named risk owner is an orphan. When a milestone slips, there is no one with authority to change the sequence, fund a workaround, or escalate the decision. NIST SP 800-39 describes a coordinated program that spans the organization and governs how information security risk is managed. That program works when each level knows which decisions it owns: the risk owner accepts or escalates, the control owner operates, and the action owner reports progress.

## Validation and closure

The final step is validation. The outline for this domain asks practitioners to confirm that risk responses were carried out as the risk action plans describe. Validation is not a status report from the action owner. It is a check that the planned action happened, that the evidence exists, and that the residual risk is within tolerance.

A practical closure test has four parts:

1. Confirm each milestone has its stated evidence, such as a test record or inventory report.
2. Confirm the control operates as designed after the change, using a small sample or a system check.
3. Re-score the risk with the new control in place and compare the residual risk to the risk tolerance.
4. Record the decision to close, accept, or extend, with the risk owner's name and the date.

If the residual risk remains above tolerance, the plan is not closed. It may move to a different response, such as risk acceptance with a documented decision by the risk owner, or risk avoidance by retiring the service. Closing a plan because the project went live is a common failure. Go-live is an action milestone; risk reduction is the outcome the plan exists to achieve.

:::warning A plan that reports percent complete

Percent complete hides the one fact a risk committee needs: which milestone is late and what it means for the risk. Report milestones as done, on track, or late, with the evidence and the next decision date. If a plan has been 80 percent complete for two quarters, the remaining 20 percent is the risk.

:::

## Worked example: Lakeside's pump plan

The risk team rewrites the one-line entry into four milestones and a decision gate.

| Milestone | Owner | Due | Evidence | Dependency |
|---|---|---|---|---|
| Vendor validation for two pump models | Clinical engineering | 45 days | Vendor letter and test summary | Vendor schedule |
| Pilot upgrade on one 20-bed ward | Clinical engineering | 90 days | Upgrade log and clinical sign-off | Validation, spare pump pool |
| Segment 120 non-upgradable pumps | Network team | 120 days | Segmentation scan and firewall rule review | Asset list |
| Full upgrade of 280 pumps | Clinical engineering | 9 months | Inventory report and exception list | Pilot results, training |

The plan includes a decision gate at 120 days. If the vendor validation slips or the pilot shows clinical risk, the risk owner must choose between extending the timeline, accepting the risk on a defined set of pumps, or avoiding the risk by replacing the affected models. That gate gives the committee a decision to make instead of a status update to receive.

At the day 120 gate, the vendor validation had arrived two weeks late, on day 59, and the pilot had passed on day 90. The risk owner extends the full upgrade by one month and keeps the segmentation milestone on schedule. The residual risk is re-scored after segmentation, and the 120 pumps move from high to medium because the network control reduces the likelihood of exploitation. The remaining risk stays open until the full upgrade closes.

:::exam-lens Converting a risk response into an actionable plan

A selected risk response needs an actionable plan, and that plan differs from a risk register entry, a project schedule, and a closure note. A scenario may describe a response recorded with no owner or date, milestones that are not evidenced, a plan that stalls on a dependency, or a plan closed at go-live without checking residual risk. The choices involve naming the risk owner, defining milestones with due dates and evidence, tracking dependencies and resources, and validating the response before closure. Common confusions include treating mitigate as a plan, treating a project task list as a risk action plan without linking it to the risk, treating the control owner as the risk owner, and closing a plan because the work was delivered rather than because the risk fell within tolerance.

:::

## Back to Lakeside's regulator

Lakeside sends the regulator a plan with named owners, dated milestones, evidence, and a decision gate. The regulator does not ask for a promise that the pumps will be fixed sooner. It asks whether the organization knows which pumps are still exposed and who is accountable for the next step.

That is what a risk action plan provides. It turns a treatment decision into a schedule the organization can run and a record an auditor can test. Objective 3C1 asks you to build that bridge and to keep it current when dependencies move.
