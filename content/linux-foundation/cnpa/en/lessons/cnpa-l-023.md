---
id: cnpa-l-023
exam: cnpa
objective_ids:
- cnpa-5.1
lang: en
title: A controlled front door to platform capabilities
summary: Design a developer portal workflow that grants teams a simple route to approved platform capabilities while
  preserving ownership and operational controls.
origin: ai-draft
sources:
- url: https://backstage.io/docs/features/software-catalog/
  title: Backstage Software Catalog
  checked: '2026-12-13'
  expect:
  - centralized system that keeps track of ownership and metadata
  - Teams owning the components are responsible for maintaining the metadata
- url: https://backstage.io/docs/features/software-templates/
  title: Backstage Software Templates
  checked: '2026-12-13'
  expect:
  - ability to load skeletons of code
  - Each template can ask for different input variables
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
A regional health provider has six product teams, each creating services through separate tickets to the platform group. Requests for a repository, deployment pipeline, and service ownership record take days and often omit the on-call team. The platform lead wants a self-service entry point that shortens the request while keeping production access, network changes, and approval decisions under the right owners.
:::

## What you need to know

### The portal is an interface to a platform contract

An internal developer portal (IDP) gives developers a consistent place to discover software and request capabilities. It may show service ownership, documentation, delivery status, and supported workflows together. It does not become the infrastructure itself. A portal is useful when it turns an approved platform capability into a discoverable and repeatable action, rather than merely collecting links or moving a ticket form onto a web page.

The platform team defines a contract: what the team may request, which inputs are needed, what the workflow creates, and which constraints cannot be overridden. A service starter might create a repository, add a build workflow, register a component, and provide a development deployment path. It should not silently grant production credentials or create an unrestricted network. The front door simplifies access by hiding repetitive implementation detail while retaining guardrails and clear ownership.

### Catalog information makes choices discoverable

A software catalog records entities such as components, systems, APIs, teams, and resources. In Backstage, the catalog centers on metadata files that can live with code and are harvested for display. A service record can identify its owner, type, lifecycle, system, and links. Those fields help a developer find an existing service, identify the responsible team, and select a suitable template instead of creating a duplicate.

Catalog metadata is operational data, so it needs an owner and a maintenance path. If an engineer changes a team name but the ownership record is stale, search results can route an incident to the wrong place. Backstage documentation places responsibility for component metadata with the owning teams and describes updating it through their normal Git workflow. The portal team should provide a simple way to correct metadata, but should not become the permanent editor for every service.

### Templates expose bounded self-service

A software template presents parameters and runs steps that create or configure a component. The user can choose a supported language or runtime, supply a repository name, and identify an owning group. The workflow can then fetch a skeleton, substitute values, publish to a source host, and register the new component. Backstage templates offer a review page before execution, so the requester can catch an incorrect name or owner before the workflow runs.

Self-service is not equivalent to unrestricted automation. Inputs should be validated and constrained. For example, a user can select a namespace from the team’s permitted set, while the platform chooses an approved cluster and network policy. A workflow should fail clearly if the requester lacks permission or if a requested capability is outside the contract. Privileged steps should use narrowly scoped service identities and auditable actions. Human review remains appropriate for changes with material security, cost, or availability impact.

### Make the happy path measurable and supportable

A useful portal action has a stated outcome, an owner, and a support path. A template success page should link to the created repository and show next steps. A failed task should reveal which step failed, while avoiding exposure of credentials or sensitive input. The platform team can track request completion time, failure rate, and the number of manual interventions. These measures reveal whether the workflow actually reduces friction or simply moves work into an opaque automation queue.

The portal also needs a clear boundary between discovery and authorization. A catalog entry being visible does not mean every user can change it. A template appearing in the create page does not mean every input value is authorized. Apply permissions at the API and execution layers, not only by hiding a button in the browser. Review identity propagation, repository permissions, token scope, and audit records as part of the service contract.

### Compare common access patterns

| Pattern | Developer experience | Platform control | Appropriate use |
|---|---|---|---|
| Ticket for every request | High wait and repeated questions | Review is explicit but often inconsistent | Novel or high-impact work that needs judgment |
| Documentation and links | User assembles steps manually | Guidance is easy to publish, execution varies | Read-only discovery or infrequent tasks |
| Validated portal template | A guided, repeatable request | Inputs and actions can be bounded and logged | Common, well-understood provisioning paths |
| Direct administrator access | Fast for privileged operators | Depends heavily on individual practice | Restricted break-glass or platform operations |

## How it works in practice

The provider chooses a low-risk service template for development environments. The service team already has a Git group and a supported runtime. The platform engineers write down the contract before exposing it: repository naming rules, ownership selection, allowed runtime versions, generated files, and what the template does not create. They also identify the service identity and permissions used by each automation step.

The Backstage catalog record for an existing service might contain the following metadata. The owner uses a catalog entity reference, and the lifecycle communicates the service’s stage. Values shown are illustrative and must match the organization’s catalog entities.

```yaml
apiVersion: backstage.io/v1alpha1
kind: Component
metadata:
  name: claims-api
  description: Claims processing API
spec:
  type: service
  lifecycle: production
  owner: group:default/claims-platform
  system: claims
```

The team then creates a template with a short input form. Require a component name, an owning group from an approved list, and a runtime choice supported by the build platform. Avoid free-form fields where a controlled list can prevent invalid or unsafe values. The workflow creates the repository and initial pipeline, then registers the resulting component in the catalog. For a production database or externally reachable endpoint, route the request to a separate reviewed workflow instead of adding a privileged checkbox to the starter form.

Before publishing the template, platform staff test three paths. A valid request should create the expected repository and catalog record. An invalid repository name should fail before creating partial resources. A user outside the permitted group should receive a clear authorization error, and the workflow should not reveal a service token in task logs. The test should also cover a failure after repository creation so operators know whether retrying is safe or requires cleanup.

The review page is a useful control, but it does not replace policy enforcement. The backend must repeat validation because a browser is not a trusted security boundary. The platform team should retain task identifiers, actor identity, input values that are safe to log, step outcomes, and links to created resources. Sensitive values should be excluded or redacted. A runbook should explain how to cancel an active task, recover from a partially completed run, and contact the owning platform team.

After launch, compare request time and intervention rate with the old ticket path. If most runs fail because teams choose an unavailable owner, improve the catalog choices and validation. If teams routinely need an unapproved network exception, treat that as a product or governance issue rather than adding a broad bypass. If metadata goes stale, make repository ownership and update responsibility part of onboarding and service review.

:::predict A portal request says a repository was created, but the service team cannot find it in the catalog. The workflow log records repository creation as successful and catalog registration as skipped because the owner field was empty. Which control should the platform team fix first?
Validate the owner before creating the repository. Supply a valid owner for this request and resume the registration step, using the existing repository. Verify that the catalog entry resolves to the intended owner. Creating a second repository would leave the skipped registration unresolved.
:::

:::warning Common pitfalls
- **Treating a portal as the platform.** A portal presents workflows and information. The APIs, infrastructure, and operational teams still implement and own the capability.
- **Offering every control as a user input.** Expose only choices the user is authorized to make. Keep environment and security boundaries under platform policy.
- **Using templates without ownership.** Require a valid owner and ensure generated catalog metadata points to that team.
- **Assuming a hidden UI control enforces permission.** Check authorization in the backend and in every privileged action.
- **Logging secrets for easier debugging.** Record task outcomes and safe identifiers, then redact credentials and sensitive inputs.
- **Automating an unstable process.** Standardize and document the workflow before turning it into one-click self-service.
:::

:::exam-lens Exam focus
- Explain how an IDP reduces repeated work by presenting approved platform capabilities through a consistent interface.
- Distinguish discovery in a catalog from authorization to create or change resources.
- Describe how templates collect inputs and automate a bounded creation workflow.
- Identify metadata ownership as a continuing responsibility of the software-owning team.
- Select manual review when impact, uncertainty, or risk exceeds the self-service contract.
:::

## Summary

- An IDP is a front door to platform capabilities, not a replacement for the systems that implement them.
- Catalog ownership and metadata help developers find software and responsible teams.
- Validated templates make common tasks repeatable and reduce ticket handoffs.
- Backend authorization, limited service identities, and safe audit records preserve control.
- Measure completion time, failures, and manual intervention to improve the user path.
