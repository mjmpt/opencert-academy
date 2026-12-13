---
id: lpidev-l-031
exam: lpi-devops-200
exam_version: 2.0 (objectives 2.0.0)
objective_ids:
- lpi-devops-200-703.3
lang: en
title: Recovering a Helm release during a failed rollout
summary: Use release history, upgrade controls, and rollback to manage an application chart change safely.
origin: ai-draft
sources:
- url: https://helm.sh/docs/intro/using_helm/
  title: Using Helm (Helm)
  checked: '2026-12-13'
  expect:
  - manage packages on your Kubernetes cluster
  - helm upgrade
- url: https://helm.sh/docs/helm/helm_rollback/
  title: helm rollback (Helm)
  checked: '2026-12-13'
  expect:
  - rolls back a release to a previous revision
  - helm history
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## Scenario

A regional retailer updates its checkout release before a busy weekend. The new chart version changes a readiness probe, and new pods never become ready. The on-call administrator must identify the active release revision, restore service, and preserve enough evidence for the application team to correct the chart.

## What you need to know

### Charts, releases, and revisions

A Helm chart packages templates, default values, metadata, and possibly dependencies that describe related Kubernetes resources. A release is an installed instance of a chart with a release name and configuration in a cluster. Installing the same chart more than once with different release names creates separate releases. An upgrade changes an existing release and records another revision in its history. This distinction matters during incident response: the chart directory is source material, while the named release and its revision identify what Helm managed in the cluster.

Release history gives an operator a timeline of revisions and their status. It helps answer which change preceded an outage and which earlier revision may be a recovery target. `helm status` adds current release state and notes. `helm get values` and `helm get manifest` help inspect the configuration and rendered resources associated with a release. Treat these commands as diagnostic evidence, not proof that every pod is healthy. Kubernetes readiness, events, and application logs still need separate inspection.

### Upgrade behavior and risk

`helm upgrade` applies a chart to an existing release. The chart reference can identify a repository chart, a local chart directory, a packaged archive, or a full URL. If a repository reference omits `--version`, Helm selects the latest version available to that client. Production automation should make the version choice explicit so a repository update does not silently change the artifact between review and execution.

Configuration can come from values files and command-line overrides. If several `-f` files are provided, the rightmost file wins for a duplicate key. Repeated `--set` values also use the rightmost value. This precedence can explain a surprising rollout: a shared defaults file may say three replicas while a later environment file sets one. Keep the effective inputs in the deployment record and avoid putting credentials in shell history or broadly visible logs.

Helm aims to update what changed, but a successful command does not mean the service meets its operational objective. A chart can render valid Kubernetes objects that fail at runtime because an image cannot be pulled, a probe is too strict, or a dependency is unavailable. Use `--wait` and a bounded timeout where appropriate, while understanding that waiting observes Kubernetes conditions and does not replace application checks. A failed operation may leave a revision that must be understood before another change is attempted.

### Rollback as a new managed change

Rollback selects an earlier revision for a release. It is not a time machine for the whole cluster. It changes resources managed by the release according to the earlier chart and values. Data migrations, external API changes, manually edited resources, or resources no longer represented by the chart may not be reversed safely. Before rollback, check whether the prior application version can use the current database schema and whether the failed upgrade changed persistent data.

A rollback itself is a release operation and should be recorded with the incident. Inspect `helm history RELEASE` to identify a known good revision, then use `helm rollback RELEASE REVISION`. If the revision is omitted or zero, Helm selects the previous release. Specifying the target revision makes the incident record clearer and avoids relying on assumptions about what “previous” means after repeated retries.

### Comparison

| Action | Use | Important limit |
|---|---|---|
| `helm upgrade` | Apply a chart and values change to a named release | A successful command does not prove user-facing health |
| `helm history` | Find release revisions and statuses | History does not explain application symptoms by itself |
| `helm rollback` | Reapply a prior release revision | External data and unmanaged changes may remain |
| `kubectl describe` and logs | Investigate pod and application behavior | These do not change Helm's recorded release intent |

## How it works in practice

The checkout team sees revision 12 stuck after the rollout. First capture the release identity and history. Use the actual namespace and release name from the service inventory rather than guessing from a chart name.

```sh
helm list --namespace checkout
helm history checkout --namespace checkout
helm status checkout --namespace checkout
```

The history shows revision 11 deployed and revision 12 failed. The administrator checks the failed pods through Kubernetes, then inspects the release configuration and rendered manifest. These read operations help establish whether the image, probe, or values changed.

```sh
helm get values checkout --namespace checkout --all
helm get manifest checkout --namespace checkout
kubectl get pods --namespace checkout
kubectl describe pod checkout-web-7d9c8f --namespace checkout
kubectl logs checkout-web-7d9c8f --namespace checkout --previous
```

Suppose revision 11 used the prior image and probe, and the database team confirms no incompatible migration ran. The operator records the failed revision and reason in the incident, then rolls back explicitly.

```sh
helm rollback checkout 11 --namespace checkout --wait --timeout 5m
helm history checkout --namespace checkout
kubectl rollout status deployment/checkout-web --namespace checkout --timeout=5m
```

The history now includes the rollback operation as a later revision. Verify pod readiness, service endpoints, and a synthetic checkout transaction. If the check fails, keep investigating rather than repeatedly rolling back without understanding the state. Rollback may restore manifests while the application still fails because the cause is outside the chart.

Once service is stable, preserve the failed chart version, effective values, and relevant events. Reproduce the issue in a nonproduction namespace. Fix the probe or application startup behavior, review the rendered output, and deploy a newly versioned chart through the normal approval path. A rollback is containment. It does not repair the defective chart or establish that a future upgrade is safe.

## Common pitfalls

- **Rolling back to the assumed prior revision.** Read history and choose the known good revision explicitly.
- **Treating a Helm success status as service health.** Check readiness and a representative application transaction.
- **Ignoring database compatibility.** Confirm whether the failed version performed a migration before restoring an older application.
- **Repeating an unpinned chart reference.** Record and specify the chart version used in production.
- **Forgetting values precedence.** Review every values file and override in order, because later inputs can replace earlier ones.

## Exam focus

- Distinguish a chart from an installed release and its revisions.
- Select `helm history` to identify revision numbers before recovery.
- Explain what `helm rollback` changes and why external data may need separate handling.
- Recognize that chart deployment status and application health are separate checks.

## Summary

- Helm tracks installed chart instances as named releases with revisions.
- `helm history` supports evidence-based selection of a recovery revision.
- `helm rollback` restores a selected release revision and creates a new managed operation.
- Confirm data compatibility and application health after rollback.
- Pin chart versions and preserve effective values for reproducible changes.

Keep the incident command output with the ticket under the team's normal access controls. Revision history can expose operational details, and manifests may reveal configuration values that should not be shared publicly.
