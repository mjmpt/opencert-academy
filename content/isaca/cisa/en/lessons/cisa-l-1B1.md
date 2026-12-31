---
id: cisa-l-1B1
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-1B1]
title: "Manage the audit engagement as a controlled project"
summary: "An audit team has one quarter to review a payroll migration, a vendor identity service, and an overdue access finding. The audit manager must agree the scope, assign work, track dependencies, and keep the sponsor informed without directing the auditor's conclusions."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Audit Project Management", "Apply project management methodologies to the audit process"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "Assessing Security and Privacy Controls in Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["building effective security and privacy assessment plans", "methodology and set of procedures for conducting assessments of security and privacy controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
An audit team has one quarter to review a payroll migration, a vendor identity service, and an overdue access finding. The audit manager must agree the scope, assign work, track dependencies, and keep the sponsor informed without directing the auditor's conclusions.
:::


## The engagement needs a defined outcome

An audit engagement has a start, a purpose, a team, dependencies, and an intended result. Treating it as a project helps the lead coordinate work and detect problems before they become late surprises. The purpose is not to create paperwork for its own sake. The project controls should make it clear what the team will examine, who is responsible, what evidence is needed, and when stakeholders need an update.

The audit director should begin with the approved engagement request and clarify the decision the work must support. “Review payroll” is not a usable objective. “Evaluate whether payroll access changes are approved, recorded, and removed when employment ends” identifies a control area and a likely evidence path. The objective must be narrow enough to complete in the available period and broad enough to address the risk that caused the work to be selected.

The team should agree scope, criteria, period, locations, systems, and exclusions with the appropriate stakeholders. Management can confirm factual boundaries and provide access. It does not get to veto an inconvenient audit objective. If the sponsor requests a scope change that would leave a known risk unexamined, the lead should record the proposed change and raise it through audit governance.

:::brief A dependency is slipping
The identity vendor has not provided the access export required for testing. The payroll migration team says the export will arrive after the planned fieldwork window. The audit manager should make the dependency visible, identify an alternate evidence route, and assess whether scope or schedule needs to change. Quietly moving the report date hides a risk to the engagement.
:::

## Establish roles and decision rights

The engagement needs an accountable lead and people with suitable skills. Define who approves the plan, who performs each procedure, who reviews workpapers, who communicates with process owners, and who resolves scope or access barriers. Roles should fit the organization's audit charter and reporting lines. The audit team should remain separate from management decisions about accepting risk or operating controls.

The sponsor provides authority and resolves organizational barriers. The audit lead controls the audit method and evaluates evidence. Process owners explain their processes, supply records, and respond to factual observations. Technical specialists may examine a database job or identity integration. Their role should be defined so the lead can evaluate the work and connect it to the audit objective. A specialist's conclusion does not automatically replace the auditor's judgment.

Record the expected time commitment and availability of each participant. A person assigned to fieldwork may also be responsible for a production change window. A specialist may support several engagements. If capacity is not realistic, the plan will fail even when the scope is sound. Escalate resource conflicts early and adjust the schedule, scope, or staffing with the appropriate approval.

## Break the work into deliverables

Convert the engagement objective into work packages. For the payroll migration, separate understanding the process, validating the population, testing approvals, examining termination access, assessing the vendor dependency, reviewing exceptions, and drafting the result. Each work package should have an owner, expected evidence, completion condition, and review point.

The completion condition should describe evidence, not activity. “Interview HR” is an activity. “Document the termination workflow and corroborate the access removal sequence with system records” is a deliverable. This distinction helps the lead detect a workpaper that contains a meeting note but does not answer the audit question.

Sequence tasks according to dependencies. The team cannot sample access changes until it knows whether the population is complete and reliable. A technical specialist may need read-only access before a configuration review. Report drafting should not wait until all fieldwork ends if an early result can be reviewed and fact-checked while the team completes other procedures.

| Work package | Owner | Dependency | Completion evidence |
| --- | --- | --- | --- |
| Confirm system boundary | Audit lead | Process owner and architecture records | Approved scope note and system list |
| Validate change population | Auditor | Export access and source reconciliation | Population total reconciled to source |
| Test approval evidence | Auditor | Reliable population | Sample sheet, evidence references, exceptions |
| Review integration settings | Technical specialist | Read-only access and defined questions | Reviewed configuration evidence and conclusion |
| Confirm facts with owners | Audit lead | Draft condition and supporting records | Recorded response and evidence evaluation |
| Issue final communication | Audit director | Review and management response | Approved report distributed to authorized recipients |

This plan makes a dependency explicit. If the export is late, the team can see which work is blocked and whether another procedure is available. The table is not a substitute for judgment. A new fact may require the lead to revise the work packages.

## Set a schedule around evidence and review

Build the schedule from the work, dependencies, and availability. Include time for planning, evidence collection, testing, supervision, specialist review, factual validation, report review, and follow-up. A plan with every hour assigned to fieldwork leaves no room to assess exceptions or correct incomplete workpapers.

Set checkpoints tied to decisions. At planning close, confirm the objective and access. After population validation, decide whether sampling can proceed. Midway through testing, review exception patterns and determine whether more work is needed. Before issuing a draft, check whether conclusions match criteria and evidence. These checkpoints can catch a weak premise before the team spends remaining hours on it.

The date for an audit report should account for dependencies outside audit's control. The vendor may need time to respond. Business owners may need a factual review period. A change window may limit safe observation. A schedule should show these constraints and identify the person responsible for resolving them. When dates move, assess downstream effect instead of simply replacing the calendar entry.

## Communicate progress without surrendering judgment

Stakeholders need timely information about progress, evidence needs, barriers, and emerging issues. The lead should agree who receives routine updates and which issues require prompt escalation. A short status note can state completed work, work in progress, next milestones, open dependencies, and decisions needed. Avoid sharing sensitive evidence with people who do not need it.

Early communication prevents an avoidable dispute at the end. If the team finds a possible access failure, it should confirm the evidence and notify the responsible owner through the agreed channel. The owner can identify a data error or supply missing context. The auditor must evaluate that response independently. Keeping the discussion factual helps preserve the working relationship without weakening the conclusion.

The sponsor may ask the team to change a test because a release is behind schedule. The lead should explain the effect of removing the procedure and offer alternatives. For example, a narrower sample may answer a smaller question, but cannot support the original broad conclusion. Record any approved change to scope and the remaining coverage gap.

## Monitor quality, risk, and change

Project management includes monitoring the engagement itself. The lead should review progress against deliverables, check whether the evidence is adequate, and confirm that workpapers receive timely supervision. A completion percentage can be misleading. “Eighty percent complete” says little if the only unresolved work is validating the population that supports every other test.

Track engagement risks separately from the audited organization's risks. Audit engagement risks include unavailable evidence, insufficient skills, conflicts of interest, compromised confidentiality, schedule pressure, and stakeholder interference. Assign an owner and response for each material engagement risk. When the risk changes, update the plan and tell the people who approve resources or scope.

Scope changes need control. If fieldwork reveals a new vendor access path, the team should assess relevance, evidence availability, and impact on the objective. The lead can add work within delegated authority or request approval for a material expansion. The team should not let scope grow indefinitely without revisiting time, skills, and reporting dates. It should also not omit a material issue merely to preserve a planned end date.

## Close the work and retain a usable record

Before closeout, confirm that planned procedures have an outcome, exceptions have an owner, and review comments are resolved. Reconcile report findings to workpapers and ensure the final communication reaches its intended recipients. Record any scope limitation, approved change, unresolved risk, or deferred procedure. Preserve records according to the organization's retention and confidentiality requirements.

The project record should let another qualified reviewer understand why the audit happened, how the team executed it, where schedule or scope changed, and how the final conclusion was reached. It should not be a collection of blank templates. Keep the approved plan, responsibility assignments, status decisions, scope approvals, significant stakeholder communications, and final closure evidence.

## What this objective tests

Look for the engagement manager's responsibility to coordinate scope, skills, dependencies, communication, and quality. The strongest response identifies a blocker, evaluates its impact, and presents options to the right decision maker. A weak response hides the delay, lets management dictate the conclusion, or expands scope without approval and capacity.

:::exam-lens Manage the audit work, not the audit answer
Project controls help the team deliver a well-supported conclusion. They do not predetermine findings. Choose actions that make ownership, progress, evidence gaps, and scope decisions visible while preserving independent judgment.
:::
