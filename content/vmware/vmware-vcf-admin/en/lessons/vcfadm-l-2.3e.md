---
id: vcfadm-l-2.3e
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-2.3]
title: "Explain vSAN space efficiency"
summary: "Interpret capacity reduction measures and decide when deduplication and compression can help."
scenario: "A platform report shows that a vSAN cluster stores more logical VM data than its raw capacity. A finance manager asks whether the number proves the cluster can accept another workload. The storage administrator must explain data reduction, resilience overhead, and the limits of an efficiency ratio."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/19/global-deduplication-in-vsan-esa-for-vmware-cloud-foundation-9-0/
    title: "Global Deduplication in vSAN ESA for VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["deduplication in esa is a post processing activity", "cluster-wide deduplication", "2x data reduction means that consumption is just 50%"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/08/20/save-costs-and-scale-efficiently-with-vsan-deduplication-in-vmware-cloud-foundation-9-0/
    title: "Save Costs and Scale Efficiently with vSAN Deduplication in VMware Cloud Foundation 9.0"
    checked: 2026-12-18
    expect: ["deduplication effectiveness is typically expressed as a ratio", "likeness of data", "characteristics of data and workloads"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A capacity report shows that a vSAN cluster stores more logical VM data than its raw device capacity. A finance manager asks whether the number proves that the cluster can accept another workload. The storage administrator must explain data reduction, resilience overhead, and the limits of an efficiency ratio before approving the request.

Space efficiency can reduce the physical capacity needed for suitable data. It does not remove the need to plan for policy overhead, growth, rebuilds, snapshots, or operational headroom. The administrator should use the current effective-capacity view and workload-specific evidence, not a single headline ratio.
:::

## What you need to know

### Understand data reduction

Deduplication avoids storing duplicate data more than once within its deduplication domain. Compression reduces the space used by data that can be represented with fewer bits. vSAN ESA for VCF 9.0 includes global deduplication across the cluster. VMware describes the ESA process as a post-processing activity that uses available compute cycles to identify matching data blocks and reclaim space.

These techniques are data-dependent. Two blocks must match for deduplication to help. Encrypted or already compressed data may have little repeated content. Different workloads produce different results. A copy-heavy environment can have more duplicate data than a workload that stores unique records or encrypted files.

### Read an efficiency ratio correctly

Data reduction is commonly shown as the ratio of logical data before reduction to physical space consumed afterward. A ratio of 2x means the physical consumption is 50% of the original logical size, before considering other design details. VMware notes that “data reduction” is not a standardized term across storage products. Vendors may include different mechanisms in the calculation.

The ratio describes observed data, not a guaranteed future result. Do not apply a ratio from one environment to another. A new workload may have different data patterns, encryption, compression, and resilience settings. Monitor actual use after deployment and update the forecast.

| Measure | What it describes | What it does not prove |
|---|---|---|
| Raw capacity | Physical capacity provided by devices | Usable space after policy, reserve, and system overhead |
| Logical data size | Size of data presented to workloads | Physical consumption after reduction and resilience |
| Data reduction ratio | Observed relationship between logical data and physical use | A guaranteed ratio for new workloads or another vendor's product |
| Free capacity | Space currently available for new data and operations | That every workload policy can be satisfied at that capacity |

The administrator should explain which measure appears in a report and which policy overhead it includes. Comparing numbers with different definitions leads to poor capacity decisions.

### Consider resilience and system overhead

Space efficiency is only one part of capacity planning. Storage policies can create additional data components to satisfy resilience requirements. The system also needs room for operations such as data movement, resynchronization, and maintenance. A cluster with high deduplication savings may still have insufficient free capacity to satisfy a policy or complete a rebuild.

Before approving new workload placement, compare available capacity with the expected data size under the selected policy and the required operational reserve. Check health and resynchronization activity. Use the supported vSAN capacity view for the installed version and review the underlying policy requirements.

### Know when deduplication helps

The amount of reduction depends on duplicate content, the workload, and the size of the data set. Global deduplication can compare data across a cluster rather than only within a small local area. A larger data set may create more opportunities for matches, but the result still depends on the data. Encryption or application compression can reduce the similarity available to deduplicate.

Do not disable a required protection feature or change an application data format just to seek a higher ratio unless the workload owner and security team approve the change. Efficiency is not the only service objective. Data integrity, security, latency, recovery, and supportability remain part of the design.

### Measure after deployment

Establish a baseline before enabling a new workload or comparing storage designs. Record logical data size, physical consumption, policy settings, free capacity, and current health. Recheck after the data set has stabilized. Distinguish capacity savings due to compression or deduplication from savings caused by thin provisioning or unallocated guest space when the reporting tool provides that detail.

Use the measurement to improve a forecast, not to promise a fixed result. If the measured ratio changes, investigate workload changes, encryption, data churn, and policy updates. Capacity planning should use a conservative range and include the platform's stated reserve requirements.

## How it works in practice

The cluster report shows 10 TB of logical VM data and 5 TB of physical consumption. The team must decide whether to add a 2 TB logical test workload:

1. Verify the report uses the same definition for logical size and physical consumption as the prior capacity report.
2. Record the observed 2x ratio as a current measurement, not a promise for the new workload.
3. Check whether the test data is duplicated, encrypted, or compressed and compare it with data already stored in the cluster.
4. Estimate the workload's physical use under its storage policy, including resilience overhead and operational headroom.
5. Review free capacity, cluster health, and active resynchronization before placement.
6. Deploy a representative test data set and observe actual physical use after it stabilizes.
7. Update the capacity forecast with the observed result and retain a conservative reserve.

If the test set is unique or already compressed, the cluster may see less reduction than the current 2x report. The administrator should plan for that possibility instead of assuming that every new logical terabyte consumes only half a terabyte physically.

:::predict The report shows 10 TB logical data and 5 TB physical use, but the proposed 2 TB workload is encrypted and unique. Can planning assume it will consume 1 TB?
No. The observed 2x ratio describes the current dataset. Unique encrypted data may reduce less, so estimate using workload-specific evidence, policy overhead, and operational reserve, then measure a representative deployment.
:::

```oca-lab
{
  "id": "vcfadm-23e-capacity-estimate",
  "type": "branch",
  "title": "Review a vSAN efficiency claim",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "The cluster reports 10 TB logical and 5 TB physical use. The proposed 2 TB workload is unique and encrypted. Can the team forecast 1 TB physical use?",
      "choices": [
        {
          "label": "Multiply every new workload by the existing 2x ratio because the report is cluster-wide.",
          "verdict": "avoid",
          "outcome": "An observed result becomes an unsupported guarantee",
          "explain": "Cluster-wide scope does not make different data patterns identical. The forecast needs workload-specific evidence and reserve."
        },
        {
          "label": "Treat 2x as an observed ratio only and estimate the new workload conservatively using its data profile and policy overhead.",
          "next": "evidence",
          "verdict": "best",
          "outcome": "The forecast reflects workload differences",
          "explain": "Unique encrypted data may have few matching blocks. Current cluster savings do not establish this workload’s reduction."
        }
      ]
    },
    "evidence": {
      "prompt": "The conservative estimate fits only if operational reserve remains available. What evidence should authorize placement?",
      "choices": [
        {
          "label": "Approve based on the 2x headline and raw capacity, then revisit only if an alert fires.",
          "verdict": "avoid",
          "outcome": "The decision ignores current operational capacity",
          "explain": "Raw capacity and a headline ratio do not show whether policy and maintenance needs can be met."
        },
        {
          "label": "Check policy requirements, current free capacity, health, and resynchronization activity, then document the estimate and reserve.",
          "verdict": "best",
          "outcome": "Placement accounts for operating headroom",
          "explain": "Efficiency does not replace policy overhead or space needed for operations. These checks connect the forecast to current cluster conditions."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating a measured ratio as a guaranteed capacity multiplier. Use workload-specific observations and conservative forecasts.
- Assuming all data can be deduplicated. Check data similarity, encryption, and application compression.
- Comparing ratios from products that define data reduction differently. Review the measurement method.
- Ignoring storage policy and resilience overhead. Capacity must satisfy the actual VM policy.
- Approving placement using raw capacity alone. Review free capacity, health, and reserve.
- Changing workload encryption or protection to improve a ratio without security and owner approval. Preserve service requirements.
:::

:::exam-lens Exam focus
- Explain how deduplication and compression affect physical storage use.
- Interpret a data reduction ratio without treating it as a guaranteed future value.
- Include resilience policy and operational reserve in capacity decisions.
- Select evidence that supports a workload-specific capacity estimate.
:::

## Summary

- vSAN space efficiency depends on the workload's data characteristics.
- A reduction ratio describes observed data and uses vendor-specific measurement definitions.
- Resilience policies, maintenance, and rebuilds still require capacity.
- Check free space and health before approving new workloads.
- Use measured workload results to update a conservative forecast.
