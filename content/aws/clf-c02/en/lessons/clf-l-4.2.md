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

:::brief University Research-Grant Overrun
A university runs 30 separate AWS accounts for faculty research grants. Over a holiday weekend, one lab left a GPU cluster running and burned its entire quarterly grant in four days before anyone saw the invoice. Preventing repeat surprises requires matching every phase of the billing lifecycle to the exact AWS tool: **Pricing Calculator** before launch, **AWS Budgets** during the month, **Cost Explorer** and **CUR** for analysis, and **AWS Organizations + Cost Allocation Tags** to govern and split one consolidated bill.
:::

## The billing lifecycle: Before, During, After, and Multi-Account Structure

| Stage | Operational question | Exact AWS Tool | Key exam capability |
|---|---|---|---|
| **Before building** | *"What will this planned architecture cost monthly?"* | **AWS Pricing Calculator** | Free pre-deployment **estimate** using public pricing; shareable link |
| **During the month** | *"Warn us or stop launches BEFORE we exceed our budget"* | **AWS Budgets** | Alerts on **actual** OR **forecasted** spend/usage (including **Zero-Spend Budgets**) + **Budget Actions** (apply restrictive IAM policy or stop EC2 instances automatically) |
| **After the fact** | *"Why did spend jump, and which account/tag spent the most?"* | **AWS Cost Explorer** | Interactive charts of past spend, forecasts, right-sizing, and Savings Plans recommendations |
| **Granular line items** | *"Give finance every hourly line item for Athena/BI chargeback"* | **AWS Cost and Usage Report (CUR)** | Most comprehensive, line-by-line billing CSV/Parquet delivered to S3 |
| **Multi-account billing & guardrails** | *"Combine 30 accounts onto one bill and block GPUs in student accounts"* | **AWS Organizations** | **Consolidated billing** (one bill, combined volume tier discounts, shared RI/Savings Plans), **Organizational Units (OUs)**, and **Service Control Policies (SCPs)** |
| **Cost chargeback** | *"Split spend cleanly by `grant-id` or `project`"* | **Cost Allocation Tags** & **Cost Categories** | Key-value labels (AWS-generated like `aws:createdBy` or user-defined); **MUST be activated** in Billing console (not retroactive) |

## Governing 30 accounts cleanly with AWS Organizations

Keep the **management account** strictly for billing and governance (never run production workloads in it), organize member accounts into **OUs** (`Research`, `Teaching`), and attach **Service Control Policies (SCPs)** to set maximum permission guardrails (for example, denying GPU instance types across the entire `Teaching` OU).

Remember two critical **Cost Allocation Tag** facts tested repeatedly on CLF-C02:
1. Applying a tag to an EC2 instance does **not** automatically make it appear in Cost Explorer or CUR; an administrator must **activate** that tag key as a **cost allocation tag** in the Billing and Cost Management console.
2. Cost allocation tags are **not applied retroactively** to past invoices, so activate your standard keys (`project`, `grant-id`, `owner`) on day one.

```bash
# Create a monthly budget with actual & forecasted alerts
aws budgets create-budget \
  --account-id 111122223333 \
  --budget file://budget.json \
  --notifications-with-subscribers file://alerts.json
```

```text
University FinOps guardrail layout:
- Organizations: uni-billing (mgmt account, zero workloads) -> OU Research (30 accts) + OU Teaching (SCP: deny GPUs)
- Tags activated: project, grant-id, owner (activated as cost allocation tags before workloads launch)
- Per-lab Budget: 50% actual alert -> 100% forecast alert -> 100% actual Budget Action (deny new EC2 launches)
- Monthly split:  Cost Explorer by grant-id + CUR in S3 queried by Athena for finance chargeback
```

:::predict Predict before checking: a researcher tags 40 EC2 instances with `grant-id=bio-2026` on Monday, then opens **AWS Cost Explorer** on Friday and cannot group costs by `grant-id`. What step was missed, and will last month's costs appear under `grant-id` once fixed?
**The `grant-id` tag was never activated as a Cost Allocation Tag in the Billing console.** Once activated, future usage will group under `grant-id`, **but past costs will NOT be tagged retroactively**.
:::

:::warning Billing and cost-management exam traps
- **Using Cost Explorer to send automated threshold alerts**: **Cost Explorer** analyzes historical spend and trends; **AWS Budgets** triggers actual/forecasted alerts and automated **Budget Actions**.
- **Thinking Consolidated Billing merges AWS accounts into one**: member accounts remain isolated security/resource boundaries; consolidated billing combines only payment, volume tiers, and RI/Savings Plan discounts.
- **Expecting Pricing Calculator to display current actual spend**: Pricing Calculator estimates *planned* workloads; actual spend lives in **Cost Explorer** and **CUR**.
:::

:::exam-lens CLF-C02 Domain 4 (clf-4.2) checkpoints
- Nail the timeline: **Pricing Calculator** (estimate before build) -> **AWS Budgets** (actual/forecast alerts + Budget Actions during month) -> **Cost Explorer** (analyze past spend & trends) -> **Cost and Usage Report (CUR)** (most detailed line-item data to S3).
- Know **AWS Organizations**: **consolidated billing** (1 bill, volume tiers, shared RI/SP discounts), **OUs**, and **SCPs** (maximum permission guardrails).
- Remember **Cost Allocation Tags** (AWS-generated vs user-defined) **must be activated** and are **not retroactive**.
:::
