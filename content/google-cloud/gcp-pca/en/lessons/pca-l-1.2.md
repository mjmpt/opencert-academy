---
id: pca-l-1.2
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.2]
lang: en
title: "Designing for technical requirements: availability, scalability and performance"
summary: "How to meet technical requirements on Google Cloud: zones and regions, high availability and failover, autoscaling, performance and latency, using the Well-Architected Framework reliability and performance pillars."
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/regions-zones
    title: "Regions and zones (Google Cloud)"
    checked: 2026-11-24
    expect: ["zone"]
  - url: https://cloud.google.com/architecture/framework/reliability
    title: "Well-Architected Framework: reliability pillar"
    checked: 2026-11-24
    expect: ["reliability"]
  - url: https://cloud.google.com/architecture/framework/performance-optimization
    title: "Well-Architected Framework: performance optimization pillar"
    checked: 2026-11-24
    expect: ["performance"]
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview"
    checked: 2026-11-24
    expect: ["load balancer"]
  - url: https://cloud.google.com/compute/docs/instance-groups
    title: "Instance groups (Google Cloud)"
    checked: 2026-11-24
    expect: ["managed instance group"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Peak retail sale exposes regional scaling and latency bottlenecks
An online ticketing company sells concert tickets. Most days it handles a few hundred requests per second, but when a popular tour goes on sale, traffic jumps to 40,000 requests per second within a minute. Last year the site went down for 20 minutes during a big sale because the single-zone database failed over too slowly and the web servers could not scale fast enough. The new requirements: 99.95 percent availability for the purchase flow, survive a zone outage without manual action, handle the sale peaks, and keep checkout responses under 400 ms for users in Europe and North America.
:::

## Translate availability, scalability, and performance targets into SLA math

### Regions, zones and failure domains

Google Cloud **regions** are independent geographic areas, each made of several **zones**. A zone is a deployment area for resources and a failure domain: an outage usually affects one zone. Resources come in scopes:

- **Zonal** resources (a VM, a zonal persistent disk) live in one zone.
- **Regional** resources (a regional managed instance group, a regional Cloud SQL instance, a regional GKE cluster, regional persistent disks) span zones in a region.
- **Multi-region and global** resources (Cloud Storage multi-region buckets, global external Application Load Balancer, Spanner multi-region configurations, BigQuery multi-region datasets) span regions.

High availability means removing single points of failure at the zone level at least, and at the region level when requirements demand it.

### Reliability principles

The reliability pillar of the Well-Architected Framework recommends defining reliability goals from user experience (SLOs), building redundancy, designing for graceful degradation, detecting failures quickly with good observability, and testing recovery. Availability targets translate to downtime budgets: 99.9 percent allows about 43 minutes of downtime per month, 99.95 about 22 minutes, 99.99 about 4.3 minutes.

### Scalability

- **Managed instance groups (MIGs)** create identical VMs from an instance template and autoscale on CPU, load balancing capacity, Cloud Monitoring metrics or schedules. Regional MIGs spread instances across zones.
- **GKE** scales pods with the Horizontal Pod Autoscaler and nodes with the cluster autoscaler; **Autopilot** manages nodes for you.
- **Cloud Run** scales container instances with requests, including to zero, with a configurable minimum number of instances to avoid cold starts at peak.
- Data tiers need scaling too: read replicas for Cloud SQL, horizontal scale in Spanner, Bigtable or Firestore, caching with Memorystore.

For predictable spikes (a ticket sale at 10:00), use **scheduled scaling** or a raised minimum ahead of time, because reactive autoscaling needs time to add capacity.

### Performance and latency

- Put compute close to users and data. The **global external Application Load Balancer** gives one anycast IP and routes users to the nearest healthy backend region.
- **Cloud CDN** caches static and cacheable content at the edge.
- Choose storage and databases for the access pattern: Memorystore for sub-millisecond reads, Bigtable for high-throughput key access, Spanner for globally consistent transactions.
- Measure with load tests and traces before launch, not after.

### Failover design

| Tier | Zone failure | Region failure |
|---|---|---|
| Stateless compute | Regional MIG, regional GKE, Cloud Run (regional service) | Second region behind a global load balancer |
| Relational database | Cloud SQL high availability (standby in another zone, automatic failover) | Cross-region read replica promoted, or Spanner multi-region |
| Cache | Memorystore with replicas across zones | Rebuild or warm cache in the second region |
| Object storage | Regional bucket (zones covered) | Dual-region or multi-region bucket |

### Backup and recovery in technical design

High availability handles infrastructure failures; backups handle data corruption and mistakes. Both need explicit RPO and RTO targets, and the design should say where backups live and how a restore is tested.

### Planning capacity for peaks

Autoscaling is limited by quotas and by how fast new capacity starts. Check regional quotas for CPUs, GPUs, IP addresses and load balancer resources well before a known peak, and request increases early. Measure how long a new VM or container takes to become ready; a VM image with the application preinstalled starts far faster than one that installs packages at boot. For the biggest events, combine scheduled scaling, a virtual waiting room that admits users at a sustainable rate, and graceful degradation (for example hiding recommendations) so the purchase flow keeps its capacity.

## Engineer horizontal scale without hidden single points of failure

The architect's design for the ticketing platform:

1. **Edge**: global external Application Load Balancer with Cloud CDN for static assets and Google Cloud Armor for bot and DDoS protection.
2. **Web and API tier**: regional MIGs in `europe-west1` and `us-east1`, each spread across three zones. Autoscaling on load balancer utilization with a schedule that raises the minimum from 6 to 60 instances 30 minutes before announced sales.
3. **Inventory and checkout**: Spanner with a multi-region configuration covering Europe and North America, because seat inventory must be strongly consistent across regions and survive a regional outage.
4. **Session and queue**: Memorystore for Redis in each region for sessions and a virtual waiting room counter; Pub/Sub for order confirmation emails.
5. **Observability**: SLO of 99.95 percent successful purchases measured at the load balancer, latency SLO of 400 ms at the 95th percentile, and burn-rate alerts.

An instance group autoscaler with a schedule:

```bash
gcloud compute instance-groups managed set-autoscaling web-eu \
  --region=europe-west1 --min-num-replicas=6 --max-num-replicas=200 \
  --target-load-balancing-utilization=0.7 --cool-down-period=60

gcloud compute instance-groups managed update-autoscaling web-eu \
  --region=europe-west1 \
  --set-schedule=tour-sale --schedule-cron="30 9 24 11 *" \
  --schedule-duration-sec=7200 --schedule-min-required-replicas=60 \
  --schedule-time-zone="Europe/Madrid"
```

A load test with 50,000 simulated users confirms p95 latency of 310 ms and no errors during a simulated zone failure.

Remember that putting two VMs in the same zone protects against VM crashes only; true regional resilience requires spreading workloads across multiple zones and pairing stateful data with regional replication.

:::predict Which Google Cloud load balancer serves global HTTP(S) traffic with anycast IP routing to the closest healthy backend?
The global external Application Load Balancer uses a single anycast IP to route requests to the nearest healthy regional backend automatically.
:::

:::warning Avoid quoting composite availability higher than the weakest serial dependency
- **Zonal resources for a high availability requirement.** A single-zone database or MIG fails with its zone. Use regional resources.
- **Relying on reactive autoscaling for known spikes.** It reacts too late. Schedule capacity ahead of events.
- **Scaling compute but not the database.** The database becomes the bottleneck. Plan data-tier scaling and caching.
- **Multi-region everywhere.** It adds cost and complexity. Use it where requirements need it.
- **No load testing.** Assumptions about capacity fail on the day. Test at expected peak and beyond.
- **Treating HA as backup.** Replication copies corruption too. Keep backups with tested restores.
:::

:::exam-lens Calculate availability targets and design multi-zone or multi-region scale
- Choose zonal, regional or multi-region resources from availability requirements.
- Design autoscaling with MIGs, GKE and Cloud Run, including scheduled capacity for known peaks.
- Use global load balancing, Cloud CDN and the right data stores to meet latency requirements.
- Design failover for each tier, and distinguish high availability from backup and recovery.

Key takeaways:

- Zones are failure domains; regional resources survive zone failures; multi-region designs survive regional outages.
- Availability targets become downtime budgets and SLOs.
- Autoscale every tier, and schedule capacity for known peaks.
- Global load balancing, CDN and suitable data stores meet latency goals.
- High availability and backups solve different problems; design both.
:::
