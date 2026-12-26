---
id: sap-l-3.2
exam: sap-c03
exam_version: "exam guide for SAP-C03 (no version number or date shown on the guide pages read)"
objective_ids: [sap-3.2]
lang: en
title: "Optimizing data transfer and network costs: egress paths, NAT and endpoints"
summary: "Path decides price more than volume alone. Gateway endpoints keep S3 traffic off NAT and internet paths. NAT charges hourly plus per GB processed. CloudFront converts repeated egress into edge cache hits. Inter AZ and cross Region flows carry their own transfer meters."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-nat-gateway.html
    title: "NAT gateways (Amazon VPC)"
    checked: 2026-12-10
    expect: ["nat gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-endpoints.html
    title: "VPC endpoints and PrivateLink concepts (Amazon VPC)"
    checked: 2026-12-10
    expect: ["vpc endpoints", "privatelink"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront (AWS)"
    checked: 2026-12-10
    expect: ["cloudfront"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator (AWS)"
    checked: 2026-12-10
    expect: ["global accelerator"]
  - url: https://aws.amazon.com/pricing/
    title: "AWS pricing (AWS)"
    checked: 2026-12-10
    expect: ["pricing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A workload moves 60 TB a month out of S3 to customers, web servers in private subnets fetch patches through NAT gateways, and finance sees separate charges for regional transfer, NAT processing and internet egress that nobody can explain. A well intentioned design routed all S3 traffic through NAT gateways in every zone. You need data path design that sends each flow over its cheapest correct route.
:::

## What you need to know

### Where transfer charges actually arise

AWS charges differ by path. Data transfer out to the internet carries egress pricing, with CloudFront able to reduce both origin egress cost and latency for distributable content. Transfers between EC2 instances in different Availability Zones in the same Region carry inter AZ charges, so chatty tiers split across zones pay for zone crossing traffic. Cross Region transfer carries Region egress pricing per GB, so replication and backup copies are priced by distance and volume. Traffic to AWS services through VPC endpoints on the AWS network avoids internet egress paths, and gateway endpoints for S3 and DynamoDB carry no hourly endpoint charge within the route table model. Private connectivity through NAT and Direct Connect changes egress treatment for hybrid paths in ways the exam tests carefully.

The scenario mistake is path ignorance: S3 traffic from private subnets routed through NAT gateways pays NAT hourly and processing charges plus potentially internet egress treatment, while a gateway VPC endpoint for S3 in the route table keeps that traffic on the AWS network with no NAT traversal. Interface endpoints cost hourly plus per GB processing, so they are justified by privacy and policy needs rather than as a blanket saving for services that have gateway endpoints. Cost answers must name the path of each flow: source, target, route table entry, gateway or endpoint traversed, and meter applied.

Flow inventory quality decides whether transfer redesigns hold. VPC Flow Logs sample network conversations and can be queried per subnet, NAT gateway and destination, while cost reports price the resulting paths by meter, and joining the two views distinguishes expensive accidental paths from legitimate egress volume. S3 server access logs and CloudFront distribution reports complete the picture for object serving paths, showing cache hit ratios that explain whether egress fell because content moved to the edge or because demand fell. Seasonal analysis prevents a quiet month from validating a redesign that a peak month will punish, so path changes are measured across a representative traffic cycle including month end batch. Chatty cross zone calls deserve particular attention because they rarely appear as a named line item engineers recognise, yet they accumulate inside inter AZ transfer charges proportional to call volume and payload. Placement changes that co locate tiers by zone, or batch calls to reduce round trips, attack that meter directly. The professional habit is a quarterly flow review where the top transfer paths by cost are named, priced and either justified by requirement or redesigned, with alarms on the meters that move first when paths regress.

### NAT gateways and egress architecture

NAT gateways give private subnets outbound internet access for patching, package repositories and third party APIs. They charge per hour per gateway and per GB processed, so placing one NAT gateway per zone enables availability at predictable cost, while a single shared NAT gateway saves hourly cost and adds a failure point plus cross zone charges. Centralised egress designs that force all zones and accounts through NAT in a hub VPC simplify inspection and policy, but concentrate processing charges and can hairpin traffic expensively. The exam expects candidates to weigh inspection needs against processing cost and failure coupling instead of centralising by default.

Reducing NAT processed volume is often larger than optimising the hourly count. Container image pulls, OS updates and third party API calls from private subnets all process through NAT. Mirror repositories inside the VPC, cache package downloads, and use VPC endpoints for AWS services to shrink NAT traffic. Egress to the internet for customer downloads belongs on CloudFront or through public tiers designed for it, not pushed through private NAT paths by accident. IPv6 egress only gateways avoid NAT processing charges for IPv6 outbound flows in dual stack designs. Each reduction is a route and placement decision visible in flow logs and cost reports.

### Content delivery and regional placement for transfer cost

Amazon CloudFront caches content at edge locations near users, origin fetches fall sharply, and origin egress from S3 to CloudFront within AWS pricing treatment can be cheaper than direct internet egress to every customer. Dynamic responses still reach the origin, so CloudFront helps most for cacheable assets, media and software downloads. AWS Global Accelerator steers traffic onto the AWS backbone toward chosen endpoints, which improves latency and can change transfer paths, though it is primarily a performance and availability mechanism rather than a pure egress discount tool. Placing compute and storage in the same Region as users and data removes cross Region transfer from hot paths.

Replication design follows the same accounting. Cross Region replication for durability and disaster recovery pays egress on replicated volume and storage in the destination, which is correct when recovery objectives demand it and wasteful when a backup restore meets the objective at lower recurring cost. DataSync over Direct Connect treats hybrid transfer differently from internet transfer, so bulk hybrid movement design includes link choice. The professional transfer answer inventories flows, prices each path, and redesigns the expensive accidental paths first: NAT traversal for AWS service traffic, cross zone chattiness, uncached public downloads and replication volumes beyond the recovery requirement.

## How it works in practice

Fix the route tables first: gateway endpoints for S3 and DynamoDB, zonal NAT only for true internet egress, and CloudFront for customer downloads. The command block creates a gateway VPC endpoint for S3.

```bash
aws ec2 create-vpc-endpoint --vpc-id vpc-0123456789abcdef0 --vpc-endpoint-type Gateway --service-name com.amazonaws.us-east-1.s3 --route-table-ids rtb-0123456789abcdef0 --region us-east-1
```

Step 1: inventory flows from VPC Flow Logs and cost reports by path: S3 access from private subnets, patch downloads through NAT, customer downloads from S3, inter AZ tier calls, and cross Region replication. Price each path from the bill meters.

Step 2: add gateway endpoints for S3 and DynamoDB to private route tables and remove the NAT route still capturing that traffic. Confirm S3 access from a private instance succeeds with the NAT route withdrawn in a test subnet.

Step 3: put customer facing downloads behind CloudFront with S3 as origin and cache policies matched to asset mutability. Keep dynamic API paths direct and measure origin egress before and after.

Step 4: keep one NAT gateway per zone for true egress, shrink NAT volume with an internal package mirror, and alarm on NAT processing GB and on inter AZ transfer so path regressions surface in the bill within days.

### Comparison

| Flow | Expensive accidental path | Cost aware path |
| --- | --- | --- |
| Private subnet to S3 | Through NAT gateway processing | Gateway VPC endpoint in the route table |
| Customer downloads of media | Direct internet egress from S3 per request | CloudFront edge cache with S3 origin |
| Private server patching | Repeated full downloads through NAT | Internal mirror and scheduled update windows |
| Chatty tiers across zones | Inter AZ transfer on every call | Zone local placement or consolidated tiers |
| Cross Region backup copies | Continuous full replication by default | Backup copies matched to recovery objectives |

:::predict Private application instances repeatedly fetch the same objects from S3 through a NAT gateway, and customer downloads of static files generate repeated origin transfer. Which two path changes address the evidence?
Route private S3 access through an S3 gateway VPC endpoint so those requests avoid the NAT path. Put cacheable customer downloads behind CloudFront with S3 as origin, then check cache hit rate and transfer charges to confirm the design.
:::

```oca-lab
{
  "id": "sap-l-3.2-branch",
  "type": "branch",
  "title": "Trace the private S3 path",
  "prompt": "Read the evidence at each decision point and choose the action that matches it.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A private subnet fetches S3 objects through NAT and the bill shows high processed bytes. Which route design should the architect evaluate?",
      "choices": [
        {
          "label": "Use an S3 gateway VPC endpoint in the relevant route table and verify the application path and NAT volume.",
          "verdict": "best",
          "outcome": "S3 requests can use the gateway endpoint instead of the NAT path, addressing the measured processed bytes.",
          "explain": "Check route-table association and compare NAT processed bytes after the change while confirming the application still reads its objects.",
          "next": "second"
        },
        {
          "label": "Add more NAT capacity so the same S3 traffic can continue through the public egress path.",
          "verdict": "avoid",
          "outcome": "More NAT capacity leaves the S3 requests on the same billed path.",
          "explain": "The issue is repeated S3 traffic through NAT, so adding capacity does not remove that route or its processing charges."
        }
      ]
    },
    "second": {
      "prompt": "Static downloads are repeatedly served from S3 to customers in several locations. Which delivery change should the team measure?",
      "choices": [
        {
          "label": "Keep serving static files directly from S3 and wait for origin transfer to rise further before changing the delivery path.",
          "verdict": "avoid",
          "outcome": "The repeated customer downloads would continue to reach the origin without testing a cache path.",
          "explain": "For content served repeatedly across locations, measure whether edge caching reduces origin transfer and improves delivery."
        },
        {
          "label": "Use CloudFront with S3 as the origin and check cache hits and origin transfer after rollout.",
          "verdict": "best",
          "outcome": "The rollout can test whether edge cache hits reduce repeated S3 origin transfer.",
          "explain": "Compare cache-hit rate and origin bytes for the static content after a scoped rollout."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Routing S3 traffic through NAT gateways because the private subnet default route points there.
- Creating interface endpoints for S3 and DynamoDB where gateway endpoints suffice.
- Centralising NAT for inspection without pricing the processing concentration.
- Serving cacheable downloads directly from origin to distant customers on every request.
- Replicating continuously across Regions when scheduled backups meet the recovery objective.
:::

:::exam-lens Exam focus
- Inventory every flow by path and meter before redesigning routes.
- Use gateway endpoints for S3 and DynamoDB traffic from private subnets.
- Use CloudFront to cut origin egress for distributable content.
- Keep zonal NAT for true egress and shrink its processed volume.
- Match replication volume to recovery objectives instead of default maximums.
:::

## Summary

- Path decides price more than volume alone.
- Gateway endpoints keep S3 traffic off NAT and internet paths.
- NAT charges hourly plus per GB processed.
- CloudFront converts repeated egress into edge cache hits.
- Inter AZ and cross Region flows carry their own transfer meters.
