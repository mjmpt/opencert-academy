---
id: cdl-l-4.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.2]
lang: en
title: "\"Modern application development and hybrid or multicloud products\""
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

## Scenario

A European bank releases its mobile banking app four times a year. Each release is one large package, so a small fix waits months, and one bug can block everything. The bank also keeps core customer data in its own datacenters because of a national rule, and a recently acquired card business stores its data on another cloud provider. The CTO's strategy note says: "Ship weekly, keep sensitive data where it must stay, and analyze data across all of our environments without copying it around."

## What you need to know

### The business value of modern application development

The exam guide lists the benefits of modern application development. Each one maps to a business outcome.

- **Flexible architectures like microservices**: the app is split into small services (accounts, payments, notifications) that teams change and release independently. A fix to notifications no longer waits for the payments team.
- **Accelerated deployment through managed services**: teams use managed databases, serverless platforms and CI/CD pipelines instead of building and running their own. Less setup, faster releases.
- **Cost optimization**: pay for what each service uses, scale each part separately, and avoid buying capacity for peak.
- **Enhanced scalability and resilience**: a busy service scales without scaling the whole app; a failed service does not take down the others.
- **Improved operational efficiency**: automation, standard containers and managed platforms reduce manual work and errors.

| Traditional approach | Modern approach | Business effect |
|---|---|---|
| One large release per quarter | Small, frequent releases per service | Faster time to market |
| Self-run servers and databases | Managed and serverless services | Less operations work |
| Scale the whole app for peak | Scale each service on demand | Lower cost |
| One failure stops everything | Failures isolated per service | Higher availability |

### Why hybrid and multicloud products matter

Many organizations cannot put everything in one public cloud. Rules may require some data to stay on premises. Mergers bring other clouds. Some teams prefer a service from another provider. Google Cloud offers products designed to work across these environments, so the organization can use one set of tools and skills everywhere.

### Products the exam names

- **GKE Enterprise**: extends GKE so organizations can manage Kubernetes clusters consistently across Google Cloud, on premises and other clouds, with central policy, security and fleet management. The bank can run the same containerized services in its datacenter and in Google Cloud.
- **AlloyDB Omni**: a downloadable edition of AlloyDB, PostgreSQL-compatible, that runs anywhere: on premises, at the edge, on other clouds or on a laptop. It fits a scalable, high-performance PostgreSQL that must run on premises for regulatory or data sovereignty reasons. The bank's core customer database can use it inside its own datacenter.
- **BigQuery Omni**: lets you use BigQuery to analyze data stored in Amazon S3 or Azure Blob Storage, without moving it into Google Cloud first. The card business's data stays on its current provider, and analysts query it with the same BigQuery SQL.
- **Cloud SQL**: managed MySQL, PostgreSQL and SQL Server. Because it runs standard engines, applications and data can move between environments, and applications in hybrid setups can connect to it over private connectivity.
- **Looker**: connects to many SQL databases and warehouses, in Google Cloud and in other clouds, and puts one governed semantic model on top. Business users see consistent metrics no matter where the data sits.

| Product | Works across | Business use |
|---|---|---|
| GKE Enterprise | Google Cloud, on premises, other clouds | One way to run and govern containers everywhere |
| AlloyDB Omni | Anywhere you can run it | PostgreSQL performance where data must stay |
| BigQuery Omni | AWS and Azure storage | Analyze data in place across clouds |
| Cloud SQL | Standard engines, hybrid connectivity | Portable managed relational databases |
| Looker | Many databases and clouds | One set of governed metrics across sources |

### Containers as the portable unit

Hybrid and multicloud work best when the application unit is portable. A container image built once runs the same on GKE in Google Cloud, on GKE clusters on premises managed as part of GKE Enterprise, and on Kubernetes in other environments. That reduces the number of different ways teams must build, test and deploy. Combined with open standards such as SQL and PostgreSQL, it also lowers lock-in: the bank could move a service or a database later without rewriting it.

## How it works in practice

The CTO's architecture team publishes a target picture.

```text
Mobile app (microservices on GKE)
  accounts-svc       GKE in Google Cloud     weekly releases
  payments-svc       GKE in Google Cloud     scales on payday
  notifications-svc  Cloud Run               scales to zero at night
Core customer data (must stay in country, on premises)
  AlloyDB Omni in bank datacenter
  on-prem clusters managed as part of the same GKE Enterprise fleet
Card business (other cloud provider)
  data stays in its object storage
  BigQuery Omni queries it in place
Reporting
  Looker model over BigQuery, BigQuery Omni and AlloyDB
  one definition of "active customer" for all business units
```

### What changes for the bank

Releases move from quarterly to weekly because each service ships alone. Payday load scales only the payments service. Sensitive data never leaves the country, yet the same container platform and policies apply on premises and in the cloud. Analysts stop copying files between clouds; they query data where it is.

### Watching complexity

Hybrid and multicloud add networking, identity and skills work. The bank funds a platform team to own the GKE Enterprise fleet and the shared policies, so product teams can focus on features.

## Common pitfalls

- **Splitting into microservices with no automation.** Many services need CI/CD, monitoring and clear ownership, or they slow you down.
- **Copying data between clouds by habit.** BigQuery Omni analyzes it where it lives.
- **Assuming regulated data cannot use modern databases.** AlloyDB Omni runs on premises.
- **Treating hybrid as temporary chaos.** With consistent tools such as GKE Enterprise, it can be a stable design.
- **Forgetting governance across sources.** Looker's semantic model keeps metrics consistent across databases and clouds.

## Exam focus

- Describe the business value of modern application development: microservices, managed services, cost, scale, resilience and efficiency.
- Recognize GKE Enterprise, AlloyDB Omni, BigQuery Omni, Cloud SQL and Looker as products for hybrid and multicloud use.
- Match a hybrid or multicloud requirement to the right product.

## Summary

- Microservices and managed services speed up releases and cut operations work.
- Each service scales and fails on its own, which saves cost and improves availability.
- GKE Enterprise manages Kubernetes consistently across environments.
- AlloyDB Omni runs PostgreSQL-compatible AlloyDB anywhere.
- BigQuery Omni analyzes data in AWS and Azure without moving it.
- Looker gives one governed view across many data sources.
