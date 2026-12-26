---
id: cnpe-l-024
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-3.4
lang: en
title: Validate and operate provisioning automation
summary: Use validation modes, role boundaries, and execution evidence to operate self-service automation safely.
origin: ai-draft
sources:
- url: https://docs.ansible.com/ansible/latest/playbook_guide/playbooks_checkmode.html
  title: 'Validating tasks: check mode and diff mode'
  checked: '2026-12-13'
  expect:
  - In check mode, Ansible runs without making any changes on remote systems
  - Modules that do not support check mode report nothing and do nothing
- url: https://docs.ansible.com/ansible/latest/playbook_guide/playbooks_intro.html
  title: Ansible playbooks
  checked: '2026-12-13'
  expect:
  - Ansible playbooks
  - whether each task has made a change on each machine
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
A healthcare software platform offers teams a workflow to provision approved Linux build workers. A recent run reported success, but one worker missed a configuration update because its automation task relied on an unsupported simulation path. The operations lead needs a validation and evidence process that catches scope errors, exposes incomplete previews, and makes production runs auditable.
:::

## What you need to know

### Treat validation as several independent checks

Automation validation has multiple layers. Syntax checking finds malformed YAML and playbook parsing problems. Host listing shows which inventory members match the play. Check mode simulates tasks without making remote changes when the modules support it. Diff mode displays before and after details when the module supports diffs. These checks answer different questions. None alone proves authorization, correctness, or successful production behavior.

The Ansible playbook guide also documents options such as task listing and verbose execution. A platform pipeline can use these capabilities at different points: syntax and lint checks during code review, host scope checks before execution, and a protected production run after approval. Keep the output linked to the exact source revision and request. If the inventory or variable source changes between preview and execution, the old preview is no longer sufficient evidence for the operation.

Check mode is a simulation. Supported modules report changes they would make. Unsupported modules report nothing and do nothing in check mode. This means a quiet preview can indicate “no change needed,” “module does not support preview,” or “task was skipped.” Review the module documentation and task output to distinguish those cases. A playbook that branches on a value registered by an earlier task may not behave as expected, because the simulated task may not produce the same result as a normal task.

Diff mode adds detail, which helps reviewers understand a proposed file or configuration change. It can also reveal passwords, tokens, private keys, or sensitive application settings. Restrict access to pipeline logs and turn off diff for tasks that process confidential files. Redaction should be designed before an automation workflow is broadly available, because logs often outlive the immediate request.

### Bound the operational blast radius

Host patterns and inventory groups control where work runs. A request form should not let an ordinary requester turn a staging job into a production-wide task by altering an inventory expression. Keep targeting logic in platform-owned code, require approvals for sensitive groups, and show the resolved target set before execution. If a target is outside the expected count or environment, stop and investigate rather than relying on a successful syntax check.

Execution permissions should match the requested capability. A runner that provisions a build worker may need authority over a particular account or cluster, but it does not automatically need administrator access everywhere. Separate credentials by environment where practical. The workflow should obtain credentials at runtime from an approved secret store and avoid printing them. Role defaults are configuration convenience, not a secret store or an authorization boundary.

Failure handling also defines blast radius. Ansible reports task outcomes for each host and separates unreachable nodes from general failures. A platform service should preserve those distinctions. If one host fails midway, the other hosts may already be changed. The operator needs to know which tasks succeeded, which hosts were skipped, and whether a rerun is safe. Design tasks to converge on desired state and make external side effects explicit before adding automatic retry behavior.

### Make roles and approvals reviewable

Roles help make a platform capability recognizable. A role groups related tasks and supporting files so a reviewer can trace what a request will do. Keep task names specific, inputs documented, and defaults conservative. A role should not silently infer a production target from a loosely named variable. Use role argument validation or pipeline validation where available, and test invalid values as well as normal requests.

Review changes to the role separately from routine request data. A change to a request parameter might select an approved capacity tier; a change to the role can alter privilege use, package sources, or service restarts. These changes have different risk and should follow different review paths. Pin dependencies and source revisions so the same request does not resolve a different role implementation later without a controlled update.

### Choose the right evidence

| Check or record | Question it answers | What it cannot establish alone |
|---|---|---|
| Syntax check | Can Ansible parse the playbook? | Whether the target scope is appropriate |
| Host listing | Which inventory hosts match? | Whether the requested change is safe |
| Check mode | What supported tasks report they would change | Results for unsupported or dependent tasks |
| Diff mode | What supported file changes look like | Whether the change is authorized |
| Production task summary | What ran, changed, failed, or was unreachable | Whether the request had valid business approval |

The platform record should connect request identity, approver, source revision, target environment, runner identity, preview output, execution summary, and timestamps. These fields support incident response and audit. Store only needed accountability data, and apply retention and access controls to logs that can reveal infrastructure details.

## How it works in practice

Consider a workflow that provisions two staging build workers for a named team. The pipeline first validates the team identifier and capacity tier against a fixed allowlist. It then checks out a reviewed automation revision, uses a protected inventory, and executes validation commands before requesting an approval:

```sh
ansible-playbook --syntax-check workers.yml
ansible-playbook --list-hosts workers.yml
ansible-playbook --check workers.yml
```

The host list should contain exactly the expected staging workers. If it contains production nodes or an unexpected number of hosts, the pipeline should stop. A reviewer reads the preview and confirms that the selected role and variables match the request. If tasks depend on registered values, the reviewer treats the check-mode output as partial and uses a disposable test target to observe normal behavior.

After approval, the runner executes the normal playbook and stores the per-host result. The record should not reduce every outcome to one boolean. For example, two nodes may report changed, one may be unreachable, and one may complete with no change. That outcome signals partial completion. The operator can inspect the failed host, restore connectivity, and run again if the tasks are idempotent. A repeated run should converge without duplicating external operations.

For a task that writes a service configuration file, diff mode may be useful during a controlled preview. If that file contains a private endpoint credential, suppress the diff for that task. The workflow can still report that a change is expected without exposing the secret value. Restrict access to the full execution output and avoid placing secret variables in a command-line argument that may be recorded by the runner.

Test the workflow with at least four cases before publishing it: a valid staging request, an invalid team name, a target list that expands beyond the intended hosts, and a task failure on one worker. The valid case confirms the ordinary path. The invalid input verifies early rejection. The broad match checks the scope guard. The partial failure case demonstrates whether reports and retry instructions are useful. These tests exercise the service contract rather than merely confirming that one playbook parses.

Finally, define who owns the role, inventory, credentials, and approval policy. Route alerts for repeated failures to the platform team. Remove access to obsolete credentials when ownership changes. Review execution logs for sensitive output and unexpected target patterns. A self-service workflow remains operational software, so its dependencies, tests, and permission model need maintenance as the platform evolves.

### Worked diagnostic: a quiet preview can hide an unsupported task

A playbook's check-mode output reports no changes, but one task calls a module whose documentation says it does not support check mode. A later conditional also uses a value registered by that task. The preview is incomplete, not evidence that the worker already matches the request. Identify the unsupported task and dependent condition, then use a disposable representative target to observe normal behavior. Separately inspect the resolved host list and ensure the preview and execution share the same inventory and revision. If diff mode is enabled, verify that the output does not expose a credential or private configuration. Only after these checks should a reviewer use the preview as one input to approval; the normal run still needs per-host results and an explicit verification step.

```oca-lab
{
  "id": "cnpe-l-024-automation-validation",
  "type": "branch",
  "title": "Interpret validation evidence before execution",
  "prompt": "Separate preview limitations from target-scope errors.",
  "start": "preview",
  "nodes": {
    "preview": {
      "prompt": "Check mode reports no change for a task that uses an unsupported module, and a later condition reads a registered result. What does the preview establish?",
      "choices": [
        {"label": "The worker is already correct because check mode is clean.", "verdict": "avoid", "outcome": "Overstate simulation evidence", "explain": "Unsupported modules may do nothing in check mode, and a dependent condition may differ in a normal run. The report is incomplete."},
        {"label": "The preview is partial. Verify module support and the dependent behavior on a disposable representative target.", "next": "scope", "verdict": "best", "outcome": "Validate what the simulation cannot show", "explain": "Check mode is useful only within module support and task dependencies. A safe normal-run test supplies the missing evidence."}
      ]
    },
    "scope": {
      "prompt": "The staging request's host list now includes production workers. What should the reviewer do before considering the preview?",
      "choices": [
        {"label": "Stop execution, correct the platform-owned inventory or host pattern, and regenerate the preview against the reviewed revision and fixed target list.", "verdict": "best", "outcome": "Restore a bounded target scope", "explain": "A passing syntax check cannot make an unsafe host selection acceptable. Preview and execution must use the reviewed inputs."},
        {"label": "Proceed because the role variable still says `staging` and the playbook passed syntax validation.", "verdict": "avoid", "outcome": "Ignore the resolved target set", "explain": "The actual host list controls execution scope. A variable and successful parse do not override the production hosts selected by inventory."}
      ]
    }
  },
  "trademark": "Illustrative, simulated Ansible automation review exercise."
}
```

:::predict Check mode reports no changes, but the role contains an unsupported module and a conditional that depends on its registered result. Does this prove the worker is already configured?
No. The simulation cannot report behavior for that unsupported task, and the dependent condition may differ in a normal run. Review module support and test the complete behavior on a disposable target. Keep the target list and reviewed revision bound to the preview and execution, and protect any sensitive diff output.
:::

:::warning Common pitfalls
- **Treating a successful syntax check as operational validation.** Check scope, permissions, module support, and runtime behavior separately.
- **Reading an empty check-mode report as proof of no change.** Verify module support and any conditions that depend on registered values.
- **Sharing unrestricted diff logs.** Diff output can expose confidential configuration. Suppress sensitive diffs and restrict log access.
- **Approving a preview for a different revision or inventory.** Bind preview and execution to the same reviewed inputs.
- **Hiding partial failure behind a single job status.** Preserve per-host changed, failed, skipped, and unreachable outcomes.
- **Granting the runner broad administrative credentials.** Scope identities to the capability and environment they serve.
:::

:::exam-lens Exam focus
- Compare syntax, host-list, check-mode, and diff-mode validation.
- Recognize the limitations of simulations and unsupported modules.
- Select evidence that supports safe approval and post-run investigation.
- Explain how inventories, role ownership, and runner permissions constrain scope.
- Plan recovery for partial execution while considering idempotency.
:::

## Summary

- Validation methods provide different evidence and must be combined.
- Check mode does not exercise all tasks or reproduce every normal-run dependency.
- Host selection, execution identity, and approval policy bound the effect of automation.
- Per-host outcomes help operators handle partial failure and safe retries.
- Protect diffs and logs because they may reveal sensitive infrastructure details.
