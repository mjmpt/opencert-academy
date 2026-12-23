---
id: pca-l-1.3c
exam: gcp-pca
exam_version: "standard exam guide current on 2026-11-24 (case studies: Altostrat Media, Cymbal Retail, EHR Healthcare, KnightMotives Automotive)"
objective_ids: [pca-1.3]
lang: en
title: "Choosing compute: Compute Engine, GKE, Cloud Run and specialized machines"
summary: "How to map workloads to Compute Engine (machine families, custom and Spot VMs), GKE Standard and Autopilot, Cloud Run services, jobs and functions, and Google Cloud VMware Engine."
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/machine-resource
    title: "Machine families resource and comparison guide"
    checked: 2026-11-24
    expect: ["machine"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Google Cloud)"
    checked: 2026-11-24
    expect: ["spot vm"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/autopilot-overview
    title: "GKE Autopilot overview"
    checked: 2026-11-24
    expect: ["autopilot"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "What is Cloud Run"
    checked: 2026-11-24
    expect: ["cloud run"]
  - url: https://cloud.google.com/vmware-engine/docs/overview
    title: "Google Cloud VMware Engine overview"
    checked: 2026-11-24
    expect: ["vmware engine"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Platform team compares Cloud Run, GKE Autopilot, and Compute Engine
An e-commerce group is consolidating platforms after an acquisition. It has a Java monolith on VMware, 25 microservices in containers, nightly batch jobs that score customers, a legacy Windows application tied to a vendor license, and a new image-recognition feature that needs GPUs. Leadership wants the lowest operations effort that still meets each workload's needs. The architect must map each workload to a Google Cloud compute option and explain the choice.
:::

## Choose serverless, container orchestration, VM, and GPU compute

### Compute Engine

Virtual machines with full control of the OS:

- **Machine families**: general-purpose (E2 for cost-efficient workloads, N2, N4, C3 and others for balanced performance), compute-optimized (C2, H series), memory-optimized (M series for large databases such as SAP HANA), accelerator-optimized (A and G series with GPUs) and storage-optimized options.
- **Custom machine types** let you choose vCPUs and memory to avoid paying for unused capacity.
- **Spot VMs** use spare capacity at a large discount but can be stopped by Google at any time; they suit fault-tolerant batch, rendering and CI workloads.
- **Managed instance groups** give autoscaling, autohealing and rolling updates.
- **Sole-tenant nodes** isolate VMs on dedicated hosts for licensing or compliance.
- **Committed use discounts** lower cost for steady usage.

### Google Kubernetes Engine

Managed Kubernetes:

- **Autopilot** mode: Google manages nodes, scaling and security settings; you pay for pod resources. Recommended for most new clusters when you do not need node-level customization.
- **Standard** mode: you manage node pools (machine types, GPUs, Spot nodes, OS settings).
- Features: regional clusters across zones, Workload Identity Federation for GKE to access Google APIs without keys, node auto-provisioning, GPUs and TPUs, and fleet management for many clusters.

### Cloud Run

Serverless containers:

- **Services** handle requests (HTTP, gRPC, events), scale with traffic including to zero, support minimum instances, concurrency settings and traffic splitting between revisions.
- **Jobs** run containers to completion, with tasks in parallel, for batch work.
- **Cloud Run functions** (formerly Cloud Functions) deploy code from source as functions with event triggers.
- Cloud Run also supports GPUs for some inference workloads.

### Google Cloud VMware Engine

A fully managed VMware environment on Google Cloud bare metal. It lets you move VMware workloads without converting VMs, using the same vSphere tools, and is a fast path for data center exits when refactoring is not possible yet.

### Mapping workloads

| Requirement | Good fit |
|---|---|
| Stateless HTTP container, variable traffic, minimal operations | Cloud Run service |
| Event-driven function from source | Cloud Run functions |
| Batch container that runs to completion | Cloud Run jobs, or Batch on Compute Engine for large HPC-style jobs |
| Many microservices needing Kubernetes features | GKE Autopilot (Standard if node control is needed) |
| OS-level control, licensed software, special drivers | Compute Engine (sole-tenant if licensing requires) |
| VMware estate to move quickly | Google Cloud VMware Engine |
| Fault-tolerant, interruptible work | Spot VMs or Spot nodes in GKE |
| GPU or TPU training and serving | Accelerator-optimized VMs, GKE with accelerators, or managed ML platforms |

### Questions that decide the compute platform

A short list of questions settles most compute choices:

- **Does the workload need OS access, kernel settings, agents or special drivers?** Compute Engine.
- **Is it packaged as a container and stateless?** Cloud Run first; GKE if it needs Kubernetes features such as custom controllers, sidecars across many services or node-level settings.
- **Does it run to completion?** Cloud Run jobs or Batch.
- **Is it triggered by events and short?** Cloud Run functions.
- **Must it move from VMware without changes?** Google Cloud VMware Engine.
- **Can it tolerate interruption?** Then Spot capacity can cut cost sharply.
- **What does the team know how to operate?** A platform the team cannot run well is a reliability risk.

Answer these in the design document. They are also the questions exam scenarios hide in phrases such as "the team has no Kubernetes experience" or "the application requires a specific Linux kernel module".

```oca-lab
{
  "id": "pca-l-1-3c-compute-choice",
  "type": "branch",
  "title": "Choose the right Google Cloud compute runtime",
  "prompt": "Pick the managed runtime offering the best balance of control and operational effort.",
  "trademark": "Simulated browser lab aligned to the Google Cloud Professional Cloud Architect exam guide. Google Cloud and gcloud are trademarks of Google LLC. OpenCert Academy is not affiliated with Google LLC.",
  "start": "stateless",
  "nodes": {
    "stateless": {
      "prompt": "A team ships stateless containerized APIs with unpredictable bursts and wants zero node management.",
      "choices": [
        {
          "label": "Cloud Run",
          "next": "custom",
          "verdict": "best",
          "outcome": "Containers scale automatically including to zero with minimal toil",
          "explain": "Cloud Run abstracts cluster nodes completely for stateless HTTP/event services."
        },
        {
          "label": "GKE Standard with manual node upgrades",
          "verdict": "avoid",
          "outcome": "Adds unnecessary cluster ops overhead for a simple API",
          "explain": "Reserve GKE Standard for custom node, kernel, or DaemonSet needs."
        }
      ]
    },
    "custom": {
      "prompt": "A second workload requires specialized GPU drivers and custom kernel tuning on long-running VMs.",
      "choices": [
        {
          "label": "Compute Engine with GPU accelerators",
          "verdict": "best",
          "outcome": "Full OS, driver, and hardware control for specialized workloads",
          "explain": "Compute Engine gives complete VM-level control when managed layers cannot fit."
        },
        {
          "label": "Cloud Run functions",
          "verdict": "avoid",
          "outcome": "Cannot customize host kernel modules or attach bare OS drivers",
          "explain": "Serverless functions abstract the host OS completely."
        }
      ]
    }
  }
}
```

## Right-size runtime flexibility against operational overhead

The architect's mapping:

1. **Java monolith on VMware**: move to **Google Cloud VMware Engine** first to meet the data center exit date, then refactor parts into services later.
2. **25 microservices**: **GKE Autopilot** regional cluster, because the services use Kubernetes features (custom resources, service mesh) the team already depends on.
3. **Nightly scoring**: **Cloud Run jobs** with 50 parallel tasks reading from BigQuery and writing results back; no cluster or VM to maintain.
4. **Windows app with vendor license**: Compute Engine VMs on **sole-tenant nodes**, because the license is bound to physical cores.
5. **Image recognition**: a GKE node pool with GPUs for model serving, and **Spot** GPU VMs for nightly retraining, with checkpoints so interruptions only lose minutes.

Deploying the scoring job:

```bash
gcloud run jobs create score-customers \
  --image=europe-docker.pkg.dev/acme/batch/scorer:2.4.0 \
  --region=europe-west1 --tasks=50 --parallelism=50 \
  --max-retries=2 --task-timeout=3600s \
  --service-account=scorer@acme-batch.iam.gserviceaccount.com
gcloud run jobs execute score-customers --region=europe-west1
```

The operations team now manages one VMware Engine private cloud, one Autopilot cluster and a few VMs, instead of 140 VMs.

Document escape hatches alongside managed choices: Cloud Run, GKE, and Compute Engine all run OCI containers, letting teams migrate upward only when custom kernels, GPUs, or DaemonSets require it.

:::predict When should an architect choose Cloud Run over GKE Standard for a stateless HTTP API?
Cloud Run excels for stateless containerized APIs that scale to zero and need minimal cluster management overhead.
:::

:::warning Avoid deploying full GKE clusters solely to run one stateless webhook
- **GKE Standard when Autopilot would do.** Standard adds node management. Use Autopilot unless you need node control.
- **Compute Engine for stateless web apps.** Cloud Run removes patching and scaling work.
- **Spot VMs for workloads that cannot be interrupted.** Use them only with checkpoints or retries.
- **Refactoring everything before the data center exit.** VMware Engine or rehosting meets the deadline; modernize afterward.
- **Ignoring licensing.** Some licenses require sole-tenant nodes or bring-your-own-license rules.
- **Default machine types everywhere.** Right-size with custom types and recommendations.

- **Forgetting startup time.** Cold starts on Cloud Run and VM boot times affect latency-sensitive services. Use minimum instances for Cloud Run, preinstalled images for VMs and readiness probes for GKE so new capacity serves traffic only when it is ready.
- **No plan for state.** Local disks on VMs and containers disappear when instances are replaced. Keep state in managed databases, Cloud Storage or Filestore.
:::

:::exam-lens Balance portability, control, and ops toil across compute options
- Map workloads to Compute Engine, GKE (Autopilot or Standard), Cloud Run services, jobs and functions, or VMware Engine.
- Choose machine families, custom machine types, Spot VMs, sole-tenant nodes and committed use discounts.
- Prefer managed and serverless options when requirements allow.
- Recognize when GPUs, TPUs or specialized machines are needed.

Key takeaways:

- Compute Engine gives full control; choose machine families, custom types and Spot where they fit.
- GKE Autopilot runs Kubernetes with Google managing nodes; Standard gives node control.
- Cloud Run runs containers and functions serverlessly, including batch jobs.
- VMware Engine moves VMware estates without conversion.
- Choose the most managed option that meets the workload's needs.
:::
