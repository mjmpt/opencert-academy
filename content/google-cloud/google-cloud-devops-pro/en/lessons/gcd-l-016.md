---
id: gcd-l-016
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-2.1
lang: en
title: Manage artifacts and approval gates in delivery workflows
summary: Publish identifiable build outputs, control trigger identities, and place approvals at the release boundary.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/build/docs/building/store-artifacts-in-artifact-registry
  title: Store artifacts in Artifact Registry
  checked: '2026-12-13'
  expect:
  - Artifact Registry Writer role
  - repository does not exist
- url: https://docs.cloud.google.com/build/docs/securing-builds/gate-builds-on-approval
  title: Gate builds on approval
  checked: '2026-12-13'
  expect:
  - approving builds
  - pending build
- url: https://docs.cloud.google.com/build/docs/automating-builds/create-manage-triggers
  title: Create and manage build triggers
  checked: '2026-12-13'
  expect:
  - require approval
  - service account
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
A healthcare analytics team has a Cloud Build pipeline that creates a container image and deploys it to a test service. The production deployment currently rebuilds the branch after a manager approves a change. A dependency update merged during the approval window, so the deployed image was never the image that passed tests. The team needs a traceable artifact flow and an approval point tied to the exact candidate.
:::

## What you need to know

### Build once, identify, then promote

A delivery pipeline produces artifacts that later stages consume. For a container, Cloud Build can publish the image to Artifact Registry. The repository must exist, and the build identity needs permission to write there. If the repository is in a different project or a user-specified service account runs the build, grant Artifact Registry Writer to that identity in the repository project. Permissions on the build project alone do not automatically grant access across project boundaries.

After publication, identify the exact image by digest or an immutable version reference. A human-readable tag can make an artifact easier to locate, but tags can be reassigned. Avoid treating a mutable tag as the only evidence of what was tested. Record the source revision, build identifier, and artifact digest together. A deployment stage can then reference the same image that passed the earlier tests.

Rebuilding after approval can produce a different artifact even when the source branch appears unchanged. Dependencies, base images, build tools, and external inputs can change. If policy requires a new build, rerun validations and review the new output. When the pipeline supports promotion of the existing artifact, that provides a clearer chain from source to production.

### Approval state and authority

Cloud Build triggers can require approval before a build executes. A triggered build can remain pending until a user with the required permission approves it. Denial prevents that build from starting. The approval workflow can carry an optional message and URL, useful for linking a change request or release record. Build approval is an authorization checkpoint, not a feature that determines whether test results are correct.

Place the approval at the point where a human decision is needed. A pull request validation build usually should start automatically and run quickly. A production release build may wait for a release manager. If the entire build waits before tests run, reviewers may approve a change without current validation. A pipeline can separate fast automated checks from the deployment action that requires approval, while preserving the approved artifact identity.

The trigger’s service account is central to this boundary. Cloud Build uses the service account specified on the trigger for builds invoked by that trigger. The build configuration’s service account setting is ignored for trigger-executed builds. Therefore, inspect the trigger identity when diagnosing permissions. Give validation triggers read and test permissions, and grant release triggers only the resources they must write. If the release flow uses another project’s Artifact Registry repository, grant access there specifically.

### Repository and event controls

Repository triggers can filter events by branch, tag, or changed paths. These filters control when a build is invoked, while approvals decide whether a pending build may start. A protected tag can designate a release candidate, but it does not prove that the image was reviewed. A manual trigger can support a controlled operation, but the person invoking it and its identity still need appropriate policy.

Treat trigger creation and configuration changes as privileged operations. Someone who can change the trigger’s branch pattern or service account may alter what code runs and what resources it can reach. Keep trigger definitions and build configuration under review where supported, and monitor changes to the delivery system itself.

| Decision | Suitable control | What it does not do |
|---|---|---|
| Which commit starts validation? | Repository event and branch filters | Does not approve production deployment |
| Which image is deployed? | Artifact digest or immutable reference | Does not establish that checks passed |
| Who may publish an image? | Trigger service account IAM | Does not validate the source code |
| May release execution proceed? | Required build approval | Does not replace testing or artifact tracking |
| Can another project receive the image? | Writer grant on its repository | Does not grant unrelated project access |

## How it works in practice

The team modifies its workflow so the validation trigger builds a candidate and publishes it to a staging Artifact Registry repository. The trigger uses a service account with source-read, logging, and repository-write permissions. The build runs tests and records the image digest with the commit identifier. A separate production release trigger references that digest rather than rebuilding the branch.

The release trigger is configured to require approval. Its service account can deploy to the production service but cannot modify the staging repository’s permissions or administer unrelated projects. The release manager sees the pending build, opens the linked change record, and compares the source commit, test status, and image digest with the approved candidate. The reviewer approves only when those values match the release record.

If the production repository resides in a separate project, an administrator grants the release build identity the required Artifact Registry role on that repository. The grant is scoped to the repository project and is verified with a controlled release test. If the build reports permission denied, the operator confirms the trigger’s service account rather than adding a broad role to the developer who created the trigger.

When a build is rejected, the team corrects the issue and follows the documented resubmission process. It does not silently bypass approval by creating an alternate trigger with broader access. If the source changes after validation, the candidate is rebuilt, checks run again, and the new artifact receives a new digest. The approval refers to the current candidate only.

:::warning Common pitfalls
- **Rebuilding mutable source after approval.** Promote the validated artifact or rerun checks for the new build.
- **Looking only at the build YAML service account.** Trigger-executed builds use the trigger’s configured identity.
- **Granting project-wide roles to solve a repository error.** Grant the needed role on the repository boundary.
- **Approving before seeing validation results.** Keep automated checks ahead of the release decision.
- **Assuming a release tag proves artifact integrity.** Verify the digest and its source build record.
- **Allowing trigger edits without review.** Trigger changes can alter source selection, approval, and access.
:::

:::exam-lens Exam focus
- Identify the service account actually used by a trigger-launched build.
- Grant Artifact Registry access at the correct project boundary.
- Distinguish trigger filtering, build approval, and artifact identity.
- Preserve the relationship between tested source and deployed image.
- Place human approval where it controls release execution without replacing automated validation.
:::

### Artifact publication evidence

A build passes compilation and tests but fails to publish an image. The log says the destination repository does not exist. The release manager suspects the trigger identity lacks permission. The repository administrator confirms the destination was never provisioned in the requested region. Missing destination and denied write are separate conditions; a broader role cannot safely substitute for creating the correct repository. After provisioning, a retry reaches it but receives permission denied. The team then checks the trigger’s service account and effective repository access. A narrowly scoped writer grant resolves this second failure. Record both causes rather than labeling them generically as permissions. Approval is a separate release boundary. A pending build should be reviewed against source revision, build result, artifact digest, and target environment. Approval does not repair a failed build or prove the image came from the intended commit. Separate build execution from human approval where supported. Retain build identifier, revision, digest, repository, approver, time, and deployment reference. A mutable tag is helpful to people but does not uniquely identify reviewed bytes. If a tag moves, the release record should still name the digest actually deployed. Recheck that the approved artifact matches the deployment input.

:::predict The first publish reports a missing repository; after provisioning the intended location, retry reports permission denied for the trigger identity. What are the two corrections?
Provision the intended repository in the correct location, then grant the configured build identity only the repository write permission needed to publish. Verify the artifact identity before approval.
:::

## Summary

- Cloud Build can store container outputs in Artifact Registry when the repository and IAM grants are ready.
- Trigger service accounts define permissions for triggered builds.
- A digest or immutable reference ties deployment to a specific artifact.
- Approval holds a build until an authorized person approves it.
- Approval, tests, IAM, and artifact tracking solve different delivery risks.

### Evidence and operational handoff

The release record should make the source-to-artifact chain easy to reconstruct during an incident. Store the commit identifier, trigger name, build identifier, test result, image digest, approver, and target environment in the deployment record. If the deployed service behaves differently from the tested candidate, responders can compare the deployed digest with the approved record before considering a rollback. Keep the record in the system already used for change management, and restrict edits so that it remains reliable evidence. A dashboard link alone is not enough if its underlying build or artifact is later deleted.

A reviewer should also know what a successful approval means in the release process. The approval authorizes the pending build to proceed; it does not certify that the artifact is free of defects or that the change meets every policy. The pipeline should record its automated checks separately, including failures and exceptions. This separation helps auditors see whether a person approved a tested candidate or whether an exception bypassed a required control. If an emergency release uses a documented exception, retain its owner, scope, expiry, and follow-up review with the release record.
