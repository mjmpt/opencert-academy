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
    checked: 2026-12-23
    expect: ["operator"]
  - url: https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/
    title: "CustomResourceDefinitions (Kubernetes)"
    checked: 2026-12-23
    expect: ["CustomResourceDefinition"]
  - url: https://postgres-operator.readthedocs.io/en/latest/reference/cluster_manifest/
    title: "Zalando Postgres Operator cluster manifest reference"
    checked: 2026-12-23
    expect: ["numberOfInstances", "Cluster manifest reference"]
  - url: https://helm.sh/docs/chart_best_practices/custom_resource_definitions/
    title: "Helm custom resource definition handling"
    checked: 2026-12-23
    expect: ["Custom Resource Definitions", "upgrading or deleting CRDs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Rollout ticket: deploying a database operator and debugging a stuck instance
A data platform team wants self-service PostgreSQL databases provisioned from YAML instead of filing tickets for every schema and backup schedule. You install a PostgreSQL operator via Helm into the `operators` namespace and apply a sample custom resource in `databases`. Minutes later, no database Pods or PVCs have appeared. You need to verify every layer of the operator installation, trace the reconcile loop through controller logs and RBAC, and get the instance to `Ready`.
:::

## How the operator pattern builds on the control loop

Kubernetes ships built-in controllers (such as the Deployment and ReplicaSet controllers) that run an endless **control loop**: observe current cluster state, compare it against desired state declared in `.spec`, act to close any gap, and write progress back to `.status`.

An **operator** applies that exact same control loop to a custom resource representing a stateful or complex application. Instead of asking human engineers to run a checklist for every database cluster (create a Secret, provision PVCs in order, initialize primary and replica Pods, wire a Service, configure automated backups, and orchestrate minor upgrades), the operator watches custom resources such as `Postgresql` and executes those operational rules automatically.

Understanding the four-stage reconcile loop makes every operator debuggable even if you have never used that specific vendor product before:

1. **Watch & fetch**: the operator receives an event from the API server and reads the custom resource instance.
2. **Compare**: it inspects child objects owned by that instance (StatefulSets, Services, PVCs, Secrets) and compares them to `.spec`.
3. **Act**: it creates, updates, or deletes child resources to move closer to desired state, respecting application ordering.
4. **Update status & requeue**: it writes conditions (such as `Progressing`, `Ready`, or `Degraded`) to `.status` and requeues the item if convergence is not yet complete or an error occurred.

## What an operator installation actually ships

Installing an operator, whether via a Helm chart, Kustomize bundle, or raw YAML, delivers three tightly coupled layers into the cluster:

| Layer | Kubernetes objects installed | How to verify health |
|---|---|---|
| **API extension** | One or more `CustomResourceDefinition`s | Use `kubectl wait --for=condition=Established crd/postgresqls.acid.zalan.do --timeout=30s` to verify the API registration |
| **Permissions** | Dedicated `ServiceAccount`, `Role`/`ClusterRole`, and bindings | No `forbidden` errors in operator logs; check with `kubectl auth can-i` |
| **Controller** | Operator `Deployment` (usually 1 replica with leader election if >1) | `kubectl get pods -n operators` shows `Running` and `Ready` |

When installing an operator with Helm, remember that charts sometimes separate CRD installation or require a flag such as `--set installCRDs=true` (depending on the chart). Always inspect rendered manifests with `helm template --include-crds` before installing so you know which CRDs, ClusterRoles, and namespaces the operator will manage.

## Managing applications through custom resource specs

Once the operator controller Pod is `Ready`, application teams interact with the database exclusively through the custom resource object rather than editing underlying Pods or StatefulSets directly.

For this worked inspection, assume the Zalando Postgres Operator is installed and manages the example cluster `sample-db` in `databases`, with team ID `sample`. Its documented `spec.numberOfInstances` and `spec.volume.size` differ from Deployment fields. Inspect the resource schema before approving any change, and check the operator’s storage and upgrade guidance. A direct edit to a managed StatefulSet can be overwritten when the operator next reconciles the resource.

When you delete a custom resource instance, many operators attach a **finalizer** (listed under `metadata.finalizers`) to pause deletion until cleanup completes cleanly, such as draining connections, taking a final backup, or releasing external cloud resources. Only after the operator finishes cleanup and removes its finalizer does Kubernetes actually delete the object from etcd.

:::warning Never strip finalizers blindly to force a stuck deletion
Removing `metadata.finalizers` with `kubectl patch` unblocks object deletion in etcd, but it leaves orphaned cloud disks, external DNS records, or unmanaged child workloads behind. Check the operator logs first to learn why cleanup is waiting.
:::

## Troubleshooting stuck custom resources step by step

When a custom resource sits in `Pending` or never creates its expected Pods and PVCs, trace the chain from the operator downward rather than guessing:

```bash
kubectl api-resources | grep -i postgres
kubectl get pods -n operators
kubectl logs -n operators deploy/pg-operator --tail=50
kubectl describe postgresqls.acid.zalan.do sample-db -n databases
kubectl get events -n databases --sort-by='.lastTimestamp' | tail -20
```

Look for three classic root causes in the logs and events:

- **RBAC `forbidden` errors in operator logs**: the operator's ServiceAccount lacks permission to create or watch a required child resource (such as `statefulsets`, `persistentvolumeclaims`, or `events`). Check the binding namespace and `apiGroups`.
- **Invalid or missing references in `.spec`**: the custom resource references a `StorageClass`, `Secret`, or backup bucket that does not exist in the cluster. Fix the reference in the custom resource `.spec` and watch the next reconcile pass succeed.
- **Operator Deployment not running or wrong watch scope**: some operators watch only a single namespace unless configured for all namespaces. Verify the operator's environment variables or flags if it ignores instances created in a new namespace.

:::predict An operator Pod is `Running` and `Ready`, and you apply a new custom resource in namespace `databases`. No child StatefulSet appears, and operator logs show `cannot create resource "statefulsets" in API group "apps" in the namespace "databases"`. What is broken?
The operator's RBAC permissions are incomplete. The operator's ServiceAccount needs a `Role` and `RoleBinding` (in `databases`) or a `ClusterRole` and `ClusterRoleBinding` granting `create` (and typically `get`, `list`, `watch`, `update`, `patch`) on `statefulsets` in the `apps` API group.
:::

## Safe upgrades and retirement

Operators separate two distinct lifecycles: upgrading the **operator controller** itself and upgrading the **managed workload instances**. Upgrading an operator version may also require updating its CRDs to match new schema fields. Remember that `helm upgrade` does not automatically update CRDs stored inside a chart's `crds/` folder, so review the operator's upgrade notes carefully.

Before upgrading a production operator, verify three safeguards: confirm the new operator version supports every currently deployed custom resource API version, back up any stateful application data managed by the operator, and test the upgrade in a staging cluster with a representative custom resource instance. Watch the operator logs immediately after the rollout finishes to verify it reconciles existing instances cleanly without emitting schema conversion warnings or restarting healthy database Pods unexpectedly.

When retiring an operator, always delete the **custom resource instances first**, wait for finalizers and child objects to clean up, uninstall the operator controller Deployment and RBAC, and only then consider deleting the CRDs if no cluster data depends on them. Reversing that order leaves orphaned child StatefulSets and PVCs running without any controller watching them, or silently deletes every custom resource instance before the operator can perform graceful shutdown or release external storage.

Document the operator chart version, watched namespace scope, CRD versions, and backup location in your team's runbook so the next on-call engineer can diagnose reconciliation stalls quickly. During an incident, remember that pausing or scaling the operator Deployment down to zero replicas stops active reconciliation without deleting existing database Pods, which gives you a safe window to inspect stuck state before re-enabling automated recovery.

:::exam-lens Trace CRD, RBAC, controller logs, and child objects
Operator troubleshooting follows one predictable path: confirm the CRD exists (`kubectl get crd`), confirm the controller Pod is `Ready`, read controller logs for `forbidden` or reconciliation errors, inspect the custom resource with `kubectl describe`, and check child object events (`StatefulSet`, `PVC`, `Service`). Remember to change desired state in the custom resource `.spec`, never by hand-editing operator-owned child objects.
:::
