---
id: cgrc-l-7.2
exam: isc2-cgrc
exam_version: "exam outline effective June 15, 2024"
objective_ids: [cgrc-7.2]
lang: en
title: "Ongoing compliance activities: monitoring, reviews and requirement upkeep"
summary: "Monitoring earns value when thresholds trigger action. Reviews must test outcomes, not attendance. Obligation upkeep keeps duties current over the period. Training follows sampled failures and improves execution. Ongoing findings feed the same corrective tracking as audits."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/137/final
    title: "SP 800-137, Information Security Continuous Monitoring (NIST)"
    checked: 2026-12-10
    expect: ["continuous monitoring"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["controls"]
  - url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
    title: "SP 800-37 Rev. 2, Risk Management Framework for Information Systems and Organizations (NIST)"
    checked: 2026-12-10
    expect: ["risk management framework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Eighteen months into a three year authorization, a logistics platform reviews its compliance posture. Monitoring dashboards exist but nobody reviews two of them. A regulation changed last year without entering the obligation register. Training records show completion, while interviews reveal staff bypassing a new approval workflow. Leadership asks what ongoing activities keep the authorization meaningful, and which are currently theater. The review must connect monitoring, reviews and upkeep to decisions and corrective action.
:::

## What you need to know

### Continuous monitoring must trigger action

Monitoring collects control status, vulnerability, incident and change signals over time. Value appears only when thresholds route signals to owners with corrective duties. Dashboards nobody reviews are storage, not monitoring. Mature programs define review cadence, responsible roles, action thresholds and escalation paths per signal type, then evidence decisions taken. Assessors test the loop from signal to action, not the existence of a dashboard screenshot.

### Periodic reviews prove controls still operate

Scheduled reviews of access, logging, configuration and recovery duties demonstrate operating effectiveness between assessments. Review scope follows risk and cadence policies, with findings entering corrective tracking. A review that checks attendance or ticket existence without testing outcomes produces theater. Effectiveness reviews sample the work itself: approvals quality, log review actions, restore results. Programs learn the difference when assessments repeat findings their own reviews missed.

### Obligation upkeep keeps the duty set current

Law, contract, standards and customer requirements change throughout an authorization period. Obligation registers need owners who watch effective dates, contract renewals and framework revisions, then route changes into applicability reviews. The logistics regulation that never entered the register shows the failure: monitoring operated on duties nobody maintained. Requirement upkeep is compliance activity, with the same ownership and evidence discipline as technical controls.

### Training and awareness sustain human controls

Role based training, refreshers after incidents and workflow coaching keep approval, handling and escalation duties executable. Completion records alone prove attendance. Competence shows in sampled work quality and interview explanations. Ongoing compliance programs tie training needs to findings: repeat approval errors trigger targeted coaching and workflow fixes, not generic awareness campaigns. Human control evidence improves when training follows observed failures.

### Theater detection in ongoing compliance

Theater reveals itself in artifacts without decisions. Monitoring dashboards complete with charts and no threshold breaches acted on. Reviews held on schedule with attendance recorded and outcomes unsampled. Training at one hundred percent completion beside repeated approval errors in live tickets. Obligation registers unchanged through a regulatory amendment. Each artifact performs compliance while the underlying duties decay, and assessors are trained to notice the gap between performance and evidence.

Outcome sampling converts activities into evidence. Access reviews should sample approval quality, not ticket counts. Log reviews should sample actions taken on alerts, not login records. Training should connect to observed work errors and incident lessons. Programs that sample outcomes find their own failures first, which is the entire economic case for internal review. Failures found internally enter corrective tracking at internal prices.

Obligation upkeep needs a named watcher with sources. Regulatory gazettes, contract renewals, customer requirement letters and framework revisions each feed the register through an owner who routes changes into applicability reviews. Watch duties fail when assigned to a team mailbox. They succeed with a person, a cadence and a log an assessor can inspect. The missed regulation in the scenario was an ownership failure before it was a knowledge failure.

Objective 7.2 decision pattern: sustain compliance through monitoring loops with owners, cadences and action thresholds, periodic reviews that sample outcomes instead of counting activity, obligation upkeep against legal and contract change, and training tied to observed work quality. Dashboards nobody reviews, attendance treated as competence and findings that never enter corrective tracking are theater symptoms. Report ongoing health with aging items to system owners monthly.

Two traps recur in ongoing compliance stems. The first counts activities such as dashboards produced or training delivered as proof controls operate. The second collects monitoring data with no owner, threshold or corrective path. Answers that sample outcomes, maintain obligation registers against legal change and route threshold breaches to named owners convert activity into evidence assessors can sample. Leadership reporting built around breaches, outcome samples and aged items turns ongoing spending into governance instead of filing.

## How it works in practice

Rebuild ongoing compliance as reviewed signals, effective reviews and maintained obligations.

1. Assign an owner, cadence and action threshold to every monitoring signal.
2. Redesign periodic reviews to test outcomes, with findings into corrective tracking.
3. Assign obligation register ownership with regulatory and contract watch duties.
4. Link training needs to sampled work failures and incident lessons.
5. Report ongoing compliance health monthly with aging items to the system owner.

```text
ONGOING COMPLIANCE REGISTER (excerpt)
Signal: Log review completion, owner SOC lead, weekly review, threshold 2 missed weeks
Review: Access recertification quarterly, outcome sampled, findings to tracker
Obligation watch: Privacy regulation update owner CPT lead, impact review scheduled
Training link: Approval errors in sampled tickets, coaching wave for supervisors
Escalation: Any threshold breach or expired review to system owner monthly
```

Rebuild ongoing activities around decisions. Assign owners, cadences and thresholds to monitoring, redesign reviews around outcome samples, staff obligation watching with a named owner, link training to sampled errors, and report health with aging to the system owner. Each activity gains a decision it feeds.

### Comparison

| Activity | Decision it feeds | Theater symptom |
| --- | --- | --- |
| Monitoring | Corrective action on threshold breach | Dashboard nobody reviews |
| Periodic review | Effectiveness judgment | Attendance counted as proof |
| Obligation upkeep | Updated duty set and baselines | Regulation changes unregistered |
| Training | Competent execution | Completion without sampled quality |

The theater table names the symptom per activity. Exam stems that describe completed activities beside unchanged outcomes are asking you to redesign the activity around sampling and thresholds. Choose the option that connects signal to action with evidence.

Ongoing compliance reporting to leadership should compress to decisions, not activity counts. Which thresholds breached, which reviews sampled outcomes poorly, which obligations changed and which corrective items aged beyond tolerance are the four questions leadership can act on. Monthly packs built around those questions convert monitoring expenditure into governance. Packs that list completed training sessions and dashboard screenshots convert the same expenditure into filing.

## Follow the signal through action and review

An ongoing compliance activity should produce a decision trail, not just a recurring calendar event. For the logistics platform, select a monitoring signal such as overdue privileged access reviews and identify the threshold, accountable role, escalation route, and record that proves action. A dashboard tile that turns amber is not an outcome. The reviewer should be able to trace the signal to an investigation, a disposition, and a corrective action when needed. If no one owns the threshold, assign an owner before expanding the dashboard; more data without responsibility increases noise rather than assurance.

A rise in overdue reviews may mean that managers are failing to complete them, or it may reflect a changed reporting rule that now includes contractor accounts. Compare the population, due-date logic, completion evidence, and exception handling across periods. Sample actual reviews to see whether access was examined and inappropriate access removed. If the reporting definition changed, document the break in trend and compare equivalent populations. If overdue records are real and sampled approvals are superficial, raise a control issue and track correction. Do not infer success from a high completion percentage when the underlying review may be a click-through exercise.

Obligation upkeep needs an owner and a repeatable intake path. A contract renewal, regulator notice, or revised internal policy can change what the program must demonstrate. Record the source, effective date, affected services, applicability decision, responsible control owner, and evidence impact. A legal team’s bulletin does not automatically tell operations which system or contract clause is affected. Conversely, technical teams should not make legal applicability decisions without the designated authority. A documented handoff lets subject matter owners assess the change and keeps the obligation register tied to actual duties.

Training completion is an input, not evidence that staff can perform a process. In the logistics scenario, employees completed a course but bypassed the new approval workflow. Investigate whether the workflow is hard to access, unclear, too slow for the job, or poorly reinforced by supervisors. Review tickets and interview a sample of users. Then adjust the procedure or training based on the observed cause, and verify later work. If the system design creates a routine bypass, repeating the same course is unlikely to correct the underlying issue. Record the change and measure whether behavior improves.

Periodic reviews should be risk based and should test results. A backup review can sample restore evidence, not merely confirm that jobs ran. An access review can compare approved roles with actual assignments, not just check that a manager signed. A control review should define sample selection, evidence retention, exception criteria, and corrective follow-up. When findings recur, assess whether prior actions addressed the process or only one instance. Route ongoing monitoring findings into shared corrective tracking so the same underlying problem is not split across separate registers or forgotten after the review meeting.

:::predict Monthly review evidence: access review completion rose from 84% to 97% after contractor accounts were added to the report; a sample shows 6 of 20 reviews contain no access decision, and users say the approval screen is unavailable during dispatch shifts. What should the compliance owner conclude and do?
Treat the raw percentage as noncomparable because the population changed, investigate the six non-substantive reviews and screen availability, assign corrective actions to the workflow and review process, and later sample decisions across equivalent populations. Completion alone does not demonstrate effective review.
:::

:::warning Common pitfalls
- Collecting monitoring data with no owner, cadence or threshold.
- Reviews that count activity instead of testing outcomes.
- Obligation registers nobody watches for legal or contract change.
- Training completion treated as competence proof.
- Findings from ongoing activities never entering corrective tracking.
:::

:::exam-lens Exam focus
- Operate monitoring as signal, review, threshold and action loops.
- Prove control effectiveness through outcome sampling reviews.
- Maintain obligation registers against legal and contract change.
- Tie training to observed work quality and repeat findings.
:::

## Summary

- Monitoring earns value when thresholds trigger action.
- Reviews must test outcomes, not attendance.
- Obligation upkeep keeps duties current over the period.
- Training follows sampled failures and improves execution.
- Ongoing findings feed the same corrective tracking as audits.
