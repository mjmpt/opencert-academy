---
id: cgoa-l-013
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-principles-2
lang: en
title: Preserve deployment intent in versioned state
summary: Use reviewed, immutable revisions to make deployed intent traceable and recoverable.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps Principles
  checked: '2026-12-13'
  expect:
  - Desired state is stored in a way that enforces immutability, versioning and retains a complete version history
- url: https://fluxcd.io/flux/concepts/
  title: Flux Core Concepts
  checked: '2026-12-13'
  expect:
  - A Source defines the origin of a repository containing the desired state
  - Sources produce an artifact that is consumed by other Flux components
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

A regional health network operates a patient scheduling service in three Kubernetes clusters. After an urgent capacity change, an engineer edits a replica count directly in production, then a later deployment resets it. The operations lead needs every environment to identify the exact approved configuration it runs and to recover a prior configuration without guessing.

## What you need to know

### Versioned state is an operational record

GitOps treats the declarative description of a system as managed data. A commit records a proposed change, its author, and its relationship to earlier versions. A review can connect that change to an incident ticket, a capacity report, or a security approval. This history supports investigation because an operator can ask what was intended at a particular point, who changed it, and which later revision superseded it.

Versioning alone is not enough. The history must remain available, and revisions used for production should not be silently rewritten after approval. OpenGitOps describes the principle as desired state stored with immutability, versioning, and complete version history. In practice, teams protect the main branch, require review, and use signed or otherwise controlled release references where their policy requires stronger provenance. The exact controls depend on the repository platform. The principle is that the identifier approved by reviewers continues to identify the same content.

### Why immutable references matter

A branch name such as `main` moves when new commits arrive. It is useful for tracking ongoing work, but it does not permanently identify a release. A commit identifier or a protected tag points to a specific revision. If a production environment is configured to follow a moving branch, it can adopt a later change without the release record naming that change. If it follows a reviewed immutable revision, an operator can reproduce what the environment was asked to run.

Immutable does not mean unchangeable infrastructure. It means the recorded revision is stable. A new desired state is expressed as a new revision, preserving the previous record. For a container workload, the manifest and image reference can both be recorded in the same reviewed change. A mutable image tag such as `stable` can weaken traceability if its contents change while the manifest does not. A digest or controlled release process helps link the declarative state to the exact artifact, subject to the image registry and build provenance policy.

### Repository, artifact, and live cluster

A controller may retrieve source content, produce or consume an artifact, and apply rendered resources. Flux describes a Source as defining the origin and requirements for obtaining desired state. Sources are checked for changes and can produce artifacts that downstream components consume. A Flux Kustomization can then reconcile cluster resources from a repository or another supported source. This separates the human-authored history from the artifact that a controller processes.

Do not confuse the Git history with a snapshot of every runtime fact. The repository records intended configuration. The cluster has actual state, including values created by controllers, admission, or runtime behavior. A controller observes differences and reports status. The history helps explain intent, while observability and cluster inspection explain what happened. Keeping those roles distinct prevents an incident report from treating a Git commit as proof that every pod was healthy.

### Recovery means a new reviewed revision

If a release causes errors, the normal recovery path is to change the desired state back to a previously known configuration, then commit and review that change. This preserves the incident and recovery history. It also lets the controller converge toward the recovered state. Rewriting the production branch to erase the faulty commit removes evidence and can confuse controllers that track revisions. Repository access controls and an auditable revert process are therefore part of reliable state management.

A revert may not reverse external side effects. A database migration, message publication, or deletion can be irreversible even if a manifest is reverted. The team must understand the application’s migration and data-retention behavior before treating a Git change as a complete rollback. Git history supplies a reproducible configuration path, not a universal undo button.

### Comparison

| Reference or record | What it identifies | Operational use | Main limitation |
|---|---|---|---|
| Moving branch | Current branch tip | Follow ongoing integration | The content can change without a fixed release identifier |
| Commit identifier | One repository revision | Tie review and deployment to exact content | Does not prove runtime health or artifact provenance by itself |
| Protected release tag | Named release revision | Human-readable deployment target | Protection depends on repository controls |
| Live cluster inspection | Observed resources now | Diagnose behavior and drift | Does not preserve prior desired intent |

## How it works in practice

The health network keeps common manifests and a production overlay in a Git repository. The release manager approves a commit after checking the replica count, resource requests, and image reference. The controller watches the production path. The team records the revision deployed in the change ticket and confirms the controller reports the expected source revision and synchronization status.

A simplified change might look like this:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: scheduler
spec:
  replicas: 5
  template:
    spec:
      containers:
      - name: scheduler
        image: registry.example.org/health/scheduler@sha256:0123456789abcdef
```

The digest above is illustrative, not a usable image. In a real repository, CI publishes an image and a reviewed update records its actual immutable digest. The code review compares that digest and the replica change with the ticket. The merge creates a new commit. The controller fetches that revision and applies the manifests according to its configured policy. Operations checks the source revision, rendered workload, rollout condition, and application metrics.

If the rollout fails, first identify whether the fault is in the image, configuration, or cluster capacity. If the previous image and manifest are known to work, create a revert or a new corrective commit. Keep the failed revision in history. After review, allow the controller to consume the new revision. Validate that the intended pods are running and that the service recovers. Record any database or external side effect separately because restoring YAML cannot reverse it automatically.

When a direct production edit is necessary during an incident, record the reason, scope, and expiration in the incident channel. Then bring the intended value into Git promptly. Otherwise reconciliation may restore the repository value, or the next operator may mistake the emergency edit for approved configuration. If preserving the temporary value is safer, create a commit for it and review the follow-up change that removes it. Avoid hiding it with a forced push.

## Common pitfalls

- **Deploying from a moving reference without recording its resolved revision.** Record the commit or artifact identity used for the change.
- **Assuming Git history proves live health.** Check controller status, workload readiness, and service signals as separate evidence.
- **Using a mutable image tag as the only release identifier.** Adopt a traceable artifact policy and record the resolved image identity.
- **Rewriting history to remove an undesirable change.** Preserve the record and add a reviewed corrective revision.
- **Treating a manifest revert as reversal of all effects.** Check migrations, data writes, and external actions independently.
- **Leaving emergency edits undocumented.** Capture the incident reason and reconcile the chosen value back into the reviewed source.

## Exam focus

- Explain how version history supports audit and recovery.
- Distinguish a stable revision identifier from a moving branch name.
- Relate source revision, processed artifact, and live cluster state.
- Recognize why recovery should preserve an auditable change record.

## Summary

- Versioned desired state records approved intent and its history.
- Immutable references let a team identify the content approved for a deployment.
- Repository history and live cluster observations answer different questions.
- A recovery change should preserve history and account for external side effects.
- Emergency edits need an explicit path back into the managed source.
