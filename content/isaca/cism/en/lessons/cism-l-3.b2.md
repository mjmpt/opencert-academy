---
id: cism-l-3.b2
exam: cism
exam_version: "exam content outline effective 2026-11-03"
lang: en
objective_ids: [cism-3b2]
title: Test whether controls are designed and operating as intended
summary: "Scope control tests, interpret evidence, and follow findings through verified correction."
scenario: "A firewall change ticket was approved and marked complete. The service owner has not confirmed the deployed rule, and support staff report that a required partner connection stopped working."
sources:
  - url: https://www.isaca.org/credentialing/cism/cism-exam-content-outline
    title: "CISM Exam Content Outline"
    checked: 2026-12-31
    expect: ["information security control testing and evaluation"]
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

## Test the control objective, not the paperwork

Control testing provides evidence about whether a safeguard is suitably designed and operates in practice. Approval records are important, but they do not prove that the deployed configuration matches the decision or that the control achieves its objective. A test needs a defined scope, method, period, and criterion.

The firewall change was approved and the ticket was closed. Those facts show workflow activity. The partner connection failure suggests the implementation may not meet the service need. The tester should compare the approved rule, deployed configuration, required traffic, and observed behavior. The result could be an implementation error, an incorrect design, a test gap, or an approved restriction that the service owner did not anticipate.

Start by describing what the control should do. For this change, the objective may be to allow a specific partner service while blocking other paths. Identify the source, destination, protocol, owner, and business purpose. Then determine what evidence can show both intended access and restriction of unapproved traffic.

## Separate design and operating effectiveness

Design effectiveness asks whether the control, if implemented as described, can address the risk. Operating effectiveness asks whether the control was implemented and consistently performed over the relevant period. A control can pass one test and fail the other.

A firewall rule may be well designed but deployed to the wrong interface. It may be configured correctly but changed later without approval. It may function as intended but fail to cover a secondary path. Define which question the test answers. Do not report “control effective” when only one configuration sample was reviewed.

Scope the test to the service, environment, users, time period, and relevant control instances. If the population is large, document sampling method and limits. Include changes, exceptions, and failed transactions where they matter. A single successful test may demonstrate a possible path but not consistent operation.

| Test step | Example evidence | Common limitation |
| --- | --- | --- |
| Confirm requirement | Approved rule intent and service need | Approval may be based on incomplete requirements |
| Inspect implementation | Current configuration from the deployed device | Snapshot may not show historical operation |
| Exercise behavior | Successful partner transaction and blocked unapproved path | Test environment may differ from production |
| Review change history | Logs and tickets for the period | Records may omit out-of-band changes |
| Verify correction | Retest after remediation | Ticket closure is not a retest |

## Choose a reliable method

Testing can include inspection, observation, inquiry, reperformance, configuration analysis, and transaction tracing. Use a method suited to the objective. Asking an operator whether a control works is inquiry. It may be useful, but independent evidence can strengthen the conclusion. If access limits prevent inspection, report the limitation rather than assuming success or failure.

For the partner connection, gather the approved requirement, current rule, deployment history, and service logs. Confirm that the test uses the right environment and identifies the expected traffic. Reperform a representative transaction with the service owner. Check that traffic outside the approved purpose remains blocked. Avoid broad changes during evidence collection.

Preserve evidence integrity. Record who collected it, when, from which system, and how it relates to the test. Protect sensitive configurations and logs. If a screenshot is used, include enough context to identify the source and time. A cropped image without provenance may not support a finding.

## Interpret results proportionately

A test result should state evidence, conclusion, scope, limitations, and follow-up. If the partner connection is blocked, the control may be overly restrictive or misconfigured. If an unapproved path is allowed, the control may not meet its security objective. If a system is unavailable during testing, the result may be inconclusive. Use a finding category that reflects what was established.

Avoid turning every test exception into a high risk. Determine the affected service, data, duration, existing safeguards, and exploitability or business impact. Also avoid downplaying repeated deviations. A low-risk issue in isolation may reveal a systemic change process failure.

Discuss findings with the control owner and risk owner. The operator can explain technical context. The risk owner decides treatment within authority. The tester should preserve independence in the conclusion. A disagreement should be resolved through evidence and documented review, not by changing a result to satisfy a project deadline.

## Track corrective action to evidence

A finding needs a named owner, due date, remediation plan, and interim safeguard where appropriate. Define what evidence will demonstrate correction. A ticket marked done is not sufficient if the control still fails. Retest the affected path and verify the intended business function.

If a finding cannot be corrected on time, the owner should assess remaining risk and request a decision. A time-limited exception may be appropriate under governance rules. It should include rationale, safeguards, approval, and a review trigger. The test record should link to that decision.

Analyze recurring issues. Several firewall findings may indicate weak change design, poor inventory, or unclear ownership. Address the shared cause instead of closing each ticket independently. Management reporting should show open high-impact findings, age, failed retests, and unresolved dependencies.

## Plan a balanced testing program

A testing plan should cover controls based on risk, change, past performance, and required assurance. It should include control types and service boundaries. Tests can be scheduled, event-driven, or both. Major changes, incidents, new providers, or repeated failures can prompt additional testing.

Coordinate testing with operations to avoid disrupting critical services. Define safe windows and rollback plans. Independence and access should be sufficient for credible evidence. If the control owner performs a self-check, a separate review may still be needed for sensitive controls.

Use results to improve design, operation, and training. A test that repeatedly finds the same issue may show that the control is not practical. If operators must bypass the control to meet service needs, revisit the design with the business owner instead of treating every bypass as individual misconduct.

## Apply the exam lens

When asked how to evaluate a control, define the objective and scope, obtain evidence, distinguish design from operation, and interpret the result with limitations. Confirm remediation through retesting. Keep the assessor, operator, and risk owner roles clear.

The best response is evidence-based and proportionate. It does not confuse approval with operation, a successful test with full coverage, or ticket closure with correction. It connects a finding to an owner and a business risk decision.

:::brief Rule verification
The team compares the approved rule with production configuration and partner transaction logs. It finds that the rule was applied to the wrong interface. Operations corrects the implementation, and an independent reviewer tests both required and prohibited traffic before closing the finding.
:::

## Protect test independence

The control owner can explain design and provide evidence, but the tester should make an evidence-based conclusion. For sensitive controls, use a reviewer who is not responsible for the implementation where practical. Define test access in advance and protect production data. If a tester needs additional permissions, scope them to the task, log use, and remove them afterward. This reduces the chance that evidence collection changes the control being evaluated or exposes unrelated information.
