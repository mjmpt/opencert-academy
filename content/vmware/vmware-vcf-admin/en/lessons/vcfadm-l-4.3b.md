---
id: vcfadm-l-4.3b
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.3]
title: "Interpret metrics, properties, views, reports, and dashboards"
summary: "Use object context and time-aligned evidence to turn VCF Operations data into an operational decision."
scenario: "A service owner reports slow application response after a workload move. The operations team must determine whether host contention, datastore pressure, or a stale dashboard explains the symptoms."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["a vcf fleet is a new vcf 9.0 term", "multiple instances of vcf can be deployed"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/07/28/planning-a-successful-vmware-cloud-foundation-9-0-deployment/
    title: "Planning a Successful VMware Cloud Foundation 9.0 Deployment"
    checked: 2026-12-18
    expect: ["each workload domain is built with its own vcenter server", "a single instance of vcf operations and a single instance of vcf automation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
A service owner reports that an application became slow after its virtual machines were moved to another workload domain. The operations team opens a dashboard that shows several red indicators, but the chart time range ends before the reported incident. The ticket asks whether a host, datastore, or network issue caused the delay and requests evidence for a change review.

The operator must build a defensible explanation from monitored objects and time-aligned data. A metric is a measurement over time. A property describes an object's current or discovered characteristic. A view selects and presents data for a purpose. A report preserves or distributes selected information. A dashboard brings several visualizations together for rapid situational awareness. These artifacts are related, but they answer different questions.
:::

## What you need to know

### Read a metric in context

Metrics are time-series observations, such as a utilization value, a latency measurement, or an available-capacity measure. A single data point has limited meaning. Interpret the metric with its unit, collection interval, object, aggregation, and time range. A host-level average can conceal a short spike or an imbalanced VM. A percentage can look healthy while the absolute capacity behind it is too small for a workload. Always identify what the metric measures and how it was aggregated before comparing it with a threshold.

Use the same incident window across related charts. If the application slowdown began at 10:15, compare host, VM, datastore, and network observations around 10:15. A chart that ends at 10:00 cannot explain the event. Check collection freshness as well. A gap may indicate missing telemetry or an object that stopped reporting, not a period with no activity. Preserve the time range and object scope in notes or screenshots so another operator can reproduce the analysis.

### Use properties to establish identity and scope

Properties describe an object rather than its changing performance. Examples include object name, parent relationship, cluster membership, configured capacity, or tags. They help confirm that the selected VM belongs to the expected workload domain and host cluster. Properties can also support grouping and filtering in views. They should not be mistaken for live utilization. A configured memory value is not proof that memory is currently consumed, and a parent relationship may be stale if discovery has not completed.

Before interpreting a chart, verify the object and its relationships. Similar VM names across test and production environments create a common investigation error. Confirm identifiers and parent objects, then compare the selected object with the service record. If the expected object is missing, verify inventory registration and collection before concluding that it has no metrics.

### Choose the right presentation

A view answers a defined question by selecting and organizing object data. A table view can help compare many objects and their properties. A chart view can show change over time. A report packages selected information for review or distribution. A dashboard combines multiple widgets so an operator can see related signals together. The design should start with the decision the reader needs to make, not with a desire to display every available metric.

Dashboards are useful for fast orientation, but they can mislead when widgets use different object scopes, stale time windows, or unclear units. Label the scope, time range, and units. Keep a focused dashboard for a service or operational role. Use a drill-down view for investigation, and create a report when reviewers need a repeatable record. A dashboard snapshot is not a substitute for an incident timeline or change evidence if it omits the underlying interval and object identity.

| Artifact | Best question | Review before relying on it |
|---|---|---|
| Metric chart | How did a measurement change over time? | Unit, aggregation, interval, object, time range, collection freshness |
| Object properties | What is this object and how is it related? | Identity, parent scope, discovery freshness, configured versus observed value |
| View | Which objects or values match this investigation? | Filters, grouping, selected columns, scope and exclusions |
| Report | What repeatable evidence should be shared or retained? | Generation time, parameters, included objects, audience and retention |
| Dashboard | What should the operator notice first? | Widget scope, time alignment, labels, thresholds and ownership |

### Compare signals instead of guessing at cause

One metric rarely establishes root cause. High host CPU may coincide with application latency, but the correlation alone does not prove that the host caused it. Check whether the time series overlap, whether the affected VM shares the host, and whether other evidence supports the hypothesis. A datastore latency change may affect several VMs. A network symptom may appear at the VM edge while host and storage metrics remain stable. Properties and relationships help identify the common parent or path.

Use evidence to narrow the next action. If multiple VMs on one host show a synchronized increase in ready time while other hosts remain stable, investigate host contention and placement. If VMs across hosts using one datastore show a matching latency increase, investigate storage. If only one VM is affected, validate its properties, guest observations, and application dependencies before changing shared infrastructure. These are investigation patterns, not automatic diagnoses. Confirm with the relevant component data and service owner.

### Design for repeatable operations

An operational view should be reproducible by another authorized operator. Record its filters, object scope, time range, and purpose. Name reports by service and review period. For dashboards, define who owns thresholds and who responds to a warning. A threshold without an owner creates noise. A report distributed outside its intended audience may expose infrastructure details, so follow access and information-handling rules.

The fleet context matters in a multi-instance environment. A dashboard that spans a fleet can simplify comparison, but administrators must still distinguish the instance and workload domain behind each object. Preserve these dimensions in labels or columns. When comparing regions, account for different capacity baselines and operating schedules rather than assuming one global threshold fits every component.

## How it works in practice

The incident starts at 10:15. The team examines the affected VM and a healthy peer from the same application group.

1. Confirm the VM identity, parent workload domain, cluster, host, datastore, and region from its properties. Compare the identifiers with the service ticket.
2. Set a common interval that covers the reported start time and recovery. Confirm charts have current data and use a comparable aggregation.
3. Compare VM-level symptoms with host CPU and memory, datastore latency and capacity, and relevant network indicators. Keep units visible and avoid mixing percentages with absolute values.
4. Add a healthy peer and another workload on the same host or datastore. This helps distinguish a shared component issue from a VM-specific issue.
5. Build a view that lists affected objects, their parent scope, and the measurements relevant to the hypothesis. Check that filters do not exclude the comparison objects.
6. Put the key time-series widgets on a focused incident dashboard with explicit scope and time labels. Use it for orientation, then drill down to the underlying data.
7. Generate a report with the affected objects, selected interval, and findings for the change review. Record the report generation time and the operator who captured it.
8. State the conclusion at the strength supported by the evidence. For example, “latency rose on VMs using datastore D during the incident interval” is more defensible than “the datastore caused the outage” unless other evidence confirms causation.

This process turns broad monitoring data into a traceable investigation. It also exposes data-quality problems early. If the object is misidentified, collection is stale, or chart scopes differ, pause the diagnosis and correct the evidence set before recommending remediation.

:::predict At 10:15 one VM reports increased latency. Its host average is unchanged, and a second VM on the same datastore shows a matching latency rise. What is the strongest supported next step?
Investigate the shared datastore path over the same interval and verify object identity, metric units, aggregation, and collection freshness. The peer correlation supports a shared dependency hypothesis, while the unchanged host average weakens a host-wide explanation. It still does not prove datastore causation.
:::

```oca-lab
{
  "id": "vcfadm-43b-metric-triage-branch",
  "title": "Test a shared latency hypothesis",
  "type": "branch",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "At 10:15 VM app-17 latency rises. A peer VM on datastore ds-04 rises at the same time. The host average remains steady. What should be compared next?",
      "choices": [
        {
          "label": "Move app-17 to another host immediately because the host is implicated.",
          "verdict": "avoid",
          "outcome": "The action skips evidence while the host average is steady.",
          "explain": "Current observations do not isolate the host, and a placement change adds risk without confirming cause."
        },
        {
          "label": "Verify both VM identities and compare ds-04 latency and capacity over the same interval and aggregation.",
          "verdict": "best",
          "outcome": "The shared dependency hypothesis is tested with aligned evidence.",
          "explain": "The peer pattern makes the datastore a useful next scope; identity and time alignment guard against a misleading comparison.",
          "next": "conclusion"
        }
      ]
    },
    "conclusion": {
      "prompt": "The aligned chart shows ds-04 latency increased for both VMs, while other datastores remained steady. What conclusion belongs in the incident record?",
      "choices": [
        {
          "label": "Record that latency increased on VMs using ds-04 during the incident window, then investigate that path for causation.",
          "verdict": "best",
          "outcome": "The statement matches evidence strength and sets a focused next step.",
          "explain": "The pattern supports a shared-path investigation but does not prove ds-04 caused application latency."
        },
        {
          "label": "State that ds-04 caused the incident and close the investigation.",
          "verdict": "avoid",
          "outcome": "The conclusion overstates correlation as causation.",
          "explain": "The chart establishes timing and association. Additional component evidence is needed to establish cause."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Reading a metric without checking unit, aggregation, scope, or time range. Align these before comparing signals.
- Treating configured properties as live measurements. Separate configuration facts from time-series observations.
- Using a dashboard with mixed scopes and stale widgets. Label and align the data, then drill down.
- Assuming correlation proves root cause. Compare peers and related components, then state only what the evidence supports.
- Creating a view whose filters silently omit affected objects. Review exclusions with a known test object.
- Sending reports without confirming audience and information-handling requirements. Limit distribution and preserve parameters.
:::

:::exam-lens Exam focus
- Distinguish metrics from object properties and relate both to the selected inventory scope.
- Select a view, report, or dashboard according to the operational question.
- Validate timestamps, units, aggregation, filters, and object relationships before drawing conclusions.
- Use correlated observations to guide investigation without overstating causation.
:::

## Summary

- Metrics are time-based observations. Properties describe object identity or configuration.
- Views select data, reports preserve a repeatable presentation, and dashboards combine signals for rapid orientation.
- Reliable comparisons use aligned time ranges, consistent scope, clear units, and fresh collection.
- Fleet and instance context should remain visible in operational reporting.
- Evidence should support the conclusion and the next action without claiming more than it proves.
