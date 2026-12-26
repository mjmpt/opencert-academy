---
id: ghf-l-017
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-4.1
lang: en
title: Automate repository work with GitHub Actions
summary: Understand workflows, events, jobs, runners, and actions so routine checks run at the right point in a
  repository's lifecycle.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/get-started/understand-github-actions
  title: Understanding GitHub Actions
  checked: '2026-12-13'
  expect:
  - automate your build, test, and deployment pipeline
- url: https://docs.github.com/en/actions/writing-workflows/choosing-when-your-workflow-runs/events-that-trigger-workflows
  title: Events that trigger workflows
  checked: '2026-12-13'
  expect:
  - specific activity on GitHub happens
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
A finance software team has a pull request that changes a payment reconciliation service. Reviewers currently ask the author to run formatting and unit tests manually, and an occasional merge lands without either check. The team wants a repeatable workflow that runs on pull requests and provides a visible result before merge.
:::

## What you need to know

### A workflow describes automated repository work

GitHub Actions is a continuous integration and continuous delivery platform. A workflow is a configurable automated process defined in a YAML file in the repository. It can build and test pull requests, deploy merged changes, or respond to other repository activity. Workflows are versioned with the source, so a change to automation can be reviewed and reverted like other code.

A workflow begins when a configured trigger event occurs. Events include repository activity such as a push or pull request. Workflows can also run on a schedule or from an event outside GitHub, depending on the trigger. Selecting the trigger is an operational choice: a pull request check should run before integration, while a deployment may be restricted to a trusted branch after review. Filters can narrow which branches, paths, or activity types cause a run. Avoid a trigger so broad that unrelated changes consume time or expose deployment credentials unnecessarily.

### Jobs, steps, runners, and actions have distinct roles

A workflow contains one or more jobs. Each job runs on a runner, which supplies the execution environment. A job contains steps that run commands or use reusable actions. A job can run independently from other jobs, or depend on earlier jobs when order matters. Steps within one job execute in sequence and share that job's workspace, which lets a checkout step make repository files available to later build commands.

An action is a reusable unit that performs a task, such as checking out code or configuring a tool. A shell command in a `run` step is not itself an action. A runner can be hosted by GitHub or self-hosted and maintained by the organization. Choose a runner with the operating system and tools the job needs. Self-hosted runners give the organization control over the machine but also create patching, isolation, and cleanup responsibilities. Do not expose a persistent internal runner to untrusted pull request code without a deliberate security design.

### Results support review and release decisions

A CI workflow can run formatting checks, tests, and build steps when a pull request is opened or updated. Its conclusion appears in the repository's workflow run and can be surfaced as a status check. Branch protection can require selected checks before merge. This ties the process to a concrete review gate instead of relying on an author's comment that tests passed locally.

A deployment workflow has a different consequence. It can publish artifacts or change an environment, so its trigger, permissions, secrets, and environment protection deserve careful review. Keep permissions scoped to the operations required. Store credentials in GitHub's secrets and variables features rather than in workflow YAML. Give deployment jobs explicit dependencies on successful checks when the deployment should only follow a validated build.

Workflows can use conditions and expressions to decide whether jobs or steps run. This helps avoid deploying from an untrusted branch, but the condition must reflect the actual trust boundary. A workflow file is executable automation. Review changes to it with the same care as changes to application code, especially when it handles write permissions or production access.

## How it works in practice

The team wants unit tests on pull requests and a deployment only after changes reach the production branch. A simplified workflow can make the check visible:

```yaml
name: Validate
on:
  pull_request:
    branches: [main]
jobs:
  tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: make test
```

The `pull_request` event is the trigger. The `tests` job runs on a GitHub-hosted Ubuntu runner. The checkout action retrieves the repository contents, then the `run` step executes the project's test command. The sample is deliberately limited to validation. A real team should use action versions and runner labels that match its maintenance policy.

A separate deployment workflow could listen for a push to `main`, but it should also use appropriate environment controls and least-privilege permissions. If deployment requires test results, put the relevant job in the same workflow and declare that deployment depends on the test job. That dependency prevents the deployment job from starting before the prerequisite succeeds. Review any secrets access and confirm that fork-originated pull requests cannot reach deployment credentials.

| Need | Workflow element | Decision to make |
|---|---|---|
| Start automation | Trigger event | Which activity should cause this run? |
| Group related work | Job | Can these tasks run independently? |
| Choose execution environment | Runner | Which operating system and trust level fit? |
| Perform ordered tasks | Steps | What commands or reusable actions are needed? |
| Enforce review policy | Status check and branch rules | Which successful checks are required before merge? |

When debugging a failed run, inspect the event and the step that failed before changing the workflow. A test failure may show that the code is incorrect, while a setup failure may indicate a missing tool or an unavailable dependency. A skipped job may be following a condition or dependency exactly as written. Check the run summary, job graph, and step output, then reproduce the narrow failure in a safe branch. Avoid rerunning a deployment job merely to clear a red indicator until you understand whether it made changes before failing. For a workflow that processes both pull requests and pushes, trace which event context is present and whether branch filters match. Small, explicit workflows are easier for reviewers to reason about than one large file with many indirect conditions. Document what a required check validates so reviewers know what a green result does and does not prove.

:::predict A workflow should check proposed changes, but its only configured event is a scheduled run. The job succeeds each night. Why is there no run when a pull request opens?
The configured schedule does not subscribe the workflow to pull request activity. Review the event declaration and relevant filters, then confirm that a qualifying pull request starts the intended job.
:::

:::warning Common pitfalls
- Running deployment on every pull request. Restrict deployment to a trusted event and branch, and use environment protections where needed.
- Confusing a workflow with an action. The workflow coordinates jobs; actions perform reusable tasks inside steps.
- Assuming jobs share a filesystem. Jobs are separate execution units unless artifacts or other transfer mechanisms are used.
- Letting a test result remain advisory when merge safety depends on it. Configure required status checks in repository rules.
- Giving every workflow broad write permissions. Grant only the permissions needed by each job.
- Treating a self-hosted runner as maintenance-free. Patch it, isolate jobs, and control what untrusted code can execute there.
:::

:::exam-lens Exam focus
- Identify workflows as YAML-defined automation processes.
- Match triggers to repository activity, schedules, or external events.
- Distinguish jobs, steps, runners, and reusable actions.
- Explain how CI checks can support pull request review and branch rules.
- Recognize why deployment triggers, secrets, and permissions need tighter controls.
:::

## Summary

- GitHub Actions automates build, test, deployment, and other repository tasks.
- A trigger event starts a workflow.
- Jobs run on runners and contain ordered steps.
- Actions package reusable tasks, while `run` steps execute commands.
- Status checks can support merge rules, and deployment jobs need careful trust boundaries.
