---
id: cnpa-l-011
exam: cnpa
objective_ids:
- cnpa-2.3
lang: en
title: Policy engines at the Kubernetes API boundary
summary: Compare admission policy mechanisms and apply a staged governance rule.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/policy/
  title: Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Validating admission policies allow configurable validation checks
  - can be used to block, audit, and warn users
- url: https://kubernetes.io/docs/concepts/security/rbac-good-practices/
  title: Role Based Access Control Good Practices (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Only permissions explicitly required for their operation should be used
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPA curriculum, unversioned
---

:::brief Scenario
A regional payments company has several product teams deploying Pods into shared clusters. An audit finds mutable `latest` image tags and privileged containers in ordinary application namespaces. The platform team needs a consistent admission control, while preserving a documented path for a small number of infrastructure workloads.
:::

## What you need to know

### Where policy is evaluated

Kubernetes policy can be expressed in different layers. API objects such as NetworkPolicy constrain traffic, while ResourceQuota limits consumption in a namespace. Admission control evaluates API requests as they pass through the API server. It can reject a request, change it, or report a policy result, depending on the mechanism and configuration. This boundary is useful because a request from kubectl, a controller, or a delivery system reaches the same API.

A validating policy checks whether an object meets a rule. Kubernetes ValidatingAdmissionPolicy uses CEL expressions for configurable validation. A rule can check an image field and reject an object tagged `latest`, or it can audit or warn while the organization measures compatibility. A mutating control changes an object before it is stored. Mutation may supply a default, but it can hide a caller's omission. Validation is preferable when the caller must deliberately choose an approved value.

### Built in and dynamic engines

A built-in admission controller runs as part of the API server. A ValidatingAdmissionPolicy provides native CEL validation without operating a separate webhook service. Dynamic admission controllers run as external applications and register webhook endpoints. They support complex checks, including checks that need related cluster objects or external data, such as consulting an image registry for signatures. That extra reach adds dependencies: availability, latency, certificate rotation, and failure behavior need operational ownership.

An engine is only one part of governance. Teams still need a clear policy owner, an exception process, and tests against representative manifests. Policy scope matters. A cluster-wide prohibition can affect system components or a migration namespace. Use namespaces and labels deliberately, and keep the rule narrow enough to explain. RBAC answers who may submit a request; admission policy answers whether the submitted object satisfies constraints. Neither replaces the other.

### Enforcement and feedback

A policy can block, audit, or warn. Blocking gives immediate enforcement but can interrupt deployment if rollout was not tested. Audit and warning modes help discover violations while preserving service, but they do not prevent the object from being admitted. Treat rollout as a sequence: inventory current objects, test the rule, observe warnings, fix templates, then enforce. Record the policy version alongside the deployment so an incident responder can distinguish an application failure from a newly activated rule.

| Mechanism | Strength | Operational consideration |
|---|---|---|
| ValidatingAdmissionPolicy | Native CEL checks at API admission | Keep expressions understandable and test scope |
| Mutating admission control | Applies defaults or transformations | Review the resulting object, not just submitted YAML |
| Dynamic webhook | Can consult external or related data | Operate endpoint availability and failure behavior |
| RBAC | Limits identities and verbs | Does not validate the contents of an allowed request |

## How it works in practice

The platform team starts with a single rule: application Pods must use an explicit image tag. First it searches rendered deployment output, not only source templates, because generators can produce fields absent from a hand-written file. It categorizes violations by namespace and owner. Then it builds a test set with compliant images, `latest`, init containers, and an exception workload. This prevents a simplistic check from validating only the main container list.

Next it introduces the policy in a non-blocking mode supported by the configured admission mechanism. The team checks reported results after each product pipeline deploys. A warning that appears only in one cluster may indicate different policy bindings or API versions. The team compares configuration and verifies that the request actually reaches the intended cluster. Once warnings fall to zero, it enables enforcement in a limited application namespace and watches deployment failures and admission events.

For a dynamic image-verification webhook, the design review includes whether registry access is available during admission and what happens if the webhook cannot respond. A requirement that depends on remote evidence should not silently become an outage multiplier. Cache or availability choices must follow the engine's documented behavior and the security requirement. For a native CEL rule, external registry lookups are not the right design; CEL evaluates request data, while registry verification needs an appropriate external integration.

A review record should identify the policy, scope, enforcement mode, test manifests, owner, and rollback procedure. Rollback means changing the policy binding or enforcement setting through the approved configuration path, not deleting audit evidence. The platform team also reviews exceptions periodically. An exception should identify the workload and reason, have an owner and expiry, and avoid broad namespace exemptions that cover unrelated applications.


### Worked case: a policy blocks a controller rollout

A platform change enables blocking validation for application images. A deployment request is accepted, but new Pods never become ready. The service has healthy old replicas, so the incident is contained. Events show the controller’s Pod creation request was rejected because one init container uses the mutable `latest` tag. The application container uses a pinned version. The policy author initially suspects that the namespace binding is too broad; the application team suspects a registry outage.

Compare the exact rejected object with the policy expression and binding. The event names the init container field and the configured image rule. The binding selects the application namespace intentionally. A registry outage would not explain an admission rejection that identifies a field before a Pod is stored. The rendered Deployment manifest confirms that a shared template inserted the mutable init image. This is stronger evidence than inspecting only the application container or source values file, because rendering can introduce defaults and inherited template values.

The owner updates the shared template to use the approved explicit image reference, renders it again, and checks both containers. A test manifest that violates the rule is still rejected, while the corrected workload is admitted. They retain the narrow namespace binding and record the template owner. If a necessary exception exists, it should name the workload, reason, owner, and review point rather than exempting the entire namespace. The rollout proceeds after the corrected Pods become ready. The diagnostic sequence avoids weakening a useful control to fix a specific template defect. It also shows why admission policy testing must include indirect objects created by controllers: a successful Deployment admission does not guarantee that its later Pod requests satisfy policy.

:::predict An accepted Deployment is followed by a rejected Pod event naming the init container image. What is the best next step?

Inspect the rendered Pod template and correct the mutable init image. Keep the intended namespace binding. The event is direct evidence of a manifest violation, not a registry outage or proof that policy scope is wrong.
:::

```oca-lab
{
  "id": "cnpa-011-admission-diagnosis",
  "type": "branch",
  "title": "Trace the admission rejection",
  "prompt": "Use the API event and rendered workload to select a narrow policy response.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Evidence: a Deployment request was accepted. Its controller cannot create a Pod. The API event names init container image tools:latest; the application container uses a pinned reference. What should the platform team do?",
      "choices": [
        {
          "label": "Inspect the rendered Pod and correct the init container reference, then retest.",
          "next": "second",
          "verdict": "best",
          "outcome": "The manifest defect is addressed at its source",
          "explain": "The rejection names a specific field. Rendered output can expose inherited template values."
        },
        {
          "label": "Disable blocking policy for the whole cluster and retry.",
          "verdict": "avoid",
          "outcome": "The control is weakened without addressing the defect",
          "explain": "The evidence identifies a mutable image reference, not a broad policy outage."
        }
      ]
    },
    "second": {
      "prompt": "After updating the template, both rendered images are explicit. A compliant test Pod is admitted; a test Pod using latest is rejected. What should be reviewed before rollout?",
      "choices": [
        {
          "label": "Add a namespace-wide exception because one historical workload failed.",
          "verdict": "avoid",
          "outcome": "Unrelated applications would bypass the control",
          "explain": "The reported failure came from a correctable template value. Exceptions should be narrow and owned."
        },
        {
          "label": "Verify the intended namespace binding and retain the negative test.",
          "verdict": "best",
          "outcome": "Scope and enforcement behavior are demonstrated",
          "explain": "Positive and negative tests show the correction works and the rule still catches violations."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating RBAC as content validation. Add an admission rule for object constraints.
- Turning on blocking before measuring existing violations. Stage and observe first.
- Using a webhook for a simple field check. Prefer a native mechanism when it meets the requirement.
- Assuming audit mode prevents admission. It reports policy findings without enforcement.
- Scoping a broad exception to an entire shared namespace. Narrow the scope and record an owner.
- Forgetting webhook dependencies. Review availability and failure behavior before rollout.
:::

:::exam-lens Exam focus
- Distinguish validating from mutating admission behavior.
- Select native policy or a dynamic webhook based on required data and complexity.
- Explain the purpose and limit of audit, warning, and blocking modes.
- Separate identity authorization from object governance.
:::

## Summary

- Admission controls evaluate API requests before objects are persisted.
- ValidatingAdmissionPolicy uses CEL for checks and can block, audit, or warn.
- Dynamic controllers can consult external information but introduce service dependencies.
- Stage policy enforcement using representative manifests and observed results.
- Keep exceptions narrow, owned, and reviewable.

### Binding a rule to the intended requests

A policy object alone does not necessarily govern every request. Kubernetes separates the reusable validation definition from the binding that selects matching resources and supplies enforcement actions. That distinction is important during rollout. A team may define a policy once, then bind it only to application namespaces while leaving platform-managed namespaces under separate controls. Review both objects when a rule appears inactive. Check the match conditions, namespace selectors, resource kinds, and binding actions rather than assuming that a successfully created policy is enforcing cluster-wide.

The API server evaluates admission requests, so policy authors should reason about the object presented at that stage and the operations covered by the rule. A rule for Pod creation may also need to account for workload controllers that create Pods indirectly. A Deployment request can be accepted while a later Pod request is denied. Developers then see a rollout that does not become ready, even though the initial API call succeeded. Useful feedback should point to the constraint and affected field, and operators should inspect events and controller status to find the rejected child object.

Policy checks should be deterministic and understandable. If an expression has several nested conditions, split it into smaller named checks where the mechanism supports that. Keep policy source in version control and use review like application configuration. A test set should include valid and invalid objects, boundary cases, and objects from namespaces that should be excluded. This guards against both a rule that fails open for the target workload and one that blocks unrelated system operations.

### Exceptions and ownership

Exceptions are part of policy design because not every workload has the same technical needs. They should be handled as managed changes rather than undocumented bypasses. Record the workload identity, justification, approving owner, review date, and expected removal condition. If the exception is granted through a namespace label or selector, verify that developers who can change that label cannot grant themselves a bypass. Access control over policy configuration is as important as the policy expression itself.

An exception should be narrower than the normal rule. If one monitoring DaemonSet needs host access, isolate it in a controlled namespace or match its specific identity, then inspect the resulting scope. A broad exclusion for every workload carrying a generic label can become a permanent loophole. Review exception use during cluster upgrades and application changes. When the technical need ends, remove the exception in the same controlled workflow and confirm the workload still functions.

Policy observability supports this lifecycle. Teams need to distinguish a rejected request from an application crash or scheduling problem. Admission diagnostics, audit records, deployment events, and policy version history answer different questions. Correlate them by time and object identity. Avoid recording secret values or dumping full request bodies into shared logs when a concise reason and field path are sufficient.
