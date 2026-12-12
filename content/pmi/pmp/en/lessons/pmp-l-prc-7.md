---
id: pmp-l-prc-7
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-7]
lang: en
title: "Plan and optimise quality: requirements and processes"
summary: "Gather quality requirements, plan quality processes and tools, and execute the quality plan."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A medical device supplier launches a reporting dashboard fed by laboratory instruments. Hospitals care most about result accuracy flags and audit trails. Regulators care about calibration records and change history. Clinicians care about turnaround time from sample to readable report. The first release passes functional tests yet two hospitals reject it: flags display in the wrong colour convention, and the audit trail cannot reconstruct who amended a result. The quality lead must gather quality requirements per stakeholder, plan processes and tools that catch these failures before hospital acceptance, and execute the plan as a working system rather than a test phase at the end.

## What you need to know

### Quality requirements come from each stakeholder separately

**Quality requirements come from each stakeholder separately**: Quality requirements state the characteristics a deliverable must have and the standards it must meet, gathered per stakeholder group because they judge different attributes. Hospitals require accuracy flags in their colour convention and complete audit trails. Regulators require calibration traceability and controlled change records. Clinicians require turnaround within defined minutes. Collecting these as one blended user satisfaction goal would have missed every rejection cause, since each requirement lives with a different owner. Each requirement records its source, standard or clause where applicable, measure, and acceptance point. Requirements gathered this way convert quality from a vague aspiration into criteria the test plan and the hospital acceptance can both execute against.

Judge gathered requirements by whether each carries a stakeholder source, a standard where one applies, and a measurable criterion.

### Quality is planned into processes, not tested in at the end

**Quality is planned into processes, not tested in at the end**: Planning quality selects the processes and tools that prevent defects and detect them efficiently: design reviews for flag conventions, automated audit trail verification, calibration gates tied to release, and sampling rules for turnaround measurement. The dashboard failures share a pattern: both were detectable early by process, colour convention review at design stage and audit trail reconstruction tests during build, at a fraction of the hospital rejection cost. Process selection weighs defect cost at each stage. Prevention tools cost analyst time. Detection tools cost execution time. Failure costs hospital trust and rework under contract penalties. The plan allocates effort where total cost of quality falls, not where testing habit points.

Judge the quality plan by whether each major requirement maps to a prevention or detection process before build ends.

### Tools and techniques match the failure mode

**Tools and techniques match the failure mode**: Quality tools are chosen for the failure they address. Check sheets quantify flag errors by clinic. Cause and effect analysis structures why audit reconstruction failed. Control charts track turnaround variation by hour. Flowcharts make the amendment path visible so the missing audit step is obvious. The lead resists tool fashion and records the reason per selection in the quality plan: this tool, for this requirement, producing this evidence at this gate. Tool output feeds decisions. A control chart showing turnaround variance concentrated in one instrument shift triggers staffing review, which is quality management producing operational change rather than filing charts.

Judge tool selection by whether each tool names a failure mode and the decision its output informs.

### Executing the plan produces evidence at gates

**Executing the plan produces evidence at gates**: Execution means running the planned processes and producing evidence at each gate: review records with actions closed, audit reconstruction test results, calibration gate sign offs tied to release versions. Ongoing quality reviews during build catch drift early, and regulatory compliance checks run against the standard clauses collected at planning. The dashboard re-release passes hospital acceptance because flag convention review evidence and audit reconstruction results arrive with the build, not as promises. Evidence discipline also protects the team: when a hospital queries a result amendment months later, the audit trail evidence produced during execution answers in minutes instead of triggering an investigation.

Judge execution by whether gate evidence exists per requirement, dated and linked to the release it approved.

Verification needs a fresh observation, not a memory of the action just taken. Reopen the record for the quality plan and gate evidence pack and compare the before value, the decision made, and the after value in the same fields. Check persistence as well as the immediate result: an agreement stored in the wrong place, a revised date that never reached the shared schedule, or a stakeholder note filed under the wrong group will pass a quick glance and fail at the next review. Look sideways at neighbours too. If a plan changed, confirm the related register, backlog, or communication list still points at the current version. Record the exact source consulted, the date, and the field that proved success, so a reviewer can repeat the check without asking you to reconstruct the reasoning. That habit turns a plausible answer into evidence, and evidence is what scenario options reward when two choices sound helpful but only one matches the stated goal, constraint, and moment in the project life cycle.

## How it works in practice

Plan quality for the dashboard by stakeholder requirements, process selection, tools, and gate evidence.

1. Collect quality requirements per stakeholder group with source, standard, measure, and acceptance point.
2. Map each requirement to prevention and detection processes with stage costs considered.
3. Select tools per failure mode and record the decision each tool output must inform.
4. Build gate evidence into the release process: reviews closed, reconstruction tests, calibration sign offs.
5. Run the flag convention review and audit reconstruction test on the current build and log findings.
6. Reissue to hospitals with gate evidence linked to the release version for acceptance.

```text
quality plan gate evidence (extract)
flag convention: design review signed, 2 colour faults fixed before build
audit trail: reconstruction test 40 of 40 amendments traced, evidence linked release 2.1
calibration: gate record per instrument, release blocked until complete
turnaround: control chart by hour, variance traced to night shift staffing
acceptance: hospitals accept release with evidence pack
```

The gate evidence shows quality executed during build rather than asserted after it. The flag review caught the colour convention at design stage, where correction cost hours instead of a hospital rejection. Reconstruction testing proves the audit requirement with a count, not an opinion. Linking evidence to release 2.1 lets a later hospital query be answered against the exact build that produced the disputed result.

| Requirement | Process | Gate evidence |
|---|---|---|
| Flag convention | Design review | Signed review, faults closed |
| Audit trail | Reconstruction test | 40 of 40 traced |
| Calibration | Release gate | Sign off per instrument |

## Common pitfalls

- **Quality as final testing.** Defects detectable at design become hospital rejections at maximum cost.
- **Blended quality goals.** One satisfaction wish hides the per stakeholder criteria that actually fail acceptance.
- **Tool selection by fashion.** Charts without a failure mode or decision in mind become filing exercises.
- **Evidence promised later.** Gate claims without dated records linking build versions collapse under first query.
- **Reviews without closure.** Findings recorded and ignored teach teams that quality gates are theatre.

## Exam focus

- Gather quality requirements per stakeholder with standards and measurable criteria.
- Plan prevention and detection processes matched to defect cost by stage.
- Select tools per failure mode, each tied to a decision its output informs.
- Execute with dated gate evidence linked to the release version approved.

## Summary

- Quality requirements come from each stakeholder separately: keep the named owner, the current evidence, and the next review point together in one record.
- Quality is planned into processes, not tested in at the end: keep the named owner, the current evidence, and the next review point together in one record.
- Tools and techniques match the failure mode: keep the named owner, the current evidence, and the next review point together in one record.
- Executing the plan produces evidence at gates: keep the named owner, the current evidence, and the next review point together in one record.
- Work the quality plan and gate evidence pack in a fixed order: observe, decide with the right people, record, then verify with a fresh read.
- Choose the option that protects the project objective and the people who must use the result, not the option that merely looks active.
