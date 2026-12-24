---
id: clf-l-4.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.2]
lang: en
title: "AWS billing control: estimate, alert, analyze, and allocate"
summary: "Choose Pricing Calculator for planning, Budgets for thresholds, Cost Explorer for analysis, and activated cost allocation tags for chargeback across accounts."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
    title: "Managing your costs with AWS Budgets (AWS documentation)"
    checked: 2026-12-24
    expect: ["actual", "forecasted", "budgeted amount"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing your costs and usage with AWS Cost Explorer (AWS documentation)"
    checked: 2026-12-24
    expect: ["view and analyze your costs and usage", "forecasted costs"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/pricing-calculator.html
    title: "Generating estimates with Pricing Calculator (AWS documentation)"
    checked: 2026-12-24
    expect: ["estimate your planned cloud costs", "purchase commitments"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-controls.html
    title: "Configuring budget actions (AWS documentation)"
    checked: 2026-12-24
    expect: ["run an action on your behalf", "manual approval"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/activating-tags.html
    title: "Activating user-defined cost allocation tags (AWS documentation)"
    checked: 2026-12-24
    expect: ["management account", "up to 24 hours"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/consolidated-billing.html
    title: "Consolidated billing for AWS Organizations (AWS documentation)"
    checked: 2026-12-24
    expect: ["consolidated billing"]
  - url: https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html
    title: "Control Your AWS Costs (AWS tutorial)"
    checked: 2026-12-24
    expect: ["Monthly cost budget", "budgeted amount"]
  - url: https://aws.amazon.com/terms/
    title: "AWS Site Terms"
    checked: 2026-12-24
    expect: ["CC-BY-SA-4.0"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["billing", "budget", "cost management"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/budgets/describe-budget.html
    title: "AWS CLI reference: describe-budget"
    checked: 2026-12-24
    expect: ["--account-id", "--budget-name"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Research grant cost surprise
A university has thirty AWS member accounts for separate research grants. After a holiday weekend, one lab discovers that an experimental GPU job ran longer than expected. Finance needs to estimate a planned replacement, alert the lab before an overrun, explain the bill after the month closes, and allocate spend by grant. Each question needs a different tool. The university wants a read-only review and a safe training walkthrough. No one should create a real budget, attach an action, or change account billing settings during this lesson.
:::

## Use the right tool at each billing stage

| Question in the ticket | Tool | What it provides | What it does not do |
|---|---|---|---|
| “What could this planned architecture cost?” | **AWS Pricing Calculator** | A modeled estimate from selected services, Regions, usage, discounts, and purchase assumptions. | It does not show the account’s actual invoice or guarantee actual usage. |
| “Are actual or forecasted costs approaching our threshold?” | **AWS Budgets** | Cost, usage, reservation, and Savings Plans thresholds, with alerts and optional budget actions. | A budget is not a hard spend cap. A notification can arrive after more usage accrues. |
| “Which account, service, Region, or tag drove last month’s change?” | **AWS Cost Explorer** | Interactive views, filters, groupings, trends, and forecasts for cost and usage data. | It is not the tool that sends the budget’s threshold notification. |
| “Which detailed line items support chargeback?” | **AWS Cost and Usage Report (CUR) or Data Exports** | Detailed billing and usage data delivered for reporting and analysis. | It does not replace setting a budget or selecting a threshold. |
| “How are accounts grouped and billed?” | **AWS Organizations** | Member accounts, organizational units, consolidated billing, and policy guardrails. | Consolidated billing does not merge the member accounts’ resources or permissions. |
| “Which grant owns a resource’s share of cost?” | **Cost allocation tags or account tags** | Activated cost dimensions for grouping eligible billing records. | A normal resource tag is not automatically an active billing dimension. |

Use Pricing Calculator before a change request. Use Budgets while usage is accumulating. Use Cost Explorer to investigate after the billing dataset updates. Use CUR or Data Exports when finance needs detailed rows for its own reporting. An organization can use all of these together, but each serves a different decision.

## Estimate before provisioning

The lab requests a replacement compute cluster with a database, storage, and outbound delivery. The estimator records the Region, instance family and count, expected hours, storage volume, data transfer, and any planned Savings Plan or Reserved Instance coverage. It saves an estimate link and attaches the input assumptions to the architecture ticket. A second reviewer checks whether the estimate includes every service and whether the term or commitment assumptions reflect the proposal.

An estimate is a model, not an invoice. Usage can differ from the forecast, prices and discounts can change, and the modeled architecture may omit data movement, support, or software charges. To compare alternatives, change one assumption at a time: a smaller instance, shorter operating schedule, different storage tier, or a compute commitment. If an option appears cheaper only because the estimate omitted database I/O or internet egress, the proposal is incomplete. Keep the saved link and assumption table so a later Cost Explorer report can be compared with the same scope.

## Configure a budget as an alerting control

The official tutorial shows a **Use a template (simplified)** path and a **Monthly cost budget** template. A learner can inspect the real controls below without submitting a form. The demonstration values and email address are from the source image, and they are illustrative only. Do not copy them into an AWS account. The default **$100.00** value is not a spending limit, a grant limit, or an approval to spend. The demonstration screenshot displays alert settings at 85% actual, 100% actual, and 100% forecasted.

The training walkthrough highlights one control at a time. First inspect the simplified template path, then the monthly cost template, then the budget amount field and the alert summary. The instructions stop at reading the form. In a real organization, an authorized billing administrator would need to define the scope, correct recipients, cost filters, notification thresholds, and any approved action before saving. A finance alert can be scoped to an account, service, tag, or other supported dimension. The training screenshot shows all services in scope, so a real grant budget must explicitly verify that its intended scope is represented.

```oca-walkthrough
{
  "id": "clf-l-4-2-monthly-budget-template",
  "mode": "screen",
  "platform": "AWS Billing and Cost Management: AWS Budgets",
  "title": "Read a monthly cost budget template without submitting it",
  "trademark": "Screenshots originate in the AWS Control Your AWS Costs tutorial. Crops remove the console header and vendor marks and are adapted under CC BY-SA 4.0. Copyright Amazon Web Services. AWS and AWS Budgets are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is independent of AWS.",
  "steps": [
    {
      "label": "Inspect the simplified template path",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "Budget setup with the Use a template simplified option selected",
      "hotspots": [{"x": 2.31, "y": 13.55, "w": 47.06, "h": 17.29}],
      "note": "Read the selected Use a template (simplified) choice. This walkthrough is visual only. It does not create or save a budget."
    },
    {
      "label": "Find Monthly cost budget",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "Monthly cost budget template selected among AWS budget templates",
      "hotspots": [{"x": 50.63, "y": 58.64, "w": 47.06, "h": 17.52}],
      "note": "The Monthly cost budget template is for a recurring monthly cost target. Selecting it in this image is not an account action."
    },
    {
      "label": "Read the amount field",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "Budgeted amount field showing the illustrative value 100.00",
      "hotspots": [{"x": 2.31, "y": 40.84, "w": 62.71, "h": 6.30}],
      "note": "The displayed 100.00 is an example value from the tutorial. It is not a cap and does not authorize spending."
    },
    {
      "label": "Inspect default alert thresholds",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "Informational summary showing actual and forecast alert thresholds",
      "hotspots": [{"x": 2.42, "y": 82.63, "w": 95.06, "h": 13.74}],
      "note": "The template summary shows actual spend at 85% and 100%, plus forecasted spend at 100%. A notification is not a hard spending stop."
    }
  ]
}
```

### Set an alert and keep the production boundary explicit

For an approved research grant, finance might review an actual cost alert at 70% of the monthly target and a forecast alert at 90%. The thresholds are policy choices, not universal AWS defaults. A forecast needs enough historical usage data and can change as new usage arrives. Budget data is not instantaneous, so spend can continue to accrue before or after a threshold notice. A project may choose to configure an action, but an action requires a role, a specific target and an explicit policy decision. Some actions can apply a restrictive IAM policy or target selected EC2 or RDS resources; they should not be added casually to a training example.

Before approval, verify the payer or account scope, grant filter, email subscription, and the threshold type. A positive acceptance check is that the saved budget’s scope and recipient match the signed change ticket and the console shows the expected cost type and period. A negative check is to search for the same grant in Cost Explorer and confirm that an unactivated tag is not mistakenly treated as a valid cost allocation dimension. If the recipient is wrong or the budget includes every account instead of one grant, stop and correct the design before any save action.

## Read back the saved budget

In an authorized training account, the following read checks the named budget and reports its configured period and amount. The account ID and response are fixtures. The limit in this example is a configured threshold. Verify filters and notifications separately, then record the budget name and review date in the grant ticket.

```bash
aws budgets describe-budget \
  --account-id 111122223333 \
  --budget-name research-training-monthly \
  --query 'Budget.{Name:BudgetName,Limit:BudgetLimit,Period:TimeUnit}' \
  --output json
```

```json
{
  "Name": "research-training-monthly",
  "Limit": {"Amount": "2000", "Unit": "USD"},
  "Period": "MONTHLY"
}
```

## Analyze spend and allocate it across accounts

After the month’s data refreshes, the university groups Cost Explorer by service and linked account, then filters for the research tag. It compares current month to the previous month, checks the date granularity, and asks whether the GPU increase came from a planned experiment or a forgotten worker. Cost Explorer supports visual analysis and forecasts; a finance analyst can use CUR or a data export for detailed line items and a separate Athena report. Preserve the report filters and date range so another reviewer can reproduce the finding.

In AWS Organizations, the management account controls consolidated billing and can review member account costs. Accounts remain separate security and resource boundaries even when payment is consolidated. The organization can place accounts in organizational units and use Service Control Policies as maximum-permission guardrails, but an SCP is not an invoice or a tag. Do not claim that tagging an OU automatically allocates individual resource charges by project.

For user-defined cost allocation tags, teams first apply consistent keys such as `grant-id` and `project` to supported resources. Then the organization’s management account activates the exact tag keys in Billing and Cost Management. A standalone account can perform activation for itself. Member accounts in an organization do not activate organization-wide resource cost allocation tags from their own billing view. A key can take time to appear after resource tagging, and cost reports can require a later data refresh after activation. Preserve case: `GrantId` and `grantid` are different keys. Account tags are a separate cost allocation dimension and can cover account-level charges that do not map cleanly to resource tags.

A tag activation does not rewrite old invoices. If the lab applies `grant-id=marine-2026` on Monday, activates it later, and checks Tuesday’s report, recent costs may still be missing while the billing view refreshes. The owner should check the tag’s active status and wait for the next cost-data refresh. The next report should group eligible usage under the exact value. For earlier months, use a documented mapping or the account dimension; do not imply that activation backfills every historical row.

## Predict and verify the right cost tool

:::predict A team has three requests: estimate a planned Aurora deployment, notify finance if actual or forecast spend crosses a grant threshold, and explain which account and service caused last month’s increase. Which AWS tools fit each request?
Use AWS Pricing Calculator for the planned architecture estimate, AWS Budgets for the actual or forecast threshold notice, and Cost Explorer for historical cost and usage analysis. CUR or Data Exports provide detailed billing rows when finance needs a separate report. A budget notice does not stop spend automatically, and Cost Explorer is not the threshold alert tool.
:::

:::warning A budget alert is not a hard spending cap
AWS Budgets can notify and can be configured with supported budget actions, but AWS usage can continue to accrue and charges can move after a notification. A threshold of $100 in a tutorial image does not reserve funds or block service use. Treat a budget as a monitoring control. Review any automated action separately for scope, target, required role, approval, and rollback.
:::

:::exam-lens CLF-C02 objective clf-4.2: distinguish billing and cost tools
Pricing Calculator estimates planned usage before deployment. Budgets compares actual or forecast values with thresholds and can support configured actions. Cost Explorer analyzes historical usage and trends. CUR or Data Exports provide detailed records. Organizations groups accounts and consolidates billing; cost allocation tags must be activated at the appropriate billing scope. A normal resource tag by itself is not enough for cost allocation reporting.
:::

### Screenshot credit and source

The screenshots are crops from the official [AWS Control Your AWS Costs tutorial](https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html), which uses the original [name-cost-budget.png image](https://docs.aws.amazon.com/images/hands-on/latest/control-your-costs-free-tier-budgets/images/name-cost-budget.png). The crops remove the console header and vendor marks without altering the controls. Copyright Amazon Web Services. Adapted under the [Creative Commons Attribution-ShareAlike 4.0 International license](https://creativecommons.org/licenses/by-sa/4.0/) under the [AWS Site Terms](https://aws.amazon.com/terms/). AWS and AWS Budgets are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is independent of AWS.
