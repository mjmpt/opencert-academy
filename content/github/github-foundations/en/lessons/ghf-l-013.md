---
id: ghf-l-013
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-3.1
lang: en
title: Route team work through issues, pull requests, and discussions
summary: Choose the GitHub collaboration space that fits a tracked task, a proposed change, or an open community
  conversation.
origin: ai-draft
sources:
- url: https://docs.github.com/en/issues/tracking-your-work-with-issues/about-issues
  title: About issues (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Issues can track bug reports, new features and ideas
  - create issues in your repository to plan, discuss, and track work
- url: https://docs.github.com/en/discussions/collaborating-with-your-community-using-discussions/about-discussions
  title: About discussions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Use discussions to ask and answer questions, share information, make announcements
  - an administrator must enable GitHub Discussions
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
A small software company maintains a public command-line tool and an internal deployment service. Support reports that a configuration flag is ignored after an upgrade. At the same time, a contributor proposes a code fix, while users want to discuss whether the flag should be renamed. The maintainers need a way to track the defect, review the actual change, and host a broader product conversation without mixing those records.
:::

## What you need to know

### Issues record actionable work

A GitHub issue is a repository record for work that needs attention. Teams use issues for bugs, feature requests, tasks, and ideas. An issue gives the team a stable URL, a title, a description, comments, labels, assignees, and a state such as open or closed. The issue is useful even before anyone edits code. It can capture how to reproduce a fault, expected behavior, impact, and evidence such as a log excerpt.

An issue does not itself change repository files. Its discussion can help people agree on scope, identify a responsible person, and keep status visible. Labels can categorize work, but a label does not create an enforced workflow by itself. A team may also use projects to plan and track work that spans issues. An issue can be created from the repository interface and through other supported routes. Repository settings determine whether Issues are enabled.

For the ignored-flag report, the support engineer should open an issue that names the affected version and provides a minimal reproduction. The reporter should avoid including credentials, customer data, or sensitive production logs. Maintainers can ask clarifying questions in comments and use a label such as `bug` if the repository has that convention. The issue is the durable work item. It is not a substitute for a reviewed code proposal.

### Pull requests propose and review changes

A pull request (PR) proposes changes to a repository branch and gives collaborators a place to discuss those changes before merging. The PR presents a diff, commit history, review conversation, and status checks when the repository has configured them. A reviewer can comment on a specific line, request changes, approve, or leave general feedback. The PR's merge status depends on repository rules and the permissions of the people involved.

A PR is associated with a source branch and a target branch. It can be opened as a draft when the author wants early feedback before asking for a final review. The PR does not mean that the proposed change is already part of the target branch. A merge operation integrates the changes according to the repository's merge options and rules. Tests or status checks can provide evidence, but they do not prove that a change is correct in every environment.

In the flag example, a contributor can create a branch, change the parser, add a focused test, and open a PR aimed at the default branch. The PR description should state the issue it addresses, explain the behavior change, and describe validation. Reviewers then inspect both the implementation and its effect on existing users. Keep design discussion and line-level implementation feedback in the PR when it helps evaluate this specific diff.

### Discussions support open-ended exchange

GitHub Discussions provides a place for conversations about a project's direction and future. It suits questions, announcements, polls, and decisions that do not yet have a clear implementation task. Unlike an issue, a discussion is not inherently a tracked work item. A maintainer can turn the outcome into an issue once the group agrees that someone should deliver a concrete change. Repository or organization administrators must enable Discussions before people can use them there.

For the proposed flag rename, users may need to compare migration costs, naming options, and downstream integrations. A discussion lets multiple users contribute without requiring the initial post to become a bug or feature ticket. If the maintainers decide to make the rename, they can create or link an issue that records acceptance criteria, then use a PR for the actual code and documentation. This preserves a clear chain from idea to tracked work to reviewed implementation.

### Choose the record by the work stage

The three features can refer to each other, but they serve different purposes. An issue answers what work needs tracking. A PR answers what repository change is proposed and how it is reviewed. A discussion answers what people think or need to explore. A mature workflow may contain all three for one initiative. The descriptions should connect them so a reader can move from user context to implementation without guessing.

| Need | Best starting point | What the record should contain |
|---|---|---|
| Reproducible defect or assigned task | Issue | Impact, reproduction, expected result, owner or labels if useful |
| Concrete branch change for review | Pull request | Scope, diff, related work, validation and review conversation |
| Question, announcement, or broad direction choice | Discussion | Context, alternatives, community input and decision summary |

## How it works in practice

The support engineer creates an issue in the command-line tool repository. The title identifies the observed regression, and the body gives the version, operating system, minimal configuration, expected result, and actual result. A maintainer confirms the report and links related tickets if a duplicate exists. The team assigns an owner only when someone has accepted responsibility. The issue remains open while the defect is being investigated.

A contributor then prepares a branch and submits a PR. The PR description explains the parser change and test added. It references the issue using a supported closing keyword such as `Fixes #42`, where `42` is the issue number in the same repository. The reviewer checks that the reference points to the intended task, examines the diff, and verifies that the check results apply to the proposed branch. When the PR is merged into the repository's default branch, GitHub can close the linked issue through the closing reference. If the PR is closed without merging, the issue may remain open because the requested fix was not integrated.

Meanwhile, the flag rename is raised in a discussion. Users describe scripts that depend on the existing name. A maintainer summarizes the tradeoffs and, after a decision, opens an issue for compatibility work. That issue can link back to the discussion. This prevents a long product conversation from becoming the only record of a concrete commitment.

Before using these features, agree on a small set of repository conventions. Ask reporters for safe reproduction details, keep PRs focused enough to review, and state what a discussion outcome means. Do not copy secrets into issue bodies or screenshots. If the topic is sensitive, use the organization's approved private reporting path instead of a public issue or discussion. Access and visibility depend on the repository and organization configuration.

### Distinguish purpose from state

An open issue does not guarantee that work is underway. A merged PR does not prove that a feature is deployed to every customer. A discussion with many comments does not automatically represent a team decision. Use labels, project fields, milestones, review status, or a written decision summary where configured. Each feature provides collaboration records, while the team remains responsible for accurate status and clear ownership.

:::predict A community member asks whether the project should support another platform. The team has made no decision and there is no proposed code. Where should the conversation begin?
Use a discussion if enabled. Once the team agrees on a specific deliverable, create an issue with acceptance criteria and link the later pull request to that issue.
:::

:::warning Common pitfalls
- **Opening a PR for an idea with no proposed diff.** Use a discussion for broad exploration or an issue when there is a concrete work item.
- **Treating an issue as code review.** Put line-specific feedback and approval on the PR that contains the proposed changes.
- **Assuming a PR closes every related issue automatically.** Add a supported closing reference and verify the target and merge outcome.
- **Using discussions as an untracked task list.** Convert agreed work into issues with an owner and acceptance criteria.
- **Posting operational secrets in public records.** Redact logs and credentials, and use the approved private disclosure channel for sensitive reports.
:::

:::exam-lens Exam focus
- Match a bug or task to an issue, a code proposal to a PR, and open-ended community exchange to a discussion.
- Explain how a PR review differs from issue tracking.
- Recognize that repository settings affect whether issues or discussions are available.
- Describe how related records preserve context across a conversation and implementation.
:::

## Summary

- Issues capture actionable work and its context.
- Pull requests propose changes for discussion and review before merge.
- Discussions support open-ended questions, announcements, polls, and project direction.
- A single effort can use all three features when each record has a distinct purpose.
- Link records carefully and keep sensitive operational information out of public content.
