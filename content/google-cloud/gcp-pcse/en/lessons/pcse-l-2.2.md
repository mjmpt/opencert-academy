---
id: pcse-l-2.2
exam: gcp-pcse
exam_version: "English exam guide PDF, no version number or date printed (guide mentions securing AI workloads and Gemini Enterprise Agent Platform)"
objective_ids: [pcse-2.2]
lang: en
title: "Configuring boundary segmentation"
summary: "Segment VPC architectures with Shared VPC, VPC Network Peering, firewall rules, N-tier network isolation, and VPC Service Controls perimeters."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vpc/docs/shared-vpc
    title: "Shared VPC (Google Cloud)"
    checked: 2026-12-08
    expect: ["shared vpc", "host project"]
  - url: https://cloud.google.com/vpc/docs/vpc-peering
    title: "VPC Network Peering (Google Cloud)"
    checked: 2026-12-08
    expect: ["vpc network peering"]
  - url: https://cloud.google.com/firewall/docs/firewalls
    title: "VPC firewall rules (Google Cloud)"
    checked: 2026-12-08
    expect: ["firewall rules"]
  - url: https://cloud.google.com/vpc-service-controls/docs/overview
    title: "Overview of VPC Service Controls (Google Cloud)"
    checked: 2026-12-08
    expect: ["vpc service controls", "service perimeter"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A healthcare analytics provider hosts a three-tier patient portal (web frontend, application API, and backend database) plus a sensitive BigQuery and Cloud Storage data lake across three separate projects. Right now, every tier sits in the default VPC with permissive internal allow rules, and a compromised frontend VM could reach the database directly or copy BigQuery tables out to an attacker's personal Cloud Storage bucket using stolen credentials. You must segment the network boundaries for N-tier isolation, centralize network governance across projects, and deploy a data exfiltration perimeter around managed Google Cloud services.

## What you need to know

### VPC security properties and firewall rules

A Google Cloud **Virtual Private Cloud (VPC)** is a global software-defined network spanning regions, while **subnets** are regional IP ranges. Every VPC has two **implied firewall rules** that cannot be deleted (lowest priority `65535`):

- **Implied allow egress**: Allows all outbound traffic (`0.0.0.0/0`). Override this with explicit lower-numeric-priority (higher precedence) deny egress rules where strict egress control is required.
- **Implied deny ingress**: Blocks all inbound traffic (`0.0.0.0/0`).

Note that the **default VPC** automatically includes convenience ingress rules allowing internal RFC 1918 traffic (`default-allow-internal`), SSH, RDP, and ICMP from `0.0.0.0/0`. For production workloads, enforce `constraints/compute.skipDefaultNetworkCreation`, build custom-mode VPCs, and create explicit least-privilege firewall rules targeting **service accounts** or **secure tags** rather than broad CIDR ranges.

### Shared VPC vs VPC Network Peering

Organizations running multiple projects need a way to connect workloads privately while maintaining clear administrative boundaries:

- **Shared VPC**: A single centralized **host project** owns the VPC networks, subnets, Cloud Routers, VPNs, and firewall rules, managed by the central network/security team. Multiple **service projects** attach to the host project and deploy VMs, GKE clusters, or Cloud Run connectors into delegated subnets without permission to alter firewall rules or routes. Shared VPC keeps network administration cleanly separated from application teams within the same Cloud Organization.
- **VPC Network Peering**: Connects two independent VPC networks (even across **different Google Cloud organizations**) over Google's private backbone using internal IPs. Each VPC admin retains independent control of their own firewalls and routes. Crucially, **VPC Network Peering is non-transitive**: if VPC A peers with VPC B, and VPC B peers with VPC C, VPC A cannot reach VPC C through VPC B. For transitive hub-and-spoke routing across many VPCs, use **Network Connectivity Center (NCC)** VPC spokes or dual-NIC network virtual appliances.

### Network isolation and N-tier data encapsulation

To isolate an **N-tier application** (for example, presentation web tier -> middleware app tier -> database tier):

- **Dedicated subnets per tier**: Assign distinct regional CIDR blocks (such as `10.10.1.0/24` for web, `10.10.2.0/24` for app, `10.10.3.0/24` for DB) inside a Shared VPC.
- **Identity-scoped firewall rules**: Do not just filter by subnet CIDR; bind each tier's firewall rules to its **workload service account** (or IAM **secure tag**). Allow `web-sa` to talk to `app-sa` only on TCP 8443, and `app-sa` to talk to `db-sa` only on TCP 5432. Block `web-sa` directly reaching `db-sa`.
- **Internal load balancers between tiers**: Place an internal Application Load Balancer or internal passthrough Network Load Balancer between tiers for health checks, TLS termination, and zero-trust encapsulation.
- **Separate VPCs or VRFs**: When regulatory mandates require strict L3 routing separation (such as PCI-DSS cardholder data environment vs corporate IT), place workloads in distinct VPCs connected only through inspected NVA firewalls or Private Service Connect rather than putting everything in one Shared VPC.

### VPC Service Controls

Standard VPC firewalls only govern **network packets** entering or leaving VMs; they do **not** stop a caller with valid IAM credentials from calling `storage.googleapis.com` or `bigquery.googleapis.com` over the internet or exfiltrating data from a VM to an external project's bucket.

**VPC Service Controls** creates an organization-level **service perimeter** around Google Cloud projects and VPC networks to prevent **data exfiltration** from multi-tenant Google Cloud APIs (Cloud Storage, BigQuery, Cloud KMS, Secret Manager, Vertex AI, Artifact Registry, and more):

- **Perimeter boundary**: Projects inside a perimeter can freely call protected Google APIs inside the same perimeter, while calls to those protected APIs from **outside** the perimeter (including the public internet or a non-perimeter attacker project) are blocked, even if the caller holds valid IAM permissions (`roles/owner`).
- **Preventing copy-out exfiltration**: A VM inside the perimeter cannot run `gsutil cp` or `bq extract` to an external bucket outside the perimeter unless explicitly permitted by an **egress rule**.
- **Ingress and egress rules**: Fine-grained exceptions allowing specific external identities, source projects, or VPCs to call specific API methods across the perimeter boundary.
- **Access levels**: Grant external corporate admins or CI/CD runners entry through the perimeter using **Access Context Manager** conditions (corporate IP, managed device, specific identity).
- **Perimeter bridges**: Enable two-way API communication between specific projects in two separate regular perimeters (note: **VPC accessible services** restricts which APIs VMs inside the perimeter can call via Private Google Access or Private Service Connect).
- **Dry-run mode**: Always deploy new perimeters or changes in **dry-run mode** first; dry-run logs every request that *would* be blocked in Cloud Audit Logs (`vpcServiceControlsUniqueIdentifier`) without breaking production traffic.

### Comparing boundary segmentation mechanisms

| Mechanism | Protects against | Scope of control | Key limitation |
|---|---|---|---|
| VPC firewall rules / Cloud NGFW | Unauthorized VM-to-VM or L3/L4 traffic | Packets inside/entering/leaving a VPC | Does not govern multi-tenant Google Cloud APIs like BigQuery |
| Shared VPC | Uncontrolled project network sprawl | Centralizes subnets, routes, and firewalls across org projects | All service projects must belong to the same Organization |
| VPC Network Peering | Cross-org or independent VPC traffic | Private IP routing between two VPCs | Non-transitive; overlapping subnet CIDRs disallowed |
| VPC Service Controls | Data exfiltration via Google APIs | API-level perimeter around projects and VPCs | Must pair with Restricted VIP (`restricted.googleapis.com`) to block public API endpoints |

## How it works in practice

You segment the healthcare platform using Shared VPC with service-account-scoped firewall rules for the three tiers, then enclose the data lake in a VPC Service Controls perimeter tested in dry-run mode.

First, set up **Shared VPC** in the central networking project (`net-host-01`), attach the service project (`hc-app-01`), and enforce N-tier firewall rules using service accounts:

```bash
# Enable Shared VPC on the host project and attach the service project
gcloud compute shared-vpc enable net-host-01
gcloud compute shared-vpc associated-projects add hc-app-01 \
  --host-project=net-host-01

# Allow web-sa VMs to reach app-sa VMs only on TCP 8443
gcloud compute firewall-rules create allow-web-to-app \
  --network=hc-shared-vpc \
  --project=net-host-01 \
  --direction=INGRESS \
  --priority=1000 \
  --action=allow \
  --rules=tcp:8443 \
  --source-service-accounts=web-sa@hc-app-01.iam.gserviceaccount.com \
  --target-service-accounts=app-sa@hc-app-01.iam.gserviceaccount.com

# Allow app-sa VMs to reach db-sa VMs only on TCP 5432
gcloud compute firewall-rules create allow-app-to-db \
  --network=hc-shared-vpc \
  --project=net-host-01 \
  --direction=INGRESS \
  --priority=1000 \
  --action=allow \
  --rules=tcp:5432 \
  --source-service-accounts=app-sa@hc-app-01.iam.gserviceaccount.com \
  --target-service-accounts=db-sa@hc-app-01.iam.gserviceaccount.com
```

Because of the implied deny ingress rule, `web-sa` cannot initiate connections to `db-sa` on TCP 5432.

Second, create an Access Context Manager policy and deploy a **VPC Service Controls perimeter** in dry-run mode protecting BigQuery and Cloud Storage in `hc-datalake-01` and `hc-app-01`:

```bash
# Create an access policy at the organization level (if not already present)
gcloud access-context-manager policies create \
  --organization=123456789012 \
  --title="Healthcare Access Policy"

# Create a dry-run VPC Service Controls perimeter around the data lake and app projects
gcloud access-context-manager perimeters dry-run create hc_datalake_perimeter \
  --policy=998877665544 \
  --perimeter-title="Healthcare Data Lake Perimeter" \
  --perimeter-resources="projects/111111111111,projects/222222222222" \
  --perimeter-restricted-services="bigquery.googleapis.com,storage.googleapis.com,secretmanager.googleapis.com" \
  --perimeter-enable-vpc-accessible-services \
  --perimeter-vpc-allowed-services="RESTRICTED-SERVICES"
```

After analyzing dry-run violation logs in Cloud Logging to confirm all legitimate corporate admin IPs and ETL service accounts are covered by an access level or ingress rule, promote the dry-run configuration to live enforcement (`gcloud access-context-manager perimeters dry-run enforce hc_datalake_perimeter --policy=998877665544`). Also configure DNS and routing for `restricted.googleapis.com` (`199.36.153.4/30`) so VMs inside the VPC cannot reach unprotected external APIs.

## Common pitfalls

- **Assuming VPC Network Peering is transitive.** Peering A to B and B to C never lets A reach C. Use Network Connectivity Center or a transit virtual appliance if transitive routing is required.
- **Relying on VPC firewall rules to prevent BigQuery or Cloud Storage data exfiltration.** Firewalls only inspect VPC network traffic, not API calls from compromised credentials over the public internet or cross-project exports. Use **VPC Service Controls** for API perimeter protection.
- **Using `private.googleapis.com` instead of `restricted.googleapis.com` inside a VPC Service Controls perimeter.** `private.googleapis.com` (`199.36.153.8/30`) allows access to all Google APIs, including services not supported by VPC Service Controls, creating an exfiltration path. Use `restricted.googleapis.com` (`199.36.153.4/30`) or Private Service Connect with `vpc-sc` bundles.
- **Deploying a live VPC Service Controls perimeter without dry-run testing.** Enabling an enforced perimeter immediately blocks Cloud Build, Terraform runners, or admins coming from outside the perimeter. Always validate with `perimeters dry-run` first.
- **Overlooking Shared VPC service project subnet permissions.** Granting `roles/compute.networkUser` at the host project level lets service project teams attach VMs to *any* subnet in the Shared VPC. Grant `compute.networkUser` only on the specific delegated subnet (`--subnet`).

## Exam focus

- Distinguish **Shared VPC** (centralized network control in one organization across host and service projects) from **VPC Network Peering** (decentralized, non-transitive connection across same or different organizations).
- Design **N-tier segmentation** using separate subnets, **service-account-scoped or secure-tag-scoped firewall rules**, and internal load balancers.
- Know when **VPC Service Controls** is the right answer: stopping **data exfiltration** to external projects, protecting multi-tenant APIs (`bigquery`, `storage`), combining with **Access Context Manager** access levels, **ingress/egress rules**, **perimeter bridges**, and **dry-run mode**.
- Remember that `restricted.googleapis.com` (`199.36.153.4/30`) restricts reachable APIs strictly to VPC Service Controls supported services.

## Summary

- VPC networks start with implied deny ingress and implied allow egress; build custom VPCs and bind least-privilege firewall rules to service accounts or secure tags.
- Shared VPC separates network administration (host project) from workload deployment (service projects), while VPC Network Peering links independent VPCs non-transitively.
- N-tier isolation combines regional subnet separation, service-account firewall rules, and internal load balancing.
- VPC Service Controls creates API-level service perimeters that block data exfiltration even when an attacker holds valid IAM credentials, and should always be validated in dry-run mode before enforcement.
