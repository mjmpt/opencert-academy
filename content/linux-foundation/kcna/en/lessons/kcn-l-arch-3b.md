---
exam: kcna
exam_version: Updated KCNA domains and competencies, effective no earlier than 2025-11-24
objective_ids:
- kcn-arch-3
lang: en
origin: ai-draft
sources:
- url: https://kubernetes.io/community/
  title: Kubernetes Community
  expect:
  - Join the Kubernetes community
  - Develop and Contribute
  - Contribution Guidelines
  checked: '2026-12-12'
- url: https://kubernetes.io/community/code-of-conduct/
  title: Kubernetes Code of Conduct
  expect:
  - Kubernetes Code of Conduct
  - respect all people who participate or contribute
  - open and welcoming community
  checked: '2026-12-12'
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
id: kcn-l-arch-3b
title: Project governance and ecosystem stewardship
summary: Assess project governance and maintenance evidence, and distinguish community collaboration from
  operational support.
---

:::brief Scenario
A public-sector platform team is choosing whether to adopt a Kubernetes ecosystem component maintained by a community project. The procurement group sees a CNCF project badge and assumes that the foundation supplies support and guarantees a uniform release policy. The platform lead must explain what project stewardship means, how to assess collaboration health, and how to keep operational accountability clear.
:::

## What you need to know

### A foundation supports an ecosystem, while projects do technical work

The Cloud Native Computing Foundation provides a home for cloud native projects and supports collaboration across an ecosystem. The foundation's role is distinct from the day-to-day technical work of a project’s contributors and maintainers. A project has its own repositories, contribution practices, governance documents, release process, and community channels. Do not infer the details of one project from another project’s practices or from the foundation's broad mission.

A neutral home can help people from different employers collaborate around shared software. It does not mean that all participants agree, that a single company cannot contribute heavily, or that a user receives a guaranteed incident response. Review a project’s actual governance and activity. Look for published roles, review expectations, release notes, supported versions, security reporting guidance, and a clear way to participate. These are concrete signals that help an operations team plan adoption.

### Governance describes how a community organizes decisions

Governance describes the structures and procedures a project uses to organize participation and technical work. In Kubernetes, SIGs provide focused forums and code ownership around areas of the project. Subprojects can organize work within a SIG. Working groups coordinate topics that span areas, while committees may serve defined project-wide functions. The current community documentation explains the relationships and responsibilities.

These structures distribute work. They help contributors find relevant reviewers and help the project make decisions in public. They do not remove the need for technical discussion, code review, tests, and agreement under project processes. Governance documentation can be a work in progress, and teams should consult its current revision. A diagram or talk from a past release may not reflect current roles or channels.

### Project health is more than popularity

A large user base can indicate adoption, but adoption alone does not prove that a project is suitable for a particular workload. A platform team should ask whether the project has maintainers with relevant expertise, whether issues and proposed changes receive useful attention, whether releases and security advisories are documented, and whether the software's license and dependencies fit organizational policy. It should also check how the project handles compatibility and deprecation.

Community health is not a single score. A project can be active but unsuitable because its operational model does not fit the service. Another project can have a modest community but meet a narrow need with clear maintenance and a viable exit plan. Evaluate evidence over time, including unanswered issues, release cadence, contribution guidance, and the ability to build from source. Avoid treating activity counts as proof of quality.

### Open collaboration and commercial support solve different needs

Open source project channels are useful for shared defects, usage questions, design discussions, and contributions. A commercial distribution or support provider may offer testing, packaging, security response, lifecycle commitments, or an escalation path under an agreement. These services vary by provider and contract. The word “open source” alone does not create an operational service-level agreement.

Organizations often combine both paths. They may use a supported distribution for production while following upstream work and submitting general fixes upstream. A contract can define response expectations for a particular incident. The public issue can help maintainers assess a reusable defect. Keep those records separate enough to protect sensitive operational details while linking the public technical discussion where appropriate.

### Project lifecycle affects adoption decisions

A project can change ownership, scope, maturity, or maintenance status. Before adopting a dependency, identify who publishes releases, how vulnerabilities are reported, how fixes reach supported versions, and whether the organization can upgrade on the project’s schedule. If the project is archived or no longer accepts changes, determine whether a maintained successor or a local fork is practical. A local fork carries ongoing responsibility for integrating fixes and tracking upstream changes.

The bill of materials should record project names, versions, licenses, and relevant dependencies. This helps an organization identify affected software when an advisory appears. The project community may publish an advisory, but the operator still needs to know whether the vulnerable component is installed, reachable, and configured in the affected way. Project transparency is a useful input to risk decisions, not a replacement for inventory and incident procedures.

### Collaboration should create durable shared knowledge

Good community participation produces context that remains useful after a meeting ends. A design discussion should state the problem, constraints, options, and consequences. A defect report should include a small reproduction. A contribution should include tests and explain compatibility effects. Meeting notes, issue threads, and release documentation make decisions easier to revisit across time zones and employer changes.

Respectful conduct is part of project reliability. Contributors should critique ideas and evidence rather than people. They should avoid sharing confidential customer details in public channels. If conduct violates project policy, use the project’s reporting mechanism. A welcoming environment helps more people participate, but it does not mean that every proposal must be accepted. Technical scope, maintenance capacity, compatibility, and project goals still matter.

| Assessment question | Evidence to inspect | Operational implication |
| --- | --- | --- |
| Who owns technical areas? | Current governance, SIG or maintainer information | Find reviewers and understand where decisions occur |
| How are changes accepted? | Contribution guide, review policy, test requirements | Estimate effort and compatibility risk for a proposed patch |
| How are releases and fixes delivered? | Release notes, advisories, supported-version policy | Plan upgrades and vulnerability response |
| What happens if maintenance stops? | Recent project activity, succession or archive notices | Prepare a replacement, fork, or retirement plan |
| Who responds during an outage? | Support contract and escalation terms | Do not assume a public forum provides a response guarantee |

## How it works in practice

The public-sector team first lists what the component must do and what constraints apply: supported Kubernetes versions, data handling, licensing, availability, and integration points. It identifies the source repository and reads the project’s contribution, governance, release, and security pages. It notes which team appears to own the relevant code and whether releases have documented compatibility information.

The team then checks recent project evidence. It reviews a sample of resolved and unresolved issues, recent changes, release notes, and security advisories. It does not equate the number of stars or downloads with maintenance quality. It asks a technical question in the documented community channel about an unclear compatibility point, including its context but no sensitive configuration. The response is useful evidence, but the team records uncertainty if no authoritative answer is available.

Procurement separately evaluates whether a supported distribution or service contract is needed. The contract is assessed for covered versions, severity definitions, escalation methods, and response obligations. The technical team retains an upstream contribution plan for fixes that benefit the broader project. If the community accepts a patch, that still does not instantly certify the organization's complete deployment. The team tests the released fix with its own manifests and dependencies.

Before production adoption, the team records the chosen version, source, license, owner, and upgrade plan in its inventory. It defines a review date and an exit condition. If maintainers stop issuing releases or a dependency cannot meet the organization's security needs, the team can reassess before an outage forces the decision. This process turns a community project into a managed dependency without implying that the foundation operates the team’s service.

:::warning Common pitfalls
- Treating foundation affiliation as a warranty. Confirm support responsibilities in the actual contract.
- Using stars, downloads, or conference visibility as a complete health assessment. Inspect maintenance, releases, security handling, and fit.
- Assuming Kubernetes SIGs and CNCF project governance are interchangeable. Read the relevant project’s own documents.
- Depending on an upstream forum for time-critical incident response. Maintain an escalation route with explicit commitments when needed.
- Adopting a component without recording its version and dependencies. Keep inventory so advisories can be assessed.
- Assuming an accepted pull request means the fix is deployed. Track the release, test it locally, and plan rollout.
:::

:::exam-lens Exam focus
- Distinguish the role of a foundation from the technical governance of an individual project.
- Explain how SIGs and other community groups make collaboration and ownership discoverable.
- Evaluate project suitability using maintenance, release, security, and governance evidence.
- Separate public upstream collaboration from contracted support and local production accountability.
- Recognize why dependency inventory and a maintenance exit plan matter.
:::

```oca-lab
{
  "id": "kcna-arch3b-community-escalation",
  "title": "Route a production issue and upstream report",
  "type": "branch",
  "start": "incident",
  "nodes": {
    "incident": {
      "prompt": "A production controller is failing during a change window. The support contract provides a named escalation route, and a sanitized minimal reproduction is available. Which action comes first?",
      "choices": [
        {
          "label": "Post the full production logs and configuration publicly and wait for community replies.",
          "verdict": "avoid",
          "outcome": "Sensitive details may be exposed and the response commitment is unused.",
          "explain": "Public discussion is not a time-bound contracted escalation path, and production records need sanitization."
        },
        {
          "label": "Open the contracted support escalation with impact, timeline, versions, and sanitized evidence.",
          "verdict": "best",
          "outcome": "The incident enters the route with an explicit response commitment.",
          "explain": "The contract is the appropriate channel for operational response; concise evidence helps triage.",
          "next": "upstream"
        }
      ]
    },
    "upstream": {
      "prompt": "After service is stable, the team confirms a reproducible behavior that may affect other users. How should it contribute?",
      "choices": [
        {
          "label": "Demand an immediate fix and identify an individual maintainer as responsible.",
          "verdict": "avoid",
          "outcome": "The report provides little diagnostic value and violates respectful collaboration.",
          "explain": "A useful issue describes evidence and impact; personal demands do not establish ownership or a release commitment."
        },
        {
          "label": "Prepare a focused report in the project’s documented channel with versions, minimal reproduction, observed and expected behavior, and no confidential data.",
          "verdict": "best",
          "outcome": "Upstream maintainers receive actionable, safe evidence.",
          "explain": "A bounded reproduction and clear impact help maintainers assess the issue while respecting project conduct and privacy."
        }
      ]
    }
  }
}
```

:::predict A platform team finds that a project’s public issue tracker has an unanswered production-impacting report, while the vendor contract names a 24-hour escalation route; the team has local logs and a minimal safe reproduction. Which route should it use for incident response?

Use the contracted escalation route for the time-bound production response, and share a sanitized reproduction through the project’s documented channel when appropriate. Public collaboration can improve the project but does not replace a contracted response commitment.
:::

## Summary

- A foundation supports an ecosystem; project communities manage their own technical work and practices.
- Governance structures help contributors find owners, reviewers, and discussion forums.
- Popularity is not a substitute for assessing maintenance, security, releases, and fit.
- Open community channels do not promise a contractual incident response.
- Operators track dependencies, test released changes, and retain responsibility for production decisions.
- Durable, respectful public collaboration helps preserve technical context across organizations.
