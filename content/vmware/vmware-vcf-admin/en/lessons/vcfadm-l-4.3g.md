---
id: vcfadm-l-4.3g
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.3]
title: "Maintain compliance and configuration posture"
summary: "Use configuration evidence and controlled remediation to reduce drift across VCF workloads."
scenario: "A security review finds inconsistent host settings and unauthorized changes across workload groups."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2026/11/04/announcing-vmware-compliance-and-configuration-management-for-continuous-enforcement-across-workloads/
    title: "Announcing VMware Compliance and Configuration Management for Continuous Enforcement Across Workloads"
    checked: 2026-12-18
    expect: ["automated infrastructure hardening", "unauthorized file changes", "auto-remediates"]
  - url: https://blogs.vmware.com/cloud-foundation/2026/02/06/why-vcf-9-0-improves-it-operations-and-management/
    title: "Why VCF 9.0 Improves IT Operations and Management"
    checked: 2026-12-18
    expect: ["security capabilities", "SecOps dashboards", "infrastructure security"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A security review finds that two workload groups have different host settings even though they are intended to follow the same internal baseline. One system also shows a file change that was not linked to an approved change record. The operations administrator must establish whether the environment has drifted, assess impact, and decide how to restore the desired configuration without disrupting services or erasing useful forensic evidence.
:::

## What you need to know

### Compliance posture and configuration drift

Compliance work compares observed configuration with an intended baseline or policy. Configuration drift occurs when an environment changes from its intended state. Drift may result from an approved maintenance action that was not reflected in the baseline, a one-time operator change, an automation defect, or unauthorized activity. An alert identifies a condition to investigate. It does not by itself establish intent, impact, or the correct remediation.

VCF Operations includes security visibility such as SecOps dashboards. VMware Compliance and Configuration Management is an Advanced Service that uses VMware Salt's remote execution engine for automated infrastructure hardening. The vendor describes event-driven detection of unauthorized file changes or exposed ports and automated remediation. Administrators must confirm product availability, version, scope, and licensing for the target environment before relying on a feature. Do not treat a marketing description as a complete procedure or assume that a control applies to every VCF component.

A baseline must be specific enough to test. Record which systems it covers, who approved it, what evidence is required, and how exceptions are handled. Different workload roles may need different baselines. A database node and a web server may not share every setting. Applying a single profile without role context can interrupt a supported application or produce misleading findings.

| Activity | Purpose | Operator action |
|---|---|---|
| Assess | Identify observed deviations | Compare findings with intended baseline and change records |
| Triage | Determine scope and risk | Confirm affected hosts, workloads, and service owners |
| Approve | Select a safe response | Obtain security and service-owner input for material changes |
| Remediate | Restore an approved state | Use the supported change or enforcement mechanism |
| Verify | Confirm the result | Recheck configuration and validate workload health |
| Document | Preserve accountability | Record exception, evidence, owner, and review date |

### Hardening and automated enforcement

Hardening reduces exposure by applying approved security settings. Automated enforcement can reduce the time between detection and remediation, but it can also change a production system quickly. Before enabling automatic remediation, understand which events trigger it, which settings it changes, what exclusions are supported, and how to recover from an unwanted change. Start with a defined scope and test environment when the product workflow permits.

Separate detection from response decisions. A changed file may be an approved package update, a service-generated file, or an unauthorized modification. A newly exposed port may belong to a documented application release or indicate a security issue. Check ownership and change records. If the event could be evidence of compromise, preserve required evidence and follow the incident process before overwriting the state. Security operations and platform operations should agree on how urgent remediation proceeds.

Exceptions need governance. Record the system, baseline rule, reason, approver, compensating control, expiration or review date, and responsible owner. An exception without an owner becomes permanent drift. A baseline change should be reviewed and versioned, then applied in a controlled way. This keeps the intended state meaningful as the platform evolves.

### Operational signals and evidence

Dashboards and alerts show posture at a point in time or over an observed period. Correlate findings with inventory, host or workload ownership, system logs, and the change calendar. Distinguish an alert that indicates a real deviation from a stale or duplicate finding. Confirm whether the affected component falls within the tool's supported scope. Capture evidence before and after remediation so the team can show what changed and whether the desired state was restored.

## How it works in practice

A security dashboard flags an unexpected configuration change on a host that supports a production application. The administrator uses a controlled response:

1. Record the alert identifier, host, affected setting or file, detection time, and related workload owner.
2. Compare the observed state with the approved baseline and search the change calendar for an authorized maintenance or deployment.
3. Check whether the host and setting are covered by the deployed compliance service and whether the finding is current.
4. If the change is unexplained, notify security operations and preserve the evidence required by the incident process before remediation overwrites it.
5. Assess service impact with the application and platform owners. Identify whether the setting is shared by other hosts or workload groups.
6. Select the approved remediation path. For a confirmed baseline deviation, use the supported configuration management or hardening workflow. Do not run an ad hoc script across a fleet.
7. If automatic remediation is enabled, verify its scope and action. Confirm that the trigger and recovery procedure are documented and that exclusions are approved.
8. Recheck the configuration finding after the action. Validate the application health and monitor for a repeat event.
9. Record the root cause, any baseline update or exception, approvals, evidence, and follow-up review date.

If the finding came from an approved change, update the baseline through review rather than suppressing the alert informally. If it was unauthorized, investigate scope and cause before deciding whether a single-host correction is enough. This distinguishes controlled hardening from blind automation.

The security and operations teams should agree on severity and response ownership before the next alert arrives. Define which findings require immediate escalation, which can wait for a scheduled maintenance window, and which are informational. A runbook can identify the evidence to collect, the person authorized to approve remediation, and the service owner who must confirm recovery. Review the runbook after a test exercise or real incident. This preparation helps the administrator respond consistently while preserving a clear audit trail.

A configuration exception should identify the specific host, setting, permitted value, owner and expiry. Compare each field against the finding. An approved difference on one host does not authorize the same setting on every member of its cluster.

:::predict A host differs from its peers, but the change ticket documents an approved workload exception with an expiry next month. Should the administrator auto-remediate it as unauthorized drift?
No. Validate the exception against the applicable baseline and scope, retain its owner and expiry, then review the separate unauthorized finding on its own evidence.
:::

```oca-lab
{
  "id": "vcfadm-l-4-3g-posture-review",
  "type": "branch",
  "title": "Review configuration posture",
  "prompt": "Use the recorded case evidence to choose the next controlled administrative action.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A peer host differs from baseline, and its approved exception expires next month. What should the administrator do?",
      "choices": [
        {
          "label": "Validate the exception owner, scope, and expiry, then assess the unrelated unauthorized change separately.",
          "verdict": "best",
          "next": "second",
          "outcome": "The approved difference stays within its documented scope.",
          "explain": "The documented exception is not equivalent to unauthorized drift. Scope each finding before remediation."
        },
        {
          "label": "Run immediate remediation against every host with any reported difference.",
          "verdict": "avoid",
          "outcome": "The approved workload could lose a required setting.",
          "explain": "A baseline comparison shows differences. The exception record determines whether this one requires correction."
        }
      ]
    },
    "second": {
      "prompt": "New evidence: After exception validation, the assessment is current and a second host has the same unauthorized value without an approved change. What is the next appropriate action?",
      "choices": [
        {
          "label": "Open a scoped remediation change for the verified unauthorized value and reassess after the approved correction.",
          "verdict": "best",
          "outcome": "The second host receives an independent review.",
          "explain": "Evidence for one host does not authorize or explain the other host deviation."
        },
        {
          "label": "Mark both hosts compliant because one host has an exception.",
          "verdict": "avoid",
          "outcome": "An unauthorized setting remains on the second host.",
          "explain": "The first host’s approval names a particular asset and cannot cover a peer by similarity."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating every deviation as malicious. Correlate it with change records and system ownership.
- Enabling automatic remediation without understanding scope and rollback. Test the response and recovery path.
- Overwriting possible incident evidence before security review. Follow the evidence preservation process.
- Applying one baseline to unlike workload roles. Define profiles appropriate to the systems they cover.
- Keeping permanent undocumented exceptions. Assign an owner and review date to every exception.
- Claiming compliance from a dashboard alone. Confirm scope, current evidence, and workload health after remediation.
:::

:::exam-lens Exam focus
- Explain how configuration drift differs from an approved baseline change.
- Use security dashboards and compliance findings as investigation inputs.
- Select a controlled hardening response with service-owner and security coordination.
- Verify remediation, preserve evidence when needed, and govern exceptions.
:::

## Summary

- Compliance compares observed state with an approved intended state.
- Drift can be accidental, approved but undocumented, or unauthorized.
- Automated hardening helps shorten remediation time but requires clear scope and recovery planning.
- Preserve evidence and coordinate incident response before overwriting suspicious state.
- Verify workload health, document exceptions, and review baseline changes.
