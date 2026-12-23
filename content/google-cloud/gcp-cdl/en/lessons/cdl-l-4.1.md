---
id: cdl-l-4.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.1]
lang: en
title: "Moving to the cloud: migration terms and compute basics"
summary: "Workloads, discovery and assessment, the migration approaches from retire to reimagine, and the compute terms (VMs, containers, microservices, serverless, Spot VMs, Kubernetes, autoscaling, load balancing, managed services)."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/migration-to-gcp-getting-started
    title: "\"Migrate to Google Cloud: Get started (Cloud Architecture Center)\""
    checked: 2026-11-24
    expect: ["rehost", "replatform", "refactor"]
  - url: https://cloud.google.com/migration-center/docs/migration-center-overview
    title: "Migration Center overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Migration Center"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["Spot VMs", "preempt"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview
    title: "GKE overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Kubernetes"]
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["load balancing"]
  - url: https://cloud.google.com/compute/docs/instance-groups
    title: "Instance groups (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["autoscaling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Closing two server rooms within twenty-four months
A manufacturing enterprise operates 220 servers spread across two aging server rooms: its core ERP platform, a forgotten shop-floor reporting tool untouched for over a year, a ten-year-old monolithic order portal, nightly batch rendering machines, and a legacy mainframe handling payroll. With a signed mandate to exit both server rooms in twenty-four months, the migration lead receives one clear opening ticket: "Inventory every workload and agree on its migration disposition using shared cloud vocabulary across finance, IT, and partners."
:::

## Workloads, discovery, and the six migration approaches

Migration plans operate per **workload** (an application paired with its databases, storage, network links, and business owners), never server by server. **Discovery and assessment** comes first: catalog active apps, measure real CPU/memory/storage demand, map hidden dependencies, and estimate cloud run cost. On Google Cloud, **Migration Center** automates asset discovery, performance sizing, and total-cost-of-ownership (TCO) estimation before a single VM moves.

| Migration approach | What changes inside the app | Speed to execute | Cloud business benefit |
|---|---|---|---|
| **Retire** | Turned off completely (data archived) | Immediate | Instant cost and risk savings |
| **Retain** | Left on premises temporarily | N/A | Zero change yet (compliance/mainframe) |
| **Rehost** (lift and shift) | Minimal or zero code changes onto cloud VMs | Fast | Low to medium (exits datacenter quickly) |
| **Replatform** (move and improve) | Swap components for managed services (e.g., Cloud SQL) | Medium | Medium (less patching/backup toil) |
| **Refactor** | Restructure code into microservices/containers | Slower | High (elastic scale, faster releases) |
| **Reimagine** | Redesign business process with cloud, data, and AI | Slowest | Highest (transformative new value) |

*Note on naming*: Google's Cloud Architecture Center labels replatform as "lift and optimize" and uses "move and improve" for refactoring; the Cloud Digital Leader exam guide pairs "move and improve" with replatform. Confirm exact terminology early in partner statements of work.

```oca-walkthrough
{
  "id": "cdl-4-1-migration-flow",
  "mode": "flow",
  "title": "Google Cloud migration lifecycle",
  "caption": "Step through the four structured phases recommended for moving enterprise workloads safely off aging datacenters.",
  "trademark": "Illustrative migration lifecycle based on Google Cloud Architecture Center guidance. Google Cloud and Migration Center are trademarks of Google LLC. OpenCert Academy is not affiliated with Google.",
  "nodes": [
    { "id": "assess", "label": "1. Assess" },
    { "id": "plan", "label": "2. Plan" },
    { "id": "deploy", "label": "3. Deploy" },
    { "id": "optimize", "label": "4. Optimize" }
  ],
  "steps": [
    {
      "label": "1. Assess with Migration Center",
      "note": "Discover workloads, collect real utilization metrics, map hidden dependencies, and estimate Google Cloud TCO before touching production.",
      "activeNodes": ["assess"],
      "badge": "Discovery"
    },
    {
      "label": "2. Plan foundation and waves",
      "note": "Build IAM, networking, billing budgets, and security guardrails. Group workloads into waves starting with low-risk pilots.",
      "activeNodes": ["assess", "plan"],
      "activeEdge": "assess->plan",
      "badge": "Landing zone"
    },
    {
      "label": "3. Deploy wave by wave",
      "note": "Execute rehost, replatform, or refactor cutovers inside agreed maintenance windows with documented rollback triggers.",
      "activeNodes": ["plan", "deploy"],
      "activeEdge": "plan->deploy",
      "badge": "Cutover"
    },
    {
      "label": "4. Optimize cost and operations",
      "note": "Rightsize VMs, adopt Spot VMs or committed discounts, modernize databases, and automate SLO monitoring.",
      "activeNodes": ["deploy", "optimize"],
      "activeEdge": "deploy->optimize",
      "badge": "FinOps & SRE"
    }
  ]
}
```

## Essential compute vocabulary for modern migrations

- **Virtual machine (VM)**: isolated software computer running a full guest OS atop physical host hardware (**Compute Engine**).
- **Containers and containerization**: lightweight, portable application packages sharing the host OS kernel, launching identically on laptops, on premises, and in the cloud.
- **Microservices**: splitting large monolithic codebases into small, independently deployable services communicating via APIs.
- **Serverless computing**: running code or containers without managing servers or clusters; platforms scale automatically (often to zero) and bill strictly for usage (**Cloud Run**).
- **Spot VMs**: deeply discounted spare Compute Engine capacity that Google can **preempt** (stop or reclaim) on short notice. Ideal for fault-tolerant batch jobs, rendering, and stateless testing; unsuitable for always-on databases.
- **Kubernetes**: open-source container orchestration platform (**Google Kubernetes Engine / GKE**).
- **Autoscaling**: automatically adding or removing compute instances based on CPU, memory, or request load via **managed instance groups**.
- **Load balancing**: distributing incoming traffic across healthy backend instances (**Cloud Load Balancing**).
- **Managed services**: cloud offerings where Google operates patching, replication, backups, and availability (**Cloud SQL**, **BigQuery**).

## Disposition plan after four weeks with Migration Center

```text
Workload                   Users   Disposition   Target architecture
-------------------------  ------  ------------  ----------------------------------------
Shop-floor reports (old)   0       Retire        Decommission; archive to Cloud Storage
Mainframe payroll          HR      Retain        Keep on premises; reassess Year 2
Vendor-certified ERP       600     Rehost        Compute Engine VMs (certified OS image)
ERP relational database    ERP     Replatform    Cloud SQL (managed patching & backups)
Monolithic order portal    2,000   Refactor      Microservices containers on GKE
Manual quote spreadsheets  Sales   Reimagine     Cloud Run web app + Gemini drafting
Nightly batch renders      Eng     Rehost        Spot VMs inside managed instance group
```

Sequencing waves smartly builds confidence: low-risk rehosts move first to validate IAM, VPCs, and billing alerts, followed by managed database replatforms, and finally high-value refactor and reimagine initiatives.

## Building a cloud landing zone before wave one

Before migrating even one production server, platform teams establish a repeatable **Google Cloud landing zone** inside the resource hierarchy. This baseline configures four shared pillars once so every later wave inherits consistent guardrails automatically:

- **Identity and IAM**: federated SSO synced to corporate HR groups, MFA/2SV enforced globally, zero standing basic `Owner` bindings for day-to-day engineers.
- **Networking and connectivity**: planned non-overlapping VPC CIDR ranges, Private Google Access, Cloud VPN or Interconnect links back to on premises, and default-deny ingress firewall policies.
- **Billing and FinOps**: linked billing accounts, folder-level budgets with 50%/90%/100% alerts, mandatory `owner` and `cost-center` labels, and billing export to BigQuery.
- **Logging and posture**: centralized Cloud Audit Logs routed to an immutable archive project plus Organization Policies enforcing allowed regions and blocking public storage buckets.

## Balancing speed versus technical debt across migration waves

Many enterprises run into **double-bubble costs** during migrations because they pay both legacy datacenter leases and new cloud bills simultaneously until old racks power off. Retiring dead applications early and **rehosting** vendor-locked servers first shrinks exit risk quickly before the lease expires. Crucially, assign a **post-migration optimization sprint** right after datacenter exit so teams rightsizing oversized lift-and-shift VMs, move batch jobs to **Spot VMs**, and convert eligible apps toward managed **Cloud SQL**, **GKE**, or **Cloud Run**.

## Measuring wave readiness and rollback criteria

Treat every migration wave like a formal change ticket with explicit go/no-go gates: complete dependency testing, verified backup restoration inside the target region, updated monitoring dashboards, load-balancer health checks, and a clear **rollback trigger** specifying how DNS or routing reverts cleanly to on premises if latency or error thresholds breach. Rehearsing cutovers on non-critical workloads turns high-stakes exits into predictable, calm engineering weekends.

## Training people and managing partner governance during migrations

Even technically sound **Migration Center** plans stall when internal teams remain unprepared to operate new cloud tooling. Schedule role-based training alongside wave execution so operations engineers learn IAM, VPC firewall rules, Cloud Monitoring, and FinOps dashboards *before* production workloads land on their shift. Define clear partner RACI boundaries inside every statement of work: confirm who owns cutover verification, hypercare support, runbook handoff, and post-exit security reviews so knowledge stays securely inside your organization long after external migration consultants wrap up.

## Tracking business value beyond datacenter exit day

Measure migration success using outcomes executives care about: **percentage of legacy racks retired on schedule**, **incident recovery speed**, **monthly deployment frequency**, and **unit infrastructure cost** after rightsizing. Celebrating each retired server room alongside clean cost and reliability metrics sustains momentum across engineering, finance, and operations through the final refactoring wave and confirms expected cloud benefits materialized on schedule. Document lessons learned after each wave so subsequent cutovers proceed faster, safer, and with fewer surprises.

:::predict An engineer proposes running the company's primary production ERP database on Spot VMs to save 70% on monthly compute charges. Why does architecture review reject that plan?
**Spot VMs can be preempted at any moment** when Google needs spare capacity back. Databases requiring continuous availability need standard persistent VMs (paired with committed use discounts for steady 24x7 loads) or managed **Cloud SQL**. Reserve Spot VMs strictly for interruptible, fault-tolerant batch jobs.
:::

:::warning Skipping discovery breaks hidden dependencies during cutover
Decommissioning a "quiet" server without mapping upstream callers causes silent outages Monday morning. Always run **Migration Center** discovery and dependency mapping before locking wave schedules.
:::

:::exam-lens What Cloud Digital Leader tests on cdl-4.1
Distinguish **retire, retain, rehost, replatform, refactor, and reimagine**, explain the value of **discovery and assessment** (**Migration Center**), and define **VMs, containers, microservices, serverless, Spot VMs, Kubernetes, autoscaling, load balancing, and managed services** in plain business terms.
:::
