---
id: cnpe-l-011
exam: cnpe
objective_ids:
- cnpe-2.1
lang: en
title: Automated synchronization and deletion safeguards
summary: Choose automated sync behavior deliberately, including how additions, updates, pruning, and empty rendered
  output are handled.
origin: ai-draft
sources:
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/auto_sync/
  title: Automated Sync Policy (Argo CD)
  checked: '2026-12-13'
  expect:
  - automatically sync an application
  - desired manifests in Git
  - live state in the cluster
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/sync-options/
  title: Sync Options (Argo CD)
  checked: '2026-12-13'
  expect:
  - customize some aspects of how it syncs
  - Prune=confirm
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPE curriculum, unversioned
---

:::brief Scenario
A health provider deploys tenant monitoring stacks through Argo CD. A cleanup commit accidentally removes a directory from the repository, and the team discovers that some applications automatically synchronize changes. Engineers want routine updates to deploy without a CI system holding cluster credentials, but they must prevent a mistaken empty render from deleting tenant resources.
:::

## What you need to know

### Pull-based delivery

In pull-based GitOps, a controller inside or near the cluster reads the desired configuration and applies it. A CI job can test, build, scan, and publish an artifact, then update a Git manifest. It does not need direct deployment credentials when the cluster controller performs the synchronization. This narrows the number of systems with cluster write access, but repository write access becomes a production control and must be protected accordingly.

Argo CD automated sync can apply a desired revision when the application is out of sync. The controller evaluates an application source and compares rendered manifests with live state. Automated synchronization does not eliminate review, tests, or operational monitoring. It changes who initiates the deployment and where access is held. A pull request remains the place to inspect the proposed manifest change before it reaches the tracked branch.

Automation settings are independent decisions. Enabling automated sync permits the controller to synchronize changed desired state. Pruning controls whether resources removed from Git are deleted. Self-healing controls response to live changes that differ from Git. Allow-empty changes protection when pruning would otherwise produce no target resources. Enabling one option does not imply the others. Read the resulting Application specification rather than inferring policy from a UI label.

### Pruning and empty output

Pruning is deletion of a managed object that is no longer present in rendered desired state. Without automated pruning, a deleted manifest can leave an orphaned live resource until an operator performs a prune-enabled sync. With pruning enabled, a typo, path error, or incomplete render can have destructive effects. A Namespace or persistent resource deserves additional controls because deleting it can affect many workloads or data access.

Argo CD documents a safeguard against automated pruning when the target set becomes empty. The `allowEmpty` option can remove that guard. This is appropriate only when an empty application is an intentional and reviewed outcome. It should not be switched on merely to make a sync green. Review repository path selection, template output, and rendered object count before enabling it.

Per-resource options can add stronger controls. For example, a resource can require confirmation before pruning, or pruning can be disabled for an object. Such controls should be used with an owner and a cleanup plan. A resource that is permanently exempt from deletion may become stale and accumulate cost or exposure. A good exception names why it exists and how it will be reviewed.

### Self-healing and rollback

Self-healing lets the controller react to live changes that diverge from Git. This can restore a workload after an unauthorized manual edit. It can also overwrite a deliberate incident intervention if that intervention is not represented in Git. During an incident, pause or adjust policy through the supported ownership mechanism, record the reason, then reconcile the final desired state after investigation.

Automated sync has behavior around repeated attempts and revisions. A failed operation may not be retried automatically for the same commit and parameters unless retry policy is configured. A healthy sync is not the same as a successful application rollout. Also, automated sync changes the available rollback workflow. Teams should plan reversions as new Git commits or use a documented process that is compatible with their sync policy, rather than assuming an imperative rollback will persist.

## How it works in practice

The monitoring platform configures automated sync for routine tenant changes, but leaves pruning disabled initially. A review pipeline validates YAML, renders Kustomize output, checks policy, and verifies that the output contains expected objects. After merge, Argo CD observes the new commit and applies additions or updates. The team monitors synchronization and workload health, then expands pruning only after testing deletion behavior in a nonproduction cluster.

A representative policy is:

```yaml
spec:
  syncPolicy:
    automated:
      enabled: true
      prune: false
      selfHeal: true
```

This policy is an example of intent, not a complete Application manifest. Validate the installed Argo CD API version and decide whether self-healing is safe for every managed field. If a team enables pruning later, use a protected branch and require review for deletions. Add a check that rejects an unexpected zero-resource render unless the change has explicit approval.

Suppose a generator changes the rendered tenant count from 24 objects to zero. First stop the rollout through the established incident procedure. Verify the source path, branch, revision, generator inputs, and rendered output. If the empty output is accidental, restore the source and let the controller converge on the corrected commit. If removal is intentional, review the impact and deletion order, especially for data-bearing resources. Do not enable `allowEmpty` as a quick fix before establishing that the target is truly meant to be empty.

An application can be out of sync after successful apply if a field is mutated by another controller or if a resource was not pruned. Triage the difference before changing policy. Identify the field owner, determine whether the mutation is expected, and use a narrow ignore rule only when ownership is well understood. Broadly ignoring differences hides drift that may matter to security or availability.

### Comparison

| Setting | Main effect | Operational question |
|---|---|---|
| Automated sync | Applies changed desired manifests | Has the merged revision passed required checks? |
| Prune | Deletes resources absent from desired output | Are deletions reviewed and safe for data and tenants? |
| Self-heal | Reapplies Git state after live drift | Could it undo an incident response action? |
| Allow empty | Permits pruning when output contains no resources | Is an empty target set explicitly intended? |

### Diagnostic follow-up: treat an empty render as a deletion event

A tenant generator changes from 24 rendered objects to an empty output after a directory rename. Automated sync is enabled, pruning is disabled, and the Application is out of sync. The first job is to confirm the watched path, branch, revision, generator inputs, and rendered object count. Compare the output with the last known-good revision. Do not enable pruning or `allowEmpty` to make the sync status green. The empty render is evidence of a source or generator problem until the owning team confirms that all resources should be removed.

If the output is accidental, restore the intended path through a reviewed source change and confirm the corrected objects are rendered before allowing reconciliation. If deletion is intentional, get an explicit impact review that covers data-bearing objects and deletion order. Check whether a field that appears different is owned by an autoscaler or admission controller before changing self-heal or adding an ignore rule. Keep the controller's desired state, the live state, and the generated output as separate evidence in the incident record.

:::predict A rename leaves the generator with zero objects, and the application becomes out of sync. What should the operator verify before allowing any deletion, and what must not be used as a shortcut?
Verify the source path, branch, revision, generator inputs, intended target set, and rendered output with the owner. Do not enable pruning or allowEmpty merely to clear the sync status; first establish whether the empty output is intentional and safe.
:::

:::warning Common pitfalls
- **Assuming automated sync includes pruning.** Confirm each policy field and its default.
- **Granting CI cluster credentials unnecessarily.** Let a cluster-side controller pull approved desired state where practical.
- **Enabling empty output without validation.** Check generated object counts and guard unexpected deletions.
- **Expecting a failed sync to retry forever.** Configure bounded retries and alert on persistent failure.
- **Using manual rollback without considering automation.** Revert through the tracked source or the documented compatible workflow.
- **Treating self-heal as a substitute for incident procedure.** Record temporary interventions and reconcile them intentionally.
:::

:::exam-lens Exam focus
- Distinguish automated sync, pruning, self-healing, and allow-empty behavior.
- Select safeguards for deletion-sensitive resources.
- Explain how pull-based delivery reduces direct CI cluster access.
- Diagnose why a change may remain out of sync after an attempted deployment.
:::

## Summary

- Automated sync applies changed manifests through a controller that watches Git.
- Pruning is a separate deletion decision with operational consequences.
- Empty-render safeguards protect against accidental mass removal.
- Self-healing can correct drift and can also conflict with incident actions.
- Validate rendered output and review destructive changes before enabling broad automation.
