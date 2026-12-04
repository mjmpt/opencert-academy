---
id: cdl-l-1.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-1.2]
lang: en
title: "\"Google's global network: IP addresses, DNS, latency, bandwidth, regions, zones and edge locations\""
summary: "The networking words the exam uses, and how Google Cloud regions, zones and edge locations work together to give speed and availability."
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/geography-and-regions
    title: "Geography and regions (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["regions", "zones", "edge"]
  - url: https://cloud.google.com/compute/docs/regions-zones
    title: "Regions and zones (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["regions", "zones"]
  - url: https://cloud.google.com/dns/docs/overview
    title: "Cloud DNS overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["DNS", "domain"]
  - url: https://cloud.google.com/vpc/docs/ip-addresses
    title: "IP addresses (VPC documentation)"
    checked: 2026-11-24
    expect: ["IP address", "external"]
  - url: https://cloud.google.com/cdn/docs/overview
    title: "Cloud CDN overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud CDN", "cache"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An online retailer based in Brazil starts selling in Portugal and Spain. European customers complain that product pages take four seconds to load. The support queue fills with tickets during a holiday sale, and the operations manager opens an incident: "Site slow for EU customers. Also, what happens if the datacenter hosting our shop goes down during the sale?"

To answer, the manager needs the basic networking words and a clear picture of how Google Cloud's network is built: regions, zones and edge locations.

## What you need to know

### IP addresses

An **IP address** is a numeric label that identifies a device or service on a network, so traffic knows where to go. IPv4 addresses look like `203.0.113.10`. IPv6 addresses are longer and give far more addresses.

In Google Cloud there are two kinds the exam cares about:

- **Internal (private) IP addresses** are used inside a VPC network. Resources talk to each other on them without crossing the internet.
- **External (public) IP addresses** are reachable from the internet. A web load balancer gets one so customers can reach the shop.

Addresses can be **ephemeral** (assigned for the life of a resource) or **static** (reserved and kept until you release them).

### DNS

The **Domain Name System (DNS)** translates human-friendly names such as `shop.example.com` into IP addresses. Without DNS, customers would have to type numbers. **Cloud DNS** is Google Cloud's managed, authoritative DNS service. You create **managed zones** that hold the records for your domains, and Google answers DNS queries for them from its global network.

### Latency and bandwidth

- **Latency** is the time a request takes to travel from source to destination and back, usually measured in milliseconds. Distance is a big factor. A request from Lisbon to a server in Sao Paulo crosses an ocean and back.
- **Bandwidth** is how much data a link can carry per second, such as 1 Gbps. A wide pipe does not help if each request must travel very far. That is why the European complaint is mostly a latency problem.

A simple comparison: bandwidth is the number of lanes on a highway; latency is how long the drive takes.

### Regions and zones

Google Cloud groups its datacenters into **regions** and **zones**.

- A **region** is a specific geographic location, such as `europe-southwest1` (Madrid) or `southamerica-east1` (Sao Paulo).
- A **zone** is a deployment area inside a region, such as `europe-southwest1-a`. Zones in a region are isolated from each other so one zone's failure should not affect the others, and they are connected by fast links.

Resources have a scope. A VM and its disk are **zonal**. Some resources are **regional**, spread across zones, such as a regional managed instance group. Some are **multi-regional** or **global**, such as Cloud Storage buckets in a multi-region location or a global external load balancer.

Google's documentation gives the design rule: to survive the loss of a zone, use regional resources or spread across zones; to survive the loss of a whole region, replicate data to another region or use multi-regional services, and be able to bring up the application elsewhere.

### Edge locations and the global network

Google runs a private global fiber network that connects its regions. **Edge locations** (points of presence) are places where Google's network meets internet providers, close to users. Traffic enters Google's network near the user and travels most of the way on Google's backbone instead of the public internet.

**Cloud CDN** uses these edge locations to cache content, such as product images and style sheets, close to users. A customer in Lisbon gets cached images from a nearby edge cache instead of from Sao Paulo.

| Component | What it is | What it gives you |
|---|---|---|
| Region | Geographic area with several zones | Data location choice, closeness to users |
| Zone | Isolated deployment area in a region | Fault isolation inside a region |
| Edge location | Network entry point near users | Lower latency, caching with Cloud CDN |
| Global network | Google's private backbone | Fast, consistent paths between regions |

## How it works in practice

The operations team redesigns the shop in four steps.

```text
1. DNS
   shop.example.com  A  ->  global external load balancer IP (static)
2. Load balancing
   Global external Application Load Balancer
     backend: managed instance group, southamerica-east1 (zones a, b, c)
     backend: managed instance group, europe-southwest1  (zones a, b, c)
   Users are sent to the closest healthy backend
3. Caching
   Cloud CDN on: product images, CSS, JS cached at edge locations
4. Data
   Product catalog replicated to both regions; orders in a multi-region database
```

### Checking the result

A customer in Madrid now resolves the shop name to one global IP address. Their traffic enters Google's network nearby, and the load balancer sends them to the Madrid backend. Images come from the edge cache. Page load time drops because the long ocean round trip is gone.

### Checking resilience

If one zone in Madrid fails, the regional instance group keeps running in the other two zones. If the whole Madrid region has a problem, the global load balancer sends European users to Sao Paulo. They see slower pages, but the sale continues.

### Why this matters to the business

The retailer did not buy datacenters in Europe. It chose a region in minutes. That is the business value the exam wants you to connect to the network: global reach and high availability without building physical sites.

## Common pitfalls

- **Treating bandwidth as the cure for slowness.** If users are far away, latency dominates. Move compute closer or cache at the edge.
- **Running production in one zone.** A zonal outage then stops the service. Spread across zones for availability.
- **Confusing a zone with a region.** A region contains zones; a zone is not a separate geography.
- **Forgetting data location rules.** Choosing a region also decides where data is stored, which matters for residency and compliance.
- **Thinking edge locations run your whole app.** They cache and route traffic; your application still runs in regions.

## Exam focus

- Define IP address, DNS, latency and bandwidth in business terms.
- Explain regions, zones and edge locations and how they work together.
- Choose multiple zones for zonal failure and multiple regions for regional disasters.
- Connect Google's global network and edge caching to lower latency and global reach.

## Summary

- An IP address identifies a resource; DNS maps names to IP addresses.
- Latency is delay; bandwidth is capacity. Distance drives latency.
- A region is a geographic area; zones are isolated areas inside it.
- Spread across zones for high availability; replicate across regions for disaster recovery.
- Edge locations bring Google's network and caches close to users.
