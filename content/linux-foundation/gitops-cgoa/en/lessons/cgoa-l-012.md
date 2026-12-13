---
id: cgoa-l-012
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-principles-1
lang: en
title: Model safe desired state across environments
summary: Apply declarative desired state through environment overlays, review boundaries, and controlled handling
  of drift and deletion.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps Principles
  checked: '2026-12-13'
  expect:
  - desired state is stored
- url: https://argo-cd.readthedocs.io/en/stable/user-guide/auto_sync/
  title: Automated Sync Policy (Argo CD)
  checked: '2026-12-13'
  expect:
  - differences between the desired manifests in Git, and the live state in the cluster
- url: https://fluxcd.io/flux/components/kustomize/kustomizations/
  title: Kustomization (Flux)
  checked: '2026-12-13'
  expect:
  - drift detection/correction is paused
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

A regional online retailer operates the same checkout service in development, staging, and production. An engineer has copied a production manifest into staging and changed several values by hand. A later sync applied the production ingress hostname to staging, while an emergency replica adjustment made directly in production is now at risk of being reversed. The release manager asks the platform team to make each environment's desired state explicit and to explain what the controller may change.

## What you need to know

### One application, several targets

Declarative desired state is the collection of values that define the approved target for a particular managed environment. When an application runs in multiple environments, those targets can share a common base while using explicit environment-specific overlays or parameters. The shared portion might define container ports, health probes, and common labels. Environment-specific values might include replica count, host name, resource limits, or references to a distinct secret provider.

The design goal is not to eliminate every difference. The goal is to make each meaningful difference visible, reviewable, and reproducible. If the production replica count differs from staging, that difference should be represented in a named overlay or configuration value, not hidden in a one-off console change. The deploy target should also be unambiguous: a reviewer must be able to tell which source path and revision apply to which cluster or namespace.

Avoid broad overlays that accidentally replace unrelated settings. Review the rendered result for each environment. A small source change can have a large effect if a transformer changes names, namespaces, labels, or references. A successful build verifies structure only to the extent of the configured checks; it does not prove that the rendered target reflects the business requirement.

### Desired state should be reviewable over time

Version history helps operators understand how a target changed, identify the revision associated with an incident, and propose a correction. The OpenGitOps principles describe desired state as versioned and immutable, with a complete version history. In practice, protect the branch and artifacts that serve as the source, restrict who can change production targets, and use reviewed commits or immutable artifact references.

“Immutable” does not mean the service can never change. It means a particular recorded version is not silently rewritten after approval. A new approved change creates a new revision. For container images, pinning a specific release identifier or digest makes the intended artifact easier to identify than relying on a mutable tag such as `latest`. The exact mechanism depends on the platform and supply-chain policy.

Keep secrets out of ordinary configuration repositories. Desired state may refer to a secret by name or use a documented decryption or external secret mechanism. The reference does not remove the need to protect secret material, identities, and decryption permissions. A reviewer should be able to inspect non-secret intent without gaining broad production credentials.

### Drift is a signal to investigate

Drift is a difference between the declared target and the live observation. It can result from an emergency action, a second controller, a platform default, or an accidental edit. It is not automatically evidence of malicious activity or a reason to overwrite the live system immediately. First determine which field differs, who owns it, and whether a change is in progress.

Reconciliation is the controller's attempt to reduce that difference. Depending on configuration, the controller may update a live field, report a diff for a human, or wait for an operator. Automated correction can restore intended state quickly, but it can also undo a valid break-glass adjustment if the adjustment was never recorded. Teams should define an emergency workflow that identifies when automation can be paused, who may pause it, and how the approved change returns to source.

Pausing reconciliation is a temporary operational control, not a way to make live edits authoritative. Flux documents that suspending a Kustomization pauses new source revisions and drift detection or correction. The team must track the pause and resume reconciliation after resolving the incident. Otherwise the environment can remain unmanaged without anyone noticing.

### Deletion is part of the target

Some controllers can remove objects that disappear from the desired source when pruning is enabled. This matters when a directory move, selector change, or mistaken commit makes a resource appear absent. Review deletions with the same care as updates. Determine which objects are managed, whether stateful data is involved, and how recovery would work.

Argo CD documents that automated sync does not prune resources by default, while automatic pruning can be enabled in the sync policy. Flux uses a required `prune` setting on its Kustomization API to enable or disable garbage collection. These are product-specific behaviors, so operators must check the actual controller configuration rather than assuming a universal default.

| Decision | Safer operating pattern | Why it matters |
|---|---|---|
| Environment differences | Named overlay or explicit parameter | Reviewers can see the target for each environment |
| Emergency live edit | Incident record and source follow-up | Prevents a temporary divergence from becoming invisible |
| Removed source object | Review controller pruning behavior | A source deletion may remove a live resource |
| Controller pause | Assign owner, reason, and resume condition | Prevents unmanaged drift from persisting |

## How it works in practice

The retailer creates a common base for the checkout Deployment and Service, then stores development, staging, and production overlays in separate paths. Each overlay sets the relevant host, replica target, and resource values. The controller configuration for each cluster points to one explicit environment path. The team renders all three outputs in CI and checks the resulting names, namespaces, image references, and ingress rules.

For a production release, an engineer proposes a change with a ticket link and a pinned application artifact. Reviewers compare the production rendering with the previous revision and confirm that staging remains isolated. A policy check rejects public ingress in non-production or unapproved image references. Once merged, the reconciler observes the new source revision and applies it according to its configured policy.

During the incident, the on-call engineer raises production replicas from three to five through an approved break-glass procedure. The platform lead confirms that autoscaling is not already responsible for the field, then records the incident and the reason for the temporary target. The team may pause reconciliation if immediate restoration would increase risk, but it assigns an owner and resume time. The lasting decision is then encoded in the production overlay or in a properly owned autoscaler configuration. The team resumes reconciliation and verifies the live value.

Before removing an obsolete ingress, reviewers inspect the rendered diff and the controller's deletion settings. They confirm that the hostname is no longer serving users, check DNS and certificate ownership, and agree on a rollback path. For a stateful object, they also verify backups and retention requirements. A successful Git merge alone is not a deletion approval.

After sync, operators examine the controller's application status and relevant Kubernetes conditions. They verify the endpoint from the correct network, check logs and metrics, and confirm the artifact version. If the controller reports an error, they correct the source, authorization, dependency, or build problem and wait for another reconciliation. They do not repeatedly apply an older local copy while a newer source revision is authoritative.

## Common pitfalls

- **Copying a production manifest and changing it ad hoc.** Use explicit paths or overlays and inspect rendered output.
- **Using a mutable artifact reference without policy.** Prefer a traceable version or digest where the release process supports it.
- **Treating every drift correction as safe.** Investigate the field and ownership before automation overwrites an emergency change.
- **Leaving reconciliation suspended.** Assign an owner and a clear condition for resuming it.
- **Assuming all tools prune by default or never prune.** Check the configured controller's documented behavior.
- **Reviewing only the source diff.** Inspect the environment-specific rendered target and the live result after sync.

## Exam focus

- Apply declarative desired state to more than one environment without hiding meaningful differences.
- Explain why version history and stable artifact references support repeatable operations.
- Recognize drift as a discrepancy that needs ownership and intent review.
- Distinguish pausing reconciliation from changing the authoritative desired state.
- Compare how controller-specific pruning settings affect removed resources.

## Summary

- Each environment needs a clear and reviewable desired target.
- Shared bases and explicit overlays can represent commonality and deliberate differences.
- Version history supports audit and recovery, while protected changes preserve approval boundaries.
- Drift may be temporary or unintended, so investigate ownership before correction.
- Pauses and deletion settings require explicit operational controls.
