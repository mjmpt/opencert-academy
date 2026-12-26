---
id: cba-l-008
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-1.4
lang: en
title: Diagnose Backstage dependency installation failures
summary: Separate toolchain, registry, lockfile, and workspace causes before changing a Backstage dependency graph.
origin: ai-draft
sources:
- url: https://backstage.io/docs/getting-started/
  title: Standalone Installation
  checked: '2026-12-13'
  expect:
  - Installing dependencies
  - executing yarn tsc
- url: https://backstage.io/docs/getting-started/ci/
  title: Setting up CI
  checked: '2026-12-13'
  expect:
  - yarn install --immutable finishes in seconds when the lockfile hasn't changed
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
A university IT group is preparing a Backstage upgrade in a scheduled change window. A clean workstation fails during dependency installation, while a developer laptop succeeds using a warm cache. The team must identify whether the issue is the package manager version, registry access, workspace state, or an incompatible package before changing production code.
:::

## What you need to know

### Classify the failure before changing files

An install failure is a symptom, not a diagnosis. Read the first meaningful error and note the command, working directory, package manager version, and whether the failure occurs before or after package resolution. A missing executable points toward local tool setup. A registry timeout or authentication response points toward network or credential configuration. A peer dependency conflict points toward package compatibility or a declared graph that needs review. A workspace package not found can indicate the command ran in the wrong directory or the workspace manifest is inconsistent.

Do not begin by deleting the lockfile. Removing it can cause broad dependency re-resolution and hide the original cause. Preserve the current repository state, capture the exact error, and make one controlled diagnostic change at a time. This keeps the resulting diff useful to a reviewer and avoids turning a network incident into an unreviewed upgrade.

### Check tool versions and project instructions

Backstage documentation includes a package-manager setup path and an installation sequence. The current getting started guide describes using Corepack and a specific Yarn version, then shows the generated app installing dependencies. For an existing codebase, the checked-in project configuration and contribution guide decide which version applies. Record the output of `node --version`, the selected package manager's version, and the current directory before retrying.

A developer can have a globally installed manager that differs from the repository's intended version. That mismatch can affect lockfile formatting or resolution behavior. Correct the toolchain first, then retry with the repository lockfile intact. Avoid changing both the manager version and dependency declarations in the same troubleshooting step because the effect of each change would be hard to distinguish.

### Separate network and package graph problems

A registry problem usually has a connection, authorization, or unavailable-package signal. Verify that the configured registry is the one approved by the organization and that credentials are available to the current process. Do not paste access tokens into command lines, issue reports, or logs. If a private package cannot be fetched, check its scope mapping and access through approved secret storage.

A resolution problem is different. The manager may reach the registry successfully but reject incompatible peer requirements or fail to resolve a version permitted by the manifests. Review the dependency path and the plugin's documented compatibility. A temporary force or legacy-peer-dependency flag may suppress a warning while producing a graph the project has not tested. Use such an override only when repository policy explicitly permits it and the resulting change has a documented reason.

A cache can explain why one machine succeeds while a clean machine fails, but clearing it is not the first diagnostic step. A warm cache may contain packages that are no longer available from the configured registry. Compare the clean environment's registry and credentials, then test repeatability in CI or a disposable environment. Do not conclude that the lockfile is corrupt merely because a cache reset changes the outcome.

## How it works in practice

The team has a failing clean checkout. The command stops while downloading a package and reports an authorization error. The app builds on the developer laptop because that laptop has cached artifacts. The administrator records non-secret context and checks the configured source without exposing credentials.

```sh
pwd
node --version
yarn --version
git status --short
yarn config get npmRegistryServer
```

The exact configuration command can vary with the package manager version. Use the manager's documented interface for the repository. Never print a token-bearing configuration file into a ticket. The team confirms the registry host against its internal package policy, then asks the registry administrator to restore the missing read permission for the CI identity. No dependency manifest or lockfile change is required.

For a different failure, suppose the output names a peer dependency conflict. The administrator records the conflicting package names and versions, then checks whether the new plugin supports the Backstage version in the app. A controlled branch can test a compatible release. The reviewer examines the manifest and lockfile diff and runs the normal validation. If the conflict reflects an unsupported combination, defer the plugin update or schedule a coordinated framework upgrade rather than forcing resolution during a production window.

After dependencies install, validate the code separately. The Backstage getting started page shows dependency installation followed by TypeScript compilation. That sequence is useful operationally: an install can complete while the project still fails compilation. Run the scripts declared in the repository and keep the result associated with the same commit and toolchain.

When a retry is needed, preserve evidence:

```sh
git diff -- package.json yarn.lock
git status --short
```

If the troubleshooting attempt changed the lockfile unexpectedly, do not discard it blindly. First determine whether the manager version or registry metadata caused a legitimate resolution change. Restore generated changes only after confirming they were incidental and that no teammate's work is mixed into the working tree.

### Use Backstage CLI help for Backstage commands

Package installation and Backstage CLI operations are separate layers. The CLI provides its own help output for commands available to an app, but it does not repair registry authentication or a broken package graph. Once dependencies are installed, consult the CLI command documentation or the installed CLI help for the task being performed. Keep the diagnosis matched to the failing layer.

## Comparison

| Error evidence | Likely area to investigate | Safe next step |
| --- | --- | --- |
| Command not found or unexpected version | Local Node or package-manager setup | Compare installed versions with repository instructions |
| Timeout, denied access, or missing private package | Network, registry, or identity | Verify approved registry and access without exposing secrets |
| Peer requirement or version resolution conflict | Dependency compatibility | Inspect package requirements and test a compatible version |
| Workspace package cannot be found | Directory or workspace metadata | Return to the documented root and inspect workspace configuration |
| Install succeeds, compilation fails | Source or type compatibility | Run the repository's compiler and review the reported source errors |

### Worked case: an install that fails only in CI

A pull request adds a Backstage package. The developer reports that `yarn install` succeeds locally, while the CI job stops during `yarn install --immutable`. The evidence is specific: CI prints that the lockfile would have been modified, and the branch contains a package manifest change with no matching lockfile update. A teammate suggests that the registry is down because the failure happens during dependency installation. That explanation does not fit the message. A registry outage would more likely appear as a request timeout, name resolution failure, or unavailable package response. Another suggestion is to delete the lockfile and regenerate it in CI. That would hide the review gap and make the job resolve a new graph rather than verify the committed one.

The resolution is to reproduce from the repository root using the same immutable install mode, inspect the package manifest and lockfile diff, and regenerate the lockfile with the project’s documented package manager and toolchain. Review the resulting dependency changes, commit the lockfile with the manifest, then rerun the immutable install. If the install still fails, classify the new output before changing anything else. A version mismatch points toward the documented runtime or package-manager setup. A network error points toward registry reachability. A workspace resolution error points toward package boundaries or the command’s working directory. The useful evidence is the first specific error and the exact command, not the broad label “dependency problem.”

:::predict Which evidence should the operator check first when immutable installation fails only in CI?
Compare the manifest and lockfile changes, then classify the exact install error. A lockfile-change message points to an uncommitted dependency resolution; a timeout points to registry access.
:::

```oca-lab
{
  "id": "cba-l-008-dependency-triage",
  "type": "branch",
  "title": "Triage an immutable install failure",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "CI fails during yarn install --immutable. Which evidence should you inspect first? Evidence: The log says the lockfile would change. The pull request changed a package manifest but not the lockfile.",
      "choices": [
        {
          "label": "Review the manifest and lockfile together, regenerate the lockfile with the project toolchain, and rerun immutable install.",
          "outcome": "The manifest and lockfile now agree.",
          "verdict": "best",
          "explain": "The exact error and changed files identify a lockfile consistency issue. Immutable mode is meant to reject an unresolved manifest and lockfile difference.",
          "next": "verify"
        },
        {
          "label": "Delete the lockfile and let CI resolve an unreviewed graph.",
          "outcome": "The build no longer has a reviewed dependency graph.",
          "verdict": "avoid",
          "explain": "Deleting the lockfile changes unrelated resolutions and removes the comparison baseline."
        }
      ]
    },
    "verify": {
      "prompt": "The clean installation succeeds locally. What should the reviewer require before merging?",
      "choices": [
        {
          "label": "Commit only the manifest because the developer install passed.",
          "outcome": "CI still lacks the updated lockfile.",
          "explain": "Local success depended on a file excluded from the proposed change.",
          "verdict": "avoid"
        },
        {
          "label": "Review the dependency diff and run the same immutable install in clean CI.",
          "outcome": "CI verifies the committed graph.",
          "explain": "The clean checkout tests whether all required files are included in the change.",
          "verdict": "best"
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Deleting the lockfile first.** This hides the original issue and can change many package versions. Preserve it until evidence points to a lockfile defect.
- **Using force flags as a repair.** Overrides may hide incompatibility. Check documented package compatibility and team policy.
- **Leaking registry credentials.** Logs and shell history can persist. Use approved secret storage and redact diagnostic output.
- **Assuming the cache proves availability.** Cached packages do not establish that a clean CI environment can retrieve them.
- **Changing tooling and dependencies together.** Separate the changes so each result can be reviewed and reproduced.
- **Calling an install successful validation.** Run the project's type checking and tests after installation.
:::

:::exam-lens Exam focus
- Use error characteristics to distinguish local tooling, network access, package resolution, and workspace configuration.
- Preserve the lockfile while diagnosing an install failure.
- Avoid force options that bypass compatibility checks unless project policy supports them.
- Protect registry credentials while collecting useful evidence.
- Treat installation, compilation, and application testing as separate validation steps.
:::

## Summary

- Capture the command, directory, tool versions, and first meaningful error.
- Check the repository's package manager and version before retrying.
- Resolve registry access issues without changing dependency declarations.
- Investigate peer conflicts through compatibility evidence, not force flags.
- Validate compilation after a successful install.
