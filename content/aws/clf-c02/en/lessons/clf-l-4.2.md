---
id: clf-l-4.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.2]
lang: en
title: "Billing and cost management: Budgets, Cost Explorer, Pricing Calculator, Organizations and tags"
summary: "Estimate before you build, alert before you overspend, analyze after the fact, and split one bill across many accounts and projects with AWS Organizations and cost allocation tags."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
    title: "Managing your costs with AWS Budgets (AWS documentation)"
    checked: 2026-11-24
    expect: ["AWS Budgets", "alerts"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing your costs and usage with AWS Cost Explorer (AWS documentation)"
    checked: 2026-11-24
    expect: ["Cost Explorer"]
  - url: https://docs.aws.amazon.com/pricing-calculator/latest/userguide/what-is-pricing-calculator.html
    title: "What is AWS Pricing Calculator? (AWS documentation)"
    checked: 2026-11-24
    expect: ["estimate"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/consolidated-billing.html
    title: "Consolidated billing for AWS Organizations (AWS documentation)"
    checked: 2026-11-24
    expect: ["consolidated billing"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/cost-alloc-tags.html
    title: "Organizing and tracking costs using AWS cost allocation tags (AWS documentation)"
    checked: 2026-11-24
    expect: ["cost allocation tags"]
  - url: https://docs.aws.amazon.com/cur/latest/userguide/what-is-cur.html
    title: "What are AWS Cost and Usage Reports? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Cost and Usage"]
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_introduction.html
    title: "What is AWS Organizations? (AWS documentation)"
    checked: 2026-11-24
    expect: ["service control policies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A university IT department hosts projects for 30 research groups on AWS. Each group has its own account and its own grant money. Last month one group left a GPU cluster running over a holiday weekend and spent its whole quarterly budget in four days. Nobody noticed until the invoice arrived. The IT manager gets a ticket from the finance office: "Give every group an estimate before a project starts, an alert before money runs out, a monthly report of who spent what, and one bill we can split fairly."

## What you need to know

### Before, during and after

Cost tools fit into a simple timeline. Learn which one belongs where.

| When | Question | Tool |
|---|---|---|
| **Before** building | What will this cost? | **AWS Pricing Calculator** |
| **During** the month | Are we about to overspend? | **AWS Budgets** |
| **After** the fact | Where did the money go, and what is the trend? | **AWS Cost Explorer** |
| **Detail** for analysis | Every line item, for our own reports | **AWS Cost and Usage Report** and data exports |
| **Structure** | How do we group accounts and split the bill? | **AWS Organizations**, cost allocation tags, cost categories |

### AWS Pricing Calculator

**AWS Pricing Calculator** builds an **estimate** for a planned architecture. You add services, choose Regions and enter usage, and it shows monthly and yearly cost. You can group items, save the estimate and share a link. It uses public prices, so it works before any resource exists. Each research proposal gets an estimate attached.

### AWS Budgets

**AWS Budgets** lets you set a cost or usage amount and receive **alerts** by email or Amazon SNS when actual or **forecasted** spend crosses a threshold, such as 80 percent of the monthly amount. Budget types include cost, usage, Savings Plans and Reserved Instance budgets. **Budget actions** can respond automatically, for example by applying a restrictive IAM policy or stopping specific EC2 instances. A forecast alert would have caught the GPU cluster in its first day.

### AWS Cost Explorer

**Cost Explorer** shows past cost and usage in charts and tables, with filters and grouping by service, account, Region, tag and more. It forecasts future spend and offers right-sizing and Savings Plans recommendations. Use it to answer "why did the bill grow" and "which account or tag spent the most".

### Detailed billing data

The **AWS Cost and Usage Report (CUR)** delivers the most detailed cost and usage data, line by line, to an S3 bucket. Teams query it with Amazon Athena or load it into a BI tool such as Amazon Quick for their own reports.

### AWS Organizations and consolidated billing

**AWS Organizations** groups accounts under one **management account**.

- **Consolidated billing** gives one bill and one payment method for all member accounts. Usage is combined for volume pricing tiers, and Reserved Instance and Savings Plans discounts can be shared.
- **Organizational units (OUs)** group accounts, for example "Research" and "Teaching".
- **Service control policies (SCPs)** set the maximum permissions for accounts in an OU, for example "no GPU instance types in the Teaching OU".

### Cost allocation tags

A **tag** is a key and value label, such as `project=genomics-lab`. To use tags in billing, you **activate** them as **cost allocation tags** in the Billing and Cost Management console. Activated tags appear in Cost Explorer and the Cost and Usage Report. There are two kinds:

- **AWS-generated** tags, such as `aws:createdBy`.
- **User-defined** tags, which you create and apply.

Tags are not applied to past costs, so activate them early. **Cost categories** group costs by rules, such as all accounts and tags that belong to one faculty.

## How it works in practice

The IT manager sets up the cost controls.

```text
Structure
  Management account: uni-billing (no workloads)
  OU Research: 30 group accounts
  OU Teaching: course accounts
  SCP on Teaching: deny GPU instance families
Tags (activated as cost allocation tags)
  project, grant-id, owner
Per group
  Pricing Calculator estimate attached to the proposal
  Monthly cost budget = grant amount / 12
    alert 1: actual > 50 percent  -> group lead
    alert 2: forecast > 100 percent -> group lead and IT
    action: at actual 100 percent, apply deny-new-instances policy
Monthly
  Cost Explorer report grouped by account and grant-id
  CUR to S3, Athena query for finance split
```

### Creating a budget from the CLI

```text
aws budgets create-budget --account-id 111122223333 --budget file://budget.json --notifications-with-subscribers file://alerts.json
```

The budget file sets the amount, the time unit (monthly) and the cost filters. The alerts file lists thresholds, whether each is actual or forecasted, and the email or SNS subscribers. In the console, **Budgets** then **Create budget** offers templates, including a **zero spend budget** that alerts as soon as any charge appears.

### Replaying the GPU incident

With the new setup, the GPU cluster starts on Friday evening. By Saturday morning the forecast passes 100 percent of the monthly budget, so the group lead and IT get an email. If nobody acts, the budget action applies the deny policy when actual spend reaches the budget, and new instances cannot start. The weekend costs a fraction of what it did.

### Splitting the bill

Finance receives one consolidated bill. The Cost Explorer report grouped by `grant-id` shows each grant's share, and the CUR query gives the line items auditors ask for. Untagged resources show up as "No tag", and the IT manager follows them up each month.

## Common pitfalls

- **Using Cost Explorer to prevent overspending.** It analyzes past spend; Budgets alerts and acts before the money is gone.
- **Expecting the Pricing Calculator to show actual costs.** It estimates planned costs; actual costs are in Cost Explorer and the bill.
- **Tagging resources but never activating the tags.** Only activated cost allocation tags appear in billing tools.
- **Running workloads in the management account.** Keep it for billing and governance.
- **Thinking consolidated billing merges accounts.** Accounts stay separate; only billing and discounts are combined.

## Exam focus

- Choose Pricing Calculator, Budgets, Cost Explorer or the Cost and Usage Report for a described need.
- Explain consolidated billing, volume discounts and shared savings in AWS Organizations.
- Know that cost allocation tags must be activated to appear in billing tools.
- Recognize budget alerts on actual and forecasted spend, and budget actions.
- Identify SCPs as a way to limit what accounts in an organization can do.

## Summary

- Pricing Calculator estimates before you build; Budgets alerts during the month; Cost Explorer analyzes after.
- The Cost and Usage Report gives the most detailed line-item data.
- AWS Organizations gives one bill, combined volume pricing and shared discounts across accounts.
- Cost allocation tags, once activated, split costs by project, team or grant.
- SCPs and budget actions add guardrails that stop overspending before the invoice.
