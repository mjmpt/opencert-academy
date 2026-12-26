---
id: ghf-l-002
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.2
lang: en
title: Distinguish Git from GitHub in a team workflow
summary: Identify Git as version control software and GitHub as a hosted platform that adds repository collaboration
  and project tools.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/using-github
  title: GitHub FAQ
  checked: '2026-12-13'
  expect:
  - You can discuss specific projects and changes
  - You can discuss specific projects and changes
- url: https://docs.github.com/en/get-started/using-git/about-git
  title: About Git (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - GitHub hosts Git repositories
  - git commit saves the snapshot to the project history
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
A software team supports an internal inventory tool used by warehouse staff. A new developer says, "I committed the fix to GitHub," but the commit exists only on the developer's laptop and the rest of the team cannot see it. The team lead needs to clarify which part of the workflow is handled by Git and which part depends on GitHub.
:::

## What you need to know

### Git is version control software

Git is a distributed version control system. It records file changes in a repository and allows people to compare versions, create branches, make commits, and combine lines of development. These operations are available on a local computer through Git commands or through a client application that uses Git. A local repository can have useful history even when the computer is temporarily offline.

Git does not require GitHub. Teams can use Git with another hosting service, a self-managed remote, or only local repositories. Git provides the data model and commands for recording and combining changes. It does not by itself provide a hosted website with issue discussions, pull request review pages, organization membership, project boards, or a centralized place for the team to view shared work.

### GitHub is a platform built around Git

GitHub hosts Git repositories and adds tools for collaboration and software work. A repository page can show files and history. Issues help track tasks or defects. Pull requests let contributors propose changes and discuss them before they are merged. Teams can also use GitHub for automated checks, releases, project tracking, security features, and documentation, depending on their configuration and plan.

These features are related but distinct. A pull request is a GitHub collaboration object that compares branches and supports discussion. The commits and branches being compared are Git data. GitHub provides a web interface and workflow around them. If a team uses a different Git host, it can still create branches and commits with Git, though the review and collaboration interface will differ.

| Activity | Git role | GitHub role |
|---|---|---|
| Record a change locally | Creates a commit in local repository history | No role is required for the local commit |
| Share work with teammates | Pushes or fetches commits using Git's remote operations | Hosts the shared repository and displays its branches |
| Propose a change for review | Provides the branch history and differences | Provides the pull request discussion and review workflow |
| Track a bug | Does not define an issue tracker | Provides issues and related project tools |

### Local and remote states are separate

Developers often clone a GitHub repository. The clone is a local repository with files and history. After editing a file, the developer stages and commits the change locally. At that point, the commit is part of the local branch history. It has not necessarily reached GitHub. A push sends local commits to a remote branch, assuming network access and sufficient permission.

The reverse direction matters too. If a teammate pushes a commit, another developer may need to fetch or pull updates before their local copy reflects that work. A local status command helps distinguish current local changes from remote tracking information, but a person should still confirm the intended branch and remote before sharing. A successful commit message is not evidence that a push succeeded.

GitHub also does not automatically make every change production-ready. A repository can host unreviewed code. Teams decide who can write, which reviews are required, whether checks must pass, and how deployment occurs. Features can enforce parts of that process, but administrators must configure them to match the organization's requirements.

This boundary is useful when assigning support ownership. A Git problem may be reproducible on a developer's workstation, while a GitHub access issue may affect only a hosted repository or account. Ask where the action occurred, what command or page was used, and whether the change is local or remote. That short triage prevents teams from treating a permissions error as a version history defect, or a failed local command as a GitHub service incident.

### The boundary helps with troubleshooting

When a command fails, first identify the layer involved. If `git commit` says there is nothing staged, the local Git workflow needs attention. If a push is rejected because the remote branch changed, the developer must integrate the remote history. If a pull request cannot merge because a required check failed, the GitHub review or automation status is relevant. This distinction prevents a common support mistake: searching GitHub settings for a local commit problem or assuming a Git command created an online review.

## How it works in practice

The new developer has made and committed a small correction. The lead asks the developer to check the local state and branch, then share it to the correct remote. A typical command sequence is:

```text
git status
git branch --show-current
git remote -v
git push --set-upstream origin fix/inventory-label
```

The first command reports local changes and branch status. The next confirms the current branch name. The remote listing helps verify that `origin` points to the intended GitHub repository, rather than a fork or unrelated project. The push publishes the branch and sets its upstream tracking relationship. The developer can then open a pull request on GitHub to compare the proposed branch with the target branch and request review.

If the commit is already on the remote branch, the issue may simply be that the reviewer is looking at a different branch or repository. If the push was rejected because the remote contains new work, the developer should inspect and integrate those changes using the team's procedure, then push again. Avoid force-pushing over shared work unless the repository policy and collaborators explicitly support it.

The team lead can explain the result plainly: Git created the local commit and manages its history. The push used Git to transfer that commit to GitHub. GitHub now hosts the branch and supplies the pull request interface used for review. Only after the agreed checks and approvals can the branch be merged, and deployment is a further step controlled by the team's release process.

:::predict A colleague can see a new commit on her laptop while offline. The shared repository still shows the previous revision. Where was the change recorded, and what should she check before requesting review?
Git recorded the commit locally. Once connected, she should check the intended remote and branch, push the branch and verify the commit on GitHub before asking reviewers to inspect it.
:::

```oca-lab
{
  "id": "ghf-002-review",
  "type": "branch",
  "title": "Trace a missing revision",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The local history contains a documentation commit. The team cannot find it on the remote branch. What should the author check first?",
      "choices": [
        {
          "label": "Compare the local branch and its destination with the branch the team is viewing.",
          "verdict": "best",
          "outcome": "The author can identify an unpublished or misdirected change.",
          "explain": "A local Git commit does not establish that the shared branch has advanced.",
          "next": "second"
        },
        {
          "label": "Ask a teammate to recreate the change in an issue comment.",
          "verdict": "avoid",
          "outcome": "The repository history still lacks the revision.",
          "explain": "An issue can describe work but cannot publish an existing commit."
        }
      ]
    },
    "second": {
      "prompt": "The author pushes the correct branch. A maintainer can now see the commit but wants a discussion tied to the proposed changes. Which action fits?",
      "choices": [
        {
          "label": "Send only the commit message in a chat.",
          "verdict": "avoid",
          "outcome": "The reviewer has no shared comparison in the repository.",
          "explain": "A message can draw attention to a change without creating the requested review."
        },
        {
          "label": "Open a pull request against the intended base branch.",
          "verdict": "best",
          "outcome": "Reviewers can inspect the difference and discuss it.",
          "explain": "The pull request connects the proposed branch changes with their review."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Using "Git" and "GitHub" as synonyms.** Name the local version control action or the hosting-platform feature precisely.
- **Assuming a local commit is online.** Check push status and the remote branch before telling a reviewer work is ready.
- **Assuming GitHub owns all Git repositories.** Git is usable with other hosts or without a hosted service.
- **Assuming GitHub automatically approves or deploys code.** Review requirements and deployment automation must be configured.
- **Pushing to an unverified remote.** Confirm repository URL and branch before publishing work.
:::

:::exam-lens Exam focus
- State that Git tracks and combines project changes as version control software.
- State that GitHub hosts Git repositories and adds collaboration and project tools.
- Distinguish a local commit from a push and from a GitHub pull request.
:::

## Summary

- Git is distributed version control software, not a hosting service.
- Git can be used without GitHub and GitHub can host shared Git repositories.
- A local commit records a snapshot in local history.
- A push shares commits with a remote repository hosted on GitHub or elsewhere.
- Issues, pull requests, review pages, and project tools are platform features around Git workflows.
