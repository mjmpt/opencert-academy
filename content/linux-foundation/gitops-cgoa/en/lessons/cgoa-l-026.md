---
id: cgoa-l-026
exam: gitops-cgoa
exam_version: Current public CGOA outline checked 2026-12-13
objective_ids:
- gitops-cgoa-tooling-2
lang: en
title: Select a versioned source and artifact store
summary: Evaluate Git, OCI registries, and object storage as sources for desired state and packaged configuration.
origin: ai-draft
sources:
- url: https://opengitops.dev/
  title: OpenGitOps principles
  checked: '2026-12-13'
  expect:
  - complete version history
  - complete version history
- url: https://fluxcd.io/flux/components/source/gitrepositories/
  title: Git Repositories (Flux)
  checked: '2026-12-13'
  expect:
  - interval at which the Git repository must be fetched
  - stored artifact for commit
- url: https://fluxcd.io/flux/components/source/ocirepositories/
  title: OCI Repositories (Flux)
  checked: '2026-12-13'
  expect:
  - OCIRepository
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
A managed hosting provider operates clusters for customers with strict separation requirements. Today, teams store Kubernetes configuration in Git, but a new platform team proposes publishing signed configuration bundles to an OCI registry for promotion between environments. Operations also has an object storage bucket containing generated manifests. The change board needs to decide which system is authoritative and how a cluster can prove which exact configuration it applied.
:::

## What you need to know

### Git as a state source

Git provides a history of commits, branches, tags, and reviews. It is well suited to authoring declarative state because changes can be proposed, discussed, and tied to an identity and revision. A reconciler can fetch a repository and apply configuration from a selected revision or branch. The repository history provides context for why the desired state changed, while access controls govern who can propose and merge changes.

A branch name is a moving reference. If a controller tracks a branch, a later commit can change the desired state without changing the branch string. This is often appropriate for continuous delivery, but production evidence should include the observed commit identifier. A tag may communicate a release, but mutable tags still require policy and registry controls. When exact reproducibility matters, record an immutable revision or content digest where the tool supports it.

Git is not a secret store. Repositories can expose content to every user with read access, and deleting a secret from the latest commit does not erase it from prior history. Store secret material through an approved secret management mechanism and commit only encrypted or reference data where the chosen model requires it. Reconcile read access with the sensitivity of the configuration.

### OCI artifacts and object stores

An OCI registry can hold artifacts addressed by repository and tag or digest. GitOps tooling can consume OCI artifacts as sources, which can separate source authoring from cluster delivery. A CI workflow can render, validate, and package a versioned artifact, then publish it for a reconciler. This creates a promotion boundary: staging and production can consume the same artifact digest after approvals. The registry must still enforce access, retention, and integrity controls.

An object store can hold files or bundles and may provide versioning, access policies, and lifecycle rules. It is useful for generated artifacts or inputs that are naturally stored as objects. It does not automatically provide the code review, branching, and merge discussion familiar from Git. If an object store is chosen as the desired-state source, the team must define how edits are authorized, versioned, reviewed, and rolled back. A mutable key such as `production/latest.yaml` is weak evidence of exactly what was applied.

Do not confuse a source of desired configuration with a controller's internal cache or generated artifact. A reconciler may fetch Git and produce an immutable artifact for its own processing. That artifact supports efficient distribution, but the reviewed source remains the repository revision. Similarly, an OCI registry may store an exported package, while the repository retains the change history and build recipe.

### Choosing the source boundary

The best choice depends on who authors the state, how it is reviewed, how it is promoted, and what the cluster can reach. Git is usually the natural authoring system when teams need pull requests and human-readable change history. OCI is useful when a tested package should move through environments without being rebuilt differently. Object storage may fit generated configuration or existing data workflows, provided version identity and review controls are explicit.

Network and identity design matter. A cluster-side agent usually needs outbound access to its source and authentication with least privilege. Give each environment or tenant a restricted identity. Avoid sharing a broad credential that can read every customer's configuration. Plan credential rotation and test what happens when access is revoked. Availability of the source is part of deployment availability: a new desired revision cannot be fetched during an outage if the source is unreachable and no usable artifact is cached.

State-store selection also affects incident response. Operators need to answer: which exact revision was observed, which source identity fetched it, what rendered resources resulted, and whether reconciliation succeeded. Retain controller events and source status for a useful period. Keep rollback procedures practical, such as reverting a commit or republishing a prior immutable artifact, and ensure the reconciler can observe that action.

## How it works in practice

The hosting provider adopts a Git authoring repository and an OCI promotion artifact. Engineers submit changes to Git. CI validates schemas, policy, and manifests, then packages the approved revision. The pipeline publishes an artifact using a digest. A Flux source object can track an OCI repository; an environment Kustomization refers to the source artifact and a path. The exact resource fields depend on the controller API version, so the team uses the current API reference and validates manifests before rollout.

The release record includes the Git commit, artifact digest, validation result, and approval ticket. Staging reconciles that digest first. Operators review controller status and application telemetry. Production then references the same digest, avoiding a rebuild that could produce different bytes. If a defect appears, the team changes the production source reference to the previously approved digest and observes reconciliation. It does not overwrite the old artifact under a familiar tag.

For a direct Git source, a Flux GitRepository identifies the remote URL and a fetch interval. A Kustomization references that source and selects a repository path. The controller reports the fetched revision and produces an artifact for downstream reconciliation. Operators inspect status and events when fetching or rendering fails. A branch update may be detected by the configured polling interval; a changed resource specification is processed without waiting for that normal interval according to Flux documentation.

A disciplined incident check might be:

```sh
kubectl describe gitrepository -n flux-system platform-config
kubectl describe kustomization -n flux-system customer-a
flux events --for Kustomization/customer-a
```

These commands inspect controller state; they do not prove that an application is healthy. The incident record should capture the reported revision, source readiness, reconciliation condition, and relevant workload health. Avoid pasting credential-bearing URLs or secret values into the incident ticket.

If the team uses object storage instead, it should require immutable version identifiers or checksums in the deployment record, protect writes with narrowly scoped identities, and retain prior versions for rollback. Review automation must validate content before making a version eligible for production. A bucket with versioning enabled is not automatically a Git replacement: administrators still need a clear proposal and approval process.

## Comparison

| Store | Strength | Main control to design | Useful evidence |
|---|---|---|---|
| Git repository | Reviewable source history and collaboration | Branch, merge, and read policies | Commit ID and review record |
| OCI registry | Distributable, addressable packaged artifacts | Immutable digest, signing, retention, pull access | Artifact digest and verification result |
| Object storage | Simple storage for files and generated bundles | Versioning, write policy, validation, promotion workflow | Object version ID or checksum |

:::predict Staging and production both report the same OCI digest, but production cannot retrieve the artifact after a registry retention change. The Git commit still contains the source definitions and review record. Does the matching digest prove that production can recover without changing the state source?
No. A digest identifies artifact content, but it does not ensure the registry still retains or serves that content. The Git record preserves the source and review trail, while the packaged artifact remains a separate availability dependency. Confirm the registry retention policy, access path, and whether the artifact can be rebuilt from the recorded source and inputs. Restore the approved artifact or its availability through the controlled release process, then verify the reconciler's observed revision and status. Avoid silently switching production to a mutable tag or an unreviewed rebuild, because that would weaken the evidence linking the deployed state to its approved inputs.
:::

```oca-lab
{
  "id": "gitops-cgoa-026-source-artifact-branch",
  "type": "branch",
  "title": "Trace the production source",
  "prompt": "Use revision, digest, and access evidence to select a recoverable source path.",
  "start": "provenance",
  "nodes": {
    "provenance": {
      "prompt": "The release ticket approves Git commit d28b11. Staging and production both reference OCI digest sha256:ab44. Production status says it last applied d28b11, but the registry now returns not found for that digest. What should the operator establish first?",
      "choices": [
        {
          "label": "Check registry retention and access evidence, then determine whether the exact artifact can be restored or reproducibly rebuilt from the approved recorded inputs.",
          "next": "recovery",
          "verdict": "best",
          "outcome": "The missing dependency is investigated with provenance intact",
          "explain": "A digest identifies content but does not guarantee availability. The approved Git revision and release records are evidence for restoration or controlled rebuild."
        },
        {
          "label": "Change production to the latest tag and consider the incident closed because staging used the same digest previously.",
          "verdict": "avoid",
          "outcome": "A mutable reference breaks release traceability",
          "explain": "The latest tag may resolve to different content. Prior staging success does not restore the unavailable artifact or verify what production will fetch now."
        }
      ]
    },
    "recovery": {
      "prompt": "The registry audit confirms cleanup removed the digest. A reproducible build from commit d28b11 and the recorded build inputs produces digest sha256:ab44. What is the safe next step?",
      "choices": [
        {
          "label": "Publish the verified artifact through the approved release path, confirm registry retrieval by digest, and observe production reconciliation status.",
          "verdict": "best",
          "outcome": "Availability and reconciliation are checked separately",
          "explain": "Restoring the exact content and confirming it can be fetched addresses the dependency. Reconciler status then shows whether the configured state was processed."
        },
        {
          "label": "Edit the live workload to use a locally cached image and leave Git and the registry unchanged.",
          "verdict": "avoid",
          "outcome": "An untracked live edit creates drift",
          "explain": "The change would not repair the declared source or artifact availability and may be overwritten by reconciliation. Keep the recovery in the reviewed source and artifact path."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Recording only a branch name.** Capture the resolved commit or immutable artifact identity for each production reconciliation.
- **Treating a registry tag as immutable.** Use digests and enforce publication policy when exact artifact identity matters.
- **Putting credentials in Git URLs or manifests.** Use controller-supported secret references and narrowly scoped identities.
- **Assuming object versioning provides code review.** Add a review and promotion process before an object version can become production state.
- **Confusing fetched artifacts with the authoritative source.** Record both the reviewed source revision and the artifact used by the controller.
- **Ignoring source outages.** Test cached behavior, access recovery, and rollback while respecting the controller's documented behavior.
:::

:::exam-lens Exam focus
- Compare Git history and review workflows with artifact-oriented registries and file stores.
- Identify why immutable revision identity improves reproducibility and audit evidence.
- Relate source authentication and network reachability to reconciliation reliability.
- Distinguish an authoritative desired-state store from a controller's fetched or rendered artifact.
:::

## Summary

- Git supports reviewed changes and durable history for desired state.
- OCI registries can distribute versioned packages, with digests identifying exact artifacts.
- Object stores need explicit review, version, and promotion controls to act as state sources.
- Record the revision or artifact identity that production actually reconciled.
- Protect source access and keep rollback tied to an available, known version.
