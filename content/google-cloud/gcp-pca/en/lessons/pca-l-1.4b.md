---
id: pca-l-1.4b
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.4]
lang: en
title: "Integrating migrated systems and planning cutover"
summary: "How to keep migrated and on-premises systems working together during and after migration: hybrid DNS, identity, data synchronization, phased cutover, testing and the patterns for coexistence."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/migration-to-gcp-getting-started
    title: "Migrate to Google Cloud: Get started"
    checked: 2026-11-24
    expect: ["migration"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview"
    checked: 2026-11-24
    expect: ["interconnect"]
  - url: https://cloud.google.com/migration-center/docs/migration-center-overview
    title: "Migration Center overview"
    checked: 2026-11-24
    expect: ["migration center"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cutover rehearsal catches stale DNS TTL and rollback gaps
Halfway through a migration, a retailer has its web shop on Google Cloud, its warehouse management system still on-premises, user accounts in an on-premises Active Directory, and orders flowing between both sides. Last weekend the shop could not reach the warehouse API because a firewall rule on the hybrid link was missing, and staff could not log in to a newly migrated reporting tool because it pointed to a domain controller that had been switched off. The architect must design how migrated and remaining systems coexist until the last wave is done.
:::

## Plan hybrid integration, data sync, and zero-downtime cutovers

### Coexistence is the normal state

During a migration that lasts months, some systems are in Google Cloud and some are not. The plan must make that hybrid state stable: networks, names, identities, data flows and operations must work across both sides for every wave.

### Hybrid networking and DNS

- **Connectivity**: Cloud Interconnect (Dedicated or Partner) for high bandwidth and low latency, or HA VPN for smaller sites, with Cloud Router exchanging routes by BGP.
- **DNS**: Cloud DNS **forwarding zones** send queries for on-premises domains to on-premises DNS servers; **inbound server policies** let on-premises servers resolve Google Cloud private zones. Applications keep using the same names as servers move.
- **Firewall rules** on both sides must allow the flows between groups that are split across environments; the dependency map tells you which flows exist.

### Identity

Users and services need to authenticate on both sides:

- Synchronize users and groups from Active Directory to **Cloud Identity** (with Google Cloud Directory Sync) and use single sign-on with the existing identity provider.
- Applications that need Active Directory can use domain controllers extended into Google Cloud, or **Managed Service for Microsoft Active Directory**.
- Service accounts and Workload Identity Federation replace stored keys for workloads calling Google APIs from on-premises.

### Data synchronization during migration

- **Databases**: Database Migration Service keeps the target in sync with the source until cutover, so downtime is minutes.
- **Files**: run an initial copy and incremental syncs (Storage Transfer Service) before the final switch.
- **Messages and APIs**: use APIs or Pub/Sub to decouple systems on different sides, so they do not need direct database connections.

### Cutover patterns

| Pattern | How | When |
|---|---|---|
| Big bang | Switch everything in one window | Small, tightly coupled systems |
| Phased by wave | Move groups in sequence | Most estates |
| Parallel run | Run old and new side by side and compare | Critical systems needing validation |
| Canary or traffic splitting | Send a share of users to the new system | Web applications behind a load balancer |

### Testing and validation

Before each cutover: functional tests for the migrated system and for every system that talks to it across the hybrid link, performance tests over the real network path, data validation (row counts, checksums, reconciliation reports), and a rehearsal of the rollback. After cutover: watch error rates and latency for each integration, and keep the source available for the rollback period.

### Operating in the hybrid period

Operations teams must run both environments at once, so plan the operating model as carefully as the network:

- **Monitoring**: send on-premises metrics and logs that matter for migrated applications into Cloud Monitoring and Cloud Logging, or forward Google Cloud alerts to the existing incident tool, so one team sees the full path of a transaction.
- **Incident response**: update runbooks to say which side each component lives on and who owns it after each wave.
- **Change management**: changes to the hybrid link, DNS forwarding or firewall rules affect both sides; treat them as high-risk changes with joint review.
- **Capacity**: watch hybrid link utilization as waves add traffic, and upgrade before it becomes the bottleneck.
- **Cost**: track double running costs (data center and cloud) per wave, and plan when each on-premises system can be switched off.

These items are easy to forget because they are not technical tasks of the migration itself, yet they cause many of the problems users see.

## Verify DNS, traffic shifting, and backout triggers before go-live

The architect's coexistence design for the retailer:

1. **Network**: two Partner Interconnect connections in different metros with Cloud Router BGP sessions; on-premises routes advertised to the Shared VPC; firewall policy rules generated from the dependency map for each wave.
2. **DNS**: a Cloud DNS forwarding zone for `corp.retail.example` pointing to on-premises DNS servers, and an inbound server policy so on-premises clients resolve `gcp.retail.example`.

```bash
gcloud dns managed-zones create corp-forward \
  --dns-name="corp.retail.example." --visibility=private \
  --networks=vpc-prod --forwarding-targets=10.10.0.53,10.10.1.53 \
  --description="Forward on-premises domain to corporate DNS"
```

3. **Identity**: Google Cloud Directory Sync from AD to Cloud Identity with SSO; two domain controllers added in Google Cloud so migrated Windows servers authenticate locally. The reporting tool's LDAP setting is changed from a hostname of one specific old controller to the domain name, which resolves to any available controller.
4. **Data**: the order database is replicated with Database Migration Service; the warehouse API is called through an internal load balancer endpoint reachable from on-premises.
5. **Runbook rule**: no on-premises server is switched off until every system in the dependency map that used it has passed tests against its replacement.

Keep a written go/no-go checklist naming business owners, synthetic smoke tests, data reconciliation row counts, and exact rollback thresholds before flipping live traffic.

:::predict Why should engineers lower DNS TTL values days before a scheduled migration cutover?
Lower TTLs expire cached records faster so clients shift quickly to the new cloud endpoint and can roll back rapidly if needed.
:::

:::warning Avoid cutting over production databases without a rehearsed rollback trigger
- **Hard-coded IP addresses and hostnames of individual servers.** They break when servers move. Use DNS names and service endpoints.
- **Firewall rules added only for the new side.** Return paths and on-premises rules are forgotten. Generate rules from the dependency map for both sides.
- **Switching off identity infrastructure early.** Domain controllers and DNS are dependencies for many systems. Retire them last.
- **Direct database connections across the hybrid link.** They are slow and fragile. Use APIs or replication.
- **No data validation.** Silent data loss appears weeks later. Reconcile before cutover.
- **Single hybrid connection.** One link failure stops the business mid-migration. Build redundant connections.

- **Long TTLs on DNS records that will change.** Clients keep old addresses after cutover. Lower TTLs a few days before each wave.
:::

:::exam-lens Coordinate dual-run validation, cutover gates, and post-migration cleanup
- Design hybrid DNS (forwarding zones, inbound policies), identity sync and SSO for coexistence.
- Choose cutover patterns: big bang, phased, parallel run, canary.
- Plan data synchronization with Database Migration Service and transfer services.
- Include integration testing, data validation and rollback in migration plans.

Key takeaways:

- Migrations spend months in a hybrid state; design it to be stable.
- Hybrid connectivity, DNS forwarding and identity synchronization keep systems working across sides.
- Keep data in sync until cutover, and validate it.
- Choose a cutover pattern per system and rehearse rollback.
- Retire shared infrastructure such as DNS and domain controllers last.
:::
