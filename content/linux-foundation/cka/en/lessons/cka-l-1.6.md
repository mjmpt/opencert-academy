---
id: cka-l-1.6
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.6]
lang: en
title: "CustomResourceDefinitions: extending the API"
summary: "Declare custom resources with CustomResourceDefinitions and understand schema validation and versions."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/
    title: "CustomResourceDefinitions (Kubernetes)"
    checked: 2026-12-23
    expect: ["CustomResourceDefinition"]
  - url: https://kubernetes.io/docs/concepts/extend-kubernetes/operator/
    title: "Operator pattern (Kubernetes)"
    checked: 2026-12-23
    expect: ["operator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Platform ticket: defining a validated Application resource type
A platform engineering team wants application teams to declare a service's image, replica count, and environment tier using a single custom object called `Application` instead of maintaining boilerplate manifests. Before writing any controller logic, they need a `CustomResourceDefinition` (CRD) registered with the Kubernetes API server that validates required fields, enforces a minimum replica count, and uses namespace scope so standard RBAC and ResourceQuotas apply cleanly.
:::

## CRDs register new resource types with the API server

A **CustomResourceDefinition** (`apiextensions.k8s.io/v1`) extends the Kubernetes API dynamically without recompiling or restarting `kube-apiserver`. Once you apply a CRD manifest, the API server exposes a new REST endpoint, validates submitted instances, persists them in `etcd`, enforces RBAC rules, and makes the new resource immediately discoverable via `kubectl`.

A CRD defines five core identity properties:

- `spec.group`: the API group name (for example, `platform.example.com`). The CRD's `metadata.name` **must** follow the exact format `<plural>.<group>`, such as `applications.platform.example.com`.
- `spec.scope`: either `Namespaced` (objects live inside namespaces and obey namespace RBAC and quotas) or `Cluster` (objects are cluster-wide, suitable for platform definitions like storage classes or cluster policies).
- `spec.names`: includes `kind` (CamelCase singular, e.g., `Application`), `plural` (lowercase plural used in API URLs, e.g., `applications`), optional `singular`, and optional `shortNames` (e.g., `["app", "apps"]`) for fast CLI lookup.
- `spec.versions`: a list of API versions (such as `v1alpha1`, `v1beta1`, or `v1`) supported by this resource.

Remember one fundamental distinction: **registering a CRD creates storage and an API endpoint, not runtime behavior**. If you create an `Application` custom resource before deploying a controller or operator that watches it, Kubernetes happily stores the YAML in etcd, and nothing else happens. Controllers reconcile custom resources into real Pods, Services, and ConfigMaps.

## Structural schemas validate custom resources at apply time

In `apiextensions.k8s.io/v1`, every served version **must** define a structural **OpenAPIV3 schema** (`schema.openAPIV3Schema`). Structural schemas reject invalid or mistyped fields right at the API boundary, before a controller ever reads the object.

```yaml
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: applications.platform.example.com
spec:
  group: platform.example.com
  scope: Namespaced
  names:
    kind: Application
    plural: applications
    singular: application
    shortNames:
      - myapp
  versions:
    - name: v1beta1
      served: true
      storage: true
      schema:
        openAPIV3Schema:
          type: object
          required: ["spec"]
          properties:
            spec:
              type: object
              required: ["image", "replicas"]
              properties:
                image:
                  type: string
                replicas:
                  type: integer
                  minimum: 1
                  maximum: 20
                tier:
                  type: string
                  enum: ["dev", "staging", "prod"]
      additionalPrinterColumns:
        - name: Image
          type: string
          jsonPath: .spec.image
        - name: Replicas
          type: integer
          jsonPath: .spec.replicas
```

Adding `additionalPrinterColumns` improves day-to-day operations by letting `kubectl get applications` display the image and replica count directly in the summary table instead of showing only `NAME` and `AGE`.

| CRD field | Purpose | Common mistake |
|---|---|---|
| `metadata.name` | Unique identifier of the CRD | Must equal `<spec.names.plural>.<spec.group>` exactly |
| `spec.scope` | `Namespaced` or `Cluster` | Setting `Cluster` for team-owned resources breaks namespace isolation |
| `versions[].served` | Enables/disables the version over HTTP | Setting `served: false` blocks clients trying to read that version |
| `versions[].storage` | Marks the version stored in `etcd` | **Exactly one** version in the list may have `storage: true` |
| `openAPIV3Schema` | API server input validation | Forgetting `required` or `minimum` lets bad instances enter etcd |

## Managing multiple versions safely

Over time, platform APIs evolve. A CRD may serve `v1beta1` alongside a newer `v1` version so existing teams can migrate gradually without downtime. Inside `spec.versions`, multiple entries may have `served: true`, but **exactly one** entry can have `storage: true` at any time.

Kubernetes persists every custom resource in etcd using whichever version is marked `storage: true`. When a client requests a different served version, the API server converts the object on the fly (either preserving fields through default `None` conversion when schemas match, or calling a conversion webhook when field structures change). Before removing an older version from a CRD, migrate all stored objects to the new storage version and update `status.storedVersions` safely.

## Creating and inspecting custom resource instances

Once the CRD is applied and shows `Established=True` in its conditions, verify that Kubernetes advertises the new kind and create an instance:

```bash
kubectl apply -f application-crd.yaml
kubectl get crd applications.platform.example.com
kubectl api-resources | grep -i platform.example.com
kubectl apply -f sample-app.yaml
kubectl get myapp -n payments
```

If someone applies a manifest with `replicas: 0` or `tier: "sandbox"`, the API server rejects the request immediately with a clear validation error pointing to the failing schema rule.

:::warning Deleting a CRD deletes every custom resource instance
Running `kubectl delete crd applications.platform.example.com` removes the API definition **and automatically garbage-collects every `Application` object across all namespaces**. In production, export existing custom resource manifests first and verify that no active operator or application depends on the CRD before deleting it.
:::

:::predict An operator defines a CRD with two versions: `v1beta1` (`served: true`, `storage: true`) and `v1` (`served: true`, `storage: true`). What happens when you run `kubectl apply` on that CRD?
The API server rejects the CRD. Every `CustomResourceDefinition` must designate **exactly one** version with `storage: true` so etcd has an unambiguous storage format.
:::

## Scope, RBAC, and exam discovery commands

Remember that RBAC does not automatically grant ordinary users access to a newly installed CRD. Platform administrators must create Roles or ClusterRoles referencing the new `apiGroups` (for example, `platform.example.com`) and `resources` (the plural name, `applications`), or use aggregated ClusterRole labels to fold read access into `view`.

Custom resources also integrate cleanly with standard Kubernetes metadata and lifecycle features. You can attach labels, annotations, `ownerReferences`, and `finalizers` to custom resource instances, filter them with `-l` label selectors in `kubectl get`, and inspect them with `-o jsonpath` or `-o yaml`. When writing manifests for a custom resource instance, `apiVersion` combines `spec.group` and the version name (`platform.example.com/v1beta1`), and `kind` matches `spec.names.kind` (`Application`).

Status subresources deserve brief attention as well. Many production CRDs enable `subresources.status: {}` inside a version entry so that controllers updating `.status` do not overwrite user-authored fields in `.spec`, and so RBAC can grant users read/write access to `.spec` while restricting `.status` updates exclusively to the operator's ServiceAccount.

When exploring an unfamiliar cluster during troubleshooting or an exam task, start with discovery commands rather than guessing resource names or versions:

- `kubectl get crds` lists every registered CustomResourceDefinition in the cluster.
- `kubectl api-resources --api-group=<group>` shows exact plural names, shortNames, API versions, and whether each resource is namespaced.
- `kubectl explain <resource>.spec --recursive` prints the OpenAPIV3 schema directly from the live API server so you can check required fields and types without leaving your terminal.
- `kubectl get <plural> -A` lists instances across all namespaces when you are unsure which team namespace owns a resource.

Remember to verify `Established=True` on a newly applied CRD using `kubectl describe crd <name>` before scripting instance creation, because the API server needs a moment to finish serving the new REST endpoint. If a CRD reports `NamesAccepted=False`, inspect the condition message for a naming collision with an existing CRD or built-in Kubernetes resource in the same API group or `shortNames` list.

When auditing CRD health across a cluster, keep an eye on `status.storedVersions` inside `kubectl get crd <name> -o yaml`. If an older deprecated version still appears in `status.storedVersions` even after you switched `storage: true` to a newer version, existing custom resources stored in etcd have not yet been read and rewritten under the new version.

:::exam-lens Use kubectl explain and check CRD scope
On the CKA exam, you may need to inspect existing CRDs, extract their versions or schema fields, list custom resources across namespaces, or author a simple `CustomResourceDefinition` manifest. Lean on `kubectl get crds`, `kubectl api-resources`, and `kubectl explain` to confirm exact field names, plural conventions, and `Namespaced` versus `Cluster` scope.
:::
