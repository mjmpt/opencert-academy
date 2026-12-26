---
id: pde-l-3.4
exam: gcp-pde
exam_version: "standard exam guide v4.2 (version taken from the PDF title; no date printed)"
objective_ids: [pde-3.4]
lang: en
title: "Designing for a data platform: landing, integration and serving layers"
summary: "Landing centralises source evidence and replay. Integration owns shared definitions such as customer. Serving protects consumers from foundation changes. Platform services stop teams reinventing governance. Teams extend foundations instead of forking them."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/framework
    title: "Google Cloud Well-Architected Framework"
    checked: 2026-12-10
    expect: ["well-architected framework"]
  - url: https://cloud.google.com/bigquery/docs/views-intro
    title: "Introduction to views in BigQuery (Google Cloud)"
    checked: 2026-12-10
    expect: ["views"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A bank group runs forty data projects built at different times by different teams. Definitions of customer differ by region, each project lands copies of the same feeds, and regulators ask for one lineage trail across the group. Leadership funds a shared data platform with landing, integration, and serving layers, common contracts, and central governance. The platform architect must draw the layers, assign ownership per layer, and explain how departmental teams build on shared foundations without forking them.
:::

:::predict A regional team reports that a serving dashboard broke after an upstream feed added a field. Landing still contains the original files, integration has the validated shared customer definition, and only the serving view changed unexpectedly. Where should the team correct the consumer contract?
Repair the serving view or mart contract while retaining landing evidence and the integration definition. The source addition is not proof that the shared customer model is wrong; the break is at the consumer boundary.
:::

## What you need to know

### Landing absorbs source chaos once

The landing layer receives data from many sources in immutable form with manifests, credentials isolated per source, and minimal transformation. Its job is survival and evidence: nothing is lost, arrival times are recorded, and raw bytes can be replayed into any later layer. Centralising landing ends the pattern where each team invents its own copy of every feed with subtly different timing. Source teams publish to landing contracts, and platform teams operate the ingestion machinery. The exam signal is duplicated feed handling causing divergent numbers. The platform answer lands each source once, centrally governed, then derives team datasets from that single evidence base.

### Integration owns shared meaning

The integration layer cleans, conforms, and joins landed data into shared entities such as customer, account, and product with group wide definitions. Master data rules, deduplication, and cross source reconciliation live here, owned by named stewards. A customer definition decided in integration serves retail, corporate, and risk consumers consistently, instead of three regional dialects. Integration outputs curated tables and events with contracts, quality gates, and lineage. Departmental teams may add domain models downstream, but they consume shared entities rather than redefining them. Stems that complain definitions differ by team are asking for this layer with stewardship. Tooling choices matter less than the ownership of meaning, which no scheduler can supply.

### Serving shapes data for consumers

The serving layer publishes consumption ready assets: warehouse marts, authorised views, dbt style models in effect if not in name, dashboards datasets, ML feature sets, and shared listings. Each serving asset carries an owner, freshness promise, sensitivity classification, and access policy. Serving isolates consumers from integration internals, so a platform refactor does not break forty dashboards overnight. Views over curated tables give stable shapes while columns evolve behind them. The exam trade appears in stems where analysts query raw tables directly and break on every source change. The platform answer interposes serving contracts between consumers and volatile foundations. Consumers get stability, platform teams get freedom to restructure integrations.

### Platform services bind the layers

Around the three layers sit shared platform services: identity and perimeter controls, catalog and lineage, quality frameworks, orchestration standards, cost allocation, and environments for development and test. Teams plug into these services instead of reinventing them per project. A new domain dataset inherits landing patterns, quality gates, catalog registration, and access reviews by being created inside the platform rather than beside it. Funding models follow the same lines: shared landing and integration costs allocated per use, serving costs charged to consuming teams. Exam scenarios describe platform gaps as repeated reinvention across projects. The remedy is shared services with standards, because forty private platforms cost more than one governed platform plus team extensions.

### Platform adoption and team autonomy

Shared platforms fail socially when central teams become bottlenecks for every departmental need. The layer model resolves this by standardising foundations while leaving domain semantics to teams. Landing contracts, integration entities, and serving patterns are platform owned, while product definitions, dashboard logic, and experiment pipelines belong to domain teams building on those foundations. Self service paved roads, templates, and platform support hours keep autonomy fast without forking governance. Funding follows usage so teams feel the cost of heavy patterns they choose. Exam stems describe either forty forking platforms or one central queue blocking deliveries. The sound answer sits between: shared foundations with team autonomy at the edges. Platform reviews measure adoption and lead time, not only compliance. A platform nobody wants to use will be routed around regardless of its diagrams. Design the operating model with the same care as the layers.

Platform layering also needs an escape valve for genuine departmental divergence. A research team may need a novel integration pattern before it belongs in shared entities, and forcing standardisation at that stage either blocks experimentation or drives shadow platforms. The platform offers a governed sandbox path: landing contracts and catalog registration remain mandatory, while integration logic stays team owned until patterns prove reusable. Graduation criteria promote successful sandbox patterns into shared layers with stewardship. This valve preserves the platform promise without pretending all data work converges on day one. Exam scenarios sometimes present centralisation as an unqualified good, then describe delivery stalls. The balanced design centralises evidence, identity, and cataloguing first, conformance second, and domain experimentation always allowed at the edges under governance. Teams that can experiment inside the platform have no reason to leave it.

## How it works in practice

The architect publishes serving views over the integrated customer table so regional dashboards stop querying volatile sources. The statement below creates an authorised style serving view with explicit columns for one region consumer.

```sql
CREATE OR REPLACE VIEW `bank-prod-01.serving.customer_eu`
AS
SELECT
  customer_id,
  country_code,
  customer_since,
  risk_segment
FROM `bank-prod-01.integration.customer`
WHERE country_code LIKE 'EU%'
```

Regional dashboards now read a stable serving shape while the integration team remodels customer conformance behind it. A definition change for risk segment flows through integration once, gets quality gated, and reaches every consumer through the same view contract. Landing evidence remains immutable for audit replay, and the group lineage trail runs source, landing, integration, serving, dashboard. The platform did not centralise thinking, it centralised foundations so teams could differ safely at the edges.

After launch, the bank platform publishes self service templates for landing new feeds and serving marts, with integration stewards consulting on entity definitions. Regional teams onboard sources in days using the paved road, and their dashboards inherit lineage and quality signals automatically. A central change queue disappears because teams ship domain logic independently on governed foundations. Quarterly reviews show adoption climbing while duplicate feed handling falls, the operating outcome leadership funded.

### Comparison

| Layer | Owns | Consumers see |
| --- | --- | --- |
| Landing | Immutable source evidence | Arrival and replay guarantees |
| Integration | Shared entities and definitions | Conformed customer and account |
| Serving | Contracted consumer assets | Stable views and marts |
| Platform services | Catalog, quality, access, cost | Inherited governance by default |

When definitions diverge, fix meaning in integration. When dashboards break on source changes, fix contracts in serving.

:::warning Common pitfalls
- Letting every team land private copies of the same feeds.
- Defining customer independently in each departmental project.
- Pointing dashboards at raw landing tables with no serving contract.
- Centralising domain logic so teams cannot extend shared foundations.
- Building layers without catalog, lineage, and cost services around them.
:::

:::exam-lens Exam focus
- Land each source once with immutable evidence and manifests.
- Conform shared entities in integration with named stewards.
- Serve consumers through contracted views and marts.
- Provide catalog, quality, access, and cost as shared services.
:::

## Summary

- Landing centralises source evidence and replay.
- Integration owns shared definitions such as customer.
- Serving protects consumers from foundation changes.
- Platform services stop teams reinventing governance.
- Teams extend foundations instead of forking them.
