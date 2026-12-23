---
id: cka-l-1.4b
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.4]
lang: en
title: "Kustomize overlays for environment differences"
summary: "Use Kustomize bases and overlays to render environment specific manifests without Helm charts."
origin: ai-draft
sources:
  - url: https://kubernetes.io/docs/tasks/manage-kubernetes-objects/kustomization/
    title: "Declarative Management of Kubernetes Objects Using Kustomize (Kubernetes)"
    checked: 2026-12-23
    expect: ["Declarative Management of Kubernetes Objects Using Kustomize"]
  - url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_diff/
    title: "kubectl diff (Kubernetes)"
    checked: 2026-12-23
    expect: ["kubectl diff", "kustomize"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Change ticket: eliminating YAML copy drift across three environments
An application team maintains separate directories of raw Kubernetes YAML for `dev`, `staging`, and `production`. Every time someone updates a container port, liveness probe, or security context in `staging`, they must copy the edit into the other two directories by hand. Twice in the last quarter, production shipped without an updated probe path. You are asked to consolidate the shared manifests into a single Kustomize `base/` directory and keep only environment differences (namespace, replica count, image tag, and resource limits) inside small overlays.
:::

## Bases hold the shared, environment-neutral definition

Kustomize is built directly into `kubectl` (via `-k` and `kubectl kustomize`), so no separate client binary is required in the CKA exam environment or on minimal jump hosts. Unlike templating tools that inject placeholders such as `{{ .Values.replicas }}` into YAML, Kustomize operates on **valid, plain Kubernetes manifests**. Every base file can be validated, read, and applied on its own.

A standard directory layout separates shared resources from environment-specific overrides:

```text
app/
├── base/
│   ├── kustomization.yaml
│   ├── deployment.yaml
│   ├── service.yaml
│   └── configmap.yaml
└── overlays/
    ├── staging/
    │   ├── kustomization.yaml
    │   └── patch-replicas.yaml
    └── production/
        ├── kustomization.yaml
        └── patch-replicas.yaml
```

The `base/kustomization.yaml` lists the shared manifests under `resources:`. Keep the base strictly environment-neutral: avoid hardcoding production replica counts, staging hostnames, or customer-specific secrets in the base. Pull requests that change application behavior modify `base/` once, and every overlay inherits that change automatically.

## Overlays layer namespaces, transforms, and patches

An overlay directory contains its own `kustomization.yaml` that references `../../base` under `resources:` and declares only what differs for that environment. Kustomize offers several focused transformers that cover most day-to-day adjustments without writing full patch documents:

- `namespace`: places every namespaced object rendered from the base into the target namespace (for example, `staging` or `production`).
- `namePrefix` and `nameSuffix`: prepend or append strings to resource names, useful when deploying two instances into the same namespace.
- `labels` (or legacy `commonLabels`): add consistent environment labels across resources. Note that changing selector labels on an existing Deployment can be immutable and trigger an error during `kubectl apply`.
- `images`: rewrite container image repository names, tags, or digests centrally without editing Deployment YAML directly.
- `replicas`: override `spec.replicas` on named Deployments or StatefulSets.

When you need finer control over fields such as resource requests, environment variables, or probe settings, use the `patches:` list. Kustomize supports both **strategic merge patches** (partial YAML matching the object's `apiVersion`, `kind`, and `metadata.name`) and **JSON 6902 patches** (explicit `op: replace`, `add`, or `remove` operations targeting a JSON Pointer path).

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: staging
resources:
  - ../../base
images:
  - name: registry.example.com/payments/api
    newTag: v2.4.1-rc2
replicas:
  - name: payments-api
    count: 2
patches:
  - path: patch-resources.yaml
```

Keep `patch-resources.yaml` minimal so code reviewers can see exactly which fields differ from the base. Small diffs make environment reviews fast and catch unintended edits before anything reaches production.

## Generators produce content-hashed ConfigMaps and Secrets

A subtle operational problem with plain `ConfigMap` objects is that Pods mounting a ConfigMap as a volume or environment variable do not automatically restart when the ConfigMap data changes in place. Kustomize solves this with `configMapGenerator` and `secretGenerator`.

When you define a ConfigMap through `configMapGenerator`, Kustomize appends a short hash derived from its contents to the generated ConfigMap name (for example, `app-config-8k2m9f4t7b`) and updates every matching reference inside your Deployments and Pods automatically. When a value changes in Git, the next `kubectl apply -k` creates a new hashed ConfigMap and updates the Deployment Pod template, triggering a clean rolling update automatically.

:::warning Avoid namePrefix surprises with hardcoded DNS or scripts
Enabling `namePrefix: staging-` renames a Service from `payments-api` to `staging-payments-api`. Kustomize updates internal manifest references it understands, but external ingress annotations, application config strings, and monitoring queries referencing `payments-api` literally will break. Test rendered output carefully before adopting prefixes on existing workloads.
:::

## Render and diff before applying overlays

Treat Kustomize with the same render-first discipline as Helm. Never run `kubectl apply -k` blindly on a production overlay when you can inspect the exact YAML and compare it against live cluster state first:

```bash
kubectl kustomize overlays/staging/ | head -60
kubectl diff -k overlays/staging/
kubectl apply -k overlays/staging/
kubectl rollout status deployment/payments-api -n staging
```

`kubectl kustomize` renders the complete manifest bundle locally without touching the API server. `kubectl diff -k` sends a server-side dry run against the active cluster and prints a unified line-by-line diff of what would change. If an overlay patch targets a Deployment name that does not exist in the base, Kustomize reports the error at render time instead of silently creating an incomplete object.

| Dimension | Helm | Kustomize |
|---|---|---|
| Authoring model | Go templates + `values.yaml` | Plain YAML base + overlay patches |
| Built into `kubectl`? | No (separate `helm` CLI) | Yes (`kubectl apply -k`, `kubectl kustomize`) |
| In-cluster release history | Yes (Secrets supporting `helm rollback`) | No (relies on Git / CI history for rollback) |
| Primary strength | Packaging complex third-party apps and operators | Customizing owned manifests and GitOps environments |

:::predict You change one key inside a ConfigMap managed by `configMapGenerator` and run `kubectl apply -k overlays/staging/`. Why does the Deployment immediately start a rolling update even though `deployment.yaml` was not edited?
Kustomize hashes the updated ConfigMap data into a new resource name and rewrites the reference inside the Deployment's Pod template. Because the Pod template changed, the Deployment controller initiates a rolling update automatically.
:::

## Choose Helm vs Kustomize intentionally

Both tools appear under the same CKA objective because production platforms routinely combine them. Use **Helm** when installing packaged third-party components (such as ingress controllers, monitoring stacks, or operators) that ship parameterized charts and benefit from in-cluster release tracking and `helm rollback`. Use **Kustomize** when managing your own team's application manifests across environments without introducing a templating language. Many teams even render a Helm chart once and apply a small Kustomize post-render overlay for cluster-specific compliance labels or resource tweaks.

Avoid mixing manual `kubectl edit` calls, Helm upgrades, and Kustomize applies on the same live Kubernetes object. Assign one clear source of truth per object so controllers and automation pipelines never overwrite each other's fields.

## Troubleshooting common overlay and patch errors

When `kubectl kustomize` fails to render an overlay, read the error message line by line because Kustomize rejects ambiguous or missing targets immediately:

- **No resource matches patch target**: verify that the `apiVersion`, `kind`, and `metadata.name` inside your strategic merge patch match the base object verbatim, including any `namePrefix` applied in a parent kustomization.
- **Immutable selector errors on apply**: adding `commonLabels` or changing selector labels updates `spec.selector.matchLabels` on existing Deployments, which Kubernetes forbids in place. Use `labels` with `includeSelectors: false` when adding metadata labels to already-running workloads.
- **Missing base path**: paths inside `resources:` are relative to the directory containing `kustomization.yaml`. Confirm `../../base` points to a directory that itself contains a valid `kustomization.yaml`.
- **Stale ConfigMap after editing source files**: if a Deployment mounts a ConfigMap referenced by a plain `resources:` entry rather than `configMapGenerator`, changing a key updates the ConfigMap in etcd without restarting Pods. Migrate that ConfigMap into `configMapGenerator` when you want automatic content-hashed rolling updates.

When validating overlays inside CI, run `kubectl kustomize <overlay>` and pipe the rendered YAML into `kubectl apply --dry-run=server -f -` (or run `kubectl diff -k <overlay>` against a target cluster). Catching schema errors and missing fields during pull request review keeps broken overlays out of deployment pipelines.

:::exam-lens Know the -k flag and kustomization.yaml fields
During the exam, remember `kubectl apply -k <dir>`, `kubectl delete -k <dir>`, `kubectl diff -k <dir>`, and `kubectl kustomize <dir>`. Be comfortable writing a small `kustomization.yaml` with `resources`, `namespace`, `images`, `replicas`, `patches`, or `configMapGenerator`. Always inspect the rendered output with `kubectl kustomize` before applying, then confirm live Pod readiness and namespace placement.
:::
