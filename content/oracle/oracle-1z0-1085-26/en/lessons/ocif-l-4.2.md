---
id: ocif-l-4.2
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-4.2]
lang: en
title: "Cost Analysis, Budgets, Cost Reports, and Cost Estimator"
summary: "Use OCI Cost Analysis, Budgets with alert rules, downloadable Usage and Cost Reports, and the OCI Cost Estimator to forecast, monitor, and audit cloud spend."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Billing/Concepts/costanalysisoverview.htm
    title: "Cost Analysis (Oracle)"
    checked: 2026-12-30
    expect: ["Cost Analysis"]
  - url: https://docs.oracle.com/iaas/Content/Billing/Concepts/budgetsoverview.htm
    title: "Budgets (Oracle)"
    checked: 2026-12-30
    expect: ["Budgets"]
  - url: https://docs.oracle.com/iaas/Content/Billing/Concepts/usagereportsoverview.htm
    title: "Cost Reports (Oracle)"
    checked: 2026-12-30
    expect: ["Cost Reports"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief FinOps monthly close meeting
Two weeks after launching a new analytics cluster, the finance controller notices a sharp jump in daily OCI charges and wants three capabilities immediately: an interactive visual breakdown showing which compartment and service caused the spike, an automated email alert whenever a sandbox compartment approaches 80 percent of its monthly allowance, and raw line-item CSV files for internal chargeback spreadsheets. OCI's native cost management suite provides a distinct tool for each request.
:::

## Pre-deployment forecasting: OCI Cost Estimator

Before provisioning a single server or database, architects estimate expected monthly costs using the **OCI Cost Estimator** (available publicly without signing in, and linked directly from the OCI Console).

With the **OCI Cost Estimator**, you:

- Select target services (Compute flexible shapes, Block Volumes, Object Storage, Autonomous Database, Load Balancer, FastConnect, Data Transfer).
- Enter estimated OCPUs, memory GB, storage GB, backup retention, and hours per day (for example, 10 hours/day for weekday-only dev environments vs 744 hours/month for 24/7 production).
- Export or share an itemized monthly cost estimate for project approval.

Remember the boundary: **Cost Estimator is a pre-deployment planning calculator**, not a live billing tracker for running resources.

## Interactive spend tracking: OCI Cost Analysis

Once resources are running in your tenancy, **OCI Cost Analysis** serves as the interactive visualization dashboard inside the Console (`Billing & Cost Management -> Cost Analysis`).

Cost Analysis lets finance and engineering teams:

- **Filter and group live spend** by **Date range**, **Service** (Compute, Block Volume, Object Storage, Autonomous Database), **Compartment**, **Region**, **Resource OCID**, or **Cost-Tracking Tags**.
- **Switch between Cost and Usage views**: Inspect dollar amounts (`Cost`) or raw consumption units (`Usage`, such as OCPU-hours or GB-hours).
- **Identify anomalies quickly**: Drill down from a tenancy-wide spike into the exact compartment and service driving yesterday's increase, and save filtered views or export summary tables for leadership reviews.

## Proactive spend alerts: OCI Budgets

Visualizing a spike in Cost Analysis after the month ends is reactive. **OCI Budgets** add proactive automated alerting by letting you define soft monthly spending thresholds scoped to either:

- A specific **Compartment** (including its child compartments), or
- A specific **Cost-Tracking Tag** (for example, `Finance.CostCenter = Analytics`), or
- The entire **Tenancy** (root compartment).

For each Budget, you configure:

1. **Monthly budget amount** (and optional budget processing schedule / start-end months).
2. **Alert rules** triggered against either **Actual Spend** (charges already accrued this month) or **Forecasted Spend** (projected end-of-month total based on current burn rate).
3. **Threshold type**: Percentage of budget (for example, `80%` or `100%`) or absolute dollar amount.
4. **Notification recipients**: Email addresses and message body sent automatically when the threshold crosses.

Crucially, **OCI Budgets are alerting tools only**: crossing 100 percent of a Budget sends warning notifications to administrators, **it does NOT automatically shut down Compute instances or block API provisioning** (preventing accidental production outages). To enforce hard resource caps, pair Budgets with **Compartment Quotas** (covered in `ocif-l-4.2b`).

| FinOps tool | Timing / purpose | Output format | Does it block resource creation? |
|---|---|---|---|
| **OCI Cost Estimator** | Pre-deployment planning calculator | Web estimate / exportable projection | No (offline planning tool) |
| **OCI Cost Analysis** | Interactive in-Console spend & usage explorer | Charts, tables, filtered breakdowns | No (visibility dashboard) |
| **OCI Budgets** | Threshold alerting on Actual or Forecasted spend | Email alerts at configured % or $ rules | **No** (alerting only; use Quotas to block) |
| **Cost and Usage Reports** | Granular hourly/line-item audit & chargeback data | Automated CSV files stored in Oracle-managed Object Storage | No (data export for FinOps/BI tools) |

:::exam-lens Choosing the right OCI cost tool on 1Z0-1085-26
Match each FinOps requirement directly to its OCI tool:
- Estimate monthly spend *before* deploying a new architecture -> **OCI Cost Estimator**.
- Visually slice current spend by service, compartment, or tag inside the Console -> **OCI Cost Analysis**.
- Trigger an email alert when **forecasted** or **actual** compartment spend hits 80% -> **OCI Budgets**.
- Download detailed hourly line-item CSVs for external ERP chargeback or BI pipelines -> **Cost and Usage Reports** (`Cost Reports`).
:::

## Granular billing data: Cost and Usage Reports

When teams need raw, audit-grade granularity beyond Console charts (for example, charging internal departments down to individual resource OCIDs, hourly intervals, and tag keys), OCI generates **Cost Reports** and **Usage Reports** automatically every day:

- **Format and delivery**: Compressed **CSV files** generated daily and stored inside an Oracle-owned Object Storage bucket accessible to your tenancy's billing administrators (via Console download, OCI CLI, or automated ETL scripts).
- **Usage Reports**: Detail raw resource consumption quantities per hour, resource OCID, region, and compartment.
- **Cost Reports**: Add exact unit prices, currency, computed cost per line item, applied credits/Universal Credits drawdown, and tag columns so FinOps teams can ingest them directly into Excel, Power BI, Oracle Analytics Cloud, or third-party FinOps platforms.

## Setting up a monthly FinOps workflow in OCI

Putting all four cost tools into a repeatable monthly cadence gives engineering and finance shared visibility without slowing down deployments:

1. **Before launch (`Cost Estimator`)**: Every project architect builds a baseline estimate modeling 24/7 production shapes alongside scheduled dev/test shutdown hours and projected internet egress.
2. **At compartment creation (`Budgets`)**: Cloud operations attaches a compartment or cost-tracking-tag Budget with two alert rules: one early warning at **75% of Forecasted Spend** (catching runaway scripts mid-month) and one escalation at **95% of Actual Spend**.
3. **Weekly engineering review (`Cost Analysis`)**: Team leads inspect Cost Analysis grouped by **Service** and **Tag** to spot idle unattached Block Volumes, oversized shapes, or unexpected Object Storage retrieval charges before the invoice closes.
4. **Month-end accounting (`Cost Reports`)**: Finance automates a daily or monthly download of Cost Report CSVs from the Oracle-managed Object Storage namespace (`bling`) to reconcile Universal Credits drawdown and split departmental chargebacks accurately.

```bash
# List available daily Cost Report CSVs in the OCI billing namespace (bling)
oci os object list \
  --namespace-name bling \
  --bucket-name ocid1.tenancy.oc1..exampletenancy \
  --prefix FOCUS_REPORTS/
```

:::predict A finance manager configures a monthly Budget of $2,000 on the `DevSandbox` compartment with an alert rule set at 100 percent of Actual Spend. On the 18th of the month, a developer launches an extra GPU instance, pushing actual spend to $2,150. Will OCI automatically terminate the GPU instance or prevent further launches?
No. **OCI Budgets** only send alert notifications when Actual or Forecasted spend crosses configured thresholds; they **never stop running instances or block new resource creations**. To enforce hard caps preventing GPU launches in `DevSandbox`, an administrator must configure **Compartment Quotas**.
:::

:::warning Common cost-tool misunderstandings
- **Confusing Budgets with Compartment Quotas**: Budgets monitor **money** and send alerts; Quotas enforce **hard resource-count caps** (such as zero GPUs in dev) at API creation time.
- **Looking for Cost Analysis access without billing IAM policies**: Non-administrator groups cannot view Cost Analysis, Budgets, or Cost Reports unless an IAM policy grants `read usage-reports` or `inspect/manage` permissions on billing resources (`usage-budgets`, `cost-management`) in the root compartment.
- **Expecting Cost Estimator to pull live tenancy usage**: Cost Estimator models hypothetical configurations from standard price lists rather than reading live compartment metrics.
:::

Returning to the FinOps close meeting: **Cost Analysis** pinpoints the compartment and service behind yesterday's spike, **Budgets** alert owners on forecasted overruns at 80 percent, and **Cost Reports** deliver daily CSV line items for corporate chargeback.
