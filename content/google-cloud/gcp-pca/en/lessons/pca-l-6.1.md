---
id: pca-l-6.1
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-6.1]
lang: en
title: "The operational excellence pillar of the Well-Architected Framework"
summary: "The principles and recommendations of operational excellence on Google Cloud: operational readiness, incident and problem management, automation and infrastructure as code, observability and SLOs, continuous improvement and cloud operations culture."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/framework/operational-excellence
    title: "Well-Architected Framework: operational excellence pillar"
    checked: 2026-11-24
    expect: ["operational excellence"]
  - url: https://cloud.google.com/stackdriver/docs/solutions/slo-monitoring
    title: "SLO monitoring (Google Cloud)"
    checked: 2026-11-24
    expect: ["slo"]
  - url: https://cloud.google.com/monitoring/docs/monitoring-overview
    title: "Cloud Monitoring overview"
    checked: 2026-11-24
    expect: ["cloud monitoring"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ops team aligns on-call runbooks with the Well-Architected framework
An online learning company has moved everything to Google Cloud and the platform works, but operations feel chaotic: releases happen late at night by hand, on-call engineers are woken by dozens of alerts a week, the same incidents repeat, and nobody can say whether reliability is improving. The VP of engineering asks the architect to apply the operational excellence pillar of the Well-Architected Framework and turn operations into a predictable, improving practice.
:::

## Apply operational excellence principles: automation, SLOs, and toil reduction

### What operational excellence means

The operational excellence pillar helps you run workloads efficiently on Google Cloud. Its principles, in our own summary, are:

- **Ensure operational readiness and performance with CloudOps**: define SLOs, prepare runbooks, train teams and check readiness before launch.
- **Manage incidents and problems**: clear processes for detecting, responding, communicating and learning, with blameless postmortems and problem management to remove root causes.
- **Manage and optimize cloud resources**: right-size, use autoscaling, apply cost and capacity management.
- **Automate and manage change**: infrastructure as code, CI/CD, policy as code and controlled rollouts so changes are safe and repeatable.
- **Continuously improve and innovate**: learn from incidents and metrics, run experiments, and invest in reducing toil.

### Operational readiness

Before a service goes live, check: SLOs defined and monitored, alerts tied to SLOs, dashboards for the main user flows, runbooks for likely failures, on-call rotation and escalation paths, capacity and quota checks, backup and restore tested, security review done, and a rollback plan. A **production readiness review** with a checklist makes this routine.

### SLOs, SLIs and error budgets

- A **service level indicator (SLI)** measures something users care about: share of successful requests, share of requests faster than 300 ms.
- A **service level objective (SLO)** is a target for the SLI over a window: 99.9 percent successful over 28 days.
- The **error budget** is what the SLO allows to fail: 0.1 percent of requests. If the budget is being spent fast, slow down releases and focus on reliability; if there is budget left, the team can release faster.
- Cloud Monitoring supports SLO definitions and **burn-rate alerts** that page when the budget is being consumed too quickly.

### Toil and automation

**Toil** is manual, repetitive, automatable work that grows with the service (restarting stuck jobs, manually rotating certificates, copying configuration). Measure it and automate it: autohealing, scheduled jobs, pipelines, managed services. Engineers then spend time on improvements instead of keeping the lights on.

### Continuous improvement

Review operations regularly: SLO attainment, incident trends, alert noise (alerts per week, percentage actionable), toil hours, deployment metrics. Track postmortem actions to completion. Small improvements every month compound.

### Operational readiness checklist

A practical checklist for every new service before launch:

- SLOs defined for its main user flows, with dashboards and burn-rate alerts.
- Runbooks for the top five expected alerts, with first checks and mitigation steps.
- An owning team and an on-call rotation with escalation paths.
- Capacity tested at the expected peak plus a margin, and quotas checked.
- Backups configured and one restore tested; DR approach documented.
- Deployment through the standard pipeline with canary and rollback tested.
- Logging, tracing and error reporting working, with trace IDs in logs.
- Security review done: IAM, secrets, network exposure, data classification.
- Cost labels and a budget alert in place.

Run the checklist as a short meeting with the service team, the platform team and security. Items that are not ready become launch blockers or accepted risks with an owner and a date. Repeat a lighter version after major changes.

## Replace repetitive manual ops tasks with self-healing systems

The architect's operational excellence program:

1. **SLOs** for the four main user flows (sign in, watch a lesson, submit a quiz, pay), each with an availability and a latency SLI, measured at the load balancer.
2. **Alerting**: page only on fast SLO burn (for example 2 percent of the monthly budget in an hour); slow burn creates a ticket; other alerts move to dashboards. Pages drop from 40 to 6 per week.
3. **Automation**: all releases through Cloud Deploy with canaries during working hours; certificate management moved to Google-managed certificates; stuck batch jobs restarted by retries and dead-letter handling instead of people.
4. **Incident process**: severity levels, incident commander role, status page updates, blameless postmortems within five working days, actions tracked in the backlog.
5. **Readiness reviews** for new services, with a checklist in the repository.
6. **Monthly operations review**: SLO attainment, incidents, toil, cost, with three improvement items chosen each month.

An SLO burn-rate alert policy (simplified):

```yaml
displayName: "watch-lesson availability fast burn"
conditions:
- displayName: "Burn rate > 14.4 over 1h"
  conditionThreshold:
    filter: select_slo_burn_rate("projects/learn-prod/services/watch-lesson/serviceLevelObjectives/avail-999", "3600s")
    comparison: COMPARISON_GT
    thresholdValue: 14.4
    duration: 0s
notificationChannels: ["projects/learn-prod/notificationChannels/oncall-pager"]
```

After a quarter, repeated incidents fall by half and releases move from midnight to 14:00.

### Error budget policy

Agree in writing what happens when an SLO is at risk, before it happens: when more than half of the monthly error budget is spent in the first week, new feature releases pause for that service until reliability work brings the burn rate down; when the budget is exhausted, only fixes and reliability changes ship. Product and engineering leaders sign the policy together, which turns reliability from an argument into a shared rule.

Every paging alert should link directly to an actionable runbook and represent genuine user impact; convert informational checks into dashboard metrics or tickets.

:::predict In Site Reliability Engineering (SRE), what is 'toil' and why should teams cap it?
Toil is repetitive, manual, automatable operational work that grows linearly with traffic; capping it preserves engineering time for long-term improvements.
:::

:::warning Avoid letting alert fatigue bury critical production pages in noise
- **Alerting on every metric.** Engineers stop responding. Alert on SLO burn and user-facing symptoms.
- **SLOs nobody uses.** Numbers on a dashboard change nothing. Tie them to release decisions with an error budget policy.
- **Manual releases at night.** Tired people make mistakes. Automate and release in working hours with canaries.
- **Postmortem actions never finished.** Incidents repeat. Track actions with owners and dates.
- **Ignoring toil.** It grows until the team has no time to improve. Measure and automate it.
- **Launching without readiness checks.** Gaps appear in production. Use a readiness review.

- **Readiness reviews treated as paperwork.** Teams tick boxes without checking. Test the items: restore a backup, trigger an alert, run a rollback.
:::

:::exam-lens Embed automation, clear runbooks, and continuous learning in ops
- Explain the principles of the operational excellence pillar.
- Define SLIs, SLOs and error budgets, and use burn-rate alerts.
- Plan operational readiness, incident and problem management.
- Reduce toil with automation and drive continuous improvement.

Key takeaways:

- Operational excellence means predictable, efficient, improving operations.
- SLOs and error budgets connect reliability to release decisions.
- Readiness reviews, runbooks and on-call processes prepare teams for production.
- Automation removes toil and makes change safe.
- Regular reviews and tracked postmortem actions keep improving the service.
- Use a readiness checklist before every launch and test its items rather than ticking them.
:::
