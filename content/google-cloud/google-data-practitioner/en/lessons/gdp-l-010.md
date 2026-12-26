---
id: gdp-l-010
exam: google-data-practitioner
exam_version: Associate Data Practitioner Certification Exam Guide v1.0
objective_ids:
- gdp-2.2
lang: en
title: Build and share a governed Looker dashboard
summary: Use governed Looker explores and access settings to publish a dashboard with clear ownership.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/looker/docs/creating-user-defined-dashboards?hl=en
  title: Creating user-defined dashboards (Google Cloud)
  checked: '2026-12-13'
  expect:
  - Manage Access, Edit access level
- url: https://docs.cloud.google.com/looker/docs/dashboards-and-looks-intro
  title: Create and edit dashboards and Looks (Google Cloud)
  checked: '2026-12-13'
  expect:
  - dashboard filters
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
A regional food distributor asks its analytics team for a Monday dashboard showing late deliveries by depot, carrier, and week. The report must be reusable by dispatch managers, but warehouse costs and customer contact details must remain outside their view. The analyst can build a chart in an Explore, yet the request is not complete until the dashboard is saved in an appropriate folder, tested with the intended audience, and shared through the organization’s access controls.
:::

:::predict A delinquency rate rises after a customer-history join, while source account counts were stable. The joined table has 1.8 rows per account on average. What evidence should be checked before interpreting the rate?
Check account-key uniqueness and effective-date selection in the history table, then recompute the rate at one row per account. The join expansion is a credible denominator error and must be resolved first.
:::

## What you need to know

### From query to dashboard
A Looker dashboard is a presentation surface made from tiles. A tile can show a query, text, or other supported content. The query begins from an Explore, which exposes fields that the model makes available. The analyst selects dimensions such as depot and delivery week, a measure such as late shipment count, and a filter such as the current quarter. After running the query and choosing a useful visualization, the result can be saved as a tile on a new or existing dashboard.

This path keeps business definitions in the LookML model. If the model defines “late shipment” consistently, dashboard authors can reuse that field rather than reimplementing the rule in separate charts. A dashboard does not itself grant permission to query protected data. The viewer still needs the required access to the folder, model, and underlying data. Treat content access and data access as related but separate checks.

A user-defined dashboard is authored in the Looker UI. LookML dashboards are defined in project code. Both can provide organized views, but their ownership and change process differ. A business analyst may quickly compose a user-defined dashboard from existing fields. A model developer may use LookML when dashboard structure should be reviewed and deployed with the model. Choose based on who owns changes and how controlled the release needs to be.

### Folders and permissions
The destination folder matters. Google’s dashboard creation instructions require the creator to have the folder’s Manage Access, Edit access level, along with the `save_content` and `see_user_dashboards` permissions. The creator also needs access to the LookML models used by the dashboard. If a team cannot save the dashboard, moving it to a broadly writable folder is not automatically a safe fix. Ask the folder owner for the correct permission or select an approved location.

Folder permissions govern who can see or change saved content. They do not replace model and data permissions. Before sharing an operations report, test it with an account representing the dispatch role. Verify that the account sees the required tiles and filters, and that restricted fields are absent from its permitted Explore. Avoid using a personal administrator account as the only test because its broad rights can conceal missing audience access controls.

### Filters and tile behavior
Dashboard filters help viewers narrow displayed results. When adding a tile from the same Explore as a dashboard filter, Looker can apply that filter to the new tile automatically. Confirm that each tile responds as expected. Tiles sourced from unrelated Explores may need their own compatible filters. A filter label that appears on screen does not prove that every tile is constrained by it.

A query tile saved from a Look is independent of the original Look. Later edits or deletion of that Look do not change the query tile. A Look-linked tile continues to use the Look and is affected by changes to it. This difference is important when a team maintains a shared Look as a canonical chart. Decide whether the dashboard should preserve a snapshot of the query definition or follow ongoing Look changes.

### Sharing as an operating practice
Sharing means making the saved dashboard available through the correct folder and access model. A link by itself is not authorization. Set the folder access deliberately, then communicate where the dashboard lives and what its metrics mean. If scheduled delivery or alerts are needed, verify the organization’s permissions and policy for those features separately. Do not promise that every viewer receives an email or alert merely because a dashboard has been shared.

## How it works in practice

A dispatch analyst creates a weekly late-delivery view. The Explore provides delivery date, depot, carrier, and a governed late-delivery measure. The analyst filters to the last completed week, groups by depot, sorts by the late-delivery measure, runs the query, and chooses a bar chart. The analyst then saves the result as a new dashboard in the approved “Operations” folder.

A practical review sequence is:

1. Confirm the Explore and fields represent the requested business definition.
2. Select a time range that matches the operational question. Name the range in the dashboard text so readers know whether the newest partial week is included.
3. Run the query and inspect a few rows against an authoritative source. A chart can be visually tidy while using the wrong date field or aggregation.
4. Save the query to a dashboard and choose the approved folder. Confirm that the creator has the documented folder and Looker permissions.
5. Add a short text tile explaining the metric, refresh expectation, and escalation owner. Avoid embedding sensitive values in explanatory text.
6. Add or test dashboard filters. Check each tile, including tiles based on a different Explore.
7. Ask a representative viewer to open the dashboard. Confirm visibility, data scope, and usability before announcing it.

For example, a depot filter should change both the weekly trend and the carrier breakdown. If the carrier tile does not respond, inspect its underlying Explore and filter mapping. Do not infer correctness from the filter control alone. Keep the report simple enough to load reliably. More and more complex tiles can increase rendering time, so separate distinct audiences or questions into multiple dashboards rather than putting every metric on one screen.

| Choice | Use it when | Operational consequence |
| --- | --- | --- |
| Query tile | The dashboard should retain its own query | Later changes to the source Look do not alter the tile |
| Look-linked tile | The dashboard should follow a maintained Look | Edits to the Look affect linked tiles |
| User-defined dashboard | Analysts need to assemble content in the UI | Folder access and UI permissions control editing |
| LookML dashboard | Developers need code-reviewed dashboard definitions | Changes follow the project’s LookML workflow |

:::warning Common pitfalls
- **Saving to a convenient but over-broad folder.** Use the approved audience folder and ask its owner to grant the required access.
- **Assuming the link grants access.** Test the dashboard as a representative viewer and verify folder, model, and data permissions.
- **Treating a filter as universal.** Check that every tile uses a compatible Explore and responds to the filter.
- **Confusing query and Look-linked tiles.** Decide whether later changes to the original Look should propagate.
- **Using a privileged account for validation.** Test with the least-privileged intended role so missing access is visible.
- **Packing unrelated questions into one dashboard.** Split audiences or workflows when the tile count makes the page slow or confusing.
:::

:::exam-lens Exam focus
- Identify the UI path from an Explore query to a saved dashboard tile.
- Recognize that dashboard creation depends on folder access, Looker permissions, and model access.
- Distinguish query tiles from Look-linked tiles by how later edits behave.
- Evaluate whether dashboard filters reach all relevant tiles.
- Separate content sharing from authorization to access the underlying data.
:::

## Case evidence and interpretation

For the lending team, evidence should be attached to a defined snapshot rather than a mutable query result. Record the source date range, row count, null rate for the requested field, distinct key count, and the rule used to assign each record to a cohort. Suppose an apparent increase in delinquency appears only after a join to a customer table. One explanation is a genuine change in repayment behavior. Another is row multiplication because customer history contains multiple rows per account. Compare counts before and after the join and test uniqueness at the intended grain. If account rows double only for customers with multiple profile versions, repair the join or select the correct effective record before calculating the rate. A rate with a plausible value can still be wrong when the denominator silently changes.

## Summary

- A dashboard combines saved query tiles and explanatory content for a defined audience.
- Folder, Looker, model, and data permissions all affect whether a user can work with the content.
- Query tiles and Look-linked tiles behave differently when the source Look changes.
- Test filters and access with an account that represents the intended viewer.
- Keep dashboards focused and explain the meaning and limits of their metrics.
