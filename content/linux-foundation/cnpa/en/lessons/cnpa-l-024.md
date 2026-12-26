---
id: cnpa-l-024
exam: cnpa
objective_ids:
- cnpa-5.2
lang: en
title: A service catalog backed by APIs
summary: Use catalog entities and API queries as a governed interface for discovery, integrations, and consistent
  service metadata.
origin: ai-draft
sources:
- url: https://backstage.io/docs/features/software-catalog/descriptor-format/
  title: Descriptor Format of Catalog Entities
  checked: '2026-12-13'
  expect:
  - structure and semantics are the same in both cases
  - descriptor files are on YAML format
- url: https://backstage.io/docs/features/software-catalog/software-catalog-api/
  title: Backstage Software Catalog API
  checked: '2026-12-13'
  expect:
  - JSON based REST API
  - output of all processing and the stitching process
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current CNCF CNPA curriculum, unversioned
---

:::brief Scenario
A logistics company has hundreds of services across several source control organizations. The portal shows teams different inventories because each plugin keeps its own list, and a deployment dashboard cannot reliably identify the service owner. The platform group needs an API-driven catalog that provides consistent entity records and supports useful queries without turning the catalog into a second, manually maintained database.
:::

## What you need to know

### Catalogs describe entities and relationships

A service catalog is a maintained inventory of software and related entities. It gives developers and operators a shared way to identify components, APIs, systems, teams, and resources. Each entity has a kind and a namespace, a name, metadata, and a specification. Relationships connect entities, such as a component belonging to a system or being owned by a group. This structure lets a portal combine service ownership with links to source, documentation, and operational tools.

In Backstage, descriptor files are commonly YAML and can be stored with the code. The catalog can ingest those descriptors and expose processed entities as JSON through its API. The YAML descriptor and API representation share structure and semantics, though the API may include processing results and stitched relations. Consumers should use the catalog’s returned entity model rather than assume that an API response is simply the original file copied unchanged.

### Agree on entity identity and metadata

An entity reference identifies a kind, namespace, and name. Consistent references matter because integrations need to resolve the same service across deployments, incidents, and ownership records. Names should follow a stable convention, and teams should avoid creating duplicate records for one component. Metadata such as description, tags, annotations, and links supports discovery and integrations. The specification carries kind-specific data, such as a component’s type, lifecycle, owner, and system.

The catalog is only useful when records have responsible maintainers. A record imported from a repository may become stale after a team moves or a service changes lifecycle. Prefer a source of truth that the owning team can change in its normal workflow. Use external integrations when the data genuinely belongs to another authoritative system. Define conflict handling and removal behavior so an old source does not overwrite a newer owner or leave abandoned entities visible indefinitely.

### API queries support other platform tools

A catalog API allows dashboards and automation to query entities rather than scraping portal pages. Backstage documents a JSON-based REST API for external systems. A client can select entities using filters, request a subset of fields, order results, search text, and paginate through results. Query results contain processed entities. For example, an operations dashboard can ask for service components owned by a group and display their lifecycle and documentation links.

Query semantics matter. In Backstage’s entity query API, conditions inside one filter set are combined with AND, while separate filter sets are combined with OR. A client that needs components owned by either team A or team B can express two filter sets. A client that needs production services owned by team A should put both conditions in one set. Read the API documentation for the installed version, endpoint base URL, authentication requirements, and paging behavior before coding an integration.

### API-driven does not mean API-only

A reliable catalog combines clear data ownership with a usable API. Teams may contribute descriptors through source control, while an integration ingests records from a managed source. API consumers retrieve the normalized catalog view. The catalog backend remains responsible for validating entities, resolving references, and making supported query results available. Avoid making a separate custom database the preferred source unless there is a specific ownership or lifecycle requirement.

Consumers should handle errors, timeouts, pagination, and entity changes. Cache data only when the integration can tolerate a short delay, and provide a way to refresh or reconcile it. Do not treat the absence of an entity in one incomplete page as proof that the service was deleted. Use stable entity references rather than display titles, which may change for clarity. Apply authorization to API calls and avoid returning sensitive annotations to audiences that should not see them.

### Compare catalog integration choices

| Choice | Source of record | Strength | Main concern |
|---|---|---|---|
| Descriptor in service repository | Owning team’s source control | Changes follow the code review workflow | Requires teams to maintain valid metadata |
| Static catalog location | Platform configuration | Central onboarding for known locations | Platform team can become a metadata bottleneck |
| External integration | Another managed system | Avoids duplicating data owned elsewhere | Requires mapping, sync, and conflict rules |
| Custom API consumer | Catalog API response | Reuses normalized entities for dashboards | Must handle auth, pagination, change, and errors |

## How it works in practice

The logistics platform wants a dashboard of production services owned by `group:default/fleet-platform`. The service repository contains a descriptor with the ownership and lifecycle fields. The catalog ingests the descriptor, validates it, and exposes the final entity to API clients. A simplified descriptor might look like this:

```yaml
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: route-planner
  description: Route planning service
  tags:
    - go
spec:
  type: service
  lifecycle: production
  owner: group:default/fleet-platform
  system: dispatch
```

The exact allowed fields and entity kinds depend on the catalog model and installed extensions. The platform team should validate the descriptor against its current schema and confirm that the owner and system references resolve. A syntactically valid YAML file can still contain an unknown group or inconsistent metadata.

An API client can query entities with a URL shaped like this, where the base URL is the organization’s configured catalog endpoint:

```text
GET /api/catalog/entities/by-query?filter=kind=component,spec.owner=group:default/fleet-platform,spec.lifecycle=production&limit=50
```

The client must URL-encode query values as required by its HTTP library. The filter set selects entities matching all three conditions. The response includes items and paging information. If the response includes a next cursor, the client can request the next page rather than assuming fifty records is the complete inventory. The API can also limit returned fields if the client needs only a small view.

The integration should use an identity authorized to read the needed catalog data. Where the endpoint requires a bearer token, obtain it through the documented identity flow and keep it out of source code and logs. A scheduled dashboard job should apply bounded retries for transient errors, report stale data, and distinguish an empty result from a failed request. If the catalog is unavailable, the dashboard should show the time of its last successful refresh rather than presenting an old list as current.

For adoption, start with one team and compare three views: the repository descriptor, the entity returned by the API, and the service shown in the portal. Confirm the owner, lifecycle, system, links, and relations agree. Then add a second team to test namespaces and group references. Record the update owner and the expected sync delay. Finally, test a rename and a deleted repository to learn whether the integration updates or removes records as expected. This controlled rollout catches mapping defects before downstream systems depend on them.

The catalog incident has three concrete clues: the request succeeded with HTTP 200, the first response contains 50 items, and the response includes a cursor. The portal shows 137 matching entities. One engineer suspects that the source integration stopped ingesting records; another suspects that the dashboard identity cannot read the rest. The response metadata means pagination is the immediate explanation for the partial list. Fetch the next page, then check whether the combined result matches the UI under the same filter and identity. The exercise keeps the diagnosis focused on observable API behavior.

```oca-lab
{
  "id": "cnpa-024-catalog-pagination-triage",
  "type": "branch",
  "title": "Resolve an incomplete service catalog result",
  "start": "page",
  "nodes": {
    "page": {
      "prompt": "The API returned 50 matching entities and a next cursor with HTTP 200. What is the next diagnostic action?",
      "choices": [
        {
          "label": "Rebuild the source integration and reimport every repository",
          "outcome": "The team risks duplicate or disruptive ingestion work before checking the response's continuation mechanism.",
          "verdict": "avoid",
          "explain": "The successful response and cursor do not establish an ingestion failure."
        },
        {
          "label": "Follow the cursor with the same filter and identity, then compare the combined count",
          "next": "compare",
          "outcome": "The client tests whether ordinary pagination explains the dashboard's short list.",
          "verdict": "best",
          "explain": "A next cursor is direct evidence that the first page is not the complete result."
        }
      ]
    },
    "compare": {
      "prompt": "The second page raises the combined count to 137, matching the catalog UI for the same filter. What should the dashboard change?",
      "choices": [
        {
          "label": "Increase the first-page limit and treat any successful response as complete",
          "outcome": "A larger limit may still truncate results and hides the API's explicit continuation contract.",
          "verdict": "avoid",
          "explain": "Correct clients follow paging metadata rather than assuming a fixed inventory size."
        },
        {
          "label": "Implement cursor traversal and show refresh time or partial status when a page fetch fails",
          "outcome": "The dashboard can represent the complete inventory and disclose an interrupted refresh.",
          "verdict": "best",
          "explain": "The observed mismatch came from consuming one page only. Failure state must remain distinct from an empty result."
        }
      ]
    }
  }
}
```

:::predict A dashboard query returns only 50 services although the catalog UI shows more. The API response includes a next-page cursor and the request has no error. Is the strongest explanation an incomplete query, a missing catalog source, or an authorization failure?
The query stopped after the first page. Follow the returned cursor until the API indicates completion. Compare the resulting entity IDs with the UI using the same scope, filters and identity before investigating access or missing sources.
:::

:::warning Common pitfalls
- **Scraping portal HTML instead of querying the API.** HTML is a user interface and can change. Use the supported catalog API for integrations.
- **Treating a descriptor as the final API entity.** Processing and relation stitching can add or change information in the returned view.
- **Combining filters incorrectly.** Conditions in one filter set are ANDed; multiple sets are ORed. Check the intended logic with a small query.
- **Ignoring pagination.** A limited first response may omit entities. Follow cursors when building full inventories.
- **Using display names as identifiers.** Titles can change. Use stable entity references with kind, namespace, and name.
- **Duplicating authoritative metadata.** Establish which system owns each field and how conflicts or removals are handled.
:::

:::exam-lens Exam focus
- Describe why a service catalog uses consistent entity kinds, identity, metadata, and relationships.
- Explain how source descriptors and API representations relate.
- Identify when a REST API lets another platform tool consume normalized catalog data.
- Apply AND and OR semantics to filter sets in an entity query.
- Account for authorization, pagination, stale data, and ownership when integrating clients.
:::

## Summary

- A catalog provides discoverable records and relationships for software and platform entities.
- Descriptor files and API entities share semantics, while API processing may add stitched information.
- A REST API supports clients such as dashboards without scraping portal pages.
- Query filters, cursors, authorization, and error handling affect integration correctness.
- Assign field ownership and lifecycle rules so the catalog remains accurate over time.
