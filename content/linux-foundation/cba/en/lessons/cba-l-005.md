---
id: cba-l-005
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-1.3
lang: en
title: Separate type checking from building a Backstage package
summary: Follow TypeScript through Backstage validation, package compilation, and production bundling.
origin: ai-draft
sources:
- url: https://backstage.io/docs/tooling/cli/build-system/
  title: Backstage build system
  checked: '2026-12-13'
  expect:
  - The Backstage build system is a collection of build and development tools
  - Type Checking
- url: https://backstage.io/docs/getting-started/ci/
  title: Setting up CI for Backstage
  checked: '2026-12-13'
  expect:
  - Runs the TypeScript compiler with --skipLibCheck false and --incremental false
  - Builds all packages in the monorepo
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
A regional utility adds a frontend plugin and a backend integration to its Backstage portal. The pull request passes the editor's incremental type check, but CI later reports a type error in a package that the developer did not open. The release manager needs to know which checks validate types, which commands compile packages, and which step creates deployable bundles.
:::

## What you need to know

### Compilation has several meanings

In Backstage work, people may use “compile” to describe more than one operation. Type checking asks whether TypeScript expressions and declarations are consistent. Package building transforms a package's source into output that its role can use. Bundling combines code and dependencies into a runtime artifact. These stages are related, but a successful run of one does not prove that the others succeeded.

The Backstage build system keeps formatting, linting, type checking, testing, building, and bundling as separate steps. That separation prevents a developer from assuming that a green bundle step also ran every type check. It also lets a team choose the right fast feedback loop. An editor can show a type error while a developer edits one file. A full command in CI checks a broader boundary before merge.

The Backstage CLI provides commands through `@backstage/cli`. Generated projects include this setup. Package scripts commonly call `backstage-cli package build`, while project-level scripts may coordinate checks across the monorepo. Read the script name and its configured arguments instead of guessing that a command named “build” means only TypeScript's compiler.

### Package roles determine what is built

Backstage packages declare a role in their `package.json`. Examples include `frontend`, `backend`, `frontend-plugin`, `backend-plugin`, and several library roles. The role tells the build system the package's purpose and can affect which tooling and output are used. A frontend application is bundled for a browser. A backend package is prepared for a Node.js runtime. A library may produce JavaScript and type declarations for downstream packages.

The command `backstage-cli package build` builds one package according to its role. At the repository level, `backstage-cli repo build` builds packages across the project. Its documented default excludes bundled packages with `frontend` or `backend` roles; the `--all` option includes those roles. This means the command and flags matter when deciding whether a change has been exercised.

Type checking is not identical to package building. Backstage's build documentation describes type checking as verification that TypeScript types are valid, while building compiles source in an individual package. A frontend bundle also performs transformations and combines runtime code. If an issue occurs in an import path, package output, or bundler configuration, a type check alone may not expose it.

### Incremental checks and complete checks

Backstage's default TypeScript configuration enables incremental checking to reuse local results. This can make local feedback quicker. The documentation recommends `yarn tsc:full` in CI; that script uses `--incremental false`. The CI guide specifies `--skipLibCheck false` as well, so the complete check evaluates declarations rather than skipping library declaration checks.

Incremental behavior is a performance choice, not a way to waive correctness. A developer should use the fast feedback available locally, then rely on the repository's full check before merge. If the project has custom scripts, inspect `package.json` and the CI workflow to confirm exactly what `tsc:full` invokes. Do not silently substitute a local command that skips packages or uses a cached result when investigating a reported failure.

The Backstage build system also uses a project-wide TypeScript setup designed for workspaces. Packages share dependencies and may reference one another. A type change in a library can affect a plugin that imports it, even when the changed file is outside the plugin directory. The scope of a check must therefore match the scope of the intended release.

### Build output is not the same as source correctness

A successful build establishes that the selected package build process completed with the inputs and configuration it saw. It does not by itself prove that the feature behaves correctly, that tests pass, or that deployment configuration is valid. Backstage's CI guidance lists type checking, tests, build, and configuration validation as separate checks because they catch different failure classes.

For packages prepared for publishing, a build may populate `dist`, but package metadata can still point to source entry points intended for local development. The Backstage CLI has `prepack` and `postpack` steps for preparing and restoring package metadata around publishing. This distinction matters when a team says “the TypeScript compiled.” The relevant operational question is whether the produced artifact has the entry points and dependencies expected by its consumer.

## How it works in practice

The utility's CI workflow should make the scope explicit. First inspect root scripts and package scripts. A typical sequence may install dependencies, lint packages, run `yarn tsc:full`, execute tests, and run `yarn build:all`. The Backstage CI guide uses these as distinct checks. A failure at each stage calls for a different investigation.

For a reproducible local investigation, start with the full type check:

```sh
yarn install --immutable
yarn tsc:full
```

If the failure names a package outside the edited directory, follow its imports and workspace references. Check the source declaration and the consuming call site. Do not fix the visible error by casting a value to `any` unless the runtime contract actually permits that value. A cast can silence the compiler while preserving a real defect.

Then build the package implicated by the failure, using its configured script. In a project where the CLI is installed at the root, a package-level script may look like this:

```json
{
  "scripts": {
    "build": "backstage-cli package build"
  }
}
```

Run the repository build when the change affects shared packages or release output. Confirm whether the selected command includes the frontend and backend bundles. If the root script uses `backstage-cli repo build`, check whether it passes `--all`; the documented default leaves bundled frontend and backend packages out.

Use the failure stage to select the next evidence. A compiler diagnostic points to a type or declaration inconsistency. A package build error can point to transformation or package-role configuration. A bundler error can involve dependency resolution, environment-specific code, or artifact assembly. A test failure points to behavior under the test's inputs. A configuration check is needed for schema and runtime settings. Record the command, package, and exact error in the ticket so the next operator can reproduce it.

| Check | Main question answered | Typical boundary |
|---|---|---|
| Type check | Are TypeScript types valid in the checked scope? | Files and declarations covered by the configured compiler |
| Package build | Can this role's package source be compiled? | One package and its build configuration |
| Repository build | Can the selected packages be built together? | Monorepo packages selected by command flags |
| Bundle | Can runtime code and dependencies form a deployable artifact? | Frontend or backend runtime output |
| Tests | Does code behave as asserted for test inputs? | Test suites and their fixtures |

When CI and a local run disagree, compare tool versions, lockfile state, command arguments, and working directory. Reproduce from a clean dependency install when the failure may depend on stale generated files. Avoid deleting caches as the first response: first capture the error and determine whether the cache is actually involved. A clean run is useful evidence, but it does not replace understanding why the original run differed.

:::predict The pull request adds a frontend import and changes the shared package manifest, but CI reports an unresolved module only in the backend build. What should the reviewer compare before editing dependency versions?
Check which package imports the module, where the dependency is declared, and which build stage failed. A dependency available to the frontend is not automatically declared for backend use. Confirm the intended package boundary and existing workspace conventions before changing versions.
:::

```oca-lab
{
  "id": "cba-005-package-build-triage",
  "type": "branch",
  "start": "failure",
  "nodes": {
    "failure": {
      "prompt": "Ticket: full type checking passes. The backend package build fails with an unresolved import introduced by a plugin change. Which evidence comes first?",
      "choices": [
        {
          "label": "Change the TypeScript interface to make the import optional",
          "outcome": "Unrelated contract edited",
          "verdict": "avoid",
          "explain": "The failure is module resolution after a passing type check. An interface change does not establish that the module is available."
        },
        {
          "label": "Inspect the importing package manifest and the exact module resolution error",
          "next": "scope",
          "outcome": "Package boundary identified",
          "verdict": "best",
          "explain": "This tests whether the importing package declares the dependency and keeps the repair aligned with the failing build scope."
        }
      ]
    },
    "scope": {
      "prompt": "The frontend manifest declares the module, but the backend package imports it and has no corresponding dependency declaration. What is the targeted next action?",
      "choices": [
        {
          "label": "Declare the needed dependency in the importing backend package using the repository's existing convention, then rebuild it",
          "outcome": "Backend dependency scope corrected",
          "verdict": "best",
          "explain": "The evidence identifies a package ownership mismatch. Rebuilding the failed package checks the specific repair."
        },
        {
          "label": "Run only the frontend build again and mark the pull request ready",
          "outcome": "Backend failure remains unverified",
          "verdict": "avoid",
          "explain": "The frontend is not the failing package. Its success cannot verify the backend import."
        }
      ]
    }
  },
  "title": "Isolate a package build failure"
}
```

:::warning Common pitfalls
- **Treating a green build as a full type check.** Run the project's complete TypeScript command when that is the required CI check.
- **Assuming `repo build` includes every app bundle.** Check the documented default and whether `--all` is used.
- **Confusing checking with transformation.** Type correctness does not prove package output or bundling succeeds.
- **Running only a package-local check after a shared type change.** Include dependents or the full repository check.
- **Using a broad cast to hide a compiler error.** Trace the value to its source and correct the declared contract.
- **Reporting “compile failed” without a stage.** Record the command, package, compiler message, and CI job.
:::

:::exam-lens Exam focus
- Distinguish TypeScript type checking from package building and runtime bundling.
- Explain why the Backstage CLI uses package roles to guide build behavior.
- Identify when `repo build --all` is needed to include frontend and backend bundles.
- Explain why a complete CI type check may catch errors missed by an incremental local run.
:::

## Summary

- Backstage separates type checking, building, and bundling because they answer different questions.
- Package roles influence the output and tools used for a package build.
- `package build` targets an individual package; `repo build` selects packages across the workspace.
- The documented repository build default excludes bundled frontend and backend packages unless `--all` is used.
- The CI guide recommends a full TypeScript check with incremental mode disabled and library checks enabled.
- Use the exact failing stage to investigate and report a compilation problem.
