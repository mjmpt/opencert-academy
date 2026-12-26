---
id: ghf-l-014
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-3.2
lang: en
title: Connect work with issue references, templates, filters, and assignments
summary: Keep repository work discoverable by connecting pull requests to issues and using consistent intake, search,
  and ownership practices.
origin: ai-draft
sources:
- url: https://docs.github.com/en/issues/tracking-your-work-with-issues/filtering-and-searching-issues-and-pull-requests
  title: Filtering and searching issues and pull requests (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - filter, sort, and search issues and pull requests
  - issues and pull requests that are assigned to you
- url: https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/configuring-issue-templates-for-your-repository
  title: Configuring issue templates for your repository (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - issue templates for your repository
  - customize the templates that are available for contributors to use when they open new issues
- url: https://docs.github.com/en/issues/tracking-your-work-with-issues/assigning-issues-and-pull-requests-to-other-github-users
  title: Assigning issues and pull requests to other GitHub users (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Assignees clarify who is working on specific issues and pull requests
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
A regional software company receives bug reports, documentation fixes, and feature requests in one repository. The issue queue contains incomplete reports and many unowned tasks. Reviewers often cannot tell which ticket a pull request addresses, and engineers repeatedly search the same list by hand. The repository maintainers want consistent intake and a clear path from report to implementation without turning every convenience feature into a rigid process.
:::

## What you need to know

### Link the change to its work item

An issue describes work to track. A pull request (PR) proposes changes to a branch for review. Linking the two gives a reviewer and later maintainer a way to move between the original request and the code change. A PR can mention an issue number in its description or conversation. Supported closing keywords can also close a referenced issue when the PR is merged into the repository's default branch. The link documents a relationship; it does not guarantee that the implementation satisfies the request.

A useful issue has a focused title, reproducible details when appropriate, and enough context to assess impact. The PR should state its purpose, describe relevant implementation choices, and identify validation. For a PR intended to resolve one task, use an explicit closing reference such as `Fixes #42`. Check that the issue number is correct and refers to the same repository or a deliberately specified repository. A mistaken reference can close unrelated work or leave the intended issue unresolved.

Some work is related without being fully completed by a PR. In that case, use a normal reference such as `Related to #42` in the description rather than a closing keyword. This signals context while keeping the issue open. Teams should distinguish dependency, follow-up, and resolution in their wording. If one PR addresses several tasks, list each relationship clearly and avoid implying that a partial change completes every item.

### Templates improve intake

An issue template prompts people to supply useful information at creation time. A bug template can ask for steps to reproduce, expected behavior, actual behavior, environment, and safe diagnostic details. A feature request template can ask for the user problem, proposed outcome, and constraints. Templates can be configured in repository files or through the repository's supported template settings. The form should request information that helps triage and avoid collecting secrets or unnecessary personal data.

Templates standardize the starting point, not the quality of the submitted report. Users may choose a blank issue where available, and a template cannot validate every claim or guarantee a complete reproduction. Keep prompts short, explain why requested data matters, and provide instructions for sensitive security reports. Review templates when the product or support process changes. Outdated prompts can create noisy reports or direct users toward obsolete labels and workflows.

### Filters and saved searches reduce queue friction

GitHub provides default filters for common views, such as open items, items created by the current user, items assigned to the current user, and items where the user is mentioned. Filters narrow a list according to fields or search qualifiers. Sorting changes display order; it does not change issue status or ownership. Search syntax can combine conditions to find a useful subset of issues and PRs.

For example, a maintainer may look for open bugs labeled `bug`, assigned to them, or created during a release week. Search terms and qualifiers let the user reproduce that view later. A filter may not expose every business concept in the team's process. If the team has custom project fields, use the relevant project view for those fields. Do not treat an empty search result as proof that no related work exists; check spelling, repository scope, state, and permissions.

### Assignments express current responsibility

Assignees help clarify who is working on an issue or PR. Assignment can be useful when someone has accepted the task or is expected to take a concrete next step. It is not the same as requesting a review, subscribing to updates, or granting repository permission. A person assigned to an item does not automatically receive authority to merge code. Repository permissions remain governed by the repository or organization access model.

Avoid assigning every open item to a single coordinator just to make the list look organized. That creates a false signal of ownership. Teams can leave untriaged work unassigned, use project fields for broader queue status, or assign a triage owner whose responsibility is explicit. Revisit assignments when priorities change. GitHub supports multiple assignees up to a documented limit, but a team should use only the number needed to make responsibility clear.

| Feature | Primary job | Operational question it answers |
|---|---|---|
| Issue reference in a PR | Connect implementation to work | What request is this change addressing? |
| Issue template | Collect repeatable intake details | What information should a reporter provide? |
| Filter or search | Find a subset of records | Which items need my attention now? |
| Assignee | Signal a responsible person | Who has accepted work on this item? |

## How it works in practice

A maintainer configures a bug report form with fields for version, steps, expected result, actual result, and whether the issue reproduces with a minimal configuration. The template tells users not to paste tokens, credentials, or customer data. A separate feature request template asks for the problem to solve and affected workflow. The team tests each template with a sample report and revises any prompt that produces ambiguous answers.

When a valid bug report arrives, a maintainer checks for duplicates and labels it according to repository convention. The reporter provides a safe reproduction. An engineer agrees to own the fix and is assigned. The engineer opens a branch and creates a PR with a test. In the PR body, `Fixes #42` links the change to the ticket. The reviewer confirms that `#42` is the intended issue, checks the diff and test evidence, and asks for changes if the implementation is incomplete. If the code is merged into the default branch, the issue can close through that supported keyword. If the PR is abandoned, the team reassesses the issue instead of assuming it was resolved.

For daily triage, a maintainer opens the repository's Issues view and applies a filter for open items assigned to them. To find all open bug reports, they can search using a label qualifier, for example `is:issue is:open label:bug`. Qualifier availability and results depend on repository data and permissions. If a team uses a project to track priority or release, the maintainer switches to that project view for those fields rather than assuming ordinary issue filters represent the whole plan.

Use a short operating rule: create an issue for the work, add a reference to the PR, assign only an accepted owner, and use filters for the next triage action. This rule makes the queue legible while leaving teams free to adapt labels and project workflows. Review the linked records at handoff so that the ticket, code review, and resulting status remain consistent.

### Check the relationship after merge

After merge, confirm that the intended issue changed state and that the PR shows the expected base branch. If a PR targets a release branch rather than the default branch, do not assume closing behavior matches a PR merged to the default branch. Where a task remains partially complete, create a follow-up issue and reference the original context. This keeps closure meaningful for future searches and audits.

:::predict An issue is assigned to Priya, but the reviewer cannot tell which proposed change addresses it. What should the author add to the pull request?
Reference the issue in the pull request and explain which acceptance criteria the change covers. Assignment identifies a responsible person without identifying the implementation.
:::

```oca-lab
{
  "id": "ghf-014-review",
  "type": "branch",
  "title": "Connect a fix to a report",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Three issue reports contain different details about the same failure. What can improve future intake?",
      "choices": [
        {
          "label": "Assign every issue to the same person without changing the form.",
          "verdict": "avoid",
          "outcome": "Reports can still omit the essential details.",
          "explain": "Ownership does not supply missing reproduction data."
        },
        {
          "label": "Add a template requesting the affected version, reproduction steps and observed result.",
          "verdict": "best",
          "outcome": "Later reports will prompt for comparable details.",
          "explain": "A template can request evidence at the point where a contributor files a report.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "A proposed fix addresses only one of two remaining tasks in the issue. How should the author describe it?",
      "choices": [
        {
          "label": "Use a closing keyword and describe the entire issue as resolved.",
          "verdict": "avoid",
          "outcome": "The remaining task risks disappearing from active tracking.",
          "explain": "The proposed change covers only part of the stated work."
        },
        {
          "label": "Link the issue and state which task remains open.",
          "verdict": "best",
          "outcome": "Reviewers can distinguish progress from completion.",
          "explain": "A reference provides context without claiming that every requirement is complete."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using a closing keyword for a dependency.** Use a plain reference when the issue should remain open.
- **Assuming the link verifies correctness.** Review the requested outcome, diff, and validation separately.
- **Making templates too long.** Ask only for information that changes triage or investigation.
- **Assigning work before anyone accepts it.** Keep intake unassigned or designate a clearly scoped triage owner.
- **Confusing filters with status changes.** Search and sorting alter the view, not the underlying work state.
- **Treating a PR reference as a permission grant.** Repository access rules determine who can review or merge.
:::

:::exam-lens Exam focus
- Explain how a PR can reference or close an issue.
- Match templates to consistent issue intake and filters to finding relevant records.
- Distinguish an assignee from a reviewer, subscriber, or collaborator permission.
- Recognize that search results depend on the query and repository scope.
:::

## Summary

- Link implementation to the issue it addresses, using closing keywords only when the work resolves that issue.
- Templates collect repeatable information but do not guarantee accurate reports.
- Filters and search make common queue views repeatable.
- Assignments signal responsibility and do not grant repository permissions.
- Review links and status after a merge or abandoned PR.
