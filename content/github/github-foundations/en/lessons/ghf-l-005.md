---
id: ghf-l-005
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.5
lang: en
title: Use GitHub Flow to move a reviewed change safely
summary: Trace a change from its branch through review, required checks, and merge, keeping issue and pull request context connected.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/using-github/github-flow
  title: GitHub flow
  checked: '2026-12-13'
  expect:
  - By creating a branch, you create a space to work without affecting the default branch
  - Create a pull request to ask collaborators for feedback
- url: https://docs.github.com/en/pull-requests/collaborating-with-pull-requests
  title: Collaborating with pull requests
  checked: '2026-12-13'
  expect:
  - Discover how to create, review, and merge pull requests
  - Use pull requests to propose, discuss, and merge changes on GitHub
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
A healthcare software team needs to update a deployment check after a failed release. The default branch must remain usable while the change is prepared, reviewed, and tested. The release manager asks the author to show how GitHub Flow provides an isolated work area and a traceable route to merge.
:::

## What you need to know


### A branch isolates a work stream

GitHub Flow is a By creating a branch, you create a space to work without affecting the default branch. A branch provides a place to make changes without changing the default branch. A concise name such as `fix-deploy-check` makes the work visible. Use a separate branch for unrelated work so review and rollback remain understandable.

### Commits describe progress

On the branch, edit files and create commits with descriptive messages. A commit captures a change in repository history. Push the branch so collaborators can inspect it and the work is backed up remotely. A commit does not itself ask for review or merge the change into the default branch.

### A pull request asks for collaboration

A pull request presents proposed changes and provides a place for a summary, discussion, review, and checks. Link a related issue so stakeholders can navigate between the problem and its proposed fix. A draft pull request is useful when early feedback is wanted before the author considers the work ready. Repositories may require approving reviews or passing checks before merge.

### Review comments lead to more branch commits

Reviewers can comment on the pull request or on specific lines. The author can make more changes, commit, and push to the same branch. The pull request updates as the branch changes. This creates a visible discussion tied to the exact proposed change, rather than a separate message thread detached from code.

### Merge completes the collaboration path

After approval and required checks, a collaborator merges the pull request. The changes then appear on the default branch, subject to repository settings. Resolve any conflicts before merging. Delete the feature branch after merge to show that the work is complete; pull request and commit history remain available.

## How it works in practice

For the deployment-check ticket, use a small branch and keep the change focused. A command-line example might look like this:

```sh
git switch -c fix-deploy-check
# edit the check and its test
git add deploy/check.sh deploy/check_test.sh
git commit -m "Fix deployment health check"
git push -u origin fix-deploy-check
```

Then create a pull request in the repository. State the observed failure, the behavior changed, and how the test covers it. Add a link to the issue using an appropriate closing keyword if merging should close that issue. Review the diff and status checks on the pull request. When feedback requests a change, edit on the same branch, commit, and push. The pull request updates; there is no need to open a second pull request for the same change. Before merge, verify that required approvals and checks are satisfied. If the branch conflicts with the base, resolve the conflict and rerun checks. After merge, remove the branch through the pull request interface or Git. GitHub Flow can be completed using the web interface, command line, GitHub CLI, or GitHub Desktop; the collaboration stages remain the same.

The workflow is a collaboration pattern, not a guarantee that a change is correct or safe. A pull request can show a clean diff while the change still has an incorrect assumption. Reviewers should compare the implementation with the issue, consider affected users, and inspect relevant checks. Automated checks provide evidence only for the conditions they test. If a check is flaky or does not cover the changed behavior, a green result does not replace targeted review. Similarly, an approval records a review decision under the repository’s configured rules; it does not transfer operational responsibility away from the author or maintainers. After merge, teams may deploy automatically or through a separate release process. GitHub Flow describes how a change is proposed and integrated, while deployment policy determines when production receives it. A team should make that boundary clear in the pull request description and runbook. This lets a responder tell whether “merged” means integrated into the default branch or already released to users.

 This division also helps incident response. The team can identify the exact proposal, reviewer discussion, check results, and merge commit before deciding whether a separate deployment action is needed.



## Comparison

A hospital software team receives a ticket to correct a deployment check. The author creates `fix-deploy-check` from the repository’s default branch, changes the check, commits the isolated update, and pushes the branch. A pull request summarizes the outage impact and links the ticket. Automated checks run and a reviewer asks for a timeout assertion. The author commits that adjustment and pushes again. The reviewer approves, required checks pass, and an authorized teammate merges the pull request. The team then deletes the completed branch. The default branch was not changed during drafting, and the ticket, review, commits, checks, and merge are connected in one collaboration record.

| Stage | GitHub Flow action | Operational purpose |
|---|---|---|
| Isolate | Create a descriptive branch | Keep unfinished work away from the default branch |
| Change | Edit, commit, and push | Preserve a reviewable history and share progress |
| Request | Open a pull request with summary and issue link | Ask for feedback and connect work to its reason |
| Refine | Address comments and update branch | Keep the proposal current during review |
| Integrate | Merge after approval and required checks | Put accepted work on the default branch |
| Clean up | Delete the merged branch | Mark the work stream complete |

:::predict A reviewer approved a pull request yesterday. The author then changed the implementation, and a required check now fails. What should happen before merge?
Investigate the failing check on the current revision, update the branch and confirm the applicable review and check requirements again. The earlier approval describes a different state of the change.
:::

:::warning Common pitfalls
- Committing directly to the default branch while the change is still under review. Work on a branch to isolate the proposal.
- Combining unrelated changes on one branch. Separate them so a reviewer can reason about each change and delay.
- Opening a pull request with no summary or issue context. Explain the problem and link the relevant issue.
- Treating a review comment as a merge approval. Check the repository’s actual review requirements and status checks.
- Creating a second pull request for each review revision. Update the original branch so the existing pull request reflects the new commit.
- Keeping stale branches indefinitely after merge. Delete completed branches while retaining pull request history.
:::

:::exam-lens Exam focus
- Describe GitHub Flow as a lightweight branch-based workflow.
- Explain how a branch separates proposed changes from the default branch.
- Identify the pull request as the request for feedback and review.
- Track how comments, commits, and checks update a pull request.
- Recognize merge and branch deletion as the completion and cleanup stages.
:::

## Summary

- A branch isolates proposed work from the default branch.
- Commits and pushes share a reviewable change history.
- Pull requests provide a place for summary, issue links, comments, and checks.
- The same pull request updates when the author pushes revisions.
- Merge follows approval and repository requirements; deleting the branch does not delete history.
