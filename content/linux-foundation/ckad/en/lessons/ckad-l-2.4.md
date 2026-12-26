---
id: ckad-l-2.4
exam: ckad
exam_version: CKAD curriculum v1.37; exam environment Kubernetes v1.37
objective_ids:
- ckad-2.4
lang: en
title: Overlaying environment changes with Kustomize
summary: Overlaying environment changes with Kustomize. Use a deliberate change, inspect
  the resulting resources, and verify the outcome.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/manage-kubernetes-objects/kustomization/
  title: Declarative management with Kustomize
  checked: '2026-12-12'
  expect:
  - kubectl apply with --kustomize or -k flag
- url: https://kubernetes.io/docs/concepts/overview/working-with-objects/
  title: Kubernetes objects
  checked: '2026-12-12'
  expect:
  - Kubernetes objects are persistent entities in the Kubernetes system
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
A healthcare software team deploys the same web service to test and production. The base manifests should stay common, while production needs a different replica count, image tag, and public hostname. The deployment ticket asks you to use Kustomize so the environment-specific changes remain reviewable and do not fork the entire manifest set.
:::

## What you need to know

Kustomize customizes Kubernetes objects from YAML without requiring a template language. A kustomization.yaml file names resources and describes transformations or patches. The base holds common resources. An overlay references a base and adds environment-specific changes. This arrangement makes the relationship visible: production is built from the same application definitions plus a small, explicit set of differences.

The kubectl command supports Kustomize directly. kubectl kustomize renders a directory without applying it. kubectl apply -k builds and applies the directory. Rendering first is valuable during review because it shows the final object after patches, name prefixes, labels, and image substitutions. The output is still ordinary Kubernetes YAML, which the API server validates when submitted.

A resource entry can point to a manifest file or another directory containing its own kustomization file. A base should describe reusable resources, not contain production-only decisions. An overlay can set a namespace, add common labels, change an image, or apply a strategic merge or JSON patch. Choose the narrowest patch that changes the intended fields. Large patches that copy the entire object obscure the base and can drift when the base evolves.

Kustomize transformations operate on structured Kubernetes fields. The images transformer updates image references without editing the original Deployment. A patch can change replicas or a Service field. A namePrefix can distinguish resource names, but references between objects need to remain consistent. Kustomize understands many built-in API kinds. For custom resource schemas, patch behavior may need configuration because merge semantics depend on the resource structure.

Kustomize does not install a package repository or maintain Helm-style release history. It builds a desired set of manifests from files in a directory. Kubernetes controllers then reconcile those objects. This makes Kustomize suited to declarative environment overlays. It also means rollback typically uses version control or a prior rendered configuration, not a Kustomize release rollback command.

## How it works in practice

```text
apps/catalog/base/kustomization.yaml
apps/catalog/base/deployment.yaml
apps/catalog/base/service.yaml
apps/catalog/overlays/production/kustomization.yaml
apps/catalog/overlays/production/replicas-patch.yaml
```

The base kustomization lists the common resources. The production overlay can refer to `../../base`, set a namespace, change the image, and apply the replica patch. For example:

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: production
bases:
  - ../../base
images:
  - name: example.invalid/catalog
    newTag: "2.8.4"
patches:
  - path: replicas-patch.yaml
```

Use the API version and fields supported by the installed kubectl version and the current Kustomize documentation. Render first with `kubectl kustomize apps/catalog/overlays/production`. Inspect names, namespace, selector labels, replica count, and image tag. After review, run `kubectl apply -k apps/catalog/overlays/production`. Confirm the target context and then inspect rollout status. Rendering performs no API write; applying does.

A small patch can set `spec.replicas: 4` on the Deployment. Keep the patch tied to the correct kind and resource name. If the directory has no valid kustomization file, the build cannot determine which resources to include. Do not replace the base file with production copies, because that removes the shared source relationship.

| Approach | Main input | Useful when |
|---|---|---|
| Kustomize base and overlay | YAML resources plus kustomization files | Environments share resources with small differences |
| Helm release | Chart templates plus values | An existing packaged chart has a lifecycle |
| Direct manifest apply | Individual YAML files | A small, uncustomized object set is sufficient |

The example uses a shared base and a production overlay. Keep the directory layout in version control. The base includes a Deployment and Service. The overlay increases replicas, changes the image tag, and sets a production label. Rendering the overlay is a read-only step. Review the rendered result before applying it to the production context.

Use kubectl config current-context and kubectl config view --minify to confirm which cluster and namespace are targeted. Kustomize can specify a namespace in its configuration, but the kubeconfig context still determines the cluster. Render with kubectl kustomize overlays/production and inspect the final metadata, selectors, container image, ports, and replica count. Then apply with kubectl apply -k overlays/production.

After apply, use kubectl rollout status deployment/web and kubectl get services to inspect convergence. If a patch changed a selector, ensure it still matches Pod template labels. If an image tag is wrong, the rendered manifest should catch it before the API request. If the service hostname is managed by another controller, Kustomize only sets the object fields; it does not guarantee external DNS propagation.

The comparison table distinguishes Kustomize from adjacent workflows. It is not a package manager and it does not replace controllers. A base and overlay are source organization. The rendered YAML is the desired configuration sent to the API. Controller status is the runtime result. Keeping those layers separate makes troubleshooting faster.

Common task wording includes customize, overlay, patch, or apply a directory. Those clues point to kubectl -k or kubectl kustomize. If asked to inspect without changing the cluster, render only. If asked to deploy, apply the overlay. A path must contain a valid kustomization file; pointing kubectl at a random YAML file with -k will fail because the flag expects a Kustomize directory.

Review patches for accidental scope. A common labels transformation can affect selectors if configured to include selector fields. Changing a Deployment selector may be rejected because it is immutable. A namespace transform does not move cluster-scoped resources into a namespace. Resource generators may create ConfigMaps or Secrets, so inspect generated names and references in the final output.

The safe workflow is deterministic: choose the environment directory, render it, review the final objects, apply that same directory, and inspect controller state. Keep overlays small enough that reviewers can identify the differences quickly. When a production-only value becomes common, move it into the base deliberately and remove the redundant patch. This avoids two competing sources of truth.

Kustomize generators can create ConfigMaps and Secrets from literals or files. Generated names may include a content hash, helping a workload detect a changed configuration reference after an update. If a task specifies an exact object name, verify the generator options and rendered output. A generated object is still a Kubernetes API object, so RBAC and namespace rules continue to apply.

Patch choice affects maintainability. A strategic merge patch expresses a partial object and merges lists according to Kubernetes schema behavior for built-in kinds. A JSON patch applies explicit operations to paths. For a simple image change, the images field is clearer than replacing a whole container list. For a precise field update, a small patch makes intent easier to review. Always render to confirm the final result.

Kustomize bases can be nested, but avoid deep chains that make the final configuration hard to trace. An overlay should explain why its values differ. If test and production differ in only an image and replica count, represent those changes directly. If they require fundamentally different architectures, separate resource definitions may be clearer than an intricate patch set.

Applying Kustomize uses kubectl’s normal authentication, context, admission, and API validation behavior. A build does not bypass policy. A patch that creates a privileged Pod can still be rejected by admission. A namespace mismatch can still direct a namespaced object to an unintended target. Review both the transformed YAML and the current kubeconfig context before applying.

For a rollback, return the overlay to a known prior commit and reapply it, or use the deployment system’s established revision mechanism. Kustomize itself does not store a release history. Keep generated output out of source control unless the team intentionally reviews generated artifacts. The source of truth is the base, overlay, and referenced patches that recreate the output.

If apply reports no change, that means the desired object representation matched the API state for the operation. It does not prove that the application is healthy. Read the Deployment’s conditions, Pod events, and Service endpoints. If the rendered manifest is correct but runtime behavior is wrong, investigate scheduling, image availability, configuration, and readiness rather than repeatedly editing the overlay.

:::predict The staging overlay renders the expected replica count, but its output also changes the production namespace. Is the correct next step to apply the overlay because the replica value is right?
No. The rendered namespace is concrete evidence that the overlay targets the wrong environment. Review the base and overlay transformations, render staging again, and confirm the namespace and all changed fields before applying. A correct replica count cannot make an incorrect target safe.
:::

:::warning Common pitfalls
- Editing the base when only one environment should change. Use a targeted overlay.
- Applying before reviewing rendered output. Render the target directory and inspect the final objects.
- Treating a render as a deployment. Use apply only when the task asks to change the cluster.
- Assuming an overlay chooses the cluster. Confirm the kubectl context and namespace.
- Replacing whole objects for a small change. Keep patches limited and check selectors.
:::

:::exam-lens Exam focus
- Recognize a kustomization directory and choose kubectl kustomize or kubectl apply -k.
- Explain the relationship between a reusable base and an environment overlay.
- Render and review final manifests before applying them.
- Verify controller convergence after the API accepts the objects.
:::

## Summary

- Kustomize builds customized Kubernetes objects from YAML.
- Bases hold shared resources and overlays hold environment differences.
- Rendering is read-only; applying submits the rendered objects.
- Kustomize does not provide Helm-style release history.
