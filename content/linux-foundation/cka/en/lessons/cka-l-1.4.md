---
id: cka-l-1.4
exam: cka
exam_version: "CKA Curriculum v1.37 competencies; exam environment Kubernetes v1.37"
objective_ids: [cka-1.4]
lang: en
title: "Helm releases for cluster components"
summary: "Use Helm to install, configure, upgrade, and roll back cluster components packaged as charts."
origin: ai-draft
sources:
  - url: https://helm.sh/docs/intro/using_helm/
    title: "Using Helm (Helm)"
    checked: 2026-12-11
    expect: ["To install a new package, use the helm install command"]
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2026-12-11
    expect: ["Create a Deployment to rollout a ReplicaSet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

The node exporter and ingress controller are needed on the new cluster. Installing raw manifests by hand creates drift between three environments. The administrator adds chart repositories, installs releases with environment specific values files, upgrades with changed values, and rolls back one bad upgrade. Helm is the packaging layer the curriculum now names alongside Kustomize for installing cluster components.

## What you need to know

### Charts package templated Kubernetes manifests

A Helm chart bundles templates that render into Kubernetes objects plus a values file supplying parameters. Installing a release renders templates with values, creates objects through the API, and records the release in cluster storage. Repositories index available charts. Local chart directories and archives install without repositories. Values separate environment differences from chart logic, which is how the same chart serves staging and production. Rendering with helm template shows final YAML before anything touches the cluster, the review step that prevents surprise objects.

Render before installing. Template output is the reviewable truth.

### Releases carry revision history for rollback

Every install, upgrade, or rollback increments the release revision. helm history lists revisions with status and description. helm rollback returns to a prior revision by reapplying its rendered manifests. Rollback is fast because it reuses recorded manifests rather than rebuilding templates from memory. Failed upgrades mark revisions failed while the previous working revision remains rollbackable. The scenario uses rollback after a bad values change broke the ingress controller, restoring service in one command. Release history is also audit evidence for what ran when.

History makes rollback a command instead of a reconstruction. Check revision status before rolling.

### Values files encode environment differences

The -f values flag layers YAML overrides over chart defaults. --set applies dotted overrides for quick changes, merging with file values. Keeping per environment values files in version control makes clusters reproducible. Secrets belong in ExternalSecrets or sealed values handling rather than plain chart values committed to git. Upgrading with new values applies leaf changes only, because Helm computes the manifest delta. Exam tasks install with values, upgrade with changed values, and verify objects landed, following exactly this shape.

Environment differences live in values files, not forked charts. Keep secrets out of plain values.

### Repository trust and hygiene complete the picture

helm repo add registers chart repositories by name and URL. helm repo update refreshes indexes. Search finds candidate charts and versions. Pinning chart versions in automation prevents surprise upgrades from floating references. Repository URLs are supply chain inputs deserving the same scrutiny as container images. The scenario pins exporter chart versions per environment and records them in git with values files. Helm lint validates charts before packaging in CI pipelines. Packaging discipline separates repeatable platform installs from workstation improvisation.

Pin chart versions and refresh indexes deliberately. Floating references invite surprise.

Verification means reading cluster state back through a second command rather than remembering the apply you issued. For the exporter release rollback rehearsal, describe the object with kubectl get and kubectl describe, then check the fields that grade the task: image, replicas, ready count, endpoints, bindings, or conditions. Watch rollout and readiness settle instead of assuming the API accepted equals the cluster converged, because controllers reconcile asynchronously and exam snapshots wait for ready state. Check neighbours too: a Service with the wrong selector, a PVC bound to the wrong PV, or a NetworkPolicy selecting the wrong pods all pass apply while failing behaviour. Record the exact kubectl output with timestamps in the ticket, since on a performance exam the controller-visible state is the only evidence that counts, and behaviour after your fix is what the grader simulates. Treat the exporter release rollback rehearsal as a convergence problem rather than a single command: the API server accepting your manifest is the starting pistol, not the finish line, because controllers, kubelets, and cloud integrations each need their own reconciliation passes before the desired state becomes observable behaviour. Build second-source checks matched to the object type. Deployments converge through ReplicaSet counts and rollout status. Services prove themselves through DNS answers and endpoint slices, never through Service YAML alone. Storage claims prove themselves through Bound status and successful pod mounts in sequence. Nodes prove themselves through conditions returning to Ready with kubelet logs free of the original fault. When two sources disagree, the controller-visible runtime state wins over configuration intentions, and the fix belongs at the source layer feeding the mistaken view. Record command output with timestamps in the ticket, enrol a peer to reproduce your checks without your narration, and only then declare completion. That discipline converts lucky applies into defensible operations, and on a timed performance exam it also stops the most expensive failure mode of all: moving to the next task while the previous one quietly never converged. Under time pressure, run the fastest read-only proof first and the slowest convergence watch second, so partial progress is banked in evidence before the clock forces a decision about where attention earns the most marks.

## How it works in practice

Install a monitoring exporter release, upgrade it, and roll back a bad change.

1. Add and update the chart repository, then search for the exporter chart.
2. Render the chart with environment values and review the manifests.
3. Install the release into the monitoring namespace and verify pods.
4. Upgrade with changed values, break a setting deliberately in staging, and observe failure.
5. Roll back to the previous revision and verify the service recovers.

```bash
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo update
helm template node-exporter prometheus-community/prometheus-node-exporter -f values-prod.yaml | head -40
helm install node-exporter prometheus-community/prometheus-node-exporter -n monitoring -f values-prod.yaml
helm history node-exporter -n monitoring
helm upgrade node-exporter prometheus-community/prometheus-node-exporter -n monitoring -f values-staging.yaml
helm rollback node-exporter 1 -n monitoring
```

Repository registration precedes search, template rendering reviews objects before installation, and values files carry environment differences without forking charts. History records each revision for audit and rollback. The deliberate bad upgrade in staging proves rollback restores service by reapplying the recorded good revision, the Helm safety story in one exercise.

| Command | Purpose | Verify with |
|---|---|---|
| helm template | Render manifests locally | Reviewed YAML output |
| helm install | Create a release | helm list, pods running |
| helm upgrade -f | Apply new values | New revision deployed |
| helm rollback | Return to prior revision | History and service recovery |

## Common pitfalls

- **Installing unrendered charts blindly.** Template output surprises too late. Render first.
- **Floating chart versions in automation.** Surprise upgrades arrive nightly. Pin versions in git.
- **Secrets in plain values files.** Git history remembers everything. Use external secret mechanisms.
- **Editing live objects Helm owns.** Next upgrade overwrites or conflicts. Change values, upgrade.
- **No rollback rehearsal.** Bad upgrades happen at 02:00. Practise rollback in staging first.

## Exam focus

- Install cluster components from charts with values files.
- Upgrade releases and manage revision history.
- Roll back failed releases to recorded revisions.
- Pin chart versions and verify rendered manifests.

## Summary

- The exporter release rollback rehearsal comes first: read current cluster state before changing anything.
- **Charts package templated Kubernetes manifests**: A Helm chart bundles templates that render into Kubernetes objects plus a values file supplying parameters.
- **Releases carry revision history for rollback**: Every install, upgrade, or rollback increments the release revision.
- **Values files encode environment differences**: The -f values flag layers YAML overrides over chart defaults.
- **Repository trust and hygiene complete the picture**: helm repo add registers chart repositories by name and URL.
- Prove controller-visible state with describe output and ready counts, not apply success alone.
