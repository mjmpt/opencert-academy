---
id: devops-l-1.1c
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-1.1]
lang: en
title: "Use version control and review for network automation"
summary: "Keep automation code, data, and change evidence traceable through review and controlled release."
scenario: "An engineer needs to update a shared PyEZ script after a failed network change, while another engineer is preparing a production run."
origin: ai-draft
sources:
  - url: https://networking-training.hpe.com/content/user_activity_info.aspx?id=14321
    title: "Automation and DevOps, Associate certification overview"
    checked: 2026-12-19
    expect: ["DevOps culture, practices, and tools", "Automation frameworks"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-client-configuring.html
    title: "Set Up Junos PyEZ Managed Nodes"
    checked: 2026-12-19
    expect: ["user account access privileges are enforced", "Junos PyEZ"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

An engineer finds that a shared PyEZ job applied a description to the wrong interface because an inventory value was copied from an old spreadsheet. A second engineer is scheduled to run a production change using the same repository. The team needs to correct the script, understand what version was used, and prevent an unreviewed edit from changing the next production run. This is a workflow and collaboration problem as much as a Python problem.

## What you need to know

### Version control records change history

Version control stores successive revisions of files and makes changes reviewable. For network automation, the repository may contain Python code, YAML inventory examples, templates, validation rules, and documentation. A revision history helps the team answer which code was run, what changed between runs, and who proposed the change. It also makes it possible to review a modification before it reaches a production job.

The repository should not become a storage location for secrets. Do not commit passwords, private keys, tokens, or production configuration backups that include sensitive values. Use placeholders in examples and retrieve credentials through approved runtime mechanisms. Review repository access because anyone who can modify a production job may be able to influence device configuration.

### Separate development from execution

A reliable workflow separates editing code, reviewing it, testing it, and executing it against production. An engineer can make a change in a separate branch or working copy, run syntax and unit checks, and ask another person to inspect the diff. The approved revision can then be tagged or otherwise identified when a production run occurs. The run record should point to the exact code revision and input data used.

This process does not guarantee correctness. A review can miss an error, and a test can omit a relevant device case. However, the process makes assumptions visible and reduces accidental changes. For a network automation job, a reviewer should inspect both code and data because a correct script can still target the wrong device when the inventory is wrong.

### Test failure cases before production

Tests should cover normal and abnormal behavior. A unit test can verify that the script rejects a missing interface name or duplicate device. A fixture test can check XML parsing without connecting to a router. A lab test can check that the client connects and reads expected facts. A controlled pilot can verify the exact candidate diff on a real Junos device. Each test answers a different question.

Do not treat a successful syntax check as proof that a device change is safe. Syntax confirms that code can be parsed. Unit checks validate selected logic. Lab checks validate interaction in a limited environment. A production change still requires target validation, authorization, a plan, and verification. Keep the distinctions clear when reporting readiness.

| Check | What it can show | What it cannot prove alone |
|---|---|---|
| Syntax check | Python file parses | Device session or operation works |
| Unit test | Selected code paths behave as expected | All device and release variants behave alike |
| Fixture test | Parser handles saved XML examples | Live device returns the same shape |
| Lab test | Client interacts with a controlled device | Production inventory and change scope are correct |
| Peer review | Another person inspected logic and data | The reviewed code has no defects |
| Post-change readback | Requested state is present on a target | Every other unreported target was changed |

### Connect code changes to device permissions

The identity used by a script can affect every device in its inventory. Junos user account access privileges are enforced when PyEZ operates on the device. Therefore, a code review should consider the permissions needed by the task, not only whether the Python code appears reasonable. A report-only job should use read permissions. A configuration job should have only the specific rights required for the planned hierarchy where the platform's permissions allow that restriction.

If the automation account is shared by multiple jobs, an error in one job can affect the others. Separate identities by purpose where practical, and make credential ownership and rotation clear. Ensure logs identify the job and target without disclosing secrets. When an engineer leaves the team, review repository membership, job permissions, and device accounts together.

## How it works in practice

For the wrong-interface incident, first freeze the affected job definition so no further production run uses the uncertain revision. Identify the exact code revision and inventory file from the run record. Compare the intended and actual target. Then prepare a correction that validates interface names against collected device facts before generating a candidate change.

The engineer adds test cases for a valid interface, an absent interface, a duplicate inventory entry, and an empty string. A second engineer reviews the code and the data schema. The change is exercised against a lab device, where the generated diff is checked manually. The production job references the reviewed code revision and a reviewed inventory version. It runs in plan mode first, then proceeds after approval.

After execution, the job reads back the interface description and records status per device. The team attaches the run record to the change ticket. If the result differs from the expected value, the owner halts follow-on changes and investigates. The test record and code review do not replace this runtime verification; they reduce the number of avoidable errors before the change starts.

For recurring work, assign ownership for dependencies, job definitions, repository access, and run evidence. Set a process for reviewing changes when the Junos release or PyEZ version changes. Use code review to identify assumptions that need retesting, such as a changed RPC response or new interface naming pattern. Do not assume a script is permanently safe because it passed once.

## Common pitfalls

- Editing the production copy directly while another operator is preparing a run. Identify and review revisions.
- Committing credentials with code or inventory. Keep secrets in an approved credential system.
- Treating a syntax check as proof of device behavior. Use multiple test levels and live verification.
- Reviewing only code and ignoring the inventory that selects targets. Review both.
- Assuming review makes a broad device account harmless. Check Junos permissions and limit access.

## Exam focus

- Relate version control and review to repeatable automation practices.
- Distinguish syntax, unit, fixture, lab, peer, and post-change checks.
- Recognize that inventory data is part of the change and needs review.
- Explain that Junos permissions remain enforced for PyEZ actions.

## Summary

- Version history identifies the code and data used for a run.
- Keep code changes, review, tests, and production execution as visible stages.
- Test failure cases as well as successful workflows.
- Review target inventory alongside automation logic.
- Use least privilege and verify the actual device state after execution.
