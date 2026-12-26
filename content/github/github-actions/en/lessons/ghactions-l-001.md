---
id: ghactions-l-001
exam: github-actions
objective_ids:
- gha-author-1
lang: en
title: Choose workflow triggers and control their scope
summary: Map repository events, filters, manual starts, and scheduled work to a least-privilege workflow design.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
  title: Events that trigger workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Workflow triggers are events that cause a workflow to run
  - You can configure your workflows to run when specific activity on GitHub happens
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A workflow is a configurable automated process made up of one or more jobs
  - You must create a YAML file to define your workflow configuration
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
A regional health network maintains a private repository for deployment tooling. Its release job must run when a signed release tag is pushed, while pull requests should run validation without deployment credentials. The operations lead also needs an occasional manual recovery run and a nightly report. The workflow must express those entry points clearly so a routine code review can predict when privileged work starts.
:::

## What you need to know

### Events, activity types, and filters

A workflow trigger is declared under the top-level `on` key. An event identifies the kind of GitHub activity, such as a push, pull request, release, or a scheduled time. Some events have activity types. For example, an issue event can represent opening, editing, or labeling an issue. Specifying `types` narrows the event to the activities that matter. Without a deliberate filter, a workflow can run more often than its owners expect.

Events can also have filters. A `push` can be limited to branches, tags, or paths. A `pull_request` can be limited to target branches and changed paths. These filters control whether the workflow run is created. They do not make a job safe by themselves. Review permissions and secrets separately, especially when a workflow can process a contribution from outside the trusted team.

A scheduled workflow uses a cron expression. Its timing follows UTC, so convert the intended local maintenance window and account for daylight saving changes. A schedule is useful for reports and periodic checks, but should not be used to promise precise minute-level execution. GitHub may delay scheduled work during high load. For a strict operational deadline, use an external scheduler or a deployment process with explicit service guarantees. Record the expected delay and the owner who will respond when a scheduled run fails. A green schedule entry alone does not confirm that the report reached its destination.

### Manual and external starts

`workflow_dispatch` enables an operator to start a workflow from the Actions interface, GitHub CLI, or REST API. The workflow file must exist on the default branch for manual dispatch to be available. The caller also needs write access. Optional inputs can collect a target environment or a change ticket, but they are user-supplied values. Validate them before using them in shell commands or privileged deployment logic.

`repository_dispatch` is a way for an external system to request a workflow run. It is not a generic webhook receiver for every event. The external caller must authenticate through GitHub's API, and workflow code should validate the event type and payload fields it depends on. Keep the payload narrow. Never treat a field sent by an external integration as authorization to deploy by itself.

### Trigger scope and trust

The event determines the run context, but permissions and job conditions determine what that run can do. A pull request validation workflow can use read-only `GITHUB_TOKEN` permissions and avoid deployment secrets. A release workflow can use a protected environment, where reviewers and branch restrictions control access to deployment credentials. Separate workflows can make these boundaries easier to inspect.

Avoid duplicate runs when events overlap. A pull request update can cause both a `push` and a `pull_request` workflow. Decide whether both are required. If not, narrow one trigger or use concurrency with a group key that matches the work being superseded. Concurrency can cancel or queue runs according to its configuration; it is not a substitute for deciding which events are valid.

| Start mechanism | Typical use | Scope control | Operational concern |
|---|---|---|---|
| `push` | Validate a branch or publish a tag | Branch, tag, and path filters | A branch push is not necessarily a release |
| `pull_request` | Test proposed changes | Base branch and path filters | Treat untrusted contributions carefully |
| `schedule` | Periodic report or maintenance check | Cron schedule | Runs can be delayed; cron uses UTC |
| `workflow_dispatch` | Operator initiated recovery or release | Inputs and caller permissions | File must be on default branch; validate inputs |
| `repository_dispatch` | External integration requests work | Event type and payload checks | External payload is untrusted input |

A trigger review should distinguish the event payload from the conditions that admit a run. For a pull request, the target branch filter describes the base branch, while path filters describe changed file paths. A skipped run can therefore be expected when no configured path matches. Record that behavior in the repository runbook so a maintainer does not treat every absent check as an infrastructure failure. Scheduled workflows have a different operational concern: their schedule is defined in UTC, and busy periods can delay execution. A nightly process should be safe to run late and should not rely on exact wall-clock timing for a destructive action. For sensitive work, use a separate job or workflow with its own permissions and environment gate. The event decides when work is eligible to start; job conditions and authorization determine what the eligible run may do. Review both layers when a workflow is changed.

## How it works in practice

The team separates ordinary validation from deployment. The validation workflow runs for pull requests and pushes to the default branch. The release workflow listens for version tags and manual recovery requests. Both files live under `.github/workflows` and use `.yml` extensions.

```yaml
name: Validate
on:
  pull_request:
    branches: [main]
  push:
    branches: [main]
permissions:
  contents: read
jobs:
  checks:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/validate.sh
```

This trigger set validates proposed changes and the resulting default-branch update. It grants only repository-content read permission. The example uses a major action tag for readability; production policy may require pinning third-party actions to full commit SHAs.

For deployment, narrow the event to release tags and provide a separate manual path for recovery:

```yaml
name: Deploy
on:
  push:
    tags: ['v*']
  workflow_dispatch:
    inputs:
      target:
        description: Deployment target
        required: true
        type: choice
        options: [staging, production]
permissions:
  contents: read
  id-token: write
jobs:
  deploy:
    runs-on: ubuntu-latest
    environment: production
    steps:
      - uses: actions/checkout@v4
      - name: Deploy approved artifact
        run: ./scripts/deploy.sh
```

Before using this design, align the selected environment with the validated input. The compact example fixes the environment to production, so the `target` input is illustrative and should either be removed or wired to a controlled environment mapping. Do not interpolate arbitrary input into a shell command. A safer implementation checks a finite set of values in workflow expressions or a script and quotes data as data. Use protected environment rules where human approval is required.

When a workflow appears not to run, inspect the event and filters before debugging its steps. Confirm the workflow file was present on the expected branch, then compare the pushed ref with branch and tag patterns. For a pull request, verify the target branch and changed paths. For a manual run, check that the file is on the default branch and the operator has write access. These checks distinguish trigger selection from a job that started and then failed.

:::predict Evidence: a pull request should run validation without deployment credentials, while a release tag and an operator-initiated recovery run may deploy; the manual workflow file is on the default branch. Which trigger and permission design fits the evidence?
Answer: keep pull request validation read-only and separate; use a tag-filtered push plus `workflow_dispatch` for deployment, validate the dispatch input, and gate credentials through the protected deployment environment.
:::

:::warning Common pitfalls
- **Treating a tag push as a branch release.** Add an explicit tag pattern and test it against the actual naming convention.
- **Assuming a path filter controls authorization.** It only affects trigger matching. Keep permissions and secret boundaries explicit.
- **Scheduling in local time without conversion.** Convert the intended time to UTC and review daylight-saving behavior.
- **Exposing deployment secrets to pull requests.** Keep deployment in a trusted workflow or protected environment with narrow permissions.
- **Trusting a dispatch payload.** Validate event names, input choices, and data before using them.
:::

:::exam-lens Exam focus
- Read an event declaration and predict the repository activity that starts a run.
- Distinguish event filters from job conditions and permission controls.
- Identify when manual dispatch is available and who can invoke it.
- Choose an appropriate trigger for scheduled, external, branch, or tag-driven work.
:::

## Summary

- Events and their filters determine whether GitHub creates a workflow run.
- Activity types narrow events that represent several kinds of action.
- Manual dispatch needs `workflow_dispatch`, a default-branch workflow file, and write access.
- Trigger scope does not replace least-privilege permissions or input validation.
- Keep privileged deployment work separated from untrusted contribution checks.
