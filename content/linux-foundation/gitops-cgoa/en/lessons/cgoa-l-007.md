---
id: cgoa-l-007
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-terminology-4
lang: en
title: What GitOps manages and where desired state lives
summary: Identify the system under management, its desired state source, and the reconciler that applies it.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps Principles
  checked: '2026-12-13'
  expect:
  - Versioned and Immutable
  - Desired state is stored in a way that enforces immutability, versioning and retains a complete version history.
- url: https://fluxcd.io/flux/
  title: Flux Core Concepts
  checked: '2026-12-13'
  expect:
  - Event-triggered and periodic reconciliation
  - Source configuration from Git and Helm repositories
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
A regional hospital group runs separate Kubernetes clusters for its patient portal and internal scheduling service. An audit finds that engineers apply some changes from a laptop while a Flux installation updates other resources from a Git repository. The platform lead asks the team to document which systems are GitOps managed and which records define their intended configuration.
:::

## What you need to know

### Managed system, desired state, and source

The managed system is the target whose configuration an operator wants to keep aligned with an expressed intention. In a common Kubernetes arrangement, that target is a cluster or a set of namespaces and resources. A workload is not automatically GitOps managed because it runs on Kubernetes. There must be a process that reads an authoritative desired state and acts on the target.

Desired state is a declarative description of the outcome. It says, for example, that a service should have three replicas and a particular image. It does not need to prescribe every low-level API call. The reconciler compares the description with observed conditions and attempts to reduce the difference. Actual state is what the cluster currently reports. These states can differ during rollout, after an unauthorized edit, or when an operation fails.

In the OpenGitOps principles, desired state is declarative, versioned, and immutable in the sense that history is retained rather than silently overwritten. Git commonly provides the source and review history. A Git branch is not itself the managed system. A Git repository can contain desired state for several targets, while one target can receive configuration assembled from multiple repositories or artifacts. The team must be able to trace the exact revision and path that a reconciler uses.

### State store is not one universal database

The phrase state store can refer to different things in different tools. In the GitOps model, it often means the versioned source that holds desired configuration. Git is common, but a reconciler can consume packaged artifacts or other supported sources. Flux, for example, has source controllers that fetch and expose artifacts to other controllers. Argo CD has a repository server that retrieves repository data and an application controller that compares the target with the desired manifests.

Do not confuse desired state storage with observed runtime state. Kubernetes API objects report the current cluster configuration. A GitOps controller may track status, revision, or reconciliation results in Kubernetes custom resources. Those records help the controller operate and report health. They do not replace the source revision as the reviewed statement of intended configuration. Conversely, Git history alone cannot prove that the target successfully converged. Operators need both source evidence and target status.

### Boundaries and ownership

A managed boundary should be explicit. A repository may hold cluster bootstrap, platform add-ons, and application manifests. Separate directories, kustomizations, Helm releases, or Argo CD applications can assign ownership at finer scopes. The scope matters because reconciliation can create, update, or remove objects within it. A team should know which controller owns each resource and what happens when an object disappears from the source.

Ownership can overlap accidentally. If two independent reconcilers continuously write the same field or object, they can undo each other's work. If a cloud operator manages a database custom resource and a GitOps controller manages that custom resource, the controllers have distinct responsibilities: one declares the request, while the other provisions the underlying service. Document the boundary so an operator does not mistake an intermediate custom resource for the final managed service.

The repository may also contain inputs that are not safe to commit, such as raw credentials. Desired state should identify secret references or use an appropriate secret-management mechanism. The repository and its build pipeline still require access controls. Calling Git the source of truth does not make every repository public or every value suitable for plaintext storage.

## How it works in practice

The hospital team uses a repository path per environment and a Flux Kustomization resource to connect one path to one target cluster. The following excerpt is illustrative. The cluster identity and repository permissions are configured separately.

```yaml
apiVersion: kustomize.toolkit.fluxcd.io/v1
kind: Kustomization
metadata:
  name: patient-portal
  namespace: flux-system
spec:
  interval: 10m
  path: ./clusters/region-a/patient-portal
  prune: false
  sourceRef:
    kind: GitRepository
    name: platform-config
```

First, the source object identifies where Flux obtains an artifact. The Kustomization selects a path from that source and describes reconciliation settings. The target is determined by the controller's cluster context and permissions. Review all of these dimensions before concluding that a repository controls a particular system. The snippet alone does not establish which cluster the controller can access.

Second, inspect the path contents and the owning team. Look for workload objects, overlays, referenced charts, and secret references. Record whether the scope includes a namespace, a whole cluster, or only a platform component. Confirm that another application or controller is not also declaring the same resources.

Third, inspect status and events in the target cluster. A source may fetch successfully while a Kustomization fails to build or apply. A healthy source does not prove that the workload is healthy. Likewise, a running workload may be using a prior revision even though a newer revision is available. Link the observed revision and condition to the change record.

Finally, treat a manual repair as an incident action, not as a lasting source update. Record what changed, determine whether it should remain, and submit the corresponding source change through review. A reconciler may later restore the declared value or remove an object that is no longer declared, depending on configuration and tool behavior. Before editing reconciliation settings such as pruning, understand the deletion scope and the controller's documented semantics.

| Record or component | What it tells the operator | What it does not prove alone |
|---|---|---|
| Versioned repository revision | Reviewed desired configuration and change history | That the target applied the revision |
| Source controller artifact | Content fetched from a configured source | That a workload is ready |
| Target API objects | Current observed configuration | Which reviewed change authorized it |
| Reconciler status | Latest observed controller result | That every external dependency is healthy |

This distinction makes an audit answerable. For each target, name its source, path, revision, reconciler, target boundary, and responsible owner. Then show the resulting status from the target. Avoid vague statements such as “the cluster is managed by Git.” A cluster can contain GitOps resources alongside manually managed services and operator-managed components.

### A change review example

Suppose a scheduling deployment was scaled from two to five replicas through a direct command during an incident. The repository still says two. The team should first verify whether the deployment belongs to a reconciled path and whether an emergency pause or exception is active. If normal reconciliation continues, it may return the replica count to the declared value. If five is the intended steady state, update the source and review the operational impact. If the extra replicas are temporary, track the exception and its expiry, then return to the approved source state deliberately.

Do not copy the live object wholesale into Git without review. Live objects can contain generated fields, defaults, and status that are not desired configuration. Use the repository's established authoring format and examine a rendered result where appropriate. This keeps the source concise and prevents generated data from becoming accidental policy.

:::predict gitops-cgoa-007: The hospital audit finds a patient portal deployment in a Flux managed path and a scheduling service changed only by direct laptop commands. The portal controller reports a current revision; the scheduling cluster has no reconciler record for that service. Which system can the team currently identify as GitOps managed?
The evidence supports identifying the patient portal resources in the Flux path as GitOps managed, subject to confirming the target boundary and ownership. The scheduling service has evidence of manual administration, but no identified reconciler or desired-state source. Do not call the whole cluster GitOps managed based on the portal. Document the scheduling service as an ownership gap and establish an approved source, scope, and reconciler before claiming that it is under GitOps control.
:::

:::warning Common pitfalls
- **Calling every cluster resource GitOps managed.** Verify that a reconciler owns the object and identify its source path.
- **Treating Git as proof of deployment.** Check the target controller status and the applied revision.
- **Using “state store” without context.** Specify whether you mean desired configuration, fetched artifacts, or observed runtime data.
- **Ignoring overlapping ownership.** Assign one clear writer for each object or field where controllers can conflict.
- **Committing raw credentials because a repository is private.** Use controlled secret references and narrowly scoped access.
- **Assuming a manual change will persist.** Reconcile the incident decision with the declared source and controller behavior.
:::

:::exam-lens Exam focus
- Distinguish the managed target from the repository that contains desired configuration.
- Explain why actual runtime state and desired state are separate records.
- Identify the source, path, reconciler, and target boundary in a GitOps arrangement.
- Recognize that controller status complements, but does not replace, version history.
:::

## Summary

- A GitOps managed system has declarative desired state and an agent that acts on it.
- Git commonly stores desired state, while target APIs expose observed state.
- A reconciler's status connects a source revision to an operational result.
- Explicit ownership boundaries reduce conflicts between controllers and operators.
- Audit evidence should identify source, path, revision, target, reconciler, and owner.
