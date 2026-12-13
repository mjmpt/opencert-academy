---
id: cba-l-023
exam: cba
objective_ids:
- cba-3.5
lang: en
title: Diagnose catalog entity ingestion failures
summary: Trace an entity from source location through ingestion, processing, and catalog visibility.
origin: ai-draft
sources:
- url: https://backstage.io/docs/features/software-catalog/life-of-an-entity/
  title: The Life of an Entity (Backstage)
  checked: '2026-12-13'
  expect:
  - entity providers fetch raw entity data
  - errors during the ingestion and processing of entities
- url: https://backstage.io/docs/features/software-catalog/descriptor-format/
  title: Descriptor Format of Catalog Entities (Backstage)
  checked: '2026-12-13'
  expect:
  - apiVersion
  - descriptor files are on YAML format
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

A platform team receives a ticket that a service disappeared from the Backstage catalog after a repository reorganization. The catalog location still points to the old file path, and the repository now contains two descriptors with the same entity name. The administrator must find whether the entity was never ingested, failed processing, or was skipped as a duplicate before changing registration.

## What you need to know

### Follow the entity pipeline

Backstage catalog ingestion, processing, and stitching are separate stages. A provider supplies raw entity data and records which entities belong to it. Processing applies policies and processors to validate and enrich the raw data. Stitching combines the processed entity, relations, and errors into the final representation exposed by the catalog API. An entity is not visible through that API until the stages complete successfully.

This distinction makes troubleshooting more precise. A file that cannot be fetched is an ingestion or location problem. A fetched descriptor that is malformed reaches processing but may produce an error. A processed entity may still not look as expected if its relations or metadata are assembled differently during stitching. Start by identifying the last stage with evidence rather than repeatedly registering the same URL.

### Check identity and descriptor structure

The descriptor envelope requires `apiVersion`, `kind`, `metadata`, and `spec` as appropriate to the entity. `metadata.name` is required. The pair of `apiVersion` and `kind` tells a parser how to interpret the entity. Backstage descriptors commonly use an API version such as `backstage.io/v1alpha1`; the value is part of the schema, not a decorative label.

Names and namespaces determine entity identity. Two files that describe the same entity identity are not two independent catalog records. The catalog configuration documentation explains that when multiple `catalog-info.yaml` files with the same `metadata.name` are discovered, one is processed and the others are skipped, with a log entry. Resolve the duplicate at the source. Do not rely on which copy happens to win.

### Distinguish errors from absence

The catalog may surface processing errors on an entity status field and in backend events. The entity page can display an error callout when the relevant component is included. Operators should correlate the entity reference, source location, timestamp, and backend logs. A missing catalog row alone does not identify whether the file was unreadable, rejected by a rule, duplicated, or never discovered.

Static URL locations are configured under `catalog.locations`. The standard URL reader needs an integration that can retrieve the host, such as a configured GitHub integration for GitHub URLs. Static locations are controlled by app configuration and cannot be removed through the catalog locations API. Local `file` locations are intended for local development, tests, and examples, not production data.

A source can be valid YAML and still fail to appear for another reason. The configured location could point to a branch or path that no longer exists. Credentials might not allow the backend to read the repository. The kind might be disallowed by catalog rules. A processor could emit an error. Each case calls for evidence from the corresponding stage.

## How it works in practice

The team checks the configured URL and confirms that the backend integration can read the repository. It then inspects the descriptor at the exact revision and verifies the identity envelope. A simplified descriptor might look like this:

```yaml
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: billing-api
  namespace: production
spec:
  type: service
  lifecycle: production
  owner: group:default/payments
```

The administrator searches for every descriptor declaring `billing-api` in the relevant namespace. One duplicate is an obsolete copy left behind by the reorganization. The owner removes or renames that descriptor through the normal source control review.

Next, the operator confirms the configured catalog location points to the current file. In app configuration, a URL location follows this general shape:

```yaml
catalog:
  locations:
    - type: url
      target: https://github.com/acme/platform/blob/main/services/billing/catalog-info.yaml
```

The GitHub integration must be configured for the host and have access consistent with the repository's visibility. The administrator checks backend logs for fetch and processing events, then inspects the entity status in Backstage. If the entity appears as unprocessed or has a processing error, use the event details and error message to correct the source or policy. After the correction lands, allow the catalog to process the updated source and verify the resulting entity through the catalog API or UI.

| Symptom | Likely stage | Evidence to collect | First action |
|---|---|---|---|
| URL cannot be read | Ingestion | URL, backend integration and fetch error | Correct path, branch, access, or integration |
| Descriptor lacks required structure | Processing | Source YAML and entity error status | Correct envelope and schema fields |
| Duplicate name is reported | Ingestion discovery | Log naming discovered descriptors | Remove or rename the unintended duplicate |
| Entity has unexpected relations | Processing or stitching | Entity status, relations and processor events | Check references and emitted relation inputs |
| Entity absent after source move | Location tracking | Configured target versus repository path | Update the location and verify a fresh read |

## Common pitfalls

- **Treating every missing row as a parser failure.** Confirm the configured URL is reachable before examining YAML syntax.
- **Changing the descriptor while a stale location remains.** Update the source path and the registered location through the mechanism that owns it.
- **Keeping duplicate identities to represent environments.** Use distinct namespaces or names when separate entities are intended.
- **Assuming successful ingestion means the entity is API-visible.** Check processing and stitching evidence as well.
- **Using local file locations in a production deployment.** Publish descriptors through a supported source integration and URL location.

## Exam focus

- Trace a catalog entity through ingestion, processing, and stitching.
- Identify required descriptor envelope fields and entity identity inputs.
- Diagnose the difference between an unreadable source, malformed descriptor, and duplicate identity.
- Explain why backend integration access and catalog rules affect ingestion outcomes.
- Select evidence from logs, entity status, source files, and configured locations.

## Summary

- Providers bring raw entity data into the catalog; processors validate and enrich it.
- Stitching creates the final entity exposed through the catalog API.
- Check the exact location, descriptor structure, and identity before changing catalog state.
- Processing errors may appear in backend events and entity status.
- Duplicate descriptor names can cause one discovered copy to be skipped.

When investigating a real incident, preserve the original descriptor and record its repository revision before changing it. Compare the source file with the catalog's configured location, then check backend events for that same entity reference. This gives reviewers a way to distinguish a corrected source from a temporary UI change and makes a rollback possible if the ingestion fix affects another entity. After the repair, verify the entity through the catalog API and confirm that the status and relations match the intended owner and namespace.
