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

:::brief Scenario
A platform team receives a ticket that a service disappeared from the Backstage catalog after a repository reorganization. The catalog location still points to the old file path, and the repository now contains two descriptors with the same entity name. The administrator must find whether the entity was never ingested, failed processing, or was skipped as a duplicate before changing registration.
:::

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

:::predict A descriptor is readable at its repository URL and its YAML parses locally. The entity is absent from search, and the backend records a duplicate identity warning for the same namespace and name. What evidence should determine the next change?
The duplicate identity warning is the strongest discriminator. Compare both descriptors and their locations, then identify the intended source of truth. Do not repair YAML syntax or repeatedly add the same location when the recorded issue is identity collision.
:::


```oca-lab
{
  "id": "cba-023-entity-ingestion-triage",
  "type": "branch",
  "title": "Triage the missing billing entity",
  "start": "location",
  "nodes": {
    "location": {
      "prompt": "Evidence: the configured URL returns the current descriptor, and the backend fetch event names that URL. What should you inspect next?",
      "choices": [
        {
          "label": "Change repository credentials",
          "next": "credential",
          "outcome": "No fetch failure is present, so rotating access does not address the evidence.",
          "verdict": "avoid",
          "explain": "Do not change credentials when the event confirms the backend read the file."
        },
        {
          "label": "Inspect identity and duplicate discovery events",
          "next": "identity",
          "outcome": "The source was fetched. Identity evidence can distinguish a duplicate from later processing failure.",
          "verdict": "best",
          "explain": "A successful fetch weakens the stale path hypothesis. Check namespace and name across discovered descriptors."
        }
      ]
    },
    "identity": {
      "prompt": "Evidence: two discovered files declare Component production/billing-api, and one is an obsolete copy. What is the safest resolution?",
      "choices": [
        {
          "label": "Remove or rename the obsolete descriptor through source review, then verify the entity",
          "outcome": "The duplicate identity is resolved at its source and the catalog can process one intended record.",
          "verdict": "best",
          "explain": "Keep one authoritative descriptor, then confirm status and relations after processing."
        },
        {
          "label": "Keep both and re-add the current URL repeatedly",
          "outcome": "The identity collision remains and repeated registration adds no useful evidence.",
          "verdict": "avoid",
          "explain": "Duplicate records are not a safe way to represent separate entities."
        }
      ]
    },
    "credential": {
      "prompt": "The fetch event already confirms read access. Which check now fits the evidence?",
      "choices": [
        {
          "label": "Grant broader repository access",
          "outcome": "Broader access changes security without addressing the collision.",
          "verdict": "avoid",
          "explain": "Access is already demonstrated by the successful fetch."
        },
        {
          "label": "Compare descriptor identities and duplicate warnings",
          "outcome": "This checks the reported collision directly.",
          "verdict": "best",
          "explain": "Use the stage-specific warning as the next lead."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Treating every missing row as a parser failure.** Confirm the configured URL is reachable before examining YAML syntax.
- **Changing the descriptor while a stale location remains.** Update the source path and the registered location through the mechanism that owns it.
- **Keeping duplicate identities to represent environments.** Use distinct namespaces or names when separate entities are intended.
- **Assuming successful ingestion means the entity is API-visible.** Check processing and stitching evidence as well.
- **Using local file locations in a production deployment.** Publish descriptors through a supported source integration and URL location.
:::

:::exam-lens Exam focus
- Trace a catalog entity through ingestion, processing, and stitching.
- Identify required descriptor envelope fields and entity identity inputs.
- Diagnose the difference between an unreadable source, malformed descriptor, and duplicate identity.
- Explain why backend integration access and catalog rules affect ingestion outcomes.
- Select evidence from logs, entity status, source files, and configured locations.
:::

## Summary

- Providers bring raw entity data into the catalog; processors validate and enrich it.
- Stitching creates the final entity exposed through the catalog API.
- Check the exact location, descriptor structure, and identity before changing catalog state.
- Processing errors may appear in backend events and entity status.
- Duplicate descriptor names can cause one discovered copy to be skipped.

When investigating a real incident, preserve the original descriptor and record its repository revision before changing it. Compare the source file with the catalog's configured location, then check backend events for that same entity reference. This gives reviewers a way to distinguish a corrected source from a temporary UI change and makes a rollback possible if the ingestion fix affects another entity. After the repair, verify the entity through the catalog API and confirm that the status and relations match the intended owner and namespace.


### Resolve the incident with a controlled change

The evidence sequence matters because each proposed fix has a different blast radius. The repository move explains why the old configured path is suspect, but it does not prove that the current entity is absent only for that reason. A successful read at the new URL establishes that the backend can retrieve at least one descriptor. The duplicate warning then establishes a separate identity conflict. Keep these observations attached to the same entity reference and time window; otherwise, an old event can be mistaken for the result of the current source revision.

The team records the repository revision, both descriptor paths, each declared namespace and name, and the configured location. It confirms which file represents the active billing service with the service owner. The obsolete file is removed or renamed in the repository review so the change has an auditable source. The static location is updated by the configuration owner because it is app configuration. Those are two separate ownership actions. Neither requires deleting an entity through an API that does not own the static location.

After deployment, the operator checks the fetch event for the new path, then checks processing status for the intended entity reference. If the duplicate warning is gone but a processing error remains, the incident has progressed and the new error becomes the next diagnostic lead. If the record appears, the operator compares its namespace, owner, lifecycle, and relations with the reviewed descriptor. A visible row alone is insufficient if it resolves to an unintended duplicate or retains stale relations.

The competing explanations can now be ranked against evidence. A credentials problem predicts a fetch error, which is not present for the current file. A YAML syntax problem predicts a parse or processing error, which is not the reported duplicate warning. A stale location is supported by the repository move and should be corrected, but successful retrieval means it cannot explain the duplicate identity by itself. The duplicate descriptor is directly supported by the warning and source search. Resolving the collision at source, then verifying the pipeline, is therefore a controlled fix rather than a guess.

For the ticket, include the original location, corrected location, reviewed revision, duplicate file disposition, event reference, and post-change entity status. State whether the owner relation matches the expected group. If processing remains asynchronous, report the observed state and revisit the same reference rather than declaring success from the source commit alone. This record lets the next operator distinguish a delayed catalog refresh from a recurrence of the identity collision.
