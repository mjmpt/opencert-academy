---
id: ghadmin-l-015
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-2.6
lang: en
title: Explain GitHub Enterprise licensing and billing models
summary: Separate unique-user Enterprise licenses from metered product consumption, add-on licenses, and customer
  infrastructure costs.
origin: ai-draft
sources:
- url: https://docs.github.com/en/billing/concepts/enterprise-billing/billing-for-enterprises
  title: Billing for GitHub Enterprise
  checked: '2026-12-13'
  expect:
  - The number of GitHub Enterprise licenses you use, determined by the number of unique users in your enterprise
- url: https://docs.github.com/en/billing/how-tos/products/view-productlicense-use
  title: Viewing your usage of metered products and licenses
  checked: '2026-12-13'
  expect:
  - Enterprise owners, organization owners, billing managers, and personal account users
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
A retail company adds two acquired engineering organizations to its GitHub Enterprise account. Finance sees a higher invoice and assumes each organization creates a separate license charge. The Actions team also reports increased build usage, while security has assigned additional product licenses to a subset of maintainers. You must explain which costs are license consumption, which are metered usage, and how to verify the reports.
:::

## What you need to know

### Licensing follows people across the enterprise

GitHub Enterprise uses a unique-user licensing model. A member consumes a license, historically called a seat. The license count is based on unique users across the enterprise, not the number of repositories or organizations. A user who belongs to multiple organizations in the Cloud deployment does not consume an additional license for each organization. Where Cloud and Server are both used, unique users can be counted across deployments when license usage is synchronized as documented.

Adding an organization can change who is included in the enterprise and where billing is administered. It does not mean every organization creates a duplicate license for each person. Review the actual member population and license usage before forecasting. Also distinguish enterprise members from people who can access public resources without joining the enterprise, because the billing treatment depends on the account and product rules.

### License billing and product usage are separate dimensions

Cloud bills can include Enterprise licenses, usage of products such as Actions or Codespaces beyond plan allowances, and separately purchased products such as Copilot or Advanced Security licenses. These components may appear on a combined invoice for invoiced customers, but administrators should analyze them separately. A license count answers who consumes Enterprise access. Metered usage answers how much of a usage-billed product was consumed during a period.

Enterprise license billing has usage-based and volume models. Existing invoice, subscription, or prepaid arrangements continue according to their agreement until expiration, with a choice at renewal to switch where applicable. Do not assume one model applies to every enterprise. Verify the current contract and billing view before explaining a forecast.

Server billing includes Enterprise licenses and any extra features purchased. Server also requires the customer to manage the instance. Operational infrastructure costs are not the same thing as GitHub license usage and should be tracked by the team responsible for hosting.

### Use the correct billing view and role

Enterprise owners and billing managers can inspect enterprise usage data in GitHub Enterprise Cloud. Organization owners have access to usage for their organization in supported account contexts. The displayed options depend on role and plan. Billing & Licensing provides an account overview, while detailed usage views can filter or group metered consumption by product and time period. Enterprise Server administrators use the Server-specific license usage download instead of assuming that every Cloud metered-usage view applies.

A report should state its time range, account scope, product, and billing model. A month-to-date usage chart is not necessarily the final invoice. A license download and a metered usage chart answer different questions. Preserve the report and the assumptions used for a forecast so Finance can reconcile any change later.

| Cost item | What it measures | Typical verification path |
|---|---|---|
| Enterprise license | Unique users consuming enterprise access | Billing & Licensing, licensing view or license report |
| Actions or Codespaces usage | Product usage beyond included allowances | Metered usage view, filtered by product and period |
| Extra feature license | Purchased add-on access, such as Advanced Security | Product license usage and purchase records |
| Server infrastructure | Customer-operated compute, storage, network, and backup | Internal infrastructure cost reporting |

## How it works in practice

Finance asks why the monthly total rose after onboarding. You are a billing manager and have access to enterprise usage data. The finance analyst provides a 90-day comparison but has mixed license counts and Actions minutes in one spreadsheet.

1. Open the enterprise account’s **Billing & Licensing** view. Record the account, reporting period, billing model, and the role used to access the data.
2. Review license consumption. Compare unique users with the previous period and check whether acquired members were added, removed, or present in multiple organizations. Do not multiply the person count by organization count.
3. Open the metered usage or Usage view. Filter to Actions and choose the same time range. Compare consumption with the included allowance for the applicable plan before attributing the difference to overage.
4. Review separately purchased feature licenses, including Advanced Security or Copilot assignments, against purchase and assignment records. Do not combine assigned access with metered consumption without checking the product’s billing model.
5. If Server deployments exist, use the appropriate license usage report and confirm that usage synchronization is configured for cross-deployment unique-user accounting.
6. Reconcile the results with the invoice or agreement. Show Finance separate rows for Enterprise licenses, metered product usage, extra features, and internal hosting costs.
7. Set an owner and review cadence for each category. Alert product owners to sustained usage changes and ask them to explain workload growth before changing developer workflows.

For this case, the organization count alone does not establish duplicate license charges. The likely billing review should first compare unique-user licensing, then isolate Actions usage and feature licenses. Avoid promising that a lower Actions workload will reduce the license count, or that removing an organization will erase charges immediately. Use the actual billing terms and period shown for the enterprise.

### Forecasting and ownership

A useful forecast identifies a driver for each line item. A growing engineering team can increase unique-user licensing, while a test matrix or longer build jobs can increase Actions consumption. Additional security coverage may involve separately assigned feature licenses. These drivers call for different remedies. Removing an unused member, optimizing a workflow, and reviewing an add-on assignment are not interchangeable changes.

Assign one owner to review license population and another to investigate metered product trends. Share reports with Finance using the same account scope and dates. If the interface exposes filters or grouped views, save the selections with the report. Ask product owners to explain spikes before making changes that reduce required build coverage or security controls. An optimization is sound only when the service remains fit for its intended engineering and compliance use.

### Evidence review: explain the invoice before forecasting it

At month end, a finance partner sees a higher GitHub invoice than the prior month. The billing view shows an increase in unique users and separate metered product usage. A project lead also reports that a team enabled an add on, while the infrastructure team incurred customer hosted costs for an Enterprise Server environment. The invoice is one total, but these observations belong to different cost categories. Treating every increase as additional Enterprise user licenses would make the explanation inaccurate.

The billing administrator first compares the license count with the unique users associated with the enterprise, then reviews metered product consumption and any add on license use in their respective views. The administrator asks the project owner for the date and scope of the enablement and compares it with the usage period. For the Server environment, the infrastructure owner supplies the relevant customer cost records because those costs are not transformed into GitHub metered product usage simply by appearing in the same budget discussion.

Several explanations remain plausible until reconciled: new users may account for license growth; a metered feature may account for consumption growth; an add on may have changed its license count; or the apparent difference may reflect billing period boundaries. The evidence should be labeled with the period and source. If an account appears across multiple organizations, the admin checks how unique users are counted before summing organization numbers. A duplicate organization total is not automatically a new enterprise license.

The final report shows the categories separately, names the source view and period for each, and marks any item still awaiting confirmation. Finance can then compare like with like and forecast the appropriate driver. The administrator does not infer a rate or contract commitment from an unexplained total. The billing contact confirms commercial terms through the organization’s approved records. This approach makes the explanation reproducible and helps engineering understand which behavior affected which cost line.

:::predict ghadmin-l-015-predict Which records should the administrator reconcile first to determine whether the increase came from Enterprise licenses or metered consumption?
Compare the enterprise unique user license count with the billing period’s metered product usage in their separate billing views. Then reconcile the add on report and the Server infrastructure records independently. A single invoice total cannot identify which category changed.
:::

:::warning Common pitfalls
- **Counting organization memberships as separate licenses.** Enterprise licensing is based on unique users across the enterprise model.
- **Combining all charges into a seat estimate.** Separate licenses, metered use, and purchased add-ons.
- **Comparing different time periods.** Align dates and account scope before drawing a conclusion.
- **Using a Cloud usage page for Server license reporting.** Select the Server-specific usage report where applicable.
- **Treating an allowance as unlimited usage.** Check actual usage and the plan’s included allowance for that product.
:::

:::exam-lens Exam focus
- Distinguish unique-user license consumption from organization or repository counts.
- Separate Enterprise license billing from metered product usage and add-on licenses.
- Identify the roles and views used to inspect usage data.
- Recognize that billing models and Server reporting can differ by agreement and deployment.
:::

## Summary

- Enterprise licensing is based on unique users, including across organizations.
- Cloud bills can include licenses, usage beyond allowances, and extra feature purchases.
- Billing model and agreement terms must be verified for the specific enterprise.
- Usage views depend on role, plan, product, deployment, and reporting period.
- Reconcile each cost category separately before recommending optimization.
