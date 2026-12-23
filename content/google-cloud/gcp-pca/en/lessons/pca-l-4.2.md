---
id: pca-l-4.2
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-4.2]
lang: en
title: "Business processes: stakeholders, change, skills and cost optimization"
summary: "How architects work with the business: stakeholder management and decision-making, organizational change management, team skills assessment, customer success, CapEx versus OpEx and cost optimization, and business continuity."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/framework/cost-optimization
    title: "Well-Architected Framework: cost optimization pillar"
    checked: 2026-11-24
    expect: ["cost optimization"]
  - url: https://cloud.google.com/billing/docs/how-to/budgets
    title: "Create, edit or delete budgets and budget alerts"
    checked: 2026-11-24
    expect: ["budget"]
  - url: https://cloud.google.com/compute/docs/instances/committed-use-discounts-overview
    title: "Committed use discounts overview"
    checked: 2026-11-24
    expect: ["committed use"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief FinOps review trims idle cloud spend while funding platform training
A national retailer approved a cloud program a year ago. The technology works, but the program is behind: store operations managers resist the new inventory system, the finance team is upset that cloud costs appear as monthly operating expenses that vary, the data center team fears for their jobs, and two projects were built but nobody uses them. The board asks the cloud architect, who is trusted by both IT and business, to help get the program back on track. This is the part of the role the exam calls analyzing and defining business processes.
:::

## Align stakeholders, change management, skills, and FinOps cost controls

### Stakeholder management

Identify stakeholders and what they care about: executives (outcomes, risk, cost), business owners (features and timelines), operations (stability and workload), finance (budget and predictability), security and legal (risk and compliance), end users (ease of work). Map them by influence and interest, and plan how to involve each group. The architect's tools are **influencing and facilitation**: explaining trade-offs in business terms, running workshops where stakeholders agree on priorities, and documenting decisions.

### Decision-making

Large decisions benefit from a clear process: who decides, who is consulted, who is informed (for example a RACI chart), what criteria are used (cost, risk, time, strategic fit), and how the decision is recorded (architecture decision records). Present options with trade-offs, not a single answer, when the choice is the business's to make.

### Change management (organizational)

Technology changes how people work. Organizational change management prepares people: explain why the change happens, involve users early (pilot groups, champions), train before go-live, support after go-live, and measure adoption. Resistance usually means people fear loss (status, skills, jobs) or do not see the benefit; address those directly.

### Team assessment and skills readiness

Assess current skills against what the target platform needs (Google Cloud administration, Kubernetes, data engineering, security, FinOps). Close gaps with training paths, certifications, pairing with experienced engineers or partners, and hiring. Redeploy data center staff to cloud operations roles where possible; they know the applications and the business.

### Customer success

Projects succeed when users get value. Define success measures with business owners before building, track adoption and outcomes after launch, collect feedback, and plan iterations. A system nobody uses is a failed project, even if it is well architected.

### CapEx, OpEx and cost optimization

- **Capital expenditure (CapEx)**: up-front purchases (servers, data centers) depreciated over years.
- **Operating expenditure (OpEx)**: ongoing costs such as cloud consumption.

Cloud shifts spending to OpEx, which finance teams need to forecast and control. Tools and practices:

- **Budgets and alerts** per project, folder or billing account.
- **Labels** for cost allocation by team, product and environment; billing export to BigQuery for reports.
- **Committed use discounts** for steady usage (resource-based or spend-based), **sustained use discounts** where they apply, and Spot for interruptible work.
- **Recommendations** for idle and oversized resources.
- A **FinOps** practice that brings engineering and finance together to review spend regularly.

### Business continuity

Business continuity planning covers people and processes as well as systems: which business processes are critical, how long they can be interrupted, what manual workarounds exist, and how people are informed. Technology DR plans support it but do not replace it.

### Showing cost per business unit

Finance teams relate better to cost per order, per customer or per transaction than to cost per service. Combine billing export data (with labels) and business metrics (orders per day from the application database or BigQuery) in a dashboard that shows cost per unit over time. When cost per order falls as volume grows, the platform is scaling well; when it rises, there is waste or a design problem to investigate. This view also helps product managers decide whether a new feature is worth its running cost.

## Use budgets, labels, CUDs, and right-sizing recommendations

The architect's recovery plan for the program:

1. **Stakeholder workshop** with store operations: the inventory system had been designed without them. Three store managers become champions, the team fixes the two workflows that added steps, and stores pilot in one region before rollout.
2. **Finance**: billing export to BigQuery with labels for every project; a monthly cost report per business unit; budgets with alerts; a forecast model; committed use discounts for the stable baseline after three months of data. Finance now sees predictable monthly spend with variance explained.

```bash
gcloud billing budgets create --billing-account=0A1B2C-3D4E5F-6A7B8C \
  --display-name="inventory-platform" --budget-amount=40000EUR \
  --filter-labels=product=inventory \
  --threshold-rule=percent=0.8 --threshold-rule=percent=1.0
```

3. **Skills**: a skills matrix shows gaps in Kubernetes and data engineering; data center staff join a training path toward Google Cloud certifications and take over operations of the migrated VMs.
4. **Unused projects**: one is retired, the other is relaunched with a business owner and adoption targets.
5. **Decisions**: an architecture review board with business representation meets every two weeks; decisions are recorded with options and reasons.

Six months later, adoption is above 90 percent in pilot stores and the cost forecast error is under 5 percent.

### Communicating with executives

Executives decide on outcomes, risk and money, not on services. Present architecture options as business choices: what each option enables, what it costs now and per year, what risk it leaves, and when the business will see results. Use one page and one clear recommendation, with the detail available on request. Report progress in the KPIs agreed at the start, so the program's value stays visible.

Combine automated budget alerts with monthly FinOps reviews involving both finance and engineering leads so optimizations protect reliability as well as margins.

:::predict Which billing practice gives finance accurate per-team cloud cost visibility?
Consistent resource labels exported to BigQuery Billing Export allow granular chargeback and showback across departments and environments.
:::

:::warning Avoid buying long-term committed use discounts before right-sizing workloads
- **Designing without users.** Systems that ignore how people work are not adopted. Involve users early.
- **Technical language with business stakeholders.** Decisions stall. Explain trade-offs in cost, risk and time.
- **Ignoring fear of job loss.** Resistance grows. Plan reskilling and new roles.
- **No cost allocation.** Nobody owns spend. Label resources and report by owner.
- **Commitments before usage is known.** Discounts on the wrong resources waste money. Commit after measuring.
- **No adoption metrics.** Projects are declared done without value. Track usage and outcomes.

- **Cost decisions without engineers.** Finance can see spend but not the cause. Review costs together in a regular FinOps meeting.
:::

:::exam-lens Connect governance, cost visibility, and organizational readiness
- Manage stakeholders through influencing and facilitation, and structure decision-making.
- Plan organizational change management and skills readiness.
- Define customer success measures and track adoption.
- Explain CapEx versus OpEx and apply cost optimization practices (budgets, labels, commitments, recommendations).
- Include people and processes in business continuity.

Key takeaways:

- Architects succeed through people: stakeholders, users and teams.
- Clear decision processes and records keep programs moving.
- Change management and training drive adoption.
- Cloud moves spending to OpEx; budgets, labels, commitments and FinOps keep it predictable.
- Business continuity covers processes and people, not only systems.
:::
