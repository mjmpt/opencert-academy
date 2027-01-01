---
id: crisc-l-3B3
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-3B3]
title: "Control testing: evidence that survives a second review"
summary: "Shows how to choose control testing methods, define the population and period, separate design from operating effectiveness, and analyze exceptions so that the conclusion can be repeated by another reviewer."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["control testing methodologies"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
    title: "NIST SP 800-53A Rev. 5, Assessing Security and Privacy Controls"
    checked: 2027-01-01
    expect:
      - "methodology and set of procedures for conducting assessments of security and privacy controls"
      - "assessment procedures, executed at various phases of the system development life cycle"
      - "analyzing assessment results"
  - url: https://csrc.nist.gov/pubs/sp/800/115/final
    title: "NIST SP 800-115, Technical Guide to Information Security Testing and Assessment"
    checked: 2027-01-01
    expect:
      - "planning and conducting technical information security tests and examinations, analyzing findings, and developing mitigation strategies"
      - "finding vulnerabilities in a system or network and verifying compliance with a policy or other requirements"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-01" }
  second: { by: "Hermes editorial review AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Halcyon Credit Union's wire approval test

Halcyon Credit Union's internal audit team tests the manual approval required for wire transfers above 50,000 dollars. The tester asks the operations supervisor whether approvals happen, receives a yes, and records the control as effective with no exceptions. Three months later an external review samples 25 wire files and finds six with no approval evidence. The audit committee asks the risk team to explain why the first test missed the gap and to define how control testing should be performed going forward.

:::

## What a control test has to establish

A control test answers two separate questions. Does the control, as designed, address the risk it was selected for? Did it operate that way across the period under review? NIST SP 800-53A provides a methodology and set of procedures for conducting assessments of security and privacy controls, and it notes that assessment procedures are executed at various phases of the system development life cycle. The phrase at various phases is practical: a control can be tested during design, before go-live, or during operation, and the evidence you need changes with the phase.

For Halcyon, the risk is unauthorized or fraudulent wire transfers. The control is approval by an authorized person before release. The first test established neither question. It confirmed that the supervisor knew the policy, which is useful context but not evidence that 25 transfers were approved. The second review found the opposite: a sample of actual files showed the control did not always operate.

A test conclusion should be able to survive a second reviewer. That means the workpaper states the population, the sample, the method, the evidence inspected, the exceptions found, and the judgment applied to the exceptions. If a reviewer cannot follow that path, the conclusion is an opinion rather than an audit result.

## Five ways to gather evidence

Testers have a small set of evidence methods. Each proves something different, and each has a limit.

| Method | What it shows | Main limitation |
|---|---|---|
| Inquiry | What people know or believe about the control | Depends on the person and does not prove operation |
| Observation | The control being performed at a point in time | Covers only the moment observed |
| Inspection | Whether a record, approval, or configuration exists | A record can exist without the control being effective |
| Reperformance | Whether the tester can reproduce the control result | Takes time and requires access to the same data |
| Data analysis | Patterns across the full population, such as missing approvals | Depends on complete and accurate data extracts |

Inquiry is the weakest method on its own. It is still useful at the start of a test because it helps the tester understand the process and identify where records live. The mistake is stopping there. A sound test combines methods: ask how the control works, observe one instance, inspect a sample of records, and reperform a step or analyze the full population for missing evidence.

NIST SP 800-115 addresses technical information security testing and assessment, including planning and conducting tests, analyzing findings, and developing mitigation strategies. Its methods, such as vulnerability scanning and penetration testing, produce technical evidence. They are not a substitute for testing an administrative control like wire approval. A penetration test may show whether an attacker can reach a system; it does not show whether a supervisor approved a transfer.

## Sampling: define the population before you pick items

Sampling is where many control tests lose their meaning. The tester must first define the population: every instance of the control during the period. For Halcyon's wire approval, the population is every wire above the threshold released during the review period, not every wire in the file room and not the ten files the supervisor keeps on the desk.

A complete population comes from a system report or ledger, not from a person's folder. The tester reconciles the population count to an independent source, such as the general ledger or the wire system total, to check that nothing was removed. Then the tester chooses a sample. The size should reflect the frequency of the control, the risk, and the acceptable exception rate. A control performed 52 times a year and a control performed 12,000 times a year need different approaches.

Two habits improve sample quality:

1. Spread the sample across the period instead of testing only the most recent month.
2. Include items from different operators, branches, or systems so the result is not one person's work.

If the test finds exceptions, the tester does not simply subtract them from the pass rate and move on. The tester investigates whether the exception is a one-time lapse, a design gap, or evidence that the control is not operating. A 4 percent exception rate on a high-impact control may be unacceptable even if the target is 5 percent, because the exceptions cluster around a specific branch or a specific type of transfer.

## Design effectiveness and operating effectiveness

Design effectiveness asks whether the control, if performed as described, would prevent or detect the risk within the stated tolerance. Operating effectiveness asks whether it was performed as described throughout the period. The two conclusions are separate, and a test should state both.

A design walkthrough is the usual way to test design. The tester follows one transaction from start to finish, confirms who performs each step, and checks that the control happens before the risk event. For Halcyon, a walkthrough would show whether approval occurs before the wire is released or after it has already gone out. A control that approves after release is detective at best, and the design may not match the risk treatment decision.

Operating effectiveness is tested through samples or data analysis. The sample must come from the period and from the full population. If the control depends on a system setting, the tester inspects the configuration and confirms who can change it. If the control depends on a person, the tester looks for evidence that the person performed it, not just that the person was trained.

## When the evidence does not fit the control

The external review's six missing approvals raised a further question: were the transfers approved in another system, such as an email or chat message, and the evidence was never filed? The tester checks. Two had email approvals that were never attached to the wire file, and four had no approval anywhere. The first two are evidence gaps; the last four are control failures. The distinction matters because the response differs. An evidence gap calls for a filing step and a clearer record location. A control failure calls for root cause analysis and a change to the process.

This is why NIST SP 800-53A includes guidance on analyzing assessment results. Analysis is not counting exceptions. It is deciding what the exceptions mean for the risk and what action follows.

:::predict A tester inspects 30 access review approvals and finds all 30 signed. The review is performed monthly by the same manager, and every sign-off has the same timestamp at 08:00 on the first day of the month. Is the control effective?

Not necessarily. The sample shows that signatures exist, not that a review happened. Identical timestamps across many records suggest a batch signature or an automated mark. The tester should observe a review, inspect the underlying access list and any removals, and compare the approvals to actual account changes. A signed record is evidence of a step only when the record is tied to the work it claims to approve.

:::

## Worked example: rebuilding Halcyon's wire approval test

The risk team rewrites the test in six steps.

1. Define the population as all wires above 50,000 dollars released from January through June, extracted from the wire system and reconciled to the general ledger.
2. Walk through one wire from request to release to confirm that approval occurs before release and to identify the record that proves it.
3. Select a sample spread across the six months, all three branches, and both wire operators.
4. Inspect each sampled file for an approval that names the approver, the date, and the amount, and compare the approval to the release time.
5. Reperform the approval check for two files by tracing the approval to the authorized approver list.
6. Analyze the full population for wires released without a matching approval record, and investigate every match failure before concluding.

The test finds four control failures and two evidence gaps. The control owner adds an automatic block in the wire system that prevents release without an approval code, and the operations team moves email approvals into the wire file. The next test can use data analysis across the full population instead of relying on a small sample.

:::exam-lens Applying a test method that produces evidence

A credible control test starts with choosing a method that produces evidence for the control being tested. A scenario may describe a test based only on inquiry, a sample drawn from the wrong population, a technical scan used as proof of an administrative control, or exceptions that were counted but never analyzed. The key calls are matching the method to the control, defining the population and period, separating design effectiveness from operating effectiveness, and judging what the exceptions mean. Common confusions include treating inquiry as sufficient evidence, treating a point-in-time observation as coverage of the whole period, treating a vulnerability scan as a control test, and treating a sample with no exceptions as proof that the control works across the population.

:::

## Back to Halcyon's audit committee

The committee receives the test methodology, the population reconciliation, the sample, the exception analysis, and the remediation plan. The original conclusion is withdrawn. The new conclusion states that the control was not operating effectively during the period, identifies the affected transfers, and shows the design change that will prevent a repeat.

The lesson is not that the first tester was careless. It is that a test built on a conversation cannot support a conclusion about operating effectiveness. A control test earns its name when it defines the population, gathers evidence from the period, and states what the exceptions mean. That standard is what objective 3B3 asks you to apply.

:::warning The sample that was chosen for convenience

If the sample comes from a folder the control owner prepared for you, the population is whatever the owner chose to keep. Ask for the raw system report and reconcile its count to an independent total before selecting items. A convenient sample can produce a clean result that says nothing about the population, and the gap usually surfaces in the next external review.

:::
