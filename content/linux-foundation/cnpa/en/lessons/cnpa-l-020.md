---
id: cnpa-l-020
exam: cnpa
exam_version: Current CNCF CNPA curriculum, unversioned
objective_ids:
- cnpa-4.2
lang: en
title: Expose a self-service API with a CRD
summary: Shape a namespaced custom resource and use its schema as the contract for platform requests.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/custom-resources/
  title: Custom Resources
  checked: '2026-12-13'
  expect:
  - true declarative API
  - You declare the desired state of your resource
- url: https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/
  title: Extend the Kubernetes API with CustomResourceDefinitions
  checked: '2026-12-13'
  expect:
  - structural schema is mandatory
  - validated during creation and updates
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
A platform team receives repeated tickets asking for the same managed database configuration. Each request needs an environment name, a supported engine version, and a storage size within a team limit. The team wants application owners to submit a Kubernetes object that can be reviewed and processed consistently, without granting them access to edit the underlying cloud resources.
:::

## What you need to know

### A CRD establishes a type, not the automation

A CustomResourceDefinition (CRD) extends the Kubernetes API with a resource type. Once installed, users can create instances of that type through the API and tools such as `kubectl`. The CRD supplies the type name, API group, scope, versions, and schema. A custom resource (CR) is an instance of that type, with metadata and fields that follow the schema.

The CRD does not by itself provision a database or implement a workflow. It defines and stores structured intent. A controller or another authorized process must watch those instances and take the requested action. If no automation consumes the object, it remains data in the API. This distinction prevents a common design error: describing a CRD as if it were the controller that fulfills requests.

The Kubernetes documentation recommends custom resources when the API is declarative, objects are relatively small, and users benefit from Kubernetes clients and conventions. A CRD is a good fit for a platform abstraction such as a database request whose natural operations are create, read, update, and delete. An external API may be better when requests are procedural, high volume, large, or require transaction and operation semantics that do not fit object declarations.

### Design a narrow, useful contract

The `spec` should describe the user's desired outcome. A platform database request might expose an engine, size class, and backup policy, while hiding cloud account IDs, subnet identifiers, and credentials. This keeps the API aligned with the user's task and lets the platform team change its implementation without forcing every caller to understand provider details.

The schema can validate field types and constraints before the object is accepted. A structural OpenAPI schema specifies types for the root and fields, along with array item types where relevant. It can also express enumerated choices, numeric bounds, required fields, and defaults. Schema validation catches malformed requests at the API boundary, but it does not prove that the requested capacity is available or that an external provider will accept the operation.

Validation has layers. A schema can express static constraints such as a storage size range. CEL validation rules or an admission webhook can express additional checks where supported and configured. A controller still needs to handle runtime conditions such as provider outages, quota exhaustion, or a temporarily unavailable region. The API should report those conditions so the caller can distinguish invalid input from delayed fulfillment.

### Scope, access, and lifecycle

Choose namespaced scope when requests belong to a team's namespace and should be governed through namespace-oriented workflows. Choose cluster scope when the object represents a cluster-wide capability. Scope affects where names are unique and how RBAC can be applied. For a namespaced CRD, users need explicit RBAC permissions for the new API group and plural resource name; existing roles do not necessarily grant access to it.

The API server handles CRD-backed storage and the standard Kubernetes API features, including authentication, authorization, and audit logging. This makes the object visible to familiar tools, but it also means excessive custom objects consume API storage. A CRD should not become a general database for application records, telemetry, or user content. Keep objects compact and use a backing service for operational data that does not belong in the cluster API.

Version design matters even for a small internal API. The CRD declares served versions and a storage version. A later API evolution may need conversion when fields or representations change. If only one version is needed initially, still use a deliberate group and version and avoid publishing implementation-specific fields that cannot be supported long term. The plural resource name and kind become part of the client-facing contract.

### Separate requester, API, and reconciler responsibilities

The caller creates a custom resource, usually specifying desired state. The API server validates and stores it. A controller observes it, performs work, and can write progress or outcome to status when the API design and permissions support that separation. Status should report observed conditions rather than become a second source of desired configuration.

Deletion also needs design. A controller may need to remove an external database before the custom resource disappears. Kubernetes finalizers allow responsible controllers to complete cleanup before deletion finishes. A finalizer can leave an object terminating if the controller is unavailable, so operators need to understand cleanup responsibility and recovery procedures. For resources that should survive deletion of the request object, document that behavior explicitly.

CRDs use the main API server's generic storage and schema mechanisms. Aggregated APIs put a separate API server behind it for specialized behavior, at the cost of operating another service. Choose based on required API behavior.

## How it works in practice

The platform team defines a simple `DatabaseRequest` resource in the `platform.example.com` API group. The example uses a namespaced object and limits accepted fields. The controller implementation is deliberately separate from this schema:

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: databaserequests.platform.example.com
spec:
  group: platform.example.com
  scope: Namespaced
  names:
    plural: databaserequests
    singular: databaserequest
    kind: DatabaseRequest
  versions:
    - name: v1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              required: [engine, sizeClass]
              properties:
                engine:
                  type: string
                  enum: [postgres, mysql]
                sizeClass:
                  type: string
                  enum: [small, medium, large]
```

Before applying a CRD, review its group, plural name, scope, version, and schema with controller owners. A spelling mistake becomes part of the API path, so catch naming defects before clients depend on it. Apply the definition in a controlled change window, then wait for the API server to establish the resource. Confirm discovery with `kubectl api-resources` and inspect CRD status before accepting requests.

A caller can then create an instance:

```yaml
apiVersion: platform.example.com/v1
kind: DatabaseRequest
metadata:
  name: reports
  namespace: finance
spec:
  engine: postgres
  sizeClass: medium
```

The schema rejects an unlisted engine or missing required field, but does not create a database. The controller watches `DatabaseRequest` objects, maps the size class to an internal plan, and reports progress. An operator inspects the request with `kubectl get databaserequests -n finance` and `kubectl describe databaserrequest reports -n finance`. The controller must protect external credentials and ensure status reflects observed results.

## Comparison

| Design choice | CRD-backed API | Separate service API |
|---|---|---|
| Request shape | Small declarative objects | Procedure, operation, or specialized request model |
| Client access | Kubernetes API, kubectl, and compatible clients | Service-specific clients and endpoints |
| Validation | OpenAPI schema plus supported admission mechanisms | Application-defined validation |
| Storage | Kubernetes API storage, suitable for compact configuration | Backing store chosen for workload and data needs |
| Operational cost | CRD and its consuming automation | API service plus its runtime, storage, and support |

The choice follows the shape and lifecycle of the request. For this example, a small declarative request and Kubernetes-native access justify a CRD. The external database remains in its proper backing service; the custom resource records the platform request and its observable status.

### Worked case: define a database request contract

A finance team repeatedly asks for reporting databases. Tickets arrive with inconsistent engine names, storage values, and environment labels. The platform group proposes a namespaced `DatabaseRequest` resource with a small contract: engine, size class, and backup tier. The provider account, network identifiers, credentials, and internal subnet selection stay inside the platform implementation. The API should validate what can be checked at admission and expose a clear status once a controller is added.

During review, a sample request uses `engine: postgres`, `sizeClass: medium`, and `backupTier: standard`. The CRD schema requires those fields and restricts values to the supported options. A second request uses `sizeClass: huge`. The API rejects it before storage because the enum does not include that value. This is a useful contract failure: the caller gets fast feedback and no controller has to interpret an unsupported request. A third request passes schema validation but asks for a region where the provider account has no remaining quota. That request is structurally valid but cannot be fulfilled now.

The platform team compares two explanations for the third request's delay. One is malformed input that escaped schema checks. The stored object shows valid fields and a current API version. The other is a runtime constraint. The controller status reports a quota failure from its provisioning path. That evidence means changing the CRD schema would be the wrong response. The team reports the quota condition in status and gives the requester a retry or approved alternative path. Schema rules handle stable shape; runtime reconciliation handles external capacity and service conditions.

The group also tests access boundaries. Finance users can create and read requests in their namespace but cannot edit provider configuration or read provider credentials. The controller identity has only the external permissions needed for the supported database operations. The team confirms that the custom resource alone does not create infrastructure: without a controller, it is only validated API data. A development instance of the controller processes a request and reports observed status. The service owner defines what deletion means, including whether the external database is deleted and how backup retention is honored.

Before rollout, the team reviews naming and versioning because clients will depend on the group, kind, plural resource name, and field semantics. A narrow `v1` contract can hide internal implementation changes, but it still needs compatibility discipline. The schema is tested with valid and invalid examples, RBAC is checked for the new resource, and the controller reports conditions that distinguish pending, ready, and blocked states. This design makes self-service consistent without exposing provider internals or promising that API acceptance equals provisioning completion.

:::predict A request passes the CRD schema, is stored by the API server, and then the controller reports that the provider quota is exhausted. Should the schema reject the request, or should the platform report a runtime condition?
Keep the schema focused on stable, structural constraints and report quota exhaustion as a runtime condition in the request status. The object is valid intent, though it is not currently fulfilled. A CRD defines and validates the API shape; a controller handles external availability and communicates progress or failure.
:::


```oca-lab
{
  "id": "cnpa-l-020-crd-branch-v1",
  "type": "branch",
  "title": "Triage a DatabaseRequest contract",
  "start": "validate",
  "nodes": {
    "validate": {
      "prompt": "Evidence is visible: the CRD requires engine, sizeClass, and backupTier; huge is not an allowed sizeClass; a separate medium request passes schema but its controller reports provider quota exhaustion. What should the platform team do?",
      "choices": [
        {
          "label": "Keep the unsupported huge value rejected and report quota exhaustion as a runtime status on the valid request.",
          "next": "access",
          "verdict": "best",
          "outcome": "Structural and runtime failures remain distinguishable",
          "explain": "The enum violation is invalid input. Quota is an external runtime condition and does not make the API shape invalid."
        },
        {
          "label": "Add huge to the enum and change the schema to reject all requests whenever quota is exhausted.",
          "verdict": "avoid",
          "outcome": "The contract now promises unsupported capacity",
          "explain": "A schema change cannot create quota, and current provider capacity is not a stable structural rule for every request."
        }
      ]
    },
    "access": {
      "prompt": "Evidence is visible: finance can create requests only in its namespace, cannot read provider credentials, and the controller identity can provision only approved database operations. A valid request remains quota-blocked. What is the next safe step?",
      "choices": [
        {
          "label": "Give finance the provider credential so requesters can retry directly in the cloud console.",
          "verdict": "avoid",
          "outcome": "The abstraction's security boundary is bypassed",
          "explain": "The provider identity is controlled platform authority. Quota remediation belongs with its owner and should not expose credentials to requesters."
        },
        {
          "label": "Keep the access boundaries, expose the quota condition and an approved retry or alternative, and verify status after capacity is available.",
          "verdict": "best",
          "outcome": "The requester gets an actionable condition without broader authority",
          "explain": "Kubernetes request permissions and provider cloud permissions are separate controls. A runtime constraint should be communicated without granting users provider access."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Assuming a CRD provisions infrastructure by itself. Install or identify the controller that consumes its instances.
- Putting provider credentials and account-specific implementation details in the user-facing `spec`. Keep the contract narrow and protect credentials separately.
- Treating schema validation as proof of runtime availability. A valid object can still fail because of quota, capacity, or provider errors.
- Forgetting RBAC for the new API group and plural resource. Grant only the actions and namespaces that each role needs.
- Storing application records or telemetry as custom resources. Use the Kubernetes API for compact configuration and workflow objects, not bulk operational data.
- Adding a finalizer without a documented cleanup owner or recovery path. A missing controller can leave deletion blocked.
:::

:::exam-lens Exam focus
- Distinguish the CRD, which defines a resource type, from a custom resource instance and its controller.
- Select a CRD for a small declarative API that benefits from Kubernetes tooling and object conventions.
- Identify how schema validation, scope, version, and RBAC shape a safe self-service API.
- Recognize when an aggregated API or separate service better fits specialized behavior or data needs.
:::

## Summary

- A CRD adds a typed API resource; it does not implement business automation.
- A custom resource instance records a request or desired configuration.
- Schemas validate structure and constraints, while controllers handle runtime fulfillment.
- Scope, RBAC, versioning, storage, and deletion behavior belong in API design.
- Keep custom resources compact and separate caller intent from infrastructure implementation.
