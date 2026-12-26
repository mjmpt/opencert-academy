---
id: kcn-l-deliv-1b
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-deliv-1
lang: en
title: Choosing and controlling Kubernetes release strategies
summary: Compare rolling updates, Recreate, canary, and blue-green releases, then
  plan promotion and rollback.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
  title: Deployments
  expect:
  - RollingUpdate
  - maxSurge
  - maxUnavailable
  - rollout undo
  checked: '2026-12-12'
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Managing Kubernetes Objects
  expect:
  - declarative management
  - kubectl apply
  - configuration file
  checked: '2026-12-12'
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
A media company is releasing a new version of its caption service before a live event. The previous release handled normal traffic, but the new build changes a dependency and the team wants to limit the impact of a defect. The release manager needs to choose a rollout approach, define what evidence will stop promotion, and preserve a quick path back to a known version.
:::

## What you need to know

### A rollout changes a workload over time

A Kubernetes Deployment manages ReplicaSets and uses a rollout to move from one Pod template to another. A template change, such as a new image reference, creates a new revision. The Deployment controller reconciles the desired replica count and the updated template. This is a controlled replacement process, but it does not by itself decide whether the application is safe for users.

The standard Deployment strategy is `RollingUpdate`. Kubernetes gradually scales up the new ReplicaSet and scales down the old one. `maxSurge` limits how many extra Pods may exist above the desired replica count during an update. `maxUnavailable` limits how many replicas can be unavailable during the update. These settings trade temporary capacity against rollout speed and availability. A workload with strict capacity constraints may need a lower surge. A service that must preserve serving replicas needs an appropriate availability budget and readiness checks.

A Deployment can also use the `Recreate` strategy. With that strategy, existing Pods are terminated before new Pods are created. It can suit workloads that cannot run two versions simultaneously, but it introduces downtime during the transition. It should not be selected simply because a rolling update has a problem. First determine whether concurrent versions are incompatible and whether an outage is acceptable.

A successful rollout means the Deployment controller observed the update as complete according to its rollout conditions. It does not prove that user requests are correct, latency is acceptable, or a downstream system remains healthy. Readiness probes influence whether Pods are considered available during rollout, but a readiness endpoint must represent the service's actual ability to handle traffic. Post-deployment checks should include application signals suited to the risk.

### Rollback restores a workload revision, not the whole system

Deployment revisions preserve prior Pod templates while they remain available. `kubectl rollout history` can show revisions, and `kubectl rollout undo` can restore a prior Deployment template. This is useful when the current template introduces a problem and the previous template remains a valid choice. Rollback does not revert database changes, external configuration, messages already processed, or changes made by another controller. Those require their own recovery plan.

A rollback also does not guarantee that the old artifact is still available in the registry. Retention and access rules must preserve the image needed for recovery. Recording image digests and configuration revisions reduces ambiguity. Before reverting, identify the affected workload and revision, understand what changed, and check whether reverting is compatible with current data and dependencies.

Avoid using `kubectl rollout undo` as a substitute for release records. The command changes desired state in the cluster, but a GitOps controller may reconcile the cluster back to the version declared in its source repository. In a GitOps workflow, rollback generally means updating the declared version through the same review path or using a documented controller workflow. The process should leave the source of truth and cluster state aligned.

### Canary and blue-green releases need traffic control

A canary release exposes a new version to a limited portion of traffic or a limited set of users before wider promotion. The purpose is to learn from production-like behavior while containing impact. A Kubernetes Deployment alone does not provide a complete traffic percentage control. Teams can run separate stable and candidate workloads and use a gateway, service mesh, ingress controller, or application routing layer to direct a measured share of requests. The routing mechanism must actually support the desired policy.

A blue-green release runs a stable environment and a candidate environment in parallel. Traffic is switched from the stable version to the candidate after validation. The switch can be fast, but both environments may need capacity during the transition. Reversal can be quick if the old environment remains healthy and data changes are compatible. Running two copies can increase resource use, and switching traffic does not reverse irreversible side effects.

Both techniques depend on meaningful success criteria. A canary that receives little representative traffic may miss defects. A health endpoint that only checks that a process is running may not catch increased errors. Define thresholds before the release, such as error rate, latency, saturation, or a business outcome. The exact thresholds depend on the service and its baseline. If the threshold is breached, pause or reverse promotion and retain the evidence.

### Separate deployment health from release confidence

Readiness and availability conditions help Kubernetes decide whether a Pod can serve. Application metrics and logs help the team understand behavior. Synthetic requests test a known user path. These signals answer different questions and should not be collapsed into a single green indicator. For a stateful or dependency-heavy service, include the risks introduced by its data path and integrations.

A rollout can stall because new Pods fail to become Ready, cannot pull their image, or fail scheduling. Those conditions point to different remedies. Inspect Deployment conditions, ReplicaSets, Pods, and events. Do not repeatedly restart Pods without understanding why they remain unavailable. If the new version is unhealthy, stop further promotion while deciding whether to fix forward or restore the previous revision.

Promotion should be explicit. A multi-environment pipeline can deploy to a test environment, run checks, request approval, then update production. A GitOps controller can continuously reconcile a declared environment configuration. Either model needs clear ownership of approvals, configuration, and emergency actions. Manual edits outside the declared process can create drift and make the next rollout harder to predict.

### Compare rollout choices

| Strategy | Transition behavior | Useful condition | Main risk to plan for |
|---|---|---|---|
| RollingUpdate | Replaces Pods gradually within one Deployment | Versions can overlap and gradual replacement is acceptable | Mixed versions run concurrently; surge and availability settings matter |
| Recreate | Removes old Pods before creating new Pods | Two versions cannot safely run at once | Service interruption during replacement |
| Canary | Routes a limited share or cohort to a candidate | Representative observation can reduce release risk | Routing and promotion criteria require supporting controls |
| Blue-green | Keeps stable and candidate environments, then switches traffic | Fast traffic reversal is valuable and extra capacity is available | Data compatibility and duplicate capacity need planning |

These names describe release patterns, not guarantees built into every Kubernetes object. A team may implement canary or blue-green with additional traffic management tools. The exam expects recognition of the behavior and trade-offs, not an assumption that every cluster has a particular controller installed.

## How it works in practice

The caption service has four replicas. The team has verified that versions can overlap, so it uses a rolling Deployment update. Two unavailable replicas would exceed the service's tolerance during an event. The manifest limits unavailable replicas and permits one temporary extra Pod. Readiness checks should be configured in the actual workload to reflect the service's ability to accept requests.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: caption-api
  namespace: media
spec:
  replicas: 4
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 1
      maxSurge: 1
  selector:
    matchLabels:
      app: caption-api
  template:
    metadata:
      labels:
        app: caption-api
    spec:
      containers:
      - name: api
        image: registry.example.net/media/caption@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
        ports:
        - name: http
          containerPort: 8080
```

The pipeline applies the reviewed manifest and watches controller progress. An operator can inspect revisions and the current rollout without changing the workload:

```sh
kubectl rollout status deployment/caption-api -n media
kubectl rollout history deployment/caption-api -n media
kubectl get replicasets -n media -l app=caption-api
kubectl get pods -n media -l app=caption-api -o wide
```

After the rollout completes, the release checklist checks request errors and latency against the team's predeclared baseline. If the new revision causes a sustained error increase, the release owner pauses promotion. In a direct Deployment workflow, a reviewed rollback can restore the prior template:

```sh
kubectl rollout undo deployment/caption-api -n media
kubectl rollout status deployment/caption-api -n media
```

In a GitOps-managed environment, the operator instead updates the declared image revision through the repository's recovery process. Otherwise, the controller may reapply the candidate version. The team verifies that the old image remains available and that any schema or external changes are compatible before rollback.

For a higher-risk future change, the company could run a separate candidate Deployment and route a small representative cohort to it. The team would compare candidate and stable service metrics, then increase traffic in planned stages. If the ingress or mesh cannot route by percentage, the team must use a supported alternative rather than describing two Deployments as a canary by themselves.

:::warning Common pitfalls
- Assuming a rolling update evaluates business correctness. It checks controller progress; verify user-facing signals separately.
- Setting `maxUnavailable` without considering the number of replicas and the service's capacity. Calculate the tolerated reduction before rollout.
- Choosing `Recreate` to avoid mixed versions without accounting for downtime. Confirm whether version overlap is unsafe and plan a service interruption.
- Calling two Deployments a canary without traffic splitting. Configure a routing mechanism and define a representative cohort.
- Rolling back a Deployment while ignoring data changes or a GitOps source of truth. Check compatibility and restore the declared configuration too.
- Deleting the prior image or revision too early. Keep the artifacts and configuration needed for recovery according to retention policy.
:::

:::predict The event caption service has two replicas on version 2.4. One reports an increased error rate only under live traffic, while the other remains healthy. The deployment history shows a recent rolling update and the Service still selects both Pods. What evidence should stop promotion, and which rollback target should the team verify before acting?
Pause promotion and compare the affected Pod, rollout history, and application error evidence against the previous stable revision. The Service selecting both replicas means a routing selector mismatch is not supported by the current evidence. Because one replica is healthy and one is not, first establish whether the new build or its traffic interaction explains the difference. Confirm the prior revision and its configuration before using a rollback. A rollout strategy limits exposure only when the team defines observable stop conditions and keeps a known-good revision available.
:::


:::exam-lens Exam focus
- Compare `RollingUpdate` and `Recreate` based on availability and version compatibility.
- Explain what `maxSurge` and `maxUnavailable` control during a Deployment update.
- Distinguish workload rollout completion from application-level success.
- Identify the extra traffic management needed for canary and blue-green patterns.
- Select a rollback method that matches imperative deployment or GitOps reconciliation.
:::

## Summary

- Kubernetes Deployments replace Pods according to a declared strategy and availability settings.
- Rolling updates allow old and new Pods to overlap; Recreate creates an interruption between versions.
- Canary and blue-green patterns require traffic and capacity decisions beyond the Deployment object alone.
- Rollback restores a workload template, but does not reverse data or external side effects.
- GitOps recovery must update the declared source so reconciliation does not undo the rollback.
- Use controller status together with application metrics and checks to decide whether to promote or reverse a release.
