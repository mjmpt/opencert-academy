---
id: cgoa-l-009
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-terminology-5
lang: en
title: Roll back by restoring a reviewed desired state
summary: Use version history to identify a known good configuration and let reconciliation restore it safely.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps principles
  checked: '2026-12-13'
  expect:
  - Desired state is stored in a way that enforces immutability
  - continuously observe actual system state
- url: https://fluxcd.io/flux/components/kustomize/kustomizations/
  title: Flux Kustomization reconciliation
  checked: '2026-12-13'
  expect:
  - reconciliation
  - suspend
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/auto_sync/
  title: Argo CD automated sync policy
  checked: '2026-12-13'
  expect:
  - self-heal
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
A regional health network changes the replica count and resource limits for its appointment service during a scheduled release. The new pods repeatedly fail readiness checks, and clinics report slow page loads. The on-call operator needs to restore the previous working configuration without losing the audit trail or fighting the reconciler.
:::

## What you need to know

A GitOps rollback is a change to the declared desired state that returns a managed system toward an earlier, known configuration. The source history makes the prior declaration discoverable. A controller observes that declaration and attempts to make the live system match it. This joins two separate operations: choosing the intended version and reconciling the system to that version. A Git revert creates a new change that undoes a previous change. A reset or force push rewrites branch history. In a shared production repository, a reviewed revert is usually easier to audit and safer for collaborators because it preserves the commits that introduced the incident.

The phrase “previous version” needs care. It might mean the last successful commit, the last approved image, the prior chart version, or a previous release record. Those values do not always move together. A manifest can revert to an old image while retaining a newly added environment variable. A Helm values file can move back while the chart source has changed. Before acting, identify the configuration unit that controls the unhealthy behavior and its dependencies. Use the deployment history, commit diff, health events, and release record to locate a version that was known to work in this environment.

A rollback is not an undo button for every effect. If a database migration deleted data, restoring an earlier application manifest cannot recreate it. If an external API key was rotated, an old manifest may refer to a credential that is no longer valid. A controller can restore resources represented in its source, but it does not reverse messages already sent, payments already processed, or data already transformed. The operator must define the recovery boundary and coordinate with service owners when the failure includes stateful changes.

### Rollback choices

| Action | What changes | Main consideration |
|---|---|---|
| Revert the bad commit | A new commit negates selected source changes | Preserves reviewable history and supports normal reconciliation |
| Select an earlier release artifact | The desired image or package reference changes | Check compatibility with current configuration and data |
| Manually patch a live object | Runtime state changes outside the source | Reconciliation may overwrite the patch and source remains wrong |
| Rewrite a branch or reset history | Existing history is changed | Can disrupt collaborators and audit evidence |

A Git revert does not inherently select the right image or fix a faulty dependency. Inspect what the commit changed. If a subsequent valid change depends on it, reverting the entire commit may remove required configuration. In that case, make a corrective commit that restores only the needed values. The objective is a coherent, reviewable desired state, not a particular Git command.

## How it works in practice

For the appointment service, first identify the cluster, namespace, application, and source revision involved. Check the controller status and events to see whether it is tracking the expected branch and path. Compare the current desired manifests with the last healthy revision. Review the diff for image, replica count, resource requests, probes, configuration maps, and any dependencies. Confirm that the candidate image remains available and that the old version can use the current database schema. Never infer safety from a green commit status alone.

Create a revert or corrective branch that restores the known-good values. Have the normal reviewers inspect the source diff and service impact. The diff should make the change explicit: for example, set the container image back to a previously approved immutable digest, restore resource limits, or remove a faulty probe change. A mutable tag such as `stable` does not identify a fixed artifact. Prefer the release process’s immutable version or digest when the platform supports it. Keep secrets out of the commit and use the established secret-management path.

After merge, the source controller fetches the new revision. A Flux Kustomization periodically builds and applies the selected source path; its status and events report reconciliation results. In Argo CD, the application comparison and sync status show whether live resources differ from the target revision. If automated sync is enabled, the controller can apply the change without an operator pressing Sync. A controller may take time to fetch, retry, and report health. Watch the revision and health, not just the merge event. Confirm that the new pods become ready, traffic recovers, and error rates return to the expected range.

Do not repeatedly patch the live object while a controller is actively restoring repository state. That creates two competing operators and obscures the source of truth. If an immediate containment action is necessary, record who made it, what changed, and why. Then commit the intended durable state promptly. Some teams suspend reconciliation during a tightly controlled incident action. Suspension pauses a controller’s work; it does not itself roll back anything. Resume reconciliation only after the source and live state have a clear, reviewed relationship.

Also check whether another change is already queued for the same application. A second merge can immediately replace the recovery version or add a new dependency. Coordinate a brief change freeze for that application when incident policy calls for it, and tell reviewers when normal release work can resume. Keep that scope narrow so unrelated services continue through their usual process.

The rollback record should connect the incident ticket, the failed release, the selected recovery point, the source change, and the post-change evidence. Record any follow-up work that remains, such as a forward fix or data repair. This is useful during handoff because a recovered service may still have an underlying defect. If the previous version is restored temporarily, state the condition that permits a forward deployment.

### Worked case: recovery meets a database migration

At 14:06, the appointment service begins returning errors after release `r184`. The deployment record shows a new application image and a manifest change to its database endpoint. The prior release `r183` had normal request latency, but the release note also records a schema migration that ran once after deployment. The on-call engineer has two plausible explanations: the new application configuration is wrong, or the database schema is now incompatible with the older application. The fact that pods are failing readiness does not distinguish them.

The engineer first freezes further promotion for this service, preserving the incident scope, and compares the rendered configuration for `r184` with `r183`. Events show that the new pods can resolve and reach the database endpoint, but application logs report a missing column. The migration record confirms that the column was renamed after `r183`. This evidence weakens the endpoint explanation and makes a blind rollback unsafe. Returning only the image to the earlier version could create more errors if that version expects the old schema.

The service owner and database owner review the supported recovery options. They choose a forward-compatible application fix that accepts the current schema, tested in a nonproduction environment with representative data. If that path had been unavailable, the team would need an approved database recovery plan, including data preservation and write impact. Git cannot reverse a schema migration by itself. The desired-state correction is committed and reviewed; reconciliation applies it, then the operator verifies pod readiness, database errors, and request success. The incident record links the failed release, migration evidence, decision, source revision, and health checks.

A different outcome would apply if evidence showed that only a stateless environment variable was wrong and the older application remained compatible. In that case, a reviewed revert or corrective commit could restore the known-good configuration. The important decision is not “always revert” or “never revert.” It is to match the recovery action to the dependency boundary that changed. Keep the failed revision in history, select a coherent desired state, and verify convergence. An emergency live patch can reduce immediate impact, but it does not repair the authoritative source and may be overwritten by reconciliation.

The recovery checklist therefore begins with service identity and revision, then asks what changed, which stateful effects occurred, what the older version expects, and which evidence supports the chosen recovery. It also distinguishes a controller pause from a rollback: a pause can stop further reconciliation within its scope, but it does not select or restore a version. If a pause is needed, name the authorizer, affected resources, monitoring owner, and resume condition in the incident record. Resume only after the source and live state have a deliberate relationship.

:::predict At 14:06, release `r184` fails readiness. Events show database connectivity succeeds, logs report a missing column, and the release record confirms a schema rename ran after `r183`. Should the on-call operator immediately restore the old image from `r183`?
No. The evidence says the endpoint is reachable and the schema changed, so the old image may be incompatible. Pause promotion for this service, involve the application and database owners, and choose a tested forward fix or an explicitly approved data recovery plan. Preserve the release history and use a reviewed desired-state change. Verify readiness and request behavior after reconciliation; an image-only revert is not established as safe by the available evidence.
:::

:::warning Common pitfalls
- **Reverting only the image.** A new configuration or schema dependency may still make the old image fail.
- **Treating a live patch as durable.** A controller can replace an unrecorded change during its next reconciliation.
- **Reverting the wrong commit.** Later commits may contain required fixes. Inspect the complete diff and dependency chain.
- **Expecting a controller to reverse external effects.** Reconciliation manages declared resources, not arbitrary business transactions or deleted data.
- **Confusing suspension with rollback.** Suspension stops or pauses reconciliation according to controller behavior. It does not choose a prior state.
:::

:::exam-lens Exam focus
Recognize rollback as restoring a prior desired configuration through a versioned source and reconciliation. Distinguish that workflow from a direct live patch, a Git history rewrite, or a manual recovery of data. Be ready to explain why an operator must verify the target revision, application compatibility, controller status, and resulting health. Tool commands differ, but the decision remains the same: select a valid desired state, record it through the controlled workflow, and observe convergence.
:::

## Summary

- Use source history and release evidence to select a known-good desired configuration.
- Prefer a reviewed change that preserves an auditable history in shared production work.
- Check images, configuration, dependencies, and stateful effects before restoring an earlier version.
- Let the reconciler apply the recorded state and verify runtime health afterward.
- Treat a live patch or controller suspension as an incident measure that needs explicit follow-through.
