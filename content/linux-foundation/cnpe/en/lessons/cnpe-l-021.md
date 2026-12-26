---
id: cnpe-l-021
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-3.3
lang: en
title: Model a platform service with an operator
summary: Turn a database request into a declarative API whose controller creates and reports the managed service.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/extend-kubernetes/operator/
  title: Operator pattern
  checked: '2026-12-13'
  expect:
  - Operator pattern
  - Operator pattern
- url: https://kubernetes.io/docs/concepts/architecture/controller/
  title: Controllers (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Each controller tries to move the current cluster state closer to the desired state
- url: https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/
  title: CustomResourceDefinitions (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Custom resources support /status and /scale subresources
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
A media company runs the same PostgreSQL service for internal product teams. Each request requires a database, credentials, backup policy, and a service endpoint. The platform team has a runbook, but manual execution creates inconsistent backup settings and leaves teams waiting during on-call rotations. The team wants reviewable requests that reconcile into Kubernetes resources.
:::

## What you need to know

### From runbook to API

An operator encodes operational knowledge in a controller that watches a custom resource. A custom resource represents an instance of a type added to the Kubernetes API. The operator pattern combines that API object with a control loop that manages an application and its components. A useful API describes the outcome a team needs without exposing controller internals.

For this platform, a `DatabaseService` object could request a database version, storage size, backup window, and application owner. The platform team owns the schema and controller. A team submits an instance through Kubernetes tools, subject to API authentication, authorization, and admission. The Kubernetes API stores the object. The controller reads the requested state and creates or updates resources such as a StatefulSet, Service, Secret reference, and backup schedule.

A CRD registers a new API type. It describes the group, names, scope, served versions, and schema. Schema validation rejects malformed requests, but does not install a controller or implement service behavior. Without a functioning controller, an accepted custom object can remain stored without the requested database being provisioned. Treat the CRD and its compatible controller as a deployable product pair.

### Desired state and reconciliation

A controller repeatedly observes API objects and compares actual cluster state with the requested state. It then takes actions to move actual state toward the request. Reconciliation is a loop, not a one-time script triggered only by object creation. A later change or failure can cause another pass. A robust controller therefore tolerates duplicate events and retries without creating duplicate resources or damaging healthy state.

The `spec` field describes what the user asks for. The controller reports observations through `status`, such as a phase, a service endpoint, or conditions that explain readiness. Keep observed facts out of the user's requested fields. This separation clarifies ownership: the service team changes the request, while the controller updates its report. When the CRD enables the status subresource, writes to `/status` are scoped to status fields and regular custom-resource writes ignore status changes. RBAC can then distinguish operators that report status from users that request changes.

The controller can manage only objects it can identify as belonging to its custom resource. Labels, owner references, and stable names help it find the resources on later reconciliations. A controller should avoid adopting an unrelated object solely because it has a matching name. When multiple instances exist, ownership and selectors must prevent one instance from deleting another instance's resources.

### Operator boundaries

Operators are useful when the application needs application-specific lifecycle logic, such as coordinating configuration, backups, restore, or upgrades. A plain Deployment is a better fit for a stateless process whose lifecycle is already expressed by built-in workload resources. An operator adds software to install, upgrade, monitor, and secure. The team should be able to state which repeatable operational work it removes and who owns the controller when it fails.

An operator does not automatically make a service highly available. The API server can accept a request while the controller is unavailable. Reconciliation resumes when a controller can observe the object and has the required access and dependencies. Make controller health visible, use least-privilege RBAC, and document what teams should do when status stops changing.

| Approach | Best fit | Main operational responsibility |
|---|---|---|
| Built-in Deployment and Service | Workload behavior fits Kubernetes primitives | Maintain manifests and safe rollout settings |
| Custom controller | A focused automation rule spans Kubernetes resources | Own event handling, retries, permissions, and upgrades |
| Operator with custom API | Application lifecycle requires domain-specific actions | Maintain schema compatibility and application procedures |

### API design for platform users

Expose a small stable surface. For example, callers may choose a supported database version and capacity tier while the operator selects internal labels, pod placement rules, and backup implementation. Defaults should be visible and documented. Validate values that can be checked at admission, such as an allowed version or positive storage request. Validation prevents invalid requests, but it does not prove that a requested storage class exists or that the external storage system has capacity. Report those environmental failures through status.

Plan API evolution before many teams depend on the resource. Versioned CRDs can serve more than one version, but the platform team must define how objects are converted and which version is stored. Changing a field's meaning while retaining its name can silently break callers. Prefer additive changes, explicit deprecation, and migration communication. Test old and new representations against the controller before rolling out a schema change.

## How it works in practice

The platform team begins with a request contract and a bounded first version. This illustrative custom resource is the user's desired state. The API type must already be installed in the cluster for the API server to accept it.

```yaml
apiVersion: platform.example.net/v1
kind: DatabaseService
metadata:
  name: catalog-db
  namespace: commerce
spec:
  engineVersion: "16"
  storageClassName: encrypted-fast
  storageSize: 80Gi
  backup:
    enabled: true
    retentionDays: 14
```

The operator watches `DatabaseService` resources. On a reconcile pass for `commerce/catalog-db`, it checks whether the expected child resources exist and match the requested configuration. It creates or patches only resources owned by this instance. It should not make a destructive storage change merely because an input changed. If a change requires migration, the API can expose an explicit maintenance policy or the controller can set a condition that requires an approved action.

The operator reports progress separately from the request. A simplified result might look like this:

```yaml
status:
  observedGeneration: 3
  phase: Ready
  endpoint: catalog-db.commerce.svc
  conditions:
  - type: Ready
    status: "True"
    reason: ServiceAvailable
```

An implementation should update `observedGeneration` only after it has evaluated that generation of the desired state. Otherwise a consumer can see a Ready condition from an older request and mistakenly assume the new request has completed. Conditions should name a stable type and a reason that helps an operator investigate the underlying issue. Do not copy a secret value or sensitive connection string into status.

The platform team can inspect the API object using ordinary Kubernetes tooling:

```sh
kubectl get databaseservice catalog-db -n commerce -o yaml
kubectl describe databaseservice catalog-db -n commerce
kubectl get events -n commerce --sort-by=.metadata.creationTimestamp
```

If the resource remains Pending, the team checks whether the controller is running, whether its logs show reconciliation errors, whether it can read the resource, and whether required child APIs or external services are available. The next step is to fix the actual cause, such as granting the service account a narrowly scoped permission or provisioning the approved storage class. Repeatedly deleting and recreating the custom resource can hide the event trail without correcting the dependency.

Before offering this API broadly, test a create, update, controller restart, and delete in a non-production namespace. Confirm that a repeated reconcile is safe, that status accurately reflects readiness, and that a rejected value produces a useful API error. Exercise a controller outage and verify that requests remain observable and are processed after recovery. Keep the custom resource, CRD version, controller release, and operational documentation associated in the platform's delivery record.

### Worked diagnostic: verify that status belongs to the current request

A `DatabaseService` shows `metadata.generation: 5`, but `status.observedGeneration` is still 4 and its Ready condition describes the prior request. The controller log shows a forbidden response when writing `databaseservices/status`. Do not report the database as ready for generation 5, and do not patch the status by hand. Compare the service account and its Role or RoleBinding with the controller's documented status permission. Restore only the needed permission through the reviewed deployment configuration, then watch a fresh reconcile and confirm that the observed generation advances before using the endpoint. If status advances but the service remains unavailable, continue with the reported condition and child-resource evidence. This separates a stale report caused by failed reconciliation from a storage or database failure.

:::predict A `DatabaseService` is at generation 5, but `observedGeneration` is 4 and the controller reports `forbidden` on the status update. Should the operator declare Ready or edit status manually?
No. Keep the latest request unaccepted, correct the narrowly scoped status permission through the controller's owning configuration, and observe a new reconcile. Confirm `observedGeneration` reaches 5 and the current Ready condition reflects that request before checking the endpoint.
:::

:::warning Common pitfalls
- **Assuming the CRD performs provisioning.** The CRD defines and validates an API type; the controller implements behavior.
- **Treating reconciliation as a single event handler.** Controllers must observe changes and safely retry after interruptions.
- **Allowing users and the controller to edit the same status fields.** Separate requested `spec` from observed `status` and use the status subresource where appropriate.
- **Exposing implementation knobs as self-service fields.** Offer supported outcomes and retain platform control of internal details.
- **Reporting Ready before evaluating the latest request.** Track the observed generation and update readiness only for the evaluated state.
- **Using an operator for a simple built-in workload.** Prefer Kubernetes primitives when they already express the lifecycle.
:::

:::exam-lens Exam focus
- Distinguish a CRD, a custom resource instance, and the controller that acts on it.
- Explain how an operator applies application-specific knowledge through a reconciliation loop.
- Separate desired fields in `spec` from observed results in `status`.
- Identify the API schema's role in accepting or rejecting requests.
- Choose an operator when lifecycle automation adds value beyond built-in controllers.
:::

## Summary

- An operator combines a custom API resource with a controller for application lifecycle automation.
- The CRD registers and validates the type, while the controller reconciles actual resources.
- Users declare intent in `spec`; the controller reports observations in `status`.
- Reconciliation must tolerate retries and controller interruptions.
- Keep the API small, versioned, observable, and scoped to real platform needs.
