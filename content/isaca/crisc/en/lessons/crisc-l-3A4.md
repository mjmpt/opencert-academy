---
id: crisc-l-3A4
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-3A4]
title: "Managing issues, findings, exceptions, and exemptions"
summary: "Distinguishes findings, issues, exceptions, and exemptions, and shows how to record, approve, remediate, retest, and report each one without losing the risk decision behind it."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["issues, findings, exceptions and exemptions management"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "NIST SP 800-53A Rev. 5, Assessing Security and Privacy Controls"
    checked: 2027-01-01
    expect:
      - "methodology and set of procedures for conducting assessments of security and privacy controls"
      - "analyzing assessment results"
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "NIST SP 800-37 Rev. 2, Risk Management Framework"
    checked: 2027-01-01
    expect:
      - "plan of action and milestones"
  - url: https://csrc.nist.gov/pubs/sp/800/115/final
    title: "NIST SP 800-115, Technical Guide to Information Security Testing and Assessment"
    checked: 2027-01-01
    expect:
      - "planning and conducting technical information security tests and examinations, analyzing findings, and developing mitigation strategies"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief The audit finding that would not close

An internal audit of a retail bank finds 38 privileged accounts without documented owners. The IT team opens a remediation ticket and asks for a 90-day exception for a legacy warehouse terminal that cannot support multifactor authentication and whose replacement is not funded. The audit committee asks a different question: which of the 38 accounts are still active, which ones support systems that cannot meet the new policy, and who approved the delay. The bank has one spreadsheet for audit findings, another for policy exceptions, and no record of which exemptions were ever reviewed. Three items marked closed were never retested.

:::

## Four labels that describe different problems

Issues, findings, exceptions, and exemptions travel through many of the same meetings, so teams often use the words as if they were interchangeable. They are not, and the difference changes who must approve the item and how it can be closed.

A finding is an observation from an assessment, audit, or technical test that a control or practice does not meet a requirement or expectation. An issue is a problem that requires action, usually confirmed after the finding is validated and assigned to an owner. In the policy this course uses as its example, an exception is a time-bound approval to operate outside a policy, standard, or control requirement, with compensating measures and a named risk owner. An exemption is a documented decision that a requirement does not apply to a particular system, or that the organization will not meet it, after analysis and approval at a higher level. Organizations word these rules differently; what travels is the decision itself: a dated deviation with controls, or a finding that the requirement does not apply.

The words describe different decisions. A finding says "this is what we saw". An issue says "this needs to be fixed". An exception says "we may deviate for now, under these conditions". An exemption says "this requirement is out of scope or will not be met, and here is who accepted that". Mixing them up produces a register where temporary deviations look permanent and permanent decisions look like open tickets.

## From observation to finding to issue

A finding should be specific enough to test. "Privileged access is not well managed" is a complaint. "Thirty-eight privileged accounts have no documented owner, and eleven were active in the last 30 days" is a finding. It names the condition, the population, and the evidence.

Validation turns a finding into an issue or closes it as inaccurate. The owner checks the evidence, confirms the population, and decides whether the condition is real and material. NIST SP 800-53A describes a methodology and set of procedures for assessing security and privacy controls, including analyzing assessment results. That analysis step is where a raw observation gets weighed against the control objective and the risk it creates. A technical test can produce a long list of weaknesses; not every one becomes a remediation issue at the same priority.

Assign an issue owner who can change the condition. Record the root cause, not just the symptom. A missing owner for privileged accounts may come from a deprovisioning process that never assigns one, a merger that left two identity stores, or a policy that only covers employees. The root cause determines whether the fix is a cleanup, a process change, or a governance decision. Set a due date that reflects the risk, and write the evidence that will prove closure.

## Exceptions and exemptions are decisions

An exception is not a way to pause a finding. It is a decision by an authorized person to accept a deviation for a defined period. A usable exception record contains the requirement, the scope, the reason, the compensating controls, the risk owner's acceptance, the approver, the start and end dates, and the condition that ends it early. If the exception is for the identity platform upgrade, the record should say which accounts are covered, what monitoring replaces the missing control, and what happens on the end date if the upgrade slips.

Under this policy an exemption removes the requirement or confirms that it does not apply, so it gets more scrutiny than an exception: it has no natural expiry. Common grounds are that the system cannot support the requirement, that the requirement conflicts with another obligation, or that the cost is out of proportion to the risk. The approval should come from the policy owner, legal, and the risk committee, and the record should include the analysis, the residual risk, and a review date. An exemption that never returns to the committee is a permanent control gap with a filing number.

## A worked example: classifying four open items

The bank's review produces four items. The table shows how each is classified and what closure requires.

| Item | Classification | Approval | Closure evidence |
|---|---|---|---|
| Thirty-eight privileged accounts lack an owner | Finding confirmed as issue | Issue owner in IT operations | Account inventory with named owners and deprovisioning evidence |
| Legacy warehouse terminal cannot support multifactor authentication | Exception for 90 days | Risk owner and CISO | Network isolation evidence and daily log review |
| Payroll application cannot delete records on the retention schedule | Exemption request | Policy owner, legal, and risk committee | Signed analysis, residual risk acceptance, annual review date |
| Default credential found on a test server | Finding, immediate fix | Service owner | Credential removed, scan repeated, test report updated |

The table separates the temporary from the permanent and the fix from the acceptance. The exception has an end date and a compensating control. The exemption has a review date and an explicit acceptance. The two findings have evidence that can be retested. None of the four closes because a ticket was marked done.

## The remediation record

A remediation record should let a new reviewer understand the item without reading email. Use a structure that covers the finding, the risk, the action, the owner, the date, and the proof. For larger programs, NIST SP 800-37 describes a plan of action and milestones, a record that tracks the remediation of weaknesses and the resources required. The same discipline works at any scale: one item, one owner, one date, one piece of evidence.

Track aging by risk, not only by count. A low-risk finding that sits for two years can become a high-risk issue when the system changes. A high-risk finding with a compensating control may be tolerable for a short window. Review the portfolio monthly, and bring the items that cross a threshold to the risk committee with a recommendation: fund the fix, extend the exception with new conditions, or escalate the acceptance. Do not let the register decide by inertia.

## Closing and reporting

Closure requires a retest or a documented verification by someone who did not perform the fix. The retest should use the same population or a sample that proves the condition is gone. If the fix changed a process, verify that the new process ran at least once. If the fix removed an account, check the identity store. If the fix added a control, test the control's operation, not just its configuration.

Reporting should show three things: what is open, what is overdue, and what has been accepted. An audit committee needs to see exceptions nearing expiry and exemptions coming up for review before they lapse. NIST SP 800-37 ties assessment and authorization to continuous monitoring, which means the issue record stays live after the assessment report is signed. A closed finding is a point-in-time result. Monitoring is how the organization knows the condition stayed closed.

:::predict An exception for a legacy warehouse terminal expires at the end of the month, and the replacement project will slip by four months. The business owner asks IT to change the end date in the exception record. What should happen?

The end date should not be edited silently. The exception was approved on the basis of a 90-day exposure and specific compensating controls. A four-month extension changes the duration and possibly the residual risk, so it needs a fresh decision by the original approver or the risk committee. The practitioner should present the current controls, any incidents or near misses during the period, and the options: extend with stronger monitoring, restrict the terminal further, or accelerate part of the replacement. If the extension is approved, create a new record with the new dates and the new conditions.

:::

:::exam-lens Classifying findings, issues, exceptions, and exemptions

Managing issues, findings, exceptions, and exemptions starts with placing each record in the correct category. A question may describe a control gap, a temporary deviation with compensating controls, or a requirement that a system cannot meet. Separate the observation from the decision: a finding reports what was seen, an issue tracks the fix, an exception approves a temporary deviation, and an exemption records that a requirement does not apply or will not be met. Common confusions include treating an exception as a permanent waiver, treating an exemption as a risk acceptance by the IT team, and closing a finding without a retest. Another trap is allowing an exception to renew without a new approval.

:::

:::warning Exceptions that never expire

The most common failure in this area is an exception that becomes permanent by renewal. Each renewal is approved as a small extension, and no one looks at the total time the organization has been outside the requirement. Put an expiry date and a review owner on every exception, report the age of open exceptions to the risk committee, and require a fresh risk decision when the original reason changes. If an exception has been renewed more than once, ask whether the requirement should be changed or the system should be retired.

:::

## Back to the bank's privileged accounts

The bank classifies the four items, retests the two fixes, and puts the exception and the exemption in front of the right approvers. The privileged account inventory is cleaned up and a rule now assigns an owner at creation. The warehouse terminal stays isolated under a 90-day exception with daily log review. The payroll exemption goes to the policy owner, legal, and the risk committee with a review date. The audit committee sees one register instead of two spreadsheets, and for the first time it can tell which open items are temporary, which are accepted, and which are waiting for a fix.
