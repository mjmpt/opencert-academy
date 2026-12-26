---
id: devops-l-4.1f
exam: jncia-devops
exam_version: "Junos 24.2, Python 3.8.10, PyEZ 2.6.3"
objective_ids: [devops-4.1]
lang: en
title: "Load and review configuration with the PyEZ Config utility"
summary: "Choose configuration formats, manage the candidate diff, and commit only the reviewed Junos change."
scenario: "An engineer needs to load a small interface configuration snippet through PyEZ and verify that no other hierarchy changes."
origin: ai-draft
sources:
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/task/junos-pyez-program-configuration-data-loading.html
    title: "Use Junos PyEZ Config Utility to Configure Junos Devices"
    checked: 2026-12-19
    expect: ["configuration data as strings, files, XML objects", "Jinja2 Template objects"]
  - url: https://www.juniper.net/documentation/us/en/software/junos-pyez/junos-pyez-developer/topics/concept/junos-pyez-configuration-process-and-data-formats.html
    title: "Use Junos PyEZ to Configure Junos Devices"
    checked: 2026-12-19
    expect: ["structured configuration changes", "unstructured configuration changes"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A provider is standardizing a description and protocol family on three Junos interfaces. An engineer has prepared the configuration as a text file and plans to load it through PyEZ. Before the operation reaches production, the team must decide how the data format will be identified, how candidate changes will be inspected, and how the job will avoid committing an unrelated change left by another workflow.
:::

## What you need to know

### The Config utility loads configuration data

Junos PyEZ provides a Config utility for loading configuration data onto a Junos device. Supported input can be supplied as strings, files, XML objects, or Jinja2 template objects. The configuration data can use formats such as ASCII text, Junos XML elements, Junos `set` commands, and JSON. The client must give the load method enough information to interpret the input. A file extension can indicate the format; otherwise, the code may need an explicit `format` parameter.

The format controls how the text is parsed, not the scope of the operation. A JSON snippet can be broad or narrow. A text file can contain one setting or a large hierarchy. Always inspect the content and the candidate diff, regardless of format. Do not assume a small file is safe simply because it contains few lines; one line can replace or disable a critical feature.

### Structured and unstructured changes have different scope

PyEZ supports structured configuration through Tables and Views and unstructured configuration through the Config utility. A Table can define a limited resource and constrain which statements an application can configure. The Config utility can load broader data in supported formats. Structured resources can make it easier for an application to work with a narrow model, while general configuration loading offers flexibility.

Choose the method based on the change. If the task manages a bounded resource and the Table schema captures that resource, a structured method can reduce accidental scope. If the task must load a reviewed snippet or template, the Config utility may be appropriate. In either case, permissions, change approval, and verification still apply.

| Method | Scope control | Review focus |
|---|---|---|
| PyEZ Table and View | Defined resource statements | Verify the Table scope and field mappings |
| PyEZ Config utility | Configuration data supplied to the load method | Inspect the entire input format and candidate diff |
| Direct CLI configuration | Operator-entered candidate statements | Confirm the target hierarchy and commit process |
| Template rendered through Config | Generated data based on template variables | Validate variables, rendered output, and candidate diff |

### Candidate configuration separates preparation from application

Loading configuration prepares a candidate change. The candidate can be compared with the active configuration before commit. Review the diff against the approved request. If the diff includes unrelated statements, stop and correct or discard the candidate. A successful load call means the data was loaded into the candidate; it does not prove that the correct state was committed.

The candidate may include changes from a previous operation or an operator session, depending on how the workflow and configuration mode are managed. Use a predictable session and locking strategy. Check for an existing lock or unexpected candidate state. Do not commit a diff simply because the current script created one line; the candidate diff is the actual set of pending changes on the device.

### Commit and verify with clear status

After the candidate is approved and validated, commit through the authorized process. If the commit fails, report the failure and preserve the device response. If the client times out after submitting the commit, the outcome may be unknown. Reconnect and inspect active configuration before retrying. After a successful commit, read back the changed values and compare them with the desired state.

The result should distinguish `no change needed`, `loaded`, `committed`, `verified`, and `unknown`. A job should not label a device verified after merely loading a candidate. Record the device, requested hierarchy, diff, commit result, and verification outcome. Keep credentials and unrelated configuration out of the report.

## How it works in practice

For a lab review, compare the proposed edit with the candidate diff. This example shows an input file and illustrative output for an interface with an existing description.

```text
set interfaces ge-0/0/8 description "Warehouse uplink"
```

```diff
[edit interfaces ge-0/0/8]
- description "Old warehouse circuit";
+ description "Warehouse uplink";
```

The removal and addition describe a single replacement. If the diff also removes a protocol family, stop before committing. Identify whether the extra change came from the input, the load operation, or an earlier edit in the candidate. Confirm who owns pending changes before discarding anything.

The change file contains only the intended interface hierarchy. The PyEZ job opens the device, loads the file with the correct format, and retrieves the candidate difference. The operator or approval workflow compares each line with the ticket. If the diff includes an unrelated route policy, the job stops before commit and the candidate is corrected or discarded.

After approval, the job commits and reads the interface configuration back through an appropriate RPC or Table. It confirms the description and protocol family values. A device is marked verified only when both values match. If the session drops after commit, a fresh read determines whether the operation completed before the job retries.

For three targets, the job records a result per device. A syntax or load error on one target should not be hidden because the other two committed. The final change record identifies the exact input file version, candidate diff, commit outcome, and post-change observation. The report excludes passwords and full configuration snapshots.

If the approved value is already active, the job can report `no change needed` and avoid an unnecessary commit. If the candidate includes the intended value plus a stale change from an earlier session, the job should not proceed until it understands why that state is present. If a device fails validation, preserve the error and keep it separate from transport failures. These statuses help the change owner decide whether to correct input, resolve a session conflict, or reschedule the target.

Configuration format can affect how the load operation interprets input. Juniper documents ASCII text, Junos XML, `set` commands, and JSON. XML configuration data uses the top-level `<configuration>` element. A file with an unknown extension may require a format parameter. Test the chosen format on a lab target and compare the resulting candidate with the source file. Do not mix formats in one file unless the client explicitly supports that structure.

The operator should make the commit policy explicit. A read-only preparation job can generate and retain the diff without committing. A production workflow can separate plan and apply stages so an approver sees the exact target and candidate. The apply stage should consume the same input revision that was reviewed. If inputs or template variables change after approval, regenerate and review the plan before applying it.

:::warning Common pitfalls
- Assuming a file extension always identifies its format correctly. Confirm the format or set it explicitly.
- Treating a successful load as a successful commit. Inspect the candidate and verify active state.
- Assuming a narrow input file means a narrow candidate diff. Review the full candidate change.
- Committing while an unexpected candidate or lock exists. Inspect session state first.
- Treating an uncertain commit timeout as a definite failure. Read active state before retrying.
:::

:::exam-lens Exam focus
- Identify data sources and formats accepted by the PyEZ Config utility.
- Compare structured Tables and Views with broader Config utility loads.
- Explain why the candidate diff is reviewed before a commit.
- Distinguish load, commit, and post-change verification outcomes.
:::

### Case review: resolve competing explanations

A reviewed file contains one interface statement for branch-02. The candidate diff also removes an unrelated routing policy. The load succeeded, so a teammate suggests committing and repairing the policy later. The complete candidate diff is the relevant evidence: it exceeds approved scope. Stop and identify the owner and origin of the pending policy change. Do not discard it without coordination because another approved session may have staged it. A competing explanation is that format selection caused the removal. Compare input bytes, selected format, candidate state before load, and the current diff. If the line existed before loading, resolve stale candidate state or lock with its owner. If it appeared after load, reproduce on a lab target using the same format and inspect parsing. Obtain a candidate containing only the approved change, review it, commit through the authorized process, then read back the active interface value. A successful load proves candidate preparation, not safe scope or correct active state.

:::predict A one-line interface file loads, but the candidate diff removes an unrelated routing policy. Should the operator commit?
No. Identify who owns the pending policy change and whether it predates the load. Coordinate cleanup or reload so the complete diff matches the approved request before commit.
:::

## Summary

- PyEZ Config can load strings, files, XML objects, and Jinja2 templates in supported formats.
- Format selection affects parsing; content and candidate diff determine scope.
- Tables and Views can constrain structured resource changes, while Config loads broader data.
- Review candidate state before commit and verify active state afterward.
- Read device state before retrying a commit with an uncertain result.
