---
id: kca-l-027
exam: kca
objective_ids:
- kca-6.2
lang: en
title: Scope PolicyExceptions to a documented need
summary: Enable, scope, and review a PolicyException without weakening the underlying policy for other workloads.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/guides/exceptions/
  title: Policy Exceptions
  checked: '2026-12-13'
  expect:
  - PolicyExceptions are disabled by default
  - A PolicyException is a Namespaced Custom Resource
- url: https://kyverno.io/docs/policy-types/overview/
  title: Policy Types Overview
  checked: '2026-12-13'
  expect:
  - Exempt resources from policies using CEL match conditions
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
A regional hospital runs a cluster policy that requires every production Deployment to carry an approved release label. During a vendor outage, the integration team must restart one legacy adapter whose manifest is maintained by the vendor. The policy owner accepts a temporary exception for that specific Deployment, but the security lead requires the normal rule to remain in force for every other workload and wants a clear expiry review.
:::

## What you need to know

### Purpose and boundary

A Kyverno PolicyException is a namespaced custom resource that lets a selected resource pass a selected policy and rule combination. It separates an exception decision from the policy definition. That separation helps when a platform team owns policies and application teams own workload changes. The exception does not edit the policy, change its match logic, or grant a general permission to ignore policy. Its practical effect depends on its policy reference and resource match conditions.

The current CEL based PolicyException uses the `policies.kyverno.io` API group and supports policy types such as `ValidatingPolicy` and `ImageValidatingPolicy`. A policy reference identifies the policy name and kind. CEL match conditions choose the resource. If the condition matches, the referenced rule is skipped and recorded accordingly in PolicyReports. Optional CEL validations can act as compensating controls. For example, an exception can require a replacement label or a restricted service account before granting the bypass.

PolicyExceptions are disabled by default. An administrator must enable the feature with the `enablePolicyException` flag and specify the namespaces where exceptions may be used through `exceptionNamespace`. Enabling the feature cluster-wide without deciding who can create exceptions is an incomplete control. Kubernetes RBAC should limit creation and modification to an accountable role, and reviewers should inspect both the exception and the referenced policy.

### Scope, lifecycle, and reporting

An exception should be as narrow as the approved operational need. Match one resource by kind, namespace, and stable identity where possible. Avoid broad label selectors if teams can freely add the selected label. Confirm that the exception references the intended policy kind and name. An exception for the wrong policy can look valid in YAML while having no effect on the failed rule.

PolicyException resources do not inherently provide an approval workflow or automatic expiry. The cluster owner should record the reason, approver, ticket, owner, and review date in metadata or the organization’s change system. Kubernetes supports deletion or update through normal resource management; teams can automate expiry separately. Treat an exception without an owner or review date as a security finding.

PolicyReports help establish what happened to a resource. A matching exception can result in a `skip` result. A report is a current-state view, not a durable audit log. When the resource is deleted, its report is removed. Preserve change records in the organization’s audit system if historical evidence is required. Admission events and metrics may help investigate blocked requests, but neither substitutes for reviewing the exception’s scope.

### Legacy policies and CEL policy exceptions

Kyverno documentation describes policy exceptions for CEL policy types and references older policy APIs through version-specific documentation. Do not copy a manifest from an old release or policy family into a current cluster without checking the active version selector. The API group, fields, and supported policy kinds matter. Read the CRD schema installed in the target cluster and the documentation for that deployed Kyverno version before authoring an exception.

An exception is also different from excluding a resource directly in a policy rule. Rule-level exclusions are appropriate when the policy author intends a stable part of the rule’s design. A separate PolicyException is useful when an operational exception must be administered independently. Use the approach that makes ownership and review clearer, while preserving narrow matching and compensating controls.

## How it works in practice

The platform team first confirms the Kyverno version, the CEL policy API, and the feature flags in the Helm values used for the cluster. In this example, the team enables exceptions only in the `policy-exceptions` namespace, which already has restricted RBAC. The actual flag configuration is version-sensitive, so the operator follows the deployed version’s Container Flags documentation rather than assuming a chart value from another release.

The policy owner identifies the exact Deployment and its rule. A representative exception has this shape:

```yaml
apiVersion: policies.kyverno.io/v1
kind: PolicyException
metadata:
  name: vendor-adapter-release-window
  namespace: policy-exceptions
  labels:
    change.example.org/ticket: CHG-4821
spec:
  policyRefs:
    - name: require-release-label
      kind: ValidatingPolicy
  matchConditions:
    - name: exact-adapter
      expression: >-
        object.kind == 'Deployment' &&
        object.metadata.namespace == 'integration' &&
        object.metadata.name == 'vendor-adapter'
```

This is an instructional shape, not a drop-in object for every policy version. Validate the installed CRD fields and the selected policy type before applying it. The team checks the namespace allowlist and RBAC, then reviews the rendered manifest with its change record. It applies the exception through the usual controlled deployment path and immediately tests both sides of the boundary: the named adapter follows the intended exception behavior, while a different Deployment that violates the rule is still denied or reported according to the policy’s configured action.

The operator then inspects the reports and admission result. A `skip` result for the adapter is expected when the exception matches. A `fail` result on another resource remains actionable. If no result changes, investigate whether the feature is enabled, whether the namespace is allowed, and whether the policy reference and match condition correspond to the incoming resource. Do not broaden the selector merely to make the test pass.

At the end of the change window, the service owner confirms whether the vendor has supplied a corrected manifest. The approver removes the exception through the reviewed configuration repository, then observes the next evaluation. A cleanup ticket alone is not enforcement; the exception must actually be deleted or narrowed. If the condition remains necessary, record a new approval and review date rather than letting an emergency bypass become permanent by neglect.

## Comparison

| Mechanism | Where the exclusion is expressed | Suitable situation | Main review question |
|---|---|---|---|
| Policy rule exclusion | In the policy rule itself | Stable policy design owned by the policy author | Is the exclusion intentionally part of policy behavior? |
| PolicyException | Separate namespaced resource referencing policy and rule | Operational bypass managed by a different team | Is the match narrow, approved, and reviewable? |
| PolicyReport result | Generated observation, not an exclusion control | Confirming evaluation outcomes | Does the report represent a skip, failure, or another result? |

:::predict A PolicyException is intended for Deployment `adapter-v1` in namespace `integration` and policy `release-labels`. The live exception instead matches every Deployment in that namespace; its owner field is empty and the adapter outage ticket is closed. The policy remains active for other namespaces. What must be resolved before treating this as an approved exception?
The resource match is broader than the stated need, and the closed ticket plus missing owner leaves no accountable review. Verify the policy reference and exception namespace, narrow the CEL match to the intended resource identity, and confirm the compensating validation if one is required. Ask the designated policy owner to confirm the operational need and record the reason, approver, owner, and review date in the approved change record. Recheck PolicyReports to confirm only the intended resource is skipped. Do not accept the namespace-wide bypass on the strength of the original narrow request.
:::

:::warning Common pitfalls
- Creating an exception before enabling the feature. Confirm both the enable flag and permitted namespaces.
- Allowing every application namespace to create exceptions. Restrict create and update permissions with Kubernetes RBAC.
- Matching a whole namespace when only one workload needs relief. Start with exact resource identity and test a neighboring resource.
- Referencing a policy name but not confirming its kind or rule. Compare the reference with the installed policy object.
- Treating `skip` as proof of approval. A skip reports evaluation behavior; approval and rationale belong in controlled records.
- Assuming the exception expires automatically. Assign an owner and review date, then remove or renew it through change control.
:::

:::exam-lens Exam focus
- Explain why PolicyException separates selected bypasses from policy authoring.
- Identify the namespace and policy reference as part of exception scope.
- Recognize the feature must be enabled and the allowed namespaces specified.
- Interpret a matching exception as a skipped policy evaluation in reports.
- Choose narrow conditions and independent access controls for safe administration.
:::

## Summary

- A PolicyException bypasses a referenced policy and rule for resources matching its conditions.
- Current CEL based exceptions use the `policies.kyverno.io` API group.
- The feature is disabled by default and requires an exception namespace configuration.
- Keep scope narrow and restrict exception writers with RBAC.
- Reports show current evaluation state, while approval history needs a durable change record.
- Review and remove temporary exceptions when their operational need ends.
