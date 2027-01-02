---
id: cplus-l-1.2
exam: cloudplus
exam_version: "V4 (CV0-004), launched 2024-09-24"
objective_ids: [cplus-1.2]
lang: en
title: "Regions, availability zones and the recovery targets behind them"
summary: "Explains what a region and a zone each isolate, where edge and bursting options sit, and how RTO and RPO decide between a hot, warm or cold recovery site."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Availability Zones (Amazon EC2)"
    checked: 2027-01-02
    expect:
      - "regions are separate geographic areas"
      - "multiple, isolated locations within each region"
      - "extension of an aws region in geographic proximity"
  - url: https://learn.microsoft.com/en-us/azure/reliability/availability-zones-overview
    title: "What are Azure regions and availability zones (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "an availability zone is a logical grouping of one or more physically separate datacenters within a region"
      - "availability zones are typically separated by several kilometers"
      - "each datacenter is assigned to a physical zone"
  - url: https://learn.microsoft.com/en-us/azure/architecture/framework/resiliency/backup-and-recovery
    title: "Backup and recovery (Microsoft Learn)"
    checked: 2027-01-02
    expect:
      - "recovery time objective (rto)"
      - "active-passive warm standby"
      - "recovery point objective (rpo)"
review:
  expert: { by: "Hermes technical review AI", date: "2027-01-02" }
  second: { by: "Hermes editorial review AI", date: "2027-01-02" }
status: published
---

:::brief Harborline Freight customs outage

Harborline Freight files customs paperwork from one region and one zone. During a provider maintenance window the zone loses power, and filings stop for four hours while the team restores from a snapshot taken the previous evening. The commercial director asks two questions at the review: how much filed data did we lose, and how long can we be down next time? The team has no answer for either, because nobody had written a recovery time target or a recovery point target before the outage.

:::

## What a region boundary isolates

A region is a separate geographic area. The Amazon EC2 documentation describes regions as separate geographic areas and availability zones as multiple, isolated locations inside each one. That phrasing carries the first rule: a zone sits inside a region, and a region is the unit that is isolated from other regions.

Isolation has consequences you can see in the console. Resources are tied to the region that holds them, and the provider does not copy them to other regions on its own. A snapshot, a disk image, or a database in one region stays there until you replicate or copy it. Microsoft's reliability guidance makes the same point from the other direction: a zone protects against the failure of a single location inside a region, while a region failure is a different problem with a different answer.

Choosing a region is therefore two decisions at once. One is placement: put compute near the users or systems that talk to it most. The other is compliance: the AWS page notes that a region may be selected to meet legal or other requirements, which is how data locality commitments turn into a map pin.

## Zones, zonal and zone-redundant resources

Inside a region, zones are built to fail independently. Azure treats a zone as the grouping of one or more datacenters that are physically separate inside a region, each with its own power, cooling, and network. Zones are usually several kilometers apart and normally within about 100 kilometers of one another, which keeps round-trip latency low enough for synchronous replication. Microsoft aims for inter-zone latency below roughly 2 milliseconds. That number matters because it sets what a synchronous copy costs you in response time.

The two providers draw one boundary differently, and it is worth remembering. An Amazon subnet must reside in a single availability zone, so an application that wants zone spread needs several subnets. Azure virtual networks and subnets span every availability zone in a region, so the network does not have to be sliced by zone. The same architectural goal, two different building blocks.

Azure also separates physical zones from logical zones. Every datacenter belongs to a physical zone, and each subscription maps those physical zones to its own logical numbers. Two subscriptions can label the same physical datacenter as zone 2 and zone 3. Microsoft notes that a mapping is fixed when a subscription is created, so two teams comparing "zone 1" across subscriptions may be comparing different halls. Use the CLI or the resource manager API when a design depends on the mapping.

| Resource pattern | What spans it | Failure it survives | What you still own |
|---|---|---|---|
| Zonal resource in one zone | One zone you select | Faults in other zones | Replication, routing, failover to another zone |
| Zone-redundant managed service | Two or more zones | One zone outage | Configuration, data model, access rules |
| Instances in several zones behind one endpoint | Two or more zones | One zone outage | Health checks, capacity per zone, failover logic |
| Nonzonal or regional deployment | Placement chosen by the provider | Nothing by design | Assume the resource may sit in the failed zone |

Microsoft's rule of thumb is simple: a resource survives the loss of one zone once it uses two or more. A resource that does not use zones, because the region lacks them or because of a configuration choice, may land in any zone, and you do not pick which one.

## Running at the edge and bursting past the region

Not every placement problem is solved by adding another region. AWS documents several location types between a region and a customer's own building. A local zone is an extension of a region placed near users, with its own internet connection and support for dedicated connections, which makes it useful for workloads that need low latency but still want the region's services. Wavelength zones put compute and storage at the edge of carrier 5G networks. Outposts place AWS services and hardware in a customer datacenter or colocation space. The common thread is a smaller failure domain and a shorter network path, in exchange for a smaller menu of services.

Two related terms complete the picture. Cloud bursting is the pattern where a workload runs on private infrastructure and overflows into public cloud capacity when demand exceeds what the private side can hold. It works only when the images, the network path, and the data are ready before the peak, so treat it as a capacity plan with a trigger, not as an emergency lever. Edge computing keeps processing close to where data is produced, so less traffic has to travel back to a central region. Multicloud tenancy means the same organization consumes more than one provider; the design work is identity federation, consistent naming, egress accounting, and a clear owner for each provider, because a second provider is also a second set of failure modes.

Availability monitoring belongs with these choices. Whatever pattern you pick, the health signal has to be measured from outside the thing that can fail: a synthetic transaction from another region, a check against the user-facing endpoint, and an alert that fires before users call. A dashboard hosted in the same zone as the workload reports its own outage as silence.

## Turning RTO and RPO into a site choice

Two targets drive the design. The recovery time objective states the longest outage the business can accept before operations must be back. The recovery point objective states the most data loss, expressed as time, that the business can accept. RTO looks forward from the outage to service restored. RPO looks backward from the outage to the last usable copy.

```text
rpo:  snapshots every 15 minutes, target 30 minutes
      worst_case_loss = 15 minutes  -> within target

rto:  dns_ttl 300 s + restore 2400 s + verify 600 s
      = 3300 s
      = 55 minutes  -> compare with target before signing off
```

A warm standby is not automatically too slow for a tight recovery target. Its actual RTO depends on what is already running, the capacity it can reach, traffic switching, and tested dependencies. Its RPO depends on the replication path and interval. A warm environment can reach an RPO measured in seconds and an RTO measured in minutes when those outcomes have been demonstrated, but the label alone proves neither. A reduced-capacity standby may need time to scale and may not meet a target that requires full capacity immediately. State the required capacity and measured failover times before comparing cost. Budget approval by itself does not rule warm standby out.

| Pattern | What runs in the secondary | Typical RTO | RPO depends on | Cost |
|---|---|---|---|---|
| Cold standby | Almost nothing until declared | Longest | Last backup copied out | Lowest |
| Warm standby | Infrastructure is already running at reduced capacity | Depends on measured scaling and failover | Replication path and interval | Medium, varies by capacity |
| Hot site | Full production capacity | Shortest | Synchronous or near real time replication | Highest |
| Backup and restore only | Storage, no standby environment | Longest, plus rebuild | Backup schedule | Lowest, slowest |

Replication strategy follows the RPO. Microsoft recommends synchronous replication across availability zones for high-priority data and asynchronous replication across regions for lower-priority data. Synchronous copies cost latency and buy a zero or near-zero loss window inside the region. Asynchronous copies keep latency low and leave a window equal to the replication interval, which is exactly the number the RPO has to cover.

:::predict A team copies its database to a second region every 30 minutes and tells the business the recovery point objective is zero. Is the claim consistent with the design?

No. Asynchronous replication leaves a window of up to the interval between copies, so the honest RPO is 30 minutes unless the last copy is written synchronously or the application can replay recent changes from a log. The fix is either a shorter interval with measured write amplification, or a synchronous path for the transactions the business cannot lose, or a written decision that 30 minutes of loss is acceptable.

:::

## Checking that the targets hold

A target that has never been exercised is an assumption. Microsoft's guidance calls for structured, tested, and documented disaster recovery plans aligned to recovery targets. Start with a controlled non-production exercise that includes the workload's dependencies, then use carefully scoped production failover tests where they are safe and approved. Record measured recovery times and data points. Test component-level targets as well as the whole workload. Partial failover deserves its own test, because it can keep part of a service running without declaring a full disaster.

Two details break recovery targets more often than the database does. The first is dependent steps that nobody wrote down: DNS records, traffic routing, connection strings, and certificate trust. The second is the plan itself. If the runbook and the credentials live only in the region that failed, the team cannot read them. Keep the documentation, scripts, and recovery assets in a location that survives the event they are meant for.

## Choosing recovery by the numbers you can defend

Work in this order. Classify the workload by business impact, derive an RTO and an RPO from that impact, then pick the cheapest pattern that meets both. A payroll service that must be back within an hour with almost no data loss needs a warm or hot pattern. A research archive that can be rebuilt from source over a weekend can live on backups and a cold site.

Then write down the assumptions the targets rest on: replication interval, restore speed measured in a drill, DNS time to live, and who declares a disaster. A target without those assumptions is a number in a slide. A target with them is a decision the team can defend in an audit and repeat during an incident.

:::exam-lens Two clocks and three sites

Objective 1.2 is about keeping the two targets apart. RPO is measured in data lost and points backward to the last usable copy; RTO is measured in downtime and points forward to restored service. The decision rule for site choice is to match the pattern to the tighter of the two targets, then pay for it. The common wrong turn is answering that a warm site has no infrastructure running, or that a cold site meets a short RTO. Another wrong turn is treating a multi-zone deployment as protection against the loss of a whole region: zones share the region, and regions do not replicate into each other unless you configure it.

:::
