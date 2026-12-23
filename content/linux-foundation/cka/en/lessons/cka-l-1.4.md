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
    checked: 2026-12-23
    expect: ["To install a new package, use the helm install command"]
  - url: https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
    title: "Deployments (Kubernetes)"
    checked: 2026-12-23
    expect: ["Create a Deployment to rollout a ReplicaSet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Change ticket: deploying and recovering a monitoring release with Helm
The platform team needs a node exporter and metrics stack deployed consistently across development, staging, and production clusters. Copying raw YAML manifests between environments already caused mismatched resource limits and missing scrape annotations. You are asked to register the chart repository, inspect rendered manifests before installation, deploy a version-pinned release into `monitoring`, practice upgrading with an environment values file, and verify a fast rollback when a bad configuration lands.
:::

## Charts, values, and releases

Helm is the package manager for Kubernetes. A **chart** is a versioned collection of parameterized YAML templates (`templates/`), metadata (`Chart.yaml`), and default configuration (`values.yaml`). A **release** is a running instance of a chart deployed into a specific namespace. You can install the same chart multiple times inside one cluster as long as each release has a unique name (or lives in a separate namespace).

Values separate environment differences from upstream chart logic. Instead of forking a chart to change replica counts, image tags, or Service types, keep one small YAML override file per environment (`values-dev.yaml`, `values-staging.yaml`, `values-prod.yaml`) in version control and pass it with `-f`. For one-off overrides during testing, `--set key=value` merges on top of values files. When multiple `-f` files are passed, values from later files override earlier ones, and `--set` takes highest precedence.

By default, Helm stores release metadata and revision history as compressed Secrets in the target namespace (named `sh.helm.release.v1.<release>.v<revision>`). That cluster-side release record is what allows Helm to track diffs between upgrades, uninstall every object belonging to a release cleanly, and roll back to earlier revisions without needing the original chart archive on disk.

## Repository hygiene and rendering before install

Before installing any third-party chart, register its repository, refresh the local chart index, and pin an explicit chart version with `--version`. Floating references silently pull newer chart versions during automated pipelines, which can introduce breaking template changes or unexpected CRD upgrades.

```bash
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo update
helm search repo prometheus-community/prometheus-node-exporter --versions | head -10
helm template node-exporter prometheus-community/prometheus-node-exporter \
  --version 4.49.0 \
  -n monitoring \
  -f values-prod.yaml | head -60
```

`helm template` renders the chart locally and prints the resulting Kubernetes YAML to stdout without contacting the API server. Always review rendered manifests (or run `helm install --dry-run`) to confirm namespaces, image tags, RBAC permissions, and resource limits before creating objects in a cluster. Notice that Helm installs into the current kubectl context's `default` namespace unless you pass `-n <namespace>`. Combine `-n monitoring --create-namespace` when deploying a release into a new namespace.

| Command | Touches cluster? | Primary purpose |
|---|---|---|
| `helm repo add` / `update` | No | Register chart repository and refresh local index |
| `helm template` | No | Render final YAML locally for review |
| `helm install --dry-run` | Server-side validate | Render and check schema/API compatibility without persisting |
| `helm upgrade --install` | Yes | Install if absent, or upgrade an existing release |
| `helm history` | Read-only | Inspect revisions, status, chart version, and descriptions |
| `helm rollback` | Yes | Reapply a prior recorded revision as a new revision |

:::warning Do not store plaintext secrets in values files committed to Git
Values files belong in source control for review and reproducibility, but Git history retains plaintext credentials permanently. Inject sensitive values through external secret controllers, KMS-backed tooling, or pre-created Kubernetes Secrets referenced by name (`existingSecret`) in the chart values.
:::

## Upgrades, revision history, and rollback

Every `helm install`, `helm upgrade`, or `helm rollback` creates a new monotonically increasing revision number. If an upgrade succeeds, the new revision moves to status `deployed` and the previous revision changes to `superseded`. If an upgrade fails, its revision is recorded as `failed`, leaving the previous working revision intact in history.

Crucially, `helm rollback <release> <revision>` does **not** erase history. Rolling back from a broken revision 2 to a healthy revision 1 creates **revision 3** whose manifests match revision 1. This keeps a complete audit trail of every transition. Use `--atomic` during upgrades when you want Helm to roll back automatically if release resources fail to reach ready state within `--timeout`.

```oca-lab
{
  "id": "cka-l-1-4-helm-rollback",
  "type": "terminal",
  "title": "Inspect and roll back a failed Helm release",
  "prompt": "List Helm releases in monitoring, inspect revision history for node-exporter, roll back to revision 1, and confirm revision 3 is deployed.",
  "trademark": "Browser simulation based on Helm documentation. Helm and Kubernetes are trademarks of The Linux Foundation. OpenCert Academy is not affiliated with The Linux Foundation.",
  "promptText": "ops$",
  "hostTitle": "Helm release recovery lab",
  "envBadge": "helm v3 simulation",
  "welcome": "A bad values override broke the node-exporter upgrade in the monitoring namespace. Inspect release state and roll back to the last healthy revision.",
  "helpText": "Use Hint for the exact helm commands supported in this console.",
  "commands": {
    "helm list -n monitoring": "NAME           NAMESPACE   REVISION  UPDATED                  STATUS  CHART\nnode-exporter  monitoring  2         2026-12-23 14:12:08 UTC  failed  prometheus-node-exporter-4.49.0",
    "helm history node-exporter -n monitoring": "REVISION  UPDATED                  STATUS      DESCRIPTION\n1         2026-12-23 13:40:11 UTC  superseded  Install complete\n2         2026-12-23 14:12:08 UTC  failed      Upgrade \"node-exporter\" failed: invalid port",
    "helm rollback node-exporter 1 -n monitoring": "Rollback was a success! Happy Helming!",
    "helm history node-exporter -n monitoring --max 3": "REVISION  UPDATED                  STATUS      DESCRIPTION\n1         2026-12-23 13:40:11 UTC  superseded  Install complete\n2         2026-12-23 14:12:08 UTC  failed      Upgrade \"node-exporter\" failed: invalid port\n3         2026-12-23 14:15:22 UTC  deployed    Rollback to 1"
  },
  "tasks": [
    {
      "id": "list",
      "prompt": "List Helm releases in the monitoring namespace.",
      "hint": "helm list -n monitoring",
      "accept": ["^helm list -n monitoring$"],
      "success": "Release node-exporter is at revision 2 with status failed."
    },
    {
      "id": "history",
      "prompt": "Inspect the full revision history for node-exporter in monitoring.",
      "hint": "helm history node-exporter -n monitoring",
      "accept": ["^helm history node-exporter -n monitoring$"],
      "success": "Revision 1 is the last healthy install. Revision 2 failed on an invalid port."
    },
    {
      "id": "rollback",
      "prompt": "Roll back node-exporter in monitoring to revision 1.",
      "hint": "helm rollback node-exporter 1 -n monitoring",
      "accept": ["^helm rollback node-exporter 1 -n monitoring$"],
      "success": "Helm restored the manifests from revision 1."
    },
    {
      "id": "verify",
      "prompt": "Re-check history with --max 3 to verify the rollback revision is deployed.",
      "hint": "helm history node-exporter -n monitoring --max 3",
      "accept": ["^helm history node-exporter -n monitoring --max 3$"],
      "success": "Verified. Revision 3 is now deployed with description Rollback to 1."
    }
  ]
}
```

:::predict You run `helm rollback web 1 -n apps` after revision 2 breaks. What revision number will `helm list -n apps` show afterward?
It will show revision `3`. Helm always appends a new revision record when rolling back rather than rewriting or deleting revision 2, preserving an accurate audit history.
:::

## Avoid drift between Helm and manual edits

One of the quickest ways to break a Helm-managed release is editing its live objects directly with `kubectl edit` or `kubectl patch`. Helm tracks the rendered manifest from the last successful release, so out-of-band changes can either be silently overwritten on the next `helm upgrade` or cause three-way strategic merge surprises. Always change configuration in your values file and apply it with `helm upgrade`.

Note also that `helm uninstall <release> -n <namespace>` removes the Kubernetes objects rendered from templates, **but by default Helm does not automatically delete CustomResourceDefinitions (CRDs)** installed from a chart's `crds/` directory. That safeguard prevents accidentally wiping out all custom resource instances belonging to an operator or platform controller. When you truly intend to retire those CRDs, inspect remaining instances first and delete the CRDs explicitly as a separate approved step.

Verify every Helm operation at two layers: Helm status (`helm status` or `helm history`) and Kubernetes workload health (`kubectl get pods,svc -n monitoring`). A release reporting `deployed` confirms Helm applied the manifests, while Pod readiness and Service EndpointSlices confirm the application is actually healthy.

## Practical day-two inspection commands

When troubleshooting a release that fails during CI or shows status `pending-upgrade` or `pending-install`, read what Helm stored before re-running an upgrade blindly.

- `helm get values <release> -n <ns>` prints only the user-supplied overrides. Add `--all` to view the full merged configuration including chart defaults.
- `helm get manifest <release> -n <ns>` outputs the exact Kubernetes YAML stored for the active revision, which you can diff against your local `helm template` output.
- `helm list -A --all` reveals releases in `failed`, `pending-upgrade`, or `uninstalling` states that the default `helm list` view hides when scoped to one namespace.
- `helm show values <chart> --version <ver>` inspects every supported configuration key and default before you write your environment values file.

If a release gets stuck in `pending-upgrade` because a previous Helm CLI process crashed or lost network connectivity mid-release, confirm no active Helm process is still running against the cluster, inspect `helm history`, and roll back to the last `deployed` revision before retrying the upgrade with a clean values file.

## Managing OCI charts alongside classic repositories

Modern charts are increasingly published directly to container registries using the OCI format (`oci://registry.example.com/charts/mychart`). You do not register OCI repositories with `helm repo add`. Instead, authenticate if needed with `helm registry login` and pass the full `oci://` reference plus `--version` directly to `helm template`, `helm pull`, or `helm upgrade --install`. Whether a chart comes from a classic HTTP repository index or an OCI registry, the same core discipline applies: pin versions explicitly, review rendered YAML before applying, keep environment overrides in version-controlled values files, and rehearse rollback in staging.

:::exam-lens Read pending releases and namespace flags carefully
Remember to pass `-n <namespace>` on every `helm list`, `helm install`, `helm upgrade`, `helm history`, and `helm rollback` command, or pass `-A` to find releases across all namespaces (`helm list -A --pending`). Know how to inspect values currently applied with `helm get values <release> -n <ns>` and remember that `helm template` writes rendered YAML without modifying the cluster.
:::
