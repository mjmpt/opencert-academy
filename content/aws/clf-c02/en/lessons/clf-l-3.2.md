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
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief German Online Bank Infrastructure Decision
A German digital bank is deploying its customer portal on AWS under three strict requirements: customer records must remain inside the EU, the portal must survive a datacenter fire without manual intervention, and customers in Brazil must stop waiting several seconds for static images and public brochures to load. Choosing the right **Region**, **Multi-AZ** layout, and **Edge Location** delivery answers all three without breaking EU data residency.
:::

## Selecting an AWS Region in priority order

An **AWS Region** (such as Europe Frankfurt, `eu-central-1`) is an isolated geographic cluster of datacenters. Data placed in a Region stays strictly inside that Region unless you explicitly replicate or move it. Evaluate candidate Regions in four exact steps:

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

Note a subtle detail on AZ naming: logical names like `eu-central-1a` map differently across AWS accounts to balance load, whereas **AZ IDs** (such as `euc1-az1`) identify the exact same physical zone across every account:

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
