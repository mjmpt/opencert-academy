---
id: cdl-l-4.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.2]
lang: en
title: "Modern application development and hybrid or multicloud products"
summary: "Why microservices and managed services speed up delivery and cut cost, and which Google Cloud products run across hybrid and multicloud environments (GKE Enterprise, AlloyDB Omni, BigQuery Omni, Cloud SQL, Looker)."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-hybrid-cloud
    title: "What is hybrid cloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["hybrid cloud"]
  - url: https://cloud.google.com/learn/what-is-multicloud
    title: "What is multicloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["multicloud"]
  - url: https://cloud.google.com/alloydb/omni/docs/overview
    title: "AlloyDB Omni overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["AlloyDB Omni"]
  - url: https://cloud.google.com/bigquery/docs/omni-introduction
    title: "Introduction to BigQuery Omni (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["BigQuery Omni", "AWS", "Azure"]
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
  - url: https://cloud.google.com/looker/docs/intro
    title: "Looker documentation introduction (Google Cloud)"
    checked: 2026-11-24
    expect: ["Looker"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Quarterly mobile releases and data stuck across three environments
A European bank ships updates to its mobile banking app only four times a year because one large monolithic release blocks every team whenever a single bug surfaces. National regulations keep core customer records inside the bank's domestic datacenters, while a newly acquired card business stores transaction logs on a competing public cloud. The CTO's strategy memo demands three outcomes simultaneously: "Release features weekly, keep regulated records in country, and analyze data across every cloud without copying huge files around."
:::

## How modern application development drives business velocity

Modern cloud-native engineering replaces brittle release trains with five measurable business outcomes:

| Legacy monolithic model | Modern cloud-native approach | Business payoff |
|---|---|---|
| Single giant quarterly release | **Microservices** shipped independently | Faster time to market; small blast radius |
| Self-managed servers and databases | **Managed & serverless services** + CI/CD | Engineers build features instead of patching |
| Scale entire app for one hot screen | Scale busy services individually | **Cost optimization** and predictable bills |
| One bug crashes the whole portal | Fault isolation across service boundaries | **Enhanced scalability and resilience** |
| Manual deployment checklists | Standard containers + automated pipelines | **Improved operational efficiency** |

Breaking one bank app into `accounts`, `payments`, and `notifications` means a minor notification text change deploys in minutes without forcing full regression testing across payment rails.

## Google Cloud products built for hybrid and multicloud reality

Regulations, acquisitions, and legacy investments guarantee most large enterprises operate across **multiple environments** for years. Google Cloud provides five dedicated products that unify operations, databases, and analytics across on premises and competing public clouds:

| Product | Supported environments | Core business value |
|---|---|---|
| **GKE Enterprise** | Google Cloud, on premises, AWS, Azure | One consistent Kubernetes fleet, central policy, security, and ops |
| **AlloyDB Omni** | On premises, edge, other clouds, laptops | Downloadable PostgreSQL-compatible AlloyDB performance wherever data must stay |
| **BigQuery Omni** | **Amazon S3** and **Azure Blob Storage** | Query multicloud datasets **in place** using standard BigQuery SQL with zero bulk copying |
| **Cloud SQL** | Managed Google Cloud + hybrid connectivity | Standard portable MySQL, PostgreSQL, and SQL Server engines |
| **Looker** | BigQuery, AlloyDB, Snowflake, AWS, Azure, more | One governed semantic layer across every source so KPIs stay consistent |

**Containers and open standards** make this strategy durable. A single container image runs identically across GKE in Google Cloud, GKE Enterprise clusters inside a domestic bank vault, and external Kubernetes platforms, lowering vendor lock-in while allowing one platform team to govern security policies uniformly.

## Target architecture for the European bank

```text
Mobile banking services (independent weekly releases):
  accounts-svc       -> GKE (Google Cloud)       weekly CI/CD deployments
  payments-svc       -> GKE (Google Cloud)       auto-scales on payday peaks
  notifications-svc  -> Cloud Run                scales to zero overnight

Regulated core customer database (must remain on premises in country):
  AlloyDB Omni inside domestic datacenter
  On-prem Kubernetes nodes managed under the same GKE Enterprise fleet

Acquired card business (resides in another public cloud):
  Raw logs stay inside existing cloud object storage
  BigQuery Omni queries source objects in their supported AWS region

Unified executive reporting:
  Looker semantic model spanning BigQuery, BigQuery Omni, and AlloyDB Omni
  Single canonical definition of "active customer" across every business unit
```

By funding one central platform team to run the GKE Enterprise fleet and shared CI/CD guardrails, product squads ship weekly features confidently without wrestling separately with three incompatible cloud toolchains.

## Navigating real-world trade-offs in hybrid and multicloud adoption

Executives frequently embrace **multicloud** hoping for zero vendor lock-in, yet running identical production services simultaneously across two or three clouds carries steep hidden costs: duplicated security audits, cross-cloud egress fees, wider attack surfaces, and scarcer engineering talent. Pragmatic architects apply **targeted multicloud** instead:

- **Use open portability layers where they pay off**: standardize container packaging (OCI images on **GKE Enterprise**), database engines (**PostgreSQL / Cloud SQL / AlloyDB Omni**), analytics SQL (**BigQuery Omni**), and infrastructure-as-code templates rather than rewriting apps inside proprietary glue code.
- **Keep compute close to heavy data**: avoid pulling 50 TB nightly across public clouds just to generate one morning report. **BigQuery Omni** queries data residing inside AWS S3 and Azure Blob Storage directly inside their native regions, so the bank can select and aggregate rows before returning a report. Returning raw results or transferring data across clouds has different size limits and costs. Check both the region and the query pricing before scheduling the job.
- **Unify governance and metrics**: centralize BI definitions inside **Looker** so regional directors and acquired subsidiaries read identical definitions of "active customer," "churn," and "gross margin" regardless of which underlying database holds the rows.
- **Invest in platform engineering**: a small central platform team maintaining golden container templates, CI/CD security checks, and fleet-wide policy constraints keeps developer velocity high without sacrificing compliance.

## Planning incremental modernization inside regulated industries

Banks, insurers, and healthcare providers rarely achieve weekly deployments overnight. Start by containerizing one non-core customer-facing channel (like mobile notifications or document uploads) onto **Cloud Run** or **GKE**, connect it cleanly via APIs to legacy domestic databases (**AlloyDB Omni** or existing systems), and prove automated testing, observability, and rollback safety. Once regulators and risk committees verify operational stability, migrate core domains progressively without risking multi-day banking outages or sudden compliance violations.

## Designing consistent security, networking, and cost controls across clouds

Operating across **hybrid and multicloud** estates demands intentional standardization so small engineering teams stay efficient:

- **Unified identity federation**: map one corporate directory cleanly into Google Cloud IAM, domestic Kubernetes clusters, and acquired cloud accounts so departing employees lose access everywhere immediately.
- **Standardized observability**: aggregate metrics, logs, and SLO alerts from **GKE Enterprise**, **AlloyDB Omni**, and **Cloud Run** into central dashboards so on-call responders troubleshoot outages from one screen.
- **Cross-cloud FinOps visibility**: tag resources consistently with `owner`, `environment`, and `cost-center` labels across every provider so finance tracks total unit economics accurately rather than optimizing one cloud invoice blindly while ignoring another.

Treating hybrid and multicloud as a deliberate, standardized platform strategy turns acquisition complexity into durable business agility.

## Preparing teams for successful microservices and hybrid operations

Technology choices succeed only when paired with clear operating models. Before launching **GKE Enterprise**, **AlloyDB Omni**, or **BigQuery Omni** broadly, appoint one small platform team responsible for golden CI/CD templates, policy baselines, fleet upgrades, and connectivity runbooks. Product squads then consume self-service environments rapidly without reinventing networking, identity federation, or compliance logging separately on every single release.

Quarterly architecture reviews confirm data residency tags, cross-cloud egress costs, and Looker metric definitions stay aligned as business units evolve, ensuring hybrid portability keeps delivering predictable speed and lower operational friction across every region. Clear governance enables independent squads to ship updates quickly while preserving unified security and financial oversight.

:::predict An analyst recommends copying 40 TB of card transaction logs nightly from Amazon S3 into Google Cloud solely so BigQuery can run monthly SQL reports. What product avoids that transfer cost?
**BigQuery Omni.** It executes BigQuery SQL queries **directly against data residing in AWS S3 or Azure Blob Storage**, avoiding the proposed nightly source copy. Budget separately for query compute and any cross-cloud transfer the team configures.
:::

:::warning Avoid splitting into microservices without CI/CD and observability
Breaking a monolith into twenty services without automated pipelines, centralized logging, and clear team ownership multiplies operational friction instead of accelerating releases. Establish automation and platform ownership alongside service decomposition.
:::

:::exam-lens What Cloud Digital Leader tests on cdl-4.2b
Connect **microservices**, **managed services**, and **automation** to speed, cost, resilience, and efficiency. Match **GKE Enterprise** (unified multicloud Kubernetes), **AlloyDB Omni** (downloadable PostgreSQL performance anywhere), **BigQuery Omni** (query AWS/Azure storage in place), **Cloud SQL** (standard portable engines), and **Looker** (cross-cloud semantic layer) accurately to enterprise scenarios.
:::
