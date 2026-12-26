---
id: cba-l-004
exam: cba
objective_ids:
- cba-1.2
lang: en
title: Make team development repeatable
summary: Coordinate branches, checks, and Backstage package upgrades so local changes can be reviewed and reproduced
  by teammates.
origin: ai-draft
sources:
- url: https://backstage.io/docs/getting-started/keeping-backstage-updated/
  title: Keeping Backstage Updated (Backstage)
  checked: '2026-12-13'
  expect:
  - The reason for bumping all @backstage packages at once is to maintain the dependencies that they have between
    each other
  - The app and backend packages, as well as any custom plugins you've added, are separate packages
- url: https://backstage.io/docs/getting-started/
  title: Standalone Installation (Backstage)
  checked: '2026-12-13'
  expect:
  - Yarn workspaces
  - The yarn start command will run both the frontend and backend as separate processes
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public CBA curriculum, unversioned
---

:::brief Scenario
The platform group has four developers working on Backstage changes in the same week. One fixes a catalog page, another adds a backend integration, and a third proposes a framework package upgrade. Their local builds pass, but the integration branch fails because two pull requests changed shared dependencies differently. The release manager needs a development workflow that keeps each change reviewable, catches package mismatches early, and gives the team a clear upgrade and rollback path.
:::

## What you need to know

### Keep a change small and reviewable

A reliable team workflow starts from a known revision and a focused branch. A branch should address one ticket or related change. Before editing, confirm the repository's contribution instructions, package manager, node version policy, and scripts. Follow repository policy and keep unrelated experiments out of the change.

Backstage apps are organized as workspaces. The app, backend, and custom plugins may each have their own package manifest and dependencies. A root-level install does not mean every dependency belongs in the root package. Place a package where the consuming workspace expects it, then use the repository's normal install and lockfile workflow. Review both the manifest and lockfile changes. A large lockfile diff can be valid after a coordinated upgrade, but it should be explained and checked rather than accepted without review.

### Validate the same surface the change affects

Choose checks based on the changed area. A frontend adjustment needs frontend compilation and relevant tests. A backend plugin change needs backend checks and, where practical, an integration-level test. A descriptor or configuration change needs validation against the expected schema and a local reproduction. The project may define common scripts for lint, type checking, tests, and build. Use those scripts so that local results match CI as closely as possible.

Fast checks help during iteration; broader checks should run before review and again in CI. A passing type check does not prove runtime configuration is valid, nor does a unit test prove an integration works. State what ran and what could not run so reviewers can assess remaining evidence.

### Upgrade related packages as a coordinated set

The Backstage update guide explains that the CLI can bump `@backstage` packages and that bumping them together maintains dependencies between those packages. Upgrading one package in isolation can leave a version combination the project has not tested. Before an upgrade, identify the current Backstage version, read the release changes that apply to the app, and decide whether the team can test the result in its normal pipeline. Keep an upgrade change separate from an unrelated feature so failures have a smaller search space.

The guide also warns that the app and backend packages created from the initial template do not automatically receive later template edits. Package updates and template evolution are separate concerns. When upgrading, inspect the project's applicable changelog or upgrade guidance, and use the provided helper when it clarifies version-to-version changes. Do not copy a template over a customized app as a shortcut. Such a replacement can discard local plugins, configuration, or operational decisions.

The Backstage Yarn plugin offers another way to manage package versions using the overall version recorded in `backstage.json`; the documentation says it requires Yarn 4.1.1 or later. Treat this as an explicit project choice, not a command every repository can run. Check whether the project uses the plugin, whether the version file is included in CI and container builds, and whether contributors have the required Yarn version before relying on it.

### Manage integration risk through evidence

When concurrent work touches a shared package or lockfile, coordinate before merging. Rebase or update a branch using the team's standard process, resolve conflicts deliberately, and rerun checks after the final merge resolution. Do not assume checks from the branch before conflict resolution still describe the merged tree. A reviewer should be able to see the purpose of the change, affected packages, test evidence, and any operational follow-up.

### Compare workflow choices

| Workflow choice | Best fit | Risk to control |
|---|---|---|
| Focused feature branch | One ticket with a small package surface | Branch drift and unrecorded local files |
| Coordinated framework upgrade | Related Backstage packages move together | Broad changes obscure the cause of failures |
| Shared integration branch | Changes need early compatibility testing | Conflicts require checks after resolution |
| Local quick check | Fast feedback while editing | Does not substitute for the full CI gate |

The team should optimize for fast feedback without losing a final check on the exact revision it intends to merge.

## How it works in practice

For the package upgrade, the owner creates a dedicated branch from the current integration baseline and records the existing Backstage version. They review the applicable release notes and confirm whether the repository uses the Backstage Yarn plugin. The team decides to use its existing `backstage-cli versions:bump` workflow, which updates the related `@backstage` packages together. The developer reviews the manifest and lockfile changes and confirms that custom plugins are included in the compatibility review.

The owner then runs the repository's focused checks and starts the app locally. They exercise the frontend route and a backend function affected by the package changes. They inspect startup output for plugin initialization errors and make a test request to the changed function. The branch is submitted with a short summary of package versions changed, checks performed, and any migration or deployment notes. CI runs its own build and tests against the proposed revision.

Another developer's integration branch changes the same lockfile while the upgrade is under review. The maintainers do not manually keep both lockfile hunks. They update the upgrade branch using the repository's merge policy, inspect the final dependency graph, and rerun checks against the resolved tree. If CI identifies a mismatch, they use the package manifests and build output to find which workspace expects the incompatible version. The final review contains the exact revision whose checks passed.

```text
# In a repository that uses the documented Backstage CLI command:
yarn backstage-cli versions:bump

# Then use the repository's own scripts for checks and local startup.
# Script names vary by project; inspect package.json before running them.
```

The command above is only appropriate if the repository has the Backstage CLI available and the team intends to bump the current release line. If the project pins a specific release or uses a different version-management method, follow that policy. The update guide supports selecting a release with the `--release` option, but downgrades across significant version gaps can result in package mismatches or errors. A downgrade therefore needs a defined target and validation, not a quick reaction to one failing test.

After CI succeeds, the release manager confirms that the artifact came from the reviewed revision and retains the prior known-good release. A successful local `yarn start` does not validate production credentials, integrations, or deployment configuration. For stateful changes, define recovery steps before deployment because reverting application files may not reverse data operations.

:::predict CI reports a bundle failure after the full type check and package build pass. Which evidence points to bundling rather than a type contract defect?
Use the first failed command and its unresolved module or transformation message. Passing earlier stages narrows the issue to artifact assembly for the selected runtime scope. Check package dependencies and the bundle configuration involved before changing types that already passed the complete check.
:::

:::warning Common pitfalls
- **Bumping a single Backstage package without checking its peers.** Use the project's coordinated update method and inspect the resulting package set.
- **Adding every dependency at the repository root.** Place it in the workspace that consumes it, following the project's package layout.
- **Treating a local compile as the entire quality gate.** Run affected tests and rely on CI for the full merge checks.
- **Resolving a lockfile conflict without rerunning checks.** Validate the final merged tree because earlier results covered different files.
- **Replacing customized packages with fresh template output.** Compare documented template changes and migrate only intentional changes.
- **Assuming a code revert reverses data changes.** Plan recovery for migrations and external effects separately.
:::

:::exam-lens Exam focus
- Explain why related Backstage packages should be upgraded together.
- Identify workspace boundaries when changing a dependency.
- Choose checks that correspond to the frontend, backend, or configuration changed.
- Describe why merge conflict resolution requires validation of the final revision.
- Distinguish package upgrades from changes to the original app template.
:::

## Summary

- Start each team change from a known revision and keep its purpose focused.
- Backstage workspaces can have distinct package manifests and dependencies.
- Coordinate updates to related Backstage packages to preserve compatibility.
- Run affected local checks, then validate the exact merged revision in CI.
- Treat template changes, package changes, and environment configuration as separate concerns.
- Plan recovery for stateful or external changes before they reach production.
