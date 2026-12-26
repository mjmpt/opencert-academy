---
id: cysa-l-2.3b
exam: cysa
exam_version: "V4 (CS0-004), launched 2026-06-23"
objective_ids: [cysa-2.3]
lang: en
title: "Mitigation and remediation: patching, compensating controls, exceptions and validation"
summary: "How to fix or reduce a vulnerability when patching is easy, hard or impossible, and how to prove the fix worked."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
    title: "SP 800-40 Rev. 4, Enterprise Patch Management Planning (NIST)"
    checked: 2026-11-23
    expect: ["patch management"]
  - url: https://csrc.nist.gov/glossary/term/compensating_controls
    title: "Compensating controls (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["compensating"]
  - url: https://www.cisa.gov/known-exploited-vulnerabilities-catalog
    title: "Known Exploited Vulnerabilities Catalog (CISA)"
    checked: 2026-11-23
    expect: ["known exploited vulnerabilities"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
The priority list is done, and three tickets hit a wall. The finance system runs on a vendor-supported OS version that the vendor refuses to patch until next quarter. A production database server cannot reboot outside a quarterly window. A medical imaging workstation runs an unsupported Windows version because the scanner software would not run on anything newer. Remediation is where security meets operations, and the answer is rarely just "apply the patch".
:::

## What you need to know

### The remediation options

For each vulnerability you can choose one or more of these actions:

| Option | What it does | When to use |
| --- | --- | --- |
| Patch or upgrade | Removes the flaw | Default for supported software |
| Configuration change | Disables the vulnerable feature or service | A setting avoids the flaw (disable SMBv1, remove a module) |
| Compensating control | Reduces risk when the flaw stays | Patch not possible yet or at all |
| Virtual patching | A WAF, IPS or EDR rule blocks the exploit pattern | Waiting on a vendor fix |
| Isolation or segmentation | Removes network paths to the asset | Legacy and unsupported systems |
| Decommission | Removes the asset | Unneeded or end-of-life systems |
| Risk acceptance | Management knowingly keeps the risk | Low risk, or cost far exceeds benefit |

NIST's glossary describes compensating controls as safeguards used in place of recommended controls that provide equivalent or comparable protection. Compensating controls must be real, tested and documented, with an expiry.

### Patch management as a process

NIST SP 800-40 Rev. 4 treats patching as routine maintenance with a defined process rather than a series of emergencies. Elements:

- **Inventory and ownership.** Which systems, which owner, what maintenance window.
- **Categories of maintenance.** Routine monthly updates, and emergency updates for exploited flaws.
- **Testing.** A pilot group, or a staging environment, before wide rollout.
- **Deployment with rollback.** A backup or snapshot, a plan to revert, and clear success criteria.
- **Verification.** Confirm the patch applied, the service works and the scanner agrees.
- **Metrics.** Time to patch by priority, patch coverage, backlog age.

### Obstacles and how to handle them

Common reasons a vulnerable system stays that way:

- **Business process interruption.** The service cannot go down. Plan with redundancy (patch one node of a pair at a time), or schedule an agreed window.
- **Legacy and end-of-life software.** No fixes exist. Isolate, restrict access, monitor closely and plan replacement.
- **Vendor dependency and contracts.** Support agreements may require vendor approval for changes. Raise it early and track vendor commitments.
- **Compatibility risk.** A patch may break an application. Test, and keep rollback ready.
- **Inhibitors such as certification.** Regulated devices may need re-validation after any change.

When you cannot fix on time, document the exception: what, why, the compensating controls, the approver, the expiry date and the review. A risk acceptance signed by the system owner or a delegate with authority is part of the program, not a loophole.

### Secure coding remediation

For application flaws, the fix is code. Use parameterized queries for injection, encode output for cross-site scripting, enforce authorization on every request for broken access control, update vulnerable libraries and rotate leaked secrets. Add a regression test for each fix so it stays fixed.

### Validation

A fix is not done until verified:

1. **Rescan** the asset with the same method that found the flaw.
2. **Test the function** to confirm the service still works.
3. **Check logs and monitoring** for side effects.
4. **Close the ticket** with evidence: scan ID, version numbers.
5. **Watch for reappearance.** If a flaw returns, find the template, image or script that reintroduces it.

## How it works in practice

Take the three blocked tickets.

**Finance system, vendor will not patch for a quarter.** The flaw is a remote code execution in a service on port 8443. You apply interim controls and document them:

```text
Exception EX-2026-114
Asset: fin-app-01     CVE: CVE-2024-XXXX (remote code execution, KEV: no, EPSS 0.34)
Reason: vendor patch scheduled 2027-02-15
Compensating controls:
  1. Firewall: tcp/8443 allowed only from 10.20.9.0/28 (finance app servers)
  2. IPS signature enabled in block mode (verified with test traffic 2026-11-23)
  3. EDR alert on child processes of the service executable
Owner: Finance IT Director      Approved: CISO 2026-11-23     Expires: 2027-03-01
```

**Production database, quarterly window.** Check whether the flaw is reachable. If the vulnerable component can be disabled by configuration, test that in staging and apply it with a restart of the component only. Otherwise schedule the patch in the next window and add network restrictions now.

```text
-- verify the vulnerable feature is unused before disabling
SELECT feature_name, usage_count FROM audit_feature_usage WHERE feature_name='legacy_xml_import';
-- result: usage_count 0 over 12 months -> safe to disable
```

**Imaging workstation on an unsupported OS.** Put it in its own VLAN with a default-deny firewall that allows only the PACS server and the vendor's update server. Disable USB mass storage, turn on application allow-listing, and monitor the host with a network sensor. Record a replacement plan with a date.

**Closing the loop.** After the patch window, rescan.

```text
Scanner rescan summary (generic export)
Host db-02: plugin 192345 (not found in latest scan)    -> verified fixed
Host fin-app-01: plugin 188233 present, mitigated by EX-2026-114 -> status: mitigated, not fixed
```

Note the distinction in the status field. "Mitigated" keeps the item on the dashboard with an expiry, while "fixed" removes it.

### Emergency changes

When a KEV-listed flaw hits an internet-facing system, use an emergency change process: shorter approval, immediate action, full documentation afterward. Pre-agree the approvers so the process works at 02:00.

### Worked example: keep mitigation distinct from remediation

A supported application server has a critical update available, but the service owner reports that the vendor integration has not completed compatibility testing. The server handles internal case records and is reachable by a limited set of application hosts. The security team should not waive the update requirement based only on the owner’s concern, nor should it demand an untested production change without a rollback plan.

The service owner provides the vendor dependency, the testing schedule, and the next release date. The vulnerability manager checks the inventory and network records to confirm which application hosts can reach the server. Operations verifies that an access restriction can be applied without interrupting the case workflow. The change is documented, reviewed, and tested for the intended source range. Monitoring is assigned to an operations owner, with a specific alert path if unexpected connections appear. These measures reduce exposure while compatibility work continues.

The exception record identifies the affected assets, vulnerability, business service, accountable risk owner, rationale, control evidence, residual risk, expiry date, and required next review. It links to a remediation ticket with a test milestone and a planned deployment window. The review date should come before the exception expiry, so the owner has time to act if testing fails. If the system's exposure expands, or monitoring stops, the team reassesses immediately instead of waiting for the calendar reminder.

After a successful deployment, the team checks the installed version and runs an appropriate validation scan. The result should show that the affected component is no longer present or vulnerable. If the scanner reports the same finding, investigate whether the patch failed, the scan reached a different instance, or the detection is stale. Keep the exception open until evidence resolves the discrepancy. Then update the record to fixed and retain the change evidence. This distinction gives service owners credit for risk reduction while keeping the remaining work visible.

:::predict A legacy server cannot be patched this week, and its service owner requests a six-month exception. What should the vulnerability manager require before deciding?
Require a named risk owner, the business reason, evidence of current exposure, a time-bounded compensating control, and a shorter review date tied to a patch plan. Confirm the control is operating and define how the team will detect a change in risk. An exception records accepted residual risk; it does not mark the flaw fixed. Revalidate after the approved change and close only when evidence shows the vulnerable condition is gone.
:::

:::warning Common pitfalls
- **Marking a compensating control as fixed.** Keep the item open with a "mitigated" status until the real fix is applied.
- **Exceptions without an expiry.** Permanent exceptions become permanent exposure.
- **Patching without a rollback.** If the patch breaks the application, you need a way back.
- **Not testing the compensating control.** A firewall rule that is never exercised may not work. Test with real traffic.
- **Fixing the instance, not the source.** Patch the golden image or the template, or the flaw returns at the next deploy.
- **Skipping owner approval.** Risk acceptance is a business decision. Security advises, owners decide.
:::

:::exam-lens Exam focus
- Choose between patching, configuration change, compensating control, isolation, acceptance and removal.
- Identify common remediation inhibitors and how to work around them.
- Write or evaluate an exception record: scope, control, owner, expiry.
- Describe validation steps and evidence of a fix.
- Explain how to handle emergency changes for actively exploited flaws.
:::

## Summary

- Remediation has several valid options and the right one depends on risk, cost and constraint.
- Compensating controls and virtual patches reduce risk temporarily and must be tested and time limited.
- Patch management is a managed process with testing, rollback, verification and metrics.
- Exceptions need owners, approvals and expiry.
- Verification by rescan and function test closes the loop.
