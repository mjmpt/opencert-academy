---
id: ghactions-l-033
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-secure-1
lang: en
title: Gate production deployments with environments
summary: Use environment rules to require an independent review and constrain which workflow jobs can reach production.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/deployments-and-environments
  title: Deployments and environments (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - require specific conditions to pass
  - users who initiate a deployment cannot approve
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/deployment-environments
  title: Deployment environments (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - require approval for a job to proceed
  - limit access to secrets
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
A software company deploys its customer portal from GitHub Actions. A release engineer merged a change and the workflow is ready to publish it, but the service owner must inspect the release notes and confirm the maintenance window first. The team also wants production credentials unavailable to build and test jobs.
:::

## What you need to know

### Environment as a deployment boundary

A GitHub Actions environment represents a target such as `production`, `staging`, or `development`. A job opts into that target with the `environment` property. The environment is useful because its protection rules and environment-scoped variables or secrets apply to jobs that name it. A job that does not reference `production` does not become gated merely because another job in the same workflow uses that environment.

Treat the job boundary as part of the security design. Keep compilation and test jobs separate from the deployment job. Grant the build job only the permissions it needs, then place the environment reference on the job that performs the deployment. This gives reviewers a clear pending deployment and prevents unrelated jobs from needing production credentials.

### Approval and secret timing

An environment can require one or more designated reviewers. GitHub allows up to six user or team reviewers, and one approval is enough for the job to proceed. If the environment has the prevent self-review option enabled, a person who initiated the deployment cannot approve that run, even if they are listed as a reviewer. That option is important when the person initiating a release must not also provide its independent authorization.

Environment secrets become available to a job only after its protection rules pass and the job is sent to a runner. This sequencing reduces exposure to jobs that have not been approved. It does not make an approved deployment job harmless: once released, its steps can use the secrets and runner access available to them. Review the workflow code and action dependencies before approving.

### Other protection rules

Environments can use a wait timer, deployment branch or tag policies, and GitHub App based custom protection rules. Branch policies can limit eligible refs, while reviewers provide a human decision. A wait timer delays a job for a configured interval. These controls solve different problems and may be combined. A timer does not inspect a release, and a branch allow list does not prove that the proposed artifact is safe.

Environment protection is evaluated for jobs that reference that environment. Workflows should therefore avoid using a production environment simply to gain access to its secrets in unrelated jobs. Make the production job explicit, narrow its permissions, and pass only the required artifact from earlier jobs.

### Know the plan boundary

Feature availability depends on repository visibility and GitHub plan. GitHub documents environment support for public repositories across current plans. Some protection controls and private-repository environment features require specific paid plans. Check the repository's plan before relying on an approval rule. Do not assume a workflow YAML declaration alone creates reviewer policy. The environment must exist and its rules must be configured in repository settings or through the supported API.

An environment is useful when deployment approval and deployment credentials belong together. A job declares the environment it intends to use, and the environment can carry protection rules and environment-scoped secrets. The job should not perform production changes in an earlier job that lacks the same gate. Separate build and deploy responsibilities: build outputs can be passed forward, while the deployment job waits for the required approval and then obtains only the deployment credentials it needs. Review who may approve, which branches or tags may deploy, and whether a wait period fits the change process. These controls are only effective when the workflow's permission model and repository visibility support them. Test the complete path with a non-production environment before depending on it during an incident. Also document the expected behavior when an approval is rejected or times out, so operators know whether to cancel, revise, or resubmit the run.

## How it works in practice

The release workflow can build and test first, then deploy the tested package in a separate job. The deploy job names the environment. The actual reviewer list, self-review setting, and branch policy are configured on the `production` environment in repository settings.

```yaml
name: Release
on:
  push:
    tags: ['v*']
permissions:
  contents: read
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - run: ./build.sh
      - uses: actions/upload-artifact@v4
        with:
          name: release-package
          path: dist/package.tar.gz
  deploy:
    needs: build
    runs-on: ubuntu-latest
    environment: production
    permissions:
      contents: read
      deployments: write
    steps:
      - uses: actions/download-artifact@v4
        with:
          name: release-package
      - run: ./deploy.sh dist/package.tar.gz
```

This example illustrates the placement of the boundary, not a complete production pipeline. The environment is configured outside this YAML. An administrator creates `production`, adds required reviewers, enables prevent self-review if independent approval is required, and limits deployment refs to approved release tags or protected branches. The reviewer should inspect the run, commit, artifact identity, and change record before approving.

After the build job finishes, the deploy job remains waiting until the environment rules pass. The reviewer can approve or reject it from the workflow run. Rejection fails the waiting job. On approval, the job is dispatched and can access environment secrets. Record the approved ref and confirm that the downloaded artifact came from the expected build run. Avoid rebuilding a different artifact after approval, because that would weaken the connection between review and deployed bytes.

A useful operational design assigns separate responsibilities. Build jobs produce immutable artifacts and publish test results. A deployment job consumes that artifact and performs only deployment tasks. The reviewer checks that the tag points to the intended commit, the checks passed, and the change is within the approved window. The release engineer monitors the deployment and validates service health. These steps make the approval meaningful rather than a routine click.

### Compare protection controls

| Control | What it checks or delays | Typical use | Limit |
|---|---|---|---|
| Required reviewer | A person or team approves a waiting job | Independent release authorization | Approval is a human decision, not an automated artifact scan |
| Prevent self-review | Blocks the initiating user from approving their run | Separation between release initiator and approver | Does not prevent another authorized user from approving a bad change |
| Branch or tag policy | Matches the workflow ref against allowed patterns | Restrict production deployment sources | Does not review code content or test quality |
| Wait timer | Holds the job for a configured interval | Change windows or observation delays | Does not validate readiness by itself |
| Environment secret | Makes credentials available to referencing jobs after rules pass | Scope deployment credentials to deployment work | A permitted job can still misuse those credentials |

:::predict Evidence: the build job has passed, but the deploy job is waiting on `production`; settings show a required reviewer and the tag is allowed. Which evidence should the reviewer inspect before approval?
Answer: inspect the run's commit, checks, artifact identity, and change record, then approve or reject under the configured process. A matching tag alone does not establish that the artifact is the intended release.
:::

:::warning Common pitfalls
- **Putting the environment on every job.** That causes unnecessary pending deployments and can broaden secret access. Put it on the job that actually deploys.
- **Assuming the YAML creates an approval policy.** It only references an environment. Configure reviewers and policies in the environment settings, then confirm the repository plan supports them.
- **Allowing the initiator to approve by habit.** Enable prevent self-review where independent approval is required and test the setting with a representative run.
- **Treating a branch policy as code review.** It restricts refs but does not judge the commit. Keep status checks and review requirements in the repository's branch controls.
- **Rebuilding after approval.** Approve and deploy the same artifact that passed checks. Preserve the artifact identity and workflow run in the release record.
- **Giving build jobs production secrets.** Keep deployment credentials in the environment and make the credential-using job small and explicit.
:::

:::exam-lens Exam focus
- Identify which job is gated by a referenced environment.
- Explain when environment secrets become available to that job.
- Distinguish human reviewers, branch restrictions, and wait timers.
- Recognize why preventing self-review supports independent approval.
- Check plan and repository visibility before depending on a protection feature.
:::

## Summary

- An environment provides a named deployment boundary with rules and scoped configuration.
- A job must reference the environment to be subject to its protections.
- Required reviewers can hold a deployment job until an authorized person approves it.
- Prevent self-review can keep the run initiator from approving their own deployment.
- Environment secrets are available only after required rules pass and the job reaches a runner.
- Use branch policies, reviewers, and timers for their distinct purposes, and verify feature availability for the repository plan.
