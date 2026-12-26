---
id: ghf-l-012
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-2.5
lang: en
title: Keep a repository usable as it changes
summary: Maintaining a clear and safe collaboration surface.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/archiving-a-github-repository/archiving-repositories
  title: Archiving repositories (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can archive a repository to make it read-only for all users
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-template-repository
  title: Creating a template repository (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can make an existing repository a template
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
A data science group has finished a pilot and is preparing to hand its repository to the central engineering team. The project still has open issues, outdated setup instructions, and a branch that should no longer receive changes. The team must preserve useful history, clarify ownership, and avoid making an active project read-only by mistake.
:::

## What you need to know

### Maintenance is a repeated operating task

Repository maintenance covers more than removing old files. It includes clear ownership, current setup and support information, actionable issues, appropriate access, and a decision about whether development continues. A repository that remains visible but has no known owner creates uncertainty for users. A maintenance review should identify a responsible team, the supported branch or release, and how users report problems.

Good maintenance practices depend on the repository’s purpose. A template repository should have a clear scope and starter content that can be copied safely. A team should review template files when its build process or security baseline changes. A repository with reusable configuration should avoid stale instructions that encourage insecure defaults. Before archiving a completed project, update its README and description and close or resolve issues and pull requests where appropriate.

### Templates, forks, and active repositories differ

A template repository provides a starting point for creating new repositories with a known structure. It is useful when teams need a consistent set of folders, workflows, and documentation. A fork is a separate copy connected to an upstream repository, commonly used to propose contributions or experiment independently. A normal active repository is the authoritative location where its owners manage ongoing work. These are different relationships and should be selected intentionally.

A template is not a synchronization mechanism. Changes to the original template do not automatically update repositories previously created from it. A fork is not automatically equivalent to a template either: it retains a relationship to an upstream project and is commonly used in contribution workflows. Document which repository owns releases and which location receives changes.

### Archive only when read-only is intended

Archiving a repository makes it read-only for all users and signals that it is no longer actively maintained. Once archived, its code, issues, pull requests, labels, milestones, projects, wiki, releases, commits, tags, branches, reactions, code scanning alerts, comments, and permissions become read-only. Contributors with access can only fork or star the project. You cannot add or remove collaborators or teams while it is archived. To make changes, you must unarchive it first.

Before archiving, GitHub recommends closing issues and pull requests and updating the README and repository description. This is a communication step as well as housekeeping. Tell users whether a replacement exists, whether the software remains available, and where security reports should go. Archiving does not mean deletion. Users can still search archived repositories, issues, and pull requests.

The decision should account for obligations and dependencies. If consumers still need releases or support, a handoff or maintenance mode may be better. If the repository contains a reusable template, ensure users understand its status before archiving. If the decision is reversible, record who can unarchive it and how a change request will be handled.

### Select the action that matches intent

| Need | Suitable approach | Important limit |
|---|---|---|
| Start a new project with standard files | Use a template repository | Existing copies do not become synchronized |
| Contribute to an upstream project | Fork and propose a change | The fork is a separate copy with its own changes |
| Continue active development | Keep the authoritative repository active | Maintain ownership, access, and review process |
| Preserve a completed project as a record | Archive after notices and cleanup | Repository content and settings become read-only |
| Resume work on an archive | Unarchive through repository settings | Confirm ownership and intended access first |

## How it works in practice

The data science group first checks whether the central engineering team will maintain the pilot. The team accepts ownership and identifies the repository as the future source of releases. Before handoff, the group updates the README with the supported version, setup steps, known limitations, and the new contact route. It reviews open issues and pull requests with their owners instead of closing them without explanation.

The team then checks whether the pilot should become a template. It contains a generic project structure and approved workflow files, so engineering creates a separate maintained template after removing project-specific data and secrets. They validate that the template’s workflow does not assume access to the original pilot’s environments. New projects can use the template, while existing projects remain independent copies that require their own updates.

The old pilot repository contains experimental notebooks that should remain available for audit, but no longer accepts changes. The team confirms there are no unresolved support commitments, updates the README and description with the replacement location and status, and closes or transfers outstanding work with clear notes. An administrator navigates to repository **Settings**, opens **Danger Zone**, selects **Archive this repository**, reads the warnings, enters the repository name, and confirms the action.

After archiving, the team tests the user-facing result by visiting the repository as a normal collaborator. The content is still readable, but edits are unavailable. If a required correction later arises, an administrator must unarchive the repository first, make the approved change, then decide whether to archive it again. The team does not promise that contributors can change permissions or add collaborators while it remains archived.

### Maintain the boundary after handoff

The central team records which location is authoritative and who owns security reports. They periodically review whether the template still reflects current build and access practices. If the original repository is linked from a dashboard, the dashboard owner updates the link to the replacement. These small follow-up steps prevent users from finding a preserved archive and mistaking it for the actively maintained project.

For an active repository, maintenance includes reviewing permissions and required checks when ownership changes. Remove access only through the organization’s normal process and preserve needed audit context. Keep issue templates and contribution instructions aligned with current support expectations. A repository can be technically writable but still poorly maintained if requests disappear without triage. The goal is to make the status and route for action clear.

:::predict A retired repository must remain available for historical reference. A successor project already accepts new contributions. What should an owner check before archiving the original?
Confirm that no remaining work requires writes, move or resolve open tasks and point readers to the successor. Verify that making the original read-only fits the retention plan.
:::

```oca-lab
{
  "id": "ghf-012-review",
  "type": "branch",
  "title": "Retire a project safely",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The old library will receive one final correction next week. The team wants a read-only record afterward. When should the owner archive it?",
      "choices": [
        {
          "label": "Finish and verify the final correction before archiving.",
          "verdict": "best",
          "outcome": "The planned change can still go through review.",
          "explain": "Archiving makes the repository read-only while it remains archived.",
          "next": "second"
        },
        {
          "label": "Archive now and expect contributors to merge the correction normally.",
          "verdict": "avoid",
          "outcome": "The planned merge cannot proceed as expected.",
          "explain": "Read-only status conflicts with the pending update."
        }
      ]
    },
    "second": {
      "prompt": "The correction has shipped. Users still arrive through old bookmarks. Which handoff step helps them find support?",
      "choices": [
        {
          "label": "Update the old README with the replacement project and support route before archiving.",
          "verdict": "best",
          "outcome": "Bookmarked readers have a clear next destination.",
          "explain": "The retained overview can explain where active maintenance moved."
        },
        {
          "label": "Delete the old project and rely on users finding a replacement.",
          "verdict": "avoid",
          "outcome": "Historical links lose their intended destination.",
          "explain": "Deletion conflicts with the requirement to retain the record."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Archiving to hide an unfinished project.** Resolve ownership and communicate status before making it read-only.
- **Assuming archive means delete.** Archived repositories remain searchable and preserve their content.
- **Expecting a template to update existing copies.** Plan how consumers receive future changes.
- **Using a fork as the authoritative maintained copy without saying so.** Clarify upstream and release ownership.
- **Leaving issues and instructions stale during handoff.** Update repository guidance and route open work deliberately.
:::

:::exam-lens Exam focus
- Distinguish a template, fork, active repository, and archived repository.
- Identify the effect of archiving on content, collaboration, and permissions.
- Recognize the communication and cleanup steps recommended before archiving.
- Choose maintenance actions that make ownership and status clear to users.
:::

## Summary

- Maintenance requires clear ownership, current instructions, and issue triage.
- Templates create a starting point; they do not synchronize existing copies.
- Forks retain a relationship to an upstream repository and support separate work.
- Archiving preserves a searchable repository while making its contents read-only.
- Update status and support information before closing active collaboration.
