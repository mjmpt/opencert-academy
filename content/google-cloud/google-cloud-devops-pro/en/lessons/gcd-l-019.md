---
id: gcd-l-019
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-2.3
lang: en
title: Manage application secrets through versioned releases
summary: Manage application secrets through versioned releases.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/secret-manager/docs/best-practices
  title: Secret Manager best practices (Google Cloud)
  checked: '2026-12-13'
  expect:
  - principle of least privilege
  - Reference secrets by their version number
- url: https://docs.cloud.google.com/secret-manager/docs/rotation-recommendations
  title: About rotation schedules (Google Cloud)
  checked: '2026-12-13'
  expect:
  - immutable payload
  - rollback to use the older secret version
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
A logistics company rotates a database credential after an access review finds the same password in several deployment files. The team must remove the exposed value, grant production only the access it needs, and avoid restarting every service against an untested credential at once. The platform engineer designs a versioned rollout with a reversible recovery step.
:::

## What you need to know

### Separate secret material from configuration
Configuration describes how an application behaves in an environment. Secret material, such as a password or API token, grants access and needs narrower handling. Keep non-secret settings in ordinary configuration where they can be reviewed. Put secret values in Secret Manager, and grant the runtime identity only the access it requires. A repository reference to a secret resource name is not the secret payload, but access policies still determine who can retrieve that payload.

Secret Manager organizes a secret separately from its versions. Each version contains an immutable payload and has a number. This supports a controlled update: create a new version, test it, and deploy a configuration that refers to that specific version. Google recommends using version numbers for production references rather than relying on the `latest` alias. A bad value behind `latest` can reach workloads immediately, while a pinned version can be validated and rolled back through the normal release process.

Treat secret rotation as a coordinated change with the external system that accepts the credential. Adding a new Secret Manager version does not by itself make a database or API accept the value. The rotation process must establish the new credential with the external service, publish it as a new version, deploy consumers, confirm adoption, then retire the previous value. If the external system permits two valid credentials temporarily, this overlap can reduce interruption risk.

### Grant access to the workload identity
Applications should access secrets as their runtime identity, not by reading a developer’s local credentials or a static key embedded in an image. Apply least privilege at the narrowest practical resource scope. Separate production and nonproduction projects or secrets when their access boundaries differ. Keep secret access logs enabled where the organization needs an audit trail, and monitor unexpected access patterns.

Secret delivery method matters. Some integrations expose values as environment variables or files; other applications can call the Secret Manager API directly. Choose the supported integration that matches the application and its refresh behavior. Environment variables are convenient but are fixed for a running process in many deployment patterns, so a newly added version may require a restart or rollout. Direct API retrieval offers different control but requires error handling, caching decisions, and quota planning.

Do not put secret values in build logs, command-line arguments, crash reports, or diagnostic output. A pipeline should pass a resource reference or retrieve a value through an authorized identity. Masking helps reduce accidental display, but it is not a substitute for preventing the value from entering logs in the first place.

### Plan rotation and rollback
Rotation limits the useful lifetime of a leaked value and helps remove access from people or systems that no longer need it. A schedule is a notification mechanism for a rotation workflow, not an automatic guarantee that an external credential has been changed. Secret Manager sends notifications through a configured Pub/Sub topic, and a subscriber must perform the rotation work. Build that workflow to tolerate retries and partial completion.

Keep the previous version available during the rollout until consumers have moved and the new credential has been verified. If the new value fails, restore the previous configuration through a release or create a replacement version according to the rotation design. Disabling an old version before destroying it gives a reversible interval to discover lingering consumers. Permanent destruction should follow confirmation that no active workload still depends on it.

| Pattern | Strength | Operational concern |
|---|---|---|
| Pinned secret version | Predictable release and rollback | Configuration must be updated for each rotation |
| `latest` alias | Simple for development and prototypes | A new bad value can affect workloads immediately |
| Runtime API retrieval | Can centralize secret access | Application must handle access failures and refresh behavior |
| Secret in deployment file | Easy to discover in source | Broadens exposure and complicates cleanup |

## How it works in practice

The platform team first removes the exposed value from future builds and checks repository history and build logs under its incident process. Deleting a file in a new commit does not invalidate a credential already copied elsewhere, so the database administrator creates a replacement credential. The team stores the new payload as a Secret Manager version using an approved secure mechanism, then updates the deployment configuration to reference the numbered version.

A conceptual configuration should carry the version resource name, not the value:

```text
projects/prod-project/secrets/orders-db-password/versions/42
```

The production service’s runtime identity receives the minimum Secret Manager access needed for that secret. A staging service uses a separate identity and a separate secret. The team deploys the new revision to a limited target, verifies database connectivity and application behavior, and then expands the rollout. Once all instances use version 42, operators observe the service for stale connections and missed consumers. They disable the old version, wait through the organization’s recovery window, and destroy it only after confirming the old credential is no longer needed.

For automation, the pipeline should resolve and pin a version as part of a reviewed release, or the application should retrieve a deliberately chosen version at startup. Avoid resolving `latest` continuously in production unless immediate fleet-wide adoption is an explicit and tested design choice. Ensure the application’s failure mode is safe: a Secret Manager timeout should not cause the process to print secret values or silently run with a hard-coded fallback.

### Build a safe rotation workflow
A rotation subscriber should be idempotent. If it receives a duplicate notification, it should determine whether the target credential was already created and avoid creating incompatible parallel changes. Track progress with durable state and restrict the subscriber’s identity to the permissions required to add or access versions. Do not use a broad default project role solely to make the workflow convenient.

Plan for peak secret access during restarts and autoscaling. A fleet restart can create a burst of reads, so estimate usage and check quotas. Cache retrieved values only as long as the application’s security and rotation requirements allow. For a database connection pool, coordinate credential changes with connection refresh so old sessions do not conceal a failed rollout.

### Keep the audit trail useful
Record which secret resource and version a release used, but do not record its payload. Link the deployment to the change request and rotation event. Review access logs and IAM bindings periodically. For an incident, identify whether exposure came from source control, build output, overbroad access, or a compromised runtime. Rotate every copy or dependent integration that might still trust the old value.

:::warning Common pitfalls
- **Putting the value in CI variables or source files without need.** Prefer a managed secret reference and authorized runtime access.
- **Using `latest` for a production rollout without a staged plan.** Pin the version so it can be validated and rolled back.
- **Assuming a rotation notification changes the external system.** Ensure a subscriber performs and verifies the actual rotation.
- **Deleting the old version immediately.** Disable it first, observe for lingering consumers, then destroy after confirmation.
- **Granting project-wide access to every service.** Scope access and separate environment identities.
:::

:::exam-lens Exam focus
- Distinguish secret resources from immutable secret versions.
- Choose version pinning when production requires controlled rollout and rollback.
- Explain why rotation includes external systems and consumer deployment.
- Apply least privilege to runtime secret access and preserve audit evidence.
:::

### Rotation rollout diagnosis

A team creates Secret Manager version 42 and deploys a revision pinned to it. Most instances connect, but a few report authentication failures. The team tests the new credential through an approved path and confirms it works. Inventory shows the affected instances still use a revision pinned to version 41. Another theory is denied access to version 42, but access records show successful reads by those instances. Stale consumers explain the evidence. Finish the rollout, verify every active revision and connection, then disable the old version and observe through the recovery window before destruction. Secret payloads are immutable, so rotation coordinates external credential change, new version creation, deployment, adoption evidence, and retirement. A schedule or notification prompts work but does not itself rotate a database password. Different delivery methods have different refresh behavior; a successful read does not prove a running process or connection pool adopted the value. Record resource and version references, revisions, access decisions, and event times, never payloads. Scope each runtime identity to its intended secret. In triage, separate denied access, invalid credentials, stale processes, and external database policy using their own evidence. Deleting a source file does not invalidate a credential already copied elsewhere. Keep a rollback path until consumers are proven current.

:::predict Version 42 authenticates in a test and affected instances read it, but inventory shows they still run revisions pinned to version 41. What should happen next?
Complete and verify deployment of the revision pinned to version 42, then observe all consumers before disabling the former credential. Evidence indicates stale instances.
:::

```oca-lab
{
  "id": "gcd-devops-019-secret-version-rollout",
  "type": "branch",
  "title": "Complete a versioned secret rotation",
  "start": "first",
  "nodes": {
    "first": {"prompt":"Version 42 works in a test and affected instances read it, but they still run revisions pinned to version 41. What does this show?","choices":[{"label":"Complete rollout to the revision pinned to version 42.","next":"second","verdict":"best","outcome":"The team resolves stale consumers.","explain":"Successful authentication and reads rule out invalid payload and denied access; inventory identifies old revisions."},{"label":"Publish version 43 and immediately destroy version 41.","verdict":"avoid","outcome":"The consumer gap remains.","explain":"Another version does not update pinned revisions, and destruction removes recovery."}]},
    "second": {"prompt":"All instances use version 42 and connection health is stable. What is next?","choices":[{"label":"Delete the secret resource.","verdict":"avoid","outcome":"Active service access is disrupted.","explain":"The service still depends on the resource and version 42; retire only the obsolete version."},{"label":"Disable version 41, observe through the recovery interval, then destroy after confirming no dependency.","verdict":"best","outcome":"Retirement is evidence based and reversible for a period.","explain":"Disabling first can reveal overlooked consumers before permanent destruction."}]}
  }
}
```

## Summary

- Keep secret payloads out of source, images, and logs.
- Use a numbered version for predictable production release behavior.
- Coordinate external credential changes with secret publication and application rollout.
- Keep the former version available until the new version is proven across consumers.
- Restrict runtime access and design rotation automation for retries and peak demand.
