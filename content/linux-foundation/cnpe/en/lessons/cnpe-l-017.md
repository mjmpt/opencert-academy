---
id: cnpe-l-017
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-3.1
lang: en
title: Define a platform API with a CustomResourceDefinition
summary: Choose a useful resource boundary, then describe its shape and validation in a Kubernetes CustomResourceDefinition.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/
  title: Extend the Kubernetes API with CustomResourceDefinitions
  checked: '2026-12-13'
  expect:
  - CustomResourceDefinition (CRD)
  - Extend the Kubernetes API with CustomResourceDefinitions
- url: https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/custom-resources/
  title: Custom Resources
  checked: '2026-12-13'
  expect:
  - Custom Resources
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
A media company has three teams requesting the same managed Redis service. Each team files a ticket with a size, a backup window, and an owning application. The platform group wants those requests represented as Kubernetes objects, so users can review them in Git and operators can process them consistently. The team must define an API that captures a supported request without exposing provider-specific knobs.
:::

## What you need to know

### A resource is an interface

A CustomResourceDefinition (CRD) extends the Kubernetes API with a new resource kind. The CRD tells the API server the group, names, scope, and versions of that kind. A custom resource is an instance created from that definition. For example, a `CacheService` CR can express one team's desired cache service. The CRD does not itself create Redis or a backup job. It makes the request addressable and lets the API server validate its submitted shape.

This distinction sets a useful design boundary. The platform API should describe an outcome that a user understands, such as a cache tier and requested maintenance window. It should not simply mirror every field in a cloud vendor's Redis API. A narrow interface lets the platform team change the implementation without forcing application teams to relearn the contract. It also provides a place to enforce defaults and validation consistently.

CRDs work well for declarative data that can be represented through the Kubernetes API. They are commonly paired with a controller or operator that observes custom resources and acts on them. A CRD without a controller still stores and serves objects, but it does not reconcile the external service. That separation is important when estimating what a manifest accomplishes: applying a CRD installs a type, while applying a matching custom resource creates an API object of that type.

### Pick fields users can own

Start with a user story and list the decisions the user is authorized to make. For the cache request, the user may select a tier, set a backup window, and identify an application. Avoid fields that are implementation details, credentials, or unrestricted raw provider configuration. Every field becomes part of a public API contract. Once teams depend on it, changing names or meaning requires migration planning.

Kubernetes object convention separates desired input under `spec` from observed information under `status`. A user submits `spec`; a controller normally writes `status` to report observed state and conditions. Keeping this division clear prevents a user from claiming that an external cache is ready merely by editing a manifest. Status should report facts such as a provisioned endpoint or a readiness condition, not duplicate the whole input specification.

Choose names carefully. The CRD's group should be controlled by the platform organization, usually as a DNS-style domain. The plural name appears in API paths and `kubectl` commands. The kind is the singular type used in YAML. Prefer stable, domain-specific names and avoid names that collide with built-in resources. Scope is also a product decision: namespaced resources are usually suitable when requests belong to application teams, while cluster-scoped resources require broader governance and affect all namespaces.

### Schema is both structure and guardrail

The CRD's OpenAPI v3 schema describes allowed fields and types. Structural schemas let the API server validate requests and support features such as pruning unknown fields. Define required fields only when every valid request needs them. Use enums for a small, deliberately bounded set of choices such as `starter`, `standard`, and `memory-optimized`. Numeric bounds and string patterns can reject values that would be unsafe or nonsensical before a controller sees them.

Validation should express invariants of the API, not every operational policy. A schema can ensure that `tier` is one of the supported strings. It may not know whether a team has approval for the expensive tier this month. That decision may belong in admission policy or controller logic, with an explicit error or condition. Keep validation errors actionable. A rejection that says which field and accepted range helps the user fix their request without opening an incident.

### Make ownership and lifecycle visible

Plan deletion behavior before launch. Deleting a custom resource removes the API object. A controller may interpret that as a request to delete the external service, but that behavior is implemented by the controller and its finalizer logic. A CRD should make the intended lifecycle clear in documentation. For databases and caches, teams may need a retention option or a separate decommission workflow to prevent accidental data loss. Do not promise protection unless the controller actually enforces it.

| Design choice | Useful default for a team service API | Reason to choose differently |
| --- | --- | --- |
| Namespaced scope | Requests belong to application namespaces | A truly cluster-wide singleton may need cluster scope |
| Small typed spec | Users select supported outcomes | A platform for API developers may need extensible settings |
| Status written by controller | Reports observed provisioning state | No controller means no reconciled status |
| Schema validation | Rejects malformed requests early | Cross-object or external checks need another mechanism |

## How it works in practice

The platform group first agrees that teams can request only two tiers and one backup window. The following CRD defines a namespaced `CacheService` and requires both fields. The example is intentionally small so reviewers can see the contract clearly.

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: cacheservices.platform.example.org
spec:
  group: platform.example.org
  scope: Namespaced
  names:
    plural: cacheservices
    singular: cacheservice
    kind: CacheService
    shortNames:
    - cache
  versions:
  - name: v1alpha1
    served: true
    storage: true
    schema:
      openAPIV3Schema:
        type: object
        properties:
          spec:
            type: object
            required:
            - tier
            - backupWindow
            properties:
              tier:
                type: string
                enum: [starter, standard]
              backupWindow:
                type: string
                minLength: 1
                maxLength: 40
          status:
            type: object
            properties:
              endpoint:
                type: string
              ready:
                type: boolean
    subresources:
      status: {}
```

The resource name in `metadata.name` combines the plural with the group. The API server recognizes a namespaced resource because `scope` is `Namespaced`. `served` makes this version available through the API. `storage` marks the version used to persist new objects; a CRD has one storage version. The schema gives the API server enough information to reject an unknown tier or a missing required field. The `status` subresource allows status updates to be separated from edits to the desired specification.

Before applying it to a shared cluster, reviewers check that the group is owned, names are available, and the schema represents the agreed product contract. A platform engineer can use a disposable cluster and server-side validation to catch structural or compatibility errors. After installation, the team can submit a request:

```yaml
apiVersion: platform.example.org/v1alpha1
kind: CacheService
metadata:
  name: catalog-cache
  namespace: catalog
spec:
  tier: standard
  backupWindow: "02:00-03:00 UTC"
```

A client can then query it with `kubectl get cacheservices -n catalog`. That confirms the API object exists. It does not prove that Redis was provisioned or is ready. The controller must observe the object, perform its work, and update status. Provide a runbook that identifies the controller and explains how users inspect conditions.

A production rollout begins with the CRD and controller, followed by test requests. Monitor controller errors and API rejections before advertising the type for self-service. This keeps an incomplete API from becoming a dependency for every application team.

### Diagnostic follow-up: distinguish an API object from a ready service

A user submits a valid `CacheService` object and `kubectl get` shows it exists, but status remains empty and no endpoint is reported. The object was accepted by the API server; that does not prove the controller provisioned Redis. Check whether the CRD and controller are installed, whether the controller watches the object's namespace and API version, and whether its events or logs show reconciliation errors. Confirm that the controller can perform the required work and write the status subresource.

If the controller reports a missing owner group or unsupported tier, correct the request through the documented API contract rather than editing status manually. If it reports Ready but the application cannot connect, inspect the endpoint and workload connectivity separately. The status reason should help support act without revealing secrets. Keep the request owner, object name, condition, reason, and controller revision in the ticket.

Before advertising the type for self-service, test a valid request, an invalid enum, and a missing required field in a disposable environment. Confirm that invalid requests are rejected and a valid request reaches the expected status. A successful API create is only the first checkpoint in the workflow.

:::predict `kubectl get cacheservices` shows the request object, but no Ready condition or endpoint appears. What has been proven, and what should support inspect before reporting that provisioning succeeded?
Only API acceptance and object existence have been proven. Check controller installation and watch scope, reconciliation events or logs, status updates, and the resulting service endpoint before reporting readiness.
:::

:::warning Common pitfalls
- **Expecting a CRD to provision infrastructure by itself.** Install a controller or operator for reconciliation, then test its behavior.
- **Mirroring a provider API field for field.** Expose stable platform decisions and keep implementation details behind the contract.
- **Putting desired input under `status`.** Keep user intent in `spec` and observed facts in controller-managed status.
- **Using labels for typed service configuration.** Put fields that drive behavior in a schema-backed `spec`.
- **Treating schema validation as authorization.** Restrict create, update, and delete verbs with RBAC.
- **Ignoring deletion semantics.** Decide whether deletion removes an external service and document retention behavior before users depend on the API.
:::

:::exam-lens Exam focus
- Distinguish a CRD definition from a custom resource instance.
- Select group, scope, names, and version fields for a platform API.
- Use an OpenAPI schema to define types, required fields, and bounded values.
- Separate desired state in `spec` from observed state in `status`.
- Explain why a controller is needed for external reconciliation.
:::

## Summary

- A CRD registers a new resource type with the Kubernetes API server.
- Custom resources are instances of that type and can express platform requests.
- A structural schema makes the contract validateable and clear to clients.
- API boundaries should expose user decisions, not implementation details.
- Controllers perform reconciliation; CRDs alone store and validate objects.
- RBAC and lifecycle design remain necessary parts of a safe self-service API.
