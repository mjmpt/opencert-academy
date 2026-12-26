---
id: kcn-l-fund-2
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-fund-2
lang: en
title: Inspecting and organizing cluster resources
summary: A namespace scopes namespaced resources but does not independently provide
  complete isolation.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/
  title: Namespaces
  checked: '2026-12-12'
  expect:
  - Namespaces
  - namespaced
- url: https://kubernetes.io/docs/tasks/administer-cluster/namespaces/
  title: Administering Namespaces
  checked: '2026-12-12'
  expect:
  - kubectl get namespaces
  - namespace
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
A university platform team supports teaching, research, and shared services in one Kubernetes cluster. A request to remove an unused test namespace arrives during term registration, when deleting the wrong resource could interrupt live classes. The operator needs a safe inventory method, a clear namespace boundary, and evidence that identifies ownership before taking action.
:::

## What you need to know


### Namespaces organize namespaced resources

A Namespace groups namespaced objects and provides a scope for names and many policy controls. Names such as `api` can be reused in two namespaces because their full identity includes the namespace. Nodes and PersistentVolumes are examples of cluster-scoped resources; they are not contained in a namespace. This distinction matters when listing objects and interpreting an access or quota boundary.

Namespaces help separate teams, environments, and applications. They are useful for applying ResourceQuota, LimitRange, and access policies to a group of workloads. A namespace alone is not a complete security boundary. A user with broad cluster permissions can inspect multiple namespaces, and network traffic may still flow unless network policy and the CNI implementation enforce restrictions. Describe the policy that creates isolation rather than assuming the namespace name provides it.

The default namespace is used when a namespaced command omits a namespace, unless the active context specifies another default namespace. This convenience creates operational risk. A command that looks reasonable can query or modify the wrong location because the current context was stale. For consequential work, state the namespace explicitly with `-n` or `--namespace` and confirm the current context before the operation.

Namespaces have lifecycle implications. Deleting a namespace removes the namespaced resources it contains. Before deletion, inventory the contents, identify owners, inspect persistent data dependencies, and obtain the required change approval. A namespace is not a safe trash bin if its objects serve a live application. The university incident begins with read-only discovery, not a delete command.

### Use kubectl for discovery and verification

`kubectl get` lists resources, while `kubectl describe` presents detailed information and related events for a resource. Use `-A` or `--all-namespaces` for broad namespaced inventories, and `-n` for one namespace. Resource types can be listed together where the command supports it, for example deployments, services, and pods. Use output modes such as `-o wide` for additional columns or `-o yaml` when the stored object fields matter.

A label selector narrows queries to objects with matching labels. For example, `-l app=course-api` helps inspect a workload’s related Pods across a namespace. Field selectors filter on supported fields such as status or metadata name. These filters are not interchangeable with search across all YAML fields. If a query returns nothing, check namespace, resource kind, selector spelling, and permissions before concluding the object is absent.

`kubectl explain` reads schema documentation exposed by the API server and can clarify a field’s type or nesting. It is useful when writing a manifest against the cluster’s served API version. Client-side help and server API availability can differ, particularly in clusters with different versions or removed APIs. Use the actual target cluster context when an API compatibility question affects a change.

`kubectl get events` can reveal scheduling or admission issues, but events are an operational signal rather than a durable audit record. For incidents, retain relevant output through the organization’s logging and ticket processes. Avoid dumping whole Secret objects into terminal captures. A safe inventory can list Secret names and metadata without retrieving their data fields.

### Contexts prevent accidental targeting

A kubeconfig file can contain clusters, users, and contexts. A context combines the cluster, user credentials, and optionally a default namespace. `kubectl config current-context` reports the selected context. `kubectl config get-contexts` lists available contexts. `kubectl config use-context` changes the active context, so validate the result before executing a mutation. Context names are labels chosen by an administrator; do not assume that a familiar word such as `prod` is correct without checking its cluster entry.

Separate configuration files can be merged through `KUBECONFIG`, but shell state can be easy to overlook. The command should run under the intended environment and credentials. For a high impact command, print the current context and specify the namespace explicitly. If a team uses a wrapper or short alias, document how it resolves its target so a colleague can independently verify it.

Read-only commands are appropriate for the first pass: list the namespace, inspect workloads and services, locate owners, and review recent events. Then compare the requested change with an inventory and a ticket. A destructive command should be the final deliberate step in a separately reviewed plan, not an experiment to see what the cluster contains.

The exam may describe a request using an object name that exists in several namespaces. The key decision is to locate the correct scope and state it in the command. Do not rely on the current namespace from memory. Confirm the context and pass the namespace argument where the task allows it.

### Ownership and audit trail

Kubernetes metadata can reveal labels, annotations, and owner references. Owner references connect dependent resources to a managing object, such as a ReplicaSet to a Deployment. Labels often indicate application and team, while annotations may record a change identifier or tool-specific data. These fields are clues, not guarantees of business ownership. Confirm with the service catalog or responsible team before removing a resource.

A safe inventory records resource kind, name, namespace, owner, and operational state. For a namespace cleanup, list common workload and service objects, then inspect less visible dependencies such as claims, config, secrets by name, and scheduled jobs. Some resource types are cluster scoped, and they will not appear in a namespaced listing. Use `kubectl api-resources` to identify whether a resource is namespaced when scope is unclear.

RBAC determines what a caller can do. A command can fail with Forbidden even when the object exists, because the identity lacks permission. An empty list can also result from querying the wrong namespace. Diagnose authorization with the exact identity and resource scope. Administrators should grant only the access needed for a team’s role and should avoid using a privileged shared identity for routine inventory.

For the university team, the ticket should capture the context, namespace, read-only inventory, owner confirmation, and retention decision. This makes the action reviewable and helps another operator detect a mistaken target. On a timed exam, the same habits reduce errors: establish the target, run a scoped command, and verify the resulting state.

## How it works in practice

The operator starts with context and namespace inventory. These commands do not remove resources. They provide enough detail to identify active workloads and likely dependencies before the change request is approved.

```bash
kubectl config current-context
kubectl config get-contexts
kubectl get namespaces
kubectl get all -n teaching-test
kubectl get pvc,configmap,secret,serviceaccount,cronjob -n teaching-test
kubectl get pods -n teaching-test --show-labels
kubectl get events -n teaching-test --sort-by=.metadata.creationTimestamp
```

`kubectl get all` is a convenient view, not a literal inventory of every API resource. The second query adds several object types that are commonly relevant, but the team should use its service catalog and workload-specific inventory procedure before deletion. Secret names can be listed without reading their values. If scope for an unfamiliar kind is unclear, check `kubectl api-resources` and review the API documentation.

| Check | Question answered | Evidence |
|---|---|---|
| Current context | Which cluster and identity will receive commands? | `kubectl config current-context` |
| Namespace listing | Is the requested scope present? | `kubectl get namespaces` |
| Workload inventory | What is running and under which names? | `kubectl get` by kind and namespace |
| Ownership | Which controller or team appears responsible? | owner references, labels, service catalog |
| Events | What recent transitions or failures occurred? | namespaced event listing |

Only after owner confirmation and review of data dependencies should a separately approved deletion command be considered. A namespace deletion is broad: it targets all namespaced resources within that scope.

## Comparison

| Scope | Examples | Namespace behavior |
|---|---|---|
| Namespaced | Pods, Deployments, Services, ConfigMaps | Listed and addressed inside a namespace |
| Cluster scoped | Nodes, PersistentVolumes | Listed without a namespace boundary |
| Context | Cluster and user, optional default namespace | Determines command target and credentials |
| Label selector | Objects matching key-value labels | Narrows a resource query by metadata |
| Field selector | Objects matching supported API fields | Filters supported fields, not arbitrary text |

:::warning Common pitfalls
- **Assuming the default namespace is the intended target.** Confirm context and state `-n` explicitly.
- **Using `get all` as a complete inventory.** Query dependencies and less common object kinds too.
- **Treating namespace boundaries as complete security isolation.** Check RBAC, network policy, and quota.
- **Assuming a Forbidden response means the object is absent.** Check the active identity and permissions.
- **Deleting a namespace before checking ownership and persistent data dependencies.**
- **Capturing Secret values in command output or tickets.** Inventory names and access separately.
:::

:::predict During registration, a cleanup ticket names namespace teaching-test. The current context is research-prod, and the inventory shows a scheduled job and a persistent volume claim in teaching-test with an owner annotation. Is the namespace safe to delete based on its name or the current context?
No. The context identifies the cluster and credentials, but it does not prove that teaching-test is unused. The scheduled job and claim are concrete dependencies, and the owner annotation requires confirmation with the responsible team. Continue with explicit, read-only namespace-scoped inspection and confirm retention and ownership through the service process. Namespace deletion removes namespaced resources, so a name that sounds temporary is not adequate evidence for cleanup.
:::

:::exam-lens Exam focus
- Distinguish namespaced resources from cluster-scoped resources.
- Use contexts and explicit namespace flags to target read-only queries accurately.
- Use labels, events, and owner references to build an inventory.
- Explain why namespace deletion needs ownership and dependency review.
:::

## Summary

- A namespace scopes namespaced resources but does not independently provide complete isolation.
- The active context identifies the cluster and user, and may supply a default namespace.
- `kubectl get all` is a convenience query rather than a complete resource inventory.
- A Forbidden error indicates an authorization boundary, not proof of absence.
