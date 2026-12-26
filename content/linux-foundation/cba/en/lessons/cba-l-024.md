---
id: cba-l-024
exam: cba
objective_ids:
- cba-3.6
lang: en
title: Automate catalog ingestion from source systems
summary: Configure catalog providers and discovery while controlling ownership and removal behavior.
origin: ai-draft
sources:
- url: https://backstage.io/docs/features/software-catalog/configuration/
  title: Catalog Configuration (Backstage)
  checked: '2026-12-13'
  expect:
  - GitHub discovery processor
  - catalog.locations
- url: https://backstage.io/docs/features/software-catalog/life-of-an-entity/
  title: The Life of an Entity (Backstage)
  checked: '2026-12-13'
  expect:
  - entity providers
  - no two providers can try to output the same entity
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
A growing engineering organization has hundreds of repositories and cannot ask each team to register every catalog descriptor by hand. The platform group wants new services to appear when their repositories are created, while ensuring a repository removal does not unexpectedly erase entities owned by another source. It must choose between static locations and an automated provider, configure source access, and define an operational process for discovery changes.
:::

## What you need to know

### Locations and providers solve different parts

Catalog configuration can declare URL locations that point to descriptor files. This is straightforward for a small, curated set of sources. A URL location is read by the catalog's URL reader processor, and the relevant source integration must be configured so Backstage can access that host. Static locations are controlled by application configuration. Removing them requires changing that configuration, not calling the catalog locations API.

An entity provider is a source-specific component that feeds raw entities into the catalog. Providers have stable identities and maintain their own set, or bucket, of entities. They can report additions, updates, and removals. Integrations may provide additional processors, such as a GitHub discovery processor that scans an organization for descriptor files. An integration supplies the ability to communicate with a service; a catalog provider or processor defines how results become catalog input.

### Discovery is a lifecycle, not just a scan

A discovery job must define which organizations, projects, repositories, paths, and file patterns are in scope. Broad scope can create noise and unnecessary API traffic. Narrow scope can miss teams. The owner should document inclusion rules and provide a way to test a proposed change against a representative set of repositories.

Providers report changes to the catalog runtime. A provider removal is meaningful: the provider's entity and related data can be eagerly deleted when no other provider or parent keeps them alive. Therefore, a transient API failure or overly narrow filter must not be interpreted as authoritative absence. Operators should understand how a provider determines its complete set before enabling destructive removals.

Different providers cannot emit the same entity identity. Split source ownership so each identity has a clear authoritative provider. If one system manages team metadata and another manages services, avoid having both providers claim the same entity. Stable provider identifiers also matter when the backend restarts or scales across hosts.

### Automated ingestion has governance implications

Teams may use static URL locations for a small number of central records and automated discovery for repository-owned services. The catalog can be configured as readonly to prevent creating or deleting locations through catalog APIs, but this changes what catalog-import workflows can do. The setting is useful when the catalog must mirror remote sources under controlled automation. It is not a generic security toggle that can be enabled without checking plugin behavior.

Catalog rules also affect which kinds are accepted. By default, the catalog allows Component, API, and Location entities. If `catalog.rules` is specified, it replaces the default rules. Administrators who add another kind must preserve any defaults they still need. Discovery that finds a descriptor is not proof that its kind is permitted.

## How it works in practice

A platform team starts with a configured GitHub integration and the catalog's supported discovery mechanism. The exact provider wiring depends on the installed Backstage version and backend packages, so administrators follow the integration documentation matching their application. At the configuration level, a curated URL entry can be declared like this:

```yaml
catalog:
  locations:
    - type: url
      target: https://github.com/acme/payments/blob/main/catalog-info.yaml
```

This works well for a small number of known records. For organization-wide discovery, the team configures the GitHub discovery processor or provider in the backend using the documented package and configuration for its Backstage version. It supplies credentials through the GitHub integration configuration, limits repositories and file paths to the intended scope, and assigns a stable provider identity as required by that provider.

Before enabling the discovery job broadly, the team checks several representative repositories: one with a root descriptor, one with descriptors in subdirectories, one without a descriptor, and one that should be excluded. It confirms the discovered entity identities and checks whether any static locations already own those identities. It then deploys the configuration to a test environment and verifies both initial discovery and subsequent repository changes.

The production rollout records the expected source of truth, scope filters, and removal behavior. The operator monitors provider errors and catalog processing status. A repository that disappears from a search result during a permissions outage should trigger investigation before the provider reports an authoritative removal. If the provider cannot distinguish an incomplete scan from an empty result, teams should address that limitation through provider configuration or implementation before relying on deletion semantics.

| Approach | Best fit | Operator control | Main concern |
|---|---|---|---|
| Static URL location | Small, curated set | App configuration review | Config changes required to remove locations |
| Manual registration | One-off or user-submitted source | Catalog UI and permissions | Does not scale to many repositories |
| Discovery integration | Repositories following common conventions | Scope filters and source credentials | Scan scope and failures affect completeness |
| Custom entity provider | Existing inventory system | Provider logic and stable identity | Must correctly report updates and removals |

:::predict A repository location responds successfully, but the catalog entity status reports a processor error and the expected owner relation is missing. Should you begin by changing repository permissions, or inspect the processing error and referenced entity?
Inspect the processing error and referenced entity first. Successful retrieval weakens the access hypothesis, while the status and missing relation point toward descriptor content, policy, or processing. Preserve the event timestamp and entity reference so the correction can be checked against the same failure.
:::

:::warning Common pitfalls
- **Treating a GitHub integration as the discovery engine.** Confirm which catalog processor or provider performs discovery and how it is configured.
- **Scanning every repository without an ownership model.** Define scope and entity identity before enabling broad discovery.
- **Letting two providers claim one entity.** Assign a single authoritative source for each identity.
- **Removing entities after an incomplete scan.** Distinguish an authoritative empty result from an access or API failure.
- **Adding catalog rules without preserving existing kinds.** Remember that explicit rules replace the defaults.
- **Enabling readonly mode without checking dependent plugins.** Validate catalog-import and other location-writing workflows first.
:::

:::exam-lens Exam focus
- Distinguish a URL location, integration, processor, and entity provider.
- Choose an automated ingestion approach based on source scale and ownership.
- Explain stable provider identity and why two providers must not own the same entity.
- Evaluate the consequences of provider additions, updates, and removals.
- Recognize that explicit catalog rules replace default allowed kinds.
:::

## Summary

- Static locations suit a curated set, while discovery and providers support recurring ingestion.
- Integrations provide external access; processors and providers define catalog ingestion behavior.
- Each entity needs a clear authoritative source and stable identity.
- Provider removals can delete entities, so incomplete discovery must be handled carefully.
- Explicit catalog rules replace defaults, and readonly mode affects location-writing plugins.

Treat provider ownership as an operational contract. Document which system is authoritative, which repositories and paths it discovers, and what a missing result means. Test the behavior with a small scope before enabling organization-wide discovery. During incidents, compare provider events with integration access and catalog processing status so an API outage is not mistaken for an intentional removal.
