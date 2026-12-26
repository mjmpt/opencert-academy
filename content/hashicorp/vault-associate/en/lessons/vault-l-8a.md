---
id: vault-l-8a
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-8a
title: Choose a managed or self-managed cluster strategy
summary: Compare hosted and self-managed Vault responsibilities, HA goals, and operational
  constraints.
sources:
- url: https://developer.hashicorp.com/vault/cloud
  title: HCP Vault Dedicated overview | HashiCorp Developer
  checked: '2026-12-12'
  expect:
  - HCP Vault Dedicated is a hosted version of Vault Enterprise operated by Hashicorp
    on your behalf
  - fully managed upgrades, and backups
  - Customers are responsible for configuring and operating Vault within their environment
- url: https://developer.hashicorp.com/vault/docs/concepts/ha
  title: High Availability | HashiCorp Developer
  checked: '2026-12-12'
  expect:
    - The successful server node then becomes the active node; all other nodes become standby nodes.
origin: ai-draft
lang: en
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
A national retailer is selecting Vault for a new secrets program. The infrastructure group can run Linux services and already operates production databases, but it has a small on-call rotation. The security team wants a managed service if it leaves control of authentication, policies, and identity with the retailer. The architecture review compares a self-managed Vault cluster with HCP Vault Dedicated and needs to decide who owns each operational task.
:::

## What you need to know

### Cluster strategy starts with responsibilities

A self-managed cluster gives the organization responsibility for the Vault server lifecycle and the infrastructure around it. The team plans capacity, chooses and configures storage, deploys nodes, protects network paths, manages upgrades, monitors health, maintains backups, and rehearses recovery. It also owns Vault configuration and access design. This can fit organizations with strict infrastructure requirements, specialist operators, or dependencies that need a tightly controlled deployment model. The same choice creates an ongoing operational commitment. A cluster is not finished when the initial nodes become healthy.

HCP Vault Dedicated is a hosted version of Vault Enterprise operated by HashiCorp. Its documented benefits include push-button deployment, fully managed upgrades, and backups. This reduces some infrastructure operations, but does not outsource the customer’s Vault security design. Customers remain responsible for configuring and operating Vault within their environment, including Vault configuration, authentication and access policies, and identity management. A managed service can therefore reduce platform work without deciding which application identities should read which secret paths.

The decision should name the work that remains with the customer and the work the service operator performs. “Managed” does not mean “no architecture.” Application onboarding, network connectivity, identity integration, policy review, secret rotation behavior, audit requirements, and recovery responsibilities still require owners. Confirm the current service responsibilities and available features on the official service documentation before committing to a design or contract.

### High availability is a cluster behavior, not a hosting label

Vault high availability allows multiple server nodes to participate in a deployment, with a node holding the active lock and serving as the active node. Other nodes can take the active role when conditions permit. A load balancer or client behavior must direct requests appropriately. An HA design addresses continuity when a server node fails, but it does not by itself protect against a bad policy, compromised identity, incorrect secret value, or a regional outage that affects the whole deployment.

Storage is part of the cluster strategy because HA depends on how nodes coordinate and access persistent data. Integrated storage uses Raft to replicate persistent data among nodes. Other supported storage backends have their own HA and operational trade-offs. Do not select node count in isolation from the storage architecture, network latency, quorum needs, and failure domains. For managed service selection, compare the service’s documented cluster and recovery model rather than assuming it is identical to a self-managed topology.

A single server can be suitable for a lab or a small development environment, but it is a single point of failure for service availability. Production planning should state the tolerated outage, maintenance approach, recovery objective, and who is on call. For a self-managed design, test node failure and storage recovery. For a hosted service, learn the provider’s maintenance, backup, support, and recovery responsibilities and keep customer runbooks for application validation.

### Fit the strategy to constraints

Compare organizational constraints rather than choosing by general preference. A team with a mature platform group may value direct control over infrastructure, storage, and change windows. A team with limited server operations capacity may value provider-managed deployment and upgrades. A regulatory requirement may constrain where data can reside or which party may administer systems. A network topology may make one deployment model easier to connect securely to applications. Each constraint needs an evidence-based answer from current product documentation and organizational policy.

The cost of operating Vault includes more than the server process. A self-managed service needs people who can patch and monitor it, protect and restore storage, control unseal access, and respond to outages. A hosted service shifts some operational tasks but still needs service configuration, identity, network integration, and application support. The relevant comparison is total responsibility and service outcome, not only infrastructure invoices.

| Decision factor | Self-managed Vault | HCP Vault Dedicated |
|---|---|---|
| Server deployment and lifecycle | Customer plans and operates nodes and upgrades | Hosted service includes managed deployment and upgrades as documented |
| Vault policies and identity | Customer designs and operates them | Customer still configures policies, authentication, and identity management |
| Storage and recovery | Customer selects, protects, and tests the design | Confirm the hosted service’s documented backup and recovery responsibilities |
| Infrastructure control | Direct control over deployment environment | Provider operates the hosted Vault service within the service model |
| Best fit signal | Staff and requirements justify direct operational ownership | Reduced platform overhead is valuable and service constraints fit |

### Treat failure domains explicitly

High availability is useful only when the design spans the failures it claims to handle. If every node, network route, and storage dependency shares one failure domain, a node count alone gives misleading comfort. For self-managed Vault, map server nodes, storage quorum, listener routes, backup location, and the operations team’s access. For a hosted offering, consult its published service architecture and status information rather than inferring topology from the word “cluster.”

Recovery planning also needs a separate owner. Backups protect a recovery point, while unseal or external key access makes encrypted state usable. The customer needs procedures for restoring application connectivity and validating policies after a provider or self-managed recovery. Document what the service provider handles, what the customer initiates, and which actions are available during an incident. This avoids an outage where each team assumes the other owns the next step.

## How it works in practice

For the retailer’s architecture review, write a responsibility matrix before selecting an option. On the self-managed side, assign owners for server deployment, storage, patching, monitoring, unseal access, backups, restore tests, and after-hours response. On the hosted side, record the provider’s published deployment, upgrade, and backup tasks, then assign customer owners for Vault configuration, authentication methods, policies, identity lifecycle, application connectivity, and app-level recovery checks.

Next, define measurable requirements: the maximum acceptable outage during a node failure, the recovery point the business can tolerate, where clients run, what identity systems they use, and which data residency or administrative controls apply. Compare those requirements with current vendor service documentation and with the team’s operational capacity. If an unknown service detail affects the decision, mark it for written confirmation instead of treating an assumption as a product capability.

For a self-managed proof of concept, use non-production secrets. Verify that the selected storage mode supports the required cluster behavior, that the nodes can communicate over the documented listener paths, that failover can be observed, and that backup restoration works with the configured seal process. For a hosted proof of concept, validate the documented connection method, authentication integration, policy boundaries, and support workflow. In both cases, test a representative application read using a least-privilege identity and test the team’s incident escalation path.

Finally, record the choice as an operating model. A design review should say who patches the server, who can approve a policy change, who handles a failed application login, and who declares service recovery. Revisit the decision if workload geography, staff coverage, compliance obligations, or the provider’s documented responsibilities change. The operational owner is part of the cluster strategy, not an administrative detail to fill in later.

### Worked diagnostic: service ownership does not settle client readiness

A team compares a managed Vault Dedicated deployment with a self-managed cluster. The managed service dashboard reports healthy, but an application still cannot connect from its private network. The dashboard is evidence about the service's reported state, not proof that the application's route, DNS, TLS trust, identity, or policy path is correct. Identify which operational responsibilities belong to the service provider and which remain with the customer for the selected deployment. Then trace the client request from its runtime to the Vault endpoint using non-secret connection evidence, and check the intended auth method and policy separately. A self-managed design adds responsibility for server infrastructure and operational lifecycle; it does not remove client integration work. Compare the documented service boundaries and the actual workload path before attributing the incident to either hosting model.

:::predict The managed Vault service reports healthy, while one workload's connection check fails and another client can connect. What should be established before changing the hosting design?
Compare the failing workload's DNS, network route, TLS trust, auth configuration, and policy path with the working client, while confirming the provider/customer responsibility boundary. A healthy service indicator does not establish that this client's path is ready. Change the hosting choice only if the evidence points to a requirement the current model cannot meet.
:::


:::warning Common pitfalls
- **Treating a hosted service as a finished security design.** Customers still own configuration, policies, authentication, and identity management. Assign those owners explicitly.
- **Assuming HA means disaster recovery.** HA addresses node availability under its design assumptions. Backups, recovery, and failure domains need separate plans.
- **Choosing self-managed because it offers more control without staffing the work.** Control creates patching, monitoring, storage, and on-call duties. Confirm capacity.
- **Inferring provider topology from a product name.** Use current service documentation for supported deployment and recovery details.
- **Counting nodes without considering storage.** HA behavior depends on storage coordination and network design. Evaluate the complete architecture.
- **Leaving application validation to the provider.** The customer must verify identity, policy, and application behavior after service recovery.
:::

:::exam-lens Exam focus
- Compare the operational responsibilities in managed and self-managed deployments.
- Identify customer responsibilities that remain with a hosted Vault service.
- Explain what HA addresses and why it is not the same as backup or disaster recovery.
- Choose a cluster model based on operational capacity, control needs, connectivity, and failure requirements.
- Evaluate storage and recovery as part of cluster design rather than counting servers alone.
:::

## Summary

- Deployment strategy is a choice about operational responsibility as well as infrastructure.
- HCP Vault Dedicated is hosted and operated by HashiCorp, while customers retain Vault configuration and access design.
- HA supports continuity across server-node failures within its architecture; it does not replace backup or recovery planning.
- Storage, network paths, failure domains, and on-call capability shape the cluster design.
- Verify service responsibilities from current official documentation and assign customer owners for application readiness.
