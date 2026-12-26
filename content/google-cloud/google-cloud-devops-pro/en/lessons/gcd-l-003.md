---
id: gcd-l-003
exam: google-cloud-devops-pro
exam_version: Exam guide live November 23, 2026
objective_ids:
- gcd-1.1
lang: en
title: Monitoring and residency across project boundaries
summary: Build an operations view across multiple projects without confusing monitoring access, resource hierarchy
  policy, and data residency commitments.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/monitoring/settings
  title: Metrics scopes overview
  checked: '2026-12-13'
  expect:
  - A metrics scope in Cloud Monitoring lets you define the Google Cloud projects whose metric data your project
    can chart and monitor
- url: https://docs.cloud.google.com/organization-policy/restrict-locations
  title: Restrict resource locations
  checked: '2026-12-13'
  expect:
  - You can limit the physical location of a new resource with the Organization Policy Service resource locations
    constraint
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
A payment services company has production workloads in four projects and a separate operations project. The on-call team sees only the operations project’s metrics, while a compliance review asks whether a regional policy guarantees that all telemetry and application data stay in one jurisdiction. The platform lead must improve visibility and describe the actual control boundaries accurately.
:::

## What you need to know

### A metrics scope centralizes visibility

Cloud Monitoring stores time-series data in resource container projects. A metrics scope defines which projects’ metric data a scoping project can chart and monitor. By default, a project can access only its own time series. Adding monitored projects to a metrics scope supports a multi-project operational view without relocating the monitored resources or their metric data.

The scoping project is an administrative view, not a replacement for workload projects. The Monitoring Viewer role provides permissions to view time series available through the scope. To modify a metrics scope, the administrator needs the documented metrics scope administration permissions on the scoping project and each project being added. Separate view access from the ability to change the scope.

A single dashboard project can help an on-call team compare error rates across services, but the scope does not make every user an administrator of those workloads. IAM remains relevant. Decide which groups can view telemetry and which operators can edit dashboards, alerting policies, or scope membership. Keep the scoping project’s owner and lifecycle clear, because it becomes part of the production operations path.

### A location constraint is a creation control

Organization Policy constraints can restrict how supported resources are created. The `gcp.resourceLocations` constraint can limit locations for resources whose location is selectable and whose service is covered. It applies to newly created resources in the relevant hierarchy. Existing resources are not automatically moved, and the constraint does not control every global or locationless resource.

Do not claim that a location constraint is a universal data residency guarantee. Google documents that the resource location property may reflect deployment location and, for some data-containing services, storage location. However, some services may process or store data differently. The constraint does not itself establish a contractual commitment about every customer data category. Confirm the applicable service-specific residency documentation and terms for the data in scope.

This distinction matters for observability. A metrics scope controls what project data can be charted and monitored. It does not by itself define where every metric, log, trace, or exported copy is stored. Evaluate each telemetry service, bucket, sink, and destination separately. Apply access controls to the view, retention controls to the stored data, and documented location controls to supported resource creation.

### Organize for operations and audit

The scoping project can be placed in an operations folder with the monitoring team’s access policy. Monitored projects may sit in application folders and retain their own ownership. This gives operators a central view while leaving service teams responsible for their resources. A hierarchy does not automatically add projects to a metrics scope. Scope configuration and IAM must be managed explicitly.

When a workload spans projects, use consistent labels and dashboard naming so responders can distinguish service, environment, and region. Labels improve filtering and triage but do not guarantee metric coverage. Confirm that the relevant projects are included, that the signals are emitted, and that the on-call group has viewer access. Test a known time series before declaring the dashboard complete.

| Need | Appropriate mechanism | What it does not do |
|---|---|---|
| View metrics from several projects | Cloud Monitoring metrics scope | Does not move monitored resources or grant workload administration |
| Restrict creation locations for supported resources | Organization Policy location constraint | Does not relocate existing resources or cover every service/data flow |
| Limit who can view telemetry | IAM roles on relevant projects and scope | Does not select a resource’s physical location |
| Retain or export logs | Service-specific logging configuration | Does not automatically follow a metrics scope |

## How it works in practice

Choose a dedicated scoping project with an operational owner, then open **Monitoring** and configure its metrics scope to include the production projects. Follow the current configuration guide because required permissions and console steps are specific to the scoping and monitored projects. Grant the on-call group Monitoring Viewer access at the appropriate scope. Grant scope administration only to the small platform group responsible for membership changes.

Validate the result with a known metric from each monitored project. Open a dashboard or Metrics Explorer and filter by project identifier. Check a time range where the service is known to have emitted data. If one project is absent, verify that it is attached to the scope, the metric exists, and the viewer has access. Avoid treating a blank chart as proof that the service is healthy.

For location governance, inventory resource types and current locations first. Identify which data categories are subject to the requirement, and confirm how each relevant product handles location. Draft an organization policy with the permitted values, test it in a nonproduction folder, and deploy a representative workload through the same pipeline identity used in production. Review policy violation errors and any dependent resources the service attempts to create.

An illustrative `gcp.resourceLocations` policy can deny a location group. The values below are examples only. A real policy should express the organization’s approved locations and account for supported service behavior.

```yaml
name: organizations/123456789012/policies/gcp.resourceLocations
spec:
  rules:
  - values:
      deniedValues:
      - in:asia-locations
```

Before rolling out, inventory existing resources because the constraint is not retroactive. Determine whether an existing resource is out of policy and plan a service-specific migration. Some automatic child-resource creation can behave differently under this constraint, so test normal maintenance operations as well as initial deployment. A restrictive policy can block a service from creating resources it needs.

For audit evidence, keep separate records for the hierarchy policy, metrics scope membership, IAM access, and telemetry storage configuration. An auditor asking “who can see the data?” needs the access policy. An auditor asking “where is the resource created?” needs the resource location and constraint evidence. An auditor asking “where are logs retained?” needs the logging destination and service-specific documentation. Combining all three into a single statement creates false assurance.

Use staged rollout. Begin with a test folder and one representative project. Confirm that authorized teams can deploy in approved locations, unauthorized locations fail with a clear policy error, and responders can query the required telemetry. Expand to additional folders after service owners approve the effect. Record exceptions with an owner and review date instead of weakening a broad parent policy without traceability.

:::warning Common pitfalls
- **Assuming a metrics scope grants every permission.** It provides a shared query view, while IAM still controls access and administration.
- **Assuming a monitoring project stores all monitored metrics.** The scope aggregates visibility; it does not relocate the source time series.
- **Calling a location constraint a complete residency guarantee.** It covers supported resource creation behavior and has documented limitations.
- **Expecting old resources to become compliant automatically.** Inventory and migrate them using each service’s process.
- **Using one policy test identity.** Test the actual deployment principal because its permissions and workflow differ from an administrator’s.
:::

:::exam-lens Exam focus
- Choose a metrics scope when operators need a multi-project metrics view.
- Distinguish scoping project administration from monitored project ownership.
- Identify the location constraint’s nonretroactive and service-specific behavior.
- Separate telemetry visibility, IAM authorization, and data residency evidence.
:::

### Case review: Monitoring scope

A service owner says the dashboard lost a production time series after a project migration. The destination project is visible in the metrics scope, and the dashboard query still names the original metric type. Competing causes include a changed monitored-resource label, a time-range mismatch, or an ingestion delay. First test the metric in Metrics Explorer using the destination project and a narrow recent interval. Then inspect the resource labels and project identity recorded on a known-good time series. A metrics scope controls which projects can contribute monitoring data; it does not rename metrics or repair a query that filters on an obsolete project label. If the data is present under a different resource identity, update the query deliberately and preserve a before-change comparison. If it is absent, check ingestion and permissions before broadening the scope. A scope change that adds unrelated projects can mask the actual defect and expose dashboards to confusing duplicate series.

:::predict The destination project appears in the metrics scope, and Metrics Explorer shows recent points with a new project label. What is the likely correction?
Update the dashboard filter to match the observed resource labels, then compare the result against the known-good series.
:::

## Summary

- A metrics scope lets a project chart and monitor time series from selected projects.
- IAM controls who views or modifies monitoring configuration.
- Resource location policies restrict creation only for supported resources and services.
- Existing resources and service-specific data handling need separate review.
- Keep access, location, retention, and audit evidence distinct.
