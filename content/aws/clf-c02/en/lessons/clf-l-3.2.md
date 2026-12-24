---
id: clf-l-3.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.2]
lang: en
title: "AWS global infrastructure: Regions, Availability Zones and edge locations"
summary: "How AWS is laid out around the world, how to pick a Region, how Availability Zones give high availability, and when edge locations, Local Zones, Wavelength or Outposts fit."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones", "Local Zones", "Wavelength"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/aws-regions.html
    title: "AWS Regions (AWS documentation)"
    checked: 2026-11-24
    expect: ["Region"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront? (AWS documentation)"
    checked: 2026-11-24
    expect: ["edge locations"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/az-ids.html
    title: "AZ IDs (AWS Regions and Availability Zones documentation)"
    checked: 2026-12-24
    expect: ["accounts created before November 2025", "All other Regions use a uniform mapping", "use1-az1"]
  - url: https://docs.aws.amazon.com/local-zones/latest/ug/how-local-zones-work.html
    title: "How AWS Local Zones work (AWS documentation)"
    checked: 2026-12-24
    expect: ["extension of an AWS Region in geographic proximity to your users", "Local Zones"]
  - url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
    title: "What is AWS Outposts? (AWS documentation)"
    checked: 2026-12-24
    expect: ["on premises", "Availability Zone"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief German Online Bank Infrastructure Decision
A German digital bank is deploying its customer portal on AWS under three strict requirements: customer records must remain inside the EU, the portal must survive a datacenter fire without manual intervention, and customers in Brazil must stop waiting several seconds for static images and public brochures to load. Choosing the right **Region**, **Multi-AZ** layout, and **Edge Location** delivery answers all three without breaking EU data residency.
:::

## Selecting an AWS Region in priority order

An **AWS Region** (such as Europe Frankfurt, `eu-central-1`) is an isolated geographic cluster of datacenters. A Region is a geographic boundary for many resources, but do not assume every AWS service or control plane has identical residency behavior. Check the service, feature, and replication settings that handle the data in the design. Evaluate candidate Regions in four exact steps:

1. **Compliance and data residency (First filter)**: legal or regulatory mandates (such as EU residency) immediately eliminate ineligible Regions.
2. **Proximity / Latency**: choose the compliant Region closest to the majority of your users.
3. **Service and feature availability**: verify every needed AWS service and EC2 family is already launched in that Region.
4. **Pricing**: compare regional unit rates once compliance, latency, and service fit are satisfied.

## Availability Zones versus Edge Locations, Local Zones, Wavelength, and Outposts

| Infrastructure layer | What it physically is | Primary purpose | Bank / enterprise use case |
|---|---|---|---|
| **Availability Zone (AZ)** | One or more discrete datacenters inside a Region with independent power, cooling, and low-latency private networking | **High availability** inside one Region by deploying across **two or more AZs** | Run EC2 Auto Scaling + RDS Multi-AZ across `eu-central-1a/1b/1c` to survive a datacenter fire |
| **Edge Location** | Global network of caching/edge sites in many more cities than Regions | Powers **Amazon CloudFront** (CDN), **Route 53**, and **AWS Global Accelerator** | Cache public images/scripts near Brazilian users while uncached EU account data stays in Frankfurt |
| **AWS Local Zones** | AWS compute/storage placed directly inside major metropolitan areas | Single-digit millisecond latency for metro media, gaming, or real-time workloads | Low-latency trading or rendering in a specific metro city |
| **AWS Wavelength** | AWS infrastructure embedded inside **telecom 5G carrier networks** | Ultra-low latency for mobile and 5G connected devices | Real-time 5G connected vehicles or mobile AR |
| **AWS Outposts** | AWS-managed hardware racks/servers installed **inside your own on-premises datacenter** | Local data processing/residency using native AWS APIs and services | Factory floor or hospital systems that must stay physically on premises |

AZ names and AZ IDs serve different purposes. In some legacy Regions and account contexts, a logical name such as `us-east-1a` can map to a different physical zone across accounts; an AZ ID such as `use1-az1` identifies the same physical zone across accounts. The current mapping rule depends on Region and account creation date, as described below:

```bash
aws ec2 describe-availability-zones \
  --region eu-central-1 \
  --query "AvailabilityZones[].[ZoneName,ZoneId]" \
  --output table
```

## Comparing Single-AZ, Multi-AZ, and Multi-Region resilience

| Pattern | Survives | Typical fit |
|---|---|---|
| **Single-AZ** | Single process restart only | Low-cost dev/test environments |
| **Multi-AZ** | Complete datacenter / AZ fire or power outage | **Production default** (Auto Scaling + RDS Multi-AZ) |
| **Multi-Region** | Rare whole-Region event; also lowers global user latency | Mission-critical global apps willing to fund cross-Region replication and failover |

:::predict Predict before checking: a hospital must keep sensitive patient telemetry physically inside its own building while still provisioning EC2 and EBS using standard AWS APIs. Meanwhile, a telecom startup needs ultra-low latency inside a mobile carrier's 5G network. Which two AWS infrastructure extensions fit?
**1. AWS Outposts** (AWS-managed hardware installed directly in the hospital's own datacenter). **2. AWS Wavelength** (AWS compute/storage embedded inside telecom providers' 5G networks).
:::

:::warning Global infrastructure exam traps
- **Picking a Region by lowest price before checking compliance**: **compliance and data residency** always come first.
- **Confusing Availability Zones with Edge Locations**: workloads run in **AZs** inside a Region; **Edge Locations** cache and accelerate traffic (CloudFront, Route 53, Global Accelerator).
- **Mixing up Local Zones, Wavelength, and Outposts**: **Local Zones** = major metro cities; **Wavelength** = 5G telecom carrier edge; **Outposts** = racks inside your own datacenter.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.2) checkpoints
- Rank the four **Region selection factors**: **Compliance/residency -> Latency -> Service availability -> Pricing**.
- Know that **Multi-AZ** (2+ Availability Zones with independent power/networking) is the standard high-availability design inside a Region.
- Match edge/hybrid infrastructure cleanly: **CloudFront Edge Locations** (CDN caching), **Local Zones** (metro single-digit ms), **Wavelength** (5G telecom networks), **Outposts** (AWS racks in your own datacenter).
:::


## Turn a location request into evidence

For the bank portal, the decision begins with the customer-data residency requirement. Build a short candidate list only from Regions the legal owner approves. Then check whether the required EC2 family, database options, security services, and support features are available in each candidate. Compare latency from the actual customer populations only among eligible Regions. Price is a final comparison, not a way to waive a residency rule. A Region being geographically nearby does not prove that the service feature or required instance capacity is available there.

Record the exact Region code in the architecture ticket, for example `eu-central-1`, rather than the friendly city name alone. Confirm where backups, logs, support exports, and cross-Region replicas will be stored. A design that keeps the primary database in Frankfurt but replicates backups to a different Region may not meet the original constraint. The service documentation and the configured destination both matter. The Region decision should include the data owner, allowed destinations, required services, latency evidence, and price estimate.

## Use AZ IDs when accounts must share physical placement

Availability Zone name mapping has an important Region and account-age exception. In the legacy independently mapped Regions, an account created before November 2025 can map a name such as `us-east-1a` to a different physical zone than another account. In those same Regions, accounts created starting November 2025 receive the same name mapping. Every other Region uses a uniform mapping. Therefore the banking scenario's `eu-central-1a` example is not evidence that that Region uses legacy per-account mapping.

For cross-account placement, prefer the AZ ID when the physical zone itself must match. `use1-az1` identifies the same physical zone for accounts that use `us-east-1`, even when legacy account-specific names differ. The official list identifies the independently mapped Regions, including US East (N. Virginia), US West (N. California and Oregon), Europe (Ireland), Tokyo, Singapore, Sydney, São Paulo, and AWS GovCloud (US-West). Check the Region and account creation date before interpreting a letter name. The CLI query in this lesson returns both the account-visible ZoneName and stable ZoneId, so a reviewer can record the mapping instead of inferring it.

Two AZs give a workload a design opportunity, not automatic high availability. The application must run independent capacity in each zone, the data layer must support the intended failure behavior, and health checks must remove an unavailable target from traffic. A single EC2 instance in one subnet remains a single-AZ dependency even if a Region has three zones. A Multi-AZ database and an EC2 Auto Scaling group solve different parts of the design and both need a tested recovery path.

## Choose the edge extension that matches the actual latency boundary

A support ticket from Brazil says public images are slow while account data must remain in the EU. CloudFront Edge Locations can cache public static objects near viewers while the origin remains in an approved Region. Do not copy sensitive records into an edge cache just to improve image delivery. If a game renderer needs compute close to a specific city, evaluate a Local Zone and verify the service list and network path. If a mobile application needs extremely low latency from a 5G device while traffic remains within a carrier network, Wavelength may fit. If a hospital requires AWS-managed infrastructure physically in its own facility for local processing or data locality, Outposts is the relevant extension. Each option has different service support, connectivity, availability, and cost implications.

## Validate the network path, not only the selected location

For a hybrid warehouse, Site-to-Site VPN is often the faster initial path because it uses an IPsec tunnel over an existing internet connection. If predictable private bandwidth is the requirement, Direct Connect needs a provisioned circuit and a handoff location. The existing VPN can remain as a backup if the topology and routing are designed and tested for failover. A VPN cannot survive loss of the only ISP link that carries it. Record both directions of the route, the gateway and customer equipment, and the application port that must be reachable. For an individual remote employee, Client VPN is a user-access pattern, not a replacement for joining a whole warehouse network.

A region or zone decision is accepted only when the evidence matches the requirement: approved residency boundary, service availability, latency measurement, AZ placement, and recovery test. If the planned Region lacks a required service, return to the approved candidate list rather than silently moving sensitive data. If a zone fails, measure whether the application remains reachable and whether the data layer accepts writes. If a site link fails, verify that the alternate path actually carries the application traffic. The architecture record should identify who owns each test and what result would block launch.
