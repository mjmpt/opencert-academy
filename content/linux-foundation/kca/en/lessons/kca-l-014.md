---
id: kca-l-014
exam: kca
objective_ids:
- kca-3.3
lang: en
title: Install and verify the Kyverno CLI
summary: Choose an installation route for the Kyverno CLI, verify the binary, and keep it distinct from the in-cluster
  Kyverno deployment.
origin: ai-draft
sources:
- url: https://kyverno.io/docs/subprojects/kyverno-cli/
  title: Kyverno CLI
  checked: '2026-12-13'
  expect:
  - available via multiple installation methods
  - distinct from the Kyverno container image which runs as a Pod
  - brew install kyverno
- url: https://kyverno.io/docs/installation/releases/
  title: Kyverno Releases
  checked: '2026-12-13'
  expect:
  - MAJOR.MINOR.PATCH
  - New releases and release candidates are published using the wildcard tag
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public KCA domains and competencies; no outline revision date stated
---

:::brief Scenario
A retail company wants policy checks to run in its developer workstations and pull request pipeline. The platform team already operates Kyverno in Kubernetes, but developers need a local command without cluster-wide access. An engineer must select an installation method, control the version used in automation, and confirm that the installed executable is the CLI rather than the cluster controller image.
:::

## What you need to know

### The CLI is a separate executable

The Kyverno CLI is a purpose-built command-line binary for working with Kyverno resources. It can validate and test policy behavior against resources before they are added to a cluster. Teams use it from an engineer's workstation or a CI job to catch policy issues earlier in the delivery process.

The CLI and the Kyverno container image have different roles. The container image is used to run Kyverno as a Pod in a Kubernetes cluster. Installing that image does not put a usable `kyverno` command on a developer's workstation. Likewise, installing a CLI binary does not deploy admission webhooks or policy controllers into a cluster. Keeping these responsibilities distinct avoids a common deployment mix-up: local testing capability and in-cluster enforcement are related, but one does not replace the other.

The CLI can also be used as a `kubectl` plugin. This means an organization may choose a command integration style that fits its workstation conventions. In either case, check how the executable is named and invoked in the relevant documentation and team tooling. Avoid assuming that a plugin installation and a standalone installation have identical shell command names in every setup.

### Select the installation route for the environment

Kyverno documents several ways to install the CLI: Homebrew, Krew, an Arch User Repository helper, GitHub Actions, a manually downloaded release binary, or a build from source. These methods suit different environments. Homebrew is straightforward on managed macOS or Linux developer machines where brew is already approved. Krew fits teams that manage kubectl plugins through the Krew plugin manager. A pinned release binary or a supported GitHub Action can provide a consistent CI setup. Building from source adds a Go toolchain and repository build process, so it is usually a choice for contributors or controlled build systems rather than the quickest workstation installation.

Choose a method based on maintainability and access controls. A company may restrict developer machines from downloading arbitrary executables, or may route software through an internal package mirror. In that case, the documented installation route can still inform the process, while the actual binary distribution is governed by enterprise controls. Verify the source, architecture, and version before adding the binary to the PATH.

### Manage versions deliberately

Kyverno documents versioning with a major, minor, and patch number. A versioned CLI matters because a workstation and CI system should agree about which behavior they validate. If CI installs a moving version on every run, an upstream change may alter policy evaluation without a repository change. Pinning a chosen release gives the team a stable baseline, and an intentional version update becomes reviewable.

The CLI's compatibility with the deployed Kyverno version should be considered as part of the rollout. When upgrading the in-cluster software, test the candidate policy and resource set with the intended CLI version. The documented CLI version output provides a quick check that the expected binary is on the path. Do not infer the installed version from the package manager's success message alone, especially when multiple copies of the executable may exist.

## How it works in practice

A developer workstation that already uses Homebrew can install the CLI and check the command:

```sh
brew install kyverno
kyverno version
```

A kubectl plugin workflow can install through Krew and invoke the plugin command:

```sh
kubectl krew install kyverno
kubectl kyverno version
```

These are alternative methods, not commands that must both be run. For a CI pipeline, use the documented installation action or a controlled release binary and specify the selected release. The official testing guide shows a workflow that installs a named release, checks the version, then runs the CLI against repository policies and resources. Keep the CLI version near the workflow definition or in a version variable that reviewers can locate. This makes an upgrade diff easy to spot.

After installation, confirm what the shell will execute. For a shell that supports it, `command -v kyverno` identifies the resolved command path. Then run the version command and compare the reported value with the version selected for the workstation or pipeline. If the command is missing, verify that the package manager's binary directory is on the PATH. If an unexpected version appears, inspect PATH order and remove or update stale copies through the same package management process used to install them.

For a manual binary installation, use the release artifact that matches the host operating system and CPU architecture. Extract the archive in a controlled directory, verify the artifact through the organization's software integrity process, then place the executable in a directory on PATH. Do not copy a Linux binary onto a macOS workstation or use an architecture-specific archive on an incompatible host. Release documentation and assets should be checked for the version being deployed rather than relying on an old example command from a tutorial.

| Method | Common fit | Version control consideration |
|---|---|---|
| Homebrew | Developer machine with brew-managed software | Check the package version and coordinate updates |
| Krew | Kubernetes plugin workflow | Confirm the plugin command and managed plugin version |
| GitHub Actions installer | Repository CI | Specify a release in workflow configuration |
| Manual release binary | Restricted or centrally managed hosts | Select the correct artifact and verify it before PATH installation |
| Build from source | Contributors or controlled build jobs | Record the source revision and build environment |

A local policy workflow then calls the installed executable. For example, a developer may run `kyverno test tests/` from a checked-out repository. That command depends on the CLI being present, but not on the developer having permission to deploy Kyverno into the cluster. If a separate pipeline stage needs live cluster evaluation, configure credentials and access intentionally there. Keep local validation steps free of unnecessary cluster credentials to reduce the blast radius of a compromised workstation or pull request job.

Upgrades should follow the same discipline. First choose the target release from official project release information and confirm compatibility requirements for the cluster deployment if relevant. Update the CLI version in the workstation management configuration or CI workflow. Run the existing test corpus and inspect differences in outcomes. Then approve the binary change in the normal software review process. This makes the command-line dependency visible and prevents an unnoticed upgrade from being confused with a policy change.

:::predict A workstation reports the expected Kyverno CLI version, but the CI job invokes a different version. Evidence: the workstation uses `kyverno version`; CI installs through a release action with a floating version input; the cluster controller image is pinned separately. What should the administrator correct first?

Make the CI installation input explicit and verify the resolved command and version in the job log. The workstation output confirms only that workstation binary. The cluster image is a separate artifact and does not determine the CI CLI version. A floating installer input can change independently of the repository, so pin the intended release and keep the version check in the workflow. Then compare `command -v kyverno` and version output in the job to catch a stale earlier binary on PATH. Do not alter the cluster image to fix a workstation or CI executable mismatch. Track CLI and controller versions as distinct operational choices.
:::

:::warning Common pitfalls
- **Installing the Kyverno container image for workstation use.** Install the CLI binary or plugin; the container image runs Kyverno as a cluster Pod.
- **Assuming the CLI deploys enforcement.** A local command evaluates policies, while cluster installation configures controllers and admission webhooks.
- **Using an unpinned version in CI.** Select a release explicitly so changes in tooling are reviewed separately from policy edits.
- **Downloading an artifact for the wrong operating system or architecture.** Match the release asset to the host before placing it on PATH.
- **Trusting the package manager output without checking the executable.** Run the CLI version command and inspect command resolution when results do not match expectations.
- **Using a stale binary earlier in PATH.** Remove or update the stale installation using its original package management method.
:::

:::exam-lens Exam focus
- Distinguish the Kyverno CLI binary from the container image used for cluster components.
- Select among documented CLI installation methods for a workstation or CI environment.
- Verify the installed executable and version after installation.
- Recognize why operating system and CPU architecture must match a downloaded artifact.
- Explain why a CI workflow should make CLI version changes explicit.
:::

## Summary

- The Kyverno CLI is a local executable for working with Kyverno resources and testing behavior.
- It is distinct from the Kyverno image deployed as Pods in a cluster.
- Homebrew, Krew, GitHub Actions, release binaries, and source builds serve different environments.
- Check the resolved command and its version after installation.
- Pin a release in automation and review upgrades as explicit dependency changes.
- Match manual release artifacts to the host operating system and architecture.
