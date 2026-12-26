---
id: kca-l-004
exam: kca
objective_ids:
- kca-1.3
lang: en
title: Place Kyverno in the Kubernetes admission path
summary: Explain where admission controllers evaluate API requests and how Kyverno participates in that flow.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/reference/access-authn-authz/admission-controllers/
  title: Kubernetes admission controllers
  checked: '2026-12-13'
  expect:
  - after the request is authenticated and authorized
  - compiled into the kube-apiserver binary
- url: https://kyverno.io/docs/guides/applying-policies/
  title: Applying Kyverno policies
  checked: '2026-12-13'
  expect:
  - Kyverno receives validating and mutating admission webhook HTTP callbacks from the Kubernetes API server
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
A software company sees a workload manifest pass local checks but fail when a developer submits it to a production cluster. The platform team needs to explain which component receives the API request, when Kyverno can inspect it, and why a policy denial appears before a Pod exists. That explanation helps the on-call engineer distinguish admission policy from scheduling or runtime failure.
:::

:::predict KCA case: A Pod create request is accepted even though the policy team expected a denial. Evidence: authentication and authorization succeeded, the API server recorded an admission request, the Kyverno webhook endpoint had no ready endpoints at that moment, and no policy result appears. Which layer should the responder investigate first?
Investigate the admission webhook service and its endpoints, then correlate timestamps with Kyverno controller readiness and API server events. The request passed authentication and authorization, so those stages do not explain the missing policy result. An absent ready endpoint is a concrete lead, but confirm whether the webhook configuration applied to this request and whether failure behavior allowed continuation. Do not infer that the policy condition evaluated successfully when there is no policy result.
:::

## What you need to know

### The API request path

Kubernetes admission control is part of processing API requests. A client such as `kubectl`, a controller, or a deployment system sends a request to the API server. Authentication establishes the caller's identity. Authorization determines whether that identity may perform the requested operation. Admission then evaluates or modifies a request before the API server persists an accepted object. A rejected request does not become a stored object through that request.

Admission controllers are API server components. Kubernetes includes built-in admission plugins, and the API server can also call external admission webhooks. Kyverno runs as a policy engine that receives admission review requests through its webhook integration. It evaluates configured policy rules against the request and returns an allow or deny response, with optional changes when mutation is configured. This places Kyverno at the API boundary, where it can make decisions about create, update, and other supported operations before persistence.

This location is different from a scheduler, kubelet, or container runtime. The scheduler selects a node for a Pod that has been accepted and stored. The kubelet on that node works to realize the Pod. A runtime starts containers. Admission does not wait for those later stages. If Kyverno denies a request, there is no newly admitted object for the scheduler to place.

### Admission controllers and webhooks

A validating admission controller evaluates whether an API request is acceptable. A mutating admission controller can alter the request before later validation. Kubernetes admission processing supports mutation before validation, so validators can inspect the resulting object. Kyverno policies can define mutation and validation rules. The policy type and rule action determine what Kyverno does for a matching request.

Kyverno is not the API server itself. The API server owns the request lifecycle and invokes registered webhooks according to their configuration. Kyverno must be installed and reachable for the webhook integration to work. A policy can be syntactically present in the cluster and still fail to affect a request if its rule does not match that resource, operation, or namespace. Policy authors therefore need to reason about both the control path and the selection logic.

A webhook call is synchronous in the admission path for requests that match its registration. This means latency or unavailability can affect API operations, subject to the webhook's configured failure behavior. Administrators should understand the installation's availability settings and monitor webhook health. Do not assume that a policy engine only runs as a later background scanner. Admission enforcement is a request-time control.

### Admission is not authorization

Authorization answers whether the caller is allowed to perform an operation under Kubernetes access controls. Admission answers whether the request is acceptable under policy and admission rules. A user can be authorized to create a Pod yet have that request denied by a Kyverno validation rule. Conversely, an admission policy does not grant a user permission to create an object. Both controls matter, and they solve different problems.

Admission is also distinct from reconciliation. Controllers repeatedly observe actual state and attempt to make it match desired state. Admission evaluates an API operation when it is submitted. A controller's later create or update request can itself pass through admission, because it is an API request. This is why a policy may affect objects created indirectly by a Deployment controller, not only objects typed directly by a human.

### Scope and timing

A Kyverno `Policy` is namespaced and concerns resources within that namespace. A `ClusterPolicy` can select matching resources across namespaces. The policy kind sets a broad boundary, while each rule's match and exclude logic narrows the target. Admission matching is not equivalent to a periodic audit. It evaluates a request at submission time. Kyverno also has background processing features for supported policy checks, but those do not change the order of the API admission request.

The main operational question is: at which stage did the object fail? A response that includes an admission webhook denial indicates the request was rejected during admission. An authorization error indicates that access control prevented the operation earlier. A Pod stuck Pending has already been accepted and stored, so investigate scheduling and resource constraints rather than assuming a request-time admission denial.

| Component or stage | Main question | Example outcome |
|---|---|---|
| Authentication | Who sent the API request? | Request identity is established |
| Authorization | May this identity perform this operation? | RBAC allows or denies the verb and resource |
| Admission | Is the proposed object acceptable or in need of mutation? | Kyverno allows, changes, or rejects a matching request |
| Persistence and controllers | What accepted object should be stored and reconciled? | Deployment controller creates Pods |
| Scheduling and node runtime | Where will accepted Pods run and how? | Scheduler assigns a node; kubelet starts containers |

## How it works in practice

A deployment pipeline submits a Deployment to the API server. The API server authenticates the pipeline identity and checks its permissions. Admission plugins and configured webhooks then process the request. Kyverno receives the matching admission review, applies relevant mutation rules, then validation logic, and returns a decision. If accepted, the API server stores the Deployment. A Deployment controller later creates ReplicaSets and Pods through additional API requests, which can also be evaluated by admission policies.

When investigating a denial, capture the exact API error and identify its stage. Then check whether the request identity is authorized for the verb and resource. If authorization succeeds, inspect the policy named by the admission response, including its scope, rule match, and action. Compare the submitted object with the policy's expected fields. A message such as “image registry is not approved” points toward policy evaluation. A `Forbidden` response naming RBAC permissions points toward authorization. Similar words in a ticket can obscure this difference, so classify based on the response and API event.

For an operational rollout, install Kyverno according to the supported installation method and verify its webhook services and policy resources. Submit representative objects in a controlled environment. Include a compliant object, a noncompliant object, and an object outside the rule's intended scope. Observe whether each request succeeds and whether a policy report or event is produced where relevant. These checks show that the engine is available and that selection behaves as designed.

A policy that uses enforcement should be introduced with a clear change window and recovery plan. If a required workload fails admission, identify the exact rule and correct the manifest or policy through review. Do not disable broad admission controls as an initial response. A temporary exception, if supported and approved under local procedures, should be narrowly scoped and time limited. This keeps the investigation focused on the request and policy instead of weakening controls cluster-wide.

Admission availability is part of control-plane reliability. If a webhook cannot respond, the API server follows the webhook configuration's failure policy. Operators should know whether matching requests fail open or fail closed, and which resources are affected. Monitor Kyverno deployments, endpoints, certificates, and request errors. A healthy API server alone does not prove every webhook is healthy; test the end-to-end admission path with a harmless object in a safe namespace.

:::warning Common pitfalls
- **Calling an admission denial a scheduling problem.** A rejected request is not yet a stored Pod for the scheduler to place.
- **Confusing RBAC with policy.** Authorization decides whether the caller may act; Kyverno evaluates object policy.
- **Assuming only human requests are checked.** Controllers submit API requests too, and these can pass through admission.
- **Treating a ClusterPolicy as a match for every resource.** Inspect the rule selectors and exclusions.
- **Assuming a background scan is request-time enforcement.** Understand whether the result comes from admission or background evaluation.
- **Ignoring webhook availability behavior.** Check health and failure policy for the resources covered by the webhook.
:::

:::exam-lens Exam focus
- Put admission after authentication and authorization in the API request flow.
- Distinguish API admission from scheduling, reconciliation, and container startup.
- Explain how Kyverno receives and evaluates matching requests through admission integration.
- Separate authorization failures from policy denials.
- Recognize that controllers can trigger API requests subject to admission.
:::

## Summary

- Admission evaluates API requests before accepted objects are persisted.
- Kyverno participates through its admission webhook integration with the API server.
- Authentication identifies a caller, authorization checks permission, and admission checks the request.
- A denied admission request does not proceed to scheduling as a stored workload.
- Match scope and webhook availability affect which requests receive policy evaluation.
