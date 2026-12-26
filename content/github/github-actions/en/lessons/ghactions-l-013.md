---
id: ghactions-l-013
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-consume-1
lang: en
title: Read triggers and run history as one record
summary: Reconstruct why a workflow ran by matching event configuration to run details and repository history.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
  title: Events that trigger workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - workflow_dispatch
  - Last commit on the GITHUB_REF branch or tag
- url: https://docs.github.com/en/actions/how-tos/troubleshoot-workflows
  title: Troubleshooting workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - 'review your workflow''s on: field'
  - skipped if the commit message contains a skip annotation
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
A release engineer sees two deployment runs after a busy morning, but only one corresponds to the approved release branch. A developer also reports that a pull request check did not appear after a documentation-only commit. The team needs to determine which configuration and event produced each run before changing the workflow.
:::

## What you need to know

### Start with the event declaration

A workflow's `on` key lists the events that can start it. The event name alone is not the whole rule. A workflow may also constrain branches, tags, paths, or activity types. Read the complete event block and compare its filters with the repository event. A `push` filter can restrict runs to selected branches. A `pull_request` filter can limit the base branch or paths. If a change does not match the configured filter, there may be no run to inspect.

For example, `push` and `pull_request` describe different repository events. A push is a ref update. A pull request event reflects activity on a proposed change, such as opening or synchronizing it. A single commit can be associated with both a push and a pull request update, so two runs may be expected when both events are configured. To establish why a run started, use the run's event label and ref alongside the workflow's event filters. Do not infer the trigger from the job name or from the branch name alone.

### Read the run record carefully

The Actions run page provides the workflow name, event, branch or tag, commit, status, and timing. Open the run summary first, then inspect the job and step logs. These fields answer different questions. The event identifies the trigger type; the ref indicates the branch or tag context; the commit identifies the revision being evaluated. A manual dispatch has a selected branch or tag. GitHub documents the dispatch SHA as the last commit on that selected ref. The person who clicked the button and the run's commit are useful context, but neither proves that a deployment step completed.

Use the run attempt number when comparing retries. A rerun creates another attempt associated with a run, and its logs can differ from the original attempt if external conditions changed. Preserve the failing attempt's step output before rerunning. The event and commit usually remain the relevant starting facts for diagnosis, while the attempt tells you which execution produced the current log. Record the workflow file path and revision too, especially when a workflow has been edited during the incident.

### Missing runs have several causes

A missing run is not automatically a runner failure. First check whether the workflow file exists on the default branch when the event requires it. Then compare the event and filters. GitHub also documents that a commit message skip annotation can cause a workflow that would otherwise run on `push` or `pull_request` to be skipped. Pull requests with merge conflicts do not run on `pull_request`. A workflow may also have been disabled. These are control-flow explanations, distinct from a run that started and failed on a job.

Scheduled events can be delayed during periods of high load. A scheduled workflow does not promise a precise start time. If the task is time-sensitive, use run history to distinguish a delayed start from a missing schedule entry or a failed job. Avoid manually dispatching a production deployment just to test a schedule unless the workflow's manual path has equivalent guardrails and the change is authorized.

### Treat event context as evidence, not intent

A workflow file says what should match, while a run says what GitHub evaluated. The commit can alter the workflow itself, so inspect the version associated with the run rather than assuming the default branch copy is identical. Compare the event payload, filters, selected ref, commit, and logs. If a workflow uses expressions or conditions, inspect those too: the event may start the workflow while a job-level condition prevents a particular job from running.

A skipped job differs from a skipped workflow. If a run exists but a job says skipped, look at its `if` condition and dependencies. If there is no run, inspect trigger availability, branch and path filters, skip annotations, conflicts, and workflow enablement. This distinction narrows the search without changing configuration prematurely.

## How it works in practice

A repository team expects validation on pull requests into `main` and publication on pushes to version tags. Its workflow begins:

```yaml
name: Validate and publish
on:
  pull_request:
    branches: [main]
  push:
    tags: ['v*']
jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/validate.sh
```

A run shows event `push`, ref `refs/tags/v2.4.0`, and commit `4e6a...`. That evidence matches the tag filter. A push to `main` would not satisfy the configured push filter, although a pull request targeting `main` can start the workflow. The reviewer should inspect the exact workflow at the recorded commit, confirm the tag points to the intended release commit, and read the job result before describing the deployment outcome.

For a missing pull request run, use this sequence:

1. Confirm the pull request targets `main` and has no merge conflict.
2. Open the workflow file from the default branch and confirm the `pull_request` event is declared.
3. Compare branch and path filters with the pull request base branch and changed paths.
4. Check the commit message for a skip annotation and confirm the workflow is enabled.
5. If a run exists, inspect job conditions and dependency results rather than treating a skipped job as a missing trigger.

Write down the findings before altering filters. If the cause was a deliberate skip annotation, no workflow edit is needed. If the branch filter excludes an intended target, propose the smallest filter change and review the resulting event coverage.

## Comparison table

| Evidence | What it tells you | What it does not prove |
|---|---|---|
| `on` declaration and filters | Which event shapes can match | That an event actually occurred |
| Run event and ref | What event type and ref GitHub associated with a run | That every job started or succeeded |
| Commit SHA | Which repository revision the run evaluated | That the workflow file on the default branch was identical |
| Job and step logs | Where an executed job stopped or failed | Why no run was created |
| Attempt number | Which execution produced the visible attempt logs | That rerunning is safe for production |

:::predict Evidence: a run record shows event `push`, ref `refs/tags/v2.4.0`, and commit `4e6a...`; the workflow's `push` filter is `tags: ['v*']`, while `pull_request` targets `main`. Which declaration matches the run, and what must be checked before saying publication succeeded?
Answer: The tag push matches the `push` filter. Inspect the run's job and step results and the workflow revision at that commit before claiming publication succeeded.
:::

```oca-lab
{
  "id": "ghactions-l-013-trigger-evidence",
  "type": "branch",
  "title": "Explain a run and investigate an absent check",
  "prompt": "Use synthetic event and run evidence to distinguish a matching trigger from a missing workflow run.",
  "trademark": "Illustrative GitHub Actions learning exercise using synthetic team evidence.",
  "start": "tag-run",
  "nodes": {
    "tag-run": {
      "prompt": "The run record says event `push`, ref `refs/tags/v2.4.0`, commit `4e6a...`. The workflow declares `push.tags: ['v*']` and `pull_request.branches: [main]`. How should the run be classified?",
      "choices": [
        {
          "label": "Attribute the run to the `pull_request` branch filter because the release came from a change.",
          "verdict": "avoid",
          "outcome": "The explanation conflicts with the event recorded on the run.",
          "explain": "Use the event label and ref in the run record rather than inferring a trigger from repository history."
        },
        {
          "label": "Match the tag ref to the `push` tag filter, then inspect the run's jobs and steps for the outcome.",
          "verdict": "best",
          "outcome": "The trigger is explained by the configured tag pattern without assuming the deployment succeeded.",
          "explain": "The event and ref identify the matched trigger; job and step results establish execution outcome.",
          "next": "missing-check"
        }
      ]
    },
    "missing-check": {
      "prompt": "A documentation pull request targeting `main` has no run record. The team has not yet checked changed paths or the commit message. What is the next diagnostic step?",
      "choices": [
        {
          "label": "Rerun the latest deployment attempt and treat that as a test of the missing pull request trigger.",
          "verdict": "avoid",
          "outcome": "An existing deployment attempt does not establish why a different event produced no run.",
          "explain": "Diagnose the absent trigger from workflow availability, event filters, and repository evidence."
        },
        {
          "label": "Compare the workflow version on the default branch and its event filters with the pull request, then check paths and skip annotations.",
          "verdict": "best",
          "outcome": "The team checks documented causes of an absent run before changing configuration.",
          "explain": "Filters and commit skip annotations can prevent a run; a runner log cannot explain a run that was never created."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Assuming a branch push triggers every workflow. Check event filters and distinguish a branch push from a tag push.
- Treating a missing run as a runner outage. Check skip annotations, merge conflicts, filters, disabled state, and default-branch requirements first.
- Reading only the workflow's current version. Compare the file at the run's commit because the workflow itself may have changed.
- Calling a job-level `if` skip a trigger failure. A run can exist while one job is intentionally skipped.
- Rerunning before saving the original failure evidence. Preserve the first attempt logs and identify any external state that could make a retry behave differently.
:::

:::exam-lens Exam focus
- Infer which configured events can produce a particular run.
- Match a run's event, ref, and commit to the workflow configuration.
- Diagnose why a push or pull request did not create a run.
- Distinguish a missing workflow run from a skipped job or failed step.
:::

## Summary

- Read the complete `on` block, including filters and activity types.
- Use event, ref, commit, and workflow revision together to explain a run.
- Inspect job conditions when a run exists but a job did not execute.
- Check skip annotations, conflicts, default-branch rules, and disabled state when a run is absent.
- Preserve attempt logs before repeating operational actions.
