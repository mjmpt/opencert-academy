---
id: cnpa-l-003
exam: cnpa
exam_version: Current CNCF CNPA curriculum, unversioned
objective_ids:
- cnpa-1.2
lang: en
title: Treating the internal platform as a product
summary: Apply collaborative DevOps practices to discover, prioritize, and improve platform capabilities with internal
  users.
origin: ai-draft
sources:
- url: https://tag-app-delivery.cncf.io/whitepapers/platforms/
  title: CNCF Platforms White Paper
  checked: '2026-12-13'
  expect:
  - Platforms curate and present foundational capabilities
  - continuously gather user feedback and measure user activities
- url: https://tag-app-delivery.cncf.io/whitepapers/platform-eng-maturity-model/
  title: Platform Engineering Maturity Model
  checked: '2026-12-13'
  expect:
  - Inspired by the cross-functional cooperation promised by DevOps
  - identify opportunities in adjacent levels
- url: https://dora.dev/capabilities/
  title: DORA Capabilities Catalog
  checked: '2026-12-13'
  expect:
  - Make it easy for developers to find, reuse, and change code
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
A regional healthcare software company has six product teams, and each team builds its own deployment scripts, secrets handling, and service dashboards. Teams request help through a shared operations queue, where platform engineers manually create namespaces and pipelines. The queue is growing, and a new platform portal is being proposed as the fix. Before building it, the platform lead needs to establish which user problems matter and how the team will learn whether the new service helps.
:::

## What you need to know

### DevOps as shared responsibility

DevOps practices bring development and operations work into a shared delivery system. They do not require every developer to become a Kubernetes administrator. They do require teams to reduce handoffs, share feedback, and make the path from change to running service understandable. Platform engineering gives this cooperation a durable interface. A platform team curates common capabilities and presents them in ways that application teams can use.

The platform is not simply a cluster or a collection of tools. It includes people, processes, policies, and technology, along with the outcomes the organization expects. An internal user might be a product developer who needs a test environment, a security engineer who needs evidence that images passed checks, or an operator who needs service health information. Each is a customer of a particular platform capability.

This framing changes the team’s work. A platform feature is valuable when it improves a user’s ability to deliver or operate a product. Merely deploying a portal, standardizing a tool, or increasing the number of templates is not proof of value. The team must understand the job the user is trying to complete, then observe whether the capability reduces friction without creating unacceptable risk.

### Discover before standardizing

Start with user research. Interviews, issue trackers, surveys, support tickets, observation of actual workflows, and usage data can reveal repeated toil. Ask users to show how they currently create an environment or investigate a failed deployment. Concrete observation is more useful than asking only whether they like a proposed portal. A team may discover that a slow security approval, missing documentation, or unclear ownership causes more delay than the infrastructure request itself.

Choose a narrow first use case with willing partner teams. Common, repeated needs such as a build pipeline, database, or observability setup can make useful early candidates. A small pilot lets maintainers see where the workflow fails before the platform is advertised broadly. Partner teams should help set acceptance criteria and review the experience. This avoids turning a platform rollout into a top-down mandate that users work around.

A golden path is a recommended, supported route for a common task. It may combine a template, documentation, a pipeline, policy checks, and operational defaults. It should make the safe and well-supported choice convenient. It should not force every product into one inflexible design. There will be legitimate cases outside the standard path. A mature team documents how to request or build an exception, and learns from recurring exceptions when deciding whether to expand the standard capability.

### Product ownership and feedback loops

Treat platform capabilities as products with users, roadmaps, support, and lifecycle costs. The platform team owns the interface and the user experience, but it does not necessarily operate every underlying service. For example, a portal may provide a consistent request workflow for a managed database owned by another group. The team should clarify who supports each layer and where incidents are escalated.

Feedback must continue after launch. Publish a roadmap, tell users what changed, and provide a low-friction way to report problems. Monitor actual use where appropriate, while respecting organizational privacy requirements. Pair qualitative evidence, such as a developer describing confusing recovery instructions, with operational evidence, such as failed provisioning attempts or long support queues. A metric without user context can encourage the wrong behavior. A short queue is not success if teams stopped asking for a capability they still need.

The maturity model is a reflection tool, not a score to maximize. Different aspects of a platform can mature at different rates. A team may have reliable infrastructure automation but weak user discovery. It should identify the next useful improvement for its situation. Higher maturity also costs staff time and funding, so the highest model level is not automatically the right target.

### Measure outcomes and service quality

Define measures before the pilot. Useful signals can include time to obtain a working environment, percentage of successful self-service requests, repeat support contacts, adoption among intended teams, and user-reported effort. Define each measure precisely. For example, “environment lead time” might start when an authorized request is submitted and stop when a developer can deploy a sample service. Do not mix that measure with time spent waiting for a business decision unless the team explicitly wants the broader end-to-end view.

Use a baseline and compare it with the pilot period. Segment results by capability or user group so a good average does not hide a poor experience for one team. A small number of interviews can explain an unexpected change in numbers. Share the result with partner teams and make a decision: keep the capability, improve it, narrow it, or stop investing in it.

| Practice | Platform team action | Evidence to examine |
|---|---|---|
| User discovery | Observe a repeated delivery task with partner teams | Steps, handoffs, delays, failure points |
| Product planning | Prioritize a small capability with clear ownership | Roadmap, acceptance criteria, support path |
| Golden path | Package a recommended workflow with usable guidance | Completion rate, policy results, exception requests |
| Iteration | Review incidents, feedback, and actual usage | Rework, time to outcome, user effort |

## How it works in practice

The platform group selects service onboarding as a pilot because four teams separately maintain pipeline files and deployment checklists. It interviews developers and watches two onboarding sessions. The sessions show that the biggest delay is not cluster creation. Developers lose time discovering the required service account, image registry, and production ownership fields.

The team writes a small product hypothesis: “A documented repository template with a tested build and deployment workflow will let a new service reach a test namespace without a platform engineer editing files.” It agrees on scope with two partner teams. The template creates a repository skeleton, runs tests, scans the image, and deploys to a nonproduction namespace. The security team reviews policy defaults before the pilot begins.

The group records baseline data for the previous ten services. It measures elapsed time from repository creation to first successful test deployment, counts manual platform interventions, and asks developers to rate how clear the steps were. It does not claim that every delay is caused by platform tooling. Some teams may be waiting for application decisions outside the platform team’s control, so the measurement notes those dependencies separately.

During the pilot, one application needs a private registry and cannot use the default public example. The platform maintainers do not reject the case or silently fork the template. They identify a safe configuration option, add a test for it, and record the request as product feedback. Another failure comes from unclear service ownership documentation. The team fixes the documentation and updates the template prompt. These are normal iteration outcomes, not reasons to label the pilot unsuccessful.

After the pilot, maintainers compare the baseline and pilot measurements and review the developers’ comments. They check whether interventions fell, whether deployment time improved, and whether security checks still run. If only the happy path improved while exception handling became worse, the team adjusts the capability before widening access. It publishes the decision and the next roadmap item so users know what to expect.

A simple decision record might contain the following fields:

```text
Capability: service onboarding template
Users: application teams starting a new service
Outcome: first test deployment with fewer handoffs
Guardrails: required tests, image scan, approved identity pattern
Owner: platform product group
Support: platform channel for template issues, service team for application defects
Review date: after the next two partner teams adopt it
```

This process applies DevOps thinking in a platform context. Product and platform teams participate in a shared workflow, automated checks provide fast feedback, and operational ownership is explicit. The platform group removes repeated work while preserving a route for team-specific needs.

### Turn user observations into a service hypothesis

The healthcare queue provides useful evidence, but a queue total alone can mislead. A ticket may wait because an approval is required, because a team submitted incomplete information, or because platform staff are handling a genuine outage. The platform lead therefore samples recent tickets and separates time spent waiting for a user, an approver, and an operator. Interviews add context: developers describe copying the same service-account fields and discovering ownership requirements late in onboarding. Those observations point toward discoverability and repeated setup as the friction, rather than raw Kubernetes provisioning speed.

The team writes down its competing explanations. One is that teams need a self-service interface. Another is that current instructions are incomplete and a maintained template would remove most rework. A third is that policy approvals, rather than tooling, dominate elapsed time. The pilot should distinguish them. Two product teams try the documented template on a real, nonproduction service. The observer notes where they pause, what information they search for, and which questions require platform staff. The team records the count of handoffs and elapsed time by stage instead of claiming a result from memory.

The pilot is successful only if it improves the task without weakening controls. Reviewers check that required ownership and access fields remain present, and the product teams confirm they can explain the generated repository and deployment path. Feedback is grouped by recurring issue. If both teams miss the same field, improve the template or its instructions. If one service needs a different data boundary, document the exception and its owner instead of forcing an unsuitable default into the common path.

The platform group publishes what it learned alongside the capability: eligible use, support contact, known limitations, and the next review date. It does not treat the first release as finished simply because the workflow runs. The service evolves when evidence shows that users still spend time on unnecessary decisions or when an operational change makes the old path unsafe. That is how shared responsibility becomes a product feedback loop rather than a slogan.
:::predict The queue shows a three-day median wait, but sampled tickets include approval holds and incomplete requests. What evidence should the platform team collect before choosing a portal as the solution?
Separate elapsed time by approval, user input, and operator work, then observe developers completing the repeated task. That evidence can show whether the main friction is a missing interface, unclear instructions, or a policy dependency. A portal is one possible delivery method and does not by itself remove any of those causes.
:::

:::warning Common pitfalls
- **Building a portal before studying the workflow.** Observe users first so the interface addresses a real delay or failure.
- **Treating adoption as the only success measure.** A mandatory tool can have high usage and still frustrate users. Pair usage data with outcome and feedback measures.
- **Mandating one path for every workload.** Keep a well-supported default and define a safe exception route.
- **Counting infrastructure objects as customer value.** Measure whether users can complete work more reliably or with less avoidable effort.
- **Leaving support ownership implicit.** Document which team handles platform workflow failures and which team handles application defects.
- **Trying to reach the highest maturity label.** Select the next improvement that fits user needs and available capacity.
:::

:::exam-lens Exam focus
- Explain how platform engineering makes cross-functional DevOps cooperation visible through shared interfaces and workflows.
- Identify internal users and gather evidence about their delivery problems before selecting a capability.
- Describe a golden path as a supported default that includes usable guidance and guardrails.
- Distinguish platform adoption from evidence that the platform improves user outcomes.
- Use a maturity model to select a practical next step rather than pursuing a level for its own sake.
:::

## Summary

- A platform is a product shaped around internal users and organizational outcomes.
- User observation and feedback help the team choose useful capabilities.
- A golden path makes a tested, secure route easier while allowing justified exceptions.
- Platform teams measure time, effort, reliability, support load, and user experience together.
- Maturity assessment is useful when it leads to a realistic improvement decision.
