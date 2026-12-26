---
id: pde-l-5.3b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-5.3]
lang: en
title: "Workload organization: teams, cost allocation and service tiers"
summary: "Project structure makes ownership and billing visible by default. Labels plus exports plus job history attribute spend precisely. Service tiers price guarantees differently per unit need. Commitments should follow measured baselines, not peaks. Quarterly rhythm keeps organisation aligned with real demand."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/framework/cost-optimization
    title: "Well-Architected Framework: cost optimization pillar (Google Cloud)"
    checked: 2026-12-10
    expect: ["cost optimization"]
  - url: https://cloud.google.com/bigquery/docs/best-practices-costs
    title: "Estimate and control costs in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["cost"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
The platform serves five business units from shared projects. Finance cannot tell which unit burns warehouse slots, a research team runs production sized jobs in the shared development project, and every quarter capacity planning becomes an argument about last quarter anecdotes. The platform lead must organise projects and folders per team, attach labels and billing attribution, define service tiers per unit, and run a capacity rhythm that replaces anecdotes with job history evidence each planning cycle.
:::

## What you need to know

### Project structure encodes ownership

Projects and folders are the organisational skeleton of Google Cloud. Placing each business unit landing, integration, and serving resources in owned projects with shared platform folders for common services makes ownership visible in the structure itself. Billing accounts and labels then attribute spend per unit without forensic queries. Environment separation per unit continues inside the pattern. The exam signal is shared projects where attribution and separation both fail. The remedy is structural: owned projects per team or domain, shared services in platform projects, and policies inherited by folder. Structure decided once prevents a hundred quarterly arguments, because the bill arrives pre sorted.

### Labels and billing exports attribute cost

Resource labels and query tags attach team, environment, class, and cost centre dimensions to spend records. Billing exports to BigQuery then aggregate cost by those dimensions monthly. JOB history adds workload level detail for warehouse spend, showing which scheduled jobs and dashboards consume bytes and slots. Attribution quality depends on tagging discipline at creation time, enforced by policy and templates rather than by month end archaeology projects. Exam stems that ask why finance cannot allocate costs expect labels plus exports plus job history as one system. Any piece alone attributes vaguely. Together they answer who spent what on which workload class this quarter.

### Service tiers formalise expectations

Business units differ in tolerance. Trading operations needs morning guarantees with reserved capacity and fast incident response. Research needs elastic bursts with best effort deadlines. Corporate reporting needs close windows with audit evidence. Service tiers name the guarantee per unit: freshness, latency, support response, and capacity treatment, priced accordingly. Tiers prevent the flat expectation that every workload receives deadline treatment at exploratory prices. Capacity planning per tier uses measured peaks from the attribution system. Exam scenarios describe units surprise at either cost or performance. The tier document they never signed is the missing artefact. State tiers, price them, and review breaches like service failures.

### Capacity rhythm replaces anecdotes

Quarterly capacity reviews compare measured demand per tier against reservations, quotas, and commitments. Growth trends, seasonal peaks, and waste findings from job history feed adjustments before the next close. Commitments purchase discounts against stable baseline demand rather than peak guesses. The rhythm includes forecast conversations with units launching new products, so capacity precedes demand where launches are known. Exam patterns reward this operating cadence over one time sizing. A reservation correct in January rots by June without review. The platform lead owns the rhythm, publishes the evidence, and adjusts deliberately. Organisation is a habit, not a diagram drawn once.

### Showback before chargeback builds trust

Cost organisation matures through stages that respect evidence quality. Showback reports attribute measured spend to teams and tiers without moving budgets, inviting correction of labels and challenges to methodology while stakes are informational. Chargeback hardens attribution into budgets once tagging discipline and job history coverage prove reliable. Skipping showback turns the first invoice into a credibility contest, and teams resist the system rather than fixing waste. Platform leads publish attribution methods, reconcile totals to the central bill, and investigate unattributed residue below an agreed threshold. Exam scenarios describing finance disputes over shared costs reward phased attribution with transparent methods. The tiers from earlier lessons price guarantees, while showback proves consumption against those guarantees. Trust in numbers precedes consequences attached to numbers. Organisations that sequence correctly get optimisation cooperation instead of label gaming.

Attribution quality deserves its own metric beside the spend totals. The platform tracks the percentage of warehouse jobs carrying complete team and class labels, the share of spend reconciled to the central bill, and the ageing of untagged resources discovered by policy scans. A quarter where attribution coverage falls below ninety five percent pauses chargeback consequences until templates and creation policies restore tagging discipline, because punishing teams for platform tagging failures teaches gaming rather than honesty. Label test suites in continuous integration validate that new modules emit required labels, and drift reports name projects created outside templates. These mechanics protect the service tier conversation from becoming an argument about arithmetic. Finance trusts tiers when the underlying attribution is demonstrably complete, and unit leads accept tier prices when their own job history proves the consumption. Publish coverage beside cost every month, and treat tagging as a release gate for platform modules rather than a cleanup campaign after invoices arrive.

## How it works in practice

Every project and scheduled job now carries team labels, and billing exports aggregate monthly by unit and class. The SQL below summarises warehouse job cost drivers per user for one week, the report the quarterly review starts from.

```sql
SELECT
  user_email,
  COUNT(*) AS jobs,
  ROUND(SUM(total_bytes_billed) / POWER(1024, 4), 3) AS tb_billed,
  ROUND(SUM(total_slot_ms) / 3600000, 2) AS slot_hours
FROM `region-us`.INFORMATION_SCHEMA.JOBS_BY_PROJECT
WHERE creation_time >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 7 DAY)
GROUP BY user_email
ORDER BY tb_billed DESC
```

The review shows research identities consuming close class capacity inside the shared project, which the new per unit projects and tier quotas correct structurally. Billing exports attribute the corrected spend without manual sorting, and the trading tier reservation sizes from measured open peak rather than anecdote. Next quarter arguments start from this report instead of memories. Organisation became visible in projects, labels, tiers, and rhythm together.

Running one quarter of showback, the platform reconciles attributed warehouse spend to the bill within two percent and publishes the residue drivers. Teams correct mislabels voluntarily once methodology is visible, including one unit discovering its research jobs ran under finance tags. Hard chargeback then starts with accepted numbers. Optimisation suggestions arrive from unit leads carrying their own job history evidence.

### Comparison

| Organisation element | Artifact | Argument it settles |
| --- | --- | --- |
| Projects and folders | Unit owned structure | Whose resources these are |
| Labels and exports | Monthly cost by team and class | Who spent what |
| Service tiers | Guarantees priced per unit | What performance was promised |
| Capacity rhythm | Quarterly evidence review | What to resize before next peak |

Attribution without tiers invites flat expectations. Tiers without attribution invite disputes. Ship both with the structure.

:::predict A monthly project bill has 28% of BigQuery bytes without an owner label, and one shared service account runs jobs for three departments. What evidence should be fixed before introducing chargeback?
Repair attribution by mapping shared-account jobs to departments and establishing reliable ownership dimensions in labels and billing exports. Unowned bytes make chargeback arbitrary. Project-level showback can continue if the gap is disclosed while attribution is corrected.
:::

:::warning Common pitfalls
- Running all business units inside one undifferentiated project.
- Tagging resources after the fact instead of at creation by template.
- Promising identical service levels to units with different costs.
- Sizing annual commitments from peak anecdotes instead of baselines.
- Skipping quarterly reviews until reservations rot out of date.
:::

:::exam-lens Exam focus
- Structure projects and folders per owner with shared platform services.
- Attribute cost with labels, billing exports, and job history.
- Define priced service tiers per business unit need.
- Review capacity quarterly from measured demand evidence.
:::

## Summary

- Project structure makes ownership and billing visible by default.
- Labels plus exports plus job history attribute spend precisely.
- Service tiers price guarantees differently per unit need.
- Commitments should follow measured baselines, not peaks.
- Quarterly rhythm keeps organisation aligned with real demand.
