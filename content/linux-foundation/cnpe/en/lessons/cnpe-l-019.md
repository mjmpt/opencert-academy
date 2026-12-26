---
id: cnpe-l-019
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-3.2
lang: en
title: Model a self-service request as a Kubernetes API
summary: Define a narrow platform request API, validate it, and let a controller provision tenant resources.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/custom-resources/
  title: Custom Resources
  checked: '2026-12-13'
  expect:
  - Custom Resources
  - Custom Resources
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Kubernetes Objects (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Kubernetes objects are persistent entities
  - desired state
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
A media company has 18 product teams, each asking the platform group for a namespace, standard resource quota, and an application service account. Requests arrive in tickets, so required fields are omitted and changes are hard to audit. The platform lead wants teams to submit a bounded request through the Kubernetes API while keeping quota, naming, and ownership rules under central control.
:::

## What you need to know

### Make the request the interface

A self-service API gives a team a stable contract. The requester supplies intent such as workload name, environment, and contact group. Platform automation supplies policy decisions such as namespace naming, maximum quota, approved regions, and default labels. This separation matters. If a form accepts arbitrary Kubernetes manifests, it transfers platform design and privilege decisions to every caller. If it accepts only a few meaningful fields, the platform can evolve its implementation without asking teams to understand every underlying object.

Kubernetes built-in resources cover common needs. A custom resource is useful when the platform needs a higher-level object that is not represented by a built-in kind. A CustomResourceDefinition (CRD) registers a new API type. A submitted custom resource is then stored through the Kubernetes API like other objects. A CRD defines schema and validation boundaries, but it does not by itself create a namespace, cloud database, or service account. A controller or operator must observe the object and perform the desired work.

### Separate desired state and observed state

An API object should make desired inputs explicit. A controller should report progress and outcomes as status, rather than silently changing the requested fields. This gives both the requester and support staff a consistent answer to “what was asked?” and “what happened?” The API server validates requests against the CRD schema before persistence. A controller then reconciles the object and its dependencies. Reconciliation may be retried, so controller actions should tolerate seeing the same request more than once.

A good contract has narrow types, required fields, useful descriptions, and validation for values that can be checked locally. Use enumerations for a small approved set, numeric bounds for quotas, and patterns for identifiers where the rule is stable. Validation cannot prove that a cloud account has capacity or that a team is authorized. Those checks belong in the automation and access-control path. Do not treat successful YAML parsing as an authorization decision.

The API should also say who owns each resource and how deletion behaves. A request object in a tenant namespace can make ownership visible, while a central controller can create the resulting namespace or external resource elsewhere. This crossing of boundaries requires careful RBAC. A tenant should not gain permission to edit another tenant's object simply because the controller has broad permissions. The controller service account should receive only the verbs and resource scopes it needs.

### Choose where the workflow runs

A Kubernetes-native workflow can use a CRD and controller when the request is a long-lived desired state and platform engineers can operate the controller. A portal workflow can collect inputs, show a preview, and create a pull request or API object. The portal improves discoverability, but it is not the source of truth if requests need reconciliation and audit history. A ticket can remain the approval record, while the API object drives execution. Decide which system owns approval, lifecycle, and status before connecting them.

Avoid coupling the public contract to internal resource names. A product team asks for “a development environment,” not a particular cloud provider's subnet identifier. If the underlying implementation changes, the contract can stay stable. Expose implementation details only when consumers need to make a real choice and the platform can support that choice consistently.

## How it works in practice

The platform group creates a `WorkspaceRequest` kind. The example below illustrates a small desired-state contract. A real CRD would include its complete OpenAPI schema and controller-specific status schema. The platform team reviews those separately and installs the CRD before accepting request objects.

```yaml
apiVersion: platform.example.io/v1alpha1
kind: WorkspaceRequest
metadata:
  name: media-preview
  namespace: team-media
spec:
  environment: development
  owner: group:default/media
  cpu: "2"
  memory: 4Gi
```

The namespace is where the request object lives. It is not necessarily the namespace the controller will create. The API contract must document that distinction to avoid granting requesters accidental access to centrally managed namespaces. In production, the controller should derive the target namespace from a validated request identity and stable naming rule, not trust a caller-provided arbitrary target.

The team installs a schema that requires environment and owner, restricts environment to approved values, and bounds requested resources. After installation, an authorized user creates the object with `kubectl apply -f request.yaml`. The API server rejects an invalid enum or type before storing it. The controller watches `WorkspaceRequest` objects, checks the requester's authorization and quota policy, creates the managed namespace and its standard objects, then records a Ready or Failed condition in status. The controller should include a reason that support can act on without exposing secrets.

A safe operational flow has deliberate gates. First, a platform maintainer reviews schema changes like any other API change because consumers depend on field meaning and compatibility. Second, admission and RBAC restrict who may create or modify requests. Third, the controller validates facts that only it can know, such as whether the owner group exists and whether the tenant has remaining allocation. Fourth, the controller reconciles and reports status. Finally, a cleanup policy defines whether deleting a request deletes the workspace, marks it for approval, or leaves resources for recovery. Do not make deletion destructive by default without a tested retention plan.

Use a dry-run or preview step where the implementation supports it. A preview can show the namespace, quota, and network policy that would result. It should not disclose another tenant's information. If the request needs human approval, record the approver and approved revision in the workflow system, then ensure the reconciler acts on that same request version. A mutable request changed after approval must be revalidated or approved again.

### Compare workflow choices

| Pattern | Best fit | Main control point |
|---|---|---|
| Ticket plus operator action | Low volume or manual approval | Reviewer checks and performs each change |
| Portal creates a pull request | Changes need code review and Git history | Merge policy and CI validation |
| CRD plus controller | Ongoing desired state and repeatable reconciliation | RBAC, schema, controller policy, and status |
| Portal directly creates resources | Narrow, synchronous tasks | Portal authorization and API credentials |

### Diagnostic follow-up: read the request condition before retrying

A `WorkspaceRequest` is accepted, but its status condition is Failed with a reason that the owner group is not recognized. The API server has validated the schema; the controller's authorization and ownership check failed. Confirm the request identity and owner group with the platform owner. Do not change the target namespace or create resources manually to bypass that check. If the group is valid but the controller has stale directory information, follow the approved reconciliation or support process and retry only after the input is verified.

A different failure reason may identify quota exhaustion. Compare the request's resource fields with tenant allocation and current usage, then route the decision to the allocation owner. A Ready condition is not the same as a healthy application; after provisioning, verify the resulting namespace objects and service health. Keep request ID, revision, condition, reason, approver, and cleanup policy in the ticket. If inputs changed after approval, require the request to be revalidated or approved again before reconciliation.

:::predict The controller marks a valid request Failed because the owner group is unknown. What should support verify before retrying, and why should it not create the target resources manually?
Verify the request identity and owner group with the platform owner, then follow the approved directory or controller recovery process. Manual creation bypasses the controller's authorization, quota, and lifecycle checks and would leave the request state inconsistent.
:::

:::warning Common pitfalls
- **Treating a CRD as automation.** A CRD registers and validates a type. A controller performs provisioning.
- **Accepting arbitrary manifests.** Offer task-oriented fields and keep privileged implementation choices inside the platform boundary.
- **Trusting caller-supplied ownership.** Verify group identity and authorization independently.
- **Giving the controller cluster-admin.** Scope its permissions to the resources and API groups it must manage.
- **Ignoring retries.** Reconciliation can run more than once, so create and update operations need safe repeat behavior.
- **Leaving deletion undefined.** State the cleanup and retention policy before enabling deletion from the request API.
:::

:::exam-lens Exam focus
- Distinguish an API schema from the controller that acts on an API object.
- Identify which request fields belong to consumers and which decisions stay platform controlled.
- Explain how validation, authorization, reconciliation, and status fit into self-service provisioning.
- Select a workflow pattern based on approval, lifecycle, and operational ownership.
:::

## Summary

- A self-service API should expose a small contract that reflects consumer intent.
- A CRD adds a Kubernetes API type, while a controller provisions and reconciles resources.
- Schema validation catches malformed or disallowed values, but does not replace authorization.
- Keep controller permissions narrow and make retries safe.
- Define approval, status, ownership, and deletion behavior before opening the API to teams.
