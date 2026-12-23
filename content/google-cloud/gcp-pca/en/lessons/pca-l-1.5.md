---
id: pca-l-1.5
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.5]
lang: en
title: "Envisioning future improvements and cloud-first design"
summary: "How architects plan for change: tracking cloud and technology improvements, evolving business needs, cloud-first and modernization roadmaps, and designing systems that can adopt new services."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/framework
    title: "Google Cloud Well-Architected Framework"
    checked: 2026-11-24
    expect: ["well-architected framework"]
  - url: https://cloud.google.com/architecture/framework/operational-excellence
    title: "Well-Architected Framework: operational excellence pillar"
    checked: 2026-11-24
    expect: ["operational excellence"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "What is Cloud Run"
    checked: 2026-11-24
    expect: ["cloud run"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Annual roadmap replaces fragile batch jobs with event-driven design
Two years after migrating to Google Cloud, a travel company runs well but the CTO is uneasy: most applications are still the same VMs that were lifted from the data center, costs have stopped falling, and competitors are launching AI-based trip planning. The board asks the architect for a three-year roadmap: what to modernize, what new capabilities to adopt, and how to keep the platform ready for changes nobody can predict yet.
:::

## Envision future cloud-native improvements and AI modernization

### Cloud and technology improvements

Cloud providers release new services, machine types, regions and features constantly, and retire old ones. Architects watch for:

- **New managed services** that replace work your team does by hand (for example serverless options for workloads that ran on VMs).
- **New machine families and accelerators** with better price-performance.
- **Pricing changes and discounts** (committed use, Spot, new tiers).
- **Deprecations and end-of-support dates** that force change.
- **AI capabilities** such as new Gemini models and agent tooling that open new product features.

A regular review (for example quarterly) compares current designs with what is now available and decides what is worth adopting.

### Evolving business needs

Business change drives architecture change: new markets bring data residency rules and latency needs, acquisitions bring new systems to integrate, growth changes the economics of build versus buy, and new products need new data. Keep requirements documents alive and revisit design decisions when the conditions recorded in them change ("revisit when orders exceed 50,000 per day").

### Cloud-first design

A **cloud-first** approach means new systems are designed for the cloud by default: managed services before self-managed ones, serverless or containers before VMs, automation and infrastructure as code for every environment, and security and observability built in. It does not mean "cloud for everything regardless of requirements"; it means the cloud-native option is the starting point and exceptions are justified.

### Modernization roadmap

A practical roadmap ranks applications by **business value** and **modernization effort**:

| Quadrant | Action |
|---|---|
| High value, low effort | Modernize first (quick wins) |
| High value, high effort | Plan as strategic projects with funding |
| Low value, low effort | Modernize opportunistically or replatform |
| Low value, high effort | Leave as is, replace with SaaS, or retire |

Typical modernization steps: move databases to managed services, containerize applications onto GKE or Cloud Run, replace batch scripts with managed pipelines, introduce event-driven integration with Pub/Sub, and adopt CI/CD for every application.

### Designing for change

- **Loose coupling** through APIs and events, so parts can be replaced independently.
- **Data platforms** that make data available for new uses (analytics, AI) without copying it into every application.
- **Abstractions where they pay off**, such as containers for portability and standard APIs, without building heavy custom layers.
- **Experimentation**: sandbox projects with budgets and guardrails, so teams can try new services safely.
- **Measured outcomes**: tie each improvement to a KPI (cost per booking, release frequency, time to recover).

### Measuring whether the platform keeps improving

A roadmap needs feedback. Track a small set of indicators every quarter and compare them with the previous year:

- **Delivery**: deployment frequency, lead time from commit to production, change failure rate and time to restore service.
- **Cost**: cost per business transaction (per booking, per order), share of spend covered by commitments, and idle resources found and removed.
- **Reliability**: SLO attainment per critical user flow and the number of incidents caused by changes.
- **Modernization**: share of workloads on managed services or containers, and number of systems still on unsupported software.
- **Security**: open critical findings in Security Command Center and time to fix them.

When an indicator stops improving, it is a signal to revisit the roadmap. Share the indicators with business stakeholders in plain language, so modernization work keeps its funding because its results are visible, not just its costs.

## Avoid lock-in traps through modular interfaces and open standards

The architect's roadmap for the travel company:

1. **Year 1, quick wins**: move 30 MySQL VMs to Cloud SQL; move 40 stateless web services from VMs to Cloud Run; apply committed use discounts to the stable baseline; set up a BigQuery data platform fed by Pub/Sub events.
2. **Year 1, new capability**: a trip-planning assistant built with Gemini models grounded on the company's destination content and booking APIs, launched first to 5 percent of users with evaluation and Model Armor.
3. **Year 2, strategic**: split the booking monolith into services along business boundaries (search, pricing, booking, payments), starting with search, which changes most often.
4. **Year 3**: adopt multi-region active-active for booking if expansion into Asia goes ahead; retire the last self-managed message broker.
5. **Governance**: a quarterly architecture review of new Google Cloud capabilities, a sandbox folder with a 2,000 EUR monthly budget and organization policies, and KPIs for each initiative.

A budget alert for the sandbox folder keeps experiments safe:

```bash
gcloud billing budgets create --billing-account=0A1B2C-3D4E5F-6A7B8C \
  --display-name="sandbox-folder" --budget-amount=2000EUR \
  --filter-projects=projects/sbx-ai-trials,projects/sbx-data-trials \
  --threshold-rule=percent=0.5 --threshold-rule=percent=0.9
```

Pair every migration closeout with a 90-day optimization backlog targeting idle resources, committed use discounts, managed database upgrades, and observability gaps.

:::predict How does adopting open APIs and container standards protect long-term architectural agility?
Open interfaces reduce switching cost and let teams adopt newer managed services incrementally without rewriting core business logic.
:::

:::warning Avoid optimizing solely for day-one lift-and-shift cost without a roadmap
- **Lift and shift with no follow-up.** Costs and operations stay as they were on-premises.
- **Modernizing for technology's sake.** Tie every change to business value and a KPI.
- **Big-bang rewrites.** They take years and often fail. Modernize incrementally.
- **Ignoring deprecations.** End-of-support dates force rushed work. Track them.
- **No safe place to experiment.** Teams either do nothing new or experiment in production. Provide sandboxes with guardrails.
- **Tight coupling.** It blocks adopting better services later. Use APIs and events.

- **Roadmaps that never change.** A three-year plan written once is outdated within a year. Review it with the business every quarter and adjust priorities.
- **Adopting AI features without a data foundation.** Assistants and agents need clean, accessible, governed data. Build the data platform and access controls alongside the first AI use case.
:::

:::exam-lens Prioritize modernization investments with measurable business value
- Plan for cloud and technology improvements and evolving business needs.
- Explain cloud-first design and when exceptions are justified.
- Prioritize modernization by value and effort, and modernize incrementally.
- Design systems that can adopt new services: loose coupling, data platforms, infrastructure as code.

Key takeaways:

- Architectures must change as clouds and businesses change.
- Review new capabilities and deprecations regularly.
- Cloud-first means managed, automated, secure and observable by default.
- Rank modernization by business value and effort, and move step by step.
- Loose coupling, data platforms and safe experimentation keep the platform ready for change.
- Track delivery, cost, reliability, modernization and security indicators every quarter, and share them with the business so results stay visible.
- Give teams sandboxes with budgets and guardrails so they can try new services safely.
:::
