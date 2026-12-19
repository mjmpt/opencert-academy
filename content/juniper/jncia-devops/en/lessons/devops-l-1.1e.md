---
id: devops-l-1.1e
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-1.1]
lang: en
title: "Plan a DevOps cycle for Junos automation"
summary: "Connect request, development, review, deployment, and feedback in an operations workflow for network automation."
scenario: "An engineering team repeatedly changes a Junos automation job after incidents but has no reliable release or feedback cycle."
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

A regional IT team has a PyEZ job that updates descriptions on edge interfaces. When the job causes a mismatch, engineers make edits directly on the production runner and rerun it. Other operators cannot see which code changed or why. A change manager asks for a repeatable workflow that can accept improvements from incidents without introducing another unreviewed production error. You need to map the task to a simple DevOps cycle.

## What you need to know

### DevOps connects development and operations work

DevOps is a set of practices and tools that brings software development and operational delivery closer together. In network automation, this means the same group considers how a task is written, tested, deployed, monitored, and maintained. The goal is a workflow where code and configuration changes have clear ownership and produce usable operational feedback.

The exam objective asks about DevOps culture, practices, and tools in the context of Junos automation. Focus on the flow of work: requests become code or data changes; the changes are reviewed and tested; an approved version is deployed; operational results are measured; and feedback improves the next revision. A tool supports one or more steps, but the team still defines the controls and outcomes.

### Start with a clear operational request

An automation request should describe the intended outcome, target group, constraints, and verification. “Fix interface descriptions” is too broad. A useful request states which devices and interfaces are in scope, what description should be set, and how the team will verify the result. It also identifies an owner and the change window if the task affects production.

Clear inputs reduce interpretation differences between developers and operators. The request should be translated into data with explicit fields and an approved inventory. Validate that the selected devices belong to the target group. If an input is ambiguous, ask for a decision before generating configuration rather than inventing a default.

### Develop and test the automation

Development changes can include code, templates, inventory schema, or device-specific table definitions. Keep those changes versioned and review their diffs. Tests should cover normal and failure behavior: valid target, missing interface, permission denied, connection timeout, rejected candidate, and verification mismatch.

Different checks answer different questions. Syntax checks catch malformed code. Unit checks test logic. Fixture tests validate parsing against representative XML. Lab runs check a real device interaction. A plan run shows the proposed targets and changes. None of these alone proves that production state is correct. The full workflow uses multiple checks and verifies the device afterward.

### Release a reviewed version

The production job should run a known code revision and input data version. A reviewer should inspect both, because a correct script can target the wrong device when the inventory is wrong. The team should know who approves a production run and what failure states stop the job. Keep development activity separate from the production execution environment so an engineer cannot silently change the code during a run.

Junos permissions continue to apply when a library such as PyEZ performs the operation. Use an account with rights appropriate for the task. A report-only job should not use a configuration administrator account. If the automation needs configuration access, restrict it to the relevant operation and maintain access through the normal account lifecycle.

### Use operational feedback to improve the job

After a run, compare the observed state with the intended result. Record each device's status, errors, and verification. If the job repeatedly encounters a missing interface, update input validation or the workflow. If a timeout causes uncertainty, improve state readback before retries. If a new device family returns a different data shape, add a fixture and capability check.

Feedback should become a reviewed code or data change. Do not edit the production job informally during an incident and forget to preserve the fix. Record the incident, make the smallest correction, test it, and release a new version. That gives the team a path to learn from operations while preserving traceability.

| Cycle stage | Example network task | Result to check |
|---|---|---|
| Request | Define target interfaces and desired text | Scope and acceptance condition |
| Develop | Update the PyEZ logic or input schema | Reviewed code and data diff |
| Test | Run unit, fixture, lab, and plan checks | Expected behavior and failure handling |
| Release | Approve a specific version for a window | Version and approver recorded |
| Operate | Apply to targets and collect results | Per-device commit and verification |
| Improve | Review mismatches and incidents | New tested revision, not an untracked edit |

## How it works in practice

The change request includes a CSV or YAML list of devices, interfaces, and descriptions. The development branch adds schema validation and a plan output. Tests cover a valid interface, an absent interface, and duplicate targets. A lab device verifies that the candidate diff contains only the requested description.

Another engineer reviews the code and input sample. The release record points to the exact revision and approved inventory. During the window, the job first presents its plan. After approval, it applies the change, reads the active interface data back, and produces a per-device report. If one device times out after commit, that device is marked unknown until a fresh read confirms state.

After the window, the team reviews any exceptions. If an interface is missing because the inventory included a retired port, the team corrects the inventory validation rule and adds a test case. It does not patch the production copy without recording a version. The next release includes that tested improvement.

## Common pitfalls

- Treating DevOps as only a tool purchase. Define ownership, review, deployment, and feedback.
- Changing the production runner directly during an incident. Record and test a versioned correction.
- Reviewing code but not the device data that selects targets. Review both.
- Treating a lab pass as proof that production state is correct. Verify after deployment.
- Failing to feed recurring incidents into tests. Add a case for the observed failure.

## Exam focus

- Describe a DevOps workflow from request through deployment and feedback.
- Identify where automation tools and frameworks support that cycle.
- Explain why code, data, testing, approval, and operations need clear ownership.
- Recognize operational outcomes as input to future reviewed changes.

## Summary

- DevOps connects development and operations through a repeatable workflow.
- Clear requests define targets and verification before code is changed.
- Test code, data, parsing, lab behavior, and plans at appropriate levels.
- Deploy a reviewed revision with least-privilege device access.
- Use operational feedback to create tested revisions rather than untracked edits.
