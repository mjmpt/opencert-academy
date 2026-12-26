---
id: dbde-l-021
exam: databricks-data-engineer-associate
exam_version: Exam published 2026-05-04, guide updated 2026-08-06
objective_ids:
- dbde-cicd-1
lang: en
title: Review and promote workspace changes with Git folders
summary: Use a feature branch, reviewable commit, and pull request to move Databricks
  workspace work through team controls.
origin: ai-draft
sources:
- url: https://docs.databricks.com/aws/en/repos/git-operations-with-repos
  title: Create and manage Git folders (Databricks)
  checked: '2026-12-13'
  expect:
  - create a new branch
  - Commit & Push
  - create a pull request
- url: https://docs.databricks.com/aws/en/repos/git-folders-concepts
  title: Databricks Git folders concepts (Databricks)
  checked: '2026-12-13'
  expect:
  - visually comparing diffs when committing
- url: https://docs.databricks.com/aws/en/repos/ci-cd
  title: CI/CD with Databricks Git folders (Databricks)
  checked: '2026-12-13'
  expect:
  - When a PR is merged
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
A logistics company has a production notebook that calculates carrier delivery metrics. An analyst must update a late-arrival rule, but the default branch is protected and a reviewer must approve changes before production use. The workspace team wants a traceable path from an isolated change to an approved merge.
:::

## What you need to know

### Git folders provide a workspace Git client

Databricks Git folders connect workspace files to a remote Git repository. The folder tracks a branch and exposes common operations such as cloning, pulling, creating branches, reviewing diffs, committing, and pushing. This lets a data engineer edit notebooks and supported assets in the workspace while keeping source changes under version control. A Git folder is not itself a deployment approval system. Repository protections, review rules, and release automation are configured with the Git provider and the team's deployment process.

Use each developer's own Git folder and working branch for independent work. Multiple users operating Git actions on the same folder can change the branch for everyone sharing that folder and create coordination problems. Confirm the remote repository, current branch, and workspace path before editing. Workspace objects can have identifiers and permissions, so switching branches may affect assets that appear in the folder. Treat branch changes as changes to the workspace view, not merely a harmless label update.

### Branch, commit, push, and pull request

A branch provides an isolated line of work based on a chosen starting branch. Create a feature branch before changing a shared notebook when the default branch is protected or when review is required. Keep the change narrow and inspect the diff so reviewers can understand both notebook logic and supporting files. A commit records a snapshot with a message. Pushing sends that branch to the remote repository, where the Git provider can run checks and host a pull request.

A pull request asks reviewers to examine and merge the proposed branch into a target branch. Databricks Git folders provide the workspace editing and Git operations; the provider's interface supplies the pull request workflow when direct commits to the default branch are not permitted. A successful push does not mean the pull request has passed checks or has been merged. Likewise, a merge does not by itself prove a production workspace has been updated unless an automation or deployment step performs that action.

Pulling incorporates remote changes into the current Git folder. If local and remote edits conflict, resolve them deliberately and inspect the result before committing. Pull operations can clear notebook state, so save necessary work and avoid relying on interactive variables as durable evidence. Rebase and reset deserve extra care: rebasing can rewrite history and involve force-pushing, while reset can discard changes. Routine collaboration usually benefits from a feature branch and provider-hosted review rather than rewriting a shared branch.

### Credentials and change boundaries

Git integration uses credentials for the connected provider. Use the organization's approved identity and least privilege, and do not place tokens in notebooks, source files, or commit messages. Repository permission and workspace permission are separate controls. A user may have access to a workspace folder but lack permission to push to the remote branch, or have Git credentials but lack permission to manage the folder. Diagnose the failed boundary instead of copying a coworker's token.

Review should include more than syntactic correctness. For a data pipeline change, examine input and output names, filters, time zone assumptions, write mode, and any effects on existing tables. Keep generated outputs and incidental notebook state out of the change unless the team intentionally versions them. Use a pull request description that names the operational reason, expected data impact, validation performed, and rollback approach. The change record should identify the branch and commit that were reviewed.

| Stage | Databricks Git folder action | Review or control point |
|---|---|---|
| Start work | Clone or open the intended repository | Confirm remote and base branch |
| Isolate change | Create and switch to a feature branch | Keep the default branch protected |
| Record work | Inspect diff, commit, and push | Use a clear message and approved identity |
| Request review | Open a pull request in Git provider | Run checks and obtain required approval |
| Promote | Merge through provider policy | Confirm deployment automation updates target |

## How it works in practice

For the carrier metric change, open the Git folder browser and inspect the repository name and branch. Create a branch such as `fix/late-arrival-window` from the team's integration branch. Edit the notebook and any associated SQL source, then compare the diff against the ticket. Verify the timestamp boundary with representative rows, including a record just before and just after the threshold. Save the notebook in the repository's supported source format and exclude exploratory output that does not belong in version control.

In the Git dialog, add a commit message that describes the behavior change and use **Commit & Push**. If the branch is pushed successfully, open the remote Git provider and create a pull request into the protected integration branch. Include the ticket, validation evidence, impact summary, and any follow-up needed for the scheduled job. The reviewer should inspect both the change and its execution context, including which job task references the notebook and whether the target environment uses the same parameters.

After required checks pass and the pull request is approved, merge according to repository policy. If the team deploys by pulling the merged branch into a production Git folder, confirm that automation completed and verify the deployed commit. If deployment is managed by another pipeline, follow that pipeline's promotion record instead. Keep production credentials and data access out of the development notebook. A merge creates an approved source state; deployment is a separate operational event whose result must be observed.

If the push is rejected because the remote branch advanced, pull or update the feature branch, resolve conflicts, and reread the entire resulting diff. Do not reset the branch merely to make the error disappear. If the Git folder is shared, coordinate branch operations with its owner; for routine independent work, use a separate folder. Record any validation rerun after conflict resolution because the merged code may differ from the code originally tested.

:::predict A notebook fix is present in a developer's Git folder but absent from the job run. Which comparison should precede another edit?
Compare the reviewed commit with the job's source reference and run details. Check for local changes that were never committed. Reproduce the run from the exact approved revision.
:::

```oca-lab
{
  "id": "dbde-021-review",
  "type": "branch",
  "title": "Trace a missing notebook fix",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The job points to the release branch. The fix exists only on a feature branch. What should happen?",
      "choices": [
        {
          "label": "Review and merge the fix through the release process.",
          "verdict": "best",
          "outcome": "The change becomes available from the intended source.",
          "explain": "A local branch does not update the release branch.",
          "next": "second"
        },
        {
          "label": "Edit the running copy by hand.",
          "verdict": "avoid",
          "outcome": "The next deployment may erase the fix.",
          "explain": "The reviewed source still lacks the change."
        }
      ]
    },
    "second": {
      "prompt": "The next run succeeds. What evidence connects the result to the fix?",
      "choices": [
        {
          "label": "Record the resolved commit and test the previously failing input.",
          "verdict": "best",
          "outcome": "The run can be reproduced against a known revision.",
          "explain": "A success status alone cannot identify the code path."
        },
        {
          "label": "Save only the notebook title.",
          "verdict": "avoid",
          "outcome": "Multiple revisions share the same title.",
          "explain": "A name does not establish source history."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Editing directly on a protected default branch. Create a feature branch and use the pull request process.
- Assuming Commit & Push creates a pull request. Open the request in the Git provider and wait for its required checks.
- Treating a merged PR as proof of deployment. Verify the deployment workflow and target commit.
- Sharing one Git folder among people who switch branches independently. Give each contributor an isolated folder and branch.
- Resolving a push conflict with reset or force push without reviewing the effect. Integrate changes and inspect the final diff.
- Committing credentials, exploratory output, or unrelated files. Review staged changes before committing.
:::

:::exam-lens Exam focus
- Explain how Git folders connect workspace assets to a remote repository.
- Select a feature branch when default-branch permissions require review.
- Distinguish commit and push from pull request approval and merge.
- Identify workspace collaboration risks when several users operate on one folder.
- Treat deployment as a separate step that requires confirmation.
:::

## Summary

- Git folders support common Git work directly in the Databricks workspace.
- Feature branches isolate edits and allow review before the protected branch changes.
- Commit and push publish a branch; the provider hosts the pull request and policy checks.
- Pull, rebase, and reset affect local work differently, so inspect resulting changes.
- Verify deployment after merge and keep credentials outside repository content.
