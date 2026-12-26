---
id: cks-l-012
exam: cks
exam_version: CKS Curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- cks-2.1
lang: en
title: Audit bindings and prove effective access boundaries
summary: Trace identities through RBAC bindings and test access with namespace and resource scope in mind.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: RoleBinding scope
  checked: '2026-12-13'
  expect:
  - A RoleBinding grants permissions within a specific namespace
- url: https://kubernetes.io/docs/reference/access-authn-authz/authorization/
  title: Authorization modules
  checked: '2026-12-13'
  expect:
  - When multiple authorization modules are configured, each is checked in sequence
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: RBAC wildcard permissions
  checked: '2026-12-13'
  expect:
  - Avoid providing wildcard permissions when possible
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
A managed Kubernetes provider hosts a media company’s production and staging namespaces. During an audit, an engineer finds that a deployment automation group can update workloads in production, although its service account was intended only for staging. The direct RoleBinding in staging looks correct, so the team needs to trace inherited group membership, cluster-wide bindings, and indirect access paths before changing permissions.
:::

## What you need to know

### Effective access is the union of grants

Kubernetes RBAC is additive. A request is allowed when an applicable rule grants it. There is no RBAC deny rule that cancels a permission from another role. This means a carefully scoped RoleBinding does not neutralize a broader ClusterRoleBinding. An audit must account for all rules that apply to the authenticated user and groups, including grants created by other platform teams or installed components.

Start with the exact identity seen by the API server. A human user may arrive through an external authentication system with a username and several groups. A workload uses a ServiceAccount identity that includes its namespace and name. The subject in a binding must match that identity. A typo or unexpected group claim can make a binding ineffective, while a common group reused across departments can make a grant reach more people than intended.

The roleRef in a binding identifies a Role or ClusterRole. The subject list identifies who receives the permissions. Kubernetes does not let an existing binding's roleRef be edited to point to a different role; replacing the binding is a controlled change. This immutability helps avoid silently changing the meaning of an existing grant, but it means automation should manage the replacement explicitly and review the resulting subjects and scope.

### Namespace scope is not the same as resource scope

Roles and RoleBindings operate in namespaces. A Role rule can address namespaced resources in that namespace. ClusterRoles can also define rules for cluster-scoped resources, such as Nodes, or non-resource endpoints. A ClusterRoleBinding is the cluster-wide assignment mechanism. A RoleBinding referencing a ClusterRole applies that role's namespaced permissions only in the RoleBinding's namespace. It does not turn namespaced permissions into cluster-wide access.

Some permissions create indirect authority. Permission to create Pods can allow a user to run a Pod as a ServiceAccount in the namespace, subject to other controls. Permission to create or update workloads can similarly allow selection of a ServiceAccount. If that account has privileges, the workload author may be able to exercise them. Therefore, a review of sensitive access must include who can create workloads and which ServiceAccounts those workloads may use, not only direct `get` rules for the sensitive resource.

### Keep escalation paths closed

RBAC contains safeguards around granting permissions. Creating or updating roles and bindings can itself be sensitive. A user who can bind a more powerful role may expand access. A user who can grant permissions they do not hold may cross a boundary. Administrators should limit these verbs and inspect who can modify role definitions, bindings, and admission controls.

Wildcards make permissions difficult to predict over time. An entry for all resources or all verbs may cover future APIs that were not present when the role was approved. Prefer explicit lists and a periodic review. Built-in roles can be useful starting points, but inspect their rules and understand whether their scope fits the intended job. Names such as `view`, `edit`, or `admin` are not substitutes for checking sensitive resources and escalation paths.

## How it works in practice

The audit team records the affected identity, action, resource, and namespace. It first enumerates subjects in RoleBindings and ClusterRoleBindings, then follows each roleRef to its rules. These commands produce a starting inventory. They do not automatically explain external identity-provider group membership, so the team compares the output with the provider's identity record.

```sh
kubectl get rolebindings,clusterrolebindings -A -o wide
kubectl get role,clusterrole -A
kubectl describe rolebinding deploy-bot -n staging
kubectl describe clusterrolebinding platform-operators
kubectl get clusterrole workload-maintainer -o yaml
```

Suppose `deploy-bot` is a ServiceAccount in `staging`, and the intended group is `release-automation`. A RoleBinding in `staging` may grant a ClusterRole containing Deployment update permissions in staging. If a ClusterRoleBinding also binds `release-automation` to a broader role, those group members could have production access. Inspect the ClusterRoleBinding subjects, not merely the RoleBinding name. Names are descriptive labels and do not enforce a boundary.

Next, test representative actions for the identity. For ServiceAccount impersonation, use the full Kubernetes username form, and make sure the operator performing the test is authorized to impersonate it. A positive check for production update access confirms a grant exists; it does not identify which binding supplied it. Trace each applicable grant to determine which one to remove or narrow.

```sh
kubectl auth can-i update deployments -n production \
  --as=system:serviceaccount:staging:deploy-bot
kubectl auth can-i update deployments -n staging \
  --as=system:serviceaccount:staging:deploy-bot
kubectl auth can-i create rolebindings -n production \
  --as=system:serviceaccount:staging:deploy-bot
kubectl auth can-i get secrets -n production \
  --as=system:serviceaccount:staging:deploy-bot
```

Compare observed results with the intended matrix. A deployment identity might need to update Deployments in staging and have no authority in production, to create RoleBindings, or to read Secrets. If the production test returns yes, inspect all direct and group-derived grants. Removing one ClusterRoleBinding can affect other teams, so map all its subjects and consumers before changing it. Then create or adjust a narrow namespace Role and RoleBinding through a reviewed change.

After the change, repeat both positive and negative checks. Also test a real non-sensitive workflow with the workload owner. Authorization success alone does not guarantee that admission policy, API validation, or the controller will accept the operation. Record the identity string used, the command, context, namespace, and result so a later audit can reproduce the check. Check the active kubeconfig context before running inventory or modifying objects, because an otherwise correct command against the wrong cluster can have serious impact.

### Review the common scope combinations

| Definition | Assignment | Resulting reach for namespaced rules |
|---|---|---|
| Role | RoleBinding | One namespace |
| ClusterRole | RoleBinding | One namespace |
| ClusterRole | ClusterRoleBinding | Across namespaces |
| Role | ClusterRoleBinding | Invalid combination |

This matrix applies to namespaced rules; ClusterRoles may also include cluster-scoped resources. Do not infer the result from a role's name. Read its rules and the binding kind. For a stable audit, include both object scope and subject scope: a group may contain many users, while a ServiceAccount subject is tied to a namespace and account name.

:::warning Common pitfalls
- **Inspecting only one RoleBinding.** RBAC grants accumulate across bindings, so include cluster-wide and namespace-level assignments.
- **Assuming the role name sets scope.** The binding kind and namespace determine where namespaced rules apply.
- **Treating a negative check as evidence about every identity.** Test the exact username or groups used by the real request.
- **Forgetting indirect ServiceAccount use.** Review who can create workloads and which accounts those workloads can select.
- **Removing a shared binding without impact analysis.** Enumerate all subjects and workload owners before changing a reusable grant.
- **Leaving escalation verbs available.** Review who can create or modify roles and bindings as carefully as data access.
:::

:::exam-lens Exam focus
- Trace a subject through roleRef rules and binding scope.
- Explain why RBAC permissions accumulate and why a narrow grant cannot negate a broad one.
- Distinguish a RoleBinding to a ClusterRole from a ClusterRoleBinding.
- Recognize workload and binding permissions as possible indirect privilege paths.
- Validate both permitted and denied requests for the exact identity and namespace.
:::

:::predict The staging RoleBinding names deploy-bot, but audit records show the production request identity is system:serviceaccount:prod:deploy-bot and a group claim includes release-operators. A ClusterRoleBinding grants that group update on Deployments. What explains production access?
The ClusterRoleBinding applies to the matching release-operators group, so the staging RoleBinding does not limit the separate production grant. Confirm the authenticated groups, then have the binding owner remove or narrow the unintended subject and verify effective access in both namespaces.
:::

```oca-lab
{
  "id": "cks-l-012-admin-branch",
  "type": "branch",
  "title": "Audit production RBAC scope",
  "prompt": "Use the supplied administrative evidence to select a scoped, supportable decision.",
  "start": "binding",
  "nodes": {
    "binding": {
      "prompt": "The production request identity includes release-operators, and a ClusterRoleBinding grants that group Deployment updates. What should the auditor do?",
      "choices": [
        {
          "label": "Delete the staging RoleBinding because it is the only binding already reviewed.",
          "verdict": "avoid",
          "outcome": "The production grant remains",
          "explain": "The evidence points to a separate cluster-wide grant. Removing staging access may break valid work without fixing production."
        },
        {
          "label": "Confirm the binding owner and group membership, narrow or remove the unintended production subject, then test staging allowed and production denied.",
          "next": "verify",
          "verdict": "best",
          "outcome": "The effective grant is addressed",
          "explain": "The matching group and ClusterRoleBinding explain production access. Validate both the intended and prohibited scopes."
        }
      ]
    },
    "verify": {
      "prompt": "After the change, staging updates succeed and production updates are denied. What belongs in the audit record?",
      "choices": [
        {
          "label": "Record identity claims, binding change, and paired positive and negative authorization results.",
          "verdict": "best",
          "outcome": "The boundary is evidenced",
          "explain": "The record ties the observed identity to the corrected grant and both scope outcomes."
        },
        {
          "label": "Record only that one production command failed.",
          "verdict": "avoid",
          "outcome": "The result cannot be reproduced",
          "explain": "A single failure lacks identity and request context. Preserve the binding and paired test evidence."
        }
      ]
    }
  }
}
```

## Summary

- Effective RBAC access comes from every applicable grant to the user and its groups.
- A binding's kind and namespace define the reach of namespaced permissions.
- ClusterRole rules may describe cluster-scoped resources, while bindings assign those rules.
- Workload creation and binding management can expose indirect privilege paths.
- Authorization checks verify a specific request, but grant tracing explains its source.
- Change reviews should test the intended access and the boundaries that must remain closed.
