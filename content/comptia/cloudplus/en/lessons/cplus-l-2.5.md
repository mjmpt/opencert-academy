---
id: cplus-l-2.5
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-2.5]
lang: en
title: "From a requirements list to a sized, priced resource set"
summary: "Turns a list of storage, performance, security, cost, availability, compliance, network and compute requirements into specific resources, with the quota and sizing arithmetic shown."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/azure/architecture/framework/
    title: "Microsoft Azure Well-Architected Framework (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "as solution architects, you want to build reliable, secure, and performant workloads that maximize the value of investment in azure infrastructure."
      - "reliability ensures that the workload meets the uptime and recovery targets by building redundancy and resiliency at scale."
  - url: https://cloud.google.com/docs/overview
    title: "Google Cloud documentation overview (Google Cloud)"
    checked: 2027-01-02
    expect:
      - "projects any google cloud resources that you allocate and use must belong to a project."
      - "the google cloud cli lets you manage development workflow and google cloud resources directly from the command line."
  - url: https://learn.microsoft.com/en-us/azure/quotas/quotas-overview
    title: "Azure quotas overview (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "many azure services have quotas, which are the assigned number of resources for your azure subscription."
      - "there's no cost associated with requesting a quota increase."
      - "non-adjustable quotas : these are quotas which have a hard limit, usually determined by the scope of the subscription."
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Pelmore Dairy writes down what the sensor platform needs

Pelmore Dairy collects temperature and humidity readings from 1,400 tank and cold-room sensors every 30 seconds. The current vendor platform is being replaced, and the operations board has written a requirements list rather than a shopping list: two years of readings kept online and encrypted, nightly batch summaries finished before the 05:00 shift, weekly reports run in the provider's managed warehouse, all data kept in the country of origin, a monthly spend ceiling, and no single server whose failure stops intake. The platform engineer must now turn that list into named resources, a region, a monthly price estimate and a quota check before the board signs.

:::

## Each requirement becomes a decision, not a product

A requirements list is useful only when every line has a test. The board's six lines become seven decisions: the account ownership line is added because the boundary has to be chosen before anything is deployed.

| Requirement | Decision it forces | Test it must pass |
|---|---|---|
| Two years of readings online, encrypted | Object storage with lifecycle tiering and encryption at rest | Oldest reading still readable in one request |
| Nightly batch done by 05:00 | Batch compute sized to finish inside the window | Job completes with margin before the deadline |
| Weekly reports in a managed warehouse | Managed analytics service, no server to patch | Report owner can run it without infrastructure access |
| Data stays in the country | Region and zone chosen inside the border | Storage and compute in the same approved geography |
| Monthly spend ceiling | Metered services, budget alert, no idle reserved capacity | Forecast within ceiling at 1.5 times current volume |
| No single server failure stops intake | Two instances in each of two zones, health checks, queue between intake and processing | One instance stopped, readings still accepted |
| Operations team owns the account | Project or subscription boundary, identity and billing ownership | Named owner for identity, billing and data |

The Well-Architected Framework describes the same work as five pillars: reliability, security, cost optimization, operational excellence and performance efficiency. The pillars help when the board asks why a requirement costs money. Reliability ensures the workload meets uptime and recovery targets through redundancy at scale; security covers protection of data; cost optimization keeps spending inside budget; performance efficiency covers scaling and testing changes. A requirement that maps to no pillar is usually a preference rather than a constraint.

## Projects, subscriptions and the account boundary

Every provider groups resources into an ownership boundary before anything is deployed. On Google Cloud, every resource you create sits inside a project, and the project is the organizing entity for its permissions, settings and metadata. Each project maps to a single billing account, and several projects can bill the same account, so the project is the unit that carries cost and permissions. On Azure the comparable boundary is the subscription, and quotas are assigned per subscription.

Choosing the boundary early prevents a later migration. Put the sensor platform in its own project or subscription so the board can see its bill alone and so the operations team's permissions stop at the edge of the platform. If the platform must later reach another system, cross-project access is granted deliberately, for example through shared VPC or peering on Google Cloud, not by putting everything in one project.

Location rules follow the same pattern. On Google Cloud, a zone is the failure domain and some resources cannot leave it: a disk can only attach to a computer in the same zone, so a design that spreads instances across zones must also plan how storage is shared or replicated. Global resources such as networks and disk images sit above that line. The same idea on Azure is the region and availability zone pair, and the compliance requirement fixes which of them are allowed.

## Quotas are requirements too

A quota is the assigned number of a resource for a subscription, such as virtual machines, storage accounts or networking resources. Providers set quotas to protect customers from mistaken consumption and from unexpected demand. Every subscription starts with a default value for each quota, and a design that ignores them fails at deployment time, not at design time.

Azure separates adjustable quotas, where an increase can be requested, from non-adjustable quotas with a hard limit usually set by the subscription scope. Requesting an increase carries no cost; charges come from the resources used. That makes the quota check cheap to do early: list the counts the design needs, compare them with current usage, and request increases for the adjustable ones before the change window. The quotas page also supports alerts when usage reaches a threshold, which turns a surprise failure into a warning.

```text
pelmore intake estimate
readings per day   = 1400 sensors x (86400 / 30 s) = 1400 x 2880 = 4,032,000
bytes per reading  = 120 bytes average
daily volume       = 4,032,000 x 120 = 483,840,000 bytes = 483.8 MB
two years          = 483.8 MB x 730 days = 353.2 GB before replication
instances needed   = 2 zones x 2 instances = 4 compute instances
batch window       = 02:00 to 05:00 = 3 hours
batch rate         = 483.8 MB / 10800 s = 44.8 KB per second average
```

The arithmetic says the platform is small in compute and moderate in storage. Four instances, a managed warehouse and about 350 GB before replication is a modest design; the risk is in the deadline and the compliance rule, not the size. That conclusion is what the board needs from the sizing exercise.

## Presenting the set with the price and the quota check

The finished design names each resource, its size, its region, the requirement it serves and its estimated monthly cost. The estimate below uses invented unit prices for the exercise; a real submission would quote the provider's price list on the day.

```text
monthly estimate (example unit prices)
  4 compute instances x 78          = 312
  object storage 530 GB x 0.02     = 10.60
  managed warehouse, small tier     = 240
  network egress, 50 GB x 0.09      = 4.50
  total                             = 567.10 per month
  ceiling                           = 700 per month, headroom 132.90
quota check
  compute instances required 4, current usage in region 18, default quota 20
  -> request quota of at least 22, then add a documented safety margin
```

The two-year raw volume is about 353.2 GB using decimal units, before replication and overhead. At 1.5 times the current volume, the storage requirement is about 529.8 GB. The revised 530 GB estimate is still below the monthly ceiling in this example. The quota example also needs at least 22 instances if 18 are already in use and the design adds four, before any safety margin. Request a quota that covers the planned peak rather than choosing 40 without a stated reason.

## When the requirements conflict

Requirements sometimes collide, and the design must show the trade rather than hide it. A low cost ceiling can conflict with a strict availability requirement, because two zones cost more than one. A compliance rule can conflict with a managed service that is not offered in the approved region. When that happens, write the conflict down, name the requirement that wins, and record who accepted the trade. A design that quietly drops a requirement to fit the budget fails review later, usually after the money is spent.

:::exam-lens Turning requirements into resource choices

Objective 2.5 gives you a set of requirements and asks for the right resources. The decision rule: translate each requirement into a testable property before choosing a product. Compliance fixes the region and often the storage type. Availability fixes the number of zones and instances. Performance fixes the batch window or throughput. Cost fixes the ceiling and rules out idle reserved capacity. Security fixes encryption and access boundaries. Then check quotas against the chosen counts. The common wrong turn is picking a large instance size to answer a performance requirement that is really about parallelism or a time window, or ignoring the quota that the design will hit in the chosen region.

:::
