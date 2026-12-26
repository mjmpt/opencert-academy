---
id: ghactions-l-010
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-10
lang: en
title: Choosing caches and artifacts for workflow data
summary: "Choose caching for reusable inputs, artifacts for outputs, and retention settings for run history."
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/dependency-caching
  title: Dependency caching
  expect:
  - Artifacts versus dependency caching
  - files you frequently use
  checked: '2026-12-13'
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/workflow-artifacts
  title: Workflow artifacts
  expect:
  - persist data after a job has completed
  - workflow artifacts
  checked: '2026-12-13'
- url: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/remove-workflow-artifacts
  title: Removing workflow artifacts
  expect:
  - custom retention period
  - By default, GitHub stores build logs and artifacts for 90 days
  checked: '2026-12-13'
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
A data platform team spends several minutes downloading the same package dependencies on every pull request. The build also needs to pass a compiled test bundle from one job to a separate integration job, and auditors need the final package available after the run. The workflow owner must choose which files belong in a cache and which must be preserved as artifacts, then set a retention period that matches the records policy.
:::

## What you need to know

### Cache reusable inputs that can be recreated

A dependency cache speeds up later workflow runs by retaining files that are expensive to download or rebuild and do not change often. Package manager downloads are a common candidate. A workflow should still succeed when the cache is absent: the job must be able to download or regenerate the files. A cache hit is an optimization, not a required input to the build.

A cache key identifies the content and context expected by a workflow. Include dependency lockfile data so a changed dependency set uses a different key. A restore key can allow a related cache when the exact key is absent, but the build must validate or update the restored content. Do not cache credentials, tokens, private keys, or other sensitive values. Treat restored cache content as input that can be stale or untrusted, especially when workflows accept contributions from outside the trusted branch.

### Preserve outputs with artifacts

An artifact is output produced by a workflow run. Artifacts can remain available after the producing job ends and can be shared with another job. Typical uses include compiled binaries, test reports, screenshots, logs, and coverage results. Use an artifact when a later job needs the exact output produced earlier, or when a person needs to download a result after the workflow finishes.

Artifacts have a lifecycle. Repository, organization, or enterprise settings govern retention limits, and an individual upload can request a shorter retention period where supported by the action. The effective period cannot exceed governing limits. Once an artifact expires or is deleted, it is not a cache fallback. If a legal or audit requirement needs durable storage, arrange an approved archival destination rather than relying on a short-lived workflow artifact.

### Compare by purpose and lifecycle

| Need | Cache | Artifact |
|---|---|---|
| Reuse package downloads on later runs | Suitable | Not the intended purpose |
| Transfer a build output between jobs | Not reliable as a handoff contract | Suitable |
| Download a report after the run | Not intended for run output | Suitable |
| Recover when storage is empty | Recreate from source or package manager | Produce again by rerunning the workflow |
| Set a per-output retention period | Cache policy governs cache lifecycle | Upload action can set artifact retention |

Caching and artifacts both store files, but their semantics differ. The cache is disposable acceleration. The artifact is a named run result. A workflow that needs a build result should upload and download an artifact rather than hoping a later job sees a cache entry with the right key.

### Retention is a policy choice

Artifact and log retention is configurable at repository, organization, and enterprise levels. GitHub documents a default retention period and configurable limits that vary by repository visibility and governing policy. A workflow can set an artifact-specific retention request, but the repository or organization maximum still applies. Select a period long enough for the review or release process and no longer than the data handling policy permits.

Cache retention is separate from artifact retention. Caches are managed as reusable entries and may be evicted under storage pressure. Do not promise that a cache will remain available for a particular investigation window. If an operator needs to retain evidence, store it as a workflow artifact with a deliberate retention setting or transfer it to an approved record system.

Choose a cache key from the inputs that determine the cached material. A dependency cache commonly includes the operating system and a lockfile hash, so a changed dependency set does not silently reuse an incompatible directory. Add a restore key only when a nearby cache is safe as a starting point and the package manager can reconcile it. A cache miss must remain a normal path: the job should install or build what it needs and complete correctly. Artifacts have a different lifecycle. Name them so a reviewer can connect the uploaded file to its producing job and run, and set retention to match the audit or handoff need. Avoid using an artifact as a substitute for dependency caching across unrelated runs, or using a cache as the only copy of a release output. For a multi-job pipeline, document which job produces an artifact and which downstream job downloads it. This makes failures easier to localize and cleanup decisions easier to justify.

## How it works in practice

The team caches the package manager directory using the operating system and lockfile hash in the key. It then uploads the compiled test bundle as an artifact, downloads that artifact in the integration job, and uploads a test report for review. The dependency files can be regenerated; the bundle is a run-specific output that should match the tested source revision.

```yaml
- name: Cache npm downloads
  uses: actions/cache@v4
  with:
    path: ~/.npm
    key: npm-${{ runner.os }}-${{ hashFiles('package-lock.json') }}
    restore-keys: |
      npm-${{ runner.os }}-

- name: Upload compiled bundle
  uses: actions/upload-artifact@v4
  with:
    name: tested-bundle
    path: dist/
    retention-days: 14
```

In the downstream job, `actions/download-artifact` retrieves the named artifact from the workflow run. The integration step consumes that directory and records its test output as a separate artifact. The release manager confirms that the repository's configured maximum allows the requested fourteen-day period. If the run's artifact is needed longer, the team transfers it to the designated release or records system.

The cache key includes the lockfile hash because a dependency update changes what should be reused. The fallback key is useful only if the package manager can safely reconcile an older download cache. A cache miss is normal and should not block the build. Never make deployment correctness depend on an entry that might have been evicted.

For a pull request that executes untrusted changes, review what the job restores and writes. A low-trust workflow should not save attacker-controlled cache content that a more privileged release job later trusts. Keep sensitive outputs out of caches, avoid sharing caches as a secret transport, and use artifacts for explicit run-to-run handoffs. Name artifacts clearly so the consumer can associate them with the producing job and intended content.

:::predict Evidence: the dependency cache key includes the operating system and lockfile hash, while the tested `dist/` bundle is uploaded with `retention-days: 14`. A later integration job needs the exact tested bundle. Which stored item is the handoff, and what limits its availability?
Answer: The `dist/` artifact is the handoff because it is a run-specific output. Its requested fourteen-day retention is subject to repository or organization retention limits; the dependency cache is only reusable acceleration.
:::

:::warning Common pitfalls
- **Using a cache to pass a required binary.** Upload and download an artifact so the handoff is tied to the run.
- **Assuming a cache always exists.** Keep a normal dependency download path for cache misses.
- **Caching secrets or credentials.** Store secrets in GitHub's secret facilities and never in cache paths.
- **Setting retention without checking policy limits.** Confirm repository and organization limits first.
- **Using artifacts as a long-term archive.** Move durable records to the approved archive before expiry.
- **Trusting content restored from an untrusted workflow.** Limit cache writes and inspect the trust boundary.
:::

:::exam-lens Exam focus
- Choose a cache for reusable dependencies and an artifact for job outputs or downloadable results.
- Explain why a correct workflow must handle cache misses.
- Identify how an upload can request artifact retention and how repository policy constrains it.
- Keep sensitive information out of caches and select handoff mechanisms by lifecycle.
:::

## Summary

- Caches accelerate repeat work and can be regenerated when missing.
- Artifacts preserve outputs from a run and can transfer data between jobs.
- Cache lifecycle and artifact retention are separate controls.
- Retention requests remain subject to repository and organization policy.
- Use an approved archive when records must outlive workflow artifact retention.
