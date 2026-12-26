---
id: ghactions-l-007
exam: github-actions
objective_ids:
- gha-author-7
lang: en
title: Read workflow context and pin its dependencies
summary: Use run metadata at the right workflow stage and make action references stable.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/contexts
  title: Contexts reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - The github context contains information about the workflow run and the event that triggered the run
  - "You can use most contexts at any point in your workflow"
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Pin actions to a full-length commit SHA
  - Pin references to actions to a commit SHA in your workflow files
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
A regional retailer runs a deployment workflow after pushes and pull requests. A release record must identify the triggering commit and branch, including when a pull request is merged. A security review also found actions referenced by movable version tags, so the team needs reliable metadata and dependency controls before production deployment.
:::

## What you need to know

### Contexts describe the run

GitHub Actions contexts are structured objects containing run, event, runner, job, step, and configuration data. An expression accesses a property using syntax such as `${{ github.ref }}` or `${{ github.sha }}`. The `github` context describes the workflow run and the event that started it. Other contexts have narrower meanings. For example, `runner.os` identifies the runner operating system, while `steps.build.outputs.digest` refers to an output from a step with that identifier.

The `github` context is not interchangeable with environment variables. GitHub provides many default variables to the runner when a step executes. Context values can also be evaluated while GitHub is preparing a job, before a runner starts. This matters for job-level conditions: a condition can select whether to dispatch a job based on a context value, while a shell command only runs after the job reaches a runner. The context availability table in the workflow reference documents which contexts are permitted for each workflow key. Do not assume every context can appear in every key.

### Interpret ref and SHA with event semantics

`github.ref` is a fully formed branch or tag reference, but its value depends on the event. A push to a branch uses a branch ref such as `refs/heads/main`. A tag push uses `refs/tags/v2.4.0`. For an unmerged `pull_request` event, the ref is the pull request merge branch. For `pull_request_target`, it is the base branch ref. This difference can affect deployment conditions and audit records. A check for `refs/heads/main` has a specific meaning; a test for a short branch name may not distinguish branches from tags.

`github.sha` is the commit SHA associated with the triggering event, and the precise commit depends on that event. A pull request workflow may therefore report a merge commit rather than the contributor's head commit. If the record needs both, use the relevant event data and document the intended interpretation. `github.run_id` remains stable for reruns of one workflow run, while `github.run_attempt` increments for each rerun attempt. Logging run ID and attempt helps an operator find the correct attempt without treating the two as the source revision.

The complete `github` context includes `github.token`. Dumping the entire object for debugging can expose security-sensitive values or event data. Prefer a small allowlist of fields. Treat branch names, titles, commit messages, and other event-derived values as untrusted when they enter scripts, shell commands, or generated files.

### Pin action references deliberately

A workflow action reference commonly uses `owner/repository@ref`. A major version tag is readable and maintainers may move it to a newer commit. A branch reference is even more clearly mutable. A full commit SHA fixes the action source to a specific Git object. GitHub documents SHA pinning as the strongest option for repositories that cannot use a workflow dependency lockfile, and advises verifying that the SHA belongs to the intended action repository rather than a fork.

Pinning makes code review reproducible. It does not prove that the selected code is safe. Review the action source, permissions, network behavior, and release history. Keep a process for updating pins after reviewing upstream releases. GitHub's workflow dependency lockfile feature can record action dependencies, including transitive action dependencies. Its documented scope has limits, and reusable workflow calls still need their own full-SHA references. Follow the controls available for the repository and platform version in use.

| Reference style | What it tells the reviewer | Operational tradeoff |
|---|---|---|
| `@v4` tag | A readable release family | Maintainer may move the tag |
| `@main` branch | Track current branch contents | Content can change at any time |
| Full commit SHA | Exact action revision | Updates require reviewed pin changes |

## How it works in practice

The retailer's workflow should decide deployment eligibility with event-aware metadata, then record a minimal run identity. Here, pull requests run checks, while production deployment is limited to pushes to the protected `main` branch. The expression is evaluated by Actions before a runner executes the conditional job.

```yaml
name: Build and deploy
on: [push, pull_request]

jobs:
  deploy:
    if: github.event_name == 'push' && github.ref == 'refs/heads/main'
    runs-on: ubuntu-latest
    steps:
      - name: Record revision metadata
        env:
          RUN_ID: ${{ github.run_id }}
          RUN_ATTEMPT: ${{ github.run_attempt }}
          SOURCE_SHA: ${{ github.sha }}
          SOURCE_REF: ${{ github.ref }}
        run: printf 'run=%s attempt=%s sha=%s ref=%s\n' "$RUN_ID" "$RUN_ATTEMPT" "$SOURCE_SHA" "$SOURCE_REF"
      - uses: actions/checkout@<reviewed-full-commit-sha>
```

The placeholder must be replaced with a reviewed full commit SHA before the workflow is used. It is intentionally not an invented hash. The environment mapping keeps context evaluation in the workflow expression layer and passes values to the shell as quoted variables. It also avoids interpolating an event value directly into shell source. In production, retain the exact SHA and ref in the deployment record only if the retention and access policy allows it.

Before merging, validate the condition against representative events. For a branch push to `main`, `event_name` is `push` and `ref` is `refs/heads/main`, so the deployment job is eligible. A push to a release tag has a tag ref and does not pass. A pull request event does not pass the event-name test, regardless of its merge ref. These checks should be visible in a review note so a future condition edit is not mistaken for cosmetic YAML cleanup.

A maintainer updates the checkout action by finding the official action repository's release commit, checking that the SHA is from the expected repository, reading the change, and updating the workflow. The reviewer confirms that the SHA has the required full length and that the action version is compatible with the workflow. After the change, run the workflow on a non-production branch and inspect its run log. Record the pin update in the normal dependency review process.

### Operational verification

A deployment record should make it possible to connect the application release to its workflow attempt and source revision. Verify that the logged `run_id`, `run_attempt`, and `sha` match the Actions run page and checked-out revision. Do not log the whole `github` object to get these values. If an operator sees a different SHA after a rerun or pull request, inspect the event type and run attempt before concluding that metadata is corrupt.

The action pin is an independent control. Confirm the file contains the reviewed SHA and that no other invocation still uses a floating tag. If the repository adopts a dependency lockfile, ensure the lockfile is updated in the same reviewed change and that required workflow calls are pinned under their documented rules. A successful run only proves that this execution completed; it does not establish that an action's source is trustworthy or that future updates will remain safe.

:::predict Evidence: production deploys only on a push where `github.ref` is `refs/heads/main`; pull requests also run the workflow, and checkout currently uses a movable action tag. Which checks keep the run record and action source deliberate?
Answer: gate deployment with the event name and full branch ref, record only needed run metadata such as `github.sha`, and replace the movable action tag with a reviewed full commit SHA from the intended repository.
:::

:::warning Common pitfalls
- **Treating `github.ref` as a short branch name.** Compare the full ref and event type so tags and pull request refs are handled deliberately.
- **Assuming `github.sha` always means a contributor's head commit.** Interpret it according to the triggering event and capture the head SHA separately when the audit requires it.
- **Confusing run ID with source identity.** Keep the commit SHA in the deployment record; run ID identifies the workflow run.
- **Printing the entire context during debugging.** Select the needed fields and avoid exposing token or untrusted event data.
- **Pinning to a SHA copied from an unrelated fork.** Verify its repository origin and review the corresponding source.
- **Leaving a stale pin forever.** Schedule reviewed updates so fixes and compatible releases can be adopted intentionally.
:::

:::exam-lens Exam focus
- Select a context property that answers a run, event, branch, revision, or runner question.
- Explain why context availability differs by workflow key and execution stage.
- Interpret branch, tag, pull request, and pull request target refs according to the event.
- Distinguish run identifiers and attempt numbers from commit identity.
- Choose full commit SHA pinning for stable action code and explain the update review it requires.
:::

## Summary

- Context objects expose structured workflow metadata, but allowed contexts depend on the workflow key.
- Ref and SHA values must be read with the triggering event in mind.
- Record only the metadata needed to trace a deployment.
- A full commit SHA fixes the action revision that the workflow requests.
- Review the SHA source and action code, then maintain pins through controlled updates.
