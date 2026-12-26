---
id: cgrc-l-1.2
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-1.2]
lang: en
title: "Compliance program processes: policies, assessments and evidence"
summary: "Compliance programs trace obligations to controls, owners and evidence. Policy layers must stay distinct and current. Evidence quality determines audit outcomes. Metrics are useful only when they trigger action. Enterprise templates still need system level tailoring."
origin: ai-draft
sources:
  - url: https://www.isc2.org/certifications/cgrc/cgrc-certification-exam-outline
    title: "CGRC certification exam outline (ISC2)"
    checked: 2026-12-10
    expect: ["governance, risk and compliance"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["controls"]
  - url: https://www.nist.gov/cyberframework
    title: "Cybersecurity Framework (NIST)"
    checked: 2026-12-10
    expect: ["cybersecurity framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A financial services group faces three reviews in one quarter: a regulator exam, a customer security questionnaire and an internal audit. Each team keeps its own spreadsheets. Policy documents live on a shared drive with no version history. Evidence for the same control is collected three times in three formats. Leadership wants one program that maps requirements to controls, assigns owners and produces reliable evidence on demand. The first task is to describe the program as a process with inputs, activities and outputs.
:::

## What you need to know

### A program is a repeatable process, not a document pile

A compliance program connects obligations to policies, controls, training, monitoring and evidence. Requirements enter from laws, regulations, contracts and voluntary standards. The program translates each requirement into control objectives, assigns owners and schedules assessments. Outputs include an authorization or compliance posture that leaders can trust and improve. Exam questions often test whether you preserve that chain. If a requirement cannot be traced to a control and an owner, the program has a gap even if a policy mentions the topic.

Centralization helps consistency, but it does not remove system level ownership. Enterprise policies set the baseline, while system owners implement and evidence controls in context. The CGRC role sits between the two levels: interpret enterprise requirements, tailor them to the system and prove the result. A purely centralized model misses local risk. A purely local model creates incompatible evidence and duplicated effort. The strong answer balances a common template with system specific tailoring.

### Policies, standards, procedures and evidence

Policies state management intent and accountability. Standards set mandatory technical or procedural rules. Procedures describe step by step execution. Evidence proves that execution happened, such as logs, tickets, assessment results and approval records. Confusing these layers causes audit pain. A policy that lists tool settings will age badly. A procedure with no policy authority may be ignored. Keep intent stable, rules measurable and procedures current, with review dates on each layer.

Evidence quality matters as much as control design. Auditors sample records, check dates and look for consistency between claims and artifacts. Screenshots without context, undated exports and unsigned approvals invite findings. Good evidence shows scope, owner, period, result and corrective action where needed. Build evidence collection into operations through ticketing, configuration management and monitoring exports, rather than assembling binders before each review.

### Program metrics and continuous improvement

Metrics show whether the program works. Useful measures include control assessment pass rates, overdue corrective actions, exception age, training completion and incident trends tied to controls. Metrics must drive action, such as retiring ineffective controls or fixing a recurring evidence gap. Reporting a dashboard nobody acts on is theater. CGRC professionals connect metrics to risk decisions, budget requests and authorization recommendations.

Continuous improvement closes the loop. Findings feed root cause analysis, policy updates and control redesign. Lessons learned from incidents and audits update training and assessment plans. Frameworks such as the NIST Cybersecurity Framework expect governance and improvement to be ongoing functions. In exam scenarios, prefer the answer that feeds findings back into the program over the answer that treats each audit as an isolated event.

### One program, several audiences

Three reviews in one quarter expose the cost of separate evidence habits. The regulator, the customer and internal audit each ask overlapping questions in different formats, and immature programs answer each from scratch. The redesign in this lesson separates concerns that mature programs keep apart: policy states intent and accountability, standards state measurable rules, procedures state the work, and evidence proves operation. When those layers are mixed, every review reopens arguments that policy should have settled.

Ownership needs two names per control, not one. A control owner decides how the control operates and accepts its results. An evidence owner makes sure records are generated, complete and retrievable for the review period. Many findings that look like control failures are actually evidence ownership failures: the control ran, but nobody owned proof across the right period. Naming both roles in the register stops the scramble that follows a customer questionnaire.

Metrics complete the program loop only when they trigger action. A count of open findings, an overdue evidence rate or a repeat finding trend should route to a corrective action log with an owner and a date. Reporting a dashboard without that route teaches leadership to watch numbers instead of fixing causes. Exam options that pair a metric with a corrective action path are usually stronger than options that praise visibility alone.

Objective 1.2 decision pattern: keep authorization, monitoring and exceptions connected as one lifecycle. When a stem describes a material change, repeated control failure or an aging exception, the strong answer triggers impact review and authorizer briefing now, rather than waiting for a scheduled milestone. Separate policy intent, measurable standards, procedures and operating evidence whenever artifacts are mixed, and always attach an owner, an interim protection and an end date to exceptions.

## How it works in practice

Design a single evidence flow for the three concurrent reviews.

1. Build one requirements register mapping each obligation to control objectives.
2. Assign a control owner and an evidence owner for every mapped control.
3. Standardize evidence templates with scope, period, owner and result fields.
4. Collect once through operational systems and reuse across reviews with scoped extracts.
5. Track findings in one corrective action log with owners and due dates.

```text
REQUIREMENTS TO EVIDENCE MAP (excerpt)
Requirement: Regulator rule on access review, quarterly
Control objective: Business owner reviews privileged access
Control owner: Identity governance lead
Evidence source: Access review tickets plus attestation export
Assessment: Sample 25 accounts, test removals within 5 days
Finding link: CAP-2026-14, owner named, due date set
Reuse: Same evidence pack scoped for customer questionnaire
```

Build the single evidence flow by starting from obligations, not from documents. Map each regulator, customer and audit requirement to control objectives in one register, assign the two owners per control, then define templates with scope, period, owner and result. Operational systems collect the record once, and scoped extracts serve each reviewer. The same account review evidence can support three audiences when its metadata states period and scope clearly.

### Comparison

| Artifact | Purpose | Common failure |
| --- | --- | --- |
| Policy | Intent and accountability | No owner or review date |
| Standard | Measurable mandatory rule | Tool detail buried in policy |
| Procedure | How work is executed | Outdated steps nobody follows |
| Evidence | Proof of operation | Undated screenshots with no scope |

The table in this lesson is a sorting test for artifacts you inherit. Ask of any document: does it state intent, a measurable rule, a procedure, or proof? Files that claim to be policy but list tool settings belong in a standard. Screenshots presented as proof belong in evidence only when dated, scoped and tied to a system. Sorting artifacts correctly is most of the redesign, and it is the skill the exam question is really measuring.

:::warning Common pitfalls
- Collecting the same evidence three times for three reviewers. Collect once and scope the extract.
- Writing tool settings into executive policy. Policies should outlive tool versions.
- Treating a policy statement as proof of compliance. Evidence must show operation over time.
- Centralizing ownership so far from systems that local risk disappears.
- Reporting metrics with no corrective action path.
:::

:::exam-lens Exam focus
- Trace requirements to controls, owners and evidence without gaps.
- Separate policy, standard, procedure and evidence layers.
- Choose collect once and reuse designs for multiple reviews.
- Feed findings into program improvement and corrective action tracking.
:::

## Summary

- Compliance programs trace obligations to controls, owners and evidence.
- Policy layers must stay distinct and current.
- Evidence quality determines audit outcomes.
- Metrics are useful only when they trigger action.
- Enterprise templates still need system level tailoring.

:::predict Three reviewers request evidence for the same control, but the policy copy has no version history and the metric has no owner. What should the compliance lead establish first?
Create a controlled requirement-to-control-to-owner evidence map, identify the authoritative policy version, and define an owner and action threshold for the metric.
:::

```oca-lab
{
  "id": "cgrc-program-evidence-map",
  "title": "Compliance evidence workflow",
  "type": "branch",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "Three reviewers request the same access review in different formats. What should the compliance lead organize first?",
      "choices": [
        {
          "label": "Send the three reviewers separate requests and reconcile later.",
          "verdict": "avoid",
          "outcome": "Separate requests can collect conflicting versions of the review.",
          "explain": "Parallel evidence requests multiply inconsistent versions."
        },
        {
          "label": "Map each obligation to a control, accountable owner and authoritative evidence source.",
          "verdict": "best",
          "next": "govern",
          "outcome": "Each reviewer can trace an obligation to the same approved record.",
          "explain": "A shared mapping reduces duplicate collection while retaining traceability."
        }
      ]
    },
    "govern": {
      "prompt": "The team now reports the percentage of overdue access reviews. What makes that metric actionable?",
      "choices": [
        {
          "label": "Set a named owner, threshold, reporting cadence and corrective action path.",
          "verdict": "best",
          "outcome": "An overdue review rate above the threshold triggers a named response.",
          "explain": "A threshold connects observed status to an operational decision."
        },
        {
          "label": "Publish the metric without a threshold or response owner.",
          "verdict": "avoid",
          "outcome": "The dashboard shows overdue reviews without assigning follow-up.",
          "explain": "A number without an action path does not manage compliance."
        }
      ]
    }
  }
}
```
