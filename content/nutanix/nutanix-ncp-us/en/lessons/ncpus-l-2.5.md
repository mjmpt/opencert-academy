---
id: ncpus-l-2.5
exam: nutanix-ncp-us
exam_version: "NCP-US 7.5"
objective_ids: [ncpus-2.5]
lang: en
title: "Explain Data Management capabilities for Files, Volumes, and Objects"
summary: "Explain how Nutanix Unified Storage handles data tiering, global namespaces, native migrations, lifecycle governance, storage efficiency, and centralized management."
scenario: "A CTO asks how Nutanix Unified Storage reduces storage sprawl across remote branches, core datacenters, and public cloud. You need to explain unified data management across Files, Volumes, and Objects without conflating protocol roles."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/library/datasheets/nus
    title: "Nutanix Unified Storage (NUS) datasheet"
    checked: 2026-12-18
    expect: ["nutanix unified storage (nus) is a software-defined data services platform", "geo-federated global namespaces", "native migration of data from both nfs and smb shares"]
  - url: https://www.nutanix.com/products/data-lens
    title: "Nutanix Data Lens"
    checked: 2026-12-18
    expect: ["tier off warm and cold data into compatible nutanix objects", "data age analytics", "actionable audit trails"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Your enterprise operates twelve regional offices, two core datacenters, and public cloud analytics workloads. Legacy file servers, standalone SAN arrays, and disconnected object appliances have created storage silos with inconsistent security policies and rising renewal costs. Before approving consolidation onto Nutanix Unified Storage, leadership asks you to explain the data management capabilities across Files, Volumes, and Objects, including global visibility, data age tiering, migrations, efficiency features, and licensing implications.
:::

## What you need to know

### Unified software-defined data management

Nutanix Unified Storage (NUS) is a software-defined data services platform that consolidates management and protection of block (Volumes), file (Files), and object (Objects) storage into one platform. Rather than running three unrelated admin consoles with separate monitoring stacks, administrators manage all three protocols through Prism and Nutanix Central. This consistency lowers operational overhead and allows application owners, data scientists, and security administrators to collaborate on governance policies.

### Data age analytics and intelligent tiering

Primary high-performance flash storage is expensive when filled with untouched historical data. Through **Nutanix Data Lens** and built-in **intelligent tiering**, teams can analyze data age to classify files into hot, warm, and cold tiers:

- **Hot data:** Frequently accessed active datasets kept on primary flash for low latency.
- **Warm and cold data:** Infrequently accessed archives, completed project folders, and compliance records automatically tiered off to compatible S3-compatible destinations such as **Nutanix Objects**, **AWS S3**, **Wasabi**, or **Azure Blob** storage.
- **User transparency:** Tiered files remain visible in their original share paths, avoiding broken links or manual retraining of end users.
- **Licensing impact:** Under NUS terms, capacity tiered to the cloud or another Objects cluster must still be licensed at the primary source cluster. If the secondary target is also a Nutanix cluster, no second license is needed on the target for that tiered capacity.

### Global namespaces and multicloud management

Modern unstructured data rarely sits in a single rack. NUS addresses distributed data through:

- **Geo-Federated Global Namespaces:** Provide secure S3-compatible object storage spanning multiple sites so applications can access a unified namespace across locations.
- **Nutanix Central:** Delivers unified global management for data located on-premises, at the edge, or in the public cloud, paired with granular IAM-based access controls.
- **Smart Sync:** Simplifies synchronizing edge data back to core datacenters without layering extra third-party synchronization appliances.

### Native migrations and API automation

Moving off legacy storage arrays often slows consolidation projects. NUS includes **native migration** tooling for both **NFS** and **SMB** shares to reduce onboarding time and downtime. For repeatable bulk migrations or custom cutover workflows, administrators can also call platform APIs to automate migration scripts and verification checks.

### Storage efficiency across protocols

Each storage service leverages AOS data services to maximize usable capacity:

- **Files:** Compression, erasure coding, per-user quotas, and intelligent tiering.
- **Volumes:** Deduplication, compression, erasure coding, and thin provisioning.
- **Objects:** Metadata stored directly with objects, tagging, versioning, and automated lifecycle expiration rules.

| Data management capability | Files | Volumes | Objects |
|---|---|---|---|
| Space efficiency | Compression, erasure coding | Dedup, compression, EC, thin prov. | Lifecycle expiration, versioning hygiene |
| Tiering / lifecycle | Intelligent tiering to S3 targets | Snapshot/backup tiering policies | Bucket lifecycle rules & expiration |
| Global visibility | Data Lens + Nutanix Central | Prism / Nutanix Central | Geo-Federated Global Namespace + Data Lens |
| Onboarding / mobility | Native SMB/NFS migration + API | iSCSI / VM attachment mobility | S3 REST API endpoint portability |
| Governance & audit | File Analytics / Data Lens trails | IQN whitelist, CHAP, snapshots | WORM, tagging, FIPS 140-2, Data Lens |

### Role of Nutanix Data Lens in lifecycle governance

Data Lens turns raw storage metrics into actionable governance decisions. By illuminating "dark data" (unstructured files with little historical visibility), Data Lens helps teams reclaim wasted primary capacity, enforce compliance policies (such as GDPR, HIPAA, and SOX), and justify tiering or deletion campaigns using objective age and access-pattern reports.

## How it works in practice

To present an actionable consolidation and data management plan to leadership, follow this structured approach:

1. **Inventory existing silos:** Catalog current file shares, SAN volumes, and object stores along with total capacity, growth rate, access frequency, and compliance requirements.
2. **Map each workload to its native NUS service:** Assign user shares and VDI profiles to Files, databases and physical server block disks to Volumes, and backups, analytics lakes, and immutable archives to Objects.
3. **Baseline hot vs cold data:** Enable Data Lens data age analytics on pilot shares to measure what percentage of data has not been accessed in 90, 180, or 365 days.
4. **Design tiering targets and licensing:** Select Nutanix Objects or approved public cloud object storage as the warm/cold tier target. Calculate total usable TiB at the primary cluster so tiered data is licensed properly under NUS.
5. **Plan edge-to-core consolidation:** Use Smart Sync for remote branch data flowing into core datacenters and evaluate Geo-Federated Global Namespaces for multi-site S3 applications.
6. **Execute phased migrations:** Start with non-critical SMB and NFS shares using native migration workflows. Script repetitive validation checks via APIs before moving Tier 1 shares.
7. **Apply unified governance:** Enforce per-user quotas on Files, lifecycle expiration rules on Objects, thin provisioning on Volumes, and centralized audit reporting through Data Lens and Nutanix Central.
8. **Review quarterly:** Revisit growth trends, tiering savings, and license consumption every quarter to keep storage costs predictable.

:::predict The regional engineering share contains 18 TiB, with 11 TiB untouched in the age report. The owner requires retention and users rely on the current path. What is the next appropriate action?
Validate an approved object target and recall behavior with the owner, then pilot tiering while preserving the share namespace. Record source-cluster licensed capacity and verify user access after the pilot. The report identifies a placement candidate, while the retention requirement rules out deletion.
:::

```oca-lab
{
  "id": "ncpus-25-regional-tiering-branch",
  "type": "branch",
  "title": "Review a regional Files tiering proposal",
  "prompt": "Use the engineering share evidence to select a controlled next step.",
  "start": "candidate",
  "nodes": {
    "candidate": {
      "prompt": "The share is 18 TiB, with 11 TiB untouched. The owner requires retention and users rely on its current path. What should happen next?",
      "choices": [
        {"label": "Delete the untouched data because the age report proves it is obsolete.", "verdict": "avoid", "outcome": "This would violate the stated retention requirement.", "explain": "The report describes access history, not business value or authorization to delete. Keep the records and evaluate an approved tiering destination."},
        {"label": "Validate an approved target and recall behavior, then run a limited tiering pilot that preserves the share path.", "verdict": "best", "outcome": "The pilot tests placement while retaining user access.", "explain": "The owner’s retention constraint and path dependency are explicit. A pilot can verify recall, permissions, and transparency before wider policy use.", "next": "capacity"}
      ]
    },
    "capacity": {
      "prompt": "The pilot places 2 TiB on a secondary Nutanix Objects cluster. What belongs in the source-cluster capacity review?",
      "choices": [
        {"label": "Count only hot flash because tiered content has left the source cluster.", "verdict": "avoid", "outcome": "The estimate omits tiered capacity from the source obligation.", "explain": "The lesson’s NUS rule says tiered capacity remains licensed at the primary source cluster. Placement on a secondary target does not remove that accounting requirement."},
        {"label": "Include the tiered amount in the primary source cluster’s licensed usable capacity calculation.", "verdict": "best", "outcome": "The review follows the stated source licensing rule.", "explain": "Data placement changed, but the stated source accounting did not. Record the tiered amount with the primary cluster evidence."}
      ]
    }
  },
  "trademark": "Illustrative Nutanix Unified Storage exercise. Nutanix is a trademark of Nutanix, Inc. OpenCert Academy is not affiliated with Nutanix."
}
```

:::warning Common pitfalls
- **Forgetting that tiered data is still licensed at the primary cluster.** Estimating NUS licenses using only active hot flash capacity leads to compliance shortfalls during renewal audits.
- **Treating all three protocols as interchangeable.** Storing high-IOPS transactional databases on Objects or using Files for raw block cluster witnesses creates severe performance and stability problems.
- **Enabling aggressive tiering without checking recall patterns.** Tiering frequently scanned analytics folders to distant cloud storage increases latency and egress charges.
- **Skipping dark-data analysis before migrating.** Migrating decades of obsolete duplicates wastes expensive flash capacity and slows cutover schedules.
- **Ignoring IAM and audit consistency across sites.** Unified management only delivers security value when access policies are standardized across edge, core, and cloud.
:::

:::exam-lens Exam focus
- Explain how NUS consolidates Files, Volumes, and Objects under unified management (Prism and Nutanix Central).
- Describe data age analytics and intelligent tiering from Files to Nutanix Objects, AWS S3, Wasabi, or Azure Blob.
- Recall the NUS licensing rule for tiered capacity (licensed at the source primary cluster; no duplicate license on a secondary Nutanix target).
- Identify native migration for both SMB and NFS shares plus API automation support.
- Explain Geo-Federated Global Namespaces and Smart Sync for distributed edge, core, and cloud environments.
:::

### Evidence before tiering

For the regional engineering share, 18 TiB is visible and 11 TiB has no recorded access during the report period. The owner confirms that quarterly close records must be retained, and users depend on the existing share path. These facts support a tiering pilot, not deletion. Validate the approved target, recall behavior, permissions, and user experience with a small dataset. A quiet access history describes observed use; it does not establish that the records have no business value.

Two causes can explain a rising capacity curve. Active project work may be growing, or old content may be accumulating because a lifecycle process stopped. Compare dated growth reports with age distributions by share. Growth concentrated in recently active directories supports a forecast and capacity plan. Growth concentrated in older directories supports an investigation of policy status and target health. A single cluster total cannot distinguish the causes.

Protocol selection is another separate decision. A shared drive points to Files, a VM block device to Volumes, and an S3 API application to Objects. Similar capacity does not make their access semantics equivalent. Record the application protocol, protection requirement, access pattern, and recovery expectation before selecting a destination. For a migration, compare representative file counts and permissions, test dependent jobs against the new path, and retain a rollback point. A completed copy does not prove that the application is ready.

## Summary

Nutanix Unified Storage shifts storage administration from managing isolated hardware arrays to unified, software-defined data management. By combining AOS efficiency features with intelligent tiering, data age analytics, native SMB and NFS migrations, Smart Sync, and Geo-Federated Global Namespaces, teams can keep hot data fast while moving warm and cold records to lower-cost object tiers. Pairing those capabilities with Nutanix Central and Data Lens provides consistent visibility, compliance governance, and predictable capacity planning across edge, core, and cloud.
