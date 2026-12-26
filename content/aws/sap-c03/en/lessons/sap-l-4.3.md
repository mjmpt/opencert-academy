---
id: sap-l-4.3
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-4.3]
lang: en
title: "Business continuity and resiliency requirements: blast radius, fault isolation and graceful degradation"
summary: "Redundancy without isolation still shares fate. Change is a failure class needing blast radius control. Retries without budgets amplify outages. Degradation priorities are product decisions made in advance. Controlled failure turns resilience claims into measurements."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS)"
    checked: 2026-12-10
    expect: ["well-architected framework"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-what-ec2-auto-scaling.html
    title: "Amazon EC2 Auto Scaling (AWS)"
    checked: 2026-12-10
    expect: ["auto scaling"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
    title: "Replicating objects (Amazon S3)"
    checked: 2026-12-10
    expect: ["replication"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
    title: "What is AWS Backup (AWS)"
    checked: 2026-12-10
    expect: ["aws backup"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
    title: "Choosing a routing policy (Amazon Route 53)"
    checked: 2026-12-10
    expect: ["routing policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A platform survives single server failures but a deployment error once propagated to every account, a downstream dependency outage cascaded into checkout failures, and one noisy tenant consumed shared capacity for everyone. Leadership asks for continuity requirements that limit blast radius by design, degrade gracefully under dependency failure, and isolate tenants. You need resilience patterns beyond simple redundancy.
:::

## What you need to know

### Fault isolation and blast radius design

Blast radius is the set of components one failure can affect. Fault isolation shrinks it deliberately: Availability Zone separation for infrastructure faults, account separation for configuration and credential faults, Region separation for regional faults, and cell based architecture for tenant faults where one cell serves a bounded tenant subset and a defective deployment touches only that cell. Bulkheads reserve capacity per tenant or per traffic class so noisy neighbours cannot consume the whole pool. Rate limits and quotas per client bound the damage a single integration or tenant can inflict on shared dependencies such as a database connection pool.

Deployment blast radius deserves equal attention. A pipeline that releases to every Region and account at once converts a bad change into an estate wide incident. Progressive delivery with canary accounts and Regions, automated rollback on error budget burn, and schema changes that are backward compatible during rollout shrink change blast radius. The scenario deployment error propagated everywhere because promotion speed outran observability. Resilience requirements therefore pair infrastructure isolation with change isolation, and both are expressed as measurable rollout and failure containment rules.

Blast radius thinking extends to data and security failures that infrastructure isolation alone does not bound. A credential compromised in one account must not reach regulated data in the scope segregated account, which is why account boundaries, permission sets and SCP caps form a security blast radius alongside zone boundaries. Data replication propagates logical corruption faithfully, so a bad deployment that writes erroneous records replicates them to standby copies before detection, and recovery then depends on point in time restore rather than failover. Retention of clean restore points before each risky change class, with tested restore paths, bounds that data blast radius. Tenant isolation has a data dimension as well, because caches and search indexes shared across tenants can leak one tenant correctness failure into another tenant experience even when compute is segregated. Bulkhead capacity reservations protect performance, while per tenant encryption keys and access policies protect confidentiality, and both belong in the isolation matrix per failure class. Business continuity requirements are therefore written as a matrix crossing failure classes such as zone, Region, account, deployment, dependency, tenant and data corruption, with a bounding mechanism and a verification exercise named for every cell leadership funds. That matrix, reviewed after each major incident and architecture change, is the continuity design. Anything shorter is a slogan about redundancy.

### Graceful degradation and dependency failure behaviour

Systems depend on dependencies that will fail slowly, partially or misleadingly. Graceful degradation defines in advance which features shed load first, which caches serve stale data, and which queues absorb work while a dependency recovers. Timeouts on every dependency call prevent thread pools exhausting on a hung service. Retries use backoff with jitter and budgets so a failing dependency is not hammered into total collapse by well meaning clients. Circuit breakers open after repeated failures, fail fast for a cooling period, and half open to probe recovery, protecting both caller and callee.

Caches and queues are degradation tools with explicit staleness acceptance. Serving stale catalogue data during a database event preserves revenue while freshness alarms notify operators. Queueing orders during a payment provider outage preserves intake while processing delays are communicated. Load shedding protects the highest priority traffic by rejecting lower priority requests with clear signals rather than collapsing all requests equally. Each degradation path needs a product decision recorded in advance, because inventing priorities during an incident produces arbitrary customer impact.

### Resilience verification through controlled failure

Resilience claims are verified by breaking things on purpose in bounded ways. Game days inject zone evacuation, dependency latency, throttling and deployment faults in staging and then production with blast radius controls and abort criteria. Chaos experiments against steady state hypotheses measure whether checkout success rate, latency and error budgets hold under the injected fault. Architecture reviews map each dependency with its failure behaviour, timeout, retry budget and degradation path. Chaos results feed backlog items with the same priority as feature work, because an untested degradation path is a guess.

Continuity also covers people and process. Runbooks for dependency failure, tenant isolation breaches and bad deployments are rehearsed, on call access spans accounts through Identity Center permission sets, and status communication templates exist before they are needed. Business continuity requirements are finally expressed as measurable service level objectives for availability, latency and durability, with error budgets governing release speed. The professional resilience design therefore exceeds redundancy checklists: it bounds blast radius in infrastructure and change, scripts degradation per dependency, and verifies behaviour by controlled failure.

## How it works in practice

Bound the deployment blast radius, add timeouts and circuit breaking, and rehearse dependency failure. The command block sets an alarm shape for error budget burn that gates promotions.

```bash
aws cloudwatch put-metric-alarm --alarm-name checkout-error-budget-burn --namespace AWS/ApplicationELB --metric-name HTTPCode_Target_5XX_Count --statistic Sum --period 300 --threshold 50 --comparison-operator GreaterThanThreshold --evaluation-periods 1 --alarm-actions arn:aws:sns:us-east-1:111122223333:platform-alerts
```

Step 1: map blast radius per failure class: zone, Region, account, deployment, tenant and dependency. Assign isolation mechanisms and owners per class in the architecture record.

Step 2: convert the pipeline to progressive delivery across canary accounts and Regions with automated rollback on error budget signals, and make schema changes backward compatible across the rollout window.

Step 3: set timeouts, retry budgets with jitter, and circuit breakers on every dependency caller, and implement the agreed degradation matrix: stale cache serving, queue intake during payment outage, and priority load shedding.

Step 4: run a game day that kills a downstream dependency and a tenant overload together, verify the steady state hypothesis, and convert gaps into backlog items before the next production rollout.

### Comparison

| Resilience lever | Bounds which failure | Product decision needed |
| --- | --- | --- |
| Account and cell isolation | Configuration, credential and tenant faults | Tenant grouping and cell size |
| Progressive delivery | Bad deployment blast radius | Canary scope and rollback triggers |
| Timeouts and circuit breakers | Hung or failing dependency cascade | Cooling period and probe behaviour |
| Queue intake during outage | Downstream processing failure | Acceptable delay communicated to customers |
| Stale cache serving | Data tier degradation | Maximum staleness the business accepts |

:::predict A deployment error reached every account at once, and one tenant's retries consumed the shared database pool during a downstream outage. Which resilience boundaries should the platform team change first?
Limit the blast radius at both change and request boundaries. Roll out through a canary account or cell, observe the user-facing error and saturation signals, and stop or roll back before wider promotion if the change degrades service. Add per-tenant rate limits and connection-pool budgets so one tenant cannot consume shared capacity. Define which checkout functions degrade gracefully when the downstream dependency is unavailable. Redundancy alone would not have contained either the estate-wide deployment or the noisy-neighbour load.
:::

:::warning Common pitfalls
- Releasing one change to every account and Region simultaneously with no error budget gate.
- Retrying a failing dependency aggressively until both systems collapse together.
- Sharing one capacity pool across tenants with no per tenant limits.
- Inventing degradation priorities during an incident instead of deciding them in advance.
- Claiming resilience from redundancy diagrams without controlled failure exercises.
:::

:::exam-lens Exam focus
- Shrink blast radius by zone, account, cell, tenant and deployment scope.
- Deliver changes progressively with automated rollback on error signals.
- Bound every dependency call with timeouts, retry budgets and circuit breakers.
- Predefine graceful degradation per dependency and traffic class.
- Verify resilience with game days against steady state hypotheses.
:::

## Summary

- Redundancy without isolation still shares fate.
- Change is a failure class needing blast radius control.
- Retries without budgets amplify outages.
- Degradation priorities are product decisions made in advance.
- Controlled failure turns resilience claims into measurements.
