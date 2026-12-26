---
id: ghadmin-l-038
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-5.4
lang: en
title: Read a metered usage report before explaining a charge
summary: Reconcile a GitHub usage report by matching the account, billing window, SKU, unit and discounts.
origin: ai-draft
sources:
- url: https://docs.github.com/en/billing/reference/billing-reports
  title: Billing reports reference
  checked: '2026-12-13'
  expect:
  - Usage reports show detailed information about your account’s GitHub usage
- url: https://docs.github.com/en/billing/tutorials/gather-insights
  title: Gathering insights on your spending
  checked: '2026-12-13'
  expect:
  - Data for the detailed usage report is available only through the GitHub web interface
- url: https://docs.github.com/en/rest/billing/usage
  title: REST API endpoints for billing usage
  checked: '2026-12-13'
  expect:
  - Get billing usage summary for an organization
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
A finance analyst receives an invoice that is higher than last month. They need to explain whether the change came from a product, repository, SKU, or usage quantity before asking teams to alter builds. The administrator must reconcile report totals and distinguish gross activity from the amount billed.
:::

## What you need to know

### Read report dimensions before reading the amount

A metered usage report is a structured record, not just a monthly total. The billing report reference defines fields such as date, product, SKU, quantity, unit type, applied cost per quantity, gross amount, discount amount, net amount, username, repository, and cost center where available. First identify what each row represents. Product is the broad service; SKU identifies the billable item within it. Quantity must be interpreted with its unit. A quantity of minutes cannot be compared directly with a quantity of gigabyte-hours.

The key arithmetic is gross amount minus discount amount equals net amount. Net amount is the billable amount after discounts. Included usage may appear as a discount. Therefore, a large gross quantity does not necessarily mean the same amount is due as a charge. Review both the quantity and the financial fields, and use the exact report period and account scope when comparing months.

### Choose a report that answers the question

GitHub’s billing interface provides summarized and detailed usage reports. The reports differ in aggregation and maximum period. A summary is useful for longer trend review; a detailed report supports a narrower investigation. The detailed view can group or filter by product, SKU, repository, or other available dimensions. Use a short period when tracking a particular change, then widen the window to see whether it is recurring.

Choose the report by the fields you need. For eligible organizations, the billing `/usage` API returns usage items that can include the date, product, SKU, quantity, amounts and repository name. The `/usage/summary` endpoint serves a separate summary. A team looking for a repository behind an Actions charge can start with the usage items. If the team needs the individual workflow path or user, request the detailed usage report in the GitHub web interface. Keep the date range, account level and filters with the report.

### Separate billing from engineering diagnosis

The report can identify where usage was recorded, but it does not explain the engineering reason. A repository with a large Actions quantity may run legitimate integration tests. A high artifact or cache quantity may follow release retention choices. After spotting a cost driver, inspect the workflow configuration, run frequency, runner type, and retention policy with its owner. Propose a controlled change and compare the same measures afterward.

The billing cycle also matters. Usage is recorded by date in UTC in the report reference. A calendar-month view may not match the account’s billing period. Product changes can also take time to appear in usage data. Reconcile dates and account boundaries before escalating a discrepancy. This avoids attributing a timing difference to a team or deployment without evidence.

## How it works in practice

Start in the enterprise billing area and select Usage, then Metered usage. Choose the relevant period, filters, and grouping. For historical analysis, request a usage report and retain its scope and filters. A useful reconciliation groups by date, product, SKU, repository, and cost center when available. It then compares `quantity`, `unit_type`, `gross_amount`, `discount_amount`, and `net_amount` rather than summing unlike units into one total.

For a simplified example, imagine a report row with quantity 120, unit type minutes, gross amount 8.00, discount amount 5.00, and net amount 3.00 in the account currency. The arithmetic reconciles: 8.00 minus 5.00 equals 3.00. This is an invented illustration, not a statement of GitHub prices. The values do not tell you whether the minutes were expected. Use repository, SKU, date, and workflow evidence to locate the source.

If the invoice total differs from a chart, check whether you are comparing the same account, dates, products, and level of aggregation. The chart may display usage through the current time, while a downloaded report can represent a selected period. Check whether a product allowance or discount is reflected. Also confirm that the report is not a summarized view when the question requires detailed line items. The report reference explains that date is logged in UTC, so local-midnight assumptions can shift rows across dates.

```text
net_amount = gross_amount - discount_amount

Compare only rows with compatible:
  account scope
  date range
  product and SKU
  unit_type
```

Use **Get usage report** to download the detailed report. Check the `workflow_path`, `username` and `user_id` columns where they apply. The numeric ID helps reconcile an account that changed its username. Store the export according to the organization’s finance and privacy rules. Send the cost breakdown to the budget owner and restrict access to the underlying personal data.

| Field | Reconciliation question | Check before totaling |
|---|---|---|
| Product and SKU | Which service incurred the charge? | Separate runner types with different prices. |
| Quantity and unit | What did the team consume? | Keep compute minutes separate from storage measurements. |
| Gross and discount | How much usage did allowances cover? | Compare amounts in the same currency and period. |
| Net amount | What remains billable? | Match the billing account and the selected date range. |

### Preserve a reproducible reconciliation

A finance review benefits from a small audit trail. Save the report request date, selected account, period, filters, and grouping alongside the downloaded file. Record who interpreted it and which definitions were used. This is especially important when another analyst repeats the query later with a different period or account hierarchy. A report that has been filtered to one repository should not be compared with an enterprise-wide invoice total without restoring the missing scope.

Treat values as reported facts and estimates as estimates. If a team projects next month from recent usage, label the forecast and state the assumption. Do not copy sample prices from a documentation example into a budget; rates, allowances, and agreements can vary. The lesson is to read fields and reconcile scope, not to infer a universal cost from a sample row. Escalate unresolved discrepancies with the reproducible report context so finance or GitHub Support can investigate the same facts.

:::predict Two reports appear to disagree. The invoice covers the enterprise billing cycle. A detailed usage export is filtered to one organization and calendar month; its rows show 120 minutes, a gross usage amount of 8.00, discount amount 5.00, and net amount 3.00. The summary API query covers the enterprise cycle. Which comparison is valid, and what does the sample row establish?
The row arithmetic reconciles because 8.00 minus 5.00 equals 3.00, but it cannot be compared directly with the enterprise-cycle summary: account scope and date window differ. Re-run or filter reports so both cover the same billing account and UTC dates, then compare compatible product, SKU, and unit values. The sample establishes only the relationship among those reported amounts; it does not establish the invoice total or a universal rate. Keep minutes separate from storage units and do not infer a workflow cause from a charge row alone. If the aligned totals still differ, retain the exact filters and report context for finance follow-up.
:::

```oca-lab
{
  "id": "github-admin-038-case-branch",
  "type": "branch",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Evidence: invoice is enterprise-wide for a billing cycle. Detailed rows cover one organization and a calendar month; summary API covers the enterprise billing cycle. What must be aligned before comparing totals?",
      "choices": [
        {
          "label": "Match account scope and UTC date window, then compare compatible product, SKU, and unit rows.",
          "next": "amounts",
          "outcome": "The comparison uses equivalent populations, periods, and units.",
          "verdict": "best",
          "explain": "The current reports differ in both account scope and time window."
        },
        {
          "label": "Compare the displayed totals directly because both reports concern GitHub usage.",
          "outcome": "Different scopes can produce different totals even when each report is correct.",
          "verdict": "avoid",
          "explain": "A shared service name does not make the underlying populations or dates equivalent."
        }
      ]
    },
    "amounts": {
      "prompt": "Evidence: one detailed row reports gross 8.00, discount 5.00, net 3.00, and quantity 120 minutes. What conclusion is supported?",
      "choices": [
        {
          "label": "The row's arithmetic reconciles, but it does not establish the full invoice total or a universal rate.",
          "outcome": "The conclusion stays within what the line item proves.",
          "verdict": "best",
          "explain": "Gross minus discount equals net for this row; broader totals need aligned report scope."
        },
        {
          "label": "The enterprise owes 3.00 for all usage because that is the row's net amount.",
          "outcome": "A single filtered line item is incorrectly generalized to the enterprise.",
          "verdict": "avoid",
          "explain": "The row is limited to its own scope, period, SKU, and unit."
        }
      ]
    }
  },
  "title": "Reconcile the billing period and account scope"
}
```

:::warning Common pitfalls
- **Reading gross usage as the amount due.** Discounts affect the billed net amount. Reconcile gross, discount, and net fields.
- **Adding quantities with different units.** Minutes, storage-hours, and other SKU units cannot be summed meaningfully. Group by product and unit.
- **Comparing different date scopes.** Usage dates use UTC and a chart may not align with the billing cycle. Match the report period first.
- **Assuming the REST endpoint contains every detailed row.** GitHub documents the detailed report as web-interface data. Use the supported report for line-item reconciliation.
- **Treating a high-use repository as waste.** Usage could be justified by tests or releases. Inspect the workflow and confirm the owner’s requirements.
- **Ignoring account scope or discounts.** Enterprise and organization views can cover different populations. Keep the scope fixed during reconciliation.
:::

:::exam-lens Exam focus
- Identify quantity, unit, SKU, gross, discount, and net fields in a usage record.
- Select summarized or detailed reporting based on the investigation.
- Reconcile date range, account scope, units, and discounts before explaining a charge.
- Recognize that detailed reports and REST summaries have different availability.
:::

## Summary

- Keep the billing account and report dates fixed when comparing totals.
- Group usage by product, SKU and unit before adding quantities.
- Subtract applicable discounts from the gross charge to reconcile the net amount.
- Use the detailed web report when a summarized API response cannot explain a discrepancy.
- Ask repository owners what changed before recommending a spending limit.
