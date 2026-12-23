---
id: cdl-l-4.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.2]
lang: en
title: "Google Cloud compute: Compute Engine, GKE, Cloud Run and Cloud Run functions"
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
  - url: https://docs.cloud.google.com/run/docs/configuring/execution-environments
    title: "Cloud Run execution environments"
    checked: 2026-12-23
    expect: ["sandboxed"]
  - url: https://docs.cloud.google.com/run/docs/configuring/billing-settings
    title: "Cloud Run billing settings"
    checked: 2026-12-23
    expect: ["Request-based billing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Election-night spike overwhelms manual scaling
A digital media publisher runs its breaking-news website, a heavy video-transcoding pipeline, and small thumbnail-resizing scripts triggered by editor uploads. Whenever major breaking news hits, traffic surges tenfold inside five minutes. Today, platform engineers spend half their week patching VM operating systems and resizing clusters manually. After an election-night slowdown, leadership mandates assigning every workload to the right self-scaling Google Cloud compute service.
:::

## Comparing Google Cloud's four core compute services

Every compute offering sits along a spectrum trading **low-level infrastructure control** against **managed operational simplicity**:

| Compute option | Customer manages | Scaling & billing behavior | Sweet spot |
|---|---|---|---|
| **Compute Engine** (VMs) | OS, patches, software, scaling config | Instance groups; billed while VM runs | Legacy/commercial apps needing full OS control or custom GPUs |
| **GKE** (managed Kubernetes) | Workloads (**Autopilot**) or node pools (**Standard**) | Pod + node autoscaling; Autopilot bills requested resources | Large microservice estates needing Kubernetes portability |
| **Cloud Run** (serverless containers) | Container image or source code | Automatic request scaling, **down to zero** | Web apps, HTTP APIs, spiky or unpredictable traffic |
| **Cloud Run functions** (event-driven) | Single lightweight function | Invoked per event/HTTP; billed per execution | Glue logic reacting to Cloud Storage uploads or Pub/Sub |

- **Compute Engine** delivers maximum OS flexibility, rapid lift-and-shift migration, custom machine shapes (memory-optimized, GPU-accelerated), committed use discounts for steady 24x7 loads, and **Spot VMs** for interruptible batch tasks.
- **Google Kubernetes Engine (GKE)** runs Google-managed Kubernetes control planes in two modes: **Autopilot** (Google manages underlying nodes, security hardening, and scaling automatically) and **Standard** (customer controls node-pool configuration directly).
- **Cloud Run** runs standard stateless containers behind automatic HTTPS endpoints, scaling out rapidly during breaking-news surges and scaling down to zero overnight so idle services incur minimal charges.
- **Cloud Run functions** (formerly Cloud Functions) execute concise event-driven scripts whenever a file drops into Cloud Storage or a message lands on Pub/Sub, eliminating idle polling servers entirely.

```oca-lab
{
  "id": "cdl-4-2-compute-choice-branch",
  "type": "branch",
  "title": "Decision tree: choose Compute Engine, GKE, Cloud Run, or Cloud Run functions",
  "prompt": "Select the most managed Google Cloud compute service that satisfies the workload's technical constraints.",
  "trademark": "Illustrative compute selection exercise for Google Cloud Digital Leader. Google Cloud, Compute Engine, GKE, Cloud Run, and Cloud Run functions are trademarks of Google LLC. OpenCert Academy is not affiliated with Google.",
  "start": "c1",
  "nodes": {
    "c1": {
      "prompt": "Does the workload require full operating system control, custom kernel builds, or legacy vendor-certified VM images?",
      "choices": [
        {
          "label": "Yes, must run specific OS image or kernel directly",
          "outcome": "Compute Engine",
          "verdict": "best",
          "explain": "Compute Engine lets you choose and manage the guest OS. Use a managed instance group if you need to replace or scale instances from a common template."
        },
        {
          "label": "No, we can deploy code, functions, or standard containers",
          "next": "c2"
        },
        {
          "label": "The application requires a vendor-supplied kernel, so deploy it as a Cloud Run container",
          "outcome": "The runtime cannot load the required kernel",
          "verdict": "avoid",
          "explain": "Cloud Run runs containers in a managed sandbox. The container does not boot a guest OS image or replace the kernel. Use Compute Engine when the application must boot a vendor-certified VM image."
        }
      ]
    },
    "c2": {
      "prompt": "What best describes the workload shape and operational team?",
      "choices": [
        {
          "label": "Small single-purpose script triggered by storage uploads or Pub/Sub events",
          "outcome": "Cloud Run functions",
          "verdict": "best",
          "explain": "Cloud Run functions can react to Cloud Storage or Pub/Sub events using a managed runtime. Estimate costs from Cloud Run billing and the event delivery services the function uses."
        },
        {
          "label": "Stateless web app, REST API, or spiky microservice packaged as a container",
          "outcome": "Cloud Run",
          "verdict": "best",
          "explain": "Cloud Run manages the container instances. A service can scale down to zero when its minimum instance count is zero."
        },
        {
          "label": "Complex fleet of interdependent services needing Kubernetes portability and fine orchestration",
          "outcome": "GKE (prefer Autopilot first)",
          "verdict": "best",
          "explain": "GKE Autopilot runs full Kubernetes APIs while Google manages node provisioning, patching, and baseline hardening."
        }
      ]
    }
  }
}
```

## Billing patterns, cold starts, and container portability

Matching **traffic pattern to pricing model** produces major savings. Workloads experiencing quiet nights and sudden bursts win on **Cloud Run** (scale-to-zero billing tracks live requests rather than idle VM clocks). Note the trade-off: scaling back up from zero can introduce a brief startup delay ("cold start"), easily eliminated on latency-sensitive endpoints by configuring a small minimum instance count. By contrast, heavy 24x7 steady workloads often run cheapest on **Compute Engine** or **GKE** backed by committed use discounts.

Standard **OCI containers** preserve long-term strategic portability: an image built for **Cloud Run** deploys identically onto **GKE** later with zero code rewrite if teams eventually need advanced service-mesh or multi-cluster orchestration.

## Re-architecting the media publisher for the next election

```text
Workload                 Legacy setup          Target Google Cloud    Primary business win
-----------------------  --------------------  ---------------------  -----------------------------------
Breaking-news website    6 manually scaled VMs Cloud Run              10x burst scaling; scale to zero
Video transcoding farm   4 oversized VMs       GKE Autopilot          Parallel batch containers; auto nodes
Upload thumbnail script  Cron job on a VM      Cloud Run functions    Triggered by Cloud Storage finalize
Vendor-certified ad srv  2 legacy VMs          Compute Engine (MIG)   Retains vendor-certified OS build
```

OS patching drops from a fleet of twelve VMs to just two ad-server instances, breaking-news traffic absorbs tenfold surges automatically, and developers ship container rollbacks in minutes.

## Deeper comparison: operational control, security, and team skills

Selecting compute platforms is equally a **people decision**. Evaluate four practical questions before approving architecture blueprints:

- **Does the app require stateful local disks or exotic OS kernels?** Legacy ERP appliances or Windows kernel drivers stay on **Compute Engine** using persistent disks and automated snapshots inside managed instance groups.
- **How many services share the team's platform?** One to five APIs ship fastest on **Cloud Run** with zero cluster maintenance. Dozens of microservices managed by multiple autonomous squads gain strong isolation, service discovery, and policy governance from **GKE** (preferring **GKE Autopilot** unless custom kernel tweaks mandate **Standard** node pools).
- **How short and event-driven is the execution?** Lightweight tasks triggered by file uploads, Pub/Sub messages, or scheduled cron pings fit **Cloud Run functions** cleanly, billing only for milliseconds of active execution.
- **How are security boundaries enforced?** Across **Compute Engine**, patch guest OS images continuously and avoid public SSH ports (use Identity-Aware Proxy tunneling instead). Across **GKE** and **Cloud Run**, scan container images inside CI/CD pipelines, run non-root containers, enforce minimal base images, and assign each service its own dedicated least-privilege **service account**.

## Avoiding common scaling traps during peak traffic

Even autoscaling services hit hidden ceilings if downstream dependencies cannot keep pace. Scaling a **Cloud Run** web tier from 2 to 200 containers instantaneously during breaking news can overwhelm an undersized relational database connection pool. Pair compute autoscaling with **connection pooling**, **Cloud CDN** caching for read-heavy pages, **Pub/Sub** buffering for asynchronous background jobs, and realistic **load testing** well ahead of predictable events like election nights, product drops, or seasonal sales.

## Matching compute resilience and release velocity to business SLAs

Beyond raw cost, evaluate how each compute tier accelerates safe deployments. **Cloud Run** supports instant **traffic splitting and revision rollbacks**, allowing teams to route 5% of readers onto a new release, verify Golden Signals (`latency`, `errors`), and flip back inside seconds if errors spike. **GKE** brings rolling updates, canary strategies, and declarative Kubernetes manifests managed identically through GitOps pipelines. **Compute Engine** delivers reliable rolling replacements through **managed instance group (MIG) templates**, ensuring VM patching stays automated rather than relying on fragile manual SSH sessions.

Documenting one crisp **compute decision rubric** inside your engineering handbook stops repetitive architectural debates and accelerates every new project kickoff across product, platform, and security teams.

## Reviewing compute posture continuously after launch

Workloads evolve rapidly after initial release. A seasonal campaign API that began as a lightweight **Cloud Run** service may later process sustained global traffic justifying **committed use discounts** or **GKE Autopilot** multi-service orchestration. Conversely, legacy batch scripts running idle on oversized **Compute Engine** VMs often shrink costs immediately once refactored into event-driven **Cloud Run functions**. Scheduling semi-annual compute reviews beside **Cloud Billing reports** keeps architecture right-sized as demand shifts.

Keep every compute tier wired uniformly into **Cloud Logging**, **Cloud Monitoring**, and least-privilege **service accounts** so migrating between platforms never introduces visibility gaps, alerting blind spots, or security regressions during busy production releases. Sharing standardized container templates across squads helps new projects launch cleanly while keeping operational maintenance minimal.

:::predict A two-developer startup builds a single stateless JSON API with sporadic daytime traffic and zero traffic overnight. Should they provision a multi-node GKE Standard cluster?
**No.** Kubernetes node management adds unnecessary operational complexity for one small service. Deploy the container on **Cloud Run** so Google manages scaling (including down to zero overnight), HTTPS termination, and zero-downtime rollbacks.
:::

:::warning Rule of thumb: pick the most managed service that meets the need
Move down toward VMs (**Compute Engine**) only when licensing, custom OS kernels, or specialized hardware demand full low-level control. Default to **Cloud Run**, **Cloud Run functions**, or **GKE Autopilot** first to minimize toil.
:::

:::exam-lens What Cloud Digital Leader tests on cdl-4.2
Match business needs cleanly across **Compute Engine** (full control, legacy VMs, MIG autoscaling), **GKE** (managed Kubernetes, **Autopilot vs. Standard**), **Cloud Run** (serverless containers, scale to zero), and **Cloud Run functions** (event-driven snippets). Understand how **traffic shape** influences serverless vs. VM cost.
:::
