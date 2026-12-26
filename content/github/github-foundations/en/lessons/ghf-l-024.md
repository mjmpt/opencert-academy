---
id: ghf-l-024
exam: github-foundations
objective_ids:
- ghf-5.3
lang: en
title: Reuse careful replies and assign clear ownership
summary: Use saved replies for consistent communication and assignees to make responsibility visible on issues and
  pull requests.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/writing-on-github/working-with-saved-replies/about-saved-replies
  title: About saved replies (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - reusable response to issues and pull requests
  - maximum of 100 saved replies
- url: https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/assigning-issues-and-pull-requests-to-other-github-users
  title: Assigning issues and pull requests (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Assignees clarify who is working
  - up to 10 assignees
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Skills measured as of January 2026
---

:::brief Scenario
A nonprofit’s platform team receives recurring reports about inaccessible documentation and broken links. Maintainers spend time retyping the same request for reproduction steps, while several issues have no visible owner. The team wants consistent first responses and clear responsibility, while preserving a human review of each report.
:::

## What you need to know

### Saved replies provide reusable comment text

A saved reply is reusable text for responding to an issue or pull request. It can help a maintainer ask for the same useful details each time, such as the affected page, browser, steps to reproduce, and expected result. The reply is tied to the individual’s GitHub account, so the creator can use it across repositories and organizations. GitHub allows a maximum of 100 saved replies per account.

Saved replies are useful for consistent communication, but they are not automatic responses. A maintainer chooses one while writing a comment. The text may be used as the entire comment or edited before posting. This distinction matters because a template should not claim that a report is invalid, accepted, or resolved before someone reads it. Use neutral language that invites the reporter to supply information without assigning blame.

The saved reply itself can be edited over time. Give it a clear title that makes it easy to select, and keep the body current with the team’s issue intake process. Avoid placing private data, internal escalation details, or promises of response times in a broadly reusable template unless those details are appropriate for every context where the reply may be used.

### Assignees make responsibility visible

Assignees clarify who is working on an issue or pull request. Assigning an item is a useful handoff signal: an owner is expected to investigate or coordinate the work. People with write access to a repository can assign items. The eligible assignees include the current user, people who commented, people with write permission, and organization members with read access to that repository. GitHub supports up to ten assignees on each issue or pull request.

An assignee is not necessarily the only contributor, reviewer, or approver. A team may need multiple people to deliver a complex change, but adding many names can make responsibility unclear. Assign a primary owner when that is the team’s convention, or add a small group when the work genuinely has shared responsibility. Use reviewers and team processes for review obligations; do not assume assignment alone provides approval.

In projects, assignment information can also appear as project metadata. If a project is grouped by assignee, items can be moved between assignee groups. Depending on project configuration and issue status integration, assignment changes can affect project status. That behavior reinforces the need to keep ownership fields meaningful and to understand the project’s synchronization settings.

| Need | Useful feature | What it does not guarantee |
|---|---|---|
| Ask for the same diagnostic details | Saved reply | That the request is valid or complete |
| Show who is handling an item | Assignee | That the assignee approved the change |
| Find work for a person | Project grouping or issue filters | That all matching items are actively progressing |
| Share a standard process | A carefully maintained response template | That every situation needs the same response |

### Communication still needs context

A reusable comment should establish a consistent baseline while leaving room for a specific observation. For example, a maintainer can paste a request for the affected URL and browser details, then add a sentence saying which part of the current report is unclear. This saves typing but preserves a direct response to the reporter’s actual case.

The same principle applies to ownership. Assign an issue after checking that the person or team has the context and capacity to act. When work changes hands, update the assignment promptly. A stale assignee makes a queue appear owned when nobody is currently responsible. If responsibility belongs to a rotating team, document the team’s convention and use the repository’s supported assignment choices accordingly.

## How it works in practice

The maintainer creates a saved reply from GitHub account settings. In Settings, under “Code, planning, and automation,” the maintainer opens Saved replies, provides a descriptive title, writes the response, previews it, and saves it. A useful title might be “Request reproduction details.” The body can ask for the URL, expected behavior, observed behavior, browser, and steps to reproduce. It should not ask for passwords, access tokens, or other credentials.

When a new issue arrives, the maintainer opens it and selects the saved reply from the comment composer. Before posting, the maintainer reads the report and edits the template. If the reporter already included the browser and steps, the maintainer removes that request and asks only for the missing information. This avoids making a template feel like an automated dismissal.

After the issue has enough information, the maintainer chooses an owner. They open the issue’s Assignees control, search for the appropriate person, and select the account. If the team has agreed that one person coordinates each item, assign that person and mention any collaborators in the issue discussion or project fields. If the maintainer is not sure who should own it, they should route the item through triage instead of assigning someone at random.

For example, the response might be adapted like this:

```text
Thanks for reporting the broken link. Could you share the page URL and the steps
that lead to the error? Please omit credentials or private account data.
I can reproduce the problem on the page linked in your report, so I have assigned
the issue to the documentation maintainer for investigation.
```

The actual saved reply should remain generic. The final two sentences are specific to this report and should be added only when they are true. This separation keeps the reusable text accurate and the comment accountable.

In a project, the coordinator can display the Assignees field in a table or group a board by assignee to review workload. This is a visibility aid, not a time tracker. A column with many items assigned to one person should prompt a conversation about capacity, priorities, and stale work. It should not be read as a precise measure of effort or productivity.

The team periodically reviews saved replies and assignment practices. Remove obsolete instructions, revise links that have moved, and confirm that the text still reflects the current reporting process. During triage, check that active issues have an owner and that resolved issues no longer appear as active responsibility. These small habits keep the shortcuts helpful instead of creating misleading records.

### Worked diagnostic: make a reusable reply invite evidence

A saved reply is selected and posted by a maintainer; it is not an automatic decision about a report. For recurring accessibility and broken-link reports, ask for the affected page, browser, reproduction steps, and expected result in neutral language. Then add one sentence tailored to the report so the reporter knows which detail is missing. Do not label the report invalid before reading it or promise a response time that may not apply in every repository.

Assignment is a separate handoff. Choose a primary owner who has context and capacity to investigate, and use reviewers or team processes for approval obligations. An assignee does not automatically approve a change. If a project groups items by assignee, keep ownership current when work moves so the view remains useful.

:::predict Evidence: a report says only “the docs are broken,” and the maintainer has a saved reply requesting the page, browser, steps, and expected result. The issue also has no owner. What is the appropriate response and handoff?
Use the saved reply as a draft, tailor it to the report, and request the missing reproduction details without declaring the report invalid. Assign a suitable primary owner to coordinate follow-up. Keep review and approval duties separate from assignment.
:::

```oca-lab
{
  "id": "ghf-024-saved-reply-and-owner",
  "type": "branch",
  "title": "Use a saved reply and assign clear follow-up",
  "prompt": "Synthetic issue: a reporter writes “the docs are broken” without a page, browser, reproduction steps, or expected result. The issue has no assignee. The maintainer has a neutral saved reply that requests those details. Choose the response, then the ownership step.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "How should the maintainer use the saved reply?",
      "choices": [
        {
          "label": "Post it unchanged and mark the report invalid before reading more.",
          "verdict": "avoid",
          "outcome": "A saved reply is reusable text, not an automatic decision about report validity.",
          "explain": "Tailor the comment to the specific report."
        },
        {
          "label": "Use it as a draft, tailor it, and request the missing evidence neutrally.",
          "verdict": "best",
          "outcome": "This preserves consistency while responding to the reporter’s actual case.",
          "explain": "A maintainer chooses and can edit a saved reply.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "What should happen with ownership?",
      "choices": [
        {
          "label": "Assign every possible contributor and treat assignment as approval.",
          "verdict": "avoid",
          "outcome": "Too many assignees can obscure ownership, and assignment does not provide approval.",
          "explain": "Use reviewers and team process for review obligations."
        },
        {
          "label": "Assign a suitable primary owner to coordinate investigation and keep approval duties separate.",
          "verdict": "best",
          "outcome": "An assignee makes responsibility visible without claiming approval authority.",
          "explain": "Choose someone with context and capacity."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Posting a saved reply without reading the report.** Edit the text so it requests only missing information and addresses the actual issue.
- **Treating a saved reply as an automated decision.** A person selects and posts it, so it should not imply a decision that has not been made.
- **Asking reporters for credentials.** Request reproducible details while keeping secrets and private account information out of comments.
- **Assigning someone as a proxy for approval.** Assignees indicate work ownership; review and approval follow their own process.
- **Adding every possible collaborator as an assignee.** Keep responsibility legible and use team conventions for shared work.
- **Leaving an inactive owner on an issue.** Update assignment when ownership changes so project views remain useful.
:::

:::exam-lens Exam focus
- Explain how saved replies reduce repetitive typing while remaining editable comments.
- Recognize that saved replies belong to the user account and can be reused across repositories.
- Identify assignment as a way to clarify who is working on an issue or pull request.
- Distinguish ownership from review approval and from a guarantee of progress.
:::

## Summary

- Saved replies provide reusable text for issue and pull request comments.
- Review and adapt the text before posting it to a specific report.
- Assignees make responsibility visible and can be changed when work moves.
- Assignment does not replace review, approval, or capacity management.
- Keep templates and ownership records current to support clear collaboration.
