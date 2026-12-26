---
id: cba-l-002
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-1.1
lang: en
title: Validate a local Backstage development run
summary: Diagnose whether a local startup problem comes from prerequisites, project generation, frontend compilation,
  backend initialization, or demo data expectations.
origin: ai-draft
sources:
- url: https://backstage.io/docs/getting-started/
  title: Standalone Installation (Backstage)
  checked: '2026-12-13'
  expect:
  - minimum of 6 GB memory
  - frontend and backend as separate processes
- url: https://backstage.io/docs/overview/architecture-overview/
  title: Architecture overview (Backstage)
  checked: '2026-12-13'
  expect:
  - backend includes the backend plugins
  - databases host your Backstage data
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
A public-sector engineering group has a local Backstage demo that worked on one laptop but fails on a newly provisioned Linux workstation. One operator sees a dependency error during setup; another can start the app but sees an empty catalog after replacing the demo configuration. The team needs a repeatable way to locate the failure layer before changing project code.
:::

## What you need to know

### Diagnose by phase

A local Backstage run has several observable phases. The host must meet the installation prerequisites. The create-app process must generate the project and install packages. The frontend and backend must then initialize. Finally, a browser session must reach the running app and display the expected features. Identify the last successful phase before attempting a fix. Changing configuration before confirming dependencies can hide the original cause.

The standalone guide lists required tooling and baseline capacity. It specifies at least 20 GB of disk and 6 GB of memory for the documented standalone application with demo data. Additional modules and plugins increase requirements. A workstation with low free disk may fail during dependency installation. A memory constrained host may struggle while compiling or running both processes. Check capacity with host tools and compare it with the current guide; avoid claiming an undocumented fixed runtime symptom from a particular resource shortage.

The guide's creation sequence includes generating files, fetching a Yarn lockfile seed, installing dependencies, and running TypeScript compilation. The point where the sequence fails is useful evidence. A registry or DNS failure during package resolution calls for network diagnosis. A compile error after installation calls for inspecting the reported TypeScript files and versions. Do not delete the lockfile or change package versions as a first response, because those actions change the dependency graph and make reproduction harder.

### Separate the user interface from server behavior

Backstage's architecture has a frontend that presents information and a backend that wires server-side features together. The standard local command starts them as separate processes in one terminal. Read the output as two related but distinct streams. A frontend compilation message does not prove that the backend catalog plugin initialized. A successful backend start does not prove that a browser can render the app.

The backend can include plugins and core services. The architecture documentation describes databases as hosts for Backstage data. A local standalone guide specifically uses an in-memory SQLite database and demo content. These details explain why a local catalog can appear populated in the sample installation but not after the operator removes or changes demo configuration. The correct diagnostic is to inspect the local setup and its data sources, not to conclude that the Catalog feature is unavailable.

### Preserve a reproducible baseline

When a workstation differs from a known-good one, compare runtime versions, lockfile, project revision, environment, and install output. Keep the comparison narrow. First reproduce the issue from the same commit and commands. Then change one relevant variable. A clean project generated using current instructions can serve as a baseline, but do not replace a team's working checkout until its local changes are saved.

Local application configuration can refer to external services or local resources. Keep secrets out of screenshots and logs. A missing credential for an optional integration differs from failure to start the base app. Record which plugin or integration reports the error and whether core application routes load. This helps the team avoid making a global configuration change to fix a single integration.

| Symptom boundary | Evidence to collect | Next useful action |
|---|---|---|
| Before project creation completes | Runtime versions, disk, network and package output | Correct prerequisites or registry access, then retry consistently |
| Dependency installation completes, compile fails | TypeScript diagnostic and project revision | Trace the specific file and verify package versions |
| Frontend starts, backend fails | Backend process output and plugin name | Diagnose backend configuration or plugin initialization |
| Both start, browser feature is missing | Browser route, API response and catalog source setup | Separate UI access from backend data ingestion |

## How it works in practice

The operator starts with a workstation that failed during setup. They record the commit, Node version, Yarn version, free disk, available memory, and the complete relevant terminal error. They compare versions with the live Getting Started guide. If the machine lacks the documented baseline capacity or uses an unsupported runtime, they correct the host first. They do not edit application code to compensate for an environment mismatch.

Next, they confirm whether project generation completed. If the error occurred while fetching or installing packages, they test registry connectivity and confirm that the command ran in the intended project directory. They preserve the lockfile and package manifests. Once installation succeeds, they rerun the documented start command and observe both process outputs. If the frontend compiles but the backend reports a plugin initialization problem, they focus on the backend message and the relevant configuration rather than rebuilding the frontend repeatedly.

For the second workstation, both processes start but the catalog appears empty. The operator checks whether the expected local demo configuration is still present and whether the app is using the standalone in-memory database described in the guide. If the team intentionally removed sample configuration, the empty catalog may be a data setup issue. They verify the catalog route and backend output, then inspect the entity source configuration. They do not add real company credentials just to make the sample screen look populated.

The team writes a small runbook entry with phases and evidence. A concise record might say: generated app from the same revision, dependency install passed, TypeScript compilation passed, frontend ready, backend catalog plugin initialized, browser route returned, catalog contained no entities because the demo source was removed. That statement separates facts from interpretation. The next engineer can act on the missing source rather than reinstalling every package.

If a clean baseline works while a customized app fails, compare the changed configuration and packages one at a time. Back up the working tree or use version control before reverting. Avoid broad cleanup commands that erase local state. A reproducible comparison is safer than repeatedly regenerating the project and losing useful evidence. When an external data source is involved, verify its connectivity and credentials through the organization's approved secret handling process.

A development run is successful when the expected app loads and the required local features initialize. It is not a production readiness review. Production has deployment, database, security, availability, and operational concerns beyond this objective. The deployment documentation recommends following the organization's established software deployment approach. Keep that boundary clear when reporting a successful workstation demo.

:::predict The browser displays the app shell, while the terminal reports a backend plugin initialization error. Which process should be investigated first, and what evidence would distinguish a bad configuration from an unavailable dependency?
The page shell is evidence that frontend startup progressed, not proof that backend routes work. Start with the backend error, identify the plugin and exact failing operation, then compare its configuration and dependency resolution with the same revision on a working host. Reinstalling every package before reading the error would change several variables at once.
:::

```oca-lab
{
  "id": "cba-002-startup-triage",
  "type": "branch",
  "start": "phase",
  "nodes": {
    "phase": {
      "prompt": "Ticket evidence: the browser shows the Backstage shell. Frontend compilation completed. The backend log names catalog initialization as the first failure. What do you inspect first?",
      "choices": [
        {
          "label": "Inspect the named backend error and the catalog configuration it references",
          "next": "config",
          "outcome": "Focused backend evidence collected",
          "verdict": "best",
          "explain": "The first failing component and its configuration are identified. The frontend already rendered, so its build is not the first suspect."
        },
        {
          "label": "Delete the lockfile and regenerate the entire application",
          "outcome": "Failure context lost",
          "verdict": "avoid",
          "explain": "This changes the dependency graph and project state before establishing whether dependencies caused the named backend failure."
        }
      ]
    },
    "config": {
      "prompt": "The log says the configured catalog location cannot be loaded. The demo entity file exists, but the active app configuration points to a different path. What is the next step?",
      "choices": [
        {
          "label": "Add production credentials to the local demo configuration",
          "outcome": "Unrelated secret exposure risk",
          "verdict": "avoid",
          "explain": "The observed failure is a local path mismatch. Credentials do not repair that evidence and are unnecessary for this check."
        },
        {
          "label": "Compare the active configuration with the intended local source, correct the path, and restart",
          "outcome": "Catalog source path corrected and verified",
          "verdict": "best",
          "explain": "The evidence connects the failure to a specific configuration mismatch. A restart verifies the correction at the affected boundary."
        }
      ]
    }
  },
  "title": "Trace a failed catalog startup"
}
```

:::warning Common pitfalls
- **Treating all startup output as one process.** Distinguish frontend compilation from backend plugin initialization.
- **Changing dependencies before identifying the failure phase.** Preserve the manifest and lockfile while diagnosing the reported error.
- **Assuming an empty catalog means the app failed.** Check the configured data source and the local demo setup.
- **Using demo success as proof of production readiness.** The standalone installation guide explicitly excludes production readiness.
- **Copying secrets into diagnostic notes.** Record names and failure points, not credential values.
- **Regenerating over a customized working tree.** Save changes and compare against a clean baseline in a separate directory.
:::

:::exam-lens Exam focus
- Trace a local failure to host prerequisites, generation, compilation, backend initialization, or browser behavior.
- Distinguish frontend and backend responsibilities during a development run.
- Explain why demo catalog behavior depends on local data configuration.
- Use reproducible evidence before changing project files.
:::

## Summary

- Diagnose the last successful startup phase before editing code.
- Compare host tooling and capacity with current installation guidance.
- Read frontend and backend output as separate evidence streams.
- An empty catalog may indicate missing local data sources rather than app startup failure.
- Local evaluation does not establish production readiness.
