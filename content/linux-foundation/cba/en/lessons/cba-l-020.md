---
id: cba-l-020
exam: cba
objective_ids:
- cba-3.2
lang: en
title: Populate the catalog from controlled locations
summary: Choose and operate catalog ingestion paths that fit ownership, scale, and change control.
origin: ai-draft
sources:
- url: https://backstage.io/docs/features/software-catalog/
  title: Backstage Software Catalog
  checked: '2026-12-13'
  expect:
  - There are 3 ways to add components to the catalog
  - All software created through the Backstage Software Templates are automatically registered in the catalog
- url: https://backstage.io/docs/features/software-catalog/configuration/
  title: Catalog Configuration
  checked: '2026-12-13'
  expect:
  - Locations are added to the catalog under the catalog.locations key
  - The locations added through static configuration cannot be removed through the catalog locations API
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

## Scenario

A healthcare software company has 40 product repositories and several vendor-hosted services. Teams have started adding catalog entries by hand, but ownership and update practices differ. The platform administrator must select ingestion methods that keep records maintainable while preventing unreviewed sources from becoming part of the production inventory.

## What you need to know

### A location points the catalog to data

Catalog population begins with entity descriptors and the locations from which Backstage can read them. A descriptor contains an entity document, commonly YAML in source control. The catalog processes the document and makes the resulting entity available for search and relationships. A location is a source pointer with a type and target. The target might be a URL or a file path in suitable local development contexts.

The software catalog documentation presents three broad paths for adding components: manually register an existing component, create one through Backstage, or integrate an external source. Static configuration is another way to declare locations. These are entry routes into catalog ingestion, not different entity models. Regardless of route, the resulting descriptor must still be valid and provide meaningful identity and metadata.

### Manual registration and static locations

Manual registration is useful when an administrator needs to onboard a small number of existing descriptors. A user selects the register-existing-component flow and supplies the full URL to the YAML file. Backstage needs an integration capable of reading the host, such as a configured GitHub integration for GitHub URLs. The URL must point to a readable descriptor, not merely a repository home page.

For centrally controlled sources, administrators can declare URL locations under `catalog.locations` in configuration. This provides a reviewable list of locations with deployment configuration. Static locations cannot be removed through the catalog locations API. An operator must change the configuration and deploy that change to remove them. This is appropriate for a small, curated set of sources with a clear administrative owner. It becomes awkward if every new team requires a central configuration edit.

File locations are intended for local development, tests, and example data, not production data. A file target is resolved in relation to the backend execution path and container packaging can affect whether the file exists. Do not copy a local file example into a production deployment without considering that distinction. In production, a version-controlled URL or an appropriate integration is generally easier to govern and reproduce.

### Templates and external systems

Software Templates can create repositories and register their generated entities in the catalog. This gives a paved path for new software: the template can start with required metadata and conventions. Template registration does not remove the need for ownership review. Teams still need to keep descriptors current when ownership or lifecycle changes.

An external integration can read from a provider or discover repositories. Some integrations add processors that locate descriptor files, such as organization-wide discovery. This suits larger fleets where a central team cannot maintain every location manually. The scope must be deliberate. A discovery processor should scan the intended organizations and repositories, not every accessible project by default. Confirm credentials, access boundaries, and source ownership before enabling a broad scan.

Static locations, manual registration, templates, and external discovery differ in control and maintenance. Select the least complex path that meets the source ownership and scale requirement. Avoid two independent routes for the same entity unless duplicate behavior is understood and tested. If duplicate descriptors with the same `metadata.name` are discovered, the catalog configuration docs state that one is processed and the others are skipped, with an investigation log. That is a quality signal to resolve, not a way to choose the preferred source reliably.

### Processing, errors, and access policy

Processors read raw data, parse it, transform it, and validate it. A location being accepted does not mean every entity was processed correctly. Review backend logs and unprocessed entity diagnostics when records are missing. Configuration documentation notes that syntax or other descriptor errors are logged for investigation and do not abort processing of the whole static configuration. This prevents one malformed descriptor from blocking unrelated entries, but it also means a deployment can appear successful while an entity is absent.

Catalog rules control which kinds can be ingested. If `catalog.rules` is present, it replaces the default rule set. Administrators who add a rule for a new kind must retain any allowed kinds they still need. A rule set of `[]` rejects all entity kinds. Location-specific rules can further scope permitted kinds for a location. These controls are useful when organizations import entities from different trust zones.

Readonly mode disables registering and deleting locations through catalog APIs so entities must be located through configured processors. It can suit a catalog that mirrors an authoritative remote source. However, plugins that rely on the catalog API to create, update, or delete entities do not work normally in that mode. Make the source-of-truth decision before enabling it, then test workflows that rely on catalog import or other API operations.

| Ingestion path | Good fit | Main control point |
|---|---|---|
| Manual URL registration | A few existing descriptors | User access and URL review |
| Static URL locations | Small curated set of central sources | Configuration review and deployment |
| Template creation | New repositories using a standard pattern | Template fields and generated metadata |
| External discovery | Many repositories in a known organization | Integration scope, credentials, and processor behavior |
| File locations | Local development or test data | Local execution path and test setup |

## How it works in practice

The administrator onboards a pilot repository through its source-controlled descriptor. The team confirms the GitHub integration can read the repository, then adds a URL location in a configuration change:

```yaml
catalog:
  locations:
    - type: url
      target: https://github.com/acme/platform/blob/main/catalog-info.yaml
```

The URL location uses the catalog's standard URL reader processor, and the integration supplies access to the host. The administrator verifies the target path and branch, reviews the descriptor contents, and checks that the repository owner maintains it. After deployment, the team looks for the entity in the catalog and checks backend logs for parse, validation, or permission errors.

For the remaining repositories, the company pilots organization discovery on a limited group. It first inventories which repositories contain descriptors and identifies the integration credentials and permissions required. It checks discovered entity names for duplicates and verifies owners resolve to expected Group entities. Only then does the team expand the discovery scope. This staged approach makes the source boundary visible and limits confusion from unexpected repositories.

When teams create new repositories through a Software Template, the template includes fields for name, description, owner, system, and lifecycle. It creates the repository with an initial descriptor and registers the entity. The platform team validates that generated values follow naming rules and that the registered location points to the created repository. Existing software follows the manual or discovery path; new software follows the template path.

If the organization wants the catalog to mirror an external inventory, it configures the relevant processor and considers readonly mode. Before enabling readonly mode, it tests any plugin that registers locations through the catalog API. It documents how to remove a stale entity at the source, because deleting a catalog record directly may only cause discovery to add it again. The operating model must specify whether source repositories, central configuration, or the external inventory owns each record.

## Common pitfalls

- **Registering a repository URL instead of a descriptor URL.** Point the location at a readable entity YAML file.
- **Using file locations in production.** Reserve local file targets for development, tests, and examples.
- **Assuming a successful config load means every entity appeared.** Inspect logs and unprocessed entities for per-source errors.
- **Adding a catalog rule without retaining defaults.** Remember that `catalog.rules` replaces the default set.
- **Enabling discovery across an overly broad organization.** Pilot scope and permissions before expanding.
- **Turning on readonly mode without checking plugins.** Test workflows that create or manage locations through the catalog API.

## Exam focus

- Select an ingestion route based on whether the source is curated, template-created, or discovered externally.
- Distinguish URL locations from local file locations and know the production limitation of file targets.
- Explain why duplicate entity names and descriptor errors require investigation.
- Predict the effects of explicit catalog rules and readonly mode.

## Summary

- Locations tell Backstage where to find entity descriptors.
- Manual registration, static configuration, templates, and integrations suit different scales and ownership models.
- File locations are intended for local development, tests, and examples.
- Errors can be logged while other locations continue to process, so verify individual entities.
- Explicit rules replace defaults, and readonly mode changes API-based location workflows.
