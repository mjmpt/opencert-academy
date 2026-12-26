---
id: ckad-l-4.1
exam: ckad
exam_version: "CKAD curriculum v1.37; exam environment Kubernetes v1.37"
objective_ids: [ckad-4.1]
lang: en
title: "Using a custom resource safely with its controller"
summary: "Using a custom resource safely with its controller. Follow a repeatable workflow grounded in observable Kubernetes state."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/custom-resources/
    title: "Custom Resources (Kubernetes)"
    checked: 2026-12-12
    expect: [resource types added to Kubernetes through API extensions]
  - url: https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/
    title: "API extensions (Kubernetes)"
    checked: 2026-12-12
    expect: [The CustomResourceDefinition (CRD) mechanism allows you]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A media company installs an approved certificate operator in a test cluster. The operator adds a `CertificateRequest` custom resource. A developer submits one, but it stays in a waiting state and no Secret appears. The change ticket asks the application team to create a CRD manually. The platform engineer must determine whether the API type exists, whether a controller is installed, and which namespace and fields the operator expects.
:::

## What you need to know

### Kubernetes APIs can be extended

Kubernetes exposes built-in resource types such as Pods, Services, and Deployments through an API. A CustomResourceDefinition (CRD) registers an additional resource type with the API server. Once established, clients can use that type with familiar operations such as `get`, `describe`, `create`, and `delete`, subject to authorization. A custom resource is an instance of that registered type. It contains data shaped by the CRD’s schema and is stored through the Kubernetes API.

The CRD defines the group, names, scope, versions, and schema for the type. The group and plural name form part of the API path. A namespaced resource belongs to a namespace; a cluster-scoped resource does not. The schema can validate fields and describe versions. The API server can reject an object that violates the schema before any controller acts. This makes schema discovery a practical first step when a manifest is rejected.

### A CRD does not implement behavior

A CRD provides an API shape. A controller provides behavior. Operators commonly combine one or more custom resource types with controllers that observe those objects and reconcile related resources. A certificate request object does not itself issue a certificate. An operator must be running, have the required permissions, and be configured to contact or use its backing issuer.

Controllers use a reconciliation loop. They compare desired state in the API with observed state and take actions to reduce the difference. Status fields and events report progress or errors, but exact fields are specific to each API. A custom object that exists may still be invalid for the controller, lack a referenced issuer, or be blocked by policy. Read the installed CRD and the operator’s own documentation rather than assuming that a familiar field name has universal meaning.

### Discover types before creating objects

`kubectl api-resources` lists resource names, API groups, scope, and supported verbs. `kubectl get crd` lists installed definitions. `kubectl explain` can display fields when the API schema publishes them. These commands answer different questions: a CRD can be installed but not yet established, a resource may be discoverable but inaccessible to your identity, and a field may be accepted by the API but have operator-specific semantics.

Check API discovery first, then inspect the CRD, then inspect an existing example or official operator documentation. Use `kubectl describe` on a custom resource to view status and events. Check the controller Deployment and its logs when the object is accepted but does not progress. Avoid installing an operator into a production cluster merely to make a task’s missing type appear. CRDs and controllers affect shared API surface and cluster permissions.

### Versioning and lifecycle require care

A CRD may serve one or several API versions. The `served` and `storage` settings govern which versions the API serves and stores. Conversion may be required when versions have different schemas. Removing a CRD removes its API type and can make its custom objects inaccessible through that API. Treat CRD upgrades and deletion as lifecycle changes, not harmless manifest cleanup.

An operator’s scope and permissions matter. Some controllers watch one namespace; others watch the whole cluster. Their installation manifests may create cluster roles, webhooks, and additional CRDs. Review the official installation source and the actual resources before applying them. In a timed task, the requirement is usually to use an already installed extension correctly, not to bootstrap an unreviewed controller.

## How it works in practice

The team expects a namespaced `CertificateRequest` in `media-test`. Discover the API without assuming a plural or group:

```sh
kubectl get crd
kubectl api-resources --api-group=certificates.example.io
kubectl get crd certificaterequests.certificates.example.io -o yaml
kubectl explain certificaterequest --api-version=certificates.example.io/v1
```

The sample group above is illustrative. In the actual cluster, substitute the discovered group and resource name. Confirm scope and served version from the CRD. Then inspect the namespace and controller:

```sh
kubectl get certificaterequests -A
kubectl -n media-test describe certificaterequest checkout-tls
kubectl -n operator-system get deploy,pods
kubectl -n operator-system logs deploy/certificate-controller --tail=80
```

Suppose the object reports that the referenced issuer is not found. The API server accepted its schema, so this is not a CRD registration failure. Check the issuer resource’s scope and exact name, then correct the reference according to the operator documentation. Apply a small manifest only after checking required fields:

```yaml
apiVersion: certificates.example.io/v1
kind: CertificateRequest
metadata:
  name: checkout-tls
  namespace: media-test
spec:
  issuerRef:
    name: internal-test
    kind: Issuer
  dnsNames:
    - checkout.test.example
```

This example illustrates the workflow and is not a universal CertificateRequest schema. The group, kind, and fields vary by installed extension. After applying, inspect `status`, events, and the expected output resource. If the controller remains idle, verify its health and watch scope rather than repeatedly recreating the custom object.

| Component | Responsibility | Diagnostic question |
|---|---|---|
| CRD | Registers type and schema | Does API discovery list the type and version? |
| Custom resource | Stores one desired configuration | Is this object valid and in the right scope? |
| Controller or operator | Reconciles desired state | Is a healthy controller watching this object? |
| Generated resource | Output created by reconciliation | Did the controller create or update the expected object? |

Treat a custom resource as an API contract with its own lifecycle. Before applying an example manifest, inspect the installed CRD for its served versions, scope, and schema. A resource can be namespaced or cluster-scoped, and the same-looking object name does not tell you which scope applies. Check whether the operator is installed and healthy, then read its status conditions and events after creating the custom resource. The CRD makes the type available to the API server; the controller is the component that observes objects and performs reconciliation. If the controller is absent or failing, the object can be accepted by the API and still have no practical effect. Plan upgrades with the operator's documented compatibility and conversion behavior.

:::warning Common pitfalls
- **Assuming a CRD is a controller.** The API type can exist while no process implements its behavior.
- **Guessing the API group or plural.** Discover resources and inspect the CRD first.
- **Treating every custom resource as namespaced.** Read the CRD’s scope before choosing a namespace.
- **Copying a sample from another operator version.** Check the installed served version and schema.
- **Deleting a CRD to clean up one object.** This can affect every custom object of that type.
- **Recreating an accepted object when reconciliation is blocked.** Read status, events, controller health, and referenced objects.
:::

:::exam-lens Exam focus
- Distinguish a CRD, a custom resource, and the controller that acts on it.
- Discover resource group, plural, scope, and version with kubectl.
- Explain why an accepted object may remain unreconciled.
- Inspect status and controller health before changing an extension installation.
:::

:::predict A namespaced report custom resource is accepted but has no status update; the controller log records a forbidden update on that resource kind. What should the administrator inspect next?
Inspect the controller ServiceAccount’s Role or ClusterRole bindings for the specific update permission on the report resource, scoped to the namespace where possible.
:::

```oca-lab
{
  "id": "ckad-41-report-controller-triage",
  "type": "branch",
  "title": "Trace a stalled report resource",
  "start": "accepted",
  "nodes": {
    "accepted": {"prompt": "The report custom resource exists, but status has not changed. The controller is running. What evidence do you collect before proposing a change?", "choices": [
      {"label": "Inspect the stored object, events, and controller log for the same object and timestamp", "verdict": "best", "outcome": "You can separate validation, reconciliation, and downstream failures.", "explain": "Acceptance alone does not prove reconciliation. Correlated object state, events, and controller output identify the stage that stopped.", "next": "forbidden"},
      {"label": "Delete and recreate the custom resource immediately", "verdict": "avoid", "outcome": "The failure may recur and useful evidence may be lost.", "explain": "Recreation does not diagnose a delayed or denied reconciliation. Capture current evidence first."}
    ]},
    "forbidden": {"prompt": "The controller log identifies a forbidden status update on the report kind. Which follow-up is appropriate?", "choices": [
      {"label": "Grant the controller cluster-admin so reconciliation can proceed", "verdict": "avoid", "outcome": "This grants unrelated authority and obscures the exact missing permission.", "explain": "One denied operation does not justify broad access. Confirm the ServiceAccount, verb, resource, and scope."},
      {"label": "Inspect ServiceAccount bindings for the narrow status update permission, then propose a scoped reviewed correction", "verdict": "best", "outcome": "The investigation follows the explicit authorization failure with least-scope evidence.", "explain": "Verify the binding and resource scope, then observe whether the same object reconciles after an approved correction."}
    ]}
  }
}
```

## Summary

- CRDs extend API discovery and define a type’s schema.
- Custom resources are instances of that type.
- Controllers supply reconciliation behavior and may be packaged as operators.
- Discovery, schema validation, authorization, and reconciliation are separate stages.
- Treat extension installation and CRD removal as cluster lifecycle changes.
