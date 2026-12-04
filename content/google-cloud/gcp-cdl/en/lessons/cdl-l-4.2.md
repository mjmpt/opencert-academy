---
id: cdl-l-4.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.2]
lang: en
title: "\"Google Cloud compute: Compute Engine, GKE, Cloud Run and Cloud Run functions\""
summary: "The business value of running virtual machines on Compute Engine, containers on GKE, and serverless code on Cloud Run and Cloud Run functions, and how to choose between them."
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/instances
    title: "Compute Engine instances (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["virtual machine"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview
    title: "GKE overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Kubernetes", "Autopilot"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "What is Cloud Run (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Run", "scale"]
  - url: https://cloud.google.com/functions/docs/concepts/overview
    title: "Cloud Run functions overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Run functions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A media company runs a news website, a video transcoding service and a set of small scripts that resize images when editors upload them. Traffic jumps tenfold when big news breaks. The platform team spends half its week patching servers and resizing clusters by hand. In a post-incident review after the site slowed during an election night, the head of engineering writes: "We need the right compute option for each job, and we need it to scale without us."

## What you need to know

### Compute Engine: virtual machines on Google's infrastructure

**Compute Engine** lets you create and run virtual machines on Google's infrastructure. You choose the machine type (CPU, memory, GPUs), the operating system image, disks and network.

Business value:

- **Control and compatibility**: run almost any software, including commercial apps that need a specific operating system.
- **Fast migration**: rehost existing servers with few changes.
- **Choice of machine types**, from small general-purpose VMs to memory-optimized and accelerator-optimized machines.
- **Flexible pricing**: on-demand, committed use discounts for steady workloads, and Spot VMs for interruptible work.
- **Scaling and resilience** with managed instance groups, autoscaling and load balancing.

The tradeoff: you manage the operating system, patching and much of the scaling design.

### GKE: managed Kubernetes for containers

**Google Kubernetes Engine (GKE)** is Google's managed Kubernetes service. Kubernetes started at Google, and GKE runs the control plane for you. GKE offers two modes:

- **Autopilot**: Google manages the nodes, scaling and much of the security configuration. You deploy workloads and pay for the resources they request.
- **Standard**: you manage node pools and have more control over the configuration.

Business value: containers run the same everywhere, many services share infrastructure efficiently, deployments and rollbacks are fast, and the platform scales and repairs itself. GKE fits organizations running many containerized services or needing Kubernetes portability.

### Cloud Run: serverless containers

**Cloud Run** is a fully managed serverless platform for running containers. You deploy a container image or source code; Cloud Run gives it an HTTPS endpoint, scales it with requests, and can scale to zero when there is no traffic.

Business value: no servers or clusters to manage, pay for what you use, fast deployment, and automatic scaling for spiky traffic. It fits web apps, APIs and background jobs that are packaged as containers.

### Cloud Run functions: event-driven code

**Cloud Run functions** (formerly Cloud Functions) run small pieces of code in response to events or HTTP requests, such as a file landing in a Cloud Storage bucket or a message on a Pub/Sub topic. You write a function; Google builds and runs it on Cloud Run.

Business value: very little to manage, quick to build glue logic and automations, and cost tied to actual events.

### Choosing

| Option | You manage | Scales | Best for |
|---|---|---|---|
| Compute Engine | OS, software, scaling design | With instance groups | Legacy and commercial apps, full control, special hardware |
| GKE | Workloads (Autopilot) or nodes too (Standard) | Pods and nodes | Many containerized services, Kubernetes portability |
| Cloud Run | Container or source code | Automatically, including to zero | Web apps and APIs in containers, spiky traffic |
| Cloud Run functions | A function | Per event | Event-driven glue code and automation |

A rule of thumb: pick the most managed option that meets the technical need. Move toward VMs only when you need the control.

### Scaling and paying with each option

Each option scales and bills differently, and that often decides the choice. Compute Engine bills for VM time while the VM runs, whether it is busy or not, so idle VMs cost money. Managed instance groups can add and remove VMs, but there is always some minimum. GKE Autopilot bills for the resources your workloads request, and Standard bills for the nodes you run. Cloud Run bills for the resources used while requests are handled (or for instance time if you choose that), and it can scale to zero, so a service with no traffic at night costs little. Cloud Run functions bill per invocation and compute time. For workloads with long quiet periods and short spikes, the serverless options usually win on cost. For steady, heavy workloads that run all day, VMs or GKE with committed use discounts can be cheaper. Leaders should ask for the traffic pattern before approving a platform.

### Portability

Containers are a common thread. A container image built for Cloud Run can also run on GKE, and the other way round, because both use standard container images. That keeps options open: a team can start on Cloud Run and move to GKE later if it needs more control.

## How it works in practice

The head of engineering assigns each workload.

```text
Workload                    Today                Target                Reason
News website (stateless)    6 VMs, manual scale  Cloud Run             10x spikes, scale to zero at night
Video transcoding           4 big VMs            GKE Autopilot         many parallel container jobs
Image resize on upload      cron script on VM    Cloud Run functions   trigger: Cloud Storage object finalized
Licensed ad server          2 VMs (vendor OS)    Compute Engine        vendor certifies only its OS image
```

### Election night, again

At the next big event, Cloud Run adds instances within seconds as requests climb, then removes them as traffic falls. The transcoding service queues jobs that GKE runs in parallel containers. Each image upload triggers a function that writes thumbnails, with no server waiting idle. Only the ad server still runs on VMs, in a managed instance group with autoscaling.

### What the team gains

Patching drops to the two ad server VMs. The bill follows traffic instead of peak capacity. Releases become container deployments that can roll back in minutes. The team now spends time on product features.

## Common pitfalls

- **Using VMs for everything.** Many web workloads run better and cheaper on Cloud Run.
- **Choosing GKE for one small app.** Kubernetes adds concepts; Cloud Run may be enough.
- **Forgetting scale to zero has a cost.** The first request after idle can be slower; set minimum instances if that matters.
- **Treating functions as a full application platform.** Functions fit small, event-driven tasks; larger services belong on Cloud Run or GKE.
- **Ignoring licensing.** Some commercial software is supported only on specific VMs.

## Exam focus

- Explain the business value of Compute Engine for running VMs.
- Explain the business value of GKE for deploying and managing containers, including Autopilot.
- Explain the business value of serverless with Cloud Run and Cloud Run functions.
- Choose the compute option that fits control needs, traffic pattern and team effort.

## Summary

- Compute Engine: VMs with full control and flexible pricing.
- GKE: managed Kubernetes; Autopilot manages nodes for you.
- Cloud Run: serverless containers that scale with requests, even to zero.
- Cloud Run functions: event-driven code with minimal management.
- Choose the most managed option that still meets the requirement.
