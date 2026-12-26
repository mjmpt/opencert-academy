---
id: ghadmin-l-013
exam: github-admin
exam_version: GH-100 skills measured as of July 2026
objective_ids:
- gha-2.5
lang: en
title: Compare Enterprise Cloud deployment patterns and Enterprise Server
summary: Choose between GitHub Enterprise Cloud hosting patterns and GitHub Enterprise Server by matching data,
  network, identity, and operational requirements.
origin: ai-draft
sources:
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/overview/about-github-for-enterprises
  title: About GitHub for enterprises
  checked: '2026-12-13'
  expect:
  - Your repositories and other resources are hosted by GitHub
- url: https://docs.github.com/en/enterprise-cloud@latest/admin/overview/about-github-enterprise-cloud
  title: About GitHub Enterprise Cloud
  checked: '2026-12-13'
  expect:
  - a central point for managing multiple organizations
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
A medical analytics company has acquired two smaller engineering groups. One group requires GitHub to run in its own data center because its build network must reach hardware that cannot be exposed externally. The other group wants managed service operations and access to current GitHub features. The platform director asks you to compare Enterprise Cloud patterns and Enterprise Server before assigning repositories.
:::

## What you need to know

### Cloud and Server describe different operating responsibilities

GitHub Enterprise Cloud is hosted by GitHub. GitHub operates the service infrastructure and deploys service updates. Enterprise administrators still configure identities, organizations, policies, repositories, and integrations. Choosing Cloud transfers platform operation to GitHub, but it does not transfer governance decisions. An organization must still define owners, access reviews, recovery needs, and how integrations receive credentials.

GitHub Enterprise Server is an instance that the customer runs on premises or on a supported public cloud service. The customer owns the infrastructure and the operational work around upgrades, capacity, backups, networking, availability, and maintenance windows. Account creation and authentication can use built-in or external systems. GitHub Connect can link selected capabilities that rely on GitHub.com, but Server remains a separately operated deployment.

### Cloud has two important hosting patterns

For Enterprise Cloud, an enterprise can use GitHub.com or a dedicated subdomain on GHE.com for data residency. These patterns are both Cloud. A GHE.com deployment is not an Enterprise Server instance that the customer patches. A residency requirement should be checked against the supported locations and the organization’s legal scope. It does not automatically mean that every integration or external system stores data in that same location.

An enterprise can use personal accounts or Enterprise Managed Users. In the managed-user model, an external identity system provisions users. That choice affects account ownership and collaboration with repositories outside the enterprise. It should be decided with identity and developer teams before migration, because users may need to change how they access work and how they contribute to public projects.

### Multiple organizations and mixed deployment

Enterprise Cloud provides a central enterprise account for administration across organizations. Enterprise provides access to Cloud and Server, and a company may use one or both. An organization can therefore place ordinary repositories in Cloud while keeping a workload in Server for a documented network or control requirement. This is a deployment decision, not a way to make Server inherit all Cloud administration policies automatically. Most administration settings are managed separately for each enterprise account.

A mixed pattern adds operational boundaries. Teams need a clear source of truth for users, repository ownership, audit retention, network routes, and incident escalation. A developer moving between deployments may encounter separate authentication paths and policy sets. Integrations also need explicit design: a Cloud-hosted workflow cannot be assumed to reach an internal Server service without suitable connectivity and controls.

### Choose against requirements, not labels

Start with the requirement that cannot be met, then identify the least complex deployment that meets it. If the requirement is reduced platform maintenance and access to the latest features, Cloud is a natural candidate. If the requirement is control of the GitHub instance’s infrastructure and maintenance schedule, Server may fit, provided the company can staff its operations. If a data-location requirement is the main concern, evaluate the Cloud residency option before concluding that self-hosting is necessary.

| Decision factor | Enterprise Cloud | Enterprise Server |
|---|---|---|
| Service hosting | GitHub hosts repositories and service resources | Customer runs the instance on premises or public cloud |
| Platform updates | GitHub provides current features and bug fixes | Customer plans and performs instance operations |
| Data location choice | GitHub.com or supported GHE.com residency option | Customer selects the infrastructure location |
| Identity | Personal accounts or Enterprise Managed Users | Built-in or external authentication |
| Administration | Enterprise account plus organization settings | Instance administration plus enterprise account functions where used |

## How it works in practice

The director gives you three requirements: the acquired team needs a service reachable only from its private build network; the main engineering group has no residency constraint; and the operations team can support only one customer-managed GitHub instance. Record the requirements before proposing architecture.

1. Confirm whether the private service can be reached through a controlled integration from Cloud. Do not equate private connectivity with a mandatory Server deployment until network and application owners validate the path.
2. Evaluate Cloud on GitHub.com for the main group. It minimizes customer responsibility for GitHub instance maintenance while retaining enterprise-level organization governance.
3. If regional data location is required, evaluate the available GHE.com residency deployment and its scope with compliance. Do not call it Server.
4. If the private-network requirement cannot be satisfied from Cloud, compare operating one Server instance for that group with the cost and support burden of a mixed deployment.
5. Document which enterprise account owns each organization, where policies are configured, how users authenticate, and which team responds to an outage.
6. Pilot the selected pattern with a noncritical repository. Test identity lifecycle, repository access, audit collection, backups or recovery responsibilities, and integrations before moving production repositories.

For this case, the defensible recommendation is Cloud for the main engineering group and a narrowly scoped Server deployment only if the network requirement is validated and cannot be met safely through Cloud integrations. The fact that both deployment options are included does not remove the need to operate Server or make policies identical. If the company cannot staff Server operations, escalate the network design rather than silently accepting an unsupported operational burden.

### Migration and continuity checks

A deployment choice also changes migration planning. Before transferring repositories, list integrations, external collaborators, package locations, and automation dependencies. Decide how users will find the authoritative repository during a transition and how long old URLs or mirrors remain available. A migration rehearsal should include a representative repository with protected branches, release artifacts, and an integration that exercises the private network path. Measure the operational work required for the selected pattern rather than relying on a diagram alone.

For Server, assign ownership for upgrades, backup verification, monitoring, and recovery exercises. These tasks continue after the initial installation. For Cloud, assign owners for enterprise settings, identity connections, and support escalation. Both deployment options need an incident plan, but the platform responsibilities differ. Write those responsibilities into the service catalog so application teams know who can respond when a workflow, login, or repository becomes unavailable.

### Evidence review: a residency request and a private build dependency

An acquired team asks to move its repositories to Enterprise Server because one build process reaches an internal package service. The main engineering organization has no data residency requirement. Operations has documented capacity for one customer managed instance, and the security review confirms that the package service is the only dependency cited as unreachable from the current Cloud workflow. The request names a real integration problem, but it does not yet show that the entire GitHub service must be self hosted.

The architecture group evaluates competing explanations. Perhaps the workload must remain within the private network, making a customer operated Server deployment appropriate. Perhaps a controlled network path or integration design can give the Cloud workflow access to the package service without relocating repositories. A separate possibility is that the stated reason is actually a data location requirement. Those questions require distinct evidence. The team asks the package service owner for its access boundary and approved connectivity options, and asks the requester to identify any data residency rule and the specific data it covers.

The current facts favor a Cloud fit for the main engineering group because it has no stated residency constraint and operations cannot support more than one customer managed instance. They do not settle the acquired team’s private dependency. The team tests the approved connectivity design in a non production context and checks that identity, secrets, and repository access remain governed. If that path is not supported or fails the security requirement, the architecture record can justify a narrower Server deployment and its operational burden. If it works, moving all repositories to Server would add infrastructure duties without answering a broader requirement.

The decision record names the unresolved condition, evidence owner, deployment boundary, and review date. It does not equate GHE.com residency with Server, and it does not assume that one deployment automatically shares every administration setting with another. This keeps the architecture tied to tested constraints rather than labels or preferences.

:::predict ghadmin-l-013-predict Which fact must the team establish before deciding whether the acquired team requires Enterprise Server?
Establish whether the internal package dependency can be reached through an approved, tested Cloud integration. The evidence says this dependency is the only stated blocker, while the broader organization has no residency requirement and limited Server operations capacity. If the connectivity design fails the security requirement, document why that workload needs Server.
:::

:::warning Common pitfalls
- **Treating GHE.com as Server.** GHE.com is a Cloud residency pattern. Identify who operates the service before selecting it.
- **Assuming Cloud removes administration.** GitHub runs the service, while enterprise owners still govern identities, policies, and repository access.
- **Choosing Server from a vague data-location concern.** Confirm the exact data residency requirement and compare supported Cloud residency first.
- **Assuming mixed deployments share every setting.** Plan separate administration and policy ownership for each enterprise account.
- **Ignoring identity consequences.** Decide whether users retain personal accounts or are provisioned as managed users before migration.
:::

:::exam-lens Exam focus
- Compare who hosts and operates Cloud and Server.
- Distinguish GitHub.com and GHE.com Cloud patterns from customer-run Server.
- Select a deployment using requirements for residency, network reachability, and operations capacity.
- Recognize that mixed use adds separate administration and integration work.
:::

## Summary

- Cloud is hosted and updated by GitHub; Server is operated by the customer.
- Enterprise Cloud can use GitHub.com or a supported GHE.com residency domain.
- Enterprise Managed Users use an external system to provision accounts.
- Enterprise customers can use Cloud, Server, or both, with separate administration considerations.
- Verify requirements and operational ownership before moving repositories.
