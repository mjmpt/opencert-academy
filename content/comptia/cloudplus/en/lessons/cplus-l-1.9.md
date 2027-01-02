---
id: cplus-l-1.9
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.9]
lang: en
title: "Relational and non-relational databases, managed or self-run"
summary: "Sorts database services by data model and then by who operates the engine, showing what a provider-managed service removes, what it still leaves with the customer, and when a self-managed engine is the only fit."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/database.html
    title: "Databases on AWS (AWS)"
    checked: 2027-01-02
    expect:
      - "delivers single-digit millisecond performance at any scale"
      - "in-memory key-value data store"
  - url: https://learn.microsoft.com/en-us/azure/azure-sql/azure-sql-iaas-vs-paas-what-is-overview
    title: "Azure SQL Database and SQL Managed Instance (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "allows full control over the database engine"
      - "full sql server access and feature compatibility"
  - url: https://learn.microsoft.com/en-us/azure/azure-sql/database/sql-database-paas-overview
    title: "What is Azure SQL Database (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "a fully managed service that has built-in high availability"
      - "is a multi-model database"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Tidewater Claims Bureau database renewal

Tidewater Claims Bureau runs its claims system on SQL Server on two physical servers, with a license renewal due in March. The claims database is relational and heavily joined; a separate document store holds scanned correspondence. The infrastructure team proposes moving everything to a managed database service, while the claims vendor says its software requires a specific database engine setting and a custom CLR assembly that the managed service will not host. The bureau needs a decision per database, not per company.

:::

## Relational means schema first, joins later

A relational database stores data in tables with rows and typed columns, enforces relationships with keys and constraints, and answers questions with SQL. Transactions keep a set of changes atomic. That shape suits data whose structure is known and whose integrity matters: orders, invoices, claims, policies. AWS's own comparison places traditional applications, ERP, CRM and e-commerce workloads in the relational row, with Aurora and RDS as the examples.

The strength is also the limit. A schema is a promise, and changing it later costs a migration. Highly variable or nested data, such as a scanned document with arbitrary fields, fits poorly into fixed columns.

## Non-relational is a family, not one thing

Non-relational databases drop the fixed schema and pick a data model that matches an access pattern. The AWS comparison makes the variety visible: key-value for high-traffic web and gaming workloads, document for catalogs and user profiles, in-memory for caching and session state, wide column for high-scale industrial applications such as fleet management, graph for fraud detection and recommendation, and time series for IoT and operational metrics. DynamoDB is described as a key-value and document database with single-digit millisecond performance at any scale.

| Data model | Access pattern it serves | AWS example |
|---|---|---|
| Relational | Joins, transactions, reporting | Aurora, RDS |
| Key-value | Lookup by key at high volume | DynamoDB |
| Document | Nested records, flexible fields | DocumentDB |
| In-memory | Microsecond reads, sessions | ElastiCache |
| Graph | Relationship traversal | Neptune |
| Time series | Timestamped measurements | Timestream |

Choosing between them is a question about queries. If the application asks "all claims opened in this region last quarter, joined to policy holder", that is relational. If it asks "the session for this user token" a thousand times a second, that is in-memory or key-value.

## The question that decides managed or self-managed

Azure's comparison reduces the choice to one question: should your team run the engine, install its updates and own the backup schedule, or should that work be handed to the provider? Answer that per database and the rest follows.

Delegating means platform as a service. Azure SQL Database is run for you: high availability, backups and routine upkeep are part of the service, and Microsoft applies the engine and operating system updates. The guaranteed service level is stronger than the infrastructure agreement, and it improves further when zone redundancy is switched on.

Keeping the work means infrastructure as a service: a virtual machine with SQL Server installed, managed by your team. You patch the operating system, install the engine updates, schedule backups, configure high availability and monitor the storage. Azure's page is blunt that the infrastructure agreement covers only the infrastructure, so database availability becomes something you build, for example with an Always On availability group on an extra machine.

## What a managed engine still leaves with you

Managed does not mean nothing remains. The provider runs the host, the engine binaries, the backups and the patching. The customer still owns the schema, the indexes, the queries, the logins, the firewall rules, the network path, and the data.

There is also a feature boundary. Azure's page gives a concrete example: CLR is not supported in Azure SQL Database but is supported in Azure SQL Managed Instance. The same page notes that SQL Managed Instance offers almost the whole SQL Server feature surface for migrations, with nearly complete parity, while a SQL Server virtual machine gives the customer the whole engine to configure. When an application vendor depends on a specific engine setting or an unsupported assembly, that requirement eliminates a product before price is discussed.

## Self-managed on a VM keeps the whole engine

SQL Server on an Azure virtual machine is the lift-and-shift option. The engine is the same engine, the operating system access is the same, and the maintenance calendar is yours. You decide when updates run, you set the recovery model, you can stop and restart the service at will, and the engine configuration is entirely yours.

That control is what the claims vendor needs. It is also what costs the bureau two servers' worth of patch windows. A migration from an on-premises SQL Server to a virtual machine is close to moving databases between two servers; the same page describes it as no different from a move between on-premises servers. Moving to a managed instance is easy as well, but some changes may be needed first.

| Option | Engine control | Patching and backups | Fits |
|---|---|---|---|
| SQL Database | Engine settings only | Provider | New cloud applications |
| SQL Managed Instance | Near full, instance scoped | Provider | Existing applications, minimal change |
| SQL Server on a VM | Full, including OS | Customer | Custom engine settings, OS access |

## Deployment options and the cost of each

Within the managed family there is more than one shape. Azure SQL Database offers a single database with its own resources, an elastic pool where several databases share a pool of resources, and hyperscale and serverless options. Elastic pools are aimed at multitenant applications where many databases have variable and unpredictable usage.

The cost comparison is not only the list price. A platform service includes administration features in the price; an infrastructure service has a base price for the infrastructure and the license, and then adds the time and staff to run it. Azure's page puts the trade that way: with the infrastructure option you invest extra time and resources in management, while the platform option includes administration features. The page also notes both options allow pausing resources to reduce cost.

Size and tier selection is its own decision. Azure SQL Database sells compute through a vCore model or a bundled DTU model, and the service tiers differ in the resilience they offer. A team that picks the smallest tier for a claims database with an overnight batch usually pays for the mismatch in query timeouts and then moves up anyway. Measure the peak transaction rate and the working set first, choose a tier, and consider a reservation for the compute once the tier has been stable for a quarter.

```sql
CREATE TABLE claim (
  claim_id    INT PRIMARY KEY,
  policy_no   VARCHAR(20) NOT NULL,
  opened_on   DATE NOT NULL,
  status      VARCHAR(12) NOT NULL
);
```

```json
{
  "claim_id": 4821,
  "policy_no": "NW-2291",
  "opened_on": "2027-01-02",
  "lines": [{"code": "WATER", "amount": 1250.00}]
}
```

The two blocks hold the same claim. The relational version enforces the columns and joins cleanly to a policy table. The document version nests the lines and lets the next claim carry different fields. Most estates need both, and the decision is per store, not per organization.

:::exam-lens Relational fit and the delegation line

Objective 1.9 covers classifying a database and then deciding who runs it. Use two rules. First, classify by the query the application makes: joins and transactions point to relational, single-key lookups or nested documents point to non-relational. Second, classify the operating model by who patches and backs up: the provider in a managed service, your team on a virtual machine. The common wrong turn is assuming a managed service supports every engine feature, when a specific assembly or engine setting can force the self-managed option. A second wrong turn is treating a higher service level agreement as automatic on infrastructure as a service; it covers the host, not your database.

:::
