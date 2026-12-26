---
id: ghf-l-036
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-7.6
lang: en
title: Choose a collaboration path that preserves context
summary: Search, Explore, topics, and READMEs help people discover repositories.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-template-repository
  title: Creating a template repository
  checked: '2026-12-13'
  expect:
  - same directory structure, branches, and files
- url: https://docs.github.com/en/pull-requests/reference/forks
  title: Forks
  checked: '2026-12-13'
  expect:
  - A branch is part of one repository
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
A data engineering group wants other teams to test a library, start similar projects, and contribute fixes upstream. The repository owner must choose among discovery, a template, and a fork. The choice affects how teams find the work and how their changes relate to the source repository.
:::

## What you need to know

### Discoverable repositories

GitHub supports repository discovery through Explore, search, topics, stars, and following people or organizations. Search is useful when a user has a specific subject in mind; Explore supports broader browsing. Topics classify repositories around a technology or purpose. A README explains what the project does and how to begin. Discovery does not grant access: a person may find a repository but still lack permission to read it. Visibility and access remain separate decisions.

### Templates for a starting structure

A template repository provides a starting copy of files and directory structure for a new repository. An administrator can mark an existing repository as a template. People with access can generate a repository from it, and can choose whether to include other branches. A template is useful for standardized service scaffolding, policy files, or sample workflows. A generated repository is a new starting point rather than an ongoing contribution branch. Git history between the template and generated repository is unrelated, so pull requests do not merge between them.

### Forks for contributions

A fork is a separate repository connected to an upstream repository. It has its own branches and collaboration space, while retaining a relationship useful for proposing changes upstream. A fork is suitable when a contributor lacks direct write access or needs an independent workspace. A branch, by contrast, remains inside the same repository and shares its settings and collaboration space. Fork policies can restrict where forks are created. Review visibility and network behavior carefully, especially for private or sensitive repositories.

### Select by intended relationship

Choose a template when the goal is to create many independent projects with a common structure. Choose a fork when the goal is to modify an existing project and offer changes back to its upstream. Use a branch when an authorized contributor is working directly within the same repository. Improve discovery when people cannot locate a useful project. These choices solve different coordination problems, so first ask whether the new work should inherit a starting layout, contribute to upstream, or share the same repository.

### Safe reuse

Before creating a template or fork, review included configuration, secrets, sample data, and licensing. A template can propagate obsolete defaults across many projects. A fork can expose repository history to its owner and other repositories in the network, depending on visibility and policy. Document maintainers and update expectations. For internal work, confirm the enterprise’s visibility and forking rules. Collaboration should expand participation without unintentionally widening access to sensitive information.

## How it works in practice

A service team searches for an existing logging client and finds a repository with a useful README and matching topic. It reviews the license, recent maintenance, and project instructions before adoption. For a new service that needs the same standard directory layout, it generates a repository from the approved template. For a fix to the shared client, a contributor creates a branch if authorized, or works in a fork and proposes a pull request to the upstream repository.

The maintainer labels the template with an owner and review date so future projects do not inherit stale configuration. The client repository documents its contribution path. The team checks repository visibility and fork policy before work begins. This keeps independent project creation distinct from upstream contribution.

| Need | Suitable GitHub feature | Relationship to source |
|---|---|---|
| Start an independent project | Template | New repository with unrelated history |
| Propose upstream changes | Fork | Separate repository connected to upstream |
| Coordinate authorized work | Branch | Same repository |

### Discovery signals and evaluation

Finding a repository is only the first step. Read its README, inspect its license and recent activity, and identify its maintainers before relying on it. Search results and topics help narrow candidates, while stars can save items to revisit. Following an organization or person can surface activity from groups whose work is relevant. These signals support exploration, but none guarantees quality, security, or compatibility. A team should evaluate whether the repository fits its technical and support needs.

If a repository is not discoverable, improve its description and documentation before duplicating its code. Use meaningful topics that describe the project’s technology or purpose. Explain the current release and contribution path. An organization can also document where common projects live. Discovery mechanisms help people find repositories they can already access; they do not override visibility rules. If a colleague sees a search result but cannot open it, the repository owner must review permissions rather than assume search is broken.

### Templates preserve a starting pattern

Templates are appropriate when teams should begin from the same files but then own separate project histories. For example, a company may offer a service template with approved documentation structure, workflow files, and code ownership conventions. A template should not contain environment-specific secrets or values that all adopters must remember to replace. Make required substitutions obvious and validate the generated project in a safe environment.

A template is not a package manager and does not automatically keep generated repositories synchronized with later template changes. If a shared scaffold changes, owners of existing repositories may need a deliberate update process. That is a reason to use templates for stable starting conventions and reusable packages or workflows for components expected to receive ongoing updates. Selecting the correct mechanism avoids assuming that template generation creates a live link.

### Forks preserve an upstream relationship

A fork gives a contributor a separate repository while preserving a connection to the upstream project. The contributor can make changes without direct write access to the source repository and can propose them for review. A fork has its own settings and collaboration space. A branch is different because it exists inside the same repository and follows that repository’s settings. The choice depends on permissions and desired isolation.

Fork behavior has security implications. Policies can restrict whether and where a repository may be forked. Public forks are public, and repository networks share Git data. Private fork behavior depends on the upstream visibility, organization rules, and membership. Before allowing forks for sensitive work, confirm who can access the fork and how access changes are handled. Deleting a fork should not be assumed to erase all copies of Git data from a network.

### A simple decision sequence

First ask whether the goal is to find an existing project, begin a separate project, or contribute a change upstream. Use search, Explore, and topics for discovery. Use a template for an independent project with a standard layout. Use a fork when the contribution needs a separate repository connected to upstream. Use a branch for authorized work in the same repository. Then check access policy, visibility, and ownership. This sequence keeps the tool choice tied to the collaboration relationship instead of choosing a feature by habit.

:::predict Evidence: engineers need both a new service scaffold and a fix to a shared library; one team is authorized to write in the library repository, while another team is not. Which collaboration mechanism fits each task?
Answer: generate a new repository from the template for the independent service, and use a branch in the shared library repository when authorized or a fork to propose the upstream fix when direct write access is absent.
:::

:::warning Common pitfalls
- **Using a template for an upstream contribution.** Use a fork or branch instead.
- **Using a fork as a project scaffold.** Templates provide repeatable starting files.
- **Assuming discovery grants repository access.** Check visibility and permissions.
- **Copying stale defaults into templates.** Review contents and ownership periodically.
:::

:::exam-lens Exam focus
- Distinguish a template from a fork and a branch.
- Select discovery features for finding work.
- Consider visibility and policy when reusing repositories.
:::

## Summary

- Search, Explore, topics, and READMEs help people discover repositories.
- Templates create independent starting points.
- Forks support work connected to an upstream repository.
- Branches keep authorized work in the same repository.
