---
id: pca-l-1.4
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.4]
lang: en
title: "Creating a migration plan: assessment, Migration Center and migration waves"
summary: "How to plan a migration to Google Cloud: discovery and assessment with Migration Center, dependency and network planning, choosing migration approaches, workload testing, and the documents and diagrams a plan needs."
origin: ai-draft
sources:
  - url: https://cloud.google.com/migration-center/docs/migration-center-overview
    title: "Migration Center overview (Google Cloud)"
    checked: 2026-11-24
    expect: ["migration center"]
  - url: https://cloud.google.com/architecture/migration-to-gcp-getting-started
    title: "Migrate to Google Cloud: Get started"
    checked: 2026-11-24
    expect: ["migration"]
  - url: https://cloud.google.com/vmware-engine/docs/overview
    title: "Google Cloud VMware Engine overview"
    checked: 2026-11-24
    expect: ["vmware engine"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Legacy data center lease expiry drives a phased wave migration
A European insurer will close its last data center in 14 months. It runs 900 VMs on VMware, 60 Oracle and SQL Server databases, a file server farm and some mainframe batch jobs. Previous attempts stalled because each team planned its own move with no shared inventory. The CIO asks the cloud architect for a single migration plan, with an assessment of every workload, a recommended approach per group, the network needed during migration, and a schedule of waves the business can agree to.
:::

## Assess workloads with Migration Center and plan migration waves

### The migration phases

Google's migration guidance describes phases: **assess** the current environment, **plan** the foundation and the waves, **deploy** (migrate) workloads, and **optimize** them after the move. A migration plan is the output of the first two phases and is revisited as waves complete.

### Discovery and assessment with Migration Center

**Migration Center** is Google Cloud's hub for migration planning. It collects inventory and performance data (from a discovery client, imported files or connectors to existing tools), groups assets, shows dependencies, and produces **TCO and cost reports** that compare current costs with Google Cloud options, including right-sized machine types and pricing models. Use it to answer: what do we have, how big is it really, what depends on what, and what will it cost on Google Cloud.

### Migration approaches

| Approach | Meaning | Google Cloud path |
|---|---|---|
| Rehost (lift and shift) | Move VMs as they are | Migrate to Virtual Machines into Compute Engine, or Google Cloud VMware Engine |
| Replatform (lift and optimize) | Small changes to use managed services | Databases to Cloud SQL or AlloyDB, apps to containers on GKE or Cloud Run |
| Refactor or rearchitect | Change code for cloud-native services | Microservices, serverless, managed messaging |
| Repurchase | Replace with SaaS | Move to a SaaS product |
| Retire | Switch off unused systems | Decommission |
| Retain | Keep on-premises for now | Hybrid connectivity |

Deadline-driven exits often rehost or move to VMware Engine first, then modernize the most valuable applications.

### Dependencies, testing and network planning

- **Dependency planning** groups servers that talk to each other into the same wave, so an application and its database move together.
- **Network planning** sets up hybrid connectivity (Cloud Interconnect or HA VPN), IP address plans without overlaps, DNS forwarding between on-premises and Cloud DNS, and firewall rules before the first wave.
- **Workload testing** runs each migrated workload in Google Cloud before cutover: functional tests, performance tests, failover tests and a rollback rehearsal.

### Licenses and financial impact

Licensing changes the business case: some licenses can move to the cloud (bring your own license), some require **sole-tenant nodes**, others are cheaper to replace with included licensing or a managed service. Financial impact includes run costs, migration costs (tools, people, double running during the move), and savings from retiring hardware and data center contracts.

### Plan documents and diagrams

A migration plan normally includes: the inventory and assessment summary, the target architecture diagram (landing zone, networks, projects), the approach per workload group, the wave schedule, the cutover and rollback procedure, the test plan, the risk register, the cost model and the communication plan.

### Moving data

Databases move with **Database Migration Service** (continuous replication with short cutover for MySQL, PostgreSQL, SQL Server and Oracle to supported targets). Large file sets move over the network with Storage Transfer Service, or offline with Transfer Appliance when the network is too slow for the volume and deadline.

### Risk register

List the main migration risks with an owner and a mitigation: skills gaps (training and partner support), unknown dependencies (longer discovery), license audits (review contracts before moving), hybrid link capacity (monitor and upgrade before large waves), and business freeze periods (agree blackout dates).

```oca-lab
{
  "id": "pca-l-1-4-migration-wave",
  "type": "branch",
  "title": "Choose a migration wave strategy",
  "prompt": "A data center lease expires in 9 months. Plan migration approaches for legacy workloads.",
  "trademark": "Simulated browser lab aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud and gcloud are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "start": "urgent",
  "nodes": {
    "urgent": {
      "prompt": "A stable billing app must exit the data center quickly with minimal code changes.",
      "choices": [
        {
          "label": "Lift and shift (rehost) first, then optimize after cutover",
          "next": "wave",
          "verdict": "best",
          "outcome": "Meets the 9-month deadline with lower change risk",
          "explain": "Rehosting reduces schedule risk before pursuing deeper refactoring."
        },
        {
          "label": "Rewrite the entire billing app as microservices before moving",
          "verdict": "avoid",
          "outcome": "High risk of missing the lease deadline with scope creep",
          "explain": "Large rewrites during tight exit windows often stall."
        }
      ]
    },
    "wave": {
      "prompt": "Which workloads belong in Wave 1?",
      "choices": [
        {
          "label": "Low-risk internal tools to validate landing zone IAM, networking, and monitoring",
          "verdict": "best",
          "outcome": "Team refines runbooks safely before moving core revenue apps",
          "explain": "Pilot waves de-risk later production cutovers."
        },
        {
          "label": "The core revenue database with no prior rehearsal",
          "verdict": "avoid",
          "outcome": "Exposes critical revenue to untested landing zone gaps",
          "explain": "Never put crown-jewel systems in Wave 1."
        }
      ]
    }
  }
}
```

## Select rehost, replatform, refactor, or retire per application

The architect's plan for the insurer:

1. **Discovery** (weeks 1 to 6): Migration Center collects 30 days of performance data from vCenter and imports the CMDB. Results: 900 VMs, average CPU use 12 percent, 140 VMs with no network traffic in 30 days.
2. **Foundation** (weeks 4 to 10): landing zone with organization, folders, Shared VPC, Cloud Interconnect to both data center sites, Cloud DNS forwarding zones, logging and organization policies.
3. **Approach by group**:

| Group | VMs | Approach | Target |
|---|---|---|---|
| Unused servers | 140 | Retire | Decommission |
| General app servers | 520 | Rehost | Compute Engine via Migrate to Virtual Machines, right-sized |
| Vendor appliances certified only on VMware | 120 | Rehost | Google Cloud VMware Engine |
| SQL Server and PostgreSQL databases | 45 | Replatform | Cloud SQL, migrated with Database Migration Service |
| Oracle databases with licensing constraints | 15 | Rehost first | Compute Engine sole-tenant nodes or Bare Metal Solution, review later |
| Customer portal | 25 | Refactor in phase 2 | Cloud Run and Cloud SQL |
| Mainframe batch | n/a | Retain for now | Hybrid connectivity, separate program |

4. **Waves**: 12 waves of about 50 VMs, grouped by dependency maps, each with a test migration, a weekend cutover window and a rollback rehearsal.
5. **Cost**: Migration Center TCO report shows a 28 percent lower run cost after right-sizing, excluding modernization savings.

Each wave's runbook lists the servers, their dependencies, test cases, owners, the cutover time line and the rollback trigger ("if order tests fail after 2 hours, revert DNS and power on source VMs").

Run automated dependency discovery first so chatty app-to-database pairs move in the same wave rather than suffering cross-WAN latency between on-premises and Google Cloud.

:::predict Why should migration waves start with low-risk, well-understood workloads before moving core databases?
Pilot waves validate landing zone IAM, networking, monitoring, and cutover runbooks with minimal business blast radius.
:::

:::warning Avoid migrating tightly coupled systems separately without measuring latency
- **Starting waves before the landing zone and network are ready.** Teams then build insecure shortcuts.
- **Sizing from current allocations.** Use measured utilization from Migration Center.
- **Ignoring dependencies.** Split applications suffer from latency over the hybrid link.
- **Forgetting licenses.** License rules can change the target and the cost.
- **No rollback plan.** Every cutover needs a tested way back.
- **Refactoring under a hard deadline.** Rehost first, modernize when the data center is closed.
:::

:::exam-lens Sequence discovery, landing zone readiness, and wave execution
- Use Migration Center for discovery, assessment, grouping and cost estimates.
- Choose rehost, replatform, refactor, repurchase, retire or retain for workloads.
- Plan dependencies, hybrid networking, testing and rollback for migration waves.
- Consider licensing and financial impact in the plan.
- Choose data migration tools such as Database Migration Service, Storage Transfer Service and Transfer Appliance.

Key takeaways:

- Assess, plan, migrate, optimize: the plan comes from the first two phases.
- Migration Center gives inventory, utilization, dependencies and TCO.
- Each workload group gets an approach, often rehost first under a deadline.
- The landing zone, hybrid network and DNS come before the first wave.
- Waves are dependency-based, tested and reversible.
:::
