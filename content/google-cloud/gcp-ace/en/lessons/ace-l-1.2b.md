---
id: ace-l-1.2b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-1.2]
lang: en
title: "Budgets, alerts and billing export"
summary: "Create budgets with alert thresholds, route notifications, and export billing data to BigQuery for analysis."
origin: ai-draft
sources:
  - url: https://cloud.google.com/billing/docs/how-to/budgets
    title: "Create, edit, or delete budgets and budget alerts (Google Cloud)"
    checked: 2026-12-12
    expect: ["budget", "threshold"]
  - url: https://cloud.google.com/billing/docs/how-to/notify
    title: "Manage programmatic budget alert notifications (Google Cloud)"
    checked: 2026-11-23
    expect: ["pub/sub"]
  - url: https://cloud.google.com/billing/docs/how-to/export-data-bigquery
    title: "Set up Cloud Billing data export to BigQuery (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigquery"]
  - url: https://docs.cloud.google.com/billing/docs/how-to/modify-project
    title: "Enable, disable, or change billing for a project"
    checked: 2026-12-23
    expect: ["24 hours"]
  - url: https://docs.cloud.google.com/run/docs/write-functions
    title: "Write Cloud Run functions"
    checked: 2026-12-23
    expect: ["cloud_event.data"]
  - url: https://docs.cloud.google.com/billing/docs/how-to/budgets-programmatic-notifications
    title: "Set up programmatic budget notifications"
    checked: 2026-12-23
    expect: ["alertThresholdExceeded"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Operational scenario
A data science team ran a long training job over a weekend and nobody noticed until the monthly invoice. Finance asks for an alert at 50, 90 and 100 percent of a monthly amount, an email to the team lead, and a way to see cost per service by label in a dashboard. You will build all three and also explain what a budget will not do.
:::

## Budget rules, alerts and BigQuery export

### Budgets

A **budget** tracks spend against an amount you set for a billing account, optionally filtered to projects, services, labels or a time period. The amount can be fixed or set to **last period's spend**. You attach **threshold rules**: percentages of the budget, evaluated on actual or forecasted spend. When a threshold is crossed, Cloud Billing sends a notification.

An **alerts-only budget** tracks costs and sends notifications. It does not stop usage or billing by itself. Google Cloud also offers **spend cap budgets** for supported services. These are configured separately and limit usage at the project level. Check current service support before relying on one.

For other cost-control actions, route programmatic budget notifications through Pub/Sub to your own automation. For example, a Cloud Run function can disable billing on a non-production project or scale a workload to zero. This is a separate response that can take time to run, so do not treat it as a guaranteed hard spending cap. Disabling billing also stops running services.

Budget filters let you scope: one budget per environment, per team label or per product. Credits can be included or excluded from the budget calculation, which changes the alert behavior, so read the option when you create the budget.

### Notification channels

- **Email** alerts go to billing account administrators and users by default, and you can add Cloud Monitoring notification channels to reach other people.
- **Pub/Sub** notifications send a JSON message on a schedule and whenever a threshold is crossed. They are the building block for automation.

### Billing export

**Cloud Billing export to BigQuery** writes detailed cost data to a dataset you choose. There are several export types: standard usage cost, detailed usage cost (with resource-level data) and pricing data. Exports start from the moment you enable them and are not back-filled for earlier periods, which makes enabling them early an operational habit. With the data in BigQuery you can query by project, SKU, label and time, and chart it in Looker Studio.

The export dataset sits in a project and location you choose. Choose a location that matches data policy. Access to the data needs BigQuery roles in addition to billing roles.

### Cost control beyond budgets

| Tool | Purpose |
|---|---|
| Alerts-only budget | Notify people when actual or forecasted spend crosses a threshold |
| Spend cap budget (supported services only) | Limit usage at the project level |
| Quotas | Cap the amount of a resource a project can use |
| Recommendations (Recommender) | Suggest idle VMs, right-sizing, unattached disks |
| Committed use discounts | Lower price for a usage commitment |
| Spot VMs | Cheaper, interruptible compute |

Quotas limit a specific resource, while spend cap budgets limit usage for supported services. Neither replaces monitoring and cost review. A small GPU quota can constrain unexpected compute growth in a data science project.

## Configure cost visibility and alerts

Create the monthly budget with threshold alerts for the data project:

```bash
gcloud billing budgets create \
  --billing-account=0X0X0X-0X0X0X-0X0X0X \
  --display-name="data-science-monthly" \
  --budget-amount=2000USD \
  --filter-projects=projects/ecom-data-dev-4823 \
  --threshold-rule=percent=0.5 \
  --threshold-rule=percent=0.9 \
  --threshold-rule=percent=1.0 \
  --notifications-rule-pubsub-topic=projects/billing-ops/topics/budget-alerts
```

The `--notifications-rule-pubsub-topic` flag publishes alerts to Pub/Sub. The budget account email goes out regardless unless you disable it.

A Cloud Run function can receive the Pub/Sub notification as a CloudEvent. The Python sample below uses the Functions Framework and writes a structured log when actual spending crosses a configured threshold of at least 90%. It leaves billing settings and resources as they are.

```python
import base64
import json

import functions_framework


@functions_framework.cloud_event
def on_budget(cloud_event):
    message = cloud_event.data["message"]
    budget = json.loads(base64.b64decode(message["data"], validate=True))
    threshold = budget.get("alertThresholdExceeded", 0)

    if threshold >= 0.9:
        print(json.dumps({
            "budgetDisplayName": budget["budgetDisplayName"],
            "costAmount": budget["costAmount"],
            "budgetAmount": budget["budgetAmount"],
            "currencyCode": budget["currencyCode"],
            "alertThresholdExceeded": threshold,
        }))
```

In forecasts, `forecastThresholdExceeded` can be present without `alertThresholdExceeded`. This handler only reacts to the actual-spend field. Pub/Sub can deliver a message more than once, which can repeat the log entry. If you connect a handler to a side effect later, design that operation for safe retries.

Enable export in the console: Billing, Billing export, then select the BigQuery dataset for standard and detailed usage cost. Then query it:

```sql
SELECT service.description AS service,
       (SELECT value FROM UNNEST(labels) WHERE key = 'team') AS team,
       ROUND(SUM(cost), 2) AS cost
FROM `billing-ops.billing_export.gcp_billing_export_v1_0X0X0X`
WHERE usage_start_time >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 30 DAY)
GROUP BY service, team
ORDER BY cost DESC;
```

For the weekend training job, the preventive fix is a GPU quota for the data project and a forecasted-spend threshold, which warns before the money is spent.

### Reading a budget notification

The Pub/Sub message is a JSON object. The fields you will use most are `budgetDisplayName`, `costAmount`, `budgetAmount`, `alertThresholdExceeded` (a fraction such as 0.9) and `costIntervalStart`, which marks the beginning of the budget period. A function that only acts when `alertThresholdExceeded` is at least 1.0 will ignore the early warnings, which is often what you want for the automatic step, while a chat notification can fire on every message. Because Pub/Sub delivers at least once, make the function safe to run twice: check whether the project is already unlinked before you call the billing API again.

Plan access to the export too. The people who read cost data need BigQuery Data Viewer on the dataset, and a few of them may need the billing viewer role to see the console reports. Keep the dataset in a project of its own so that a developer with Editor on a workload project cannot read or alter the finance record.

A cost review habit completes the picture. Once a month, open the Recommender page for idle resources, compare cost per label with the budget, and decide whether any quota should be lowered. Teams that do this rarely meet a surprise invoice, because the alert, the quota and the review each catch a different kind of mistake.

## Operational gotchas to watch for

- **Treating an alerts-only budget as a spending cap.** It only notifies. Use a supported spend cap budget for a service limit, or carefully designed automation for other responses.
- **Watching only actual spend.** A forecasted threshold gives earlier warning on a fast-growing bill.
- **Email going to nobody.** Default recipients are billing administrators. Add the team's channel or the alerts will not reach the owner.
- **Enabling export late.** Data begins from the day you turn it on. There is no back-fill.
- **Unlinking billing in production.** An automatic kill switch suits sandboxes. In production it turns a cost problem into an outage.
- **No labels on resources.** The export has a labels column, but it is empty if teams never set labels.

:::warning Budget alerts do not stop spending automatically
Cloud Billing budgets notify stakeholders by email or Pub/Sub message when actual or forecasted spend crosses thresholds (such as 50%, 90%, or 100%). They **never** cap usage or shut down VMs automatically unless you intentionally wire a Pub/Sub subscriber (such as a Cloud Run function) to act on the notification.
:::

Unlinking billing stops billable services. After billing is restored, resources can take up to 24 hours to start again, and some services need a manual restart. Route production budget anomalies to FinOps and the on-call engineer. Reserve automatic shutdown for disposable training or sandbox projects.

:::exam-lens What the exam tests
- Distinguish alerts-only budgets from spend cap budgets, which are available only for supported services.
- Choose Pub/Sub when a budget must trigger automation.
- Choose billing export to BigQuery for detailed, queryable cost analysis.
- Select quotas and Recommender for cost prevention and clean-up.
- Know that threshold rules can use actual or forecasted spend.
:::
