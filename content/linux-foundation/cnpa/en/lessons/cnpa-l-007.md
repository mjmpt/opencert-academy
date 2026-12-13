---
id: cnpa-l-007
exam: cnpa
objective_ids:
- cnpa-1.5
lang: en
title: Treat the internal platform as a product
summary: Set platform goals from developer needs, then choose a focused, supported capability that reduces repeated
  work.
origin: ai-draft
sources:
- url: https://tag-app-delivery.cncf.io/whitepapers/platforms/
  title: CNCF Platforms White Paper
  checked: '2026-12-13'
  expect:
  - An essential goal of a platform is to reduce the cognitive load on product teams
  - platform as a product
- url: https://tag-app-delivery.cncf.io/wgs/platforms/glossary/
  title: CNCF Platforms Working Group Glossary
  checked: '2026-12-13'
  expect:
  - faster and more reliable delivery
  - developing, deploying, operating, and/or managing
- url: https://backstage.io/docs/features/software-templates/adding-templates/
  title: Backstage Software Templates
  checked: '2026-12-13'
  expect:
  - minimum that is needed to define a template
  - Templates are stored in the Software Catalog under a kind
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

## Scenario

A regional healthcare software company has twelve product teams. Each team requests a Kubernetes namespace, a database, and a deployment pipeline through separate tickets. The platform group proposes a self-service path, but the first design copies every infrastructure option into a large portal form. The change window is in three weeks, and the engineering manager asks the group to prove which repeated task it is solving before expanding the form.

## What you need to know

### A platform has users and outcomes

Platform engineering is the work of planning, providing, operating, and evolving capabilities that help internal users deliver software. A platform can combine tools, APIs, documentation, policies, and support. It may include a portal, but a portal alone is not the platform. The useful unit is the supported capability and the experience around it.

Treat the platform as a product with internal customers. Product teams have jobs to complete, constraints to meet, and feedback about friction. The platform team owns a service whose users are those teams. It should learn where work repeats, what causes delays, and which constraints are necessary. Then it can offer a supported route through those tasks. The CNCF Platforms White Paper describes reducing product teams' cognitive load as an essential platform goal. That is a practical test: does the capability remove a decision or repeated task that teams should not have to solve independently?

A platform goal should connect user experience to an organizational result. Examples include reducing the time needed to obtain a compliant test environment, making approved observability available at service creation, or reducing avoidable configuration differences. These goals are more useful than counting portal pages or cluster features. A feature can be technically complete and still fail if teams do not use it, cannot understand it, or must bypass it to ship.

### Start with a problem, then choose an approach

Use interviews, support tickets, delivery data, and direct observation to find repeated obstacles. Separate user problems from proposed tools. “Teams wait two days for a namespace” describes a problem. “We need a portal” is a proposed solution. The same wait might be addressed by a documented request path, a command-line interface, an API, or a portal backed by automation. Pick the smallest approach that makes the desired task safer and easier.

A platform can provide a paved path or golden path: a supported, opinionated route that handles common requirements. It can include templates, defaults, deployment workflows, and operational guidance. It should allow a clear escape route when a team has a valid need outside the common path. An opinionated route is not a mandate to force every workload into one architecture. A platform team should make the common case easier while documenting how exceptions are evaluated and supported.

A reusable service catalog can expose capabilities, but catalog entries need owners and lifecycle information. A service that has no support contact, update policy, or deprecation path becomes a hidden dependency. The team should publish what a capability provides, what it expects from callers, which controls it applies, and how to get help. This makes the platform legible to users and to its operators.

### Measure usefulness and keep scope bounded

Measure whether the target work becomes easier. A team might track lead time from an approved request to a usable environment, the number of manual handoffs, adoption of a template, and support incidents related to it. Pair a speed measure with a safety or reliability measure. A shorter request time is not a success if it creates unmanaged databases or weakens access controls.

Use both quantitative and qualitative evidence. A dashboard can show that a template is used by many repositories, but interviews can reveal that developers copy it and immediately remove its defaults. Conversely, low initial adoption may reflect poor discovery rather than a bad capability. Ask users to complete a real task and observe where they stop, repeat information, or need an administrator.

| Approach | Useful when | Ownership concern |
|---|---|---|
| Documentation and examples | The task is uncommon or a simple explanation removes confusion | Keep instructions current and assign an owner |
| Reusable template | Teams need a consistent starting point for a common service | Maintain versions and communicate breaking changes |
| API or CLI | Automation or existing tools need a stable interface | Define authentication, compatibility, and support |
| Developer portal | Users need discovery, workflows, and status in one place | Avoid making the portal a second source of truth |

## How it works in practice

The healthcare company reviews two months of request tickets. Most are for a standard development namespace and a basic deployment pipeline. Database requests vary by application and have different data handling needs. The platform group therefore scopes the first release to the common namespace and pipeline instead of combining all three requests into one universal form.

The group writes a service promise: a developer can request a development environment from a maintained template, receive the organization’s baseline labels and access policy, and find the owner and support instructions in the same workflow. The promise identifies the user, the task, and the outcome. It does not claim that every workload will fit the template.

The group prototypes the workflow with two product teams. It observes a developer create a repository, request an environment, and deploy a harmless sample service. The team records how many manual approvals remain, whether a developer can tell what will be created, and whether the resulting service has the required owner metadata. A security reviewer checks the controls before the template is offered more broadly.

In Backstage, a software template can define parameters and steps for a scaffolding task. A template can publish a repository and register a catalog entity, but the platform team still decides which actions are allowed and who can run them. The portal is the entry point; the underlying actions, service ownership, and support model make the capability usable. The group keeps the template in source control and reviews changes like other production code.

After the pilot, compare the result with the original workflow. If request-to-environment time falls but teams still ask for help with unclear ownership, update the catalog metadata and instructions. If the template is used but teams delete a default because it blocks a legitimate workload, investigate whether the default is too restrictive or whether an explicit variant is needed. Avoid adding every requested checkbox immediately. Group requests by recurring need, validate the need with users, and make the scope decision visible.

## Common pitfalls

- **Starting with a portal purchase or build.** Identify the repeated task first, then choose the interface that fits it.
- **Treating internal users as captive.** A mandatory tool that adds friction will encourage shadow workflows. Test the path with real teams.
- **Making the first release universal.** Start with a high-volume common case and document a route for justified exceptions.
- **Measuring feature count.** Track task completion, handoffs, safety, and user feedback instead.
- **Publishing an unowned template.** Assign maintenance, support, and deprecation responsibilities before adoption grows.
- **Equating standardization with identical workloads.** Standardize supported interfaces and safeguards while allowing reviewed differences where needed.

## Exam focus

- Explain why a platform team treats developers as users and the platform as a product.
- Connect platform goals to developer experience and organizational outcomes.
- Select a focused capability from evidence about repeated user problems.
- Distinguish an enabling golden path from an inflexible mandate.
- Identify measures that pair delivery improvements with safety and reliability.

## Summary

- Platform engineering provides and evolves shared capabilities for internal users.
- Begin with user problems and desired outcomes, not a preferred portal or tool.
- A paved path supports common work while preserving a managed exception route.
- Measure task outcomes, reliability, adoption, and user experience together.
- Give every platform capability an owner, support path, and lifecycle.
