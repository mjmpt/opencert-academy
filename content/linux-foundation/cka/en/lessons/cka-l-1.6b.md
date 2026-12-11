---
id: cka-l-1.6b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.6]
lang: en
title: "Operators: controllers that reconcile custom resources"
summary: "Install and configure operators and understand how controllers reconcile custom resources into cluster state."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/extend-kubernetes/operator/
    title: "Operator pattern (Kubernetes)"
    checked: 2026-12-11
    expect: ["operator"]
  - url: https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/
    title: "CustomResourceDefinitions (Kubernetes)"
    checked: 2026-12-11
    expect: ["CustomResourceDefinition"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A database operator promises self-service PostgreSQL instances: declare a Postgres custom resource, the operator provisions storage, deployment, service, and backups. The administrator installs the operator package, creates an instance, and watches child objects appear. Operators are the automation pattern built on CRDs, and configuring them is a named CKA competency.

## What you need to know

### Operators encode operational knowledge as controllers

An operator is a controller watching custom resources and reconciling child objects toward desired state, encoding runbook logic: create PVCs first, order startup, handle upgrades, rotate credentials. The operator pattern terminology from Kubernetes documentation describes exactly this control loop for application-specific automation. Controllers built with controller-runtime share reconciliation patterns: fetch instance, compare actual state, act, requeue. Status fields on the custom resource report progress and errors to users. Understanding reconcile loops explains operator behaviour during incidents better than memorising one vendor operator.

Reconcile loops are the transferable knowledge across all operators.

### Installation ships CRDs, RBAC, and Deployment

Operator bundles install CustomResourceDefinitions, service accounts with RBAC rules for managed resources, and a controller Deployment, often via Helm chart or OLM subscription. Administration means verifying CRDs registered, operator pods Ready, and RBAC sufficient for child objects. The scenario installs the PostgreSQL operator by Helm, confirms the postgres CRD kind appears, then creates a first instance in staging. Missed RBAC shows as operator logs with forbidden errors while instances sit unreconciled. Reading operator logs is the first diagnostic step for stuck instances.

Forbidden errors in operator logs point at RBAC, not instances.

### Custom resources declare desired application state

Users apply a custom resource instance specifying database version, storage size, replicas, and backup policy. The operator translates declarations into pods, services, PVCs, secrets, and network policies. Status conditions show Ready, Progressing, or Degraded states. Editing the instance spec drives reconciliation changes like scaling or version upgrades. Deleting the instance triggers finalizers that clean up child objects deliberately. This declarative application management is why operators dominate complex workloads: one object owns lifecycle logic humans would otherwise script by hand.

One custom resource owns the whole application lifecycle declaration.

### Troubleshooting operators follows the reconcile loop

Stuck instances mean the loop cannot converge: check operator pod logs, events on the instance, child object states, and RBAC errors in order. kubectl describe on the custom resource surfaces controller events. Child objects named in status reveal where convergence stopped. The scenario finds a missing storage class referenced by the instance, fixes the instance spec, and watches reconciliation complete. Operator literacy is Kubernetes controller literacy applied recursively, which is why the curriculum places it in cluster architecture.

Diagnose along fetch, compare, act, requeue. The stuck step names the fault.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the self-service database operator, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the self-service database operator as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Install a database operator and reconcile a sample instance to Ready.

1. Install the operator chart and verify CRDs and controller pods.
2. Create a sample Postgres instance with storage and replica settings.
3. Watch child objects appear and instance status reach Ready.
4. Break a spec field deliberately and read operator logs plus events.
5. Fix the spec and confirm reconciliation completes without recreating objects.

```bash
helm install pg-operator community-charts/postgresql-operator -n operators
kubectl api-resources | grep -i postgres
kubectl apply -f postgres-instance.yaml
kubectl get postgresql -n databases
kubectl describe postgresql sample-db -n databases
kubectl logs -n operators deploy/pg-operator --tail=50
```

Installation verification checks API registration before instance creation. The instance drives child objects through reconciliation, with status reporting convergence. Describe output surfaces controller events when spec fields break convergence. Operator logs close the loop by showing reconcile errors directly.

| Layer | Artifact | Verify |
|---|---|---|
| API | CustomResourceDefinition | kubectl api-resources lists kind |
| Controller | Operator Deployment | Pods Ready, logs clean |
| Instance | Custom resource object | Status conditions progressing |
| Children | Pods, PVCs, Services | All created by controller |

## Common pitfalls

- **Blaming instances for RBAC failures.** Operator logs name forbidden actions first. Check permissions.
- **Expecting instant convergence.** Reconcile loops take passes. Watch status conditions settle.
- **Editing child objects directly.** Next reconcile overwrites edits. Change the custom resource spec.
- **Deleting CRDs to remove instances.** Instances die with definitions. Delete instances, respect finalizers.
- **Ignoring finalizers on deletion.** Cleanup logic runs during delete. Watch events before forcing.

## Exam focus

- Install operators with CRDs, RBAC, and controllers.
- Create custom resources and watch reconciliation.
- Read operator logs and instance events for faults.
- Drive changes through instance specs, not child edits.

## Summary

- The self-service database operator comes first: read current cluster state before changing anything.
- **Operators encode operational knowledge as controllers**: An operator is a controller watching custom resources and reconciling child objects toward desired state, encoding runbook logic: create PVCs first, order startup, handle upgrades, rotate credentials.
- **Installation ships CRDs, RBAC, and Deployment**: Operator bundles install CustomResourceDefinitions, service accounts with RBAC rules for managed resources, and a controller Deployment, often via Helm chart or OLM subscription.
- **Custom resources declare desired application state**: Users apply a custom resource instance specifying database version, storage size, replicas, and backup policy.
- **Troubleshooting operators follows the reconcile loop**: Stuck instances mean the loop cannot converge: check operator pod logs, events on the instance, child object states, and RBAC errors in order.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
