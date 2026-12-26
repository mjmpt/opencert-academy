---
id: pde-l-4.1b
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-4.1]
lang: en
title: "Visualization performance and trust: caching, extracts and metric governance"
summary: "Result caching absorbs synchronized dashboard opens. Certified extracts stop spreadsheets forking the truth. Trust comes from owners, freshness, and checkable definitions. Dashboard security must match warehouse column sensitivity. Peak open load is a caching problem before it is a capacity problem."
origin: ai-draft
sources:
  - url: https://cloud.google.com/bigquery/docs/views-intro
    title: "Introduction to views in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["views"]
  - url: https://cloud.google.com/looker/docs/intro
    title: "Looker introduction (Google Cloud)"
    checked: 2026-12-10
    expect: ["Looker"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
The retail dashboards now run on prepared marts, yet Monday trading hits a wall. Two hundred managers open the same tiles over a slow warehouse link, several tiles time out, and a regional director overrides the numbers in the meeting with a spreadsheet extract from Friday. The analytics lead must add sensible caching, govern extracts so official numbers come from certified metrics, and make trust visible through data freshness, owners, and drill rules that keep executives on the same numbers as store managers.
:::

:::predict Monday opens generate 180 identical tile queries within three minutes; warehouse utilization remains below its alert threshold, and the same tiles run quickly after the opening surge. What evidence supports the first remediation?
Use an appropriate result cache or governed extract for repeated identical requests, then verify freshness behavior. The short synchronized spike with low sustained utilization supports duplicate demand, not a general capacity shortage.
:::

## What you need to know

### Cache results, not confusion

Dashboard caching stores query results for reuse across viewers with identical parameters, which turns the Monday open rush into mostly cache hits. Cache lifetime trades freshness against load: a five minute cache suits intraday trading views, while a daily close dashboard can cache until the next refresh. Caching helps identical queries and does nothing for unique exploratory filters, which still need serving tables sized well. Cache invalidation must align with data refresh or users see correct definitions applied to stale rows. Exam stems describe timeout storms at peak open with unchanged definitions. The expected response includes result caching plus prepared sources, not a permanent warehouse sized for the Monday spike alone. Capacity purchased for fifteen minutes of weekly load is the expensive answer the stem is warning about.

### Extracts need governance

Extracts pull data out of governed systems into spreadsheets, files, and local tools. Ungoverned extracts fork the truth: the director spreadsheet from Friday contradicts the live dashboard on Monday, and nobody can reconcile versions in the meeting. Governance does not ban extracts, it certifies them. Certified extracts carry source query or model reference, extraction timestamp, owner, and definitions identical to the dashboard. Sensitive extracts follow access rules of the source, with expiry for stored copies. Exam language to watch includes unofficial spreadsheet, emailed extract, and numbers that never match. The fix is certified metric consumption with traceable extracts where mobility is genuinely needed. Banning downloads outright usually drives shadow copies underground instead of eliminating them.

### Certified metrics earn trust

Trust in dashboards comes from verifiable properties: one definition per metric, named owners, freshness labels, quality checks visible on the tile, and lineage from chart to serving table to integration source. Certification in a catalog or model namespace marks assets that passed those bars, while uncertified copies remain labelled as exploratory. Row level security ensures a manager sees only their region through the same dashboard, instead of separate extracts per region that drift. Testing metric definitions against finance close totals ties the semantic layer to audited reality. The director override incident is a trust failure, not a calculation failure. Certified metrics with visible owners give the meeting a single reference to argue from.

### Security travels into the dashboard

Visualization access inherits warehouse authorisation. A view or explore that exposes a sensitive column to broad dashboard viewers leaks through the friendliest interface in the company. Fine grained controls such as column policies in BigQuery, view definitions with restricted columns, and Looker access grants per model or explore align dashboard visibility with source sensitivity. Aggregates that are safe at store level may become identifying at individual customer level, so drill granularity needs review. Exam stems slip sensitive fields into shared dashboards as a convenience. The correct design restricts columns and drill paths while keeping safe aggregates open. Security reviewed at the serving layer prevents the dashboard from becoming the weakest governed surface.

### Dashboard debt and retirement of stale views

Serving layers accumulate dashboard debt as experiments and one off reports harden into assumed official numbers. Usage telemetry shows which tiles and explores earn trust through regular opens by accountable teams. Unopened views claiming certification mislead newcomers who find them through search. Retirement workflows archive stale assets with owner notice periods, redirect links to successors, and remove schedules that still burn warehouse capacity. Certified status expires unless owners revalidate definitions against cost and quality evidence annually. Exam stems mention duplicate dashboards with divergent numbers as a trust problem, not merely clutter. Curation is the fix, operated like any product lifecycle. A small serving layer whose assets carry owners, freshness, and usage evidence beats a sprawling gallery where the correct number hides among zombies. Measure opens per asset quarterly and let evidence drive retirement conversations with owners present.

Cache behaviour needs consumer facing honesty. Dashboard tiles served from cache should expose refresh timing with the same prominence as data freshness, so a cached value at 09:05 over data refreshed at 09:00 never masquerades as live computation. Cache hit rates by tile guide which dashboards deserve shaped serving tables and which remain exploratory. Invalidation bugs where definitions change but cached results persist get tested in model deployments, with cache purge steps in release checklists. Exam scenarios combine timeout spikes with trust complaints, and caching sits at their intersection. Done well, caching solves the spike and preserves trust through labelling. Done silently, it solves the spike and destroys trust the first time a corrected metric fails to appear. Treat cache policy as part of the metric contract: lifetime, invalidation trigger, and visible age, reviewed by the owning analytics engineer alongside definitions.

## How it works in practice

The team enables result caching aligned to the hourly mart refresh, marks the certified explores, and restricts customer identifiers at the view. The SQL below defines the manager serving view with regional row filtering handled by identity aware access in the model layer, keeping identifiers out entirely.

```sql
CREATE OR REPLACE VIEW `retail-prod-01.serving.manager_daily`
AS
SELECT
  sale_date,
  region_code,
  store_id,
  category,
  revenue,
  gross_margin
FROM `retail-prod-01.serving.daily_sales`
WHERE region_code IS NOT NULL
```

Monday open now serves most tiles from cache until the next hourly refresh, and the remaining live queries hit the daily mart instead of raw lines. The certified explore carries the owner and freshness label into the meeting, and the director extract is replaced by a certified export stamped with the same definitions and timestamp. Identifiers never enter the manager view, so drill rules stay safe by construction. Trust recovered because speed, definitions, and security were fixed as one serving design.

Reviewing dashboard usage, the analytics lead finds sixty certified tiles with four accounting for ninety percent of opens. Owners retire or merge the tail over one quarter, redirecting bookmarks and stopping abandoned schedules. The remaining certified set carries owners and freshness labels that survive scrutiny. Monday meeting arguments now reference definitions by name instead of screenshot archaeology, and warehouse spend on zombie queries disappears from the job history ranking.

### Comparison

| Trust failure | Symptom in the meeting | Serving design response |
| --- | --- | --- |
| Cold cache timeouts | Tiles time out at open | Result caching aligned to refresh |
| Forked spreadsheet truth | Director numbers never match | Certified extracts with definitions |
| Uncertain ownership | Nobody can defend the metric | Certified assets with named owners |
| Over exposed drill path | Identifiers on shared dashboards | Column restrictions at serving layer |

Treat timeout complaints, definition complaints, and security complaints as three different defects with three different fixes.

:::warning Common pitfalls
- Caching without aligning invalidation to data refresh timing.
- Banning extracts outright, which drives shadow copies instead.
- Certifying visuals while underlying definitions stay duplicated.
- Exposing customer identifiers through manager drill paths.
- Buying peak capacity for a fifteen minute weekly open rush.
:::

:::exam-lens Exam focus
- Align cache lifetime with refresh cadence and decision rhythm.
- Govern extracts as certified, stamped, owned artefacts.
- Mark certified metrics with owners, freshness, and lineage.
- Restrict sensitive columns and drill paths at the serving layer.
:::

## Summary

- Result caching absorbs synchronized dashboard opens.
- Certified extracts stop spreadsheets forking the truth.
- Trust comes from owners, freshness, and checkable definitions.
- Dashboard security must match warehouse column sensitivity.
- Peak open load is a caching problem before it is a capacity problem.
