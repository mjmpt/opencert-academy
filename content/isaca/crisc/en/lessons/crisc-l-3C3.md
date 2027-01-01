---
id: crisc-l-3C3
exam: crisc
exam_version: "exam content outline effective 2025-11-03"
lang: en
objective_ids: [crisc-3C3]
title: "KRIs, KCIs, and KPIs: measures that trigger a decision"
summary: "Explains how to tell risk indicators, control indicators, and performance measures apart, how to design leading indicators with thresholds tied to tolerance, and how to connect each measure to a response."
sources:
  - url: https://www.isaca.org/credentialing/crisc/crisc-exam-content-outline
    title: "CRISC Exam Content Outline"
    checked: 2027-01-01
    expect: ["risk and control metrics (e.g., kris, kcis, kpis)"]
  - url: https://csrc.nist.gov/glossary/term/key_risk_indicator
    title: "NIST Glossary: key risk indicator"
    checked: 2027-01-01
    expect:
      - "a metric used to measure risk"
  - url: https://csrc.nist.gov/pubs/sp/800/137/final
    title: "NIST SP 800-137, Information Security Continuous Monitoring"
    checked: 2027-01-01
    expect:
      - "ongoing assurance that planned and implemented security controls are aligned with organizational risk tolerance"
  - url: https://www.isaca.org/resources/glossary
    title: "ISACA Glossary"
    checked: 2027-01-01
    expect:
      - "key risk indicator (kri) a subset of risk indicators that are highly relevant and possess a high probability of predicting or indicating important risk"
      - "key control indicator (kci) a measure of the effectiveness of controls to indicate a failure or weakness which may result in the increased likelihood or impact of risk events"
      - "key performance indicator (kpi) a type of performance measurement"
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
origin: ai-draft
---

:::brief Aster Bio's dashboard of green

Aster Bio's risk committee reviews a monthly dashboard with 140 indicators, almost all green. Two weeks after the March meeting, a ransomware incident encrypts a laboratory information system for four days. The post-incident review finds that the intrusion began through an unpatched remote access service and that the patch backlog for internet-facing hosts had been growing for five months. The metric that would have shown the growth existed in an operational report but was never presented to the committee. The chief risk officer asks for a review of how the organization selects and reports risk and control metrics.

:::

## Three questions, three kinds of measure

A risk and control metrics program fails in a predictable way: it measures everything and reports a wall of green. The fix is to separate the questions the measures answer.

The ISACA glossary defines a key risk indicator as a narrow selection of risk measures that matter greatly and are very likely to signal or forecast significant risk. NIST defines a key risk indicator more briefly as a metric used to measure risk. A key control indicator gauges how well a control is working and flags a breakdown or weakness that could raise the likelihood or impact of a risk event. A key performance indicator is a type of performance measurement.

Those definitions map to three different questions. The table below shows the difference.

| Measure | Question it answers | Example | Typical owner | Action when threshold is crossed |
|---|---|---|---|---|
| KRI | Is the likelihood or impact of a risk changing? | Growth in unpatched internet-facing hosts | Risk owner | Reassess risk, consider treatment |
| KCI | Is a control failing or weakening? | Percentage of access reviews completed on time | Control owner | Fix the control, test it |
| KPI | Is the process or service performing? | Service uptime, ticket resolution time | Process owner | Manage performance |

The same number can appear in more than one column with different meanings. A rising count of phishing reports might be a KPI for the service desk and a KRI for the social engineering risk. What matters is that the label states the question being answered and the action the measure triggers.

## Leading and lagging indicators

A leading indicator moves before the risk event. A lagging indicator records what already happened. Most organizations report lagging indicators because they are easy to collect: incidents, losses, audit findings, and breaches. They are useful for confirming a trend, but they arrive too late to change it.

A KRI should be leading where possible. Patch backlog, failed login rates, open critical vulnerabilities, expired vendor attestations, and exceptions to access review all move before an incident. The test is not whether the number is easy to collect. The test is whether a change in the number gives the risk owner time to act.

NIST SP 800-137 describes continuous monitoring as giving lasting confidence that the security controls an organization planned and built still match its risk tolerance. A good indicator set gives that assurance continuously, not once a year. If the only evidence that a risk is under control is an annual audit, the organization is managing by lagging indicator.

## Designing a KRI that earns its name

A KRI is not any metric with the word risk in front of it. It should pass five tests.

1. It links to a specific risk scenario, not to a general concern. Unpatched remote access leads to ransomware is a scenario; cyber risk is rising is not.
2. It measures a driver of likelihood or impact, such as exposure, control weakness, threat activity, or concentration.
3. It is measurable from a reliable source at a stated frequency, with a named owner.
4. It has a threshold tied to the risk appetite or tolerance, so a breach means something.
5. It triggers a defined response, such as a review, an escalation, or a treatment decision.

A metric that fails the fifth test is decoration. If a red indicator produces no meeting, no decision, and no owner action, the committee learns to ignore red.

## Thresholds, appetite, and the response

Thresholds convert a number into a decision. A threshold should come from the risk appetite and tolerance the organization has set, not from last year's average. If the risk owner has said that no more than 5 percent of internet-facing hosts may be unpatched, that limit is the tolerance. The red line sits just above it, and the amber zone below it gives time to act. A reading of exactly 5 percent meets the limit and is not a breach; the control owner still confirms the figure before the committee treats the reading as healthy.

Threshold design has four practical rules:

- Use two levels, amber and red, so the organization can act before the limit is crossed.
- Define the response for each level, including who is notified and by when.
- Review the threshold when the risk or the environment changes, not when the metric is inconvenient.
- Say whether red marks a breach or an early warning. In the table below, amber is the early warning and red is the breach.

A common failure is to set the threshold just above the current value so the indicator stays green. That turns the metric into a description of the status quo. The threshold should express what the organization is willing to tolerate, and the current value should be reported against it honestly.

:::warning When every indicator is green

A dashboard where nothing is ever amber or red is not evidence of a healthy risk profile. It is evidence that the thresholds are set wrong, the data is stale, or the indicators do not measure the risks that matter. Ask the control owners to show one indicator that moved from green to amber in the last quarter and what decision followed. If no example exists, recalibrate the set before the next committee meeting.

:::

## KCIs: measuring control health

A KCI tells the control owner whether a control is weakening. It is not a test result, though test results feed it. A KCI is a recurring measure that shows drift before a test finds a failure.

Useful KCIs for common controls include:

- Percentage of access reviews completed by the due date.
- Age of the oldest open critical patch on an internet-facing host.
- Percentage of backups restored successfully in the last test cycle.
- Number of exceptions to the change approval process.
- Time from account termination to access removal.

Each of these measures a control's operating condition. A KCI that rises tells the control owner to investigate before the next assessment. When the KCI is paired with a KRI, the risk owner sees both the exposure and the health of the safeguard.

## Worked example: cutting Aster Bio's 140 metrics to 10

The risk team starts from the top five risk scenarios and works backward. For each scenario, it selects one or two leading KRIs and one KCI, then defines the threshold and the response.

| Risk scenario | KRI | KCI | Threshold and response |
|---|---|---|---|
| Ransomware through unpatched remote access | Unpatched internet-facing hosts | Patch completed within policy window | Amber from 3 percent through 5 percent, inclusive: control owner validates and plans; red above 5 percent: freeze new remote access changes and escalate to risk owner |
| Vendor data breach | Vendors without current security attestation | Vendor reviews completed on schedule | Amber at 10 percent overdue: vendor manager contacts; red at 20 percent: risk review |
| Privileged access misuse | Privileged accounts without recent review | Access review completion rate | Red at any account overdue 30 days: suspend access and notify control owner |
| Backup loss | Failed restore tests in the last cycle | Backup job success rate | Red at any failed restore: incident review and re-test within 10 days |
| Regulatory reporting error | Late or corrected regulatory submissions | Reconciliation exceptions | Amber at two exceptions: quality review; red at five: escalation |

The first row tests the boundary. Amber applies from 3 percent through 5 percent, including exactly 5 percent. At 5 percent the stated maximum is met, so amber is an early warning, not a breach. A reading above 5 percent is red and breaches the limit. A green reading warrants validation of the count and the threshold before the committee relies on it; green alone proves neither health nor a defect.

The team retires 130 metrics that answer no decision question. Some remain as operational KPIs for service teams; they leave the risk committee pack. The committee now reviews 10 measures with named owners, thresholds, and defined responses. At the next meeting, the unpatched host indicator is amber and the committee funds a remediation sprint. The incident that prompted the review does not repeat in the following year.

:::exam-lens Choosing metrics that show risk and control health

The right metric answers a specific question: whether risk is changing for the risk owner or whether a control is weakening for the control owner. A scenario may describe a KPI presented as a KRI, a KCI that measures activity rather than control health, a threshold set above the current value, or a dashboard with no response attached. The practical calls are matching the measure to the question, linking it to a risk scenario, setting thresholds from appetite and tolerance, and defining the action a breach triggers. Common confusions include treating any metric as a KRI, treating a control test result as a KCI, treating a performance measure such as uptime as a predictor of risk, and assuming a green dashboard means the risk is low.

:::

## Back to Aster Bio's committee

The chief risk officer presents the new set with one rule: every indicator on the page must have an owner, a threshold, and a response. The committee stops asking why everything is green and starts asking which indicators moved and what was decided.

Objective 3C3 asks you to distinguish risk indicators from control indicators and performance measures, to select measures that predict or reveal important risk, and to connect each one to a threshold and an action. A metric set is working when a number changes and someone does something about it.
