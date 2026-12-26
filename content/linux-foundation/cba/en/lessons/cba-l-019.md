---
id: cba-l-019
exam: cba
objective_ids:
- cba-3.1
lang: en
title: The catalog as an ownership and metadata index
summary: Use catalog entities to connect software identity, ownership, lifecycle, and discoverability across teams.
origin: ai-draft
sources:
- url: https://backstage.io/docs/features/software-catalog/
  title: Backstage Software Catalog
  checked: '2026-12-13'
  expect:
  - keeps track of ownership and metadata for all the software
  - The source of truth for the components in your software catalog are metadata YAML files
- url: https://backstage.io/docs/features/software-catalog/descriptor-format/
  title: Descriptor Format of Catalog Entities
  checked: '2026-12-13'
  expect:
  - apiVersion
  - metadata
  - spec
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current public CBA curriculum, unversioned
---

:::brief Scenario
A regional bank has hundreds of APIs, batch jobs, and customer-facing services owned by different teams. During an incident, responders find a repository but cannot tell who supports the service or which system depends on it. The platform team needs a shared inventory that ties software identity to accountable owners and useful operational context.
:::

## What you need to know

### Purpose: describe software and its relationships

The Backstage Software Catalog keeps a consistent record of software entities and their metadata. A catalog entry can represent a service, website, library, data pipeline, API, or other supported kind. Teams use the catalog to find software and the people responsible for it. It gives a developer portal a common index that other plugins can use to present tools and related information.

The catalog is not a runtime monitor, source control replacement, incident manager, or complete configuration database. Its value depends on useful metadata and reliable ownership. A service page may link to a repository, documentation, or monitoring view, but those links do not make Backstage the system that operates those tools. During an incident, the catalog can help route a question to the owning team. The owning team and its operating tools remain authoritative for support rotations, alerts, and live health unless the organization deliberately integrates those facts.

### Entities and identity

An entity has an envelope with `apiVersion`, `kind`, `metadata`, and `spec`. The API version and kind tell Backstage which schema and entity type to interpret. Metadata identifies and describes the entity. The specification holds kind-specific details such as component type, lifecycle, owner, system, or API definition. Entity names are stable identifiers within their namespace and kind. Choose names that make sense to humans and avoid changing them casually, because references and integrations may depend on them.

For example, a billing API may be an API entity, its implementation a Component, and the customer billing domain a System. A Domain can group related systems. These are separate records linked by references and relations, rather than one oversized record containing every fact. This separation lets a team discover components by system or ownership while keeping each entity focused on its role. References must resolve to entities known by the catalog for relationships to be useful.

Ownership is operational metadata, not decorative text. A team reference can connect a component to a Group entity. The owner is the team expected to maintain the software record and respond through the organization’s agreed process. A display label that says “Payments” is weaker than a valid owner reference if no corresponding team entity exists. Establish team entities and naming conventions before bulk onboarding, then validate references as part of the ingestion workflow.

### Metadata that helps people act

The standard descriptor format supports descriptions, labels, annotations, tags, and links. Descriptions should say what the software does in terms a neighboring team can understand. Tags are useful for broad classification, such as a language or operational category. Labels and annotations have distinct purposes and schemas. An annotation is often an integration hint, such as a repository slug consumed by a plugin. Do not invent a key and expect a plugin to understand it. Use the documented key expected by that integration.

The `spec` shape depends on `kind`. A Component might declare a type, lifecycle, owner, and system. An API might declare its protocol type and definition. A Resource can represent infrastructure used by software. Values like `production` are vocabulary choices that an organization should apply consistently. If one team uses `prod`, another uses `live`, and a third uses `production`, filters and reports become less dependable even if all entries parse.

Metadata files are a human-maintainable source for catalog entities. Keeping them with the relevant code means the team that owns the software can propose changes through its normal source-control review. Backstage harvests those descriptors, validates them, and visualizes the resulting entities. This arrangement improves traceability, but it does not guarantee that every repository has a descriptor or that every descriptor is accurate. A catalog program needs ownership expectations, validation, and routine cleanup.

### Compare catalog information with adjacent systems

The catalog provides a common software map and relationships. A repository remains the source for code. An observability platform remains the source for metrics and traces. A ticket system remains the record of a particular work item. Backstage pages can link these views to the software entity, which reduces context switching without copying every operational detail into catalog YAML.

| Record or system | Best use | What the catalog contributes |
|---|---|---|
| Component entity | Identify a software unit and its owner | Shared discovery and relationships |
| Group entity | Represent a team or organizational group | A resolvable owner for software |
| System or Domain entity | Group related components and systems | A navigable architecture view |
| Monitoring platform | Show live telemetry and alerts | A contextual link from the software record |
| Source repository | Review and store code and descriptors | A source location for catalog metadata |

Catalog relationships are useful only when entity identity and references stay coherent. A component with a wrong owner can send incident work to the wrong queue. A duplicated service with two names can fragment search, ownership, and plugin data. Before adding records, agree on who may create or rename entities and how retired software is represented.

## How it works in practice

The bank selects one customer billing API and its implementation as a pilot. The API team owns the descriptor in the repository with the service, and the platform team defines the accepted entity naming and lifecycle conventions. A simplified component descriptor might look like this:

```yaml
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: billing-service
  description: Processes customer billing requests
  tags:
    - java
  links:
    - url: https://git.example.org/payments/billing-service
      title: Repository
spec:
  type: service
  lifecycle: production
  owner: payments-team
  system: customer-billing
```

The team checks that `payments-team` and `customer-billing` resolve to intended Group and System entities. It confirms the service name is unique within the relevant entity namespace and that the link points to a repository users can access. It then reviews the descriptor as code. The goal is not to place credentials, customer data, or rapidly changing incident state into metadata. The goal is a durable identity and reliable pointers.

After the descriptor is ingested, responders browse `/catalog`, search for `billing-service`, and inspect the owner and linked repository. A service plugin can use supported annotations to connect the entity to monitoring or build tools. The team tests those integrations with the exact annotation keys documented by each plugin. If a link is stale, the owner updates the metadata through the normal review process. This makes changes auditable and avoids a separate manual edit in the portal.

For a broader rollout, the platform team first samples different kinds of software and owners. It checks that lifecycle and type values are applied consistently, that references resolve, and that descriptors have useful descriptions. It tracks missing or stale records as catalog quality work. A count of entities alone is not evidence that responders can use the catalog. Search results should lead to the right owner and current context.

### Worked review: the owner field is valid but sends tickets nowhere

A service team reports that incidents for `invoice-api` are being routed to a retired group. The entity page displays `group:payments-platform`, and the descriptor passes schema validation. One explanation is stale browser cache. Another is that the catalog has not processed the latest descriptor. The repository history shows the owner change merged yesterday, and the catalog entity response still contains the old group. A separate team directory lookup confirms that `payments-platform` is inactive. These observations distinguish a syntactically valid descriptor from a current, useful ownership record.

The catalog maintainer checks the entity’s source location and the descriptor at that exact revision. The file still names the retired group; the change that the service team expected updated a README, not the catalog descriptor. The responsible service team confirms that the active owner is `group:payments`. The maintainer updates the descriptor, verifies that the referenced Group entity exists, and checks the catalog API after ingestion. The service page now shows the active owner, and a test ownership lookup resolves to the current team.

The team records the repository path, descriptor revision, owner reference before and after, and ingestion result. It does not treat the display label as proof that the group is active. It also avoids editing the entity directly in a way that would be overwritten by its source. Catalog metadata is useful because it points people toward an accountable source and owner, but its value depends on maintenance and relationships being checked.

This incident has three separate questions: Is the YAML valid? Did the catalog ingest the expected source revision? Does the referenced owner represent an active team? A “yes” to the first does not answer the other two. Entity identity and metadata should be reviewed in the context of the source of truth. If ownership changes during a reorganization, update the descriptor and related group data through their owned workflows, then confirm the resulting entity rather than relying on a successful merge alone.

:::predict The descriptor is valid, but the catalog still shows a retired owner and the repository’s current descriptor names that same retired group. What is the next useful action?
Confirm the active owner with the service’s accountable team, update the source descriptor through review, and verify that the referenced Group exists after catalog ingestion. Cache clearing cannot correct an unchanged source record.
:::

:::warning Common pitfalls
- **Treating the catalog as live monitoring.** Link to the operational source and use that source for current health.
- **Using free-text ownership.** Reference a real team entity so ownership can be navigated and validated.
- **Putting every detail in one entity.** Model components, APIs, teams, systems, and resources as distinct related entities where appropriate.
- **Changing entity names casually.** Check references and integration dependencies before renaming a stable identifier.
- **Using arbitrary annotations.** Confirm the exact key and expected value with the consuming plugin documentation.
- **Assuming ingestion means correctness.** Review missing owners, stale links, duplicates, and inconsistent vocabulary over time.
:::

:::exam-lens Exam focus
- Explain how the catalog supports software ownership and discovery.
- Recognize the entity envelope and the roles of metadata and specification fields.
- Distinguish a catalog relationship from the operational function of a linked system.
- Identify why stable names and resolvable owner references matter.
:::

## Summary

- The catalog organizes software entities, metadata, ownership, and relationships.
- Descriptors can live with code and be maintained through normal source-control review.
- Entity kind determines the meaning and expected shape of `spec`.
- Valid owners and consistent identifiers make discovery actionable.
- Integrations can link catalog entities to operational tools without replacing them.
