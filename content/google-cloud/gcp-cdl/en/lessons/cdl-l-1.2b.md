---
id: cdl-l-1.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-1.2]
lang: en
title: "Google's global network: IP addresses, DNS, latency, bandwidth, regions, zones and edge locations"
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
  - url: https://docs.cloud.google.com/load-balancing/docs/application-load-balancer
    title: "Application Load Balancer overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["healthy backend", "capacity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Holiday sale ticket: slow EU pages and single-datacenter risk
An online retailer headquartered in Brazil expands into Portugal and Spain. European shoppers complain that product pages take more than four seconds to load, abandoning carts right before peak holiday promotions. The operations manager opens an urgent ticket asking two questions: "Why are EU pages sluggish on our 10 Gbps link, and what happens to live orders if the single datacenter hosting our store suffers an outage during the sale?"
:::

## Core networking terms every cloud leader uses

Answering geographic performance questions starts with four foundational networking concepts:

- **IP addresses**: unique numeric identifiers allowing network packets to reach their destination (`203.0.113.10` in IPv4; far larger address space in IPv6). Inside Google Cloud **Virtual Private Cloud (VPC)** networks, **internal (private) IP addresses** allow VMs and services to communicate privately without touching the public internet, while **external (public) IP addresses** expose endpoints such as load balancers to shoppers. Addresses may be **ephemeral** (temporary) or **static** (reserved persistently).
- **Domain Name System (DNS)**: translates human-readable domains like `shop.example.com` into IP addresses. **Cloud DNS** provides Google Cloud's globally distributed, low-latency authoritative DNS service using **managed zones** so customers worldwide resolve domains reliably without self-hosted bind servers.
- **Latency**: round-trip travel delay between user and server, measured in milliseconds. Physical distance dominates latency: a packet crossing the Atlantic from Lisbon to Sao Paulo and back adds unavoidable speed-of-light delay.
- **Bandwidth**: maximum volume of data a link carries per second (such as 1 Gbps or 10 Gbps). Think of a highway: **bandwidth** is the number of lanes; **latency** is how long the drive takes. Upgrading from 1 Gbps to 10 Gbps widens the road without shortening the distance across an ocean.

## Regions, zones, resource scopes, and edge locations

Google Cloud organizes physical infrastructure globally into nested reliability boundaries:

| Network component | Definition | Primary business purpose |
|---|---|---|
| **Region** | Distinct geographic area containing multiple zones (e.g., `europe-southwest1`, `southamerica-east1`) | Low latency near customers, **data residency** compliance |
| **Zone** | Isolated deployment area inside a region (e.g., `europe-southwest1-a`) | Fault isolation; independent power, cooling, and network |
| **Edge location (PoP)** | Entry point connecting Google's private fiber backbone to local ISPs | Low-latency traffic entry and **Cloud CDN** content caching |
| **Global private network** | Google's dedicated subsea and terrestrial fiber backbone | Keeps traffic off congestion-prone public internet hops |

Cloud resources operate at specific **scopes**:

- **Zonal resources**: exist inside one single zone (for example, a standalone Compute Engine VM and its persistent disk). If that zone fails, the VM stops.
- **Regional resources**: span multiple zones within one region (for example, a regional managed instance group or regional Cloud Storage bucket). Surviving a single zone outage happens automatically.
- **Multi-regional and global resources**: distribute across wide geographies or worldwide edge networks (for example, multi-region Cloud Storage buckets, Spanner multi-region databases, Cloud DNS, and global external Application Load Balancers).

Google Cloud's core architectural rule stays crisp: **spread across multiple zones** inside a region to survive zonal hardware failures; **replicate across multiple regions** to survive an entire regional disaster.

## Accelerating global traffic with Cloud CDN and load balancing

A shopper’s requests enter Google’s network at a nearby point of presence through their internet provider. **Cloud CDN** can serve a cached product image or stylesheet from the edge. A cache miss or a request for dynamic checkout can reach the origin. In this example the **global external Application Load Balancer** uses Premium Tier. It can select a nearby healthy backend with available serving capacity, including a backend in another configured region when the closest one cannot serve the request.

## Choosing regions for cost, sustainability, and compliance

Selecting a region involves balancing four business dimensions simultaneously, not merely proximity:

1. **Latency to target users**: host customer-facing storefronts near major buyer concentrations.
2. **Data residency and sovereignty**: certain privacy statutes or sector regulators mandate that personal records remain inside specific countries or economic zones (for example, EU-only regions).
3. **Service availability and pricing**: pricing varies slightly across regions due to local power, taxes, and real estate; specialized GPUs or newly launched products sometimes roll out to flagship regions first.
4. **Carbon footprint**: Google publishes regional carbon-intensity metrics so sustainability-focused teams can place batch analytics jobs in lower-carbon regions whenever latency allows.

:::predict A product team reports slow checkout times for European shoppers and requests upgrading their Sao Paulo server's network link from 1 Gbps to 10 Gbps. Will that fix the problem?
**No.** Upgrading link speed increases **bandwidth**, not **latency**. Because European requests still travel across an ocean to Brazil and back, round-trip delay stays high. Fix it by deploying a regional backend in Europe (such as `europe-southwest1`) behind a global load balancer and caching static assets with **Cloud CDN**.
:::

## Redesigning the retailer's store across two regions

```text
1. DNS (Cloud DNS):
   shop.example.com  A  ->  single global static external IP address

2. Routing (Global external Application Load Balancer):
   Backend 1: southamerica-east1 (managed instance group across zones a, b, c)
   Backend 2: europe-southwest1  (managed instance group across zones a, b, c)
   Policy: prefer nearby healthy regional backends with available capacity

3. Edge caching (Cloud CDN):
   Cache product images, CSS, JS, and fonts at nearby edge PoPs

4. Data layer:
   Catalog replicated across both regions; global orders on multi-region DB
```

During normal traffic, Madrid shoppers hit local edge caches and Madrid servers within milliseconds. If zone `europe-southwest1-a` fails during the sale, zones `b` and `c` absorb traffic smoothly. If the entire Madrid region experiences a major disruption, the global load balancer fails shoppers cleanly over to Sao Paulo so checkout stays online. The business gained global reach and high availability in minutes without purchasing a single overseas datacenter.

## Avoiding single-zone fragility and DNS surprises

Many early cloud outages happen not from broken cloud regions, but from avoidable customer topology choices. Deploying a production database inside one zone with zero standby replica creates a **single point of failure**. Likewise, assigning an **ephemeral** external IP address directly to a VM and pointing DNS straight at it means any VM rebuild breaks customer connectivity until DNS caches refresh. Using **static external IPs** attached to managed load balancers, coupled with health checks across multiple zones, keeps traffic routing automatic and predictable.

## Connecting office networks to global VPCs

Hybrid retailers and enterprises link physical stores or headquarters into Google Cloud VPCs via **Cloud VPN** (encrypted IPsec tunnels over the public internet for moderate throughput) or **Cloud Interconnect** (dedicated private fiber links bypassing the public internet for high, predictable bandwidth). Once traffic reaches Google's nearest edge location, Google's global private backbone carries it quickly and consistently to target regions. Always test failover paths quarterly by draining one backend zone cleanly during low traffic so health checks and Cloud DNS records prove reliable before peak holiday promotions arrive.

:::warning Edge locations do not execute your full application stack
Edge locations terminate connections, defend against DDoS traffic, and cache static assets via **Cloud CDN**. Dynamic application compute, APIs, and relational databases still execute inside Google Cloud **regions and zones**. Always select regions carefully because storage location determines regulatory **data residency**.
:::

:::exam-lens What Cloud Digital Leader tests on cdl-1.2b
Explain **IP addresses (internal vs. external, static vs. ephemeral)**, **Cloud DNS**, **latency vs. bandwidth**, and how **regions**, **zones**, and **edge locations** combine for performance and fault tolerance. Remember: **multi-zone = zonal HA**, **multi-region = regional DR**, and **Cloud CDN** solves static asset latency near end users.
:::
