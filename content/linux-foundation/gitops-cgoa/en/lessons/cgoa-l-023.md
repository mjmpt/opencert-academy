---
id: cgoa-l-023
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-patterns-4
lang: en
title: Place the reconciler inside or outside the workload cluster
summary: Compare in-cluster and external reconciler placement by examining access, failure boundaries, and operational
  ownership.
origin: ai-draft
sources:
- url: https://argo-cd.readthedocs.io/en/stable/operator-manual/architecture/
  title: Argo CD Architectural Overview
  checked: '2026-12-13'
  expect:
  - application controller is a Kubernetes controller
  - continuously monitors running applications
- url: https://fluxcd.io/flux/concepts/
  title: Flux Core Concepts
  checked: '2026-12-13'
  expect:
  - ensuring that a given state
  - Sources produce an artifact
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A regional health network operates a production Kubernetes cluster in a restricted data center. Its security team will not permit inbound connections from a central management network, but the platform team still needs Git-managed deployments and drift correction. The team must choose where to run the reconciler and decide how it will reach both the configuration source and the Kubernetes API.
:::

## What you need to know

### The reconciler and its control loop

A reconciler repeatedly observes a system, compares its actual state with a declared target, and takes or recommends action to reduce the difference. A GitOps reconciler obtains a versioned description from a source, renders or interprets it, reads live resources, and reports whether the system matches. Some controllers apply corrections automatically. Others can report drift and wait for an operator or policy decision.

The controller's location is an architecture choice. An in-cluster reconciler runs as workloads in the cluster it manages. It can use Kubernetes service accounts and network routes available from inside that cluster. An external reconciler runs on a separate management cluster, host, or service. It connects over the network to the target cluster's API and needs credentials accepted by that API. External does not mean that GitOps is absent. It describes the placement of the controller relative to the workload cluster.

### In-cluster placement

An in-cluster design places the control loop near the objects it watches. Flux is built from Kubernetes controllers, and Argo CD's application controller is a Kubernetes controller that watches applications and compares live state with repository state. This placement can work well when clusters have outbound access to Git or artifact registries but accept no inbound management connection. The controller initiates source and API traffic from its local environment.

Local placement also gives the control loop a dependency on the cluster. If the cluster's API, worker nodes, or controller namespace is unhealthy, the reconciler may be unable to repair workloads. This is a recovery boundary. The platform team needs a documented bootstrap process to restore the controller and its configuration after a severe cluster loss. If the controller's own manifests are stored in the same Git-managed system, bootstrap must begin through an independent installation step or recovery mechanism.

### External placement

An external reconciler keeps its control plane outside the workload cluster. This can simplify central administration across multiple clusters and allow reconciliation to continue when a target cluster's workloads are unavailable. However, the external controller must reach each target API, resolve its endpoint, validate its TLS identity, and use credentials scoped for the intended actions. Network rules and credential rotation become central operational concerns.

The design also creates a stronger dependency on connectivity between management and workload environments. A network partition can stop observation and correction even when the target cluster itself is healthy. Operators should distinguish a controller outage from a workload outage. A stale status report does not prove that the application is unhealthy, and an unreachable API does not prove that desired manifests are invalid.

### Placement is not the same as source ownership

Both placements can read Git or an artifact source. A source controller may retrieve a repository and produce an artifact for other controllers to consume. A deployment reconciler then compares the declared resources with the cluster. These functions can be separate components even when both run inside one cluster. Do not equate an external source repository with an external reconciler, or assume that a controller running in-cluster stores all configuration only in the cluster.

Access design follows placement. In-cluster controllers need read access to the source and appropriate permissions in their own cluster. External controllers need source access plus target-cluster API credentials and network reachability. In both cases, use the narrowest permissions that support the declared reconciliation scope. Separate controller identities by environment when a shared identity would give one failure or compromise a broad blast radius.

## How it works in practice

The health network chooses in-cluster Flux controllers because the production API is not reachable from the central management network. The cluster permits outbound HTTPS to the internal Git service. The platform team separates bootstrapping from ordinary application reconciliation and records the recovery path.

A simplified Flux source declaration can identify the configuration repository and a specific branch. A Kustomization can then consume a path from that source. This example is illustrative; the source URL and namespace must match the organization's configuration.

```yaml
apiVersion: source.toolkit.fluxcd.io/v1
kind: GitRepository
metadata:
  name: platform-config
  namespace: flux-system
spec:
  interval: 5m
  url: ssh://git@git.example.net/platform/cluster-config
  ref:
    branch: main
  secretRef:
    name: platform-deploy-key
---
apiVersion: kustomize.toolkit.fluxcd.io/v1
kind: Kustomization
metadata:
  name: health-apps
  namespace: flux-system
spec:
  interval: 10m
  path: ./clusters/health-prod/apps
  prune: false
  sourceRef:
    kind: GitRepository
    name: platform-config
```

The team validates that the source can be fetched, that the selected path exists, and that the controllers have only the permissions needed for their managed resources. It tests a harmless change in a nonproduction namespace, then inspects reconciliation status and events. It also tests the recovery procedure on a disposable cluster. A production rollout is approved only after the control loop's bootstrap and access boundaries are understood.

For an external placement, the same source can be consumed by a management controller, but each target cluster must be registered with a suitable endpoint and identity. The team would monitor the controller's connectivity separately from application health and confirm that API credentials expire and rotate as intended. It should not expose a production API broadly just to simplify controller reachability. A private route, proxy, or other controlled network path should match the security model.

Before selecting either design, draw the data and control paths: controller to source, controller to API, and operator to status interface. Mark which network initiates each connection, which identity authenticates it, and which component remains available during a target outage. This diagram makes hidden assumptions visible during design review.

## Comparison

| Decision area | In-cluster reconciler | External reconciler |
| --- | --- | --- |
| API connectivity | Uses local cluster access to its own API | Requires a route and credentials to each target API |
| Network direction | Often fits outbound-only cluster access to sources | Often requires management-to-target reachability |
| Failure boundary | Target cluster failure can also impair its controller | Controller may stay available during target workload failure |
| Multi-cluster operations | Repeated installation and policy per cluster may be needed | Central control can simplify shared operations |
| Credential scope | Local service account permissions require careful limits | Remote credentials and storage require careful protection |
| Recovery | Bootstrap must restore the reconciler with the cluster | Controller can support recovery, subject to API reachability |

No row decides every deployment. A regulated site may prefer local control because the target API is not exposed to management networks. A platform team managing many clusters may accept the external connectivity and credential work to centralize operations. Both designs still need source availability, trustworthy identity, observability, and a tested recovery process.

:::predict A restricted cluster has no inbound route from the management network. Its controller reports `Ready` for the source, but the target API endpoint times out from the controller pod. A central host can reach the API only through a temporary firewall exception. Which placement evidence should guide the incident response?
The source condition and target API path are separate dependencies. The controller has obtained its configuration, but it cannot reach the managed API from its current network location. First confirm the target endpoint, DNS resolution, route, and approved egress policy from the controller's actual network context. Do not infer that the source is corrupt or move the controller solely because the central host has a route. The placement decision should account for the restricted cluster's inbound boundary, the controller's outbound paths, and recovery ownership. If the in-cluster design cannot reach its API through the supported local path, document the network or placement change and validate its credential scope before production use.
:::

:::warning Common pitfalls
- **Treating a running controller as proof of healthy reconciliation.** Check source readiness, API access, controller events, and observed resource status separately.
- **Assuming external placement automatically improves availability.** A disconnected target API still prevents the controller from observing or applying changes.
- **Giving a central controller broad cluster-admin access by default.** Map each managed namespace and resource type, then scope access to that boundary where the platform supports it.
- **Forgetting how an in-cluster controller is restored.** Keep an independent bootstrap procedure and validate it after cluster loss scenarios.
- **Confusing source location with controller location.** A repository can be remote while its reconciler runs inside the managed cluster.
- **Opening inbound API access without a threat review.** Prefer a deliberate network design with authenticated and encrypted API access.
:::

:::exam-lens Exam focus
- Identify the reconciler by its observe, compare, and act responsibilities.
- Distinguish controller placement from the location or format of its desired-state source.
- Compare in-cluster access to local APIs with external access to remote APIs.
- Trace failure domains, credential boundaries, and network direction before choosing a placement.
- Include bootstrap and recovery requirements when the reconciler depends on the system it manages.
:::

## Summary

- An in-cluster reconciler runs in the environment it manages and uses local API access.
- An external reconciler needs a controlled route and credentials to each managed cluster.
- Placement changes connectivity, failure boundaries, identity management, and recovery work.
- A repository may be remote even when the reconciler is local.
- Test both ordinary reconciliation and restoration of the control loop.
