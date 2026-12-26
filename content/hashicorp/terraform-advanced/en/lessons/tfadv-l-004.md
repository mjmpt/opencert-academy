---
id: tfadv-l-004
exam: terraform-advanced
exam_version: Terraform 1.6
objective_ids:
- terraform-advanced-1b
lang: en
title: Use plan options in operational workflows
summary: Interpret plan exit codes, machine-readable output, and scope controls in
  automation.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/terraform/cli/commands/plan
  title: terraform plan command reference
  checked: '2026-12-13'
  expect:
  - -detailed-exitcode
  - -json
- url: https://developer.hashicorp.com/terraform/cli/commands/show
  title: terraform show command reference
  checked: '2026-12-13'
  expect:
  - human-readable output from a state or plan file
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
A platform team runs Terraform plans for dozens of application repositories. The current automation treats every nonzero exit as a failure, so an ordinary plan containing changes pages an on-call engineer. Another pipeline parses terminal text and breaks when formatting changes. The team needs to distinguish an error from a valid plan with changes, while preserving a human review step for production.
:::

## What you need to know

### Exit status and change detection

By default, Terraform uses exit status zero when planning succeeds, whether it finds changes or not. With `-detailed-exitcode`, it returns a distinct status for a successful plan that contains changes, another for a successful plan with no changes, and a nonzero error status when planning fails. Automation can use this distinction to decide whether to create a review request or report a clean result.

The caller must interpret these statuses deliberately. A shell pipeline that treats any nonzero value as a generic failure will misclassify the changes-present status. Conversely, code that accepts every nonzero value as an expected change can conceal authentication failures or invalid configuration. Document the mapping in the job and test each branch with controlled examples before relying on it in production.

A change status is not approval. It only reports that Terraform calculated differences. The pipeline should publish a reviewable plan, identify its workspace and revision, and wait for an authorized decision. A no-change status also does not prove that the application is healthy. It only means Terraform found no actions for the evaluated configuration and context.

### Machine-readable output

The `-json` option emits machine-readable UI output for automation. It is useful when a system needs structured events rather than parsing terminal formatting. Consumers should handle the documented JSON message types and version information carefully. They should not assume that every line has a resource action or that output fields never evolve.

For many review systems, a saved plan rendered through `terraform show -json FILE` is more appropriate than streaming a plan's interactive UI output. The JSON representation can be processed to identify actions, but the result still needs interpretation. A custom policy checker should fail closed for unknown structures and should not remove the human approval control from a high-impact change solely because a parser found no forbidden action.

JSON does not make plan data safe to publish. Sensitive values may appear in plan representations even when terminal output redacts them. Store outputs in access-controlled systems, avoid writing them to public build logs, and remove temporary artifacts under the organization's retention policy. Restrict who can retrieve both the binary plan and any generated JSON.

### Scope controls and operational meaning

`-target=ADDRESS` limits planning to a selected object and dependencies. It can be useful for exceptional recovery when a configuration is very large or a previous operation left a difficult partial situation. It is a poor routine deployment boundary because omitted objects may still need changes. Repeated targeting often indicates that the configuration, module layout or state boundaries deserve redesign.

`-replace=ADDRESS` asks Terraform to plan replacement of the named object. Use it when an approved operational procedure requires recreation. The plan must still be inspected for data loss, downtime and dependent changes. An explicit replacement request does not override provider behavior, lifecycle configuration or dependency relationships.

The `-parallelism` option limits the number of concurrent operations during planning and applying. Reducing parallelism can help when provider APIs impose practical limits or when diagnosing ordering-sensitive behavior, but it does not change the desired configuration. Do not treat it as a substitute for provider rate-limit handling or correct dependencies.

Planning can be affected by external data, provider reads and variable values. When the result looks unexpected, confirm the exact revision, backend, workspace, provider lock selections, environment variables, variable files and credentials. Compare these inputs before blaming a particular plan option. Keep credentials outside command-line arguments and logs where possible.

| Option or output | What it helps with | Operational limit |
|---|---|---|
| `-detailed-exitcode` | Separates change and no-change results from errors | Caller must handle each status correctly |
| `-json` | Feeds structured events to automation | Consumers must handle format evolution and protect values |
| `-target` | Exceptional recovery of selected objects | May omit other intended configuration changes |
| `-replace` | Explicitly requests replacement of an address | Requires impact and dependency review |
| `-parallelism` | Limits concurrent operations | Does not repair missing dependencies or API constraints |

## How it works in practice

A CI job can distinguish a clean plan, a plan requiring review and a planning error. In shell, capture the status immediately and branch explicitly:

```sh
set +e
terraform plan -detailed-exitcode -var-file=prod.tfvars -out=prod.tfplan
status=$?
set -e
case "$status" in
  0) echo "No changes" ;;
  2) echo "Changes require review" ;;
  *) echo "Planning failed" >&2; exit "$status" ;;
esac
```

This pattern assumes the shell runner executes commands in the same shell and that the job's error behavior is understood. In a larger script, preserve Terraform's status without accidentally capturing the status of a logging command. The job should upload `prod.tfplan` only for the change path, render a review summary, and associate it with the source revision and target state context. Do not treat status 2 as permission to apply.

For structured inspection, a separate review step can use:

```sh
terraform show -json prod.tfplan > plan.json
```

The pipeline should write `plan.json` only to a protected workspace, parse the documented structure, and avoid echoing sensitive values. A policy check can flag destructive actions or unapproved public access. It should report which resource address and action triggered the rule, while keeping the full artifact restricted. A human reviewer still confirms the operational request and the target environment.

If a plan repeatedly returns API throttling errors, a team may test lower `-parallelism` in a controlled run. That setting controls concurrent graph operations, not the number of API requests made by every provider internally. Review provider documentation and error responses before deciding the throttle is fixed. Increasing the value to make a plan finish faster can increase pressure on an already constrained API.

When a recovery requires a narrow change, first understand why a full plan is unsuitable. If the team uses `-target`, record the selected address, dependencies, expected omitted actions and a follow-up full plan. The follow-up matters because targeted execution can leave configuration and state temporarily out of alignment. For routine releases, prefer a complete plan and explicit configuration boundaries.

:::predict A plan uses a targeting option and shows no changes for the rest of the application. The operator concludes the full configuration is healthy. Is that conclusion supported?
No. Targeting narrows the planning scope, so a quiet result says nothing conclusive about excluded resources. Use the targeted plan only for its documented operational need, inspect dependencies, and follow it with a full plan before treating the whole configuration as reconciled.
:::

:::warning Common pitfalls
- **Treating a changes-present exit code as an error.** Handle the documented statuses separately and preserve genuine error handling.
- **Treating the changes-present status as approval.** Route the plan through the normal review and authorization process.
- **Parsing terminal text for durable automation.** Use documented JSON output and make the parser resilient to format version changes.
- **Publishing JSON because values look redacted in terminal output.** Protect machine-readable files because sensitive values can be represented there.
- **Using targeting as a permanent deployment design.** Use it only for exceptional recovery and follow with a complete plan.
- **Raising parallelism to cure throttling.** Diagnose provider and API limits before changing concurrency.
:::

:::exam-lens Exam focus
- Explain how `-detailed-exitcode` distinguishes changes, no changes and errors.
- Select JSON output when automation needs structured plan data, and recognize its sensitivity.
- Identify targeting as an exceptional scope control with incomplete-plan risk.
- Use replacement and parallelism options only for the operational purpose they address.
- Preserve a human decision between detecting a plan and applying its changes.
:::

## Summary

- Exit statuses can let automation separate a valid change from a clean plan and a failure.
- Structured output supports tooling, but it needs careful version handling and access controls.
- Targeting narrows scope and can leave unrelated changes unapplied.
- Explicit replacement and concurrency options do not remove impact review.
- A detected change still needs an approved plan and a controlled apply path.
