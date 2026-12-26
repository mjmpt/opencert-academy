---
id: ghactions-l-030
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-enterprise-5
lang: en
title: Make hosted runner toolchains predictable
summary: Inspect the exact runner image used, pin important tool versions, install missing software at runtime,
  and reserve custom images for larger runners.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/concepts/runners/github-hosted-runners
  title: GitHub-hosted runners
  checked: '2026-12-13'
  expect:
  - The software tools included in our GitHub-owned images are updated weekly
  - Workflow logs include a link to the preinstalled tools on the exact runner
  - You can also install additional software on GitHub-hosted runners
- url: https://github.com/actions/runner-images/blob/main/README.md
  title: GitHub Actions Runner Images README
  checked: '2026-12-13'
  expect:
  - These labels point towards the newest stable OS version available
  - users can specify a specific OS version in the yaml file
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
A finance company sees its Linux integration suite pass on Monday and fail on Thursday with a compiler mismatch. The workflow uses a GitHub-hosted image and relies on whatever compiler happens to be preinstalled. The release manager needs to find the image actually used, stabilize the required toolchain, and decide whether a custom image is justified.
:::

## What you need to know

### Hosted images are maintained environments

A GitHub-hosted runner gives a job a virtual machine with an operating system, runner application, tools, packages, and settings. GitHub maintains and updates these environments. Standard images are available for Ubuntu Linux, Windows, and macOS. Their software inventory is not a permanent contract for every preinstalled version: GitHub updates tools in GitHub-owned images weekly, and image labels such as `ubuntu-latest` can move to a newer stable operating-system image over time.

This explains why “it was installed last month” is weak evidence during a failure. The exact image build matters. In a workflow run, expand `Set up job`, then `Runner Image`, and open the `Included Software` link. That record identifies the tools on the runner that executed that job. The runner-images repository documents image contents and announcements, but its main branch may reflect a rollout after an individual run. Use the run's image record when diagnosing a specific build.

### Runtime installation versus preinstallation

For many workflows, installing or selecting a version in the job is the clearest way to make intent visible. Setup actions can select tool versions and accept parameters. A package manager or a direct, verified installation step can add a missing utility. Runtime installation is simple to maintain and works across standard images, but consumes job time and depends on the network and package source. Version selection should be explicit when reproducibility matters. Do not assume a system package name or default version remains stable across image generations.

A workflow can make the OS label explicit and separately request a tool version. These are different controls. An OS label narrows the operating-system image family; it does not freeze every package on that image. A tool setup action can select the language runtime, but it does not necessarily pin the compiler, system library, or every transitive utility. Record both kinds of requirement when both affect the build.

The job log should show the selected versions before the build starts. For example:

```yaml
jobs:
  test:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: '22.14.0'
      - run: node --version
      - run: npm ci
      - run: npm test
```

This example illustrates explicit selection. In a production repository, follow its action pinning policy, including any required full commit SHA. `npm ci` uses the lockfile to install the dependency tree; selecting Node does not replace dependency locking. Keep tool-version output in the log so an operator can compare a passing run with a failing one.

### Custom images trade setup work for image management

GitHub-hosted custom images let an organization prepare a VM image with approved tools, patches, and dependencies. According to the current docs, custom images are supported only with larger runners. They can provide a consistent base and reduce repeated setup time, but the organization now owns image construction, validation, version selection, and rollout decisions. An image needs a patch process and a way to identify which image revision a job used.

Use a custom image when a stable, preconfigured environment solves a repeated operational problem and the team can maintain the image lifecycle. Do not build one merely to avoid a short setup step. If a tool is absent from a standard image, first decide whether runtime installation is acceptable. For expensive setup repeated across many jobs, or for required system-level configuration, a custom image may be appropriate. Standard hosted runner preinstalled software and larger-runner custom images are distinct features.

| Approach | Strong fit | Cost or limitation |
|---|---|---|
| Preinstalled tool | Common tools already on the selected image | Versions and image contents can change |
| Runtime setup step | Explicit language or tool version per job | Adds setup time and relies on installation sources |
| Custom image | Repeated, controlled machine-level environment | Requires image governance and larger runners |

## How it works in practice

The release manager starts with the failing run, opens the job, and expands `Set up job` followed by `Runner Image`. The included-software link shows the compiler version present on that machine. The manager compares it with a successful run and confirms that the workflow had no explicit compiler selection. This identifies a changing preinstalled default as a plausible cause, rather than assuming a source change introduced the regression.

The team then writes down the minimum supported compiler version and adds an installation or setup step that selects it. If the compiler is provided through a package manager, the team checks that the package source offers a fixed version and that the command behaves consistently on the selected Ubuntu image. If no suitable supported setup step exists, the workflow can install a known release from its official publisher and verify the download before execution. Credentials or checksums must not be copied from an untrusted source.

The workflow also changes `ubuntu-latest` to a specific supported Ubuntu image during the stabilization window. This reduces exposure to an operating-system label migration, while the explicit compiler selection controls the key build dependency. The team adds a version-printing step before compilation, commits the lockfile, and runs the same job on a pull request. The log now records OS family, compiler version, and dependency installation result. The maintenance owner schedules a later review to move to a newer OS image deliberately rather than leaving the pin indefinitely.

A second service has 40 parallel jobs that each spend several minutes configuring a licensed SDK and system certificates. The team estimates the setup time and compares it with image maintenance effort. Since the configuration is repeated and system-level, they evaluate a custom image on a larger runner. They define an image versioning and patch process, test a candidate image against representative jobs, and record its identifier in workflow operations documentation. If only one job needed a small command-line utility, a runtime installation would remain simpler.

For an unexplained failure, retain enough evidence to reproduce it: workflow revision, runner label, exact image included-software record, setup action versions, and printed tool versions. Compare two runs field by field. A current runner-images README can explain general policy, but it should not be substituted for the exact run's image link. If a migration notice exists, check whether the OS changed; if the OS is the same, inspect the tool setup and dependency lock next.

:::predict Evidence: Monday's run used `ubuntu-24.04` and the included-software link lists compiler 13; Thursday's run used the same OS label but lists compiler 14, while the workflow has no compiler setup step. What should the team stabilize first?
Answer: select and print an explicit supported compiler version in the workflow, then compare the exact image record and build logs. Pinning the OS alone does not pin preinstalled tools.
:::

```oca-lab
{
  "id": "ghactions-l-030-toolchain-evidence",
  "type": "branch",
  "title": "Choose a reproducible runner toolchain",
  "prompt": "Use the synthetic run records to identify the changing input and choose a proportionate correction.",
  "start": "runs",
  "nodes": {
    "runs": {
      "prompt": "Two Linux runs use the same source revision and `ubuntu-24.04`. The image record lists compiler 13 in the passing run and compiler 14 in the failing run. The workflow relies on the preinstalled compiler. What is the strongest next step?",
      "choices": [
        {
          "label": "Change the workflow to `ubuntu-latest` and assume the compiler will return to version 13.",
          "verdict": "avoid",
          "outcome": "The toolchain remains implicit and may change again.",
          "explain": "A moving OS label does not select a compiler version."
        },
        {
          "label": "Add an explicit supported compiler selection and a version-printing step, then rerun the same revision.",
          "verdict": "best",
          "outcome": "The key variable becomes visible and controlled for the comparison.",
          "explain": "The evidence points to a changing preinstalled tool, while the OS label remains the same.",
          "next": "setup-cost"
        }
      ]
    },
    "setup-cost": {
      "prompt": "A separate fleet of 40 jobs repeats six minutes of licensed SDK and system-certificate setup. The owner can maintain image patches and releases. Which option fits the evidence?",
      "choices": [
        {
          "label": "Build a custom image for every workflow that installs one small command-line utility.",
          "verdict": "avoid",
          "outcome": "Image governance adds cost without addressing a repeated machine-level need.",
          "explain": "A short runtime setup step is usually simpler for a single utility."
        },
        {
          "label": "Evaluate a versioned custom image on a larger runner, including a patch process and representative job validation.",
          "verdict": "best",
          "outcome": "The repeated machine-level setup can be assessed against explicit image ownership costs.",
          "explain": "The workload is repeated and system-level, and an image maintainer is available."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating `-latest` as a frozen image.** It identifies the newest stable OS image and can migrate. Pin an OS version when a migration must be controlled.
- **Assuming an OS pin freezes packages.** It narrows the image family, while tools on the image still receive updates. Explicitly select critical tool versions.
- **Reading only the repository's current README.** It may describe a later rollout. Use the run's `Included Software` record for forensic diagnosis.
- **Installing a tool without recording its version.** Print the selected version and check the installation source so later failures can be compared.
- **Creating a custom image without an owner.** Images require patching and lifecycle management. Define an owner and validation path before broad adoption.
:::

:::exam-lens Exam focus
- Locate the exact preinstalled-software evidence in a workflow run.
- Explain why hosted runner images and `-latest` labels can change.
- Select runtime installation for a small or job-specific requirement.
- Recognize that custom images require larger runners and an image maintenance process.
:::

## Summary

- GitHub-hosted images include tools, but GitHub updates their contents over time.
- The workflow run's image section provides evidence for the machine that executed it.
- Pin important tool versions and print them in logs for repeatable diagnosis.
- An OS version label does not freeze every installed package.
- Custom images can standardize setup, but require governance and are available with larger runners.
