---
id: pde-l-4.1
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-4.1]
lang: en
title: "Preparing data for visualization: semantic models and dashboard-ready datasets"
summary: "Dashboard ready datasets are aggregated at viewing grain. Semantic models define measures once for every consumer. Grain discipline prevents invalid sums and broken joins. Visible freshness turns distrust into informed use. Speed fixes live in serving tables, agreement fixes live in models."
origin: ai-draft
sources:
  - url: https://cloud.google.com/looker/docs/intro
    title: "Looker introduction (Google Cloud)"
    checked: 2026-12-10
    expect: ["Looker"]
  - url: https://docs.cloud.google.com/looker/docs/what-is-lookml
    title: "Introduction to LookML (Google Cloud)"
    checked: 2026-12-10
    expect: ["LookML"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A retail group launches one dashboard for 200 store managers, each filtering by region, category, and week. The first version points Looker at raw order lines and every filter change scans billions of rows, while two teams define gross margin differently in custom SQL. The analytics engineer must build dashboard ready datasets with agreed measures, a semantic model in LookML that centralises definitions, and serving tables sized for interactive response instead of hero queries over raw history.
:::

:::predict Two teams report different gross margin for the same store and week. Query timings are both under two seconds, and the underlying order counts match, but one model subtracts discounts before returns and the other reverses that order. What should the analytics engineer standardize first?
Define the business measure and its calculation once in the semantic model, then point both dashboards at it. Since performance and row counts agree, caching or more capacity would not resolve the meaning conflict.
:::

## What you need to know

### Dashboards need prepared shapes

Visualization performance begins before the dashboard opens. Raw order lines are a terrible dashboard source because interactive filters multiply scans, joins repeat per request, and definitions drift in copied SQL. A prepared serving dataset pre joins dimensions, pre aggregates to the grain managers actually view by day, store, and category, and carries only needed columns. Aggregation must respect the questions: daily store category totals serve the manager dashboard, while order line detail stays available for drill through with explicit cost. Exam stems complain about slow dashboards and inconsistent numbers together. The paired fix is prepared serving tables plus central metric definitions. Serving tables solve speed. Semantic models solve agreement. Either alone leaves one complaint standing.

### LookML centralises meaning

Looker models data with LookML: explores expose join paths, views define dimensions and measures, and parameters shape queries without exposing raw SQL to users. Gross margin defined once as a measure with an agreed formula replaces forty dashboard copies. Explores encode approved joins so a manager cannot accidentally fan out rows through a many to many path. Datagroups and persist style controls manage freshness and caching behaviour of models. The analytics engineer role exists to own this semantic layer, test changes, and version models with the same discipline as pipelines. Exam options that let each dashboard author write private SQL fail the consistency sentence. Options that centralise definitions in the model and serve prepared tables pass both sentences.

### Measures, dimensions, and grain discipline

Semantic precision comes from grain discipline. A measure such as revenue sums cleanly at order line grain, while a distinct customer count does not sum across days or stores without care. Dimensions must align to the grain of the serving table, with explicit handling for slowly changing attributes such as store region over time. Filters on attributes that change yearly need point in time correctness, or managers see restated history they did not expect. The model should declare primary keys for joins, relationship cardinalities, and the measures that are safe to aggregate further. Exam traps hide in casual sums of averages and counts of counts. The prepared dataset and model together prevent those traps by construction. Viewers explore definitions rather than reinventing arithmetic under deadline pressure.

### Freshness labels set expectations

Dashboards need stated freshness. A serving table refreshed nightly should say data through yesterday, with the refresh time visible beside the chart. Intraday tiles need streaming or micro batch sources whose lag is measured and displayed. Looker dashboards can surface freshness through datagroups, tiles, and explicit labels in the model. Users who know data is current to 06:00 stop filing tickets at 06:05 about missing afternoon sales. Exam stems mention managers distrusting numbers or refreshing repeatedly. The remedy includes visible freshness and a refresh cadence matched to decision rhythm. Real time everywhere is wasteful. Hourly where decisions are hourly is honest and cheaper.

### Grain alignment across joined serving tables

Serving tables invite joins that recompute fan out mistakes in friendlier shapes. A daily store mart joined to a monthly category target without explicit grain rules multiplies revenue silently. Semantic models prevent this by declaring join relationships and primary keys, while prepared datasets document the grain of every column. Analysts need rules for semi additive measures such as balances, which sum across accounts but not across time. Calendar dimensions must align fiscal periods with posting dates consistently across models, or quarter totals drift by dataset. Testing explores against finance close totals catches grain faults before managers do. Exam stems hide double counting inside plausible joins, testing whether candidates check cardinality before trusting sums. The preparation lesson generalises: every serving asset publishes its grain, keys, additive properties, and tested totals. Dashboards then compose safely. Without grain contracts, pretty visualisations industrialise arithmetic errors at executive speed.

Grain alignment needs test totals that survive model changes. The analytics pipeline computes control sums from finance close tables and compares every serving mart build against them by period, region, and category. A failed reconciliation blocks model deployment with the offending join path named, rather than letting managers discover drift in the meeting. Dimensional changes such as store region reassignments get point in time treatment, preserving historical reporting under the regions that applied then while current views use current assignments. Slowly changing dimension handling belongs in dataset contracts, stated per attribute. Exam visualisation scenarios hide fan out and restatement faults inside plausible joins. Control totals, grain declarations, and cardinality rules form the defence together. Prepared datasets make dashboards fast. Tested grain discipline makes them right. Review both properties on every model release with the same seriousness, and publish reconciliation status beside freshness on the dashboard surface managers actually read.

## How it works in practice

The engineer models the prepared daily mart in LookML with one agreed margin measure and an explore over approved joins. The snippet below shows the measure definition pattern carried in a view file.

```text
view: daily_sales {
  sql_table_name: retail-prod-01.serving.daily_sales ;;
  dimension: sale_date {
    type: date
    primary_key: true
  }
  measure: gross_margin {
    type: sum
    sql: ${revenue}-${cost} ;;
    value_format_name: usd
  }
  measure: revenue {
    type: sum
    sql: ${TABLE}.revenue ;;
  }
}
```

Every manager dashboard now uses the same gross margin measure against the same daily mart, so regional numbers reconcile in the Monday meeting. Filter changes hit aggregated rows rather than order history, and response time drops from minutes to seconds. Drill through to line detail remains available for investigators with a warning about scan cost. Complaints split correctly afterwards: speed tickets go to serving table sizing, definition tickets go to the model owner, and neither masquerades as the other.

Validating the retail mart, the analytics engineer reconciles daily totals against finance close by store and category, catching a target join that duplicated revenue across regions. The explore gains explicit cardinality rules and the serving table documentation states its grain on the dataset page. Manager totals now agree with finance in the Monday meeting, and the reconciliation test runs in the model change pipeline so future joins cannot reintroduce fan out silently.

### Comparison

| Visualization problem | Prepared dataset fix | Semantic model fix |
| --- | --- | --- |
| Slow interactive filters | Aggregate mart at viewing grain | Approved joins without fan out |
| Inconsistent margin numbers | Single governed mart source | One measure definition in LookML |
| Distrust from stale views | Refresh cadence with labels | Datagroups and visible freshness |
| Broken drill paths | Line detail table for investigators | Explore paths with cardinality rules |

Speed and agreement are separate defects. Prepared tables fix speed, semantic models fix agreement.

:::warning Common pitfalls
- Pointing interactive dashboards straight at raw order lines.
- Letting each dashboard author define margin in private SQL.
- Summing distinct counts across days as if they were additive.
- Hiding refresh timing so users cannot judge staleness.
- Joining through many to many paths with no cardinality rules.
:::

:::exam-lens Exam focus
- Prepare serving aggregates at the grain dashboards actually view.
- Centralise metric definitions in a semantic model such as LookML.
- Respect grain and additivity rules for measures.
- Label freshness and match refresh cadence to decisions.
:::

## Summary

- Dashboard ready datasets are aggregated at viewing grain.
- Semantic models define measures once for every consumer.
- Grain discipline prevents invalid sums and broken joins.
- Visible freshness turns distrust into informed use.
- Speed fixes live in serving tables, agreement fixes live in models.
