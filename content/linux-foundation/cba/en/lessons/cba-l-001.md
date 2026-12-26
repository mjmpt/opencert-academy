---
id: cba-l-001
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-1.1
lang: en
title: Create and start a local Backstage application
summary: Use the standalone installer to create a local app, identify its generated packages, and start its frontend
  and backend.
origin: ai-draft
sources:
- url: https://backstage.io/docs/getting-started/
  title: Standalone Installation (Backstage)
  checked: '2026-12-13'
  expect:
  - create your own Backstage customizable app
  - yarn start
- url: https://backstage.io/docs/overview/architecture-overview/
  title: Architecture overview (Backstage)
  checked: '2026-12-13'
  expect:
  - three main components
  - frontend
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
A regional insurance company is evaluating Backstage for an internal developer portal. The platform team needs a disposable local instance to demonstrate the interface and test a small catalog change. They want a reliable setup they can reproduce on another workstation, while keeping the demo separate from production data.
:::

## What you need to know

### What a local application contains

Backstage is not a single executable that represents every part of the platform. A generated application combines core functionality with an app maintained by the organization and plugins that add features. The app is the composition point. It connects the frontend experience and backend capabilities selected for that installation. This distinction helps you navigate the files that the creation workflow produces.

The standalone installation guide is intended as the first step for evaluating, developing on, or demonstrating Backstage. It creates a local app with an in-memory SQLite database and demo content. The guide explicitly says this installation is not production-ready and does not contain organization-specific information until you connect the relevant data sources. Treat the environment as a learning sandbox. Do not copy production credentials or assume demo data represents a real catalog.

The generated root normally includes `app-config.yaml`, `catalog-info.yaml`, `package.json`, and a `packages` directory. The configuration file supplies app settings. The catalog descriptor is an entity description used by the catalog. The package manifest and workspace files coordinate dependencies and scripts. Under `packages`, the app frontend and backend are separate packages. The frontend is what users interact with. The backend runs server-side features and supports functions such as authentication, catalog, scaffolder, and TechDocs.

### Prerequisites and boundaries

The guide calls for a supported Node.js release, Yarn, Git, Docker, and a GNU-like build environment, along with terminal familiarity. The documented standalone environment needs at least 20 GB of disk and 6 GB of memory. Resource requirements can rise as modules and plugins are added. Check the actual host before installation, especially if it is a small virtual machine. A failed install caused by low disk space is not evidence that the project structure is wrong.

The guide currently recommends Node 24 or 26 and describes enabling Corepack before selecting Yarn 4.4.1. Version requirements can change with Backstage releases. Use the current documentation for a new installation rather than relying on an old workstation's global tool versions. Confirm `node --version`, `yarn --version`, and available disk and memory before creating an app. If the team standardizes versions, record them in its development environment documentation.

`npx` can invoke packages from npm registries. The creation command asks permission to install the create-app package if needed, then prompts for an application name. That name becomes the project directory. Review the package name and destination before accepting prompts, because the command writes a complete project tree and installs dependencies. Keep this experiment in a dedicated directory and use a name that will not collide with another checkout.

### Frontend, backend, and local processes

The local start command runs both frontend and backend as separate processes in one terminal window. This is convenient for development, because you can observe their startup output together. It does not merge them into one architectural component. A browser request reaches the frontend, while backend plugins and services perform server-side work. When a screen loads but a feature fails, the terminal output can help distinguish a frontend compilation issue from a backend initialization or API issue.

The architecture overview describes frontend, backend, and databases as distinct parts of a Backstage installation. Plugins provide features within these parts. Some plugins have a dedicated user-facing route, while backend plugins expose server capabilities. A local demo can run these pieces together for convenience. Production can split or scale backend deployments according to operational needs. Keep the local workflow mentally separate from production topology.

| Local artifact or process | Typical responsibility | First inspection point |
|---|---|---|
| `app-config.yaml` | App configuration | Confirm the expected local configuration is loaded |
| `catalog-info.yaml` | Catalog entity descriptor | Check YAML structure and entity identity |
| `packages/app` | Frontend application | Inspect browser and frontend compile output |
| `packages/backend` | Backend application | Inspect plugin initialization and API output |
| Root workspace | Dependency and script coordination | Check install completion and workspace commands |

## How it works in practice

The platform team prepares a workstation or disposable development VM. First, it checks the supported Node.js and Yarn versions in the current Backstage installation guide. It also confirms enough free disk and memory, plus Git and the required build tools. These checks occur before generation so that a missing prerequisite is not confused with an application defect.

From the chosen parent directory, the operator runs the documented create-app command:

```sh
npx @backstage/create-app@latest
```

The wizard asks for a name. The operator chooses `portal-lab` and confirms the destination. The command creates the directory, prepares the template files, fetches the Yarn lockfile seed, installs dependencies, and runs TypeScript compilation as part of setup. The team waits for the completion message before starting the application. If dependency installation fails, it captures the output and fixes the environment or network issue before trying again.

The operator then enters the generated project and starts the app:

```sh
cd portal-lab
yarn start
```

The terminal remains open. The guide states that `yarn start` launches frontend and backend as separate processes in the same window. The operator checks that startup output shows configuration loading and plugin initialization, then opens the local URL reported by the running app. The demo content is useful for confirming that the UI and catalog routes work. It is not a substitute for registering the company's actual source repositories.

For a first code change, the team inspects the generated structure rather than editing arbitrary root files. It identifies the frontend package, backend package, configuration, and sample catalog descriptor. It makes one small change in a disposable branch, restarts or relies on the development process as appropriate, and confirms the visible effect. The change is documented so another engineer can repeat it. No external service credentials are required merely to inspect the local demo.

A useful incident note records the app directory, Node and Yarn versions, exact command, completion or failure point, and relevant terminal output. Avoid copying secrets or personal access tokens into that note. If a browser page is blank, record whether frontend compilation completed. If the page renders but catalog data is missing, inspect backend startup and local database behavior. This evidence narrows the next diagnostic step.

:::predict The app opens with an empty catalog. The backend log shows the catalog plugin initialized without an error. Should you reinstall dependencies, edit the frontend, or inspect the configured catalog source?
Inspect the source and local demo configuration first. Choose the action that tests the remaining uncertain boundary. The last two observations make dependency failure and frontend rendering less likely. Inspecting the data source distinguishes a healthy empty catalog from a failed ingestion path.
:::

:::warning Common pitfalls
- **Treating a standalone install as production-ready.** Use it for evaluation and development. Plan production storage, secrets, access controls, and deployment separately.
- **Starting from an unsupported runtime.** Check the current guide for Node.js and Yarn expectations before creating the app.
- **Running the wizard in a valuable checkout.** Generate into a dedicated new directory so template files cannot overwrite unrelated work.
- **Installing a dependency in the root by reflex.** The guide cautions that dependencies generally belong in the intended workspace package.
- **Closing the terminal immediately after launch.** The local frontend and backend processes are attached to the command window.
- **Confusing demo content with company catalog data.** Connect organization data sources deliberately before treating the catalog as authoritative.
:::

:::exam-lens Exam focus
- Identify the purpose of the standalone installation workflow.
- Recognize the generated app, backend, configuration, and catalog descriptor files.
- Explain what `yarn start` runs in a local development session.
- Distinguish an evaluation environment from a production deployment.
:::

## Summary

- The create-app workflow generates a customizable local Backstage application.
- Review runtime versions and host capacity before installing dependencies.
- The generated tree separates frontend and backend packages.
- A local start command runs both processes in one terminal session.
- Standalone demo content is for evaluation, not a production catalog.
