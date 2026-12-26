---
id: sap-l-3.1b
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-3.1]
lang: en
title: "Pricing models beyond compute: licensing, managed service pricing and commitment strategy"
summary: "Different services charge on different meters. Licence cost can dominate database total cost. Commitments follow proven steady meters, reviewed per service. Transfer and NAT processing are first order cost designs. Showback with effective prices changes team behaviour."
origin: ai-draft
sources:
  - url: https://aws.amazon.com/pricing/
    title: "AWS pricing (AWS)"
    checked: 2026-12-10
    expect: ["pricing"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans (AWS)"
    checked: 2026-12-10
    expect: ["savings plans"]
  - url: https://docs.aws.amazon.com/cur/latest/userguide/what-is-cur.html
    title: "Cost and usage reports (AWS Data Exports)"
    checked: 2026-12-10
    expect: ["cost and usage reports"]
  - url: https://aws.amazon.com/ec2/pricing/on-demand/
    title: "Amazon EC2 On-Demand pricing (AWS)"
    checked: 2026-12-10
    expect: ["on-demand", "pricing"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
    title: "Managing costs with AWS Budgets (AWS)"
    checked: 2026-12-10
    expect: ["aws budgets"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
Finance reviews a cloud bill that grew faster than revenue. Compute discounts cover only part of the estate, premium database licences dominate one workload, data transfer charges surprise two teams, and nobody can explain which commitments apply to which accounts. You need a pricing architecture review that extends beyond EC2 instances to licences, managed services and transfer line items, with a strategy for what to commit and what to keep flexible.
:::

## What you need to know

### Service pricing shapes differ and drive design

Each AWS service prices differently, and the architecture controls the meter. EC2 prices time and shape. RDS prices instance hours plus storage and I/O depending on engine and options, with Aurora pricing that separates instance hours from storage and I/O and offers an I/O optimized option for I/O heavy databases. DynamoDB prices requests and storage under on demand billing, or provisioned capacity units under provisioned billing. Lambda prices requests and GB seconds. S3 prices storage by class, requests, and data transfer out. Load balancers price hourly plus usage units. NAT gateways price hourly plus data processing. A design that optimises only instance hours misses the meters that dominate particular workloads.

Licence models interact with service choice. Commercial database engines carry licence cost inside RDS pricing for Oracle and SQL Server options, while Aurora and open source engines avoid some licence premiums. BYOL models for certain products shift licence ownership to the customer. Windows instances price the licence inside hourly rates in most Regions. Moving a licence heavy workload to an open source compatible managed service is a legitimate cost architecture decision when compatibility testing supports it, just as rightsizing is. The exam expects candidates to read the pricing model of the service in the stem before recommending a discount mechanism.

Licence analysis deserves the same meter discipline as compute analysis because licence premiums hide inside hourly prices where engineers rarely look. A database engine with a small instance premium in a test can dominate total cost at production I/O and storage shape, so engine comparisons must price the full workload pattern including Multi AZ duplication, replicas, backup storage and data transfer. BYOL arrangements shift licence cost to customer owned agreements whose compliance terms constrain cloud placement and instance mobility, which can erase apparent savings when workloads need to move shapes or Regions. Windows and commercial Linux premiums inside EC2 pricing follow the same rule, relevant when a fleet standard was chosen for familiarity rather than total cost. Migration to open source compatible managed engines therefore starts with compatibility evidence, query pattern testing and licence obligation review, then reprices the whole meter stack. The exam expects cost questions to be answered at total workload cost level, and licence heavy stems are designed traps for candidates who optimise only the instance hour line.

### Commitment strategy across the estate

Commitments should follow proven, steady consumption at the organisational level, visible through Cost and Usage Reports joined with tags. Compute Savings Plans and Reserved Instances cover EC2 and related compute families. RDS Reserved Instances discount database instance hours for a shape commitment. Amazon S3 storage pricing has no general commitment discount comparable to compute, so storage cost work follows class and lifecycle design instead. Enterprise discount programmes and private pricing agreements are negotiated constructs whose architecture implication is simply to keep consumption in the committed services and Regions the agreement covers.

Strategy failures mirror single instance failures at estate scale. Committing in the wrong account structure can strand discounts if usage moves between accounts without sharing settings understood. Committing to a service the roadmap will exit wastes money for the term. Buying commitments before rightsizing and before data transfer paths are fixed discounts the wrong meters. A central review cadence recomputes coverage by service and account, retires commitments that no longer match the roadmap, and keeps flexible On Demand cover for genuinely variable growth. Architecture decision records state which meters are committed, which stay flexible and why.

### Designing consumption so pricing works in your favour

Consumption shaping is architecture. Batch windows can use Spot and lower cost storage classes. Stateless tiers scale to zero outside business hours where the product allows. Serverless services remove idle cost for spiky event workloads at the price of per request economics at high steady rates, so the crossover point is computed from request volume rather than assumed. Data transfer design, covered in the next lessons, often matters more than instance discounts for data heavy systems. Observability cost also belongs in the review, because high volume logging and metrics retention are legitimate but unmanaged costs.

Forecasting closes the loop. Budgets with alerts catch runaway consumption before month end. Anomaly detection flags spikes by service, account and tag. Showback reports using CUR tags attribute effective discounted prices to teams, which changes behaviour more reliably than lectures about waste. The professional pricing answer therefore covers far more than EC2: licence aware engine choice, per service meters, organisational commitment coverage, consumption shaping and financial observability, each reviewed on a cadence.

## How it works in practice

Rebuild the bill review from cost and usage data by service meter and tag. The command block queries cost by service for the commitment review.

```bash
aws ce get-cost-and-usage --time-period Start=2026-11-01,End=2026-12-01 --granularity MONTHLY --metrics UnblendedCost --group-by Type=DIMENSION,Key=SERVICE --region us-east-1
```

Step 1: export cost and usage reports and decompose spend by service meter: compute hours, database hours and I/O, storage by class, requests, data transfer out, NAT processing and load balancer usage. Name the top five meters per account.

Step 2: for licence heavy databases, test an Aurora or open source compatible migration path in staging with full application compatibility and performance checks. Price the move on total meter cost, not instance hours alone.

Step 3: compute commitment coverage per service from steady usage, purchase centrally for the organisation, and confirm discount application across accounts in the bill. Retire or avoid commitments for services on the exit roadmap.

Step 4: set Budgets and anomaly alerts per account and tag, publish showback with effective prices, and review meters quarterly as architecture changes move consumption between services.

### Comparison

| Cost meter | Main design lever | Commitment fit |
| --- | --- | --- |
| Compute instance hours | Rightsizing and purchase model mix | Savings Plans or Reserved for proven baseline |
| Database hours, storage and I/O | Engine choice, Aurora options, instance sizing | RDS Reserved for steady database shapes |
| Storage volume and requests | Storage class and lifecycle design | No broad commitment, class discipline instead |
| Data transfer and NAT processing | Path design with endpoints and caching | Fix paths before committing anything else |
| Requests and GB seconds in serverless | Request volume and memory sizing | Compute crossover analysis, not blind migration |

:::predict A database runs continuously with predictable demand, while a development fleet is used only during business hours and can be stopped. Which purchasing plan best fits this evidence?
Evaluate a commitment for the steady database baseline after confirming engine, region, and sizing assumptions. Schedule the development fleet to stop outside working hours and measure the reduced usage before buying any additional commitment.
:::

:::warning Common pitfalls
- Discounting EC2 hours while licence heavy database pricing dominates the bill untouched.
- Committing to a service the product roadmap exits next year.
- Optimising instance price while ignoring data transfer and NAT processing meters.
- Stranding discounts in accounts whose usage moved, with no coverage review.
- Migrating to serverless by slogan without computing the request volume crossover.
:::

:::exam-lens Exam focus
- Read the pricing meter of each service before choosing a lever.
- Include licence aware engine choices in cost architecture.
- Commit centrally against proven steady usage per service.
- Shape consumption by lifecycle, scale to zero and batch patterns.
- Review coverage, waste and top meters on a quarterly cadence.
:::

## Summary

- Different services charge on different meters.
- Licence cost can dominate database total cost.
- Commitments follow proven steady meters, reviewed per service.
- Transfer and NAT processing are first order cost designs.
- Showback with effective prices changes team behaviour.
