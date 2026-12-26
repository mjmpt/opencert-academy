---
id: cnpa-l-025
exam: cnpa
objective_ids:
- cnpa-5.3
lang: en
title: A developer portal as a supported platform entry point
summary: Shape a portal around a discoverable catalog, maintained templates, and clear ownership so teams can adopt
  platform capabilities safely.
origin: ai-draft
sources:
- url: https://backstage.io/docs/features/software-catalog/descriptor-format/
  title: Descriptor Format of Catalog Entities (Backstage)
  checked: '2026-12-13'
  expect:
  - This section describes the default data shape and semantics of catalog entities.
  - owner
  - parameters
- url: https://backstage.io/docs/features/software-catalog/life-of-an-entity/
  title: The Life of an Entity (Backstage)
  checked: '2026-12-13'
  expect:
  - entities are ingested from various authoritative sources
  - presented through an API
- url: https://backstage.io/docs/features/software-templates/adding-templates/
  title: Software Templates (Backstage)
  checked: '2026-12-13'
  expect:
  - "Templates are stored in the Software Catalog under a kind"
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
A regional insurance company has three Kubernetes clusters and several application teams. Developers open tickets for new service repositories, deployment pipelines, and production access because each request has a different owner and approval path. The platform team is asked to make common tasks self-service without turning the portal into a second, inaccurate inventory.
:::

## What you need to know

### The portal is an interface to platform capabilities

An internal developer portal brings useful platform functions into a discoverable interface. It can help a developer find an owned service, understand its dependencies, read its documentation, or start an approved workflow. The portal does not replace the systems that build, deploy, monitor, or authorize software. It makes their supported capabilities easier to find and use.

For adoption, the important design question is not how many tiles fit on a homepage. It is whether a team can identify the right next action and complete it with the context and guardrails required by the organization. A portal that only links to separate tools may improve navigation, but it does not remove a repeated manual workflow. A portal that submits requests without recording ownership or outcomes can create a new support queue.

### Catalog entities and ownership

Backstage's Software Catalog represents software and related entities, then makes catalog information available through its API and user interface. An entity descriptor has identifying metadata and a specification appropriate to its kind. A Component can describe a software component. Relations can connect components to owners, systems, resources, or APIs. This graph helps a developer answer operational questions such as which team owns a service or what system contains it.

Treat the catalog as a useful directory and relationship model, not an automatic source of truth for every operational fact. Catalog data is ingested from authoritative sources, processed, stored, and exposed for consumers. If a team already maintains service ownership in a repository or service-management system, define which source owns that field and how changes flow into the catalog. Avoid manually maintaining the same owner in several portals and spreadsheets. A stale catalog can send incident pages to the wrong team and erode trust in the entire portal.

Ownership should be actionable. A component should point to a team that has a real support route, not a generic department label. The owner of a software template is likewise responsible for maintaining the template and responding when it fails. A named owner makes a broken golden path diagnosable. A team can then review template changes, communicate deprecations, and retire workflows that no longer meet policy.

### Templates turn platform conventions into a workflow

Backstage Software Templates, also called the Scaffolder, can gather input, render a project skeleton, and run backend steps such as publishing a repository and registering its catalog entity. A template can expose parameters in a wizard and execute steps in sequence. That makes a template more than a copyable code sample: it can package a supported path through repository creation and catalog registration.

The platform team should constrain choices where the organization has a standard, and expose choices where teams have a legitimate need. For example, a template might allow a service name, owning team, and data classification, while selecting a maintained runtime version and approved CI workflow itself. Each input should be validated and explained. The workflow should fail clearly if a user asks for an unavailable repository host or a team that cannot own the service.

Templates need lifecycle management. A template can produce a repository that passes today's checks but becomes unsafe after a base image or pipeline action is retired. Assign maintainers, test changes, and communicate which generated files are managed. Include a clear upgrade path. If users must hand-edit generated files to make routine changes, the template may be too rigid or too poorly maintained.

### Findability, usability, and adoption signals

A portal should organize tasks around the developer's need. Search and catalog filters help when a developer knows a service name. A short set of task-oriented entry points helps when the developer knows the goal but not the tool. A useful component page brings together ownership, documentation, APIs, and operational links, while showing the freshness and origin of important metadata where practical.

Adoption is not simply the number of portal visits. Measure whether teams complete the intended task, whether the generated outputs pass platform checks, and whether support tickets for that task decline. A template with many launches but frequent manual repair is not a successful paved path. Combine usage information with developer feedback and operational outcomes. Do not collect more personal data than needed to improve the service.

| Portal capability | What it helps a developer do | What the platform team must maintain |
|---|---|---|
| Software catalog | Find a component, its owner, and relationships | Accurate ingestion and entity ownership |
| Software template | Start a repository or standard workflow | Tested steps, secure defaults, and maintainers |
| Documentation link | Learn supported procedures | Current content and clear scope |
| Operational plugin | Reach a deployment or health view | Reliable integration and access controls |

## How it works in practice

The insurance platform team wants a standard path for an internal claims API. It starts by recording the service in source control with a catalog descriptor that identifies the component and team. The repository remains authoritative for component metadata; catalog ingestion makes it searchable in the portal. The team verifies that the owner reference resolves to a group that has a working support channel.

A template then asks for the service name, owning group, and repository location. It generates a minimal application skeleton, adds the organization's CI workflow, publishes the repository, and registers the catalog descriptor. The team tests the template against a disposable repository and checks that every generated file has a clear owner. It also checks the failure path, such as a repository name that already exists or a user who cannot publish to the selected organization.

A simplified descriptor might look like this:

```yaml
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: claims-api
  description: Internal claims workflow API
spec:
  type: service
  lifecycle: production
  owner: claims-platform
  system: claims
```

This describes the component and its relationships. It does not grant production permissions, deploy the service, or prove that the service is healthy. Those capabilities belong to their respective systems. The portal can display the catalog entry alongside links to documentation and operational tools, subject to the permissions configured for those integrations.

Before announcing the path, the team asks two application teams to use it. It watches for confusing questions, edits made immediately after generation, failed registrations, and time to a working first deployment. The first team finds that the template omits a required data classification. The platform team adds a validated parameter, updates the documentation, and reruns the workflow test. The next team can create the service without opening a ticket, while policy and ownership remain visible.

The rollout also needs a retirement path. If a generated workflow is replaced, the portal should label the old template, stop recommending it, and explain how existing services migrate. Simply deleting it may strand teams that still need to update an older repository. Keep template versions and generated repositories aligned through a deliberate change process.

:::predict A self-service template reports success, yet the created repository has no production deployment path. The template log shows repository and ownership steps completed, while the pipeline publication step was disabled for this service class. Which part of the platform contract is incomplete?
Check whether this service class promises a production pipeline. If it does, fix the publication step and require evidence of a usable pipeline before marking the request complete. Otherwise identify the supported follow-up workflow and show that limitation in the template.
:::

:::warning Common pitfalls
- **Treating the portal as the source of every truth.** Identify authoritative systems and synchronize catalog fields from them.
- **Publishing templates without an owner.** Assign a maintaining team and a support route before promoting a template.
- **Making every workflow a portal wizard.** Use the portal for repeatable platform tasks; link to other systems when they remain the correct interface.
- **Equating clicks with adoption.** Track task completion and output quality as well as visits.
- **Allowing templates to bypass standard controls.** Generated repositories should enter the same policy and review gates as hand-created repositories.
- **Leaving stale entries visible.** Define ingestion, validation, and cleanup rules so users can distinguish current services from abandoned records.
:::

:::exam-lens Exam focus
- Explain how a portal improves discovery and access to supported platform capabilities.
- Describe how catalog entities and relationships help developers find ownership and context.
- Recognize that catalog ingestion and authoritative source ownership affect data quality.
- Explain how a maintained software template can automate a repeatable developer workflow.
- Connect portal adoption to completed developer tasks and operational outcomes.
:::

## Summary

- A developer portal presents discoverable entry points to platform capabilities.
- The catalog makes software entities and relationships searchable through an API and interface.
- Ownership must identify a team that can maintain or support the entity or template.
- Templates can collect inputs, create a project, publish it, and register it in the catalog.
- Adoption measures should include task completion and quality, not only portal traffic.
