---
id: ghactions-l-041
exam: github-actions
objective_ids:
- gha-secure-9
lang: en
title: Reuse dependencies safely and retain useful workflow evidence
summary: Choose caches for reusable inputs, artifacts for run outputs, and retention settings that match operational
  needs.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/dependency-caching
  title: Dependency caching (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Caching these files can speed up your workflow runs
  - Use artifacts when you want to save files produced by a job
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/workflow-artifacts
  title: Workflow artifacts (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - "An artifact is a file or collection of files produced during a workflow run"
  - "share that data with another job in the same workflow"
- url: https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/enabling-features-for-your-repository/managing-github-actions-settings-for-a-repository
  title: Managing GitHub Actions settings for a repository (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - "Configuring the retention period for checks, workflow runs, commit statuses, artifacts, and logs in your repository"
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Scenario
A software company runs a test workflow on every pull request. Each clean hosted runner downloads the same package dependencies, while the release job uploads a signed build and test report for auditors. The team wants faster runs without making a cache a required input, and it needs a clear retention rule for release evidence.
:::

## What you need to know

### Cache and artifact solve different problems

A dependency cache reuses files that are expensive to download or regenerate, such as a package manager's download directory. It can reduce network traffic and elapsed time on later runs. It is an optimization only. The workflow must still succeed when no matching cache exists, because entries can be unavailable, evicted, or invalidated by a changed key. The build should resolve dependencies from its normal lock file and registry when a cache miss occurs.

An artifact preserves files produced by a run. Typical examples include a compiled package, test results, screenshots, logs, or a coverage report. An artifact can survive job completion and can pass data from one job to another. A cache instead supplies reusable inputs to a later run. A cache is not a suitable archive for the exact release binary or audit report because it is designed for reuse and can be replaced or removed.

### Keys, scope, and trust

A cache key should change when the relevant dependency inputs change. A common pattern hashes a lock file, so an updated dependency graph leads to a different key. A broad key can restore stale or incompatible files. A very narrow key can miss on every run. Use a restore key only when older cached data remains safe to reuse, and let the package manager validate its own contents. Do not place credentials, tokens, private keys, or other secrets in a cache. A workflow that can read a cache receives its contents as input, so treat restored files as untrusted and ensure the build validates or regenerates them as needed.

Cache access has scope rules, including branch restrictions. A pull request workflow should not be given unnecessary write access to shared cache data. In particular, allowing untrusted changes to write a cache that trusted workflows later consume creates a poisoning path. Keep write access limited to workflows whose code and triggers have been reviewed. The cache's presence must not substitute for checking out reviewed source or validating build outputs.

### Retention is an operational policy

Artifacts and logs have retention periods. Repository settings define a period for newly created objects, subject to organization or enterprise limits. A workflow may also set a shorter retention period for an individual artifact where the upload action supports it. A changed repository setting is not retroactive for existing artifacts. If an audit needs a longer record, confirm the applicable cap and preserve the required record through an approved archive process rather than assuming a setting change will extend old runs.

Retention should fit the purpose. Short-lived diagnostic output may need only enough time for a team to triage a failure. A release artifact may need to remain available through a supported deployment and rollback window. Very long retention increases storage consumption and keeps sensitive build output available longer. Define what evidence is required, who can download it, and how the team handles an expiration before selecting a duration.

### API management and permissions

GitHub exposes REST endpoints for Actions settings and artifact management. Administrative endpoints require appropriate authorization and permissions. A workflow should not receive repository administration rights just to upload a build artifact. Prefer the narrow token available to the job for routine artifact upload. Have an administrator or a separately controlled maintenance process change repository-wide retention settings. For automation that calls a settings endpoint, check the endpoint's permission requirements and response before treating the policy as changed.

## How it works in practice

The team uses a Node project with a committed lock file. The dependency cache is keyed to the operating system and lock-file hash. The build always runs the package manager install command, which validates the dependency graph and fills missing cache entries. The release job uploads the final archive and test report as artifacts, naming them with the workflow run or commit identifier so responders can identify their origin.

```yaml
steps:
  - uses: actions/checkout@v4
  - uses: actions/setup-node@v4
    with:
      node-version: '22'
      cache: npm
      cache-dependency-path: package-lock.json
  - run: npm ci
  - run: npm test
```

This setup-node cache is for npm's package data, not for the release archive. The exact action versions shown are illustrative; production workflows should follow the repository's action pinning policy. A cache miss does not skip `npm ci`, so the package manager still installs from the lock file. A dependency update changes the lock-file hash and avoids treating the previous dependency set as an exact match.

After the build and tests pass, persist their outputs separately:

```yaml
- name: Upload release evidence
  uses: actions/upload-artifact@v4
  with:
    name: release-evidence-${{ github.sha }}
    path: |
      dist/application.tar.gz
      reports/junit.xml
    retention-days: 30
```

The repository owner checks whether the organization allows this duration and whether release rollback or audit requirements need a longer period. If a separate maintenance job changes organization retention through the REST API, it uses an appropriately scoped administrative identity and verifies the returned status. It does not expose that credential to pull request code.

Use the run page to confirm that the cache step reports a hit or miss, then compare duration across several representative runs. A single hit does not prove a useful speedup. Check that clean builds pass after temporarily removing the cache, because recoverability is part of the design. For artifacts, download one from a completed run and inspect the file list and provenance. Confirm the artifact expiration date fits the release process. The team records its retention decision in repository operations documentation, not in an assumption embedded in a cache key.

### Comparison table

| Need | Use | Reason |
|---|---|---|
| Reuse package downloads | Dependency cache | Inputs can speed later runs and can be rebuilt after a miss |
| Pass a test report between jobs | Workflow artifact | It preserves a run's produced output |
| Keep the exact release package for review | Workflow artifact | The file is tied to a specific run or commit |
| Retain a temporary compiler download | Dependency cache | It is reusable and recoverable |
| Store credentials for deployment | Neither | Secrets belong in protected secrets or an identity flow |

### Worked diagnostic: check cache recoverability and artifact identity

The test job's package download directory is reusable input, so it belongs in a dependency cache keyed to the lock file and relevant platform. The release package and test report are outputs of one run, so retain them as artifacts when downstream jobs or auditors need those exact files. Do not store credentials in either location. A cache hit is not proof of correctness; the package manager still needs to validate dependencies and the build must pass on a clean cache miss.

Review the artifact path and run identity before using it downstream. A filename such as release-evidence is not enough if several commits have produced artifacts with similar names. Include a run or commit identifier where appropriate, inspect the downloaded file list, and confirm the retention period fits the audit need. Repository setting changes do not retroactively extend existing artifacts, so preserve required records through the approved archive process.

:::predict Evidence: npm ci uses package-lock.json and can run normally without a cache; the release job must pass the exact tarball and JUnit report to an audit step. Which outputs should use a cache, and which should be retained as artifacts?
Use a dependency cache for reusable package-manager downloads, keyed to the lock file and relevant platform. Retain the produced tarball and JUnit report as artifacts tied to the run. The install must still work on a cache miss, and the artifact name, source commit, and retention need to be recorded.
:::

```oca-lab
{
  "id": "gha-041-cache-artifact-boundary",
  "type": "branch",
  "title": "Separate dependency reuse from release evidence",
  "prompt": "Synthetic run: npm ci reads package-lock.json and succeeds without cache data. The release job creates a tarball and JUnit report that an audit job must inspect. Choose the reusable input storage, then the output retention method.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "What should the team cache?",
      "choices": [
        {
          "label": "Package-manager downloads keyed by the lock file and relevant platform.",
          "verdict": "best",
          "outcome": "This speeds repeat setup while allowing npm ci to resolve dependencies after a miss.",
          "explain": "A cache is an optimization, not a required input.",
          "next": "second"
        },
        {
          "label": "The exact release tarball, so later runs can skip their build.",
          "verdict": "avoid",
          "outcome": "A cache is replaceable reusable input, not an archive for the exact release output.",
          "explain": "Keep cache misses recoverable and rebuild from the lock file."
        }
      ]
    },
    "second": {
      "prompt": "How should the tarball and report be retained for the audit job?",
      "choices": [
        {
          "label": "Put them in the dependency cache and assume they remain until the audit.",
          "verdict": "avoid",
          "outcome": "Cache entries can be replaced, evicted, or invalidated and do not provide the required release record.",
          "explain": "Use artifacts for outputs that must be retained."
        },
        {
          "label": "Upload them as run artifacts with traceable names and a retention period that fits the audit need.",
          "verdict": "best",
          "outcome": "Artifacts preserve outputs produced by this run for downstream use and review.",
          "explain": "Record the run and commit associated with the files."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating a cache hit as proof of correctness.** The current source and lock file still need to be tested. Cache contents can be stale or untrusted.
- **Saving build evidence in a cache.** A cache may be evicted or superseded. Upload the required output as an artifact.
- **Using one key for changing dependency sets.** Include a relevant lock-file hash so updates naturally produce a new exact key.
- **Caching secrets beside package files.** Cache readers can retrieve stored data. Keep credentials out and rotate any secret accidentally included.
- **Increasing retention without checking policy limits.** Organization and enterprise settings can cap a repository's chosen period.
- **Assuming policy changes affect old runs.** Retention configuration applies to newly created items; inspect existing evidence separately.
:::

:::exam-lens Exam focus
- Choose a cache for reusable dependencies and an artifact for files produced by a run.
- Explain why a workflow must remain correct when a cache misses.
- Select a cache key that changes with dependency inputs.
- Apply retention based on evidence needs, access, and configured limits.
- Separate routine artifact access from administrative retention changes.
:::

## Summary

- Caches reuse recoverable files and can speed up later workflow runs.
- Artifacts preserve outputs and can transfer them between jobs.
- Cache keys should track the inputs that determine cached contents.
- Never treat cache data as a secret store or trusted release archive.
- Retention applies under repository, organization, and enterprise limits.
- A changed retention setting does not extend artifacts already created.
