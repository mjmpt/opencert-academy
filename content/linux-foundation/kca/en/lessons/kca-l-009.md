---
id: kca-l-009
exam: kca
objective_ids:
- kca-2.4
lang: en
title: Scope Kyverno controller permissions with RBAC
summary: Map controller service accounts to roles and bindings, then investigate permission failures without granting
  broad access.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/installation/customization/
  title: Configuring Kyverno
  checked: '2026-12-13'
  expect:
  - Role Based Access Controls
  - ServiceAccount
- url: https://kyverno.io/docs/installation/installation/
  title: Installation
  checked: '2026-12-13'
  expect:
  - One ServiceAccount per controller
  - Roles and Bindings
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public KCA domains and competencies; no outline revision date stated
---

:::brief Scenario
A regional healthcare platform adds a Kyverno policy that generates a ConfigMap for each new application namespace. Admission still succeeds, but the generated resources never appear, and the background controller logs authorization errors. The platform team must identify the controller identity and grant only the permissions needed for this function.
:::

## What you need to know

### Service accounts identify controllers

Kubernetes RBAC answers two separate questions: which identity is making a request, and which actions that identity may perform on which resources. A Kyverno controller runs as a Pod with a service account. The API server authenticates calls from that Pod as that service account. A Role or ClusterRole describes permissions, while a RoleBinding or ClusterRoleBinding attaches those permissions to a subject such as a service account.

Kyverno separates work among controllers. The admission controller handles webhook requests and policy evaluation. The background controller processes generation and mutation of existing resources. The reports controller handles policy reports, while the cleanup controller processes scheduled deletion and TTL cleanup. Installation creates separate service accounts so that each controller can be confined to its own responsibilities. Do not assume that a permission granted to one controller automatically applies to another.

### Namespaced and cluster-wide scope

A Role grants permissions within one namespace. A RoleBinding in that namespace grants a Role's permissions to its subjects there. A ClusterRole can describe permissions for namespaced resources or cluster-scoped resources. A RoleBinding can bind a ClusterRole within one namespace, limiting the grant to that namespace. A ClusterRoleBinding grants its ClusterRole across the cluster.

This distinction matters during troubleshooting. If generation targets ConfigMaps in application namespaces, first establish whether the controller needs to act in many namespaces and whether the relevant installation already includes the needed permissions. If a custom resource is cluster-scoped, a namespaced Role cannot authorize it. Conversely, a ClusterRoleBinding used to solve one namespace error may give much wider authority than required.

### Diagnose before changing permissions

An authorization failure typically identifies the verb, resource, namespace, and user or service-account identity. Read the full error. A denied `create` on `configmaps` differs from a denied `update` on a Kyverno custom resource. Confirm which controller emitted it, then inspect the Pod's service account and its bindings. The policy's desired behavior does not determine the identity that performs the API call. The relevant controller does.

Permission design should follow least privilege. Grant only the verbs the documented feature requires, only the resource types it needs, and the narrowest scope that supports the workload. Avoid wildcard verbs and resources as a quick fix. A wildcard can silently expand access when new API resources become available or when a controller gains new code paths.

### Comparison of RBAC objects

| Object | Permission scope | Binding effect | Appropriate use |
|---|---|---|---|
| Role | One namespace | None until bound | Namespace-local permissions |
| RoleBinding | One namespace | Grants a Role or ClusterRole in that namespace | Limit a reusable role to one namespace |
| ClusterRole | Cluster resources or reusable permission set | None until bound | Cluster objects or shared rules |
| ClusterRoleBinding | Cluster-wide | Grants a ClusterRole across the cluster | Access genuinely required across the cluster |

## How it works in practice

Start with the exact denied request, then inspect the controller Pod. The following commands are read-only checks; substitute the namespace and Pod name from the incident.

```sh
kubectl -n kyverno get pods
kubectl -n kyverno get pod <background-controller-pod> \
  -o jsonpath='{.spec.serviceAccountName}{"\\n"}'
kubectl -n kyverno get rolebindings,roles
kubectl get clusterrolebindings,clusterroles
```

List the controller's service account and find bindings whose subjects name it. A service account subject includes both `name` and `namespace`; a same-named account in another namespace is a different identity. Check the `roleRef` on each binding and inspect the referenced rules. Then compare those rules with the denied verb and resource. `kubectl auth can-i` can help confirm an authorization decision for a specified impersonated identity when your own account is allowed to impersonate it:

```sh
kubectl auth can-i create configmaps \
  --as=system:serviceaccount:kyverno:kyverno-background-controller \
  --namespace=apps
```

Use the actual service-account name in the cluster. Chart versions and customized values can change generated resource names. A positive result confirms the authorization check for that verb, resource, identity, and namespace. It does not confirm that the policy matches, the controller is healthy, or the generated object is valid.

For a controlled permission change, express the required rule through the chart values or supported installation customization rather than editing a generated object that a Helm reconciliation may overwrite. First review the installed chart's rendered RBAC and current release values. Make a narrow change in a test cluster, render or inspect the resulting resources, and verify the denied operation resolves. Then confirm unrelated identities did not gain access.

An operational record should capture the error, controller identity, object changed, scope, and verification command. It should also state why each requested verb is needed. If a permission must cover multiple namespaces, describe that boundary explicitly and monitor for future changes to the controller's required rules. Revisit temporary grants after the incident.

### Worked diagnosis

Suppose logs report that a request to create a ConfigMap in namespace `apps` was forbidden for the background controller service account. The team should not immediately bind `cluster-admin`. First it verifies the log came from the background controller, confirms that Pod's service account, and checks whether any RoleBinding or ClusterRoleBinding grants the required create action. If an applicable binding is absent, it reviews the installed chart configuration and the documented RBAC customization point. It then applies the smallest supported change and retests the exact request in a non-production namespace.

If the log instead reports that a PolicyReport update is forbidden, granting ConfigMap creation to the background controller would be irrelevant. Determine whether the report controller issued the request and investigate that controller's own identity and permissions. This avoids treating all Kyverno authorization failures as one generic installation problem.

:::predict In the `payments` namespace, a policy controller reports `forbidden` while reading Deployments. Evidence: the denied request names service account `kyverno-reports`; the RoleBinding in `payments` points to `kyverno-admission`; a similarly named ClusterRoleBinding exists but targets a different service account. Is the strongest explanation missing permissions, wrong identity binding, or an API outage?

The strongest explanation is an identity mismatch in the RoleBinding. The error names the requesting service account, while the namespaced binding grants its role to another account. The similarly named cluster binding does not help unless its subject exactly matches the requesting identity and its permissions cover the request. An API outage is a weaker explanation because the API returned an authorization denial for a specific authenticated principal. Confirm the full subject tuple, including namespace, in the binding and compare it with the denied request. Then inspect the referenced Role rules for the exact verb and resource. Do not respond by granting broad cluster permissions. Correct only the binding or role proven wrong, and retest the same read in the intended namespace.
:::

```oca-lab
{
  "id": "kca-009-decision",
  "type": "branch",
  "title": "Trace the denied identity",
  "prompt": "Use the denial and binding evidence to choose a least-privilege RBAC investigation.",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "Use the denial and binding evidence to choose a least-privilege RBAC investigation. Evidence: In the `payments` namespace, a policy controller reports `forbidden` while reading Deployments. Evidence: the denied request names service account `kyverno-reports`; the RoleBinding in `payments` points to `kyverno-admission`; a similarly named ClusterRoleBinding exists but targets a different service account. Is the strongest explanation missing permissions, wrong identity binding, or an API outage?",
      "choices": [
        {
          "label": "Grant the controller a broad ClusterRole and retry until the error disappears.",
          "verdict": "avoid",
          "outcome": "The cause is masked by excess privilege",
          "explain": "A broad grant can conceal an identity or namespaced binding error and expands access beyond the denied operation. Diagnose the exact subject and rule first."
        },
        {
          "label": "Compare the denied service account tuple with the RoleBinding subject, then inspect only the referenced Role rules for the denied verb and resource.",
          "next": "binding_check",
          "verdict": "best",
          "outcome": "The investigation follows the principal named by the API",
          "explain": "The denial identifies the requesting identity. Matching the complete subject and the narrow permission rules tests the evidence without granting unrelated access."
        }
      ]
    },
    "binding_check": {
      "prompt": "The subject and Role are now being checked. Which next action preserves least privilege?",
      "choices": [
        {
          "label": "Make the binding subject match the denied service account in `payments`, retain the narrow Role, and repeat the same read.",
          "verdict": "avoid",
          "outcome": "A change is made before the referenced Role rules are checked",
          "explain": "The subject mismatch is strong evidence, but first verify that the Role grants the specific denied request. Change only the proven defect and keep the test tied to that request."
        },
        {
          "label": "Check the Role rules for the exact denied verb and resource, then correct only the subject or rule that fails evidence review.",
          "verdict": "best",
          "outcome": "The repair is limited to the demonstrated authorization gap",
          "explain": "A binding can identify the right principal while its Role still lacks a required rule. Checking both links avoids a blind edit and preserves least privilege."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Granting permissions to the wrong service account.** Identify the controller from the failing operation and Pod first.
- **Binding a ClusterRole cluster-wide for a namespace problem.** A RoleBinding can scope a ClusterRole to one namespace.
- **Using `*` for verbs and resources.** Translate the observed operation into specific RBAC rules.
- **Editing generated objects directly.** Use the installation's supported configuration so upgrades retain the intent.
- **Treating `can-i` as an end-to-end policy test.** It checks authorization only, not policy matching or controller health.
- **Confusing authentication with authorization.** A recognized service-account identity can still lack permission.
:::

:::exam-lens Exam focus
- Identify the controller service account that makes an API request.
- Explain how Roles and bindings connect identities to permissions.
- Select namespaced or cluster-wide scope based on the resource and required reach.
- Troubleshoot a forbidden response using its verb, resource, namespace, and user.
:::

## Summary

- Kyverno uses separate controller service accounts to separate permissions.
- Roles define rules, and bindings grant those rules to service-account subjects.
- A RoleBinding scopes a grant to its namespace, including when it references a ClusterRole.
- A ClusterRoleBinding grants the referenced rules cluster-wide.
- Diagnose the exact identity and denied action before changing RBAC.
- Prefer narrow, supported configuration and verify the resulting access.
