---
id: kcsa-l-039
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-5.7
lang: en
title: Admission policy as a platform guardrail
summary: Choose and safely roll out admission controls that validate Kubernetes API
  requests before objects are stored.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/validating-admission-policy/
  title: Validating Admission Policy (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Validation failure is reported to the request client as a warning
- url: https://kubernetes.io/docs/concepts/cluster-administration/admission-webhooks-good-practices/
  title: Admission Webhook Good Practices (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Admission control occurs when any create, update, or delete request is sent to
    the Kubernetes API
  - The Kubernetes project recommends that you use CEL-based admission control when
    possible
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
A regional healthcare software team allows each product group to create Deployments. An internal review finds workloads requesting hundreds of replicas and inconsistent owner labels. The platform lead wants requests checked at the API boundary, with a staged rollout that does not unexpectedly stop production deployments.
:::

## What you need to know

### Admission is an API request checkpoint

Authentication establishes who made a request, and authorization decides whether that identity may perform the requested operation. Admission runs after those checks and before the API server persists an object. It can inspect or change a matching create, update, or delete request. Admission is therefore useful for enforcing rules about object content, but it does not replace identity controls or runtime detection.

Mutating controls can add or adjust fields. Validating controls accept or reject a request based on the resulting object. A mutation might add a default label, while a validation can require that the label is present and well formed. Separating the two ideas helps explain why a policy that merely rejects a missing field does not populate it for a user.

Admission control is on the control-plane request path. A rule that is too broad or a webhook that is unavailable can affect ordinary deployments. Scope policies to the relevant resource types and namespaces. Include a way to test changes before enforcing them broadly, and coordinate policy ownership with application teams.

### Native policies and webhooks

Kubernetes ValidatingAdmissionPolicy uses CEL expressions evaluated in-process. Its policy object describes validation logic. A binding connects that policy to a scope and specifies enforcement actions. Optional parameter resources let operators reuse logic with different values, such as a different replica ceiling per environment. A policy without a binding has no effect. If a policy uses parameters, confirm that parameter kinds and referenced objects exist and are readable where required.

Webhooks call a separately operated service. They can support complex validation or mutation logic and integrate with external systems, but add network, availability, certificate, latency, and upgrade concerns. Kubernetes recommends CEL-based admission where it can express the rule, avoiding an extra server for straightforward checks. A webhook remains reasonable when the rule needs capabilities that native expressions do not provide.

The mechanisms serve different purposes. Do not select one solely because a policy engine is already installed. First state the invariant, identify the resources and operations it concerns, then choose the least operationally complex mechanism that can correctly express it.

| Mechanism | Request behavior | Good fit | Operational concern |
|---|---|---|---|
| ValidatingAdmissionPolicy | CEL evaluates a request in the control plane | Declarative checks over object fields | Policy and binding must both be configured |
| Validating webhook | Calls an external service to evaluate a request | Complex or externally informed validation | Service availability and request latency |
| Mutating webhook or policy | Changes selected fields before validation | Defaults or controlled normalization | Mutations can conflict or be overwritten |
| RBAC | Allows or denies an identity's API operation | Who may create or change an object | Does not validate the contents of an allowed object |

### Enforcement and failure behavior

For ValidatingAdmissionPolicy, the binding's validation actions determine what happens when an expression fails. Deny rejects the request. Warn reports a warning to the client. Audit records the failure in the API audit event. These modes support a staged rollout: gather evidence with warnings or audit, fix incompatible workloads, then move to denial for the intended scope.

The policy's failurePolicy addresses evaluation errors and misconfiguration. `Fail` rejects a request when policy evaluation errors; `Ignore` allows processing to continue in that error case. This is separate from the binding action used when a validation expression evaluates to false. Treat both as deliberate availability decisions. A security-sensitive rule might need strict behavior, while an early rollout may require observation first. Test the actual combinations in a nonproduction cluster.

For a webhook, the configuration has its own `failurePolicy`, timeout, matching rules, and service endpoint. A fail-closed webhook can block matching writes if its service is down. A fail-open configuration can preserve API availability but permit requests the webhook could not inspect. Scope, monitoring, replicas, and recovery procedures matter as much as the rule itself.

## How it works in practice

The platform team starts with a narrow invariant: Deployments in namespaces labeled `environment: production` must request no more than 20 replicas. It first deploys a policy and a binding that produce warnings. The example uses an explicit resource rule and leaves parameterization out because the threshold is fixed.

```yaml
apiVersion: admissionregistration.k8s.io/v1
kind: ValidatingAdmissionPolicy
metadata:
  name: production-replica-ceiling.example.com
spec:
  failurePolicy: Fail
  matchConstraints:
    resourceRules:
      - apiGroups: ["apps"]
        apiVersions: ["v1"]
        operations: ["CREATE", "UPDATE"]
        resources: ["deployments"]
  validations:
    - expression: "object.spec.replicas <= 20"
      message: "production Deployments may request at most 20 replicas"
---
apiVersion: admissionregistration.k8s.io/v1
kind: ValidatingAdmissionPolicyBinding
metadata:
  name: production-replica-ceiling
spec:
  policyName: production-replica-ceiling.example.com
  validationActions: [Warn, Audit]
  matchResources:
    namespaceSelector:
      matchLabels:
        environment: production
```

Before applying, the operator confirms the cluster supports the stable API and that the namespace labels match the intended production set. They save the manifest in reviewed configuration and apply it through the normal change process. Then they inspect policy and binding status and test both an allowed Deployment and one that exceeds the limit in a disposable production-labeled test namespace. A server-side dry run can show admission feedback, but the team also checks audit events and client warnings because these provide evidence about real requests.

The next step is a usage review. Warnings reveal existing workloads that need an approved exception or a capacity plan. The team does not automatically raise the ceiling to silence warnings. It confirms the operational reason, changes the workload or policy scope, and documents the decision. After owners sign off, a later change moves the binding action to `Deny`. A rollback plan removes or revises the binding if legitimate deployment traffic is blocked.

The CEL expression assumes `spec.replicas` is present in the evaluated object as expected for this resource. The operator validates syntax and behavior against the target cluster version. For a varying threshold, parameters can separate reusable logic from environment-specific values, but introduce another resource and authorization relationship to verify. Simplicity is a security property when it makes policy behavior easier to review.

For a webhook alternative, the team would check existing configurations, service endpoints, certificates, selectors, timeouts, failure behavior, and health monitoring. Kubernetes documentation provides commands to enumerate mutating and validating webhook configurations. Every change should test both the allowed and rejected cases, upgrades, and service interruption behavior. The final control should be owned like other production dependencies, with alerts and a rollback path.

### The rejected Pod specification

A deployment update is rejected by admission. The response names `spec.containers[0].securityContext.privileged` and the policy requires the field to be false. The submitting identity is authenticated and authorized to update Deployments. The application owner points out that the prior version ran, and suspects a temporary API outage. The API response is a policy rejection before persistence, not evidence of an outage. Compare the submitted rendered object with the last accepted object, remove the unnecessary privileged setting, and resubmit through the normal pipeline. Keep the admission rule enabled. If the workload genuinely requires an exception, document its scope and approval rather than weakening the rule for the namespace.

:::predict Why was the update rejected, and what should the engineer change before resubmitting?
Admission rejected the submitted object because its privileged field violates the stated policy. Authentication and authorization succeeded, and the response names the field. Remove the unnecessary setting from the rendered workload and resubmit; do not disable the policy.
:::

```oca-lab
{
  "id": "kubernetes-kcsa-l-039-admission-rejection-branch",
  "type": "branch",
  "title": "Correct the rejected workload update",
  "prompt": "Read the admission response and rendered object before resubmission.",
  "start": "response",
  "nodes": {
    "response": {
      "prompt": "Admission names the privileged field as violating policy. Authentication and authorization succeeded. What action?",
      "choices": [
        {
          "label": "Remove the unnecessary privileged setting from the rendered Deployment and resubmit normally.",
          "next": "followup",
          "verdict": "best",
          "outcome": "The rejected field is corrected",
          "explain": "The response identifies a policy violation before persistence. Correct that field and retain enforcement."
        },
        {
          "label": "Disable the namespace policy so this request passes.",
          "verdict": "avoid",
          "outcome": "Enforcement is weakened broadly",
          "explain": "The response identifies a field violation, not policy service failure."
        }
      ]
    },
    "followup": {
      "prompt": "The corrected object is accepted. What closes the change record?",
      "choices": [
        {
          "label": "Keep only the success message and delete the rejection.",
          "verdict": "avoid",
          "outcome": "Decision evidence is lost",
          "explain": "The rejection documents how enforcement led to correction."
        },
        {
          "label": "Retain rejection, corrected object, policy version, submitting identity, and accepted result under normal retention rules.",
          "verdict": "best",
          "outcome": "The decision is traceable",
          "explain": "The evidence connects initial decision, remediation, policy, actor, and final outcome."
        }
      ]
    }
  },
  "trademark": "Illustrative Kubernetes admission policy exercise. Kubernetes is a registered trademark of The Linux Foundation."
}
```

:::warning Common pitfalls
- **Creating only the policy object.** A ValidatingAdmissionPolicy needs a corresponding binding before it affects requests.
- **Confusing a failed expression with an evaluation error.** Binding validation actions govern failed checks; policy failurePolicy governs evaluation failures.
- **Enforcing a broad rule immediately.** Start with a defined scope and gather warnings or audit evidence before denial.
- **Using a webhook for a simple field rule without need.** A remote service adds availability and latency dependencies that CEL may avoid.
- **Assuming admission replaces RBAC.** Admission evaluates object content; RBAC controls which identities may call API operations.
- **Ignoring namespace selection.** Verify labels and selector behavior so the binding reaches exactly the intended workloads.
:::

:::exam-lens Exam focus
- Place admission after authentication and authorization and before persistence.
- Distinguish mutation from validation and identity authorization.
- Explain the roles of a ValidatingAdmissionPolicy, its binding, and optional parameters.
- Compare in-process CEL policy with an external admission webhook.
- Choose warning, audit, denial, and failure behavior with availability and enforcement goals in mind.
:::

## Summary

- Admission checks matching API requests before the API server stores objects.
- Native CEL policies can validate objects without operating a separate webhook server.
- A binding supplies scope and validation actions, so a policy alone does not enforce a rule.
- Failure behavior must be chosen and tested as an availability and security decision.
- Stage enforcement, inspect real request evidence, and provide a rollback path.
