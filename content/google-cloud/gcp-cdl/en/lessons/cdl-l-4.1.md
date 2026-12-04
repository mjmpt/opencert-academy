---
id: cdl-l-4.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.1]
lang: en
title: "\"Moving to the cloud: migration terms and compute basics\""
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

## Scenario

A manufacturing company has 220 servers in two old server rooms. Some run the ERP system, some run a shop-floor reporting tool nobody has opened in a year, and some run a custom order portal written ten years ago. The CIO has signed a plan to leave the server rooms within two years. The migration lead's first ticket reads: "Inventory every workload and decide what happens to each one. Use the same words as the cloud provider so finance and the partner understand us."

## What you need to know

### Workloads and discovery

A **workload** is an application or service together with the resources it needs, such as its servers, databases and storage. Migration plans are made per workload, not per server.

**Discovery and assessment** is the first phase. You find every workload, measure how it is used, map its dependencies (which apps talk to which databases), and estimate cost and effort in the cloud. On Google Cloud, **Migration Center** helps collect inventory data, analyze it, and estimate the cost of running it on Google Cloud. Skipping this step causes surprises later, such as a forgotten app that depends on a server you just shut down.

### The migration approaches

The exam guide lists the terms below. Learn what each one means and when it fits.

- **Retire**: switch the workload off because nobody needs it. The unused reporting tool is a candidate. It saves money immediately.
- **Retain**: keep the workload where it is for now, because it cannot or should not move yet (a regulator rule, a contract, a mainframe).
- **Rehost (lift and shift)**: move the workload to cloud VMs with minimal or no changes. Fastest way out of a datacenter. You get cloud infrastructure but few new benefits.
- **Replatform (move and improve)**: move with some optimization to use cloud services, such as moving the database to a managed service, without rewriting the app.
- **Refactor**: change the application's code and architecture to use cloud-native features, such as breaking it into services or containers.
- **Reimagine**: rethink the business process and rebuild it with modern cloud, data and AI services, sometimes replacing the app entirely.

Note a naming difference: Google's Cloud Architecture Center describes replatform as "lift and optimize" and uses "move and improve" for refactor. The exam guide pairs "move and improve" with replatform. On the exam, follow the guide's wording; in real projects, agree the definitions with your partner up front.

| Approach | Change to the app | Speed | Cloud benefit |
|---|---|---|---|
| Retire | Turned off | Immediate | Cost saved |
| Retain | None, stays put | n/a | None yet |
| Rehost | Little or none | Fast | Low to medium |
| Replatform | Some components swapped for managed services | Medium | Medium |
| Refactor | Code and architecture change | Slower | High |
| Reimagine | Process and app redesigned | Slowest | Highest |

### Compute terms

- **Virtual machine (VM)**: a software computer with its own operating system, running on a physical host. Compute Engine provides VMs.
- **Containers and containerization**: packaging an application with its dependencies into a lightweight, portable unit that shares the host's operating system kernel. Containers start fast and run the same on a laptop, on premises or in the cloud.
- **Applications and microservices**: a monolithic application is one large unit. A microservices architecture splits it into small, independent services that communicate through APIs and can be deployed and scaled separately.
- **Serverless computing**: you run code or containers without managing servers. The provider handles provisioning and scaling, often down to zero, and you pay for what you use. Cloud Run is an example.
- **Spot VMs**: VMs offered at significant discounts from spare capacity. Compute Engine can preempt (stop or delete) them at any time to reclaim capacity, so they fit fault-tolerant work such as batch jobs and rendering, not a database that must always be up.
- **Kubernetes**: an open source system for deploying, scaling and managing containers. Google Kubernetes Engine (GKE) is Google's managed Kubernetes service.
- **Autoscaling**: automatically adding or removing resources based on load. Managed instance groups can add VMs when CPU use rises and remove them when it falls.
- **Load balancing**: spreading incoming traffic across many backends, and sending traffic only to healthy ones. Cloud Load Balancing does this.
- **Managed services**: services where the provider runs the infrastructure, patching, backups and scaling, such as Cloud SQL or BigQuery. Your team focuses on using them.

## How it works in practice

After four weeks of discovery with Migration Center, the migration lead presents the plan.

```text
Workload                  Users  Decision     Target
Shop-floor reports (old)  0      Retire       none, archive data to Cloud Storage
Mainframe payroll         HR     Retain       review in year 2
ERP (vendor certified)    600    Rehost       Compute Engine VMs
ERP database              ERP    Replatform   Cloud SQL (managed)
Order portal (monolith)   2,000  Refactor     containers on GKE, split into services
Quote process (email+xls) sales  Reimagine    new app on Cloud Run + Gemini drafting
Nightly batch renders     eng    Rehost       Spot VMs in a managed instance group
```

### Why these decisions

The ERP vendor supports only specific operating systems, so rehosting is safest. Moving its database to Cloud SQL removes patching and backup work with no code change: that is the "improve" part. The order portal has busy seasons and frequent releases, so splitting it into containerized services on GKE lets each part scale and ship on its own. The quote process is slow and manual, so the team redesigns it rather than copying it. Batch renders can restart if interrupted, so Spot VMs cut their cost.

### Waves

The lead groups workloads into waves: easy rehosts first to build skills and confidence, then replatforms, then the refactor and reimagine projects. Each wave has a rollback plan and a cutover window agreed with the business.

## Common pitfalls

- **Skipping discovery.** Unknown dependencies break apps after cutover. Inventory first.
- **Migrating everything as is.** Some workloads should be retired; some deserve a redesign.
- **Using Spot VMs for critical, always-on systems.** They can be preempted at any time.
- **Thinking containers and VMs are the same.** Containers share the host kernel and are lighter; VMs each have a full operating system.
- **Expecting big benefits from pure rehosting.** It is fast but changes little; plan later optimization.

## Exam focus

- Define workload and explain discovery and assessment.
- Choose retire, retain, rehost, replatform, refactor or reimagine for a described workload.
- Define VMs, containers, microservices, serverless, Spot VMs, Kubernetes, autoscaling, load balancing and managed services.
- Explain the tradeoff between speed of migration and cloud benefit.

## Summary

- Plan migrations per workload, starting with discovery and assessment.
- Retire and retain decide what not to move; rehost, replatform, refactor and reimagine decide how to move.
- More change takes longer but gives more cloud benefit.
- Containers are light and portable; Kubernetes and GKE run them at scale.
- Spot VMs are cheap but can be preempted; use them for fault-tolerant work.
- Autoscaling and load balancing keep apps responsive and resilient.
