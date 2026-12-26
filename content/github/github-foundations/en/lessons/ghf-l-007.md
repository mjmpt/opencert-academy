---
id: ghf-l-007
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.7
lang: en
title: Choose a GitHub client for the work in front of you
summary: Select Desktop for local repository operations and Mobile for review, triage, and notifications while away from a workstation.
origin: ai-draft
sources:
- url: https://docs.github.com/en/desktop/overview/about-github-desktop
  title: About GitHub Desktop
  checked: '2026-12-13'
  expect:
  - GitHub Desktop helps you work with projects hosted on GitHub
  - Use GitHub Desktop to download a GitHub repository to your computer and create a new branch
- url: https://docs.github.com/en/get-started/using-github/github-mobile
  title: GitHub Mobile
  checked: '2026-12-13'
  expect:
  - Triage, collaborate, and manage your work on GitHub from your mobile device
  - Read, review, and collaborate on issues and pull requests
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
A regional support team handles repository changes from a secured office workstation and urgent issue triage while traveling. Staff have started editing production files from phones because they confuse mobile collaboration with a full desktop development workflow. The service owner needs a clear rule for choosing GitHub Desktop, GitHub Mobile, or a browser without weakening review controls.
:::

## What you need to know

### GitHub Desktop is a local Git client

GitHub Desktop provides a graphical way to work with repositories hosted on GitHub and other Git hosting services. It can clone a repository, create and switch branches, display local changes, help select changed lines for a commit, and commit and push changes. A developer can keep using an editor or command-line tools alongside it. Desktop is available for Windows and macOS, so it fits an approved workstation workflow on those systems.

The important distinction is local repository work. A clone is a full copy of repository data, including file and folder history. Desktop lets a user inspect and prepare changes on that copy, then send commits to a remote. The interface makes Git actions visible, but it does not decide whether a change is safe, satisfy a required review, or grant access the user does not already have. Branch protection and repository permissions continue to govern what can be merged.

### GitHub Mobile supports high-impact remote collaboration

GitHub Mobile is available for Android and iOS. It supports notification triage, issue and pull request review, collaboration, editing files in pull requests, browsing repositories and organizations, and searching code in a repository. It can also support account security tasks such as two-factor authentication and verifying sign-in attempts on unrecognized devices. This makes it useful when an administrator needs to respond to a mention, review a proposed fix, or find a file while away from a workstation.

Mobile access does not imply that every development task belongs on a phone. A change that needs a build, local test environment, complex diff inspection, or multiple-file editing is usually better handled on a workstation with the project’s normal tools. Follow organizational device policy and review requirements. A quick response in an issue is different from approving a risky code change without the required evidence.

### Choose by task and environment

| Need | Suitable client | Reason |
|---|---|---|
| Clone a project and inspect a local diff | GitHub Desktop | It presents local Git changes and history visually |
| Stage selected lines and create a commit | GitHub Desktop | It exposes these Git operations in a graphical workflow |
| Triage mentions during an outage | GitHub Mobile | It provides notifications and issue or pull request access on a phone |
| Review a pull request while traveling | GitHub Mobile | It supports reading, reviewing, and collaborating on pull requests |
| Run a local test suite or debug a build | Workstation tools, optionally Desktop | A mobile client is not a substitute for the project’s local runtime |
| Use an unsupported operating system | Browser or another approved Git client | GitHub Desktop availability is limited to Windows and macOS |

The client is a workflow choice, not a permission boundary. Account identity, repository visibility, team role, organization policy, and branch rules determine which actions are available. A mobile client may also have environment limitations. For example, GitHub documents that GitHub Mobile may not work with an enterprise that requires VPN access, and Enterprise Server mobile notifications can be delayed by background fetch. Check the organization’s supported access path before relying on the phone during an incident.

## How it works in practice

A developer receives a pull request request to update a health-check timeout. On an approved Windows workstation, the developer opens GitHub Desktop, clones the repository if needed, and creates a short-lived branch. The developer opens the project in the approved editor, changes the configuration, runs the test command documented by the project, and returns to Desktop to inspect the diff. If only one line is intended, the developer checks that no unrelated generated file is included. The developer commits with a useful message and pushes the branch. A pull request then carries the change through the team’s required checks and review.

During the same change window, the service owner receives a mobile notification that a reviewer requested evidence. The owner uses GitHub Mobile to open the pull request, read the comment, and reply with the test result. The owner does not merge from a phone just to clear the notification if policy requires a deployment check from the workstation. The mobile action keeps the collaboration moving, while the repository workflow remains responsible for validation and authorization.

For an urgent issue, a responder can use Mobile to locate the repository, inspect a related issue, and mention the on-call team. If the proposed remedy is a one-line documentation correction and the project permits editing a file in a pull request, Mobile may be sufficient for the edit. If the remedy changes application behavior, the responder should use the supported development environment and complete the normal tests. The phrase “can edit files” describes a capability, not a recommended change-control exception.

### A practical handoff

When handing a task from phone to workstation, leave a durable record. Link the issue or pull request, describe the observed symptom, and identify what evidence is still needed. Do not copy a secret or customer record into a comment to make mobile review easier. Use the repository’s approved incident channel for sensitive operational details. A clean handoff avoids duplicate fixes and allows a second operator to reproduce the reasoning.

:::predict A maintainer away from a workstation needs to triage an issue now and later inspect uncommitted changes on a laptop. Which client fits each task?
Use GitHub Mobile to review the issue and route it. Use GitHub Desktop at the laptop to inspect changes in the local repository. An issue notification cannot show files that have never left the working directory.
:::

:::warning Common pitfalls
- **Treating a graphical client as a safety check.** Desktop makes changes visible, but a person must still inspect them and follow review controls.
- **Assuming Mobile is only a notification viewer.** It also supports issue and pull request collaboration, file edits in pull requests, repository browsing, and code search.
- **Assuming Mobile replaces a development workstation.** Use the project’s normal environment when a task needs builds, tests, or broad edits.
- **Assuming availability means network compatibility.** Confirm VPN, enterprise version, and organization policy requirements before depending on mobile access.
- **Committing every changed line together.** Review the diff and stage only the intended change when unrelated work is present.
:::

:::exam-lens Exam focus
- Match Desktop with local repository workflows and visual Git operations.
- Match Mobile with notifications, issue and pull request collaboration, browsing, and supported file edits.
- Separate client capability from repository permission and branch policy.
- Choose a workstation workflow when the task needs local tooling or substantial validation.
:::

## Summary

- GitHub Desktop supports local repository work through a graphical Git workflow.
- GitHub Mobile supports triage and collaboration from Android and iOS.
- Neither client overrides permissions, required reviews, or branch protections.
- Select the client based on the task, device policy, and required validation.
