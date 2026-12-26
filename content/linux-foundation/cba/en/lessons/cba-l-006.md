---
id: cba-l-006
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-1.3
lang: en
title: Trace TypeScript failures through Backstage CI
summary: Diagnose type errors by checking their scope, declarations, and build stage.
origin: ai-draft
sources:
- url: https://backstage.io/docs/getting-started/ci/
  title: Setting up CI for Backstage
  checked: '2026-12-13'
  expect:
  - Runs the TypeScript compiler with --skipLibCheck false and --incremental false
  - catches compilation errors, missing dependencies, and broken imports
- url: https://backstage.io/docs/tooling/cli/build-system/
  title: Backstage build system
  checked: '2026-12-13'
  expect:
  - incremental for local development
  - recommended to use the tsc:full script to run type checking in CI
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
A healthcare network's Backstage team updates a shared TypeScript interface used by its catalog plugin and service ownership page. Local checks pass, but the pull request's full check finds an incompatible property in a downstream package. The change owner must locate the broken contract, correct it without concealing the type error, and show that the full affected build is healthy.
:::

## What you need to know

### A TypeScript error is a contract signal

TypeScript checks whether code uses values in ways permitted by their declared types. When a diagnostic appears after an interface change, identify the producer and consumer. The producer may be a function, API response, entity, or shared package. The consumer may be a component or plugin expecting fields that the producer no longer guarantees. The compiler points to an invalid use, but the design decision is whether the contract should change or the caller should adapt.

Start with the exact diagnostic and source location. Read the surrounding type definitions and imports. If the error says a property is missing, verify whether it is optional, renamed, or removed in the new contract. If it says a value may be undefined, follow the branch that establishes its presence. If generic types disagree, inspect the type arguments at the call site before changing a shared declaration. A targeted fix preserves useful checking for the rest of the project.

Avoid treating `as any` as a general repair. It suppresses checks at the expression where it appears, so later code can use a value without compiler evidence. A narrow type guard or validation step may be appropriate when data crosses a runtime boundary. A type assertion is appropriate only when the program has evidence the compiler cannot infer and the assertion accurately states that evidence.

### Know which check reported the problem

Backstage describes type checking as verification that TypeScript types are valid. Linting, tests, building, and bundling are separate parts of the development flow. A type error should be addressed in the type-check stage, but later checks still matter. A passing type check cannot prove the code behaves correctly or that a production bundle can be assembled.

The recommended CI type check in Backstage's setup guide is `yarn tsc:full`. It invokes the TypeScript compiler with `--skipLibCheck false` and `--incremental false`. This provides a complete check across the project rather than reusing incremental results, and it checks declaration files that a configuration with `skipLibCheck` enabled would skip.

For local development, the default `tsconfig.json` has `incremental` enabled to cache type-checking results. That is a speed optimization. It is not evidence that CI is wrong when CI discovers a problem. Re-run the exact CI command locally when practical. Confirm that dependencies are installed from the lockfile and that the same configuration files are selected.

### Workspace boundaries affect diagnosis

Backstage projects use multiple packages in a workspace. A shared package can define a type consumed by several plugins or apps. A package-local command may not reveal errors in consumers if it checks only that package. A repository-level check is useful after a shared declaration changes because its impact crosses directory boundaries.

Build commands also have scope. The CLI's `package build` builds an individual package according to its role. `repo build` handles a set of packages, and its default excludes bundled packages with `frontend` and `backend` roles. The `--all` flag includes them. If a change breaks the production app or backend bundle, verify that the command actually selects those packages.

Type checking and building can fail for different reasons. Type checking can reject an unsafe access. Building can expose a missing dependency or a transformation issue. Bundling can fail when runtime dependencies or environment assumptions are invalid. The Backstage CI guide explicitly includes full type checking and building because neither substitutes for the other.

### CI ordering helps narrow the fault

The CI guide's example workflow runs lint, type checking, tests, build, configuration validation, and optionally a Docker build. The sequence gives maintainers quick feedback on common problems and ensures that package artifacts are ready before Docker packaging. When a pull request fails, use the first failing stage as the starting point. Later failures may be consequences of an earlier incomplete artifact.

Keep the repair narrow. If a shared interface is wrong, correct the shared contract and update callers. If a caller relied on an undocumented property, validate or handle its absence. Then rerun the full type check and the relevant package build. Tests should cover changed behavior, and configuration validation should be run when settings or schemas changed. Do not mark the pull request fixed based only on the line where the compiler first complained.

## How it works in practice

Assume a shared type changed from a required field to an optional one:

```ts
type ServiceOwner = {
  name?: string;
};

function displayOwner(owner: ServiceOwner) {
  return owner.name.toUpperCase();
}
```

The call to `toUpperCase` is unsafe because `name` may be absent. Decide the correct behavior for an unnamed owner. If a fallback label is acceptable, encode that behavior explicitly:

```ts
function displayOwner(owner: ServiceOwner) {
  return owner.name?.toUpperCase() ?? 'Unassigned';
}
```

If the field must always exist for this part of the application, validate it at the boundary and pass a narrower type after validation. Do not change the shared field back to required merely to silence one consumer if upstream catalog data legitimately omits it.

Use the team's supported scripts and capture the outcome:

```sh
yarn install --immutable
yarn tsc:full
yarn backstage-cli package build
```

The last command should run in the target package if it is invoked directly there. In a workspace, use the root's documented script where available. To validate a full release build, use the project script that includes the required packages, such as `yarn build:all` in the CI guide. Check whether it builds the frontend and backend bundles before interpreting success as release evidence.

If the compiler reports the issue only in CI, compare the CI command with the local command. Look for incremental mode, `skipLibCheck`, project references, selected `tsconfig` files, installed dependency versions, and the current lockfile. A local `yarn tsc` may be configured differently from `yarn tsc:full`. Reproduce the stricter command first, then inspect whether generated declarations or stale build outputs differ. Preserve the actual CI log before cleaning build output.

| Symptom | First evidence to inspect | Appropriate next action |
|---|---|---|
| Property may be undefined | Type declaration and runtime data contract | Add a guard, fallback, or correct requiredness |
| Type mismatch in consumer package | Shared export and consumer call site | Fix the contract or adapt the consumer |
| Full check fails but local check passes | Script arguments and compiler configuration | Run the CI command with the same configuration |
| Package build fails after type check passes | Package role, imports, and build output | Rebuild the affected package and inspect transformation errors |
| Bundle fails after package builds pass | Runtime dependency graph and bundle configuration | Run the release bundle command and inspect unresolved modules |

When you finish, attach the diagnostic, the command used, and the affected package to the change record. State whether the full type check and build passed. If you did not run a broader build, identify the verified scope. This lets a reviewer assess evidence without inferring that one green command covered the entire application.

:::predict The same revision installs cleanly on one workstation but fails during dependency resolution on another. What should be compared before changing the lockfile?
Compare the package manager version, repository revision, install command, working directory, and exact registry or network error. A resolution failure is not yet evidence that the lockfile is wrong. Keep the existing graph fixed while testing access and tool alignment so the second attempt remains comparable.
:::

:::warning Common pitfalls
- **Fixing a diagnostic at the wrong layer.** Trace the type from its source to the consumer before editing a declaration.
- **Silencing errors with `any`.** Use a valid contract, guard, or explicit handling for missing data.
- **Comparing different compiler commands.** Run the same full CI command before concluding that results disagree.
- **Assuming a package check covers dependents.** Shared types require checks across their consumers.
- **Treating a build as a substitute for tests.** Build success and behavioral correctness are different evidence.
- **Reporting success without scope.** Name the command and packages that were actually checked.
:::

:::exam-lens Exam focus
- Interpret TypeScript diagnostics as disagreements between values and declared contracts.
- Describe the purpose of incremental local checking and the stricter full CI check.
- Choose between package-level and repository-level validation based on change scope.
- Distinguish a type-check failure from a package build or bundle failure.
:::

## Summary

- Follow a diagnostic from the changed type declaration to each affected consumer.
- Handle optional and external data explicitly instead of suppressing type checks.
- Backstage's full CI type check disables incremental mode and does not skip library checks.
- Local incremental checks improve feedback speed but are not the same validation scope as full CI.
- Package role and CLI command flags determine which packages and bundles a build includes.
- Report the exact command and scope that passed so reviewers can assess the evidence.
