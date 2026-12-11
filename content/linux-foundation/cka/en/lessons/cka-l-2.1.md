---
id: cka-l-2.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-2.1]
lang: en
title: "Deployments and rolling updates"
summary: "Create Deployments, understand ReplicaSet management, and perform rolling updates with controlled availability."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2026-12-11
    expect: ["Create a Deployment to rollout a ReplicaSet"]
  - url: https://kubernetes.io/docs/tasks/debug/debug-cluster/
    title: "Debugging Clusters (Kubernetes)"
    checked: 2026-12-11
    expect: ["Debugging"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A release pipeline updates the API image and takes the service down for four minutes because pods restart faster than they can become ready. The administrator converts the workload to a Deployment with rolling update strategy: new ReplicaSet creates pods gradually while old pods drain after replacements prove ready. Deployments are the default workload controller and rolling updates are core CKA task vocabulary.

## What you need to know

### Deployments own ReplicaSets toward desired state

A Deployment declares replicas, a pod template, and a selector. The Deployment controller creates a ReplicaSet managing pods matching the template, and replaces failing pods automatically. ReplicaSets in turn ensure the exact pod count. Status tracks updated replicas, available replicas, and progress conditions. Editing the Deployment template triggers a rollout: a new ReplicaSet appears with the new template while the old one scales down. History records each rollout revision. This controller stacking is why Deployment operations feel declarative: change the template, controllers converge reality.

Deployment to ReplicaSet to pods. Change templates, controllers converge.

### Rolling update strategy balances availability and speed

The rolling update strategy scales the new ReplicaSet up and old ReplicaSet down respecting maxSurge and maxUnavailable, which can be percentages or absolute numbers. Default maxSurge is 25 percent and maxUnavailable is 25 percent, rounded in defined directions. Setting maxUnavailable to zero guarantees availability during rollout at slower speed. Recreate strategy kills all old pods first, suiting workloads that cannot run old and new together. The scenario sets maxUnavailable 0 with maxSurge 1 for the API because every rollout during business hours must skip downtime entirely.

Percentages round asymmetrically. Know surge and unavailable defaults cold.

### Readiness gates promotion of new pods

New pods count toward availability only after readiness probes pass and endpoints update. The rollout proceeds ReplicaSet by ReplicaSet scale adjustments as new pods ready. kubectl rollout status watches progress and times out when convergence stalls. Progress deadline seconds fail stalled rollouts so pipelines notice. Debugging stuck rollouts means describing the Deployment for conditions and pods for probe failures. The outage in the scenario came from terminating old pods before new readiness, exactly what strategy fields prevent when configured deliberately.

Stalled rollouts name probe failures. Read conditions before forcing deadlines.

### Scaling and templates are separate operations

kubectl scale changes replica counts without template changes. kubectl set image changes the template and starts a rollout. Editing deployment YAML unifies both. Exam tasks combine operations: scale to three, update image, set strategy fields, verify ready replicas. Knowing which field lives where, strategy under spec.strategy, template under spec.template, prevents apply errors. The administrator verifies with rollout history and status after each operation rather than assuming apply finished the job, because controllers converge asynchronously.

Scale, image, strategy: three fields, three effects. Verify each separately.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the zero downtime API release, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the zero downtime API release as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Convert a bare pod workload to a Deployment with zero-downtime rolling updates.

1. Create the Deployment with replicas, selector, template, and rolling strategy fields.
2. Apply and watch ReplicaSet and pods reach ready state.
3. Update the image and observe surge behaviour with rollout status.
4. Scale the Deployment and confirm pod counts follow.
5. Record rollout history revisions for the release audit.

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
  labels: {app: api}
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate: {maxSurge: 1, maxUnavailable: 0}
  selector:
    matchLabels: {app: api}
  template:
    metadata:
      labels: {app: api}
    spec:
      containers:
      - name: api
        image: registry.example.com/api:v2
        ports: [{containerPort: 8080}]
```

The Deployment declares three replicas with a rolling strategy that surges one extra pod and never drops below desired availability. Selector and template labels match, the invariant controllers require. Image change in the template starts a rollout where readiness gates old pod termination. Rollout status and history prove convergence and record revisions.

| Field | Controls | Default behaviour |
|---|---|---|
| maxSurge | Extra pods during rollout | 25 percent above desired |
| maxUnavailable | Pods allowed down | 25 percent below desired |
| replicas | Desired pod count | Controllers enforce continuously |
| strategy.type | RollingUpdate or Recreate | RollingUpdate by default |

## Common pitfalls

- **Setting maxUnavailable carelessly.** Downtime windows surprise at rollout. Pin availability explicitly.
- **Mismatched selector and template labels.** Deployment refuses or orphans pods. Labels must agree.
- **Assuming apply equals converged.** Rollouts finish asynchronously. Watch rollout status.
- **Editing pods directly.** Controllers recreate spec state. Change Deployment templates.
- **Ignoring progress deadlines.** Stalled rollouts hang pipelines silently. Read conditions early.

## Exam focus

- Create Deployments with ReplicaSet management understanding.
- Configure rolling update strategy fields deliberately.
- Scale Deployments and update images via templates.
- Verify rollout status and history after changes.

## Summary

- The zero downtime api release comes first: read current cluster state before changing anything.
- **Deployments own ReplicaSets toward desired state**: A Deployment declares replicas, a pod template, and a selector.
- **Rolling update strategy balances availability and speed**: The rolling update strategy scales the new ReplicaSet up and old ReplicaSet down respecting maxSurge and maxUnavailable, which can be percentages or absolute numbers.
- **Readiness gates promotion of new pods**: New pods count toward availability only after readiness probes pass and endpoints update.
- **Scaling and templates are separate operations**: kubectl scale changes replica counts without template changes.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
