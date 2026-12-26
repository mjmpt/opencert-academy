---
id: ghf-l-020
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-4.4
lang: en
title: Make Codespaces reproducible with dev containers
summary: Use dev container configuration to make toolchains and setup steps consistent when contributors create Codespaces.
origin: ai-draft
sources:
- url: https://docs.github.com/en/codespaces/about-codespaces/what-are-codespaces
  title: What are GitHub Codespaces? (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A codespace is a development environment that's hosted in the cloud
  - Each codespace you create is hosted by GitHub in a Docker container
- url: https://docs.github.com/en/codespaces/setting-up-your-project-for-codespaces/adding-a-dev-container-configuration/introduction-to-dev-containers
  title: Introduction to dev containers (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - the default dev container configuration is used
  - If you don’t define a configuration in the repository then GitHub Codespaces uses a default configuration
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
A product team supports a service built in Node.js with a local database and a command line test suite. New hires spend their first day resolving mismatched runtimes and missing tools. The repository owner wants contributors to start in a cloud environment that consistently contains the project requirements.
:::

## What you need to know

### A codespace is a hosted development environment

GitHub Codespaces provides a development environment hosted in the cloud. A codespace runs in a Docker container on a virtual machine. Developers can connect from a browser, Visual Studio Code, or GitHub CLI, while the development container presents a Linux environment. This gives a contributor compute and a terminal without requiring the project to run on their own computer.

A codespace can be created from a repository branch or commit, or from a template. That flexibility supports both real projects and temporary experiments. The cloud environment is separate from the user's laptop, so local editor choice does not determine the operating system inside the container. Developers still need authorization and suitable network access to use the repository and any services the project requires.

### Dev container configuration defines a shared environment

A dev container is a Docker container configured to provide a development environment. Repository configuration can define tools and runtimes for codespaces created from that repository. The usual location is a `.devcontainer` directory, with `devcontainer.json` as the primary configuration file. This file can reference a Dockerfile, or specify an image directly.

A repository without its own dev container configuration uses a default configuration containing common tools. That may be enough for a simple project, but it does not guarantee that the exact runtime or dependencies required by a particular application are available. A project-specific configuration makes shared needs explicit. It can include required frameworks, tools, extensions, and port forwarding, while personal preferences such as themes usually belong in user personalization settings.

Repositories may provide more than one configuration when different work requires different environments. For example, a backend service and a documentation site may need different toolchains. When multiple configurations are available, a user chooses one when creating the codespace. Each codespace uses a selected configuration rather than combining every configuration automatically.

### Changes need to be applied

A configuration change does not magically rewrite an already running environment. After editing configuration, the contributor applies the change by rebuilding the container. Rebuilding gives the codespace an environment based on the updated configuration. This matters when debugging whether a package is missing because the file was changed but the running container was never rebuilt.

A dev container improves repeatability but does not replace dependency management or secure administration. Teams still need to pin dependencies appropriately, review setup scripts, protect credentials, and decide what network access the environment requires. Configuration as code can standardize development; it does not by itself prove that installed software is trustworthy or that production matches the development environment.

## How it works in practice

The team adds a configuration to the repository. A minimal example selects an existing development container image and a project setup feature. The exact image should match the project and the image policies configured by the organization.

```json
{
  "name": "Service development",
  "image": "mcr.microsoft.com/devcontainers/javascript-node:1-20"
}
```

The repository owner commits the configuration under `.devcontainer/devcontainer.json`. A teammate then opens the repository and creates a codespace. GitHub builds the selected environment on its hosted virtual machine. If the owner later changes the image or adds project tooling, they commit the revision and the user rebuilds the container to apply it.

For a more involved setup, `devcontainer.json` can refer to a Dockerfile in the same directory. The Dockerfile can install system packages or copy repository setup scripts. Keep that setup understandable: every extra installation step can add startup time and another supply chain dependency. Review changes as code and test the configuration from a clean codespace, rather than relying solely on a maintainer's already customized environment.

## Comparison

| Approach | What it provides | Best fit |
| --- | --- | --- |
| Default configuration | Common tools in a general environment | Quick exploration or a project with ordinary requirements |
| Repository dev container | Project-specific tools and runtime | Consistent onboarding and shared project workflows |
| Personal dotfiles or Settings Sync | Individual shell and editor preferences | Personalization across a user's environments |

The administrator should keep team requirements in the repository configuration and leave personal aliases or themes to each developer. That division keeps the project usable by contributors with different preferences.

### Keep configuration safe and maintainable

A development environment definition is part of the repository's software supply chain. Contributors may execute commands during image creation or container startup. Review Dockerfiles, features, lifecycle scripts, and referenced images with the same care as other executable repository changes. Use only configuration elements the team understands and needs. A shorter, explicit setup is easier to troubleshoot than a collection of unreviewed installation snippets.

The repository owner should document the supported configuration choices. If the project has a database service, state how a contributor starts it and whether sample data is safe to use. Do not place production credentials in a dev container file. Configuration committed to a repository may be visible to anyone with read access, so use approved secret management for credentials and test accounts.

Reproducibility also depends on the state of external dependencies. A configuration that installs the newest version of a tool on every build may behave differently next month. Where stability matters, specify an appropriate version and update it through review. This is a general maintenance practice; the exact property and version syntax depend on the image and tool being used.

When a codespace fails to start, diagnose the build sequence rather than repeatedly changing unrelated settings. Inspect the selected configuration, referenced image or Dockerfile, and any build output. Confirm that required files exist at the paths named in the configuration. If the repository offers several configurations, verify that the contributor selected the one intended for their task.

A successful codespace start is also not a production deployment test. The container's purpose is development. It may have different permissions, service endpoints, and data from production. Keep deployment validation in the project's actual CI and release processes. This boundary helps avoid the mistaken belief that a developer environment can safely use production credentials or validate every operational condition.

### Worked diagnostic: distinguish a missing tool from an unapplied configuration

A new hire reports that the repository's dev container configuration names the Node.js environment and project tools, but the already-running codespace still has the old runtime. Check the selected configuration and whether the container was rebuilt after the configuration change. Editing devcontainer.json does not mutate an existing environment in place. If the configuration points to an image or Dockerfile that lacks the requested tool, inspect that reference and its build output rather than changing editor themes or unrelated personal settings.

Treat setup commands and referenced images as executable supply-chain inputs. Review them, avoid production credentials, and test the configuration from a clean codespace. A successful startup proves the environment can be created, not that it matches production or validates deployment. Keep CI responsible for build and release checks.

:::predict Evidence: devcontainer.json was updated to add a required tool, but an existing codespace still reports that the tool is missing. The file names the intended configuration and its image exists. What should the contributor do before changing the Dockerfile?
Rebuild the existing codespace so the updated configuration is applied, then confirm the selected configuration. If the tool is still absent after rebuild, inspect the referenced image or setup steps and their build output. Do not treat an unrebuilt environment as evidence that the new configuration failed.
:::

```oca-lab
{
  "id": "ghf-020-rebuild-devcontainer",
  "type": "branch",
  "title": "Apply a dev container change safely",
  "prompt": "Synthetic onboarding case: a repository devcontainer configuration was changed to add a required runtime tool. An existing codespace still reports that the tool is missing, and the referenced image is available. Choose the next check, then verify the result.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "What should the new hire do before changing the Dockerfile?",
      "choices": [
        {
          "label": "Add a second unrelated tool and restart the editor.",
          "verdict": "avoid",
          "outcome": "The editor restart does not apply the repository container change, and the tool configuration has not been tested yet.",
          "explain": "Check whether the existing environment applied the committed configuration."
        },
        {
          "label": "Confirm the selected configuration and rebuild the existing codespace.",
          "verdict": "best",
          "outcome": "Rebuilding applies the updated configuration to the running codespace.",
          "explain": "An edit to the config file does not mutate an existing environment.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The rebuild completes. What evidence should the owner collect before closing the onboarding issue?",
      "choices": [
        {
          "label": "Treat a successful startup as proof that production matches the codespace.",
          "verdict": "avoid",
          "outcome": "The codespace is a development environment with potentially different permissions, services, and data.",
          "explain": "Keep CI and release validation as separate checks."
        },
        {
          "label": "Confirm the required tool is available in the rebuilt environment and test from a clean codespace.",
          "verdict": "best",
          "outcome": "This verifies the configured environment for a new contributor rather than relying on a customized container.",
          "explain": "Review the image and setup steps if the tool remains absent."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Assuming a codespace is a local container. It is hosted by GitHub on a virtual machine.
- Assuming the default image has every project dependency. Describe shared requirements in repository configuration.
- Editing `devcontainer.json` but continuing in the old environment. Rebuild to apply the configuration change.
- Putting personal themes and aliases in the team's shared configuration. Use dotfiles or editor settings for personal preferences.
- Adding install scripts without review. Treat setup configuration as executable code and review its sources and effects.
:::

:::exam-lens Exam focus
- Describe Codespaces as cloud-hosted development environments.
- Recognize that repository dev container files provide repeatable project setup.
- Locate the primary configuration in `.devcontainer/devcontainer.json`.
- Distinguish shared project requirements from personal editor customization.
- Understand that configuration changes may require rebuilding the container.
:::

## Summary

- A codespace runs in a container on a hosted virtual machine.
- Repository configuration tailors the environment for project contributors.
- `devcontainer.json` is the primary configuration file.
- Default configurations support quick starts when a repository has none.
- Rebuild after configuration changes and review setup scripts.
