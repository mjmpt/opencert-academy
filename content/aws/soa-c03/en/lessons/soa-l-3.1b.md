---
id: soa-l-3.1b
exam: soa-c03
exam_version: "exam guide revision history lists 1.0 (2025-09-30), 1.1 (2026-06-01), 1.2 (2026-10-29)"
objective_ids: [soa-3.1]
lang: en
title: "Maintaining instances with Parameter Store and Patch Manager"
summary: "Parameter Store for configuration and secrets references, and Patch Manager baselines and maintenance windows that keep managed instances patched."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-parameter-store.html
    title: "AWS Systems Manager Parameter Store"
    checked: 2026-12-08
    expect: ["parameter", "securestring"]
  - url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-patch.html
    title: "AWS Systems Manager Patch Manager"
    checked: 2026-12-08
    expect: ["patch baseline", "maintenance window", "patch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A quarterly security review finds that 31 Linux servers in the reporting fleet are three patch levels behind, and two servers still use a database password written into a configuration file. Nobody owns the patch schedule, and the password was copied into a wiki page. The change ticket asks for two things: a patch process that runs in a fixed window, approved by the operations team, and a place to store configuration values and secrets so that applications read them at start-up instead of carrying copies.
:::

## What you need to know

### Parameter Store

AWS Systems Manager **Parameter Store** is a store for configuration values, organised as named **parameters**. A parameter has a name that looks like a path, such as `/reporting/prod/db/host`, a type and a value. Applications, Systems Manager documents and CloudFormation templates can read a parameter by name, so the value lives in one place and changes without a code change.

Parameter Store has three types. **String** holds plain text. **StringList** holds comma-separated values. **SecureString** holds a value that is encrypted with an AWS KMS key. The documentation recommends SecureString for values that require encryption, such as service endpoints and account identifiers, and the same reasoning applies to passwords. A SecureString is encrypted at rest, and access is controlled by IAM. Plain text in a configuration file is not.

Parameter Store is not a complete secret manager. Automatic rotation of database credentials is a feature of AWS Secrets Manager. For this lesson's case, a SecureString parameter stores the password, the instance role can read it, and the application reads it at start-up.

### Patch Manager and patch baselines

AWS Systems Manager **Patch Manager** scans and installs patches on managed instances. Its central object is the **patch baseline**. A baseline defines which patches are approved for an operating system, by classification (such as security updates), severity and an approval delay. Patches that match the baseline are approved. Patches that do not match are not installed by the baseline, even if they are available.

A baseline can have approval rules and exceptions. For example, approve critical and important security updates after seven days, and approve other updates after 30 days. Exceptions let you approve or reject specific patches. Keep the baseline in version control, because it is a security decision.

### Maintenance windows

A **maintenance window** is a scheduled period in which Systems Manager runs tasks, such as patch installs, on a set of targets. Targets are chosen by tags. The window has a schedule, a duration and a cutoff, which stops new tasks from starting near the end of the window. Patch Manager uses the window to install patches, and the operations team can review the window before it runs.

Separate the scan from the install if the business needs it. A scan can run often, to report compliance. The install runs in a window agreed with the application owners. Compliance reporting shows which instances are missing approved patches, so the security review can track progress.

### Comparing configuration and patching tools

| Need | Tool | Note |
|---|---|---|
| Store a database host name | Parameter Store, String | Plain text is fine for non-sensitive values |
| Store a password | Parameter Store, SecureString | Encrypted, read by IAM role |
| Approve security patches | Patch Manager baseline | Approval rules, reviewed in version control |
| Run patches at a fixed time | Maintenance window | Targets chosen by tags |

## How it works in practice

The team does three things: moves the password to Parameter Store, creates a patch baseline, and schedules a window for the reporting fleet.

Step 1: store the password as a SecureString.

```bash
aws ssm put-parameter \
  --name /reporting/prod/db/password \
  --type SecureString \
  --key-id alias/reporting-config \
  --value "REPLACE-WITH-ROTATED-VALUE" \
  --overwrite
```

The password is passed on the command line in this example, so it may appear in shell history. In practice, read it from a secure source, and rotate it after the change, because the old copy was on a wiki page. Then update the application to call `aws ssm get-parameter --name /reporting/prod/db/password --with-decryption` at start-up, and remove the file copy.

Step 2: review the patch baseline for the Linux fleet, and check its compliance state after a scan. Patch Manager reports compliance per instance, so the team can see which instances need patches before the window runs.

Step 3: create a maintenance window for the reporting servers. Target them by the tag `fleet=reporting`, and set a window every second Sunday at 02:00 for two hours. Register the Patch Manager install task on the window, with the reboot option that the operations team approved. Confirm the window with `aws ssm describe-maintenance-windows`, then check the run history after the first window.

The change ticket should list the parameter names, the baseline name, the window schedule and the target tag. A reviewer should be able to see all four without opening the console.

### Keeping configuration and patching under review

Configuration values and patch rules both change how production behaves, so both need a review path. Parameter names should follow a hierarchy, such as `/reporting/prod/...` and `/reporting/test/...`, so that an IAM policy can allow an application to read only its own environment. A rename or a new parameter becomes a reviewed change in the same way as a template change.

Patching follows the same idea. The baseline and the window are decisions, and they belong in the change record. The compliance report is the evidence that the decision was carried out. Review the report after each window, and treat a fleet that stays noncompliant across several windows as a finding, not as normal noise. A single missed window is a scheduling problem. Repeated misses usually mean the targets, the reboot option or the application owners need to change.


## Reading patch compliance and secret access evidence

The reporting fleet has 31 managed Linux instances. After a scheduled scan, 24 report compliant, five report missing approved security patches, and two have no recent compliance result. The application owner says all servers were patched during the weekend. That statement is plausible but does not explain the missing results, and it does not establish that the baseline approved the relevant updates. The patch compliance record and maintenance window execution history are more useful than a broad claim that “the patch ran.” Check whether the two unknown instances matched the window target tags, whether the task started, and whether the managed node was online.

For the five noncompliant instances, inspect the baseline rules and patch details before repeating installation. The baseline may exclude an update by product, classification, severity, or approval delay. A successful window task can still leave a node noncompliant if a patch was not approved by the baseline or if installation required a reboot that did not occur. Separate an execution failure from a policy exclusion. Correcting a baseline without review could install updates outside the approved maintenance policy. Record the patch IDs, instance IDs, task status, and reboot decision in the ticket.

The two password copies require a separate response. Moving a credential into a SecureString parameter protects the managed value at rest, but access still depends on IAM permissions and the application’s retrieval path. Rotate the exposed credential, remove the wiki and file copies, and grant the instance role only the required parameter read access. Verify application startup without printing the secret into logs. Do not treat a successful parameter read as proof that old copies were removed. The patch evidence and secret-handling evidence should have distinct acceptance checks because they address different risks.

:::predict Of 31 nodes, 24 are compliant, five lack approved patches, and two have no recent result; the owner says patching completed, while both password copies remain in a wiki and a file. What should the operator verify and remediate?
Check target membership and execution history for the two unknown nodes, inspect baseline approval and reboot evidence for the five noncompliant nodes, and rotate the exposed password before moving retrieval to a least-privilege SecureString workflow. The owner’s statement does not resolve the recorded gaps.
:::

:::warning Common pitfalls
1. **Secrets in plain text.** A String parameter holding a password is readable by anyone with read access. Use SecureString.
2. **Password left in old places.** A rotated value still on the wiki is still a leak. Remove copies and rotate.
3. **Baseline without review.** An approval rule that approves too much installs changes nobody tested. Review the baseline like code.
4. **Window without the right targets.** A window that targets no instances reports success and patches nothing. Check the target count after the first run.
5. **Install without a reboot plan.** A kernel patch may need a reboot to take effect. Agree the reboot option before the window starts.
:::

:::exam-lens Exam focus
- Choose the right Parameter Store type for a value, including SecureString for sensitive data.
- Explain how an application reads a parameter at start-up with the right IAM permission.
- Describe what a patch baseline approves and how approval rules and exceptions work.
- Build a maintenance window with a schedule, targets chosen by tag, and a patch task.
- Read compliance results to decide which instances still need patches.
:::

## Summary

- Parameter Store holds configuration values as named parameters.
- Use SecureString for passwords and other sensitive values, and read them through IAM.
- A Patch Manager baseline defines which patches are approved.
- A maintenance window runs tasks on tagged targets at a fixed time.
- Keep baselines in version control and check target counts after each window.
- Rotate any password that was copied into a document or a file.
