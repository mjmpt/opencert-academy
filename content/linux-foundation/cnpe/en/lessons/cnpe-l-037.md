---
id: cnpe-l-037
exam: cnpe
objective_ids:
- cnpe-5.4
lang: en
title: Enforce platform rules with ValidatingAdmissionPolicy
summary: Model governance as CEL validation, then scope and activate it with an explicit binding.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/validating-admission-policy/
  title: Validating Admission Policy (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Validating admission policies use the Common Expression Language (CEL)
  - At least a ValidatingAdmissionPolicy and a corresponding ValidatingAdmissionPolicyBinding must be defined
- url: https://kubernetes.io/docs/reference/access-authn-authz/admission-controllers/
  title: Admission Controllers
  checked: '2026-12-13'
  expect:
  - Admission Controllers
  - Admission Controllers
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
A regional software company lets product teams create Deployments in shared clusters. An audit finds that one service requested 40 replicas and consumed the capacity reserved for other tenants. The platform team needs a cluster-side rule that rejects oversized requests, applies only to selected namespaces, and remains reviewable with ordinary Kubernetes manifests.
:::

## What you need to know

### Admission is a control point

The API server processes a write through authentication, authorization, admission, and persistence. Admission controllers inspect requests that change resource state. They can reject a request or, for mutating admission, adjust an object before validation completes. They do not replace authorization. RBAC answers whether an identity may perform an operation. Admission policy answers whether the proposed object satisfies additional governance rules.

This distinction helps assign responsibility. A developer might have permission to create Deployments in a development namespace, while admission limits replica counts or requires an approved label. A policy should not grant extra access, and an RBAC role should not be expected to validate every field in a submitted object. The controls work together: authorization limits who can submit a request, and admission checks what that request contains.

### Native validating policies

ValidatingAdmissionPolicy expresses validation as CEL expressions evaluated by the API server. A policy describes logic and match constraints. It can inspect the incoming object and request context. A policy may also declare a parameter kind so administrators can supply values through a parameter resource instead of embedding every threshold in the expression.

A ValidatingAdmissionPolicy does not govern requests by itself. A ValidatingAdmissionPolicyBinding connects a named policy to the resources and scope where it should apply. The binding also selects validation actions. Without a binding, the policy is only a definition. This separation is useful when one rule needs different scopes or parameter values in different environments. It also creates a review point: inspect policy logic and the binding that makes it active.

Kubernetes documents this feature as stable starting with v1.30. Check the cluster version and API availability before relying on it. A manifest that parses in a newer test cluster may fail on an older production control plane. Treat the cluster version as part of the platform contract and test policy manifests against each supported version.

### Expressions and enforcement

CEL rules return true when an object satisfies a condition. For example, `object.spec.replicas <= 5` permits a Deployment with no more than five replicas. The expression must account for the resource shape and optional fields. Accessing a field that may be absent can cause an evaluation error. CEL provides presence checks such as `has()` for safe optional access. Test both the intended value and absent or malformed cases.

The policy's failure behavior and the binding's validation action influence enforcement. A rule can be configured to deny a violation, warn, or audit, depending on supported actions and cluster version. Begin with warning or audit when discovering existing violations. A deny action can block a legitimate deployment if the rule is too broad or a field behaves differently than expected. After the team measures findings and fixes manifests, move to denial in a controlled rollout.

### Scope and parameters

Match constraints describe resource groups, versions, operations, and resource kinds. A binding can further scope policy with namespace or object selectors. Scope is a safety boundary, not just a convenience. A selector typo can make a policy cover every namespace or none. Namespaces can also be created or relabeled by principals with sufficient permissions, so protect the labels used as governance boundaries.

Parameters let platform operators separate policy logic from values. One shared rule might require a team label whose value ends in an approved domain. A parameter object can hold the permitted suffix for a particular binding. Parameter resources are ordinary API objects and need their own RBAC protections. If teams can modify the parameter that constrains them, they can weaken the rule without changing the policy itself.

### Choosing a policy mechanism

Use the native validating policy for straightforward validation that fits CEL and the cluster's supported API. Use a webhook or a purpose-built policy engine when the requirement needs external data, richer libraries, mutation workflows, cross-resource lookups, or a reusable policy language not available in CEL. A third-party engine adds a controller, deployment lifecycle, privileges, and failure modes. Assess that operational cost before adopting it for a rule the API server can enforce natively.

| Mechanism | Fits well when | Operational concern |
|---|---|---|
| ValidatingAdmissionPolicy | Validation is expressible in CEL and supported by the cluster | Version support, expression errors, binding scope |
| Validating webhook | A service must evaluate custom logic on admission | Availability, latency, certificates, failure policy |
| Policy engine controller | Teams need a broader policy language or reporting workflow | Extra components, upgrades, permissions, and drift |

## How it works in practice

The platform team first inventories current Deployment sizes. It runs a report or non-denying policy against a test namespace, then inspects violations before setting a limit. The following sample illustrates the relationship between the policy and its binding. The production version should use the exact API versions supported by the target cluster and should be tested there.

```yaml
apiVersion: admissionregistration.k8s.io/v1
kind: ValidatingAdmissionPolicy
metadata:
  name: deployment-replica-limit.platform.example
spec:
  failurePolicy: Fail
  matchConstraints:
    resourceRules:
    - apiGroups: ["apps"]
      apiVersions: ["v1"]
      operations: ["CREATE", "UPDATE"]
      resources: ["deployments"]
  validations:
  - expression: "object.spec.replicas <= 5"
    message: "Deployment replicas must not exceed five"
---
apiVersion: admissionregistration.k8s.io/v1
kind: ValidatingAdmissionPolicyBinding
metadata:
  name: deployment-replica-limit-team-namespaces
spec:
  policyName: deployment-replica-limit.platform.example
  validationActions: [Deny]
  matchResources:
    namespaceSelector:
      matchLabels:
        platform-policy: enforced
```

The policy declares a maximum and the binding activates it for namespaces labeled `platform-policy=enforced`. The team does not assume that applying the first manifest immediately gives a safe rollout. It validates the API schema, checks the policy status, and submits representative objects. It tests a Deployment at five replicas, one at six, an update that raises replicas from four to six, and a request outside the selected namespaces.

The workflow should keep policy and binding changes in version control. A reviewer checks the expression, resource match, message, action, and namespace selector as a unit. The pipeline can apply the objects to a disposable cluster and verify both accepted and rejected cases. A dry run is useful for API compatibility, but a test that actually submits fixtures is needed to prove the policy behaves as intended.

During rollout, the platform team can use warning or audit actions where supported to see what would violate the rule. It groups findings by namespace and service owner, then helps teams right-size their workloads. Once the error rate is understood, the binding changes to denial. Rollback instructions include removing or narrowing the binding, not deleting unrelated RBAC. The on-call team needs a documented break-glass path with limited membership and an audit record.

For every deployment incident, capture the rejected object, namespace, policy name, expression message, and change revision. This evidence distinguishes a policy rejection from a scheduling failure or quota exhaustion. It also helps the platform team refine the rule without weakening unrelated controls. Keep the error message actionable. A message that says which limit was exceeded is more useful than a generic denial.

### Diagnostic follow-up

A manifest with a prohibited hostPath is admitted, and the ValidatingAdmissionPolicy evaluation record reports a matching violation. The policy object exists, but that does not prove it blocks admission. Inspect the binding connecting the policy to requests, its validation actions, parameter reference if used, and resource match scope. If the current action is `Audit` or `Warn`, admission may be expected. Stage an enforcement change in a test namespace, check valid and invalid manifests, and confirm the binding target before broadening it. Keep the test artifact and decision record. Do not disable admission controls or apply an unreviewed cluster-wide rule.

:::predict A prohibited hostPath is admitted while evaluation reports a violation. Which objects and settings should be checked before concluding that policy is ineffective?
Inspect the policy binding, validation action, match scope, and referenced parameters. Audit or Warn can report without rejecting admission. Test intended enforcement in a controlled scope with valid and invalid requests.
:::

```oca-lab
{
  "id": "cnpe-l-037-first",
  "type": "branch",
  "title": "Move a validation rule into controlled enforcement",
  "prompt": "Use policy and binding evidence to choose a safe enforcement change.",
  "trademark": "Illustrative Kubernetes platform administration exercise based on public project documentation. OpenCert Academy is independent of the projects.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A hostPath Pod is admitted while evaluation reports a violation. What evidence matters first?",
      "choices": [
        {
          "label": "Inspect policy binding, validation action, match scope, and referenced parameters.",
          "verdict": "best",
          "outcome": "The review tests whether policy is attached and configured to reject.",
          "explain": "Audit or Warn can report without blocking admission.",
          "next": "second"
        },
        {
          "label": "Disable admission control and retry.",
          "verdict": "avoid",
          "outcome": "Protection is removed without diagnosing the decision.",
          "explain": "Inspect binding and action first."
        },
        {
          "label": "Assume the policy object alone enforces every request.",
          "verdict": "avoid",
          "outcome": "The binding and action may not reject admission.",
          "explain": "Check how the policy is attached and applied."
        }
      ]
    },
    "second": {
      "prompt": "The binding targets the test namespace and currently uses Audit. How should enforcement be validated?",
      "choices": [
        {
          "label": "Apply a reviewed enforcing action in test scope, test valid and prohibited manifests, and inspect decisions.",
          "verdict": "best",
          "outcome": "Rejection and valid admission are verified before broader rollout.",
          "explain": "Record policy and binding revisions, outcomes, and compatibility findings."
        },
        {
          "label": "Change every binding to cluster-wide enforcement immediately.",
          "verdict": "avoid",
          "outcome": "Impact expands before compatibility is known.",
          "explain": "Keep test scope until both cases are checked."
        },
        {
          "label": "Delete the policy because Audit did not reject.",
          "verdict": "avoid",
          "outcome": "Useful validation is discarded without testing enforcement.",
          "explain": "Use a reviewed test binding and observe its decision."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Creating a policy without a binding.** The policy definition alone has no effect. Review the binding name and scope in the same change.
- **Deploying denial before measuring violations.** Existing workloads may be blocked during routine updates. Start in a non-blocking mode and remediate known violations.
- **Using a broad resource match.** A selector that unintentionally covers critical namespaces can interrupt platform operations. Test included and excluded namespaces.
- **Ignoring optional fields.** CEL evaluation can fail when an expression assumes a field exists. Add presence checks and test absent values.
- **Allowing tenants to edit parameters or selector labels.** Protect the governance inputs with RBAC and ownership controls.
- **Assuming policy replaces RBAC.** A valid object from an unauthorized identity must still be rejected by authorization.
:::

:::exam-lens Exam focus
- Distinguish authorization decisions from admission validation.
- Identify the roles of a ValidatingAdmissionPolicy and its binding.
- Read CEL validation logic and determine which objects it accepts.
- Evaluate resource rules, selectors, and validation actions as a combined scope.
- Choose native policy, webhook, or controller-based enforcement based on the requirement and operational cost.
:::

## Summary

- Admission inspects API requests that modify resource state.
- ValidatingAdmissionPolicy uses CEL to define object checks.
- A binding is required to activate the policy and define its scope and actions.
- Parameters and namespace labels are governance inputs that need access controls.
- Test policy behavior against supported cluster versions before enforcing denial.
- Use audit evidence and measured rollout findings to refine platform rules.
