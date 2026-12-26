---
id: ghf-l-032
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-7.2
lang: en
title: Finding a useful path to contribute
summary: Describe how GitHub features help people discover open-source work, learn project expectations, and make
  contributions maintainers can evaluate.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/exploring-projects-on-github
  title: Exploring projects on GitHub
  checked: '2026-12-13'
  expect:
  - Discover interesting projects on GitHub
  - contribute to open source by collaborating with other people
- url: https://docs.github.com/en/discussions/collaborating-with-your-community-using-discussions/collaborating-with-maintainers-using-discussions
  title: Collaborating with maintainers using discussions
  checked: '2026-12-13'
  expect:
  - contribute to the goals, plans, health, and community
  - open forum for conversation among maintainers and the community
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
A city transport agency finds a small open-source tool that converts service alerts into accessible formats. An analyst wants to help improve a confusing setup guide, while an engineer has identified a reproducible defect. The project has public issues and contribution guidance, but neither employee has worked with its maintainers before.
:::

## What you need to know

### Discovery is a starting point
GitHub offers ways to discover repositories, topics, and communities. Explore can show popular or relevant projects, while search helps narrow results to a technology or subject. Stars let a user save repositories and topics to revisit. These features help people find work, but popularity is not proof of quality, security, or suitability. A team should inspect recent activity, documentation, releases, issue handling, license, and fit for its own requirements.

A project is more than its source files. Its README may explain the purpose and setup. Contribution guidance can define how to report bugs, format a change, run tests, or communicate with maintainers. Issues can reveal known defects and planned work. Discussions may be a better place for an open-ended question or proposal. The right entry point depends on the project’s instructions and the type of contribution.

### Make contributions reviewable
A useful contribution starts with a clear problem. For a defect, include the version, environment, steps to reproduce, expected result, and observed result. Remove credentials, private data, and unrelated logs. For a documentation change, identify the reader’s task and the step that currently fails. A small, focused proposal is easier to evaluate than a broad rewrite with several unrelated changes.

Many GitHub contributions use a fork and pull request. A fork provides a separate copy under the contributor’s account. The contributor changes that copy and proposes the change back to the upstream repository. Maintainers can review the diff, ask questions, and decide whether to merge it. The existence of a pull request does not mean the project must accept it. A contributor should follow repository guidance, respond constructively, and update the proposal when needed.

Issues and discussions serve different purposes. An issue can track a concrete task, defect, or request. A discussion supports a conversation, question, or idea where the outcome is not yet a defined code change. If the repository has a discussion category for questions, use it for design exploration rather than filing a speculative bug. If the project asks people to open an issue before submitting a patch, do that first so the maintainer can confirm the direction.

### Community health and project support
GitHub features can help maintainers communicate plans, collect feedback, review contributions, and recognize community members. A project may use Discussions for questions and announcements, issues for actionable work, pull requests for proposed changes, and documentation for onboarding. These tools support a workflow, but they do not substitute for maintainers’ judgment or a project’s own policies.

Contribution is broader than implementation. A person can improve documentation, report a reproducible bug, help triage issues, answer questions, translate material, or mentor a new contributor. Choose work that matches the project’s stated needs. Before taking a task, check whether it is already assigned, whether the issue is current, and whether maintainers have requested a particular approach. That small check prevents duplicate effort and reduces review overhead.

## How it works in practice

The analyst searches GitHub for the tool’s name and confirms the repository from the agency’s existing deployment documentation. They review the README, license, contribution guide, recent releases, and open issues. The setup page says a sample configuration is missing a required environment variable. The analyst checks whether an issue already reports the problem and then proposes a concise documentation fix.

The engineer reproduces the defect with a sanitized input file and records exact steps. Before changing code, the engineer reads the contribution guide and checks whether the issue has an assigned owner. The engineer creates a fork, works on a small branch, runs the documented checks, and opens a pull request that links the relevant issue. The description states the behavior before and after the change and lists the test performed.

A review-ready contribution might summarize:

```text
Problem: parser drops an alert when the optional locale field is absent
Reproduction: sanitized fixture attached to the issue
Change: use the documented default locale for this input
Validation: unit tests pass with field present and absent
Scope: parser behavior only; no formatting changes
```

The maintainer can inspect the diff and test evidence. If the proposed behavior conflicts with project direction, the maintainer may ask for changes or close the pull request. The employee should treat that decision as part of collaborative maintenance, not as a service failure. Internally, the agency keeps its own test and deployment controls. An upstream merge does not automatically mean the agency should deploy the change without its normal release review.

## Comparison

| GitHub activity | Best suited for | Useful contribution outcome |
|---|---|---|
| Search or Explore | Finding repositories, topics, and communities | Shortlist for evaluation |
| Star a repository | Saving work to revisit | Personal discovery list |
| Issue | Tracking a concrete defect or task | Shared actionable record |
| Discussion | Exploring a question or proposal | Community feedback and direction |
| Pull request | Reviewing a proposed change | Maintainer decision on a specific diff |

:::predict Evidence: a code review app is requested for three pilot repositories, but its installation screen also offers all repositories and the app asks for organization member access unrelated to reporting findings. What should the reviewer resolve before installation?
Answer: confirm the app’s publisher and purpose, ask why the member permission is needed, and select only the pilot repositories if supported. Pause approval until requested permissions match a documented function.
:::

:::warning Common pitfalls
- **Choosing by stars alone.** Evaluate maintenance, license, security, and operational fit.
- **Posting secrets in a reproduction.** Sanitize logs, sample data, and configuration before sharing.
- **Opening a pull request without reading contribution guidance.** Follow the project’s preferred process and checks.
- **Using an issue for every question.** Check whether Discussions or existing documentation is the better place.
- **Assuming a proposed patch is accepted work.** Maintainers decide whether and when to merge contributions.
:::

:::exam-lens Exam focus
- Match discovery tools to broad exploration, targeted search, and saving repositories.
- Distinguish issues, discussions, and pull requests by their purpose.
- Describe how a fork can provide a separate copy for a proposed contribution.
- Recognize that clear reproduction steps and project guidance improve contribution review.

### Respecting the project’s boundaries
A public project is not a request queue that an organization controls. Maintainers set priorities, define contribution requirements, and decide whether a proposal belongs in the project. A company can still plan around a dependency by maintaining a tested fallback, allocating engineering time, or choosing a different component. Clear communication helps maintainers understand impact, but urgency inside one organization does not automatically change the project roadmap.

When a contribution is accepted, keep the internal record linked to the upstream pull request and release that contains it. This makes later upgrades easier to trace. If maintainers suggest a different design, compare the alternative against the original need rather than insisting on the first implementation. The purpose is to solve a user or operational problem in a way that fits the project, while retaining local controls for testing and deployment.
:::

## Summary

- Discovery features help people locate projects, topics, and communities.
- Stars save repositories and topics for later reference.
- Issues track actionable work, while Discussions support open conversation.
- A pull request proposes a specific change for maintainer review.
- Contribution quality includes clarity, safe examples, scope control, and respect for project process.
