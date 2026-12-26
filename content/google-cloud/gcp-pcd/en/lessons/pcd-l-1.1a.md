---
id: pcd-l-1.1a
exam: gcp-pcd
exam_version: "English exam guide PDF, no version number or date printed"
objective_ids: [gcp-pcd-1.1]
lang: en
title: "Choose a compute platform for the application"
summary: "Compare Cloud Run, GKE, and Compute Engine against application control, operations, scaling, and runtime needs."
origin: ai-draft
sources:
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "What is Cloud Run (Google Cloud)"
    checked: 2026-12-19
    expect: ["fully managed application platform", "You don't have to create a cluster"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview
    title: "GKE overview (Google Cloud)"
    checked: 2026-12-19
    expect: ["GKE overview", "containerized applications at scale"]
  - url: https://cloud.google.com/compute/docs/instances
    title: "Compute Engine instances (Google Cloud)"
    checked: 2026-12-19
    expect: ["virtual machine (VM) or bare metal instance", "Google Cloud CLI"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional insurance company is replacing a policy-quote application before its renewal season. The existing team owns a Java service, a scheduled reconciliation process, and a legacy reporting component that requires a licensed operating system. The service has sharp daytime peaks, while the reconciliation task runs overnight. The platform team needs a design that keeps each workload supportable without forcing all three into the same runtime.
:::

## What you need to know

### Start with the operating contract

The compute choice follows the application's contract. Ask whether it receives requests, runs to completion, consumes a continuous queue, or needs a long-lived machine. Then identify the runtime constraints, scaling pattern, networking needs, and how much of the platform the team is prepared to operate.

Cloud Run is a fully managed application platform for code, functions, or containers. A service responds to HTTP requests at a stable endpoint and can also respond to events. Cloud Run can build a supported language from source, so a prebuilt container is not always required. A Cloud Run job runs a task to completion, manually or on a schedule. Worker pools suit always-on background workloads. These resource types have different contracts, so a web request handler and a continuous queue consumer should not be modeled as interchangeable services.

Google Kubernetes Engine (GKE) is a managed implementation of Kubernetes. It fits teams that need Kubernetes APIs and workload primitives, such as Deployments, Services, probes, and controllers. GKE can run varied container workloads and gives teams more control over cluster and workload configuration. That control comes with decisions about cluster mode, node pools, upgrades, capacity, and Kubernetes resource settings. A managed control plane does not remove the need to operate the application and its Kubernetes configuration.

Compute Engine provides virtual machine or bare metal instances. Choose it when the workload depends on machine-level behavior, a supported operating system, a specialized agent, or software that cannot be adapted to a container platform. A managed instance group can maintain a group of similar instances, but the team still owns operating system configuration, patching, service supervision, and more of the scaling design.

### Match the scaling model to demand

Request-driven stateless web services often fit Cloud Run because the service scales with incoming requests and can remove idle containers when demand falls. Set resource and instance limits from load tests and downstream capacity. Autoscaling does not make an application stateless by itself. A process that stores a shopping cart only in local memory can lose that state when a request reaches another instance. Persist shared state in a suitable data service or cache.

GKE is useful when multiple services need coordinated rollout, service discovery, custom scheduling, sidecars, or Kubernetes operators. Horizontal Pod Autoscaler (HPA) changes replica counts using configured metrics. It does not create unlimited capacity: node capacity and pod resource requests affect whether scheduled replicas can run. For small teams with a single HTTP service, this wider control surface can cost more engineering time than it saves.

Compute Engine instances can scale through managed instance groups, including autoscaling policies. They are often appropriate for a legacy service with a fixed operating environment or software that needs direct host access. For a bursty workload, compare baseline and peak capacity, startup time, and the cost of unused instances. A VM can offer precise control while requiring more routine administration.

### Distinguish application platform from traffic entry point

A compute platform runs the workload. A load balancer distributes requests and can provide a common entry point across backends. Cloud Load Balancing supports external and internal access, and its products differ by protocol, scope, and proxy behavior. A global external application load balancer can route HTTP(S) traffic across regions. An internal load balancer serves clients within Google Cloud's network context. Do not select one solely because a service is deployed on a particular compute platform.

Geography also affects design. A region contains zones, and zonal resources have a narrower failure domain than regional resources. A multi-region application can reduce user latency and keep service available through some regional failures, but only if data replication, health checks, and failover behavior support the same objective. A second application deployment with a single-region database may not meet a regional recovery requirement.

| Workload need | Candidate platform | Main trade-off |
|---|---|---|
| Stateless HTTP or event handler, low infrastructure overhead | Cloud Run service | Less host control; application must tolerate instance replacement and distributed state |
| Scheduled task that exits when finished | Cloud Run job | Task must fit the job execution model and completion semantics |
| Kubernetes APIs, custom scheduling, or cluster ecosystem | GKE | More control and more Kubernetes capacity and lifecycle work |
| Host-level dependency, legacy OS, or specialized machine configuration | Compute Engine | Team owns more operating system and instance operations |

## How it works in practice

For the quote API, first containerize the stateless request handler and deploy it to Cloud Run. Keep policy data in a database, not in the container filesystem. Configure a maximum instance count after measuring the database connection budget. Deploy the reconciliation work as a Cloud Run job because it has a defined start, processes a bounded batch, and exits. Put the reporting component on Compute Engine temporarily if its licensed operating system cannot run in the chosen container environment.

The team can use a small decision record before deployment:

```text
quote-api: Cloud Run service
  contract: HTTPS request and response
  state: external database
  scaling limit: set from database connection capacity

reconciliation: Cloud Run job
  contract: scheduled batch, run to completion
  retry: safe only after making writes idempotent

legacy-report: Compute Engine VM
  contract: licensed OS dependency
  exit plan: reassess after vendor supports a container runtime
```

If the quote API later needs coordinated deployments for many services, Kubernetes-native policy, or custom scheduling, evaluate GKE with a representative workload. A rewrite to GKE should solve a specific operational or technical need. Moving because the term “container” appears in both platforms does not demonstrate a benefit.

:::warning Common pitfalls
- Choosing GKE for every container. A single stateless HTTP service may need less platform work on Cloud Run.
- Assuming Cloud Run only accepts source code or only accepts images. It supports source-based deployments for supported environments and container images.
- Treating a Cloud Run job as a continuously running queue consumer. Select the resource type that matches whether work completes or stays active.
- Assuming a managed Kubernetes control plane manages application replicas, resource requests, and cluster capacity decisions for you.
- Moving a legacy VM workload to a container without checking operating system, licensing, filesystem, and startup assumptions.
- Calling a service highly available because it auto-scales. Availability depends on failure domains, data design, health, and tested recovery behavior.
:::

:::exam-lens Exam focus
- Infer the platform from workload contract and required control, not from a generic preference for containers.
- Separate Cloud Run services, jobs, and worker pools by how work starts and ends.
- Recognize the additional workload and capacity decisions that accompany GKE.
- Select Compute Engine when the requirement is tied to machine or operating system behavior.
- Evaluate regional availability across both compute and data dependencies.
:::

:::predict The incident ticket reports: A checkout service has steady weekday traffic, a sharp lunchtime burst, and a nightly export. The ticket also reports that a recent release changed response time, but the platform team has not yet separated deployment behavior from capacity behavior. Which evidence-led interpretation and next administrative action best separates the competing causes while limiting operational risk?
The evidence does not yet justify a fixed larger fleet: compare concurrency, cold starts, dependency latency, and scaling around the lunchtime burst, and test one capacity change on a nonproduction revision. Keep the export on a separate finite job path, then shift traffic only against recorded latency, error, and rollback thresholds.
:::

## Case evidence and resolution

The request trace shows stateless HTTP requests, while the export runs for several minutes and must finish even when no customer request is active. The team compares Cloud Run service, GKE, and Compute Engine. GKE would be reasonable if the application needs Kubernetes APIs, custom scheduling, or coordinated containers. None appears in the deployment manifest. A VM could host the service, but would leave patching and instance lifecycle with this small team. The evidence favors a managed request platform for the front end and a finite job mechanism for the export.

A common competing explanation is that the lunchtime delay proves the service needs a larger fixed fleet. That claim is premature. Compare request concurrency, cold starts, dependency latency, and instance scaling around the actual interval. A database connection pool limit can look like compute saturation. The team changes one variable in a nonproduction revision, watches latency and error rate, then uses a controlled traffic shift. It records the baseline and rollback threshold before raising capacity. The result is a service choice grounded in workload shape, with the export treated as a separate execution pattern.

## Summary

- Cloud Run reduces infrastructure work for request-driven and completion-based container workloads.
- GKE serves workloads that benefit from Kubernetes control and ecosystem features.
- Compute Engine preserves host-level and operating system control.
- Platform, traffic routing, and regional availability are related but separate design choices.
- Capacity limits should reflect measured demand and the ability of downstream services to handle load.
