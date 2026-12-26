---
id: vcfadm-l-4.3f
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.3]
title: "Operate vSAN storage with VCF Operations"
summary: "Correlate vSAN health, performance, and capacity views to plan storage operations."
scenario: "An application reports increased latency while a vSAN cluster is approaching a capacity threshold."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/08/07/holistic-views-for-vsan-clusters-using-vcf-operations/
    title: "Holistic Views for vSAN Clusters using VCF Operations"
    checked: 2026-12-18
    expect: ["monitor vSAN storage", "new views and dashboards", "performance viewing capabilities"]
  - url: https://blogs.vmware.com/cloud-foundation/2026/02/06/why-vcf-9-0-improves-it-operations-and-management/
    title: "Why VCF 9.0 Improves IT Operations and Management"
    checked: 2026-12-18
    expect: ["vSAN cluster health", "IOPS and latency", "capacity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
An application owner reports that database requests have become slower. At the same time, a capacity review shows that the vSAN cluster is approaching its planned operating threshold. The storage administrator must determine whether the latency symptom is related to storage health, performance, workload demand, or capacity pressure. The change team also wants to know whether it should rebalance workloads, add storage, or wait for further evidence.
:::

## What you need to know

### Unified storage visibility

VCF Operations provides storage views that help an operator review vSAN cluster health, cluster type, performance, and capacity. In VCF 9, these storage views bring information into VCF Operations dashboards that otherwise might require opening individual vCenter screens. This supports a broader operational view, but the administrator still needs to interpret the metrics in the context of a workload and time interval.

Health, performance, and capacity describe different conditions. Health findings indicate component or object conditions that may affect availability or compliance with the intended storage configuration. Performance metrics such as IOPS and latency help characterize workload behavior. Capacity views show consumption and remaining space in the context of the cluster. A single red or yellow signal does not automatically identify root cause. Correlate related findings and inspect the affected objects.

| View | What it helps answer | Example evidence |
|---|---|---|
| Health | Is a component or storage object reporting a condition? | Cluster health finding and affected object |
| Performance | Is the workload experiencing latency or unusual demand? | IOPS, latency trend, time correlation |
| Capacity | How much space is consumed and what is the trend? | Consumed capacity, growth, planned reserve |
| Inventory | Which cluster and storage objects are involved? | Cluster type, hosts, objects, workload placement |

### Interpret performance with context

IOPS is a measure of input and output activity. Latency reflects the time required for an operation. Neither metric explains an application issue alone. Compare the incident time with the normal baseline, workload changes, and storage health findings. Determine whether the delay affects one virtual disk, multiple VMs, or an entire cluster. A cluster-wide pattern suggests a shared condition, while one affected workload may indicate its own demand or configuration.

Check for concurrent activity such as backups, large deployments, policy changes, resynchronization, or maintenance. These events can coincide with a performance symptom. The task is to verify correlation, not to assume any one activity is always harmful. Consult the current product documentation for the exact meaning of a reported metric or health finding. Avoid inventing universal thresholds where the vendor does not publish them.

Storage policy also matters. A workload's assigned policy determines its intended storage characteristics. If a VM is noncompliant or its policy has changed, investigate the policy status and object placement. Do not edit a storage policy merely to clear an alert. Understand the requirement and its effect on availability, capacity use, and recovery behavior first.

### Capacity operations

Capacity management includes current consumption, expected growth, operational reserve, and planned maintenance. A utilization percentage is a signal, not a complete expansion decision. Review growth rate and workload forecast. Confirm which objects consume capacity and whether the cluster has pending maintenance or resynchronization activity. The operator should plan before capacity becomes an availability problem.

A capacity action can include rightsizing or relocating workloads, cleaning up unused resources, changing a supported policy, or adding capacity through the approved lifecycle process. Each option has a different risk. Deleting a disk or changing protection characteristics may affect recovery. Adding capacity may require platform lifecycle coordination. Validate policy and support guidance before taking action.

### Evidence-led storage changes

For an incident, identify the impacted workload, object, cluster, and time window. Capture relevant health, performance, and capacity observations before changing configuration. Compare a healthy peer. If an action is required, define the expected metric change and rollback or escalation condition. After the action, monitor the same workload and confirm the application owner sees improvement.

## How it works in practice

A database VM reports higher write latency, and the cluster's capacity trend has accelerated. The storage administrator checks the following evidence.

1. Record the VM, virtual disk, cluster, incident window, application impact, and recent change activity.
2. In VCF Operations, open the relevant storage views. Review vSAN cluster health, performance, capacity, and cluster inventory for the affected time window.
3. Compare current IOPS and latency with the same workload's normal period. Look for correlated health findings or changes in demand.
4. Check whether other VMs on the cluster show similar latency. If only the database VM is affected, review its storage policy compliance and workload-specific behavior.
5. Review capacity consumption and trend. Identify large consumers, expected growth, and any maintenance or resynchronization activity that may affect usable headroom.
6. Confirm whether the VM's assigned storage policy is compliant. Do not change the policy until the application and availability requirements are understood.
7. Consider low-risk capacity actions first, such as identifying unused resources through the normal owner approval process. For expansion or lifecycle changes, follow the supported VCF procedure.
8. Agree on a measurable validation with the application owner. Compare latency and application response after the action, while watching the same health and capacity views.
9. Record the decision, evidence, and follow-up capacity review date in the operations ticket.

For example, if the dashboard shows a capacity trend but no correlated health issue, and several VMs exhibit similar latency during a known workload peak, the team should investigate demand and reserve planning before attributing the issue to a failed disk. If one object reports a health finding and the affected VM shares that object, the administrator can focus on the specific storage condition and follow the documented remediation guidance.

Plot the VM’s write latency beside that of a peer using the same storage during the complaint. Check the write rate, outstanding operations and recent workload changes. Record the capacity forecast separately so a genuine planning issue is tracked even if it does not explain today’s latency.

:::predict One VM reports slow writes, while cluster latency and health remain stable and capacity is near the planning threshold. Is immediate cluster remediation supported?
No. Investigate the VM workload and guest path for the current incident, while opening a separate capacity plan based on the observed trend.
:::

:::warning Common pitfalls
- Treating capacity, performance, and health as interchangeable. Review each view and correlate findings.
- Using a single snapshot to explain a trend. Compare the incident window with a representative baseline.
- Assuming high IOPS always means a fault. Relate demand to the workload and latency.
- Changing a storage policy just to clear a compliance signal. Preserve the workload's intended protection requirements.
- Waiting until capacity is exhausted to plan expansion. Review trends and reserve early.
- Taking destructive cleanup action without owner approval. Verify object ownership and recovery impact.
:::

:::exam-lens Exam focus
- Locate vSAN health, IOPS, latency, and capacity information in VCF Operations.
- Correlate storage metrics with workload symptoms and recent activity.
- Distinguish capacity planning from performance troubleshooting.
- Choose evidence-led actions and validate them with the affected workload.
:::

## Summary

- VCF Operations provides a unified view of vSAN health, performance, and capacity.
- Metrics need workload, baseline, and time context.
- Storage policy compliance and capacity findings require separate interpretation.
- Plan capacity using trend, growth, reserve, and maintenance evidence.
- Validate storage changes with the workload owner and record the result.
