---
id: cgoa-l-025
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-tooling-1
lang: en
title: Choose a manifest format that fits the release workflow
summary: Compare plain YAML, Kustomize overlays, and Helm charts against review, reuse, and release needs.
origin: ai-draft
sources:
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/kustomize/
  title: Kustomize (Argo CD)
  checked: '2026-12-13'
  expect:
  - If the kustomization.yaml file exists
  - Kustomize patches
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/helm/
  title: Helm (Argo CD)
  checked: '2026-12-13'
  expect:
  - Helm
  - valueFiles
- url: https://fluxcd.io/flux/components/kustomize/kustomizations/
  title: Kustomization (Flux)
  checked: '2026-12-13'
  expect:
  - .spec.path is an optional field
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
A regional health network operates a patient portal in three Kubernetes clusters. The service uses the same Deployment structure everywhere, but production has a stricter replica count and a different ingress hostname. The platform team needs to choose whether to maintain copied YAML, use Kustomize overlays, or package the application as a Helm chart without obscuring what each cluster will receive.
:::

## What you need to know

### The formats solve different problems

A Kubernetes manifest is a declarative description of an object such as a Deployment, Service, or ConfigMap. Plain YAML is often the clearest choice for a small workload with few environment differences. Each object is visible directly, so reviewers can see the exact values. As duplication grows, keeping equivalent copies aligned becomes an operational burden. A security change applied to one copy may be missed in another.

Kustomize composes base resources with overlays and transformations. A base can describe common resources. An overlay can add a namespace, adjust a replica count, change an image, or apply a patch for one environment. The output remains Kubernetes YAML. This is useful when the team wants explicit environment deltas and does not need a general templating language. Keep overlays narrow. If every field is patched differently, the base no longer communicates a meaningful common design.

Helm packages Kubernetes resources as a chart. Templates and values allow a chart to render different resource manifests for different installs. This supports reusable application packaging and configurable releases. The rendered YAML is the resource definition that the cluster receives. Reviewers should inspect both the chart templates and the selected values, or render the chart in the same way the delivery controller does. A values file alone does not show all defaults or template logic.

These tools are not mutually exclusive in every workflow. A team may use Helm to render upstream software and Kustomize for local configuration. The choice should reflect ownership, reuse, and review needs rather than fashion. A format does not provide application health checks, safe rollout strategy, or approval by itself. Those responsibilities belong to the controller configuration and operational process.

### Rendering is part of the change

A GitOps controller reads a source revision, identifies a directory or chart, renders the desired resources, and compares them with the managed system. Argo CD Applications identify a source repository, target revision, and path. When that path contains a Kustomize file, Argo CD renders it. Flux Kustomizations similarly refer to a source object and path, then build and apply the manifests. For Helm, the controller uses the chart and its values to produce Kubernetes resources.

Reproducibility depends on controlling inputs. Pin a reviewed Git revision or release artifact where the controller supports it. Record the chart version, source, values files, and relevant tool versions. Avoid depending on a moving branch or mutable artifact tag for a high-impact production rollout. If the source can change without a corresponding review in the deployment repository, the audit trail becomes harder to reconstruct.

Generated output is a useful review surface. It reveals the actual image, labels, ports, replicas, and policy fields after composition. It does not replace source review: a reviewer still needs to know whether a generated value came from an approved base, an overlay, or a chart default. Keep the rendering command and controller behavior aligned. A locally generated manifest that uses different flags or chart inputs can provide false confidence.

### Environment separation and reuse

Use one base plus overlays when environments share most resources and differ in a small set of explicit fields. Use a chart when teams need a reusable package with documented inputs, versioned releases, and defaults. Use plain manifests when direct visibility is more valuable than abstraction. In each case, place environment ownership and promotion rules in version control. Avoid duplicating an entire production tree merely to change a hostname.

A package format also affects who can safely make changes. Application teams may own chart values while a platform team owns the chart template. With Kustomize, platform engineers may own the base and service teams own overlays. Document the boundary. Otherwise a chart default may be changed to address one cluster and unexpectedly affect every consumer.

## How it works in practice

The health network keeps common Deployment and Service resources in a base. Staging and production overlays carry only approved environment settings. The production overlay uses an explicit patch for replica count and a replacement for the portal hostname. A reviewer can trace each production difference to a file in that overlay.

A simplified layout could be:

```text
portal/
  base/
    deployment.yaml
    service.yaml
    kustomization.yaml
  overlays/
    staging/kustomization.yaml
    production/kustomization.yaml
```

The production Kustomize file might name its base and add a patch. Exact patch syntax depends on the chosen Kustomize API version and resource shape, so the team validates it with the version used by its controller. A local render is then compared with the expected change:

```sh
kubectl kustomize portal/overlays/production
```

For Argo CD, an Application can point to the production overlay directory. For Flux, a Kustomization can reference a GitRepository source and set `spec.path` to that directory. The controller performs its own render and reconciliation. The local command is a diagnostic aid, not the deployment authority.

Before merging, the reviewer checks that the rendered production Deployment uses the intended image digest, replica count, namespace, and security settings. The reviewer also checks that the Service selector still matches the pod labels and that no unrelated resource disappeared. If pruning is enabled in the controller, deletion from rendered output can remove a managed object. A change that deletes a resource deserves the same scrutiny as one that creates it.

Suppose the portal instead comes from a vendor Helm chart. The team records the chart source and version, stores production values in the repository, and verifies the controller's rendered resources. It does not assume that a values file lists every effective setting. The chart may supply defaults or conditional resources. A version upgrade is reviewed as a rendered diff, with special attention to changed labels, API versions, probes, and resource names.

After the change merges, the delivery controller reports source revision and reconciliation status. The operator checks both the controller's health and application-level telemetry. A successful render only proves that the manifest construction succeeded. It does not prove that the portal can authenticate patients or that its database migration was safe.

## Comparison

| Format | Good fit | Review focus | Common cost |
|---|---|---|---|
| Plain YAML | Small, mostly identical configuration | Every object and field | Duplication as environments grow |
| Kustomize | Shared resources with explicit overlays | Base plus rendered overlay diff | Patches can become hard to follow |
| Helm chart | Reusable package with configurable inputs | Chart version, templates, values, rendered output | Template logic can hide effective values |

:::predict A production overlay renders three replicas and an image digest that matches the approved release. The staging overlay renders correctly, but production reports an unknown field after a patch change. The base YAML validates by itself. Which evidence should the reviewer compare before changing the base or reverting the release?
Compare the rendered production output, the patch target and schema expectations, and the exact source revision used by the reconciler. A valid base does not prove that an overlay patch is valid or that it targets the intended resource. The staging result narrows the likely difference to environment-specific inputs, but does not identify which input is wrong. Review the rendered result for production and test the patch against the same revision and resource identity. Keep the shared base intact unless evidence shows the defect is there. Record the correction in the overlay so the environment difference remains reviewable.
:::

:::warning Common pitfalls
- **Treating a values file as the complete manifest.** Render the chart with the exact version and values used by the controller.
- **Copying whole environments.** Prefer a shared base when most resources are identical, then review the small environment-specific delta.
- **Using broad patches without checking their target.** Confirm the rendered object and ensure the patch did not affect unrelated workloads.
- **Assuming successful rendering means a safe rollout.** Inspect deletion, replacement, availability, and application health separately.
- **Using different local and controller tool versions.** Match relevant versions and inputs so a local diff is meaningful.
:::

:::exam-lens Exam focus
- Compare raw manifests, Kustomize composition, and Helm packaging by how they express reuse and environment variation.
- Identify the actual resources produced after rendering, rather than judging a values or overlay file alone.
- Relate source revision and configuration path to the controller's rendered desired state.
- Recognize that packaging choice does not itself supply approval, health validation, or rollout safety.
:::

## Summary

- Plain YAML favors direct visibility when configuration is small.
- Kustomize applies explicit overlays to shared Kubernetes resources.
- Helm packages templates and values for configurable releases.
- Review rendered output with the same source and inputs used by the reconciler.
- Keep environment differences limited, owned, and traceable.
