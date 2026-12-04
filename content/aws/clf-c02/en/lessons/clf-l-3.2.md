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

## Scenario

A German online bank plans a new customer portal on AWS. The legal team says customer data must stay in the European Union. The board wants the portal to keep running if a datacenter has a fire or a power failure. The marketing team reports that customers in Brazil, where the bank has a small business, wait several seconds for images and statements to load. The architect has three decisions to write up before the design review: which Region, how many Availability Zones, and how to speed up content for distant users without moving data out of the EU.

## What you need to know

### Regions

A **Region** is a physical location in the world where AWS has a cluster of datacenters, such as Europe (Frankfurt), code `eu-central-1`. Each Region is designed to be isolated from the other Regions, which limits the effect of a failure. Data you store in a Region stays there unless you choose to copy or move it. Most services are Regional: an EC2 instance, an RDS database or a VPC lives in one Region.

### How to choose a Region

AWS guidance lists four main factors. Work through them in this order:

1. **Compliance and data residency.** Laws, regulators or contracts may require data to stay in a country or area. This filter comes first, because it removes options.
2. **Latency.** Pick a Region close to most users.
3. **Service and feature availability.** New services and features do not reach every Region at the same time. Check that what you need exists there.
4. **Pricing.** The same service can cost different amounts in different Regions.

### Availability Zones

An **Availability Zone (AZ)** is one or more discrete datacenters with redundant power, networking and connectivity inside a Region. Each Region has several AZs. They are physically separated, often by many kilometres, so a fire, flood or power event in one does not affect the others. The AZs in a Region are linked with high-bandwidth, low-latency networking, so an application can run across them as one system. Placing copies of an application in **two or more AZs** is the standard way to get high availability.

AZ names such as `eu-central-1a` map to physical zones differently in each account. AWS also publishes **AZ IDs**, such as `euc1-az1`, which are the same for everyone.

### Edge locations and Amazon CloudFront

**Edge locations** are AWS sites in many more cities than there are Regions. **Amazon CloudFront**, the content delivery network (CDN), caches images, video, files and web pages at edge locations so users get them from a nearby site. Requests that are not in the cache go back to the **origin**, such as an S3 bucket or a load balancer in the bank's Region. Route 53 DNS and AWS Global Accelerator also use the edge network.

### Infrastructure closer to users or on premises

| Option | What it is | Use case |
|---|---|---|
| **AWS Local Zones** | AWS compute, storage and other services placed in a large metro area close to users | Single-digit millisecond latency for media, gaming or real-time apps in that city |
| **AWS Wavelength** | AWS infrastructure inside telecom providers' 5G networks | Ultra-low latency for mobile and connected devices |
| **AWS Outposts** | AWS-managed racks or servers installed in your own datacenter | Workloads that must stay on premises but use AWS APIs and services |

### High availability patterns

| Pattern | Protects against | Cost and effort |
|---|---|---|
| **Single AZ** | Nothing beyond one instance failing | Lowest; fine for test |
| **Multi-AZ** | Failure of a datacenter or a zone | Moderate; the default for production |
| **Multi-Region** | A Region-wide event; also serves users on other continents | Highest; data replication and failover design needed |

## How it works in practice

The architect writes the infrastructure decision record.

```text
Decision record: customer portal infrastructure

Region:            eu-central-1 (Frankfurt)
  Reason:          EU data residency (legal), close to most customers,
                   all required services available
Availability:      Multi-AZ, three AZs
  Web tier:        Auto Scaling group across eu-central-1a, 1b, 1c
  Database:        Amazon RDS Multi-AZ, standby in a second AZ
Content delivery:  Amazon CloudFront in front of the portal
  Cached:          images, scripts, public PDFs
  Not cached:      account data (served from Frankfurt, encrypted)
Not chosen:        Multi-Region (cost; revisit if regulator requires)
```

### Checking the Region's zones

```text
aws ec2 describe-availability-zones --region eu-central-1 --query "AvailabilityZones[].[ZoneName,ZoneId]" --output table
```

The table lists each zone's name and ID. The architect uses the IDs in the design so other teams can match the same physical zones.

### Testing the design against the board's question

If a datacenter in one AZ fails, the load balancer stops sending traffic to instances there, Auto Scaling launches replacements in the remaining AZs, and RDS fails over to the standby. Customers may see a short pause during database failover, then the portal continues.

### Fixing slow images in Brazil

CloudFront serves cached images from an edge location in South America. The first request in a city goes to Frankfurt; later requests come from the edge. Customer data is not cached and stays in the EU, so the legal requirement holds while the slow loading problem goes away.

## Common pitfalls

- **Choosing a Region by latency before compliance.** Data residency rules come first; they remove options.
- **Confusing Availability Zones with edge locations.** AZs run your workloads inside a Region. Edge locations cache content and run edge services.
- **Thinking one AZ is enough for production.** A single AZ is a single point of failure at the datacenter level.
- **Assuming every service exists in every Region.** Check availability before you commit.
- **Picking Outposts for low latency in a city.** Outposts put AWS in your datacenter; Local Zones put AWS near a metro area.

## Exam focus

- Describe Regions, Availability Zones and edge locations and how they relate.
- Choose a Region using compliance, latency, service availability and price.
- Explain how multiple AZs give high availability and when multi-Region is justified.
- Know that CloudFront uses edge locations to cache content near users.
- Match Local Zones, Wavelength and Outposts to their use cases.

## Summary

- A Region is an isolated geographic area with several Availability Zones.
- Availability Zones are separate datacenter groups with their own power and networking, linked by fast networks.
- Choose a Region by compliance first, then latency, service availability and price.
- Run production across at least two AZs; use multi-Region for Region-level events or global users.
- CloudFront edge locations cache content near users; Local Zones, Wavelength and Outposts extend AWS closer to where it is needed.
