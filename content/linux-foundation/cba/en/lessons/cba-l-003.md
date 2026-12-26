---
id: cba-l-003
exam: cba
objective_ids:
- cba-1.2
lang: en
title: Build a reliable local feedback loop
summary: Use a local Backstage app to reproduce, inspect, and verify a change before handing it to reviewers.
origin: ai-draft
sources:
- url: https://backstage.io/docs/getting-started/
  title: Standalone Installation (Backstage)
  checked: '2026-12-13'
  expect:
  - This is the first step in evaluating, developing on, or demoing Backstage
  - The yarn start command will run both the frontend and backend as separate processes
- url: https://backstage.io/docs/getting-started/keeping-backstage-updated/
  title: Keeping Backstage Updated (Backstage)
  checked: '2026-12-13'
  expect:
  - yarn backstage-cli versions:bump
  - The app and backend packages, as well as any custom plugins you've added, are separate packages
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
An internal developer portal team receives a ticket: the service catalog page shows an empty owner field for a newly registered component. The component descriptor appears valid to its author, and production is still serving normally. The on-call developer needs to reproduce the symptom locally, distinguish a frontend display issue from a catalog ingestion issue, and give the reviewer evidence that the fix works. The team has a standard Backstage app with separate app and backend packages, plus a local demo catalog. The developer must avoid changing production data while investigating.
:::

## What you need to know

### A local app is a safe observation point

Backstage's standalone installation guide presents a locally running app as a first step for evaluating, developing on, or demoing Backstage. It includes demo content and an in-memory SQLite database, and explicitly says this setup is not production ready. That distinction matters. A developer can reproduce UI behavior, inspect requests, and test a descriptor without granting the laptop access to production credentials or state. Local success does not prove that the production database, authentication configuration, integrations, or permissions are correct.

The generated project separates the frontend app and backend into packages. The frontend renders pages and makes requests; backend plugins provide services such as catalog APIs. When `yarn start` launches both processes in the same terminal, startup output and requests from both sides appear together. This is convenient during development, but it does not mean they are one process or that a browser rendering issue and an API issue have the same cause. Read the process labels and request status before deciding which layer to inspect.

### Start from a known project state

Before reproducing a defect, check the repository branch, working tree, and the files changed for the ticket. Confirm that the app's package manager and dependencies are the ones declared by the repository. Backstage projects use workspaces, so a dependency may belong to `packages/app`, `packages/backend`, or another workspace package rather than the repository root. Installing a dependency in the wrong workspace can make local behavior differ from the intended package graph. Follow the project’s existing scripts and package layout.

Local configuration also changes what the app can reach. The generated `app-config.yaml` is the main configuration file, and Backstage can load environment-specific configuration layers. A local demo profile should point only at local or approved test services. Keep credentials out of tracked YAML, shell history, screenshots, and issue attachments. If a defect needs a real integration to reproduce, use the team's approved test environment and narrowly scoped credentials. Do not copy production secrets into a developer machine simply to make the symptom appear.

### Observe the full request path

For a missing catalog owner, first determine whether the entity is present in the catalog and whether its metadata contains the expected owner reference. Then inspect the browser page and its network request, and correlate that with backend output. If the entity is absent, investigate ingestion and descriptor location. If it is present with the right metadata but the page is blank, investigate the frontend rendering or the request's selected fields. If the backend returns an error, capture the status and relevant log context, while removing tokens and personal data from the report.

Change one thing at a time. A local reproduction should use a small fixture or a copy of a non-sensitive descriptor. Record the starting revision and exact steps, then make the smallest change that tests the hypothesis. This makes it possible to distinguish a real fix from an accidental change to configuration, data, or dependencies. The browser's visible result is useful evidence, but pair it with the relevant API response or backend log when the defect crosses layers.

### Know what local success does not establish

An in-memory local database is disposable. Restarting the process may reset test data, and a local result says nothing about production persistence. Demo configuration may enable guest access or omit the organization's authentication and authorization rules. A developer who validates only the local screen can miss an integration permission failure or a production-only configuration difference. Treat local development as a fast feedback environment, then let the team's CI and deployment checks validate the shared build and environment-specific settings.

### Compare local investigation techniques

| Technique | Useful evidence | Limitation |
|---|---|---|
| Browser page and developer tools | Rendered state, request URL, response status | May not explain why backend data is absent |
| Backend terminal output | Plugin startup, request and service errors | Logs can omit browser-side rendering details |
| Small local descriptor fixture | Reproducible catalog input without production edits | Does not reproduce every integration or permission |
| Test environment integration | Behavior with realistic service configuration | Requires access controls and may contain shared data |

Use the least privileged setup that can answer the current question. Escalate from a local fixture to a test integration only when the evidence shows the simpler setup cannot reproduce the behavior.

## How it works in practice

The developer first confirms the issue branch and checks the project instructions. They start the app from its root using the repository's documented package manager command. The Backstage standalone guide uses `yarn start` and describes the frontend and backend as separate processes. The terminal reports that configuration loaded and that plugins initialized. The developer opens the local portal, navigates to the catalog entity, and sees the owner field missing.

Next, the developer checks whether the backend returns the entity. They use the catalog page's network request and inspect the response, taking care not to save authorization headers. In this case the entity is present, and its owner reference is present in the response. That evidence makes ingestion less likely to be the defect. They inspect the component detail page code and find that the relevant field is not included in the display's requested entity data. They add the smallest code correction and reload the page.

The developer tests the entity again and verifies the owner is rendered. They also test a second entity with no owner to ensure the page handles the optional value without throwing. A focused package check or test runs using the scripts already defined by the project. They review the changed-file list to confirm the investigation did not modify a local configuration file or unrelated package manifest. The note for the pull request records the reproduction steps, the observed API value, the visible result after the fix, and the check that ran.

```text
1. Confirm branch and working tree.
2. Start the app using the repository's documented script.
3. Reproduce the ticket with a non-sensitive entity.
4. Compare the page, request response, and backend output.
5. Change one layer and repeat the same steps.
6. Run the focused check and review the diff.
```

If the backend fails during startup, capture the first meaningful error and check dependencies and configuration before interpreting the page. Repeated restarts with the same error add no evidence. For an integration failure, confirm the local profile and test credential scope. Do not disable authorization broadly.

:::predict A shared type change passes the edited package's local check, but full CI reports a missing property in a downstream plugin. What evidence should determine whether the contract or the consumer needs adjustment?
Trace the changed declaration, the downstream import, and the actual value contract. A local package check did not cover the consumer. If the property can be absent, handle that case at the consumer; if every valid producer must supply it, correct the shared contract and its producers. Avoid suppressing the error before resolving that distinction.
:::

:::warning Common pitfalls
- **Treating a demo install as production-like.** It uses demo content and an in-memory database. Validate production-specific behavior in an approved test environment.
- **Changing multiple layers at once.** Isolate the frontend, backend, descriptor, or configuration hypothesis and record each observation.
- **Trusting the rendered page alone.** Inspect the request and response when a value might originate from backend data.
- **Copying production credentials locally.** Use approved test credentials and keep secrets outside tracked files and logs.
- **Assuming successful startup means the feature works.** Exercise the exact route and data path from the ticket.
- **Committing machine-specific configuration.** Review the diff and remove local overrides before creating the change request.
:::

:::exam-lens Exam focus
- Select a local workflow that safely reproduces a development issue.
- Distinguish frontend behavior from backend or catalog data behavior using evidence.
- Explain why demo startup is suitable for evaluation but not a production deployment.
- Use a small, repeatable test case to check a proposed code correction.
:::

## Summary

- A local Backstage app gives developers a fast place to evaluate and reproduce changes.
- The frontend and backend run as distinct processes even when one command starts both.
- Use browser responses, backend output, and a small fixture to locate the failing layer.
- Demo data and in-memory storage do not establish production readiness.
- Keep credentials out of local tracked configuration and report artifacts.
- Re-run the exact scenario and a focused check after making a targeted correction.
