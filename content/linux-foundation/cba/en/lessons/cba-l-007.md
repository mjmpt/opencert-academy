---
id: cba-l-007
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-1.4
lang: en
title: Install Backstage dependencies reproducibly
summary: Select the repository package manager, install the declared dependency graph, and preserve the lockfile
  during review.
origin: ai-draft
sources:
- url: https://backstage.io/docs/getting-started/
  title: Standalone Installation
  checked: '2026-12-13'
  expect:
  - executing yarn install
  - executing yarn install
- url: https://backstage.io/docs/getting-started/ci/
  title: Setting up CI for Backstage
  checked: '2026-12-13'
  expect:
  - yarn install --immutable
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
A platform team reviews a Backstage pull request from a developer who added a catalog plugin. The change includes a package manifest but no lockfile update. CI installs a different transitive package version than the developer tested. The release manager needs a repeatable install and a review that explains every dependency change.
:::

## What you need to know

### The package manifest and the lockfile

A package manifest describes a workspace package and its dependencies. Backstage applications commonly contain several packages, such as a frontend app, a backend app, and shared plugins. Each package can declare dependencies in its own `package.json`. The repository root also coordinates the workspace. Read the manifests to understand what the project requests, then read the lockfile to understand the resolved graph used by an install.

A lockfile records package resolutions and related metadata so developers and automation can reproduce the selected dependency graph. It does not replace the manifests. If a developer adds a dependency, the manifest expresses the direct request and the lockfile captures the corresponding resolution. A source change that edits one but omits the other is incomplete for a repository that tracks its lockfile.

The Backstage standalone installation guide shows a generated project fetching a `yarn.lock` seed and then executing `yarn install`. Treat that as a concrete project workflow. Do not infer the package manager from a teammate's workstation or from the file extension of a random package. Inspect the repository root, its workspace configuration, and its contribution instructions. A repository with a committed `yarn.lock` and Yarn workspace settings should be installed with its documented Yarn version. A project that intentionally uses npm will generally commit `package-lock.json` and document npm commands.

### NPM and Yarn are not interchangeable in a workspace

Both NPM and Yarn install JavaScript package dependencies, but each has its own lockfile behavior, workspace features, and version conventions. A team should use the package manager selected for that repository. Running another manager can create a second lockfile, alter dependency resolution, or leave the review unclear about which graph CI uses.

Backstage's current getting started material documents Yarn 4.4.1 in its setup instructions and directs users to enable Corepack before selecting that Yarn release. This is a versioned instruction from that guide, not a universal rule that every Backstage repository has already migrated. Existing applications can carry their own package manager declaration. Always follow the version and commands in the repository rather than upgrading tooling opportunistically during an unrelated plugin change.

A lockfile is also not a security approval. It helps make resolution reviewable and repeatable, but it does not prove that a dependency is safe, supported, or needed. Review direct dependencies, transitive changes, provenance and team policy through the normal supply-chain controls.

### Install from the intended root

In a monorepo, the root directory matters. A workspace install at the repository root can resolve packages across the app and backend packages. Running an install from a nested package can produce a different result or fail to recognize workspace relationships. Use the root indicated by the project instructions, confirm the expected lockfile is present, and avoid moving package files while an install is running.

An install can also run lifecycle scripts defined by dependencies. Use the controlled development environment and the same access restrictions as other build steps. Do not run unfamiliar package code on a production host merely to inspect a pull request. CI or a disposable development environment is a better place to perform an initial install.

## How it works in practice

A team has checked out a reviewed Backstage repository. Its root contains `yarn.lock`, a Yarn workspace declaration, and a package manager version in the root manifest. The developer's change adds `@backstage/plugin-search` to the frontend package and updates the lockfile. The reviewer first checks the package manager and then installs from the repository root.

```sh
cd backstage
corepack enable
yarn --version
yarn install
```

The version command is a gate, not decoration. Compare its output with the repository's declared version. If it differs, stop and follow the repository's documented setup rather than rewriting the lockfile with an arbitrary release. Corepack behavior and availability depend on the Node installation, so the project instructions remain authoritative.

Next inspect the change before committing:

```sh
git status --short
git diff -- package.json packages/app/package.json yarn.lock
```

Confirm that the direct dependency is in the package that imports it, and that the lockfile change is expected. Check for an accidental `package-lock.json` or another new lockfile. If the install changed unrelated resolutions, determine why before accepting the diff. A clean install should not be used as an excuse to add the entire generated dependency tree to version control.

The Backstage guide's generated-app example reports fetching the `yarn.lock` seed and executing `yarn install`. That sequence illustrates why the lockfile belongs to the project setup, rather than being an optional local cache. Once installation completes, run the repository's prescribed validation commands, such as its type checking and tests. Installation success only says packages were obtained and linked; it does not prove the plugin compiles or behaves correctly.

### Read a dependency change as a graph

For a direct addition, identify the importing package and the package's declared range. Then inspect lockfile changes for the resolved package and any new transitive packages. If a plugin brings a large graph, ask whether the feature needs that package or whether the app already has an appropriate dependency. Keep the review focused on the changed graph rather than assuming every lockfile line is a separate manual choice.

For an update, look at both the requested range and the selected version. A manifest can allow a range while the lockfile selects one resolution. The lockfile provides reproducibility for later installs; a developer should not widen dependency ranges merely to make one install pass without understanding compatibility consequences.

## Comparison

| Repository evidence | Appropriate action | Review signal |
| --- | --- | --- |
| `yarn.lock` and documented Yarn workspace | Use the documented Yarn release at the workspace root | One intended Yarn lockfile changes with the manifest |
| `package-lock.json` and documented npm workflow | Use npm at the documented project root | The npm lockfile changes with dependency declarations |
| Both lockfiles appear unexpectedly | Stop and establish the repository's intended manager | CI and local development may resolve different graphs |
| No lockfile or manager guidance is visible | Check project documentation and CI configuration | Do not guess from global preferences |

:::predict A developer added a dependency to a workspace package and CI's immutable install fails because the lockfile would change. What should the reviewer verify before accepting a generated lockfile update?
Confirm the direct dependency belongs to the package that imports it, the repository's declared package manager and version were used at the workspace root, and the proposed resolution changes match that addition. An immutable failure exposes manifest and lockfile disagreement; it does not explain whether every generated resolution is appropriate.
:::

```oca-lab
{
  "id": "cba-007-lockfile-review",
  "type": "branch",
  "start": "manifest",
  "nodes": {
    "manifest": {
      "prompt": "Review evidence: a plugin import was added in packages/app, but only the root package manifest changed. CI immutable install reports that the lockfile is stale. What is the first decision?",
      "choices": [
        {
          "label": "Delete all lockfiles and run whichever package manager is installed globally",
          "outcome": "Reproducibility evidence discarded",
          "verdict": "avoid",
          "explain": "Removing tracked resolution data and guessing the manager creates a new, unexplained dependency graph."
        },
        {
          "label": "Check the importing package's dependency declaration and repository package-manager guidance",
          "next": "manager",
          "outcome": "Declaration ownership checked",
          "verdict": "best",
          "explain": "The import location and manager choice establish where a valid dependency change belongs before regenerating resolution data."
        }
      ]
    },
    "manager": {
      "prompt": "The repository documents Yarn at the workspace root. The plugin import is in packages/app, and the root-only declaration is not the package convention. What next?",
      "choices": [
        {
          "label": "Move the declaration to the importing package, run the documented root install, and review the lockfile diff",
          "outcome": "Manifest and resolution reviewed together",
          "verdict": "best",
          "explain": "This aligns dependency ownership with the consumer and uses the repository's documented workspace workflow."
        },
        {
          "label": "Commit the stale lockfile and assume CI will resolve it",
          "outcome": "Immutable install still fails",
          "verdict": "avoid",
          "explain": "The recorded resolution does not match the manifest, and immutable CI explicitly refuses to rewrite it."
        }
      ]
    }
  },
  "title": "Review the workspace dependency change"
}
```

:::warning Common pitfalls
- **Running the install in a nested package.** Workspace context can be lost. Start at the repository root specified by the project.
- **Mixing package managers.** A second manager may add another lockfile. Use the manager that CI and contributors already use.
- **Ignoring the declared tool version.** A newer global version can rewrite resolutions. Check the project version first.
- **Treating a lockfile as a manifest.** The lockfile captures resolutions, but the package manifest still declares the direct dependency.
- **Accepting a large unexplained lockfile diff.** Investigate package manager version, registry settings, and the actual dependency change before committing it.
- **Installing untrusted changes on production systems.** Package installation can execute scripts. Use a controlled developer or CI environment.
:::

:::exam-lens Exam focus
- Identify the intended manager from repository files and documented workflow.
- Install from the workspace root when the project defines workspaces.
- Relate manifest edits to the corresponding lockfile update.
- Distinguish repeatable dependency resolution from dependency security review.
- Treat a tool-version mismatch as a setup issue to resolve before accepting generated changes.
:::

## Summary

- The manifest declares dependencies and the lockfile records resolved package choices.
- Backstage projects should be installed with the manager and version specified by that repository.
- Root-level installation preserves workspace context.
- Review lockfile changes alongside the direct manifest change.
- A successful install is only one part of validating a Backstage change.
