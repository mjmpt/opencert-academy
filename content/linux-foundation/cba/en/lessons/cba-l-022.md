---
id: cba-l-022
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-3.4
lang: en
title: Register and govern manual catalog locations
summary: Register entity source locations deliberately, understand static and API-managed registrations, and remove
  locations without orphaning or losing track of entities.
origin: ai-draft
sources:
- url: https://backstage.io/docs/features/software-catalog/configuration/
  title: Catalog Configuration (Backstage)
  checked: '2026-12-13'
  expect:
  - catalog.locations
  - cannot be removed through the catalog locations API
- url: https://backstage.io/docs/features/software-catalog/well-known-annotations/
  title: Well-known Annotations on Catalog Entities (Backstage)
  checked: '2026-12-13'
  expect:
  - backstage.io/managed-by-location
  - orphan
- url: https://backstage.io/docs/features/software-catalog/descriptor-format/
  title: Descriptor Format of Catalog Entities (Backstage)
  checked: '2026-12-13'
  expect:
  - 'kind: Location'
  - location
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
A media company is onboarding a small vendor-owned application that has no repository discovery integration. The platform operator adds its `catalog-info.yaml` URL to the catalog, but later discovers that production policy requires all entities to come from centrally reviewed configuration. The team must understand who registered the source, whether the entity is still managed, and how to retire the temporary registration without deleting unrelated catalog data.
:::

## What you need to know

### A location is a source registration

The catalog ingests entity data from locations. A location identifies a source and its type, such as a URL that a configured integration can read. A descriptor file can also contain a `Location` entity that refers to other locations. This lets a team organize sources and delegate discovery, but it means one registered location can be upstream of several entities.

Manual registration is useful when an entity source is not yet covered by an automated provider. It provides a controlled way to make a source visible while an integration or repository workflow is being prepared. It also introduces operational ownership: someone must know why the source was registered, what it contains, and whether it should remain active.

Backstage supports static location configuration through `catalog.locations`. Static entries are configured with the installation and cannot be removed through the catalog locations API. To remove one, change the configuration and deploy that change. URL locations use the catalog's URL reader processor, which depends on an integration able to fetch the target. For example, reading a GitHub file requires a GitHub integration configured for that host. A URL that a person can open in a browser is not automatically readable by the backend.

A location can also be registered through catalog APIs or an import workflow when the installation permits it. The API route and behavior depend on the installed Backstage version and plugins, so use the version's supported API or user interface rather than copying an endpoint from an old runbook. Before manual registration, determine whether catalog `readonly` mode is enabled. In readonly mode, the catalog API does not allow registering or deleting locations. This is commonly used when a remote source is intended to be mirrored through configured processors.

### Registration and entity ownership are related but distinct

The catalog adds `backstage.io/managed-by-location` to an entity to indicate the location from which it was fetched. It also may expose `backstage.io/managed-by-origin-location`, which identifies the location whose registration led to the entity. The two values are often equal. They can differ when a registered location delegates to another location, such as a `Location` entity referring to additional entity files.

One location can produce multiple entities. Therefore, a location is not equivalent to one entity, and deleting or changing a registration can affect a set of records. The catalog protects against accidental loss. If an entity was previously ingested and later is no longer backed by a registered location or configuration, it can remain in the catalog with `backstage.io/orphan: 'true'`. The orphan marker indicates that the entity needs operator attention. It does not mean the catalog should immediately delete the entity.

Static configuration locations have their own lifecycle. A location in `app-config.yaml` is removed by editing that configuration. API-managed locations have a different lifecycle and may be removed through the supported location API if the catalog is writable. Do not mix these procedures. Removing a URL from a repository file alone does not remove a separate static configuration entry that points to it.

### Validate inputs and scope

A URL registration should point to a descriptor that the backend can read. Confirm the host is supported by an integration and that access credentials are provided through the integration's secure configuration. Do not put credentials in the URL or descriptor. Check that the target is the intended YAML file and that its entities pass catalog rules. By default, catalog rules allow Component, API, and Location kinds. If rules are customized, additional kinds may need explicit permission.

When a source is temporary, record its owner, reason, date, and planned transition. This can be done in the organization's change system rather than in a sensitive descriptor. If the team later adopts automated ingestion, verify the new provider discovers the same entities before removing the manual registration. Compare entity references and source annotations, then confirm that duplicate or skipped-name behavior is understood. Configuration errors are logged for investigation, and duplicate `metadata.name` entries may cause one descriptor to be skipped.

## How it works in practice

A team tests a vendor descriptor using an API-managed registration in a non-production catalog. Its URL is under a configured GitHub integration. The operator validates ownership and source content, then confirms that the resulting entity appears once. The short-term record includes the service owner and a review date in the team's change ticket.

```yaml
catalog:
  locations:
    - type: url
      target: https://github.com/acme/vendor-catalog/blob/main/payments/catalog-info.yaml
```

This snippet demonstrates a static configuration entry. It should be used only when the organization wants the location controlled with deployment configuration. Removing the entry requires a reviewed configuration change and deployment. For an API-managed registration, use the supported catalog import or locations interface in the deployed installation, and retain the resulting location reference in the change record.

A safe transition to discovery can follow this sequence:

1. Record the current manual location and enumerate the entities it supplies.
2. Configure the approved integration or provider in a test environment.
3. Run discovery and compare entity references, owners, kinds, and source locations.
4. Check for duplicate names and processing errors in catalog logs.
5. Confirm the new source is active before withdrawing the old registration.
6. Remove a static entry through configuration, or remove an API-managed location through the supported API when the catalog is writable.
7. Review any remaining orphan markers and determine whether each entity should be restored, retained for investigation, or deleted through the approved cleanup procedure.

Do not treat an orphan marker as a cleanup command. It is an indication that the entity no longer has a live source that keeps it active. In a change window, export or record the affected entity references and investigate the reason first. If the former registration was removed in error, restore the source rather than editing the managed annotation directly. If retirement is intentional, follow the organization's data retention and catalog cleanup process.

### Static configuration and manual API registration

| Property | Static `catalog.locations` entry | API-managed location |
|---|---|---|
| Source of truth | Deployment configuration | Catalog location registration workflow |
| Removal path | Edit configuration and deploy | Supported catalog API or UI when writable |
| Works with readonly mode | Yes, as configured ingestion | Registration and deletion are disabled |
| Typical use | Centrally governed, durable source | Temporary onboarding or controlled manual import |
| Main review concern | Config change and integration access | Registration ownership and later retirement |

A location can be a URL or another supported location type. The type determines how the target is interpreted. For production data, local `file` locations are intended for development, tests, and examples rather than deployment. They depend on filesystem paths in the backend environment, which can differ between a developer laptop and a container. Prefer a remote, governed source for production ingestion.

:::predict The deployment preview shows the build completed, but the new page is blank. The browser console reports a missing frontend module, while the backend health endpoint and catalog API both return normally. Which layer should you inspect first?
The browser evidence points to frontend loading or route composition. Backend health and catalog responses make a backend outage a weaker explanation. Confirm the app bundle includes the plugin and that the route is registered before changing catalog data or restarting backend services.
:::

:::warning Common pitfalls
- **Trying to delete a static location through the API.** Remove it from configuration and deploy the reviewed change.
- **Assuming browser access proves backend access.** Verify the matching integration and backend read permissions.
- **Removing a source before its replacement is active.** Compare the discovered entities first and inspect resulting orphan markers.
- **Treating a Location entity as a single Component.** A location can lead to multiple entities, so assess the full downstream set.
- **Using local file locations for production ingestion.** Their paths depend on the backend filesystem and are intended for development or test data.
- **Deleting orphaned entities immediately.** Investigate why their sources disappeared and use the approved cleanup workflow.
:::

:::exam-lens Exam focus
- Identify the difference between a registered location and an entity ingested from it.
- Explain why static locations are removed through configuration rather than the catalog locations API.
- Recognize readonly mode as disabling API registration and deletion of locations.
- Predict that entities may receive an orphan marker after losing their active source.
- Check integrations, catalog rules, duplicate names, and backend logs when a manual source fails.
:::

## Summary

- Manual locations provide a controlled source for entity ingestion when automation is not yet available.
- Static configuration and API-managed registrations have different removal procedures.
- Integrations determine whether the backend can read a URL location.
- One location may produce multiple entities, and catalog-managed source annotations record provenance.
- Orphan markers signal investigation needs; they are not instructions to delete records.
