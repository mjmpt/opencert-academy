---
id: cba-l-021
exam: cba
exam_version: Current public CBA curriculum, unversioned
objective_ids:
- cba-3.3
lang: en
title: Use annotations to connect catalog entities to operational tools
summary: Choose and maintain Backstage annotations that let catalog entities point to source code, TechDocs, and
  operational systems.
origin: ai-draft
sources:
- url: https://backstage.io/docs/features/software-catalog/well-known-annotations/
  title: Well-known Annotations on Catalog Entities (Backstage)
  checked: '2026-12-13'
  expect:
  - backstage.io/managed-by-location
  - backstage.io/techdocs-ref
- url: https://backstage.io/docs/features/software-catalog/descriptor-format/
  title: Descriptor Format of Catalog Entities (Backstage)
  checked: '2026-12-13'
  expect:
  - annotations
  - apiVersion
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
A regional payments company has imported 240 services into Backstage. Engineers can find each Component, but its catalog page lacks links to deployment dashboards and its TechDocs build reads the wrong directory for a monorepo service. The platform team needs to add useful metadata without confusing annotations with catalog ownership or editing fields that the catalog manages itself.
:::

## What you need to know

### Annotations are string metadata for integrations

An entity descriptor has an envelope containing `apiVersion`, `kind`, `metadata`, and `spec`. The `metadata.annotations` map carries string values that other parts of Backstage can interpret. Annotation names are keys, often namespaced with a domain such as `backstage.io/`. Values are not all URLs, and Backstage does not infer a universal meaning for arbitrary keys. A plugin or integration must know how to consume a particular annotation.

This makes annotations a bridge between a catalog entity and another tool. A TechDocs integration can use a TechDocs reference. A Kubernetes plugin can use cluster or namespace information. A source link can help an engineer locate repository files. An annotation is not itself a permission grant, deployment action, or verification that the referenced system is healthy. It describes a relationship or lookup hint that a compatible consumer may use.

The entity schema also has fields such as `metadata.links`, `metadata.tags`, and values under `spec`. Use a field according to its meaning. A human-facing link belongs in `links` when it is simply a link shown on the entity. An annotation is appropriate when a plugin expects a particular key and format. The name of a custom annotation should be stable, owned by a team, and documented so that consumers do not make conflicting assumptions.

### Well-known annotations have specific contracts

The Backstage documentation lists annotations that are in active use. `backstage.io/techdocs-ref` tells TechDocs where documentation source content is stored. A common value is `dir:.`, meaning a path relative to the `catalog-info.yaml` file. A URL-based location can be used when the docs live outside the repository context, using a supported location reference form.

`backstage.io/source-location` points to source code. If its URL identifies a directory, the trailing slash matters for consistent relative path resolution. `backstage.io/view-url` and `backstage.io/edit-url` customize the links used for viewing canonical metadata and editing the source metadata. These are useful when a repository generates catalog YAML from another format, such as Jsonnet.

Two annotations require special care. The catalog adds `backstage.io/managed-by-location` as it fetches an entity from a registered location. It identifies the source location. The catalog also maintains `backstage.io/managed-by-origin-location`, which can differ when a registered source delegates to another location. These are system-managed details. Authors normally should not set them manually. A location reference has the form `<type>:<target>`, and its target can itself contain colons. Code that parses it should not blindly split on every colon.

The `backstage.io/orphan` annotation is also catalog-managed. The catalog sets it when an entity is no longer kept active by registered locations or configuration. It is not a request to delete an entity, and operators should not add it by hand. The catalog deliberately avoids removing a previously discovered entity automatically when a source stops listing it. That protects against accidental deletion and signals that an operator should investigate.

### Keep values aligned with the repository layout

A relative TechDocs path is interpreted in the context of the entity descriptor. If `catalog-info.yaml` lives in `services/billing/` and `mkdocs.yml` is in `services/billing/docs/`, a directory reference can identify that documentation directory. In a monorepo, two Components may share a repository but have different documentation roots. Copying one annotation value across all entities can make every page build from the same directory.

Review annotation consumers before choosing a value. A correct-looking YAML string can still be wrong for the integration. Confirm whether the consumer expects a path, a location reference, an entity reference, or a full URL. Avoid embedding credentials, tokens, private keys, or transient deployment values in catalog metadata. Descriptors may be copied into logs, API responses, search indexes, or repository history.

## How it works in practice

A platform team stores a service descriptor beside its documentation configuration. The relative path points to the directory containing the TechDocs source. It also provides a repository source location that ends with a slash. A custom observability plugin reads the organization-owned dashboard annotation.

```yaml
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: billing-api
  description: Processes invoice payments
  annotations:
    backstage.io/techdocs-ref: dir:./docs
    backstage.io/source-location: url:https://github.com/acme/platform/tree/main/services/billing-api/
    ops.acme.example/dashboard: https://monitoring.acme.example/d/billing-api
spec:
  type: service
  lifecycle: production
  owner: group:payments
```

The team verifies the file path in the repository before merging. It confirms the `docs` directory contains the TechDocs configuration expected by the local setup. The source-location link is tested in a browser and retains the trailing slash because relative links may be resolved from that directory. The dashboard annotation uses the exact key expected by the in-house plugin. The plugin owner documents whether the value is a dashboard URL or an identifier.

For a production change, use a small review sequence:

1. Identify the entity kind and its descriptor file. Confirm that the annotation belongs under `metadata.annotations`.
2. Check the annotation contract in the consuming plugin or official Backstage documentation. Record the expected value shape.
3. Resolve relative paths from the descriptor's directory, not from an assumed repository root.
4. Check whether the annotation is authored by a person or maintained by the catalog. Leave catalog-managed keys alone.
5. Run the normal catalog validation and inspect the resulting entity page or plugin behavior in a non-production environment.
6. Review the diff for accidental secrets, incorrect service paths, or changes copied to unrelated entities.

An annotation can be valid YAML and still fail operationally. For example, `dir:./docs` is useless if the repository has no such directory. A URL can be reachable to an engineer but inaccessible to the backend that builds documentation. A custom key can be present without any plugin reading it. Separate syntax, reference resolution, and consumer behavior during troubleshooting.

### Comparison table

| Need | Suitable catalog field or annotation | What to verify |
|---|---|---|
| Display a generic web link | `metadata.links` | Title, URL, and intended audience |
| Point TechDocs at nearby source | `backstage.io/techdocs-ref` | Path relative to the descriptor and expected docs config |
| Point to source repository code | `backstage.io/source-location` | Supported location reference and trailing slash for directories |
| Customize metadata view or edit links | `backstage.io/view-url` or `backstage.io/edit-url` | Canonical generated file and correct editor destination |
| Track catalog ingestion source | Managed-by annotations | Catalog-maintained value, do not normally author it |
| Add organization-specific integration data | Namespaced custom annotation | Plugin contract, ownership, and stable value format |

### Worked annotation check: documentation builds from the wrong directory

A monorepo has two Backstage Components, `billing-api` and `invoice-worker`. Both entity pages link to the same repository, but TechDocs for `invoice-worker` displays the billing service documentation. The first theory is a stale documentation build. The second is that the worker’s source repository link is wrong. The build log shows it successfully reads `services/billing/docs/mkdocs.yml`; the worker descriptor is under `services/invoice-worker/catalog-info.yaml`, with `backstage.io/techdocs-ref: dir:../billing/docs`. The build is following the configured reference. The problem is the reference value, not necessarily the build service or repository URL.

The team checks the repository tree and confirms the worker configuration is at `services/invoice-worker/docs/mkdocs.yml`. It updates the worker’s TechDocs reference to a path relative to that descriptor, validates the path in the repository, and requests a new build. The billing descriptor remains unchanged. The source-location annotation continues to identify the repository directory, while the TechDocs annotation identifies documentation content. The annotations serve separate consumers and should not be copied as if both values meant “repository URL.”

Before merging, the descriptor owner checks the exact annotation contract and searches the diff for catalog-managed keys. They leave `backstage.io/managed-by-location` and the orphan marker to the catalog. The team also confirms the custom dashboard annotation is consumed by its plugin and contains no credentials. After ingestion, it checks the worker’s entity response and build output to confirm the new path was used.

The evidence separates three likely causes: the browser may display an old build, the repository source link may be incorrect, or the TechDocs reference may point to a different directory. Each requires a different check. The build log provides direct evidence of the path consumed, and the repository tree confirms the intended path. An annotation is a string with a contract, not a guarantee that a target exists or that an integration can access it. Validate syntax, relative resolution, access, and consumer behavior independently.

:::predict The worker build log names the billing directory, while the worker descriptor contains a relative TechDocs reference to that directory. What should change?
Correct the worker’s `backstage.io/techdocs-ref` relative to the worker descriptor, then verify the target configuration exists and rebuild. Leave the billing entity and catalog-managed annotations untouched because the evidence identifies a component-specific path error.
:::

:::warning Common pitfalls
- **Treating every annotation as a URL.** Some values are paths, entity references, or location references. Read the consumer's contract first.
- **Writing managed-by annotations into source YAML.** The catalog injects these as part of ingestion. Let the catalog maintain them.
- **Manually setting the orphan marker.** Investigate why an entity lost its source and use the supported catalog workflow.
- **Using a repository-root assumption for relative paths.** Resolve relative references from the descriptor that contains the annotation.
- **Omitting a directory URL's trailing slash.** The source-location documentation calls this out for consistent relative resolution.
- **Assuming an annotation activates a feature by itself.** Confirm that the relevant plugin is installed and reads the key.
:::

:::exam-lens Exam focus
- Distinguish entity annotations from ordinary links and specification fields.
- Select `backstage.io/techdocs-ref` for documentation source location and `backstage.io/source-location` for source code location.
- Recognize managed-by and orphan annotations as catalog-maintained metadata.
- Check whether a value is a relative path, URL, entity reference, or location reference before editing it.
:::

## Summary

- Annotations are metadata that compatible plugins can consume; arbitrary keys have no universal behavior.
- Well-known annotation values have specific formats and should be checked against the relevant consumer.
- Relative TechDocs paths are resolved from the descriptor, which matters in monorepos.
- The catalog manages ingestion and orphan annotations, so authors should not set them manually.
- A valid descriptor still needs testing against the plugin or integration that uses its annotations.
