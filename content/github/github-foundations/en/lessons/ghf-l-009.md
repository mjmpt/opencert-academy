---
id: ghf-l-009
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-2.2
lang: en
title: Create repositories with a repeatable starting structure
summary: Choose repository ownership, visibility, initialization, and template settings to give a new project a maintainable starting point.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-new-repository
  title: Creating a new repository
  checked: '2026-12-13'
  expect:
  - You can create a new repository on your personal account or any organization where you have sufficient permissions
  - You can create a new repository on your personal account or any organization where you have sufficient permissions
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-template-repository
  title: Creating a template repository
  checked: '2026-12-13'
  expect:
  - You can make an existing repository a template
  - Branches created from a template have unrelated histories
- url: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-branches-in-your-repository
  title: Managing branches in your repository
  checked: '2026-12-13'
  expect:
  - Whenever you propose a change in Git, you create a new branch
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
A nonprofit technology group launches several small services maintained by different volunteer teams. Each new repository currently has a different default branch, missing documentation, and inconsistent starter files. Maintainers want new projects to begin with the same useful structure while keeping each project’s history and ownership independent.
:::

## What you need to know

### Create the repository with its intended owner and visibility

A repository can belong to a personal account or an organization where the creator has sufficient permission. Before creating it, decide who should own it, who will maintain it, and whether its contents are safe for the selected visibility. Public repositories are accessible to everyone on the internet. Private repositories are limited to the owner and people granted access, with organization-specific access rules. In GitHub Enterprise Cloud, an enterprise-owned organization can also have internal visibility available. Visibility is a consequential setting, so verify it before adding real data.

The web creation flow lets an administrator set the owner, repository name, description, visibility, and optional starter content. A new project can be pre-populated with a README, `.gitignore`, and license. These choices make the initial repository easier to understand, but each must match the project. A license should not be selected casually, and ignore rules should fit the generated artifacts and secret-handling practices of the project.

When importing an existing repository, avoid initializing competing files on the destination if they could conflict with the imported history. GitHub’s creation guidance warns that selecting optional pre-populated items during import can introduce a merge conflict. For a repository with an existing local history, check the hash algorithm first and use a compatible selection. Hash algorithms cannot be changed in place after repository creation, and repositories with different algorithms cannot push or fetch between one another.

### Templates copy structure, not a shared development lineage

A template repository provides a repeatable directory structure and files for new projects. An administrator with repository admin permission can mark a repository as a template. A person with access can generate another repository from it. By default, the generated repository uses the template’s default branch; the creator can choose to include other branches. A template is a good fit for repeatable starters such as a service skeleton, a documentation site, or a class assignment.

A repository generated from a template has unrelated history. The new project is not a fork with a shared upstream relationship, and pull requests cannot be opened between the generated repository’s branches and the template’s branches. That behavior is often desirable for independent projects. Use a fork when the intent is to contribute back to an existing project and preserve the fork relationship. Use a template when the intent is to create a fresh project initialized from reusable files.

| Need | Creation choice | Result to expect |
|---|---|---|
| Start a new independent service from standard files | Template repository | New repository with copied structure and unrelated history |
| Contribute changes to an existing upstream project | Fork | Related repository intended for upstream collaboration |
| Upload a project that already has Git history | Import existing repository | Existing history is transferred; avoid conflicting initialization |
| Make a small repository manually | New repository with selected starter files | A fresh repository with only the chosen initial content |

### Branches provide parallel lines of work

A branch is a parallel version of the repository’s code. It lets contributors propose changes without changing the primary branch immediately. A typical team creates a short-lived branch for a focused change, opens a pull request, reviews and tests the proposal, then merges it according to the project’s rules. Branches are part of Git workflow; they are not separate repositories and do not by themselves establish review policy.

The repository’s default branch is the base shown for ordinary visits and commonly the target branch for pull requests. A repository administrator can change the default branch. Teams should choose a stable default branch name and configure automation and documentation to match it. Deleting stale branches after merge reduces clutter, but verify that a branch is merged or no longer needed before removing it. GitHub allows deletion of branches associated with closed or merged pull requests for users with write access, while branches associated with open pull requests cannot be deleted through that flow.

## How it works in practice

The nonprofit creates a starter repository called `service-template`. The maintainers first add a README with setup steps, a `.gitignore` for local build output, CONTRIBUTING guidance, and a license approved for reuse. They confirm that the starter contains no credentials, private URLs, or organization-specific data. An administrator opens the repository’s Settings and selects the template repository option. The maintainers keep its default branch clean and ready to generate from.

A new volunteer team creates a project from that template. In the new-repository flow, they select the organization as owner, enter a unique name, review visibility, and choose the template. They select Include all branches only if the starter deliberately maintains useful alternative branches. They inspect the result before inviting contributors. Because the generated repository has unrelated history, the team does not expect pull requests to flow back into the template. Improvements to the starter are made directly in the template and used for future generated projects.

For a separate project that must contribute a fix to an established open-source repository, the team chooses a fork instead. They keep the upstream relationship, create a working branch in the fork, and open a pull request to the original repository. The choice follows the collaboration relationship rather than convenience alone.

For the new volunteer project, the team sets its default branch, creates `docs/` and `src/` directories, and uses short-lived branches such as `docs/install-guide`. A pull request describes the change and points to the chosen base branch. After review and checks, the team merges it and removes the stale working branch. If a release process depends on the default branch name, the maintainers update that process when changing the default branch.

### Pre-creation review

Before clicking Create repository, confirm the owner, name, visibility, template or import choice, initial files, and hash algorithm when importing. After creation, verify the default branch, permissions, and repository settings. This short review catches mistakes while the repository is empty and reduces the chance of exposing files or building automation around the wrong branch.

:::predict Four teams need independent repositories with the same initial directory layout and contribution guide. Should each team reconstruct the layout from a screenshot?
Use an approved template repository and review the owner and visibility of each new repository. Check the generated files before inviting contributors. A shared starting structure still leaves each project with its own access decisions.
:::

:::warning Common pitfalls
- **Choosing a template for an upstream contribution.** A template creates unrelated history; fork when upstream collaboration is intended.
- **Assuming a template copies only the default branch in every case.** The creator can opt to include all branches.
- **Pre-populating an import with duplicate files.** Existing history can conflict with newly initialized README or license files.
- **Changing repository visibility without reviewing contents.** Public visibility exposes the repository to everyone on the internet.
- **Treating branches as separate permission boundaries.** Repository permissions and rules still apply across branches.
:::

:::exam-lens Exam focus
- Choose a template for repeatable starter structure and a fork for contribution to an upstream project.
- Explain that generated template repositories have unrelated histories.
- Identify key decisions in repository creation: owner, name, visibility, initialization, and import compatibility.
- Describe branches as parallel work and the default branch as configurable repository metadata.
:::

## Summary

- Repository creation starts with owner, name, visibility, and appropriate initial content.
- Templates create independent repositories from reusable structure; forks retain an upstream relationship.
- Branches isolate proposed work until review and merge.
- Verify visibility, history choice, and branch settings before inviting collaborators.
