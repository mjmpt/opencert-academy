---
id: cisa-l-4A3
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-4A3]
title: "Control scheduled jobs and automated production work"
summary: "An insurer's nightly settlement job sometimes misses a partner file. Staff rerun the process manually, but no one can show whether duplicate transactions were created or who approved the rerun."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Job Scheduling and Production Process Automation", "Evaluate whether IT operations and maintenance practices support the organization's objectives"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["System and Information Integrity", "Audit and Accountability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---
:::brief Operating scenario
An insurer's nightly settlement job sometimes misses a partner file. Staff rerun the process manually, but no one can show whether duplicate transactions were created or who approved the rerun.
:::


## Automated jobs are production processes

Scheduled jobs move, transform, reconcile, and report data without a person initiating each step. Automation can improve consistency and scale, but a failed job can delay or corrupt business processing. The organization should know what each critical job does, what it depends on, who owns it, and how failures are handled.

The insurer's settlement job sometimes misses a partner file. Staff rerun it manually, but cannot show whether duplicates were created. The audit should trace the job from schedule through input receipt, execution, output, reconciliation, and exception resolution. A scheduler status of “complete” does not prove that the correct business result was produced.

:::brief A rerun processes yesterday's file twice
The first run timed out after writing part of the output. An operator restarted the job from the beginning. The system accepted duplicate records because the process did not check whether earlier steps committed. The control design should define restart points, transaction handling, and reconciliation so recovery does not repeat completed work.
:::

## Maintain a job inventory and schedule

Identify important jobs, owners, purpose, input, output, dependencies, frequency, and criticality. The inventory should include automated tasks managed by applications, operating systems, workflow tools, cloud platforms, and vendors. Hidden scripts or user-built automations can be missed if ownership is unclear.

Schedules should account for dependencies and processing windows. A settlement job may depend on file receipt, database availability, and a downstream reconciliation. If a partner file arrives late, the scheduler should alert an owner or use an approved contingency. The audit should inspect how timing is set and whether overlapping jobs create resource contention or inconsistent data.

Compare documented schedules with system configuration. Look for disabled jobs, obsolete tasks, duplicate schedules, and undocumented changes. Confirm that job owners can explain the business purpose and output. A job that has no owner may continue to run long after the related process changes.

## Control access and change to automation

Job definitions, scripts, schedules, credentials, and output destinations are sensitive configuration. Restrict who can create, modify, approve, and execute production jobs. Changes should be tested and recorded. Shared operator accounts make it difficult to identify who changed or reran a job.

Segregate development and production where practical. Developers should not silently alter a production job to resolve an incident. Emergency changes need an approved path and retrospective review. Confirm that release records identify the exact script or configuration deployed.

Service credentials should be protected and scoped to the job's needs. Review who can retrieve or rotate them. If a job runs under a broad administrator identity, determine whether narrower permissions are possible and whether activity is attributable.

| Job control | Audit question | Evidence |
| --- | --- | --- |
| Schedule | Does timing reflect dependencies and business windows? | Scheduler configuration, run history, dependency map |
| Input | Is the expected file or data complete and valid? | Receipt record, validation, source totals |
| Execution | Can runs be identified and controlled? | Job logs, operator identity, change history |
| Failure | Are errors detected and assigned? | Alerts, incident tickets, retry rules |
| Rerun | Can processing resume without duplicate or missing results? | Restart procedure, idempotency checks, reconciliation |
| Output | Does the result reach the right destination and reconcile? | Output records, totals, downstream confirmation |

## Monitor completion and business outcome

Monitoring should capture start, completion, duration, status, relevant counts, and exceptions. A job can finish with warnings or partial output. Thresholds should reflect business impact. If a payment file is missing, the system may need an immediate alert. A low-priority report can follow a different escalation path.

The owner should review exceptions and document disposition. Check whether alerts reach a staffed channel and whether repeated failures are analyzed. If operators clear warnings to complete the queue, determine whether the underlying issue is investigated and whether records are reconciled.

Reconcile outputs to source and downstream records when integrity matters. A successful process return code may show only that the program ran. It does not show that the partner received a complete settlement file or that downstream totals match.

## Design safe restart and recovery

Restart procedures should define where processing resumes and how partial work is handled. The organization may use transaction controls, checkpoints, duplicate detection, or reconciliation. The chosen design should match the system and data. A manual rerun without evidence can create duplicate, missing, or out-of-sequence transactions.

Test failure scenarios. Simulate an unavailable input, full storage, interrupted connection, invalid record, and partial completion where feasible. Check whether the job stops safely, alerts the owner, retains a clear state, and can resume. A successful normal run does not test recovery behavior.

For vendor-managed jobs, establish what logs and evidence are available. Confirm responsibilities for rerun approval, customer notification, and reconciliation. The organization should not rely on an opaque provider process for a critical transaction without oversight.

## Work through the settlement failure

The auditor selects several failed and rerun nights. It compares partner receipt timestamps, scheduler logs, input counts, output totals, operator actions, and downstream reconciliation. One rerun began after partial output was written. The team checks whether duplicate detection exists and who approved the restart.

If the process does not preserve a checkpoint, the organization needs a controlled recovery method. The auditor can report the risk of duplicate or missing settlement records and recommend approved restart criteria, alert ownership, and end-to-end reconciliation. Follow-up should test a failure and confirm that the process resumes without corrupting results.

## Review repeat failures and exceptions

Repeated job failures can indicate a dependency problem, insufficient capacity, poor scheduling, or a weak recovery design. Compare incidents over time, identify jobs with repeated reruns, and check whether corrective actions were completed. A temporary workaround can keep processing moving while preserving risk. The owner should set a time limit and verify the underlying defect rather than allowing emergency handling to become the normal path.

## What this objective tests

Look for job ownership, controlled schedules and changes, complete input, monitored execution, safe restart, and reconciled output. A job marked successful is not persuasive when the business result has not been verified.

:::exam-lens Follow the job from input to reconciled output
Choose the action that checks dependencies, permissions, failures, reruns, and downstream results. Automation needs operational ownership and evidence just like a manual process.
:::
