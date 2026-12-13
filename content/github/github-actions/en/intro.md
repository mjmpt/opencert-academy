---
exam: github-actions
lang: en
level: Associate
summary: Build, troubleshoot and secure GitHub Actions workflows and reusable actions across repositories.
audience: Administrators and developers preparing for GitHub Actions Certification who can read YAML and review
  repository changes.
goal: Trace a run from its trigger to its artifacts and choose controls that protect shared runners, credentials
  and releases.
topics:
- Events, workflow syntax, jobs and reusable workflows
- Run logs, artifacts and troubleshooting
- Action metadata, inputs, outputs and versioning
- Organization policies and runner management
- Token permissions, supply chain controls and workflow efficiency
origin: ai-draft
status: draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
  title: Events that trigger workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Workflow triggers are events that cause a workflow to run
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows
  title: Reuse workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Learn how to avoid duplication when creating a workflow by reusing existing workflows
---

A release workflow passes in one repository and fails in another. Both use the same action. Start with the triggering event, compare the inputs and token permissions, and inspect the runner logs to locate the first failure.

You will write workflows, diagnose missed or failed runs and decide when to package repeated steps as an action. The course also covers shared runner administration, organization policies, build artifacts and release controls. Use a test repository with limited permissions to check a change before rolling it out across teams.
