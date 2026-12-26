---
id: cnpe-l-018
exam: cnpe
exam_version: Current CNCF CNPE curriculum, unversioned
objective_ids:
- cnpe-3.1
lang: en
title: Evolve a CRD without breaking platform clients
summary: Plan CRD versions, compatibility, validation, and deployment order as a platform API matures.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/
  title: Extend the Kubernetes API with CustomResourceDefinitions
  checked: '2026-12-13'
  expect:
  - Extend the Kubernetes API with CustomResourceDefinitions
  - storage version
- url: https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/custom-resources/
  title: Custom Resources
  checked: '2026-12-13'
  expect:
  - Custom Resources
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
A retail platform team introduced a `TenantEnvironment` custom resource for development namespaces. Six months later, teams need a maintenance policy and the platform wants to rename one field for clarity. Some clusters still run clients that submit the original API version. The team must evolve the CRD without losing stored objects or surprising those clients.
:::

## What you need to know

### Versions describe API contracts

A CRD can declare one or more versions. Each version has a name such as `v1alpha1` or `v1`, a `served` flag, and a `storage` flag. A served version is available to API clients. Exactly one version is designated as the storage version used for persistence. The version name is part of an object's `apiVersion`, so changing it affects manifests, generated clients, automation, and every user who interacts with the type.

### Compatibility is about meaning

Adding an optional field is often easier to roll out than renaming or changing the meaning of an existing field. However, even an optional field can affect old controllers if they reject unknown data or interpret defaults differently. A field rename is a contract change. Supporting both names temporarily may help, but the platform must define precedence and conversion so two values cannot silently conflict.

The CRD schema validates each version's shape. When two versions represent the same underlying object differently, Kubernetes can use a conversion webhook to translate between them. The webhook must be available and reliable during API requests that need conversion. It is an operational dependency, so teams need availability monitoring, certificates, and a rollout plan. Conversion should preserve meaning, not merely copy similarly named fields.

A safe API change starts with a compatibility table. List old and new field names, defaults, and behavior. Identify whether the change is additive, representational, or semantic. Test old and new clients against objects stored in both shapes. If a webhook cannot translate a value without loss, plan a data migration rather than claiming transparent compatibility.

### Storage and served versions have different jobs

Changing the storage version does not automatically rewrite every object already stored in the previous version. The CRD status exposes stored versions, which helps administrators understand what versions remain in persisted objects. Migration may require reading and rewriting objects, using an established storage migration process, and verifying the result before removing an old version. Back up critical data and rehearse the procedure in a representative cluster.

The API server may convert objects on reads and writes according to the configured strategy. That is not a reason to ignore storage migration. A version can be removed from serving only after clients have moved and stored data no longer depends on it. Keep the prior version served during a measured transition when compatibility is required. Record a removal date and communicate it to every API consumer.

### Validation changes can also break users

Tightening a schema can reject objects that were previously accepted. A new required field makes existing manifests invalid unless they are updated or a default is defined. Narrowing an enum can prevent a current value from being submitted again. Validation rules must be reviewed as API changes, with a plan for existing objects and clients.

Pruning and preservation of unknown fields also affect evolution. For a structural schema, fields not described by the schema may be pruned unless the schema explicitly preserves unknown fields in an allowed location. Broad preservation makes extension easier but weakens validation and can pass data to controllers that were never designed to handle it. Prefer typed, reviewed fields when platform behavior depends on them.

| Change | Typical compatibility concern | Safer review step |
| --- | --- | --- |
| Add optional field | Older clients or controllers may ignore it | Test old clients and define default behavior |
| Rename a field | Existing manifests and stored shapes use the old name | Support a transition and verify conversion semantics |
| Change field meaning | Same YAML may now request a different outcome | Introduce a new field or version with explicit migration |
| Remove a version | Clients or persisted objects may still use it | Inventory usage and migrate storage before removal |
| Tighten validation | Existing values may become invalid | Test representative stored objects and update consumers |

## How it works in practice

The retail team has `v1alpha1` with a `maintenanceWindow` string. The new API uses a structured `maintenance` object with a timezone and start time. The team chooses to serve both versions temporarily. It keeps `v1alpha1` as a compatibility surface while serving `v1beta1`, then makes `v1beta1` the storage version after conversion code and tests are deployed.

A simplified version declaration might look like this:

```yaml
versions:
- name: v1alpha1
  served: true
  storage: false
  schema:
    openAPIV3Schema:
      type: object
      properties:
        spec:
          type: object
          properties:
            maintenanceWindow:
              type: string
- name: v1beta1
  served: true
  storage: true
  schema:
    openAPIV3Schema:
      type: object
      properties:
        spec:
          type: object
          properties:
            maintenance:
              type: object
              required: [timeZone, start]
              properties:
                timeZone:
                  type: string
                start:
                  type: string
```

This fragment demonstrates version flags and different schema shapes. A functioning multi-version CRD also needs a conversion strategy when the API server must translate between shapes. If the translation is not representable by a simple strategy, the CRD configuration points to a conversion webhook. The webhook's implementation maps the old string into the new structured fields and maps new values back only if the old version can express them. If `v1beta1` permits a timezone the old format cannot encode, the team must reject lossy down-conversion or keep consumers on the new version.

Then update the controller and client manifests. Watch conversion errors, admission rejections, controller conditions, and old-version request counts. The team should know which clients still submit `v1alpha1`; API audit data or repository searches can help, but neither proves that no manually maintained client exists. Give application owners a migration date and a way to ask for help.

When clients have migrated, plan storage migration separately. Inspect the CRD's `status.storedVersions` and follow the Kubernetes-supported process for rewriting persisted objects. Confirm that reads succeed through the new storage version and that the old stored version is no longer listed. Only then consider marking the old version unserved and later removing its schema. Keep a recoverable backup and a rollback plan for the migration window.

The team also handles a validation change: `maintenance.timeZone` becomes required. Before changing the schema, it checks current objects and populates an explicit value where needed. It tests updates from older clients, because an older client might send a full object without the new field. If a safe default exists and is part of the product contract, the team can define one. Otherwise, it should update clients before making the field mandatory.

### Diagnostic follow-up: protect meaning during a version migration

A `v1alpha1` object stores `maintenanceWindow: 02:00-03:00 UTC`. The new `v1beta1` structure requires `timeZone` and `start`. Before switching the storage version, verify that the conversion strategy can represent every existing value and round-trip it without loss. Test reads in both served versions and check conversion webhook health and admission errors. If an old value cannot be represented, do not silently invent a timezone or discard information; define an approved mapping or keep the migration blocked until owners resolve it.

After conversion and controller tests pass, inspect `status.storedVersions` and follow the supported process for rewriting persisted objects. Confirm reads through the new storage version and verify the old stored version is no longer listed before marking it unserved. Track old-version client requests and notify owners with a migration date. Repository searches are useful evidence but do not prove that no manually maintained client exists.

A validation change that makes a new field required needs its own compatibility review. Check existing objects and older clients that may send full objects without the field. Use a default only if it is part of the product contract. Keep a recoverable backup and rollback plan for the migration window.

:::predict An old `maintenanceWindow` value cannot be converted to the new `timeZone` and `start` fields without guessing. What should the team do before changing the storage version?
Stop the migration and obtain an approved mapping or resolve the value with its owner. Test conversion and round-trip behavior for existing objects first; do not invent a timezone or accept a lossy conversion.
:::

```oca-lab
{
  "id": "cnpe-l-018-crd-version-migration",
  "type": "branch",
  "title": "Review a custom resource version migration",
  "prompt": "Protect existing object meaning before changing the stored API version.",
  "trademark": "Illustrative Kubernetes API administration exercise based on Kubernetes documentation. OpenCert Academy is independent of the Kubernetes project.",
  "start": "conversion",
  "nodes": {
    "conversion": {
      "prompt": "An existing `v1alpha1` object has a maintenance-window string that cannot be mapped to the new timezone and start fields without guessing. What should the team do?",
      "choices": [
        {"label": "Block the migration and agree an explicit mapping with the object owner, then test round-trip conversion.", "verdict": "best", "outcome": "The old value is preserved until its meaning can be represented safely.", "explain": "Do not invent a timezone or perform a lossy conversion. Validate every stored value before changing storage behavior.", "next": "storage"},
        {"label": "Set a default timezone for all old objects and continue without owner review.", "verdict": "avoid", "outcome": "The default may change the meaning of existing requests.", "explain": "A default must be part of the product contract, not an unreviewed assumption about stored data."},
        {"label": "Remove `v1alpha1` immediately so clients must use the new version.", "verdict": "avoid", "outcome": "Existing data and clients may become unreadable or incompatible.", "explain": "Keep the old version served while conversion, storage rewrite, and client migration are verified."}
      ]
    },
    "storage": {
      "prompt": "The mapping is approved and conversion tests pass. What evidence is needed before marking the old version unserved?",
      "choices": [
        {"label": "A repository search showing no `v1alpha1` references.", "verdict": "avoid", "outcome": "The search cannot prove that no manually maintained client exists.", "explain": "Also review API usage evidence, owner migration status, stored versions, and successful reads through the new storage version."},
        {"label": "Inspect `status.storedVersions`, rewrite persisted objects using the supported process, and confirm the old stored version is gone and new-version reads succeed.", "verdict": "best", "outcome": "Storage migration is demonstrated before serving behavior changes.", "explain": "Track client requests and complete the supported storage rewrite before marking the old API version unserved."},
        {"label": "Change `storage: true` and delete the conversion webhook immediately.", "verdict": "avoid", "outcome": "The change skips persisted-object and conversion validation.", "explain": "Keep conversion behavior available until stored data and clients are verified through the new version."}
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Assuming the storage flag migrates existing objects.** Inspect stored versions and perform a deliberate migration.
- **Removing an old served version as soon as new manifests ship.** Inventory clients and provide a transition period.
- **Treating a renamed field as a cosmetic edit.** Decide how old and new representations map and test round trips.
- **Installing a conversion webhook after enabling conversion.** Deploy and validate its service and certificates before the CRD depends on it.
- **Adding a required field without examining existing objects.** Populate or default values before tightening validation.
- **Preserving every unknown field for convenience.** Prefer explicit schema fields for data that drives platform behavior.
:::

:::exam-lens Exam focus
- Interpret `served` and `storage` independently.
- Identify when a conversion webhook is needed to preserve meaning between API versions.
- Recognize why changing a schema can break manifests and clients.
- Plan a version migration that accounts for stored objects as well as requests.
- Compare additive, semantic, and removal changes by their compatibility effects.
:::

## Summary

- A CRD version is a client contract, not just a filename choice.
- `served` controls API availability and `storage` selects the persistence version.
- Existing stored objects need explicit migration before an old version is removed.
- Conversion must preserve meaning and can introduce a webhook dependency.
- Validation and default changes can affect existing objects and old clients.
- Inventory consumers, test round trips, and communicate deprecation dates before rollout.
