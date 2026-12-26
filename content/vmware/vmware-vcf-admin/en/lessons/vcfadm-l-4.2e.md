---
id: vcfadm-l-4.2e
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.2]
title: "Manage fleet configuration, tags, and licenses"
summary: "Use fleet inventory and management views to track configuration, resource classification, and entitlement."
scenario: "An audit finds inconsistent environment tags across two VCF instances and an uncertain license count after adding vSAN capacity. The platform lead must reconcile the fleet inventory, correct classification, and confirm entitlements without changing running workloads."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["configuration management", "vcf operations is now the license manager for the entire vcf stack"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
    title: "Planning a Successful VMware Cloud Foundation 9.0 Deployment"
    checked: 2026-12-18
    expect: ["configuration management", "tag management", "license management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
An audit finds inconsistent environment tags across two VCF instances and an uncertain license count after adding vSAN capacity. The platform lead must reconcile the fleet inventory, correct classification, and confirm entitlements without changing running workloads.

VCF Operations includes fleet management capabilities for configuration, tags, and licensing. These capabilities help administrators maintain consistency and understand what is deployed. They serve different purposes: configuration management tracks and compares settings, tags classify inventory for administration and reporting, and license management records entitlement and use. A reliable review starts with the correct fleet and instance scope.
:::

## What you need to know

### Configuration management and drift review

Configuration management provides a way to review settings across fleet components and identify differences from intended state. Define a baseline that names the component, setting, approved value, source of authority, owner, and review date. A baseline can be used to spot an unexpected manual change or an inconsistent value between instances. Do not treat every difference as drift. Some settings are intentionally region-specific, so the baseline should document the valid exception.

When a difference appears, determine when it was introduced, which component is authoritative, and whether a change record exists. Confirm whether the setting is intentionally different before overwriting it. Remediation should follow the product-supported workflow for the component. A manual correction through a local interface may be overwritten by lifecycle orchestration or may create another divergence. Record the approved state and verify it after remediation.

| Review field | Example for a DNS setting |
|---|---|
| Component and scope | VCF instance west, workload-domain vCenter |
| Baseline value | Approved regional resolver addresses |
| Source of authority | Network service design record |
| Expected exception | None for this domain |
| Evidence | Current value, last-change time, change ticket |
| Remediation | Supported instance settings workflow, followed by verification |

### Tag management as inventory classification

Tags help classify objects for administration, inventory review, and reporting. Define a small controlled vocabulary such as `region`, `environment`, `owner`, and `criticality`. Use consistent values, for example `region=west`, `environment=production`, and `owner=payments-platform`. Avoid making a tag value do the job of an access role or security boundary. Tags describe and organize inventory. They do not automatically grant privileges.

Apply tags at the right inventory scope. A region tag may apply to an instance or domain. An owner tag may apply to a domain, cluster, or application group depending on how the organization uses inventory. Define the authoritative object and inheritance expectations. Avoid duplicate spellings such as `prod`, `production`, and `prd` for the same environment. Validate coverage by comparing tagged inventory to the actual instance and domain list.

Tags make operational reviews more reliable when they are maintained. When a workload domain changes owner or environment, update the tag and record the reason. When an instance is removed, verify that stale classifications do not remain in reports. Restrict who can create new tag keys or values if uncontrolled growth would make reporting inconsistent.

### License management and entitlement reconciliation

The VCF 9 Operations article describes VCF Operations as the License Manager for the VCF stack and describes a single license file per VCF Operations instance for the specified VCF metrics. It notes that cores and vSAN TiBs are tracked, as well as certain advanced services such as VMware Private AI Foundation with NVIDIA and additional vSAN storage TiB. The same article says other add-ons continue to use traditional license keys. Confirm the exact entitlements and metric rules in the current license documentation for the installed release.

License review compares what is deployed and consumed with the entitlement associated with the VCF Operations instance. Reconcile vSphere core counts, vSAN capacity metrics, and enabled advanced services against the organization's records. A platform inventory is not itself proof of a commercial entitlement. Keep purchase and assignment evidence with the licensing owner and use the supported license workflow to update the instance.

Before adding hosts or storage capacity, estimate the entitlement impact and verify that the license file or keys cover the planned configuration. After a hardware or service change, confirm that inventory and license usage update as expected. Investigate discrepancies before they affect compliance reporting or future capacity decisions. Do not copy license files into unapproved locations or modify them outside the supported management process.

### Review changes across the fleet in a controlled way

A fleet-wide audit should use a fixed reporting date and clearly identify included VCF instances. Filter and compare the same inventory scope each time. For configuration drift, record the expected state and accepted regional variation. For tags, check both key consistency and object coverage. For licenses, record the metric source, calculation date, and any excluded add-ons that use separate keys.

Assign an owner to each finding and distinguish a data-quality issue from a configuration violation. Missing tags may need inventory cleanup. A wrong resolver setting may need a technical change and outage review. A license discrepancy needs the licensing owner to reconcile entitlement evidence. Avoid treating the findings as one generic remediation batch because each has a different risk and owner.

## How it works in practice

The west and east VCF instances report inconsistent environment tags. A hardware expansion added 64 vSAN TiB, and the current license report still shows the previous capacity.

1. Export a dated inventory of both VCF instances and confirm the selected fleet scope.
2. Compare tag keys and values for each domain against the controlled vocabulary. Correct `prod` versus `production` after confirming the owner's intended value.
3. Review the configuration baseline for each instance. Treat regional resolver values as valid differences only when the network design record confirms them.
4. Reconcile the 64 TiB storage addition against vSAN capacity inventory and the applicable entitlement metric.
5. Check whether the installed license file or a separate add-on key applies to each deployed service.
6. Use supported workflows to update tags, correct approved drift, and refresh or review license assignment.
7. Re-run inventory and license reports, record unresolved variances, and assign each issue to its configuration, inventory, or licensing owner.

If the license report does not reflect the storage expansion, first verify the inventory refresh and metric basis. Do not assume the entitlement itself has changed. If tag cleanup alters reporting, retain a before-state export so the audit can distinguish corrected labels from underlying infrastructure changes.

:::predict A fleet report shows a configuration difference and a license count lower than the number of discovered workloads. Which finding should be acted on first?
Validate each finding in its own context: confirm whether the configuration difference is an approved exception or drift, and reconcile license entitlement against the actual licensed scope and records. Discovery count alone does not establish a license shortfall, and a drift report alone does not prove an unauthorized change.
:::

```oca-lab
{
  "id": "vcfadm-42e-license-reconcile-branch",
  "title": "Reconcile fleet findings",
  "type": "branch",
  "start": "license",
  "nodes": {
    "license": {
      "prompt": "The fleet view shows 14 discovered workloads and 12 assigned entitlements. The service record identifies 10 workloads as in scope for this license. What do you verify?",
      "choices": [
        {
          "label": "Purchase two more entitlements because 14 exceeds 12.",
          "verdict": "avoid",
          "outcome": "The action relies on discovery count alone.",
          "explain": "The service record scopes 10 workloads, so the raw fleet count does not establish required capacity."
        },
        {
          "label": "Compare entitlement definitions and assignments with the 10-workload licensed scope and owner records.",
          "verdict": "best",
          "outcome": "The count is evaluated against the actual entitlement boundary.",
          "explain": "Discovery may include workloads that do not consume this entitlement; reconcile scope before declaring a shortfall.",
          "next": "drift"
        }
      ]
    },
    "drift": {
      "prompt": "The report also marks a configuration difference on one in-scope workload. Its change record lists an approved exception through Friday. What is appropriate?",
      "choices": [
        {
          "label": "Overwrite the workload immediately to match baseline.",
          "verdict": "avoid",
          "outcome": "An approved change may be undone during its window.",
          "explain": "The exception remains active through Friday, so immediate convergence could conflict with approved maintenance."
        },
        {
          "label": "Confirm the exception owner and expiry, retain evidence, and schedule reassessment after Friday.",
          "verdict": "best",
          "outcome": "The difference remains traceable with a time-bound review.",
          "explain": "The change record is a competing explanation. Confirm validity rather than silently clearing the finding."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating a configuration difference as drift before checking for an approved regional exception.
- Using tags as authorization controls or creating uncontrolled tag values.
- Assuming a license inventory report replaces the organization's entitlement evidence.
- Treating all advanced services and add-ons as covered by the same license file.
- Failing to reconcile core or vSAN capacity after adding hosts or storage.
- Correcting configuration through a local interface without checking lifecycle ownership.
- Combining tag, configuration, and license findings into one change without assigning the right owner.
:::

:::exam-lens Exam focus
- Explain configuration, tag, and license management at fleet scope.
- Use a baseline and accepted exceptions to review configuration drift.
- Use tags to classify inventory without confusing them with permissions.
- Reconcile deployment metrics and entitlements through supported licensing workflows.
:::

## Summary

- Configuration management helps identify and remediate differences from approved state.
- Tags classify inventory and need a controlled vocabulary and clear scope.
- VCF Operations centralizes license management for specified VCF stack metrics.
- Some add-ons may continue to use separate license keys. Verify current entitlement rules.
- Reconcile inventory, configuration, tag coverage, and license usage with their respective owners.
