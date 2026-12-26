---
id: vault-l-8e
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-8e
title: Compare managed and self-managed Vault
summary: Compare HCP Vault Dedicated with self-managed Vault by control, operational responsibility, and recovery requirements.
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
sources:
- url: https://developer.hashicorp.com/vault/cloud
  title: HCP Vault Dedicated overview | HashiCorp Developer
  checked: '2026-12-12'
  expect:
  - hosted version of Vault Enterprise operated by HashiCorp
  - same CLI, API, and UI to communicate with HCP Vault Dedicated
  - Minor and major versions are upgraded for you automatically
- url: https://developer.hashicorp.com/vault/docs/configuration/storage
  title: Storage | HashiCorp Developer
  checked: '2026-12-12'
  expect:
    - The storage stanza configures the storage backend, which represents the location for the durable storage of Vault's information.
---

:::brief Scenario
A healthcare software company is opening a second region and reviewing its secrets platform. One team proposes HCP Vault Dedicated because the infrastructure group has limited capacity to operate a consensus cluster. Another team needs a hardware security module, a nonstandard storage backend, and a tightly controlled upgrade schedule. The architecture board must compare hosted and self-managed Vault in terms of who runs the service, what control the customer retains, and what recovery obligations remain.
:::

## What you need to know

### Managed describes an operating model

HCP Vault Dedicated is a hosted version of Vault Enterprise operated by HashiCorp. Self-managed Vault means the organization installs and operates Vault in infrastructure it controls, using an edition and license appropriate to its needs. These models expose the same core Vault concepts, including auth methods, policies, secrets engines, tokens, and API operations. The operating model changes who handles parts of deployment and maintenance; it does not remove the need to design identity, authorization, application access, or recovery.

A useful comparison starts with operational responsibility. In a managed service, the provider operates the service components included in that product, while the customer configures its organization, network connectivity, identities, policies, secret engines, clients, and operational procedures that remain customer-owned. In a self-managed deployment, the customer also owns the server lifecycle: infrastructure, supported storage, configuration, upgrades, monitoring, and recovery exercises. Boundaries differ by product and tier, so confirm the current service documentation and contract before assigning a responsibility.

Managed does not mean “no administration.” A hosted cluster still needs approved network paths, administrative identities, least-privilege policies, audit review, secret-engine configuration, and application integration. Operators must decide who can create an admin token, how long credentials are retained, and what actions are recorded. The service reduces some infrastructure work but cannot choose an organization’s authorization model or application behavior.

### Compare control and operations explicitly

HCP Vault Dedicated uses integrated storage and provides a portal-based lifecycle for the cluster. HashiCorp documents automatic upgrades and service-managed features for the hosted offering. Self-managed operators choose and manage a supported storage backend and control their upgrade process. They can select deployment topology and infrastructure controls, but that flexibility carries implementation and operational work. A team that needs a particular backend, network topology, seal integration, or upgrade window should verify that the hosted offering supports it before choosing the service.

The hosted control plane does not make every Vault feature identical across tiers or licensing models. HCP Vault Dedicated is based on Vault Enterprise, and capabilities can vary by tier. Compare a required feature against the current feature matrix. Do not infer a feature is available merely because it exists in Enterprise documentation. For self-managed Vault, capabilities can also depend on edition, license, and version.

| Decision area | HCP Vault Dedicated | Self-managed Vault |
|---|---|---|
| Server operations | HashiCorp operates the hosted service components described for the offering | Customer operates servers and supporting infrastructure |
| Storage | Integrated Storage is used for the hosted cluster | Customer selects and operates a supported backend |
| Upgrade process | The service documents automatic upgrades, subject to its controls | Customer plans and performs upgrades |
| Control over infrastructure | Constrained to the service's supported options and configuration | Customer chooses infrastructure and deployment details |
| Core Vault usage | Vault API, CLI, and UI remain familiar | Same Vault interfaces are available for the chosen version |
| Recovery | Use the service's documented snapshots and replication capabilities | Customer implements, protects, and tests its backup and recovery design |

The table is a decision aid, not a universal service-level promise. Product capabilities, limits, and tier availability can change. Use current official pages for a production decision and validate the required region, networking, integration, recovery objective, and support model.

### Availability and recovery need separate owners

A managed control plane does not automatically satisfy an application’s availability target. The customer still needs to decide how clients resolve the Vault address, authenticate after failures, handle timeouts, rotate credentials, and fail safely. A self-managed cluster also requires a design for storage quorum, node failure, sealing, backups, and restoration. In either model, recovery depends on protecting the necessary data and key material and rehearsing the documented procedure.

HashiCorp’s HCP feature information describes snapshots and restore for HCP Vault Dedicated. Self-managed operators should study the chosen backend’s backup and restore support, as well as Vault’s documented procedures. Replication features may require particular product editions or service tiers. A team should distinguish high availability inside one cluster from disaster recovery across failure domains. These are different capabilities with different RPO and RTO implications; neither should be assumed from the word “managed.”

Key custody is another architecture decision. Self-managed Vault can use its documented seal options and organizational control over infrastructure, subject to the edition and supported integrations. HCP Vault Dedicated configures auto-unseal as part of the service and uses a unique KMS key per cluster according to the overview. The customer should understand the service’s key boundary and recovery process, while avoiding the assumption that access to the cloud account alone grants access to Vault secrets.

### Security responsibilities persist in both models

Vault encrypts its stored data, but the operational model does not replace identity governance. Assign administrative and application access separately. Limit root or admin credentials, use appropriate auth methods for workloads, scope policies to required paths and capabilities, and monitor audit events. A platform provider may operate underlying components, but the customer remains responsible for who can request secrets and where those secrets are used.

Network design also remains important. A hosted cluster needs a secure route from applications and administrators, with access configured according to the service’s network options. A self-managed service needs listener exposure, TLS, firewall policy, service discovery, and cluster communication designed by the operator. Restricting the network does not replace token authorization, and a policy does not repair an unavailable network path. Evaluate both layers.

A migration between models is not just a server move. Review auth mounts, policies, namespaces where applicable, secrets-engine configuration, audit devices, identity integrations, clients, replication needs, and recovery material. Test whether current automation assumes a local filesystem, a particular storage backend, or a manual unseal procedure. Make an inventory before moving production workloads, then verify access and revocation behavior after migration.

### Choose against concrete requirements

A small team that needs a standard hosted Vault Enterprise cluster may value a provider-operated service and automatic lifecycle features. A regulated platform with specific infrastructure, storage, key custody, or change-window requirements may need self-managed deployment, if its operators can meet the support and recovery obligations. Neither model is inherently more secure in every context. Security depends on the actual controls, skills, configuration, and evidence.

Before approval, list non-negotiable requirements and map each to a documented capability and owner. Include the service edition or tier, region, network path, audit retention, backup restore test, upgrade process, seal recovery, and application behavior. If a capability is unclear or not documented for the selected tier, treat it as unresolved rather than assuming parity. This makes the decision reviewable and gives the operations team a concrete acceptance checklist.

## How it works in practice

Suppose the healthcare company requires a private application route, a defined quarterly change window, regional recovery, and a hardware-backed key-management integration. The architect first records each requirement with its owner and evidence source. For HCP Vault Dedicated, the team checks the documented regions and network options, supported tier, upgrade controls, replication and snapshot features, and key-management boundaries. For self-managed Vault, it records the chosen infrastructure, supported storage configuration, seal integration, patch procedure, monitoring, and restore exercise.

A simple decision record might look like this:

```text
Requirement: private route from production applications
HCP evidence: selected service network configuration supports the approved route
Self-managed evidence: listener, DNS, firewall, and cluster addresses are tested

Requirement: quarterly change window
HCP evidence: verify current upgrade controls and documented exceptions
Self-managed evidence: operator owns version selection and rollout plan

Requirement: regional recovery
HCP evidence: verify selected tier and documented DR capability
Self-managed evidence: verify license, replication design, and failover rehearsal

Requirement: hardware-backed key integration
HCP evidence: confirm service support and customer-visible key boundary
Self-managed evidence: validate supported seal integration and recovery custody
```

This record does not assert that every option is available. It states what the team must verify for its selected offering. The owner should link the exact current HashiCorp service page, tier matrix, deployment guide, and internal test record. Next, run a non-production proof: provision the approved network path, configure a representative auth method and policy, write a test secret, verify audit visibility, exercise the documented failover or restore procedure, and confirm the application handles a temporary Vault error. Do not use production credentials or data in this exercise.

Finally, assign operating tasks in a responsibility matrix. Name who approves policy changes, rotates administrative credentials, reviews audit logs, handles provider notices, schedules self-managed upgrades if applicable, and tests restores. A managed service can shift infrastructure tasks to the provider while leaving meaningful security and application duties with the customer. A self-managed service keeps more controls local while requiring more specialist time. The selection is complete only when the team can operate the chosen model through ordinary changes and a recovery event.

### Worked diagnostic: a model comparison has an unresolved control requirement

An architecture review favors a managed service for reduced infrastructure work, but the requirement list includes a specific change window, regional recovery, and a customer-visible key boundary. The selected tier's service material has not yet been checked for those capabilities. A self-managed proposal lists an external seal integration but has no named operator for restore testing or patching. Neither proposal has enough evidence for approval. Assign an owner to verify each requirement against current service or deployment documentation, then record the operational procedure and test evidence. Compare customer and provider responsibilities explicitly. Do not infer that a managed service supports every control, or that self-management automatically gives a team a tested recovery process.

:::predict The managed proposal has not verified the required tier features, while the self-managed proposal names a seal integration but no owner for patching or restore tests. What should happen before selection?
Keep both proposals unresolved until each requirement has documented capability evidence and an accountable operator. Verify the managed tier's documented controls and assign self-managed lifecycle and recovery owners, then test the relevant paths. Hosting preference alone does not establish support or operational readiness.
:::

:::warning Common pitfalls
- Equating managed with zero customer responsibility. Identity, policies, secret engines, network access, and application integration still need owners.
- Assuming HCP and self-managed feature lists are identical. Verify the chosen tier, edition, version, and current service documentation.
- Treating flexibility as free. A custom self-managed topology increases the customer’s testing, patching, monitoring, and recovery work.
- Assuming automatic upgrades follow an organization’s preferred maintenance window. Confirm the service’s documented controls and process.
- Confusing availability with disaster recovery. Identify the failure domain, replication mode, restore path, and recovery objective separately.
- Selecting a model before checking key custody or storage requirements. Record those requirements and confirm supported options first.
:::

:::exam-lens Exam focus
- Explain that HCP Vault Dedicated is hosted Vault Enterprise operated by HashiCorp, while self-managed operators own their deployment lifecycle.
- Compare service-managed upgrades and integrated storage with customer-controlled upgrades and backend selection.
- Recognize that feature availability can depend on service tier, edition, version, and license.
- Keep customer duties visible in either model, especially identity, policy, networking, audit, and application integration.
- Compare recovery, key custody, and infrastructure control against concrete requirements instead of assuming one model is always superior.
:::

## Summary

- Managed and self-managed Vault share core Vault interfaces and concepts, but assign infrastructure tasks differently.
- HCP Vault Dedicated is a hosted Vault Enterprise service operated by HashiCorp.
- The hosted service documents integrated storage and automatic upgrades; self-managed operators select storage and control upgrades.
- Product tier and edition affect feature availability, so verify current official documentation.
- Both models require customer decisions about identity, policies, network access, audit, and application behavior.
- Availability, disaster recovery, key custody, and restore procedures must be evaluated and tested explicitly.
