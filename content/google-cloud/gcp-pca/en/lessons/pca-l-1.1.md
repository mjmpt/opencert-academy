---
id: pca-l-1.1
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.1]
lang: en
title: "Designing for business requirements: use cases, success measures and trade-offs"
summary: "How an architect turns business goals into a Google Cloud design: functional and non-functional requirements, KPIs and ROI, cost, continuity, compliance, integration and the trade-offs a design review must record."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/framework
    title: "Google Cloud Well-Architected Framework"
    checked: 2026-11-24
    expect: ["well-architected framework"]
  - url: https://cloud.google.com/architecture/framework/cost-optimization
    title: "Well-Architected Framework: cost optimization pillar"
    checked: 2026-11-24
    expect: ["cost optimization"]
  - url: https://cloud.google.com/architecture/dr-scenarios-planning-guide
    title: "Disaster recovery planning guide (Google Cloud)"
    checked: 2026-11-24
    expect: ["recovery time objective"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Discovery workshop translates executive goals into cloud KPIs
A regional grocery chain wants to launch same-day delivery in six months. The CEO's brief is one page: "Customers order on the app, we deliver within four hours, and we must not lose money on it." The CTO asks the cloud architect for a Google Cloud design. Before choosing a single product, the architect must turn that page into requirements that engineers can build against and that the business can measure. Professional Cloud Architect questions often start exactly here: a business statement, sometimes from one of the published case studies, and a choice between designs that all work technically but serve the business differently.
:::

## Connect business drivers, success metrics, and constraints

### Start from the business use case

The first questions are about the business, not the technology: what product is being launched or changed, who the customers are, what success looks like, what the deadline is, and what happens if the system fails. A design for a retailer's peak season, a hospital's patient records and a media company's streaming catalog will use similar building blocks with very different priorities. Write the use case in a sentence or two and get the business owner to agree with it.

### Functional and non-functional requirements

- **Functional requirements** describe what the system must do: accept orders, assign drivers, send notifications, show stock levels.
- **Non-functional requirements** describe how well it must do it: availability (for example 99.9 percent), latency (page loads under 300 ms), throughput (5,000 orders per hour at peak), recovery objectives (RTO and RPO), security and privacy, data residency, cost limits, and maintainability.

Non-functional requirements decide most architecture choices. "Highly available" means nothing until it has a number, and that number decides whether you deploy in one zone, across zones or across regions.

### Measuring success

Business owners judge a project by outcomes. Agree on **key performance indicators (KPIs)** before building: orders per day, delivery within the promised window, conversion rate, cost per order, customer satisfaction. **Return on investment (ROI)** compares the benefit (new revenue, saved costs) with the investment (build, run and change costs). Technical metrics such as latency and error rate support these KPIs and become service level objectives in operations.

### Cost as a requirement

Cost is a design input, not a surprise at the end. The cost optimization pillar of the Well-Architected Framework recommends aligning spending with business value, building a cost-aware culture, and optimizing resource usage continuously. In practice the architect estimates monthly cost per option, notes which costs scale with usage (Cloud Run requests, BigQuery bytes scanned) and which are fixed (reserved capacity, committed use discounts), and shows the business how cost per order changes with volume.

### Continuity, security and compliance

A **business continuity plan** says how the business keeps working when systems fail: which processes are critical, their RTO and RPO, manual workarounds and communication. Security and compliance requirements come from laws (privacy, health data), contracts (payment card rules) and company policy. Both must be listed early, because they can rule out options, such as storing personal data outside a required region.

### Integration and data movement

Few systems stand alone. List the external systems (payment provider, warehouse management, CRM), how they connect (APIs, files, events), how often data moves, and who owns each interface. Data movement has cost (egress), latency and security implications, so a design states where each dataset lives and how it travels.

### Workload disposition

For existing applications, decide what to do with each one: **build** a new system, **buy** a SaaS product, **modify** (refactor or replatform) the current one, or **deprecate** it. A delivery app may reuse the existing e-commerce platform (modify), buy a route-planning SaaS (buy), and build only the driver dispatch service that gives the business an advantage (build).

### Trade-offs

Every design gives something up: a multi-region database improves availability but costs more and adds latency for writes; serverless reduces operations work but limits some runtime choices. Record each important decision with the options considered, the choice, the reason and the risk accepted. Exam scenarios often hide the deciding requirement in one phrase, such as "minimize operational overhead" or "the company must keep data in the EU".

## Document architectural trade-offs for stakeholders

The architect runs a two-hour workshop with the CEO, the head of logistics and the finance lead, and produces this requirements summary:

| Area | Requirement |
|---|---|
| Use case | Customers order groceries in the app and receive them within 4 hours in three cities |
| Functional | Ordering, stock check, slot booking, driver dispatch, live tracking, notifications |
| Availability | 99.9 % for ordering during 07:00 to 22:00 |
| Performance | Stock check under 500 ms; dispatch decisions within 30 seconds of order |
| Peak load | 3,000 orders per hour on Saturday mornings |
| Recovery | RPO 5 minutes, RTO 1 hour for orders; tracking can be degraded |
| Data | Customer data stays in the country; card data handled only by the payment provider |
| Cost | Platform cost under 2 % of order value at 10,000 orders per day |
| KPIs | On-time delivery rate, orders per day, cost per order, app rating |

Disposition decisions: modify the existing web shop to add delivery slots, buy a route optimization service, build dispatch and tracking on Google Cloud.

A first trade-off record:

```
Decision: Order database
Options: Cloud SQL for PostgreSQL (regional HA) | Spanner (regional) | Firestore
Choice: Cloud SQL for PostgreSQL with high availability in one region
Reason: Relational order model, team skills, cost at expected volume; regional HA meets 99.9 %
Risk accepted: A regional outage exceeds the RTO; mitigated by cross-region read replica and runbook
Revisit when: Orders exceed 50,000 per day or expansion to other countries
```

These records, the requirements table and the KPIs go into the design document before any infrastructure is created.

Capture both quantifiable metrics (checkout conversion, latency budget, annual TCO) and hard constraints (existing vendor contracts, hiring skill mix, regulatory deadlines) on a single decision record.

:::predict Why should an architect record explicit non-functional targets before picking specific Google Cloud products?
Clear targets for cost, SLA, compliance, and time to market prevent choosing over-engineered or non-compliant services early in design.
:::

:::warning Avoid jumping straight to product names before validating business goals
- **Choosing products before requirements.** The design then fits the tools, not the business. Write requirements first.
- **Vague non-functional requirements.** "Fast" and "always available" cannot be tested. Ask for numbers.
- **Ignoring cost until launch.** Usage-based services can surprise. Estimate cost per business unit (per order, per user).
- **Building what could be bought.** Custom code for commodity functions costs time and operations. Reserve building for what differentiates the business.
- **Hidden integrations.** A forgotten interface to the warehouse system delays launch. Map integrations early.
- **Unrecorded trade-offs.** Months later nobody knows why a choice was made. Keep decision records.
:::

:::exam-lens Link executive requirements to measurable architectural decisions
- Separate functional from non-functional requirements and identify which one drives a design choice.
- Translate business statements (case studies) into availability, latency, cost, compliance and recovery requirements.
- Use KPIs and ROI to judge success, and consider cost as a requirement.
- Choose build, buy, modify or deprecate for workloads.
- Recognize trade-offs and pick the option that best fits the stated priorities.

Key takeaways:

- Begin with the business use case and agree on it with the owner.
- Non-functional requirements (availability, latency, recovery, cost, compliance) shape the architecture.
- KPIs and ROI define success; technical metrics support them.
- Decide what to build, buy, modify or retire.
- Record trade-offs so the design can be explained and revisited.
:::
