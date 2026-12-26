---
id: ghf-l-035
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-7.5
lang: en
title: InnerSource makes internal work reusable
summary: InnerSource enables reuse and contribution within an enterprise boundary.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/concepts/enterprise-best-practices/use-innersource
  title: Using innersource in your enterprise
  checked: '2026-12-13'
  expect:
  - Innersource makes it easy for all employees to discover and reuse work
- url: https://docs.github.com/en/enterprise-cloud@latest/repositories/creating-and-managing-repositories/about-repositories
  title: About repositories
  checked: '2026-12-13'
  expect:
  - collaborate using open source methodologies without sharing proprietary information publicly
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
A platform team has built a deployment workflow that five product groups need. Each group maintains a slightly different copy, and fixes arrive at different times. The engineering director wants teams to contribute across boundaries while keeping company code inside the enterprise.
:::

## What you need to know

### Open-source practices inside a boundary

InnerSource applies familiar open collaboration practices to work kept within an organization or enterprise. Teams make useful repositories discoverable, document how to use them, invite contributions, and maintain shared components with clear ownership. The goal is reuse and shared learning. InnerSource does not mean publishing proprietary source code to the public internet. Repository visibility and access controls define the boundary.

### Visibility and audience

An internal repository can be visible to members across an enterprise, subject to the product and enterprise configuration. This broader audience lets a team inspect and reuse work without joining the owning organization. A private repository narrows access to explicitly authorized people and teams. Public repositories are visible outside the enterprise. Select visibility based on the information and intended audience, then confirm policies and permissions. Do not treat internal visibility as suitable for secrets or as a replacement for classification.

### Make the contribution path clear

A repository should explain its purpose, supported interfaces, setup, ownership, and how to propose changes. Use a README and topics to make it searchable. Provide contribution guidance, issue templates, and a review path where useful. A team can share reusable Actions, workflows, packages, or templates through internal repositories. Shared assets need versioning and support expectations. A common workflow with no owner can become a dependency that nobody feels responsible for maintaining.

### Stewardship and permissions

Open contribution does not require unrestricted write access. Contributors can propose changes through issues and pull requests while maintainers review and merge. Teams can receive read or write access according to their responsibilities. Keep administrative rights limited. A maintainers group should assess compatibility, security impact, and release notes for changes used by many teams. Decide who responds to questions and how breaking changes are announced. That governance makes collaboration sustainable without discarding review.

### Measure reuse rather than repository count

A useful InnerSource program reduces duplicated effort and makes trusted work easier to find. Look for teams adopting a shared component, contributions from outside the owning team, and reduced divergence between copies. Repository stars or visibility alone do not prove successful reuse. Ask consumers what blocked adoption: unclear documentation, difficult setup, missing support, or unsuitable permissions. Improve the contribution and maintenance process before creating another repository.

## How it works in practice

The platform team publishes its workflow in an internal repository with a clear README, setup instructions, a support channel, and named maintainers. It adds relevant topics so engineers can find it through search. Product teams can read and reuse the workflow. A consuming team finds a missing input, opens an issue, and proposes a pull request. Maintainers review the change, test it against a representative service, and document a versioned release.

The team keeps the repository internal because the workflow contains company-specific deployment details. It does not include credentials. Where a project needs narrower access, the owner chooses a private repository and grants access to the relevant team. The example uses open contribution habits while retaining enterprise access boundaries.

| Need | Suitable GitHub feature | Relationship to source |
|---|---|---|
| Share company code | Internal repository | Enterprise audience |
| Restrict a sensitive project | Private repository | Authorized collaborators |
| Publish public work | Public repository | Internet-visible audience |

### What changes when visibility changes

InnerSource depends on a deliberate audience. Internal visibility can let members of an enterprise discover work across organizational boundaries, while private visibility is suited to a narrower group. The enterprise’s plan and settings determine which visibility options are available. Confirm that the enterprise supports the intended repository type before designing a program around it. If the project contains credentials, personal information, or regulated records, remove or protect that data independently. A visibility label is an access boundary, not a data-loss prevention review.

An organization’s base permission can influence what its members can see. Teams can then receive additional access for specific work. This model lets an organization support broad read access while reserving write permissions for maintainers. If a team uses a dedicated organization for more sensitive projects, document how it differs from the general InnerSource area. Otherwise, contributors may assume that all repositories follow the same discovery and contribution rules.

### Contribution design

A contribution path should reduce uncertainty. State whether issues are welcome, whether pull requests require a linked ticket, which tests contributors should run, and who reviews changes. A reusable workflow may affect many deployment pipelines, so maintainers should explain compatibility and change announcements. A contributor from another group needs enough context to make a useful proposal without learning the owner team’s informal process through private messages.

The repository can remain controlled while inviting ideas. Read access allows teams to learn from the implementation. Issues allow them to describe a need. Pull requests provide a reviewable change. Maintainers retain responsibility for the merge and release. This division helps avoid the false choice between a closed central team and unrestricted modification. Shared ownership grows through documented interfaces and review, not by removing all permission controls.

### Reuse and maintenance

When several teams adopt a component, its operational impact grows. The owner should define a support channel, an escalation contact, and expectations for breaking changes. If a reusable Action changes behavior, consumers need release information and a way to test before upgrading. If a package is shared internally, consumers should know how versions are published and where vulnerabilities are reported. This mirrors ordinary open source stewardship while keeping the audience bounded.

A repository README can describe the project’s supported use cases and limitations. Topics help people locate related work, but they do not prove that the project is maintained. A discussion can make decisions visible to other teams. A template can distribute a starting structure. Each feature helps a different stage of reuse. The program succeeds when a consumer can find, evaluate, adopt, and contribute to a project without relying on undocumented personal connections.

:::predict Evidence: five product groups need the same deployment workflow, but their copies receive fixes at different times; the workflow contains company-specific deployment details and should accept reviewed contributions from other groups. What repository and stewardship model fits?
Answer: maintain a discoverable internal repository with named maintainers, documented contribution and support paths, and versioned releases. Keep credentials out, grant access by responsibility, and review cross-team pull requests before merging.
:::

```oca-lab
{
  "id": "ghf-l-035-innersource-workflow",
  "type": "branch",
  "title": "Share a workflow while retaining stewardship",
  "prompt": "Use the synthetic five-team workflow case to choose an access boundary and contribution path.",
  "start": "shared-home",
  "nodes": {
    "shared-home": {
      "prompt": "Five internal product groups need a company-specific deployment workflow. The platform team wants discoverability across the enterprise and reviewed contributions from consumers. Where should it live?",
      "choices": [
        {
          "label": "Publish the workflow publicly so every team can find it, leaving the deployment details and access scope unchanged.",
          "verdict": "avoid",
          "outcome": "Company-specific details become internet-visible without a deliberate public release decision.",
          "explain": "Discoverability across an enterprise does not require public visibility."
        },
        {
          "label": "Use an internal repository with a clear README, named maintainers, contribution guidance, and no credentials; grant teams access according to their work.",
          "verdict": "best",
          "outcome": "Teams can discover and propose improvements while company code stays inside the enterprise boundary.",
          "explain": "InnerSource uses open collaboration practices within an explicit visibility and permission boundary.",
          "next": "change-review"
        }
      ]
    },
    "change-review": {
      "prompt": "A consumer team identifies a missing input and opens a pull request. The workflow is used by all five groups. How should maintainers handle the proposal?",
      "choices": [
        {
          "label": "Grant every consumer write access and let teams merge independently to avoid a central review queue.",
          "verdict": "avoid",
          "outcome": "Changes can diverge or affect other teams without a coordinated review.",
          "explain": "Open contribution allows proposals; it does not require unrestricted merge authority."
        },
        {
          "label": "Review compatibility and security impact, test against a representative service, document the versioned change, and announce any breaking behavior.",
          "verdict": "best",
          "outcome": "The contribution can improve the shared component without bypassing its owners or review path.",
          "explain": "Shared use increases the impact of changes, so maintainers own compatibility and release communication."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Making every repository broadly visible.** Check classification first.
- **Treating internal visibility as public visibility.** Confirm the enterprise audience.
- **Allowing reuse without support ownership.** Name maintainers and response expectations.
- **Giving every contributor write access.** Use review and permission boundaries.
:::

:::exam-lens Exam focus
- Explain how InnerSource adapts open collaboration practices within an enterprise.
- Choose repository visibility for the intended audience.
- Recognize documentation and maintainers as reuse requirements.
:::

## Summary

- InnerSource enables reuse and contribution within an enterprise boundary.
- Visibility determines the audience and must fit data sensitivity.
- Documentation, maintainers, and contribution paths support adoption.
- Shared assets need ongoing stewardship.
