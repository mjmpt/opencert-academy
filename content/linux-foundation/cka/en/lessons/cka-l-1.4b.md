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
    checked: 2026-12-13
    expect: ["Declarative Management of Kubernetes Objects Using Kustomize"]
  - url: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_diff/
    title: "kubectl diff (Kubernetes)"
    checked: 2026-12-13
    expect: ["kubectl diff", "kustomize"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Three environments need the same deployment with different replica counts, images, and resource limits. Copying YAML folders creates drift within weeks. The administrator keeps one base and small overlays per environment, then overlays patch replicas, images, and namespace. Kustomize is plain YAML tooling built into kubectl, which makes it the curriculum choice for clusters where Helm charts are not the packaging standard.

## What you need to know

### Bases hold the shared definition

A base is a directory with a kustomization.yaml listing resources: base manifests such as Deployment, Service, and ConfigMap. The base is environment neutral: no production replica counts, no staging hostnames. kubectl apply -k directory renders base plus overlays into final objects. Because Kustomize ships with kubectl, no extra binary is required for the exam environment. Bases are versioned like code, reviewed in pull requests, and reused by every overlay. Drift disappears because environments reference the same base files rather than copies that diverge silently over time.

One base, many overlays. Copies drift; references do not.

### Overlays patch only the differences

An overlay directory references ../base and adds patches: replica counts per environment, image tags, resource requests, namespace assignment, and ConfigMap values. Strategic merge patches and JSON6902 patches adjust fields without rewriting whole objects. Naming prefixes and common labels can be added per overlay, though name prefixing surprises teams that hardcode names. The staging overlay patches three fields; production patches the same fields differently. Review diffs stay small because overlays contain only differences. kubectl kustomize overlay prints rendered output for review before apply, the same render-first discipline Helm taught.

Render overlays before applying. Small patch diffs are reviewable; full copies are not.

### Patches target objects by kind and name

A patch entry selects kind and name, then supplies merge content. Patches can also target by label selector in newer Kustomize versions. Image transforms rewrite image repositories and tags centrally, a common overlay need when staging uses a pull-through registry. Replicas transforms adjust scale cleanly. The administrator patches the API deployment image to the staging registry mirror in one overlay stanza instead of editing base YAML. Patch targeting mistakes fail loudly at render time, which is preferable to applying wrong objects quietly.

Patch failures at render time beat wrong applies at runtime.

### Kustomize and Helm solve packaging differently

Helm packages templated charts with values and release history stored in the cluster. Kustomize layers YAML patches over plain manifests with no templating language and no release records. Teams choose Helm for complex chart ecosystems and rollback history, Kustomize for plain manifest workflows and GitOps patching. The CKA curriculum names both because production clusters use both. Knowing when each fits is examinable judgement: overlays for environment patches on owned manifests, charts for third party components with upgrade history needs.

Choose by ownership: charts for packaged components, overlays for owned manifests.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the three environment overlay setup, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the three environment overlay setup as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Render base plus staging and production overlays and apply the staging result safely.

1. Create the base directory with Deployment, Service, and ConfigMap plus kustomization.yaml.
2. Create staging and production overlays patching replicas, image, and resources.
3. Render each overlay with kubectl kustomize and diff the outputs.
4. Apply the staging overlay to the staging namespace and verify rollout.
5. Confirm production overlay differs only in patched fields.

```bash
kubectl kustomize overlays/staging/
kubectl apply -k overlays/staging/
kubectl rollout status deployment/api -n staging
kubectl diff -k overlays/production/
```

Rendering shows exact objects before the API server sees them. The staging overlay patches replica count, image registry mirror, and resource limits over the neutral base. kubectl diff previews production changes against live state, preventing surprise replacements. Verification watches rollout status because apply success alone does not prove pods converged.

| Layer | Contains | Changes per environment |
|---|---|---|
| Base | Shared manifests | Nothing environment specific |
| Overlay | Patches and namespace | Replicas, image, resources |
| Rendered output | Final YAML | Exactly what apply creates |

## Common pitfalls

- **Copying folders per environment.** Drift starts immediately. Reference one base.
- **Hardcoding environment values in base.** Every overlay inherits wrong values. Keep base neutral.
- **Skipping render review.** Patch mistakes apply silently wrong fields. Print rendered YAML first.
- **Name prefixes surprising scripts.** Generated names break hardcoded references. Avoid prefixes unless consumers expect them.
- **Mixing Helm and Kustomize edits on same objects.** Two managers fight over fields. One tool owns each object.

## Exam focus

- Build bases and overlays with kustomization.yaml.
- Patch images, replicas, and resources per environment.
- Render and diff before applying overlays.
- Distinguish Kustomize overlays from Helm releases.

## Summary

- The three environment overlay setup comes first: read current cluster state before changing anything.
- **Bases hold the shared definition**: A base is a directory with a kustomization.
- **Overlays patch only the differences**: An overlay directory references.
- **Patches target objects by kind and name**: A patch entry selects kind and name, then supplies merge content.
- **Kustomize and Helm solve packaging differently**: Helm packages templated charts with values and release history stored in the cluster.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
