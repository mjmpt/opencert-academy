---
id: cnpe-l-033
exam: cnpe
objective_ids:
- cnpe-5.2
lang: en
title: Scope Kubernetes RBAC by resource and namespace
summary: Design roles and bindings that give platform operators only the Kubernetes permissions and scope their
  work requires.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/rbac/
  title: Using RBAC Authorization
  checked: '2026-12-13'
  expect:
  - A Role always sets permissions within a particular namespace
  - A RoleBinding grants permissions within a specific namespace
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: Role Based Access Control Good Practices
  checked: '2026-12-13'
  expect:
  - Ideally, minimal RBAC rights should be assigned to users and service accounts
  - Avoid providing wildcard permissions when possible
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPE curriculum, unversioned
---

:::brief Scenario
A platform team supports twelve product namespaces in a Kubernetes cluster. Application operators need to inspect pod health and restart Deployments during an incident, but they must not read Secrets or alter cluster-wide networking. A support engineer has proposed binding the built-in `cluster-admin` role to the group for convenience. You need a repeatable access design that meets the ticket while keeping the blast radius small.
:::

## What you need to know

### Rules describe permissions, bindings grant them

Kubernetes RBAC separates a permission set from the identities that receive it. A `Role` or `ClusterRole` contains rules. A rule identifies API groups, resources, and verbs. A binding names subjects such as users, groups, or ServiceAccounts and points to a role. This separation lets a platform team reuse a reviewed permission set while choosing exactly which identities and namespaces receive it.

RBAC permissions are additive. A rule grants allowed actions, and the RBAC model does not add a deny rule that cancels a grant from another binding. That means reviewing one Role is not enough. An identity may gain extra access through other group memberships, direct bindings, or workload identity bindings. Access reviews must inspect the full set of applicable grants.

For the incident support task, identify API resources and verbs precisely. Reading Pods usually requires `get`, `list`, and `watch`; a user investigating an event stream may need `get` on events. Restarting a Deployment commonly requires permission to update or patch the Deployment's pod template, depending on the operation used. Do not assume that `pods/delete` is a safe substitute for restarting a Deployment. Deleting a Pod bypasses the intended controller workflow and can affect a workload in ways the ticket did not request.

### Role scope and binding scope are separate decisions

A `Role` is namespaced. Its rules apply to namespaced resources in the namespace where the Role exists. A `ClusterRole` is not namespaced. It can describe permissions for cluster-scoped resources, non-resource endpoints, or namespaced resources. A ClusterRole can also be reused in namespaces through separate RoleBindings.

A RoleBinding grants permissions in the namespace named in that binding. It can refer to a Role in the same namespace or to a ClusterRole. When it references a ClusterRole, the granted access remains limited to the RoleBinding's namespace. A ClusterRoleBinding grants its referenced permissions cluster-wide. Therefore, the string `ClusterRole` by itself does not mean that every subject receives cluster-wide access. The binding kind and namespace determine where the permission applies.

This distinction is useful for standardized platform roles. A team can define one ClusterRole called `workload-support` with a narrow set of namespaced permissions, then create a RoleBinding to that ClusterRole in each product namespace. The role rules stay consistent while access is scoped independently. If one tenant needs access removed, remove or change that namespace's binding without changing the others.

| RBAC object | Namespaced? | What it defines or grants | Common platform use |
|---|---|---|---|
| Role | Yes | Rules for namespaced resources | A permission set unique to one namespace |
| ClusterRole | No | Rules for namespaced or cluster-scoped resources | Reusable permission template or cluster-scope access |
| RoleBinding | Yes | Grants a Role or ClusterRole in one namespace | Give a support group access to one tenant |
| ClusterRoleBinding | No | Grants a ClusterRole across the cluster | Cluster-wide read access when genuinely required |

### Narrow rules reduce accidental access

Avoid wildcards for API groups, resources, or verbs where you can enumerate the intended permissions. Kubernetes is extensible. A wildcard can apply to resource types added to the cluster later, including resources installed by a future operator. That makes a broad rule grow in effect even if nobody edits the RBAC object.

Avoid granting access to Secrets unless the task needs the data. A principal that can read a Secret can often obtain credentials that reach systems outside Kubernetes. Similarly, permission to create or update workloads can become a route to more access if a user can run a Pod with a privileged identity or mount sensitive data. Namespace boundaries help organize tenants, but they should not replace careful permission design and workload admission controls.

Use `resourceNames` only when its semantics fit the requested verbs. It can constrain many named-object operations, but list and watch requests require a matching field selector to be meaningfully restricted. A rule granting `list` on every Pod is not made object-specific merely because a `resourceNames` field was added without an appropriate request selector. Verify the actual command used by operators before claiming the rule is narrow.

### Human identities and workload identities differ

Human users are normally represented through the cluster's authentication integration. Workloads use ServiceAccounts as Kubernetes identities. A Pod's service account is not a Unix user inside its container. It is the identity presented to the Kubernetes API when the workload makes authenticated API requests.

The `default` ServiceAccount exists in every namespace, and Pods without another identity assigned use that namespace's default account. This is not a reason to grant broad permissions to `default`. Give a controller or platform component a dedicated ServiceAccount, bind only its required permissions, and keep unrelated workloads from sharing it. A compromised workload then has a smaller set of API actions available through its identity.

## How it works in practice

A platform engineer reviews a request for read-only support in the `payments` namespace. The support group needs to inspect Pods and Deployments. A separate change ticket may authorize controlled Deployment changes. The example begins with a read-only role and a namespace-scoped binding. It does not grant Secret access or permissions on nodes.

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: workload-inspector
  namespace: payments
rules:
- apiGroups: [""]
  resources: ["pods"]
  verbs: ["get", "list", "watch"]
- apiGroups: ["apps"]
  resources: ["deployments"]
  verbs: ["get", "list", "watch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: payments-workload-inspectors
  namespace: payments
subjects:
- kind: Group
  name: payments-support
  apiGroup: rbac.authorization.k8s.io
roleRef:
  kind: Role
  name: workload-inspector
  apiGroup: rbac.authorization.k8s.io
```

First validate the manifest and confirm that the active context points at the intended cluster. Apply it through the team's change process. Then inspect the binding and test the identity's effective access. `kubectl auth can-i` is a useful authorization check, but it does not replace checking the exact kubeconfig identity and reviewing other bindings.

```sh
kubectl config current-context
kubectl apply --dry-run=server -f workload-inspector.yaml
kubectl apply -f workload-inspector.yaml
kubectl get role,rolebinding -n payments
kubectl auth can-i list pods -n payments --as=engineer@example.net
kubectl auth can-i get secrets -n payments --as=engineer@example.net
kubectl auth can-i list nodes --as=engineer@example.net
```

The desired result is `yes` for listing Pods and `no` for reading Secrets or listing Nodes, assuming the impersonated identity and cluster authentication are configured for that check. If the result is unexpectedly broader, inspect group membership and every RoleBinding and ClusterRoleBinding that names the user or one of its groups. If an operator needs Deployment updates, create a separately reviewed role or extend the role with the exact verbs and resource scope. Record the reason and test the resulting access before closing the ticket.

For repeated tenant access, define a ClusterRole with the same narrow namespaced-resource rules, then create one RoleBinding in each approved namespace. This reduces rule drift. Do not replace those individual bindings with a ClusterRoleBinding unless the request explicitly requires access across namespaces. A cluster-wide binding would widen the scope for all named subjects at once.

### Diagnostic follow-up

A support engineer can list Pods in every namespace, although the reviewed `workload-inspector` Role exists only in `payments`. That Role's rules are narrow, and its RoleBinding names the support group in `payments`. Inspect every ClusterRoleBinding and the engineer's effective group membership, then trace each matching binding to its role rules. Do not edit the payments Role to remove a permission it never granted. If a ClusterRoleBinding grants broad access, replace it through a reviewed change with namespace-specific RoleBindings where the support task requires them. Confirm expected access in `payments` and denial in a second namespace using the actual identity. Preserve any independently required cluster-scoped access as a separate justified grant.

:::predict A support identity can list Pods in several namespaces, but the inspected RoleBinding exists only in `payments`. What should be examined before editing that Role?
Review group membership and all matching RoleBindings and ClusterRoleBindings, then follow each binding to its rules. A RoleBinding in one namespace cannot explain access elsewhere. Verify access in approved and unapproved namespaces after the scoped correction.
:::

```oca-lab
{
  "id": "cnpe-l-033-first",
  "type": "branch",
  "title": "Find and correct an RBAC scope leak",
  "prompt": "Use effective access evidence to locate the grant, then make the smallest reviewed correction.",
  "trademark": "Illustrative Kubernetes platform administration exercise based on public project documentation. OpenCert Academy is independent of the projects.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The support group can list Pods in several namespaces. Its payments Role is narrow. What should be inspected?",
      "choices": [
        {
          "label": "Inspect matching ClusterRoleBindings, RoleBindings, group membership, and referenced rules.",
          "verdict": "best",
          "outcome": "The reviewer traces every path that grants the observed access.",
          "explain": "A payments RoleBinding cannot explain access elsewhere.",
          "next": "second"
        },
        {
          "label": "Add a deny rule for every other namespace.",
          "verdict": "avoid",
          "outcome": "RBAC has no deny rule to cancel another grant.",
          "explain": "Trace the additive grants instead."
        },
        {
          "label": "Replace the Role with wildcard permissions.",
          "verdict": "avoid",
          "outcome": "The local grant expands and hides the source.",
          "explain": "Keep the narrow Role while locating the broader binding."
        }
      ]
    },
    "second": {
      "prompt": "A ClusterRoleBinding gives the group namespaced Pod permissions cluster-wide, but only three named namespaces are approved. What is the smallest correction?",
      "choices": [
        {
          "label": "Remove the broad binding through change control and create namespace RoleBindings only in the three approved namespaces.",
          "verdict": "best",
          "outcome": "Access remains limited to explicit approved namespaces.",
          "explain": "Test access in approved namespaces and denial in an unapproved namespace."
        },
        {
          "label": "Keep the binding and document that the group should avoid other namespaces.",
          "verdict": "avoid",
          "outcome": "Documentation does not narrow effective access.",
          "explain": "Correct the binding and verify the grant."
        },
        {
          "label": "Delete the ClusterRole without checking its other consumers.",
          "verdict": "avoid",
          "outcome": "Unrelated access can break without fixing scope safely.",
          "explain": "Trace consumers and make a scoped approved change."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a ClusterRole as automatically cluster-wide access.** The ClusterRole is a reusable rule set. A RoleBinding can grant it only in its own namespace.
- **Using ClusterRoleBinding for convenience.** This expands the grant across the cluster. Use a RoleBinding for each namespace when tenant scope is intended.
- **Granting `*` across resources and verbs.** Future API types can inherit wildcard access. Enumerate what the operator needs.
- **Assuming RBAC has deny rules.** Grants are additive. Remove or narrow every path that contributes excessive permission.
- **Granting Secret read to make troubleshooting easier.** Secret contents can expose external credentials. Provide a safer diagnostic path when possible.
- **Testing the wrong identity or context.** Verify the current cluster and the principal being impersonated before interpreting `can-i` output.
:::

:::exam-lens Exam focus
- Distinguish a Role's namespace from a ClusterRole's cluster-scoped definition.
- Determine whether a binding grants access in one namespace or cluster-wide.
- Select API groups, resources, and verbs that match an administrative task.
- Recognize why additive permissions and wildcard rules complicate access reviews.
- Limit human and workload subjects to the permissions required for their operation.
:::

## Summary

- Roles contain rules; bindings attach those rules to subjects.
- RoleBindings grant within one namespace, even when they reference a ClusterRole.
- ClusterRoleBindings grant their ClusterRole permissions cluster-wide.
- RBAC grants are additive, so review all applicable bindings.
- Narrow resources and verbs reduce exposure as clusters gain APIs.
- ServiceAccounts should be dedicated to workloads with distinct access needs.
