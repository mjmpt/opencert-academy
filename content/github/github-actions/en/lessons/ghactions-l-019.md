---
id: ghactions-l-019
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-consume-7
lang: en
title: Pause a workflow without losing its definition
summary: Disable a workflow to stop new triggers while retaining its repository file and history.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/disable-and-enable-workflows
  title: Disabling and enabling a workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - stop a workflow from being triggered
  - doesn't cancel its existing runs
- url: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/manually-run-a-workflow
  title: Manually running a workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - workflow_dispatch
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
A regional retailer discovers that its nightly inventory workflow is sending duplicate updates to a supplier after an API change. The workflow file also contains the approved recovery procedure, and the team expects to restore automation after the supplier confirms its fix. The incident lead needs to stop future triggers today while preserving the definition for review and later reactivation.
:::

## What you need to know

### A workflow has a definition and an enabled state

A workflow definition is a YAML file stored in the repository under `.github/workflows`. It names events, jobs, permissions, and steps. Disabling a workflow changes whether GitHub will trigger that workflow. It does not remove the YAML file from the branch. This makes disabling useful during an incident when the team expects to resume the same automation after correcting a dependency or validating an external service.

GitHub provides controls in the Actions UI, REST API, and GitHub CLI to disable or re-enable a workflow. In the UI, an operator opens the repository's Actions tab, selects the workflow in the left sidebar, opens its options menu, and chooses Disable workflow. The command-line form is `gh workflow disable WORKFLOW`, where the value can be the workflow name, numeric ID, or file name. If no workflow is specified, the CLI offers a selection menu.

Disabling is operational control, not a content change. The YAML remains available to inspect, and the repository history still shows who changed its definition and when. A workflow file can therefore remain under normal code review and version control while a repository administrator temporarily suspends execution. A later re-enable restores triggering without reconstructing the file from an old commit.

### Existing runs are a separate concern

Disabling a workflow does not cancel runs that already started. A running job can continue and may still call external systems. The incident lead must inspect the run list and decide whether any active run should be cancelled separately. GitHub also prevents rerunning an existing run or one of its jobs while the workflow remains disabled. Enable the workflow first if a rerun is required.

These details matter when the cause is an incorrect deployment or a noisy integration. Turning off future triggers reduces additional work, but it does not roll back an API call already made and does not guarantee that in-progress jobs have stopped. Treat the response as a sequence: disable the source of new runs, inspect existing runs, cancel specific runs if appropriate, and verify downstream state with the service owner.

### Disabling and deleting have different consequences

Deleting a workflow means removing the file from the repository. That is a source change, normally reviewed and committed like other code. Once the file is absent from the active branch, the workflow definition is no longer available there to inspect or simply enable. It may still exist in repository history, but restoring it requires a source change such as reintroducing the file.

Disabling preserves the definition and its current branch location. It is the better operational choice when the team expects a temporary pause. Deletion can make sense when the automation is retired and owners have confirmed that no process depends on it. It is not a faster version of disabling because it changes the repository contents and may complicate audit or recovery.

| Decision | Disable workflow | Delete workflow file |
|---|---|---|
| Stops future triggers | Yes | Yes, because the definition is absent |
| Keeps the file in the current branch | Yes | No |
| Re-enable without restoring source | Yes | No |
| Stops an already running job automatically | No | Do not assume so; inspect run status |
| Typical use | Temporary incident pause | Retire obsolete automation |

### Triggers and schedules need follow-up

A workflow can respond to push, pull request, schedule, manual, or other configured events. Disabling the workflow stops it from being triggered. Scheduled workflows have a related behavior: GitHub may disable schedules automatically in specific cases, including public fork defaults and long periods without repository activity. Administrators should check current workflow status rather than infer it only from the YAML `on` block.

If the team needs a controlled test after remediation, confirm that the workflow supports `workflow_dispatch` and that the caller has the required access. Manual execution is not a replacement for enabling a disabled workflow: GitHub requires the workflow to be enabled before reruns, and the workflow must be available to run. Use the interface or CLI to re-enable it, then use an intentional manual run if that is the approved validation path.

## How it works in practice

The retailer's incident lead identifies `supplier-sync.yml` from the failing run. Before changing state, the lead records the run URL, trigger type, commit, and supplier response code in the incident ticket. The lead opens Actions, selects the named workflow, and disables it. The next scheduled occurrence should not create a new run, but the lead does not assume this stopped an execution already in progress.

The on-call engineer checks the workflow run list for queued or in-progress jobs. If a job is still running, the engineer evaluates its step and external side effects. The engineer cancels only runs whose remaining steps could repeat the faulty update. The supplier's API owner confirms the duplicate update behavior has stopped, and the repository owner reviews the workflow change needed to make retries safe.

For a CLI-based response, first inspect the available workflow names and identifiers with `gh workflow list`. Then disable the exact workflow using a stable identifier:

```sh
gh workflow disable supplier-sync.yml
gh workflow list
```

The second command is a status check, not proof by itself that no run remains active. Open the run details and inspect their status. When the fix has passed review and the integration owner has cleared a controlled test, re-enable the workflow:

```sh
gh workflow enable supplier-sync.yml
```

If the workflow includes `workflow_dispatch`, an authorized operator can start a deliberate validation run from the UI or with `gh workflow run supplier-sync.yml`. Record the commit and inputs used. Watch the run through completion, confirm the supplier received one update, and then check that the next normal scheduled trigger behaves as expected.

### Incident handoff record

The ticket should state which workflow was disabled, who made the change, why new triggers were unsafe, and what condition permits re-enabling. Include active-run decisions separately. This avoids an ambiguous handoff where one team assumes the workflow is stopped while another sees a job still publishing data.

### Worked diagnostic: separate disabling from cancelling

Disabling supplier-sync.yml prevents new triggers but does not by itself prove that an already queued or running job stopped. During the incident, record the workflow, run, commit, and supplier response before changing state. Then inspect the run list for active jobs and consider their remaining side effects. Cancel only runs whose remaining steps could repeat the faulty update. Keep this decision separate from the workflow definition, which remains available for review and later recovery.

Re-enabling also needs a controlled condition. The supplier owner should confirm the duplicate update behavior is addressed, and the workflow change should pass review before the team schedules a deliberate validation. If workflow_dispatch is available and the operator is authorized, record the commit and inputs, watch the run through completion, and verify one update. A disabled state is not itself evidence that a running request was undone.

:::predict Evidence: supplier-sync.yml is disabled after duplicate updates, but the run list still shows one in-progress job at the supplier update step. Does disabling the workflow confirm that this update stopped, and what should the incident lead do?
No. Disabling prevents new triggers but does not establish that an active run stopped. Inspect the job's remaining steps and external side effects, then cancel it if continuing could repeat the update. Record the active-run decision separately and do not re-enable until the supplier fix and controlled recovery conditions are confirmed.
:::

:::warning Common pitfalls
- **Assuming disable cancels running work.** Inspect run status and cancel specific runs when their remaining steps are unsafe.
- **Deleting a file to pause a short incident.** Use the workflow control when preserving the definition and easy recovery matter.
- **Trying to rerun while disabled.** Re-enable the workflow before rerunning a run or job.
- **Treating a missing scheduled run as proof of disablement.** Check workflow status because schedules can be disabled automatically in documented cases.
- **Re-enabling without a validation owner.** Agree on the recovery condition and monitor the first run with the external service owner.
:::

:::exam-lens Exam focus
- Distinguish a workflow's enabled state from the presence of its YAML definition.
- Choose disabling for a temporary pause where later reactivation is expected.
- Remember that existing runs are not cancelled by disabling.
- Know that reruns require enabling the workflow first.
- Identify UI, REST API, and GitHub CLI as supported management paths.
:::

## Summary

- Disabling prevents new workflow triggers while preserving the repository file.
- Deleting removes the file from the current branch and requires a source change to restore it.
- A workflow that is disabled can still have existing runs requiring separate action.
- Enable the workflow before attempting to rerun one of its runs or jobs.
- Record the pause reason, active-run decision, and re-enable condition in the incident ticket.
