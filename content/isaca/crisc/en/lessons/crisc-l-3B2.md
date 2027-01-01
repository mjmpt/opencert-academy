---
id: crisc-l-3B2
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-3B2]
title: "Control design: choosing safeguards that fit the risk"
summary: "Explains how to select, design, implement, and analyze information system controls so that each control answers a stated objective, fits the environment, and produces evidence that can be assessed."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["control design, selection, implementation, and analysis"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls"
    checked: 2027-01-01
    expect:
      - "catalog of security and privacy controls for information systems and organizations"
      - "controls are flexible and customizable"
      - "protect organizational operations and assets, individuals, other organizations, and the nation from a diverse set of threats and risks"
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "NIST SP 800-37 Rev. 2, Risk Management Framework"
    checked: 2027-01-01
    expect:
      - "disciplined, structured, and flexible process for managing security and privacy risk"
      - "categorization; control selection, implementation, and assessment; system and common control authorizations; and continuous monitoring"
      - "plan of action and milestones"
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "NIST SP 800-53A Rev. 5, Assessing Security and Privacy Controls"
    checked: 2027-01-01
    expect:
      - "methodology and set of procedures for conducting assessments of security and privacy controls"
      - "analyzing assessment results"
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "control objective a statement of the desired result or purpose to be achieved by implementing control procedures in a particular process"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Meridian Water Authority's billing access finding

Meridian Water Authority serves 380,000 households through a billing platform that a managed service provider supports. An internal audit finds that the platform has an access review control on paper, but the last two quarterly reviews were signed off in under a day, and six contractor accounts created between reviews still had production access. The audit committee accepts the finding and asks the risk team to redesign the control before the peak billing season opens in ten weeks. The risk owner has already approved a treatment plan to reduce unauthorized access, so the question is no longer whether to act but which control to select and how to make it work.

:::

## Begin with the control objective

Meridian's audit finding is not a request for a specific product. It is a statement that a risk treatment decision, reducing the chance of unauthorized access to billing data, has not been carried into a control that works. The first task is to state the control objective in plain terms. The ISACA glossary defines a control objective as the result or purpose a process aims to reach by putting control procedures in place. For Meridian, that might read: access to production billing functions is granted only to approved individuals, reviewed at a defined interval, and removed when no longer needed.

A clear objective does three things. It names the population (production billing accounts), the condition that must be true (access is approved and current), and the evidence that proves it (an approval record tied to the account and the reviewer). Without those three parts, teams argue about whether a control is done and auditors argue about what to sample. With them, design becomes a series of testable choices.

This is where many control programs fail. A team receives an audit finding and reaches for the most familiar tool: a quarterly spreadsheet, a new workflow, or a product demo. The tool may be fine, but selection without an objective produces a control that cannot be assessed. A control exists to achieve a result, not to occupy a line in a register.

## Selection: catalog, baseline, and tailoring

NIST SP 800-53 offers a library of safeguards for information systems and their operating organizations, intended to shield business operations and assets, people, partner organizations, and the country from varied threats and risks. The word catalog matters. A catalog is a menu of options with guidance, not a prescription that every organization must implement every item. NIST describes its controls as adaptable and tailorable, meant to be deployed inside a risk management process that spans the whole organization.

Selection starts with a baseline: the set of controls an organization requires for a given type of system or data. A baseline saves time because it captures decisions the organization has already made. It becomes dangerous when teams copy it without tailoring. Tailoring asks four questions for each candidate control:

1. Does the control address the risk scenario we recorded?
2. Which parameters need to change for our environment, such as review frequency or retention period?
3. Can we inherit the control from a provider or platform, and what evidence proves it operates?
4. Is a compensating control needed where the standard control cannot be applied?

NIST SP 800-37 presents its risk management framework as an orderly, repeatable, yet adaptable way to handle security and privacy risk. The steps run from categorizing systems through choosing, applying, and evaluating controls, authorizing systems and shared controls, and monitoring on a continuing basis. Two ideas in that list deserve attention. Categorization sets the impact level that drives baseline choice. Common controls are shared across systems and can be inherited, but inheritance is a claim that needs evidence. If Meridian's billing platform runs in a provider's environment, the provider may own the identity platform, but Meridian still needs to confirm that the provider's access review covers Meridian's contractor accounts.

A simple selection record helps. For each control, write the risk it addresses, the objective it meets, whether it is new or inherited, the parameter choices, and the reason for any deviation. That record is what lets a later assessor understand why the control exists.

## Design the control as a set of observable steps

A control design describes how the control operates, not just what it intends. The design should answer who performs each step, when, on which population, with what input, and what record remains. The table below shows the design choices that matter most for Meridian's access review.

| Design choice | Question to settle | Meridian example |
|---|---|---|
| Timing | Preventive or detective? | Preventive at provisioning, detective at quarterly review |
| Frequency | How often, and does frequency match risk? | Continuous approval before access, monthly review of contractor accounts |
| Automation | Which steps can the system enforce? | Workflow blocks production access until an approver signs |
| Population | What exactly is reviewed? | All production billing accounts, including contractors and service accounts |
| Evidence | What record proves the step happened? | Approval ticket linked to account, reviewer, date, and role |
| Failure handling | What happens when a step is missed? | Access suspended automatically after the due date |

The table turns a vague commitment into a testable design. If the team chooses a quarterly manual review, the design should say how the population is extracted, who compares it to the human resources system, and what happens to accounts with no approver. If the team chooses automated provisioning, the design should say who maintains the approval rules and how exceptions are handled when an approver is unavailable.

Control types are a useful vocabulary, not a scorecard. Preventive controls stop an event, detective controls find it, and corrective controls reduce its effect. Most risk scenarios need more than one type. A preventive approval step stops unauthorized access, and a detective review finds access that slipped through. Corrective removal limits the damage when both fail. The design question is which combination reduces the risk to an acceptable level at a cost the organization will keep paying.

## Implementation is a change project with an owner

Selection and design produce a document. Implementation produces a working control. NIST SP 800-37 lists control implementation as a distinct step for a reason. Between the two sits a change: new workflow configuration, new job aids, training for reviewers, data feeds, and a schedule. The control owner is the individual the enterprise has given both the authority and the accountability to decide control matters. That person needs the authority to change the process and the accountability for whether it operates.

For Meridian, implementation includes four pieces of work:

- Configure the workflow so that production billing access cannot be granted without an approval record.
- Build the monthly extract that lists every active account and its approver.
- Train reviewers on what they are approving, including why a contractor with production access is different from a read-only reporting user.
- Set the escalation path for accounts with no response by the review due date.

Implementation also has a failure mode that is easy to miss: the control works in a pilot but not in the routine. A reviewer who receives a list of 400 accounts with no context will approve all of them. The design must include the information a reviewer needs to make a real decision, such as role, last login, manager, and system owner. If the reviewer cannot tell whether an account should exist, the control is not implemented even if the workflow is live.

## Analysis: judging adequacy, effectiveness, and maturity

Once a control operates, the risk team analyzes evidence to decide whether the risk treatment is working. NIST SP 800-53A supplies a method and a collection of procedures for assessing security and privacy controls, and it includes guidance on analyzing assessment results. The analysis should separate three questions that are often mixed together:

| Question | What it asks | Typical evidence |
|---|---|---|
| Is the control adequate? | Would this design reduce the risk to the target level if it worked? | Design walkthrough, risk scenario, control objective |
| Is the control effective? | Did it operate as designed across the period? | Sample of approvals, exceptions, timestamps, reviewer sign-off |
| Is the control environment mature? | Can the organization sustain and improve controls? | Trends, repeat findings, remediation speed, ownership clarity |

Adequacy is a design judgment. If Meridian reviews only full-time employees and ignores contractor accounts, the design is inadequate for the risk, no matter how perfectly the review runs. Effectiveness is an operating judgment. A well-designed review that was skipped for two quarters is ineffective during that period. Maturity is a broader judgment about whether the process is consistent, measured, and improving.

Assessment results should feed the risk register, not a filing cabinet. When a control assessment finds exceptions, the risk practitioner records whether the risk is still within tolerance, whether the control needs redesign, and what action is required. NIST SP 800-37 uses a plan of action and milestones to track work that remains. The plan connects the finding to a dated commitment, which is the subject of the risk action plan lesson later in this domain.

:::warning A control that produces a signature, not a decision

If reviewers approve every account in minutes, the control is producing signatures, not decisions. Check what information the reviewer sees and whether any account has ever been removed by the review. A review that has never rejected an account is not automatically broken, but it deserves a test: take three active accounts and ask the reviewer to explain why each one still needs access. If the reviewer cannot answer, the design is missing the context that makes the control work.

:::

## A worked example: three designs for Meridian's contractor accounts

The risk team compares three designs for the contractor access problem. The risk scenario is unauthorized access to production billing data through an unremoved contractor account. Likelihood is assessed as high because six accounts were found, and impact is high because the data includes payment details. The team scores each option on risk reduction, effort, evidence quality, and operational fit.

| Design option | How it works | Risk reduction | Main weakness |
|---|---|---|---|
| A. Quarterly manual review of all accounts | Manager reviews an extract every quarter | Medium | Slow, weak evidence, misses accounts created between reviews |
| B. Automated provisioning with approval before access | Workflow blocks access until an approver signs, and access expires at contract end | High | Requires a reliable contractor end-date feed |
| C. Automated provisioning plus monthly exception report | Option B plus a monthly report of accounts with no recent login or expired contract | High | More operational effort to clear exceptions |

Option B addresses the preventive side, but its weakness is real: if the end-date feed is late, the account remains. Option C adds a detective check that catches the failure. The team selects Option C and records the design: the contractor management system sends end dates weekly, the workflow blocks new access without an approval, and the monthly report goes to the control owner with a five-day response window. The control objective, design, owner, and evidence are all written down before implementation starts.

:::exam-lens Designing and assessing a control that fits the risk

A risk treatment decision becomes useful only when it turns into a control that can be assessed. A scenario may describe a control chosen straight from a framework, a baseline copied without tailoring, a control with no owner, or assessment results that are not analyzed. The judgments cover stating the control objective, selecting and tailoring the control, assigning a control owner, and judging adequacy separately from operating effectiveness. Common confusions include treating a catalog as a mandatory checklist, treating an inherited control as one that needs no evidence, treating a control that is documented as one that is implemented, and treating a high sample pass rate as proof that the design addresses the risk. A control can operate exactly as designed and still be the wrong control for the risk.

:::

## Back to Meridian's peak season

Meridian implements the workflow in six weeks and runs the first exception report in week eight. The report finds 11 contractor accounts with no recent login, and the control owner removes 9 and documents 2 with business reasons. The audit committee receives a one-page analysis: the design change, the first month of evidence, the two open exceptions, and the remaining risk rating.

The finding is closed because the risk team can show the control objective, the tailored design, the implementation evidence, and the operating results. That chain is what objective 3B2 describes. A control is not a document in a framework. It is a decision about risk that has been turned into a process someone owns and an assessment someone can repeat.
