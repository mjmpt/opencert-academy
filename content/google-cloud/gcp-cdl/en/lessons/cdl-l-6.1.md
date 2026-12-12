---
id: cdl-l-6.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-6.1]
lang: en
title: "Controlling cloud costs: CapEx to OpEx, financial governance, the resource hierarchy and consumption controls"
summary: "How the move to cloud shifts CapEx to OpEx and changes TCO, who should manage cloud costs, how people, process and technology keep spend in check, how the resource hierarchy helps, and which tools control consumption."
origin: ai-draft
sources:
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "Resource hierarchy (Resource Manager documentation)"
    checked: 2026-11-24
    expect: ["organization", "folders", "projects"]
  - url: https://cloud.google.com/billing/docs/how-to/budgets
    title: "Create, edit, or delete budgets and budget alerts (Cloud Billing documentation)"
    checked: 2026-12-12
    expect: ["threshold", "forecasted"]
  - url: https://cloud.google.com/docs/quotas/overview
    title: "Cloud Quotas overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["quota"]
  - url: https://cloud.google.com/billing/docs/reports
    title: "View your Cloud Billing reports and cost trends (Cloud Billing documentation)"
    checked: 2026-11-24
    expect: ["reports"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["Spot VMs"]
  - url: https://cloud.google.com/blog/products/compute/introducing-dynamic-workload-scheduler
    title: "Introducing Dynamic Workload Scheduler (Google Cloud blog)"
    checked: 2026-11-24
    expect: ["Dynamic Workload Scheduler", "Flex Start"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

Six months after moving to Google Cloud, an online education company gets a bill 40% higher than planned. Finance cannot tell which team caused it. A test environment ran large VMs all weekend. A data science project trained models on expensive GPUs with no end date. Nobody received a warning. The CFO sends an email to the CTO with the subject line "Who owns the cloud bill?" and asks for a cost control plan by the next steering committee.

## What you need to know

### From CapEx to OpEx

**Capital expenditure (CapEx)** is money spent up front on long-lived assets, such as servers, storage arrays and datacenter space. You buy for expected peak, then depreciate the assets over years. **Operational expenditure (OpEx)** is ongoing spending on services as you use them, such as a monthly cloud bill.

Moving to the cloud shifts most IT spend from CapEx to OpEx. That brings clear benefits: no large purchases, no paying for idle capacity, and spend that can follow demand. It also brings a new risk: spending is easy to start and easy to forget. In a datacenter, a project needed a purchase order for hardware. In the cloud, an engineer can start an expensive resource in a minute.

### Total cost of ownership (TCO)

**TCO** is the full cost of running a workload over time, not just the price of servers. On premises, TCO includes hardware, software licenses, power, cooling, space, staff, maintenance and refresh cycles. In the cloud, much of that is in the service price, and the remaining costs are your usage, licenses and the people who run and optimize it. A fair comparison counts all of these on both sides. Cloud TCO is often lower, but only when usage is managed.

### Cloud financial governance

Google recommends treating cost as a shared responsibility with clear ownership:

- **Identify who manages cloud costs**: typically a central team (often called a FinOps or cloud cost team) that sets policy and tools, with finance, technology and business owners each accountable for their part. Each project should have an owner who answers for its spend.
- **Use Google Cloud's cost management tools**: Cloud Billing reports, budgets and alerts, billing export to BigQuery for detailed analysis, labels to tag costs by team or product, and recommendations for idle or oversized resources.

### People, process and technology

Cost control needs all three:

- **People**: engineers who see the cost of their choices, finance partners who understand cloud pricing, and leaders who sponsor the effort. Training and shared goals matter.
- **Process**: regular cost reviews, budgets per team, tagging rules, approval for expensive resources, and clean-up of unused resources.
- **Technology**: the tools that enforce and report, such as budgets, quotas, labels and reports.

A tool without a process is ignored. A process without people who care is a checklist nobody follows.

### The resource hierarchy

Google Cloud organizes resources in a parent-child hierarchy:

- **Organization node**: the root, tied to the company's domain.
- **Folders**: optional groups, often per department, business unit or environment. Folders can contain folders.
- **Projects**: the base unit for enabling services, managing resources and billing. Every resource belongs to one project.
- **Resources**: VMs, buckets, databases and so on.

Benefits the exam names:

- **Access control**: grant IAM roles at the level that fits.
- **Inheritance and propagation**: policies set on the organization or a folder flow down to everything below, so a rule set once applies everywhere.
- **Security and compliance**: organization policies (such as allowed regions) apply consistently.
- **Visibility and auditing**: costs and logs can be viewed per project or folder, which shows who spends what.

### Controlling consumption

| Tool | What it does | Example |
|---|---|---|
| Resource quotas | Limit how much of a resource a project can use; Google uses quotas to keep usage fair and reduce spikes, and you can lower them yourself | Cap GPUs in the sandbox project |
| Alerts-only budgets and threshold rules | Notify when actual or forecasted spend crosses a percentage of a budget | Alerts at 50%, 90% and 100% (the defaults when a budget is created) |
| Spend cap budgets (supported services only) | Limit project usage when a configured cap is reached | Reduce usage for supported services |
| Cloud Billing reports | Show cost trends by project, service, SKU and label | Find the weekend VM spike |
| Dynamic Workload Scheduler | Get scarce GPU and TPU capacity for a job, with Flex Start and Calendar modes | Schedule model training efficiently |
| Spot VMs | Deeply discounted VMs that can be preempted | Batch jobs and tests that can restart |

Alerts-only budgets notify; they do not stop usage or billing. Spend cap budgets are a separate feature for supported services and limit project usage. For other automated responses, teams can connect budget notifications to Pub/Sub. Custom automation is separate from the budget and should not be treated as a guaranteed hard spending cap.

## How it works in practice

The CTO presents a cost control plan to the steering committee.

```text
Hierarchy
  Organization: example-edu.com
    Folder: production   -> projects per product
    Folder: non-prod     -> dev, test projects
    Folder: data-science -> one project per experiment
Ownership
  every project has an owner label and a cost-center label
  FinOps lead (finance + platform) runs a monthly cost review
Budgets
  per folder; alerts at 50%, 90%, 100% actual, and 110% forecasted
  alerts go to the project owner and the FinOps lead
Quotas
  data-science: GPU quota set to what the approved plan needs
  non-prod: lower CPU quota than production
Process
  non-prod VMs stop at 20:00 and on weekends (scheduled)
  GPU training: plan through Dynamic Workload Scheduler; Spot VMs for retryable jobs
Reporting
  Cloud Billing reports by label; billing export to BigQuery for dashboards
```

### Finding last month's causes

Cloud Billing reports filtered by project show the test project's weekend spike. The data science project had no budget and no quota. Both now have owners, budgets and limits.

### The next month

Alerts at 50% reach the data science lead mid-month. The team pauses a low-value experiment. Non-prod VMs stop overnight. The bill lands within 5% of plan, and finance can explain every major line.

## Common pitfalls

- **Assuming OpEx means automatically cheaper.** Unmanaged usage can cost more than the old datacenter.
- **Treating an alerts-only budget as a spend cap.** Use a spend cap budget where supported, or use quotas and carefully designed automation for other limits.
- **No owner per project.** Spend without an owner is spend nobody controls.
- **Skipping labels.** Without labels, you cannot split cost by team or product.
- **Using Spot VMs for work that cannot be interrupted.** They can be preempted at any time.
- **Ignoring inheritance.** Set common policies at the organization or folder level instead of per project.

## Exam focus

- Explain how cloud shifts CapEx to OpEx and what that does to TCO.
- Describe cloud financial governance: who manages costs and which tools help.
- Recognize the role of people, process and technology in cost control.
- Describe the resource hierarchy (organization, folders, projects, resources) and its benefits.
- Choose quotas, budget thresholds, Billing reports, Dynamic Workload Scheduler or Spot VMs to control consumption.

## Summary

- Cloud turns large up-front CapEx into pay-as-you-go OpEx.
- TCO compares all costs over time, not just hardware.
- Give every project an owner and run regular cost reviews.
- The hierarchy lets policies and access flow down and shows cost by folder and project.
- Quotas limit specific resources, alerts-only budgets notify, spend cap budgets limit usage for supported services, and reports explain.
- Dynamic Workload Scheduler and Spot VMs make compute spend more efficient.
