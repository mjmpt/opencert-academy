---
id: pcdb-l-014
exam: gcp-pcdb
exam_version: Exam guide v1.2
objective_ids:
- gcp-pcdb-1.4
lang: en
title: Choose Spanner for distributed relational consistency
summary: Evaluate Spanner when relational transactions, distribution, scale, and availability requirements exceed
  a single-region design.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/spanner/docs/editions-overview
  title: Spanner editions overview
  checked: '2026-12-13'
  expect:
  - Spanner editions overview
- url: https://docs.cloud.google.com/spanner/docs/overview
  title: Spanner overview
  checked: '2026-12-13'
  expect:
  - Spanner simplifies your data architecture by bringing together relational, key-value, graph, and vector search
    workloads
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
A travel platform keeps reservations in a relational database. It is expanding into several regions, and a booking may be updated by services in more than one location during a disruption. The architecture team must decide whether to extend its existing regional database pattern or adopt a distributed relational service that can support the transaction and availability requirements.
:::

## What you need to know

### Treat distribution as a requirement with a price

Spanner is a relational database service designed for horizontal scale and distributed operation. Its role in a design is not simply “a larger SQL database.” It is relevant when the application needs relational data and transactions while also requiring distribution across regions or substantial scale. A team should first identify the consistency guarantees the application needs, the geographic placement of users and data, the recovery objectives, and the behavior expected during failures.

The word global can lead to weak architecture decisions if it is treated as a goal by itself. A service spanning regions introduces placement choices, replication behavior, latency considerations, and cost. A booking flow that needs a transactionally consistent view may justify those tradeoffs. A small internal inventory tool with one user region and modest load may not. The best-fit decision compares the business impact of stale or unavailable data with the complexity and expense of distributed operation.

Spanner editions organize capabilities and configuration options. The correct edition and instance configuration depend on the workload and required features. Review the current edition documentation before making a feature or cost claim, since product offerings can change. Avoid carrying an old design's assumptions into a new deployment. Record the required capabilities in plain terms, then map them to the currently available edition and configuration.

### Model the transaction before selecting the service

Write down the user-visible operation that must be atomic. For a reservation, it might include marking a seat unavailable, creating a booking, and recording a payment authorization reference. Then ask which records must change together, whether concurrent requests can race, and what the user sees when the request is retried. A service with relational transactions can address data consistency, but application code must still use transaction boundaries and handle conflicts, timeouts, and retries correctly.

The data model also matters. Relational schemas can be useful for entities with clear relationships and integrity needs. Distributed systems require deliberate key and access-pattern design. A poorly chosen primary key or a hot row can undermine throughput even when the underlying service supports scale. Validate schema choices with production-like request patterns. Do not select Spanner solely because a slide says “unlimited scale”; the workload still has limits, practical bottlenecks, and capacity costs.

### Compare with regional relational alternatives

Cloud SQL or AlloyDB may fit a relational application that primarily operates in one region or can accept a regional topology. They can provide a less complex choice for an organization whose users, writes, and recovery requirements fit that pattern. Spanner becomes more compelling when the service needs distributed relational behavior across locations or a scale profile that the regional design cannot meet economically or operationally.

This is not a ranking from basic to advanced. It is a fit decision. A regional database with a well-tested disaster recovery design can be better than a distributed service if the required recovery objectives are satisfied. Conversely, adding application-level dual writes across independent regional databases can create consistency hazards that a purpose-built distributed relational architecture may avoid. Compare the total design, including application logic and operational burden, not product names alone.

### Include organizational constraints

The team must examine data residency rules, identity boundaries, network topology, audit requirements, change controls, and staff experience. A globally distributed database does not automatically authorize storing every field in every location. Determine where data is placed and which organizational policy governs it. Ensure that developers understand how to test failover and how to interpret latency during normal and degraded operation.

A cost estimate should reflect the chosen edition, instance configuration, nodes or processing capacity, storage, network use, and expected growth. Price is only one decision dimension, but ignoring it can turn a technically successful pilot into an unapproved production design. Compare the projected service cost with the operational cost of alternatives, including on-call work and custom replication code. The comparison should use the same workload and recovery assumptions for every candidate.

## How it works in practice

The travel platform begins with a booking consistency statement: two customers must not both obtain the same seat, and a successful booking must remain visible to the support team after an application retry. The team identifies the records involved, sketches transaction boundaries, and makes a table of read and write patterns. It distinguishes global user access from global writes. Users in many countries do not automatically require every write to occur from every region.

A practical selection matrix keeps the architecture discussion grounded:

| Requirement | Regional relational option | Spanner candidate |
|---|---|---|
| Data model | Relational tables and SQL | Relational tables and SQL |
| Geographic design | A regional primary with a planned recovery pattern | Distributed configuration selected for required locations |
| Transaction concern | Application and service transaction behavior within the selected topology | Distributed relational transactions aligned to application boundaries |
| Main validation | Regional capacity, failover, backup, and client reconnection | Schema and key behavior, transaction retries, placement, latency, and cost |
| Suitable when | Regional operation meets availability and recovery objectives | Distributed operation is justified by consistency, scale, or availability needs |

The team then prototypes the critical booking transaction. It sends concurrent requests for the same seat, injects supported client-side timeouts, and confirms that retries do not create duplicate bookings. It tests a read from the support workflow after a successful write. These tests are written against documented service behavior and the actual client library, rather than relying on a simplified demonstration that has no concurrency.

Engineers also test the access path from each application environment. They verify service identity permissions, private or approved network connectivity, connection behavior, and audit visibility. The security review maps customer fields to residency and retention rules. If a location is excluded by policy, the design must show how placement and access satisfy that restriction. A diagram should label both the location and the data responsibility, not only the application endpoint.

For availability, the team defines what “available” means to a traveler and support operator. It sets measurable latency and error targets, then exercises the recovery procedures in a controlled environment. It checks which actions are automatic and which require an operator. The runbook gives clear instructions for monitoring the service and for handling an application retry storm. A database's distributed architecture does not remove the need for application timeouts, bounded retries, and user-facing error handling.

Finally, the team estimates cost under a baseline month and a seasonal peak. It includes the selected configuration and projected data growth, then tests whether lower demand periods change the operating choice. The decision record names the capability that requires Spanner, the alternative that was evaluated, and the condition that would trigger a future reassessment. That statement makes the selection reviewable when the workload or product options change.

:::predict During a booking peak, a transaction updates a reservation and inventory record from two regions; the regional design has produced conflicting retries, and the forecast requires multi-region placement with relational transactions. What evidence would justify evaluating Spanner over simply adding read replicas?

The decision hinges on the transaction boundary, consistency requirement, geographic placement, and recovery objective. Read replicas can help read distribution but do not by themselves resolve the stated multi-record write consistency problem. Evaluate Spanner editions, regional topology, latency, and cost against measured booking behavior, then test the transaction and failure scenarios.
:::

```oca-lab
{
  "id": "pcdb-014-spanner-fit",
  "type": "branch",
  "title": "Assess the booking transaction",
  "start": "pcdb014-a",
  "nodes": {
    "pcdb014-a": {
      "prompt": "Booking conflicts appear during a regional outage. Traces show reservation and inventory writes must commit together, with callers in three regions. What should architecture document first?",
      "choices": [
        {
          "label": "Define the transaction invariant, placement needs, recovery target, and latency budget",
          "verdict": "best",
          "outcome": "Booking conflicts appear during a regional outage. Traces show reservation and inventory writes must commit together, with callers in three regions. What should architecture document first?: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "These facts establish whether distributed relational consistency and availability justify the added topology and cost. Use the invariant as the testable decision criterion.",
          "next": "pcdb014-b"
        },
        {
          "label": "Add read replicas to the current regional database",
          "verdict": "avoid",
          "outcome": "Booking conflicts appear during a regional outage. Traces show reservation and inventory writes must commit together, with callers in three regions. What should architecture document first?: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "Read replicas may distribute reads but do not establish atomicity for the two writes in the incident. First document the write transaction and consistency requirement."
        }
      ]
    },
    "pcdb014-b": {
      "prompt": "Select discriminating validation",
      "choices": [
        {
          "label": "Choose the largest edition because global usage is forecast",
          "verdict": "avoid",
          "outcome": "Select discriminating validation: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "A broad forecast does not establish capacity or edition fit. Size the candidate using measured workload and documented edition capabilities."
        },
        {
          "label": "Prototype the reservation transaction and failure cases against a candidate Spanner topology",
          "verdict": "best",
          "outcome": "Select discriminating validation: record the selected diagnostic and evidence in the change or incident record.",
          "explain": "A representative transaction and failure test can measure correctness and latency under the actual placement requirement. Compare results and operating cost with the current design."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Choosing a distributed database because users are global.** Confirm whether global writes or transaction guarantees are actually required.
- **Assuming distribution eliminates application retries.** Implement bounded retries and idempotent request handling for transient failures.
- **Ignoring schema and key design.** Test access patterns and concurrency instead of assuming horizontal scale fixes hot spots.
- **Comparing only product list prices.** Include capacity, storage, network, staff effort, and custom replication costs.
- **Treating a regional service as automatically inadequate.** Check whether its availability and recovery design already meets the business objective.
- **Assuming a globally available service meets every residency rule.** Validate placement and policy for each sensitive data class.
:::

:::exam-lens Exam focus
- Identify the business requirement that makes distributed relational operation appropriate.
- Compare Spanner with regional relational services using geography, scale, consistency, and operating needs.
- Connect a relational transaction boundary to the application's actual consistency requirement.
- Include schema, latency, recovery, residency, identity, and cost in the choice.
- Recognize that global access alone does not prove a distributed write architecture is necessary.
:::

## Summary

- Spanner is a distributed relational option for workloads whose requirements justify that architecture.
- Begin with business operations, transaction boundaries, locations, and recovery objectives.
- Regional relational services remain suitable when their topology meets the requirements.
- Test keys, concurrency, retries, latency, residency, and cost with realistic access patterns.
- Select the current edition and configuration from documented needs, then record the rationale.
