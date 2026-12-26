---
id: ghadmin-l-037
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-5.3
lang: en
title: Turn usage signals into an adoption review
summary: Compare adoption across a defined set of repositories using activity, workflow outcomes and feedback from
  owners.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/actions/how-tos/administer/view-metrics
  title: Viewing GitHub Actions metrics
  checked: '2026-12-13'
  expect:
  - metrics to monitor where your organization or repositories use GitHub Actions
- url: https://docs.github.com/en/enterprise-cloud@latest/organizations/collaborating-with-groups-in-organizations/viewing-github-actions-metrics-for-your-organization
  title: Viewing GitHub Actions metrics for your organization
  checked: '2026-12-13'
  expect:
  - identify opportunities for optimization
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A software company enabled GitHub Actions for 42 repositories after a migration. The platform lead sees uneven workflow activity and asks whether teams adopted the service or merely copied a starter workflow. The review must identify where support or policy changes could help without treating low activity as proof of poor engineering.
:::

## What you need to know

### Adoption is a pattern, not a single count

An activity measure describes what happened in a defined population and time window. It does not by itself explain why a team acted, whether the work was valuable, or whether the team should use more features. Start with a question such as “Which repositories have no successful workflow runs in the last 30 days?” rather than “Which teams are not adopting GitHub?” The first question names a measurable signal and a population. The second risks turning a metric into a judgment.

GitHub Actions organization metrics separate usage from performance. Usage metrics show minutes and activity by workflow, job, repository, runtime operating system, and runner type. Performance metrics include run time, queue time, and failures. These views answer related but different questions. A team can have high usage and poor reliability, or low usage and fast, dependable pipelines. Do not rank teams on one composite score unless you have defined and validated what the score means.

### Define the denominator and window

Before comparing repositories, write down the population, period, and exclusions. A repository with no runs in a week may be archived, newly created, or intentionally scheduled monthly. Compare like with like: production repositories with comparable release cadence, or teams that opted into the same rollout. For Actions metrics, choose a period in the dashboard and check the dates. The metrics use UTC days and exclude skipped runs and runs that use zero minutes. Custom ranges have documented limits, so a chart cannot be treated as an unlimited historical store.

A useful review records the baseline, a period after enablement, and any rollout event that could explain a change. For example, “active workflows increased from 18 to 27 after the build template was published” is a descriptive observation. “The template caused a 50 percent productivity improvement” is an unsupported causal claim without a separate study. A count of minutes is not a measure of developer productivity.

### Pair adoption with operational context

Usage signals show whether a capability is being exercised. Performance and workflow results show whether it is functioning acceptably. A jump in Actions minutes may reflect a new test matrix, repeated retries, a release week, or a legitimate growth in code. Inspect the specific workflow and job before proposing a change. Likewise, low minutes may reflect a workload that belongs in a different system, not a failure to adopt.

Permissions matter when delegating analysis. Organization owners and users with the organization Actions metrics permission can view organization-level data. A base repository role can view repository metrics. Grant the narrowest role needed for a routine review. Avoid sharing raw exports broadly if the audience only needs an aggregate trend; reports can expose repository names and operational patterns.

## How it works in practice

The administrator opens Insights, then Actions Usage Metrics, selects Last 30 days, and filters by repository and workflow. The organization metrics page supports these dimensions and offers CSV export. She records both usage and performance indicators, because minutes alone will not reveal whether the workflow is slow or failing. She then compares repositories with similar release cadence and marks archived or intentionally idle repositories separately.

Suppose the review finds three repos with no runs, two with high minutes but low failure rates, and one with repeated failures after a workflow edit. The response differs in each case. Confirm whether the idle repositories remain in scope. For the high-use pair, ask maintainers whether the matrix is necessary and whether jobs can safely share setup. For the failure cluster, inspect the recent change and job logs before changing runner capacity. A dashboard is a triage surface, not a remediation engine.

Record the review in a short table with repository group, window, signal, interpretation, owner, and next check. Avoid storing individual developer rankings when the decision concerns a workflow standard. If the task requires user-level data, confirm the dashboard’s access policy and restrict the export. Share the minimum aggregation required for the decision.

```text
Question: Which workflows need investigation?
Population: production repositories in the rollout cohort
Window: last 30 days, UTC
Usage signal: Actions minutes by workflow
Performance signal: median run time, queue time, failure count
Follow-up: workflow owner confirms workload and proposed change
```

A second review after a change should use the same cohort and comparable period. If a release freeze or major migration occurred, annotate it. Otherwise a seasonal workload shift can be misread as the effect of the intervention. Do not claim that a rise in active workflows proves better adoption; combine the signal with interviews, successful outcomes, or completion of the intended process.

| Review area | Useful evidence | What it can support |
|---|---|---|
| Adoption or activity | Defined cohort and date window | Where to investigate enablement or workflow use |
| Operational quality | Duration, queueing, failures, or owner feedback | Whether the process is reliable for its purpose |
| Resource or billing context | Product, SKU, unit, and account scope | Which owner should investigate a specific cost driver |
| Follow-up | A recorded baseline and comparable later period | Whether a controlled change had the expected effect |

### Keep the review actionable

An adoption review should end with a decision, not a leaderboard. Record whether the signal is expected, needs owner confirmation, or warrants a small intervention. Give teams a way to correct assumptions about their workload. A repository with no Actions minutes could use an external CI service, and an organization metric cannot show that context by itself. Similarly, a team may use a feature through a centrally maintained reusable workflow, so repository-local counts may understate the shared service’s reach. Ask how the workflow is consumed before describing the team as inactive.

A repeatable review makes future comparisons more useful. Keep the same cohort definition, document any membership changes, and use comparable windows. If the reporting view changes or a permission policy limits access, note the limitation in the review record. This prevents a missing data point from being interpreted as a sudden drop in adoption. Use a short follow-up meeting to validate a finding with maintainers, then assign only the specific enablement or reliability work that the evidence supports.

:::predict A 30-day Actions metrics review for 12 production repositories shows 4 with no recorded runs, 5 with regular successful runs, and 3 with increased failures after a workflow change. Two of the idle repositories are archived; the other two use an external CI service according to their owners. Which group merits the immediate follow-up, and what does the metric not establish?
The three repositories with increased failures after a workflow change merit immediate owner follow-up because the metric identifies a reliability change with a plausible recent event. The four with no Actions runs do not establish non-adoption: two are archived and two use external CI, as confirmed by owners. The metric alone cannot show whether the intended engineering process is effective or why failures increased. Compare the failing workflows' recent changes and outcomes with their prior baseline, then assign a workflow owner to validate the cause. Keep the cohort and 30-day window attached to the finding. Do not rank teams from raw counts or prescribe a broad runner change before the failure evidence is understood.
:::

:::warning Common pitfalls
- **Treating a metric as a verdict.** A low count can be expected for a scheduled or archived workload. Confirm the repository’s purpose and cadence.
- **Comparing unlike periods.** A release month and a quiet month are not comparable without context. Use the same window and annotate unusual events.
- **Confusing usage with performance.** Minutes indicate consumption, while run time and failures describe different operational properties. Review both.
- **Inferring causation from a rollout.** A trend after enablement does not prove that enablement caused the change. State the observation and gather additional evidence.
- **Sharing raw exports too widely.** Exports may expose repository or user details. Limit access and share aggregated values where possible.
- **Changing runner policy from a chart alone.** Confirm workload and test the proposed change with the workflow owner before broad rollout.
:::

:::exam-lens Exam focus
- Identify an activity metric that answers a bounded adoption question.
- Distinguish Actions usage metrics from performance metrics.
- Use population, window, exclusions, and ownership context before interpreting trends.
- Recommend follow-up that tests a hypothesis rather than overclaiming causation.
:::

## Summary

- Define the population and time window before interpreting a dashboard or report.
- Separate what a measure records from the conclusion an administrator draws.
- Use the relevant GitHub view and preserve its scope, filters, and units.
- Investigate a specific driver with its accountable owner before changing policy.
- Compare a controlled change against a documented baseline.
