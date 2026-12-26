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
- url: https://git-scm.com/docs/git-log
  title: Git log
  checked: '2026-12-26'
  expect: ['Show commit logs']
- url: https://git-scm.com/docs/git-diff
  title: Git diff
  checked: '2026-12-26'
  expect: ['Show changes between commits']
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
A regional health network operates a patient scheduling service in three Kubernetes clusters. After an urgent capacity change, an engineer edits a replica count directly in production, then a later deployment resets it. The operations lead needs every environment to identify the exact approved configuration it runs and to recover a prior configuration without guessing.
:::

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
        image: registry.example.org/health/scheduler@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
```

The digest above is illustrative, not a usable image. In a real repository, CI publishes an image and a reviewed update records its actual immutable digest. The code review compares that digest and the replica change with the ticket. The merge creates a new commit. The controller fetches that revision and applies the manifests according to its configured policy. Operations checks the source revision, rendered workload, rollout condition, and application metrics.

If the rollout fails, first identify whether the fault is in the image, configuration, or cluster capacity. If the previous image and manifest are known to work, create a revert or a new corrective commit. Keep the failed revision in history. After review, allow the controller to consume the new revision. Validate that the intended pods are running and that the service recovers. Record any database or external side effect separately because restoring YAML cannot reverse it automatically.

When a direct production edit is necessary during an incident, record the reason, scope, and expiration in the incident channel. Then bring the intended value into Git promptly. Otherwise reconciliation may restore the repository value, or the next operator may mistake the emergency edit for approved configuration. If preserving the temporary value is safer, create a commit for it and review the follow-up change that removes it. Avoid hiding it with a forced push.

### Worked case: version identity across a delayed promotion

A data platform release is approved on Tuesday for a staging environment and promoted to production on Thursday. The ticket names tag `release-candidate`, while the repository has since received two unrelated commits. Production reports a different image digest from the staging record even though both dashboards display the same tag. The release manager suspects a cluster cache. The build engineer suspects that the tag was moved. The platform operator checks source and artifact evidence before restarting anything.

The staging deployment record contains commit `91bd20` and an image digest beginning with `sha256:aa10`. The current tag resolves in the registry to a digest beginning with `sha256:bb42`. Production’s controller fetched commit `91bd20`, but its manifest refers to the moving tag and the runtime reports the newer digest. This supports a mutable artifact reference, not a stale Git fetch. The two later repository commits are unrelated and did not change the selected manifest. Restarting pods would likely pull the same current tag again, so it would not restore the approved artifact.

The release owner confirms that the earlier digest remains available and is compatible with the current configuration. A reviewed source change replaces the moving tag with the approved immutable digest. The controller reconciles the new manifest revision, and the operator checks both the declared reference and the runtime image identity. Staging and production now point to the intended artifact. The release ticket is amended to include both the source commit and artifact digest, then the registry policy owner investigates how the tag was retargeted.

This case illustrates why version identity has multiple dimensions. A commit identifies repository content, but not necessarily the bytes fetched through a mutable external reference. An artifact digest can identify image content, but does not show who approved the manifest that selected it. A release record should connect the reviewed configuration revision, resolved artifact identity, target, and health evidence. The exact evidence available depends on the platform, so operators should use documented controller and registry fields rather than assume every system reports the same identifiers.

The team does not rewrite repository history to make the earlier tag appear stable. It preserves the incident record and creates a new reviewed desired state. The follow-up includes retention checks for approved artifacts and a promotion rule that carries forward the resolved digest. If the previous digest had been unavailable, the team would have needed a different approved recovery plan; it could not truthfully claim to reproduce staging from the tag alone.

### Check the production overlay

The incident ticket says that an engineer changed capacity at the cluster console. Another reviewer says that Git already records the change. Inspect the patch history before deciding whether the repository needs another edit.

```oca-lab
{
  "id": "cgoa-l-013-replica-history",
  "type": "terminal",
  "cwd": "/work/production",
  "title": "Inspect the scheduler patch",
  "prompt": "The production overlay contains a replica patch for scheduler. Compare its two latest revisions in this simulated checkout. The latest commit on this branch changes the patch.",
  "promptText": "review@lab:production$",
  "hostTitle": "review@lab:production",
  "envBadge": "Simulation",
  "welcome": "The production overlay contains a replica patch for scheduler. Compare its two latest revisions in this simulated checkout. The latest commit on this branch changes the patch.",
  "tasks": [
    {
      "id": "history",
      "prompt": "Show the two latest one-line commit records for replicas.yaml.",
      "hint": "git log -2 --oneline -- replicas.yaml",
      "accept": [
        "^git\\s+log\\s+\\-2\\s+\\-\\-oneline\\s+\\-\\-\\s+replicas\\.yaml$"
      ]
    },
    {
      "id": "diff",
      "prompt": "Compare replicas.yaml between the parent of HEAD and HEAD.",
      "hint": "git diff HEAD~1 HEAD -- replicas.yaml",
      "accept": [
        "^git\\s+diff\\s+HEAD\\~1\\s+HEAD\\s+\\-\\-\\s+replicas\\.yaml$"
      ]
    }
  ],
  "commands": {
    "git log -2 --oneline -- replicas.yaml": "e813f9b Raise scheduler capacity\n602e846 Set scheduler baseline",
    "git diff HEAD~1 HEAD -- replicas.yaml": "diff --git a/replicas.yaml b/replicas.yaml\nindex 291f6f5..4031cf0 100644\n--- a/replicas.yaml\n+++ b/replicas.yaml\n@@ -3,4 +3,4 @@ kind: Deployment\n metadata:\n   name: scheduler\n spec:\n-  replicas: 3\n+  replicas: 5"
  }
}
```

The patch moves from three replicas to five. That establishes the value in this checkout. Check the revision applied by the controller and compare available replicas with the declared count before closing the incident. A pending Pod could leave the service short of capacity even when Git and the Deployment agree.

:::predict Staging records commit `91bd20` with an image digest beginning with `sha256:aa10`. Production fetched the same commit, but its manifest uses `release-candidate`, which now resolves to a digest beginning with `sha256:bb42`. The runtime reports the newer digest. What evidence best explains the mismatch?
The moving image tag explains it: the source commit is current and identical to the staging record, while the artifact reference resolves to different content. Verify that the approved digest is still available and compatible, then make a reviewed source change to that immutable reference and confirm the runtime identity afterward. Restarting without changing the reference would continue selecting the current tag target.
:::

:::warning Common pitfalls
- **Deploying from a moving reference without recording its resolved revision.** Record the commit or artifact identity used for the change.
- **Assuming Git history proves live health.** Check controller status, workload readiness, and service signals as separate evidence.
- **Using a mutable image tag as the only release identifier.** Adopt a traceable artifact policy and record the resolved image identity.
- **Rewriting history to remove an undesirable change.** Preserve the record and add a reviewed corrective revision.
- **Treating a manifest revert as reversal of all effects.** Check migrations, data writes, and external actions independently.
- **Leaving emergency edits undocumented.** Capture the incident reason and reconcile the chosen value back into the reviewed source.
:::

:::exam-lens Exam focus
- Explain how version history supports audit and recovery.
- Distinguish a stable revision identifier from a moving branch name.
- Relate source revision, processed artifact, and live cluster state.
- Recognize why recovery should preserve an auditable change record.
:::

## Summary

- Versioned desired state records approved intent and its history.
- Immutable references let a team identify the content approved for a deployment.
- Repository history and live cluster observations answer different questions.
- A recovery change should preserve history and account for external side effects.
- Emergency edits need an explicit path back into the managed source.
