---
id: cka-l-1.1
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.1]
lang: en
title: "RBAC: roles, bindings, and least privilege"
summary: "Manage role based access control with Roles, ClusterRoles, RoleBindings, and ClusterRoleBindings."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
    title: "RBAC (Kubernetes)"
    checked: 2026-12-11
    expect: ["Role-based access control (RBAC) is a method of regulating access"]
  - url: https://www.cncf.io/certification/expert/cka
    title: "CKA (CNCF)"
    checked: 2026-12-11
    expect: ["Cluster Architecture, Installation & Configuration", "Troubleshooting"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A platform team gives every developer cluster-admin to unblock work. Within a month a CI service account deletes a production namespace and nobody can reconstruct who did it, because everyone shared equivalent power. The administrator rebuilds access around roles: narrow Roles inside namespaces for delivery teams, ClusterRoles for genuinely cluster scoped needs, and bindings that name subjects explicitly. RBAC is the curriculum entry point because every later component assumes identities are designed, not accumulated.

## What you need to know

### Roles grant verbs on resources in a scope

A Role is a set of rules granting verbs such as get, list, watch, create, update, and delete on resources such as pods, deployments, or configmaps. A Role lives in one namespace and applies only there. A ClusterRole is the cluster scoped sibling, able to cover namespaced resources across all namespaces or cluster scoped resources such as nodes and persistent volumes. Rules can also carry resourceNames to limit objects, apiGroups to pin API versions, and nonResourceURLs for paths. Verbs are the unit of permission: list and watch are read powers that exfiltrate data just as surely as get on secrets does, a nuance least privilege design must respect.

Scope every rule by namespace need. ClusterRole is a deliberate escalation, never a convenience default.

### Bindings connect subjects to roles

A RoleBinding grants a Role or ClusterRole to subjects, users, groups, or service accounts, within one namespace. A ClusterRoleBinding grants a ClusterRole cluster wide. Subjects can be individual users, groups that identity providers populate, or service accounts for workloads. Bindings are where accountability lives: who can do what becomes answerable by reading bindings rather than guessing from outcomes. The CI incident traced to a binding granting a powerful ClusterRole to a broadly shared subject. Removing that binding and issuing a namespace Role for the pipeline is the remediation pattern. kubectl auth can-i checks effective permission for a subject, the verification command for every grant.

Verify grants with kubectl auth can-i as the subject. Intentions in YAML are not effective permissions.

### Service accounts are workload identities

Pods run with a service account identity by default named default in their namespace. Bindings to service accounts give workloads exactly the API access their controllers need and nothing more. Over-privileged workload identities are the quiet half of cluster risk, because compromised pods inherit them. Creating dedicated service accounts per deployment and binding narrow Roles to them follows least privilege at runtime. The default service account should hold no bindings beyond read-only basics your platform explicitly grants. Exam tasks check can-i answers for named service accounts, so subject precision matters more than YAML volume.

Bind service accounts narrowly per workload. Default accounts stay near-empty by design.

### Aggregation and defaults need audit respect

Some ClusterRoles are built in, such as cluster-admin, admin, edit, and view, with well understood scopes. The view role grants read only across namespaced resources, still sensitive because secrets reading may be bounded by rules yet broad read leaks topology. Aggregated ClusterRoles collect rules by label from other roles, a mechanism platform operators use carefully. Auditing means listing bindings, reading rules for wildcards such as verbs * or resources *, and challenging each wildcard. The rebuild in the scenario ends with a binding inventory where every grant names its business reason.

Wildcard verbs are audit findings until justified. Inventory bindings with reasons attached.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the shared cluster-admin incident rebuild, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the shared cluster-admin incident rebuild as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Rebuild developer and CI access on least privilege Roles and bindings.

1. List existing bindings and identify wildcard or cluster-admin grants to shared subjects.
2. Create a namespace Role for the delivery team with pod and deployment verbs only.
3. Bind the Role to the developer group and a dedicated CI service account specifically.
4. Remove the broad ClusterRoleBinding and confirm can-i results per subject.
5. Verify a forbidden delete is refused with can-i while normal delivery verbs succeed.

```bash
kubectl get rolebindings,clusterrolebindings -A | head -30
kubectl auth can-i delete pods --as=developer-alice -n team-a
kubectl auth can-i delete namespace --as=developer-alice
cat role-team.yaml
kubectl apply -f role-team.yaml
kubectl get role,rolebinding -n team-a
```

The audit starts from effective permissions through can-i rather than YAML intentions, because aggregated and inherited grants surprise. The replacement Role is namespace scoped with delivery verbs, bound to explicit subjects including the CI service account. Verification proves both the allowed path and the refused escalation in one pass.

| Object | Scope | Typical use |
|---|---|---|
| Role | One namespace | Team delivery verbs |
| ClusterRole | Cluster wide patterns | Node and PV administration by platform staff |
| RoleBinding | One namespace | Granting Role or ClusterRole per namespace |
| ClusterRoleBinding | Whole cluster | Cluster scoped grants only, audited |

## Common pitfalls

- **cluster-admin for everyone.** Convenience today, unreconstructable incidents tomorrow. Scope roles by namespace need.
- **Binding powerful roles to the default service account.** Every pod inherits the power. Bind dedicated accounts narrowly.
- **Wildcard verbs without justification.** * grants everything including future resources. Name verbs explicitly.
- **Trusting YAML over effective checks.** Aggregation and inheritance surprise. Verify with auth can-i per subject.
- **Forgetting read sensitivity.** get and list on secrets leak data. Least privilege covers read verbs too.

## Exam focus

- Create Roles and ClusterRoles with scoped verbs and resources.
- Bind subjects including service accounts with explicit accountability.
- Verify effective permissions with kubectl auth can-i.
- Audit wildcard grants and built-in role assumptions.

## Summary

- The shared cluster-admin incident rebuild comes first: read current cluster state before changing anything.
- **Roles grant verbs on resources in a scope**: A Role is a set of rules granting verbs such as get, list, watch, create, update, and delete on resources such as pods, deployments, or configmaps.
- **Bindings connect subjects to roles**: A RoleBinding grants a Role or ClusterRole to subjects, users, groups, or service accounts, within one namespace.
- **Service accounts are workload identities**: Pods run with a service account identity by default named default in their namespace.
- **Aggregation and defaults need audit respect**: Some ClusterRoles are built in, such as cluster-admin, admin, edit, and view, with well understood scopes.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
