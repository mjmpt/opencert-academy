---
id: cisa-l-5A8
exam: cisa
exam_version: "exam content outline effective 2024-08-01"
lang: en
objective_ids: [cisa-5A8]
title: "Audit cloud and virtualized environments"
summary: "A team assumes its cloud provider secures the hosted platform, but public storage access and unreviewed administrator roles expose customer files beyond the intended service boundary."
sources:
  - url: https://www.isaca.org/credentialing/cisa/cisa-exam-content-outline
    title: "CISA Exam Content Outline"
    checked: 2026-12-31
    expect: ["Cloud and Virtualized Environments"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "Security and Privacy Controls for Information Systems and Organizations"
    checked: 2026-12-31
    expect: ["System and Services Acquisition", "Access Control"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Operating scenario
A team assumes its cloud provider secures the hosted platform. Public storage access and unreviewed administrator roles expose customer files beyond the intended service boundary. The contract points to provider controls, while the application team believes configuration is the provider's responsibility.
:::

## Establish the service and responsibility boundary

Cloud and virtualized environments change how infrastructure is provisioned, operated, and shared. The auditor should identify the service model, deployment arrangement, assets, data, identities, interfaces, and operating responsibilities. Labels such as public cloud or private cloud do not by themselves establish which party performs a control.

Document the shared responsibility model for the specific service. Determine who manages physical facilities, hypervisors, operating systems, networks, identity, application code, data, configuration, and incident response. Responsibility can differ across infrastructure, platform, and software services, and between provider offerings. Contract language and provider documentation should be compared with the organization's actual architecture.

In the scenario, storage access and administrator roles may be customer-configured even when the provider operates the platform. Confirm this by tracing the service configuration and contract. Do not assume that a provider assurance report covers the customer's identity, data classification, or access policies.

## Review governance and architecture

Maintain an inventory of cloud accounts, subscriptions, tenants, regions, projects, virtual machines, containers, managed services, storage, and network connections as relevant. Assign business and technical owners. Compare central records with provider consoles, billing data, infrastructure-as-code repositories, and network observations. Unknown or abandoned resources can remain exposed and incur cost.

Review how new services and changes are approved. Templates and infrastructure-as-code can improve consistency, but require controlled source, review, testing, deployment rights, and drift detection. Compare intended configuration with deployed state. Emergency console changes may create untracked divergence from approved templates.

Assess network and trust boundaries. Examine public endpoints, ingress and egress rules, private connectivity, administrative access, workload separation, and shared services. Virtual networks and containers can create logical isolation, but the auditor should verify enforcement and cross-tenant assumptions. Check whether management interfaces are reachable only through approved paths.

## Evaluate identity, data, and workload controls

Cloud identities can grant broad access across resources. Review administrative roles, group membership, service identities, federated access, and privileged actions. Determine whether access is approved, least-privileged, monitored, and removed promptly. Compare the identity provider's records with permissions assigned in cloud platforms and applications.

Data protection includes classification, location, access, encryption, key governance, backup, retention, and deletion. Trace sample information from creation through storage and sharing. Confirm that public access is intentional and approved, and that alerts detect unexpected exposure. Evaluate whether logs can show who changed access and when.

Virtual machines, containers, and managed workloads need secure images, patching, configuration, vulnerability handling, and runtime monitoring. Review how base images are created, scanned, approved, and refreshed. Determine how secrets are stored and whether workloads have unnecessary privileges. A short-lived container can still access valuable data or execute malicious code.

## Examine monitoring and resilience

Cloud monitoring should include control-plane events, resource configuration, workload behavior, identity activity, and service outcomes as risk requires. Review log coverage, retention, access, alert thresholds, response ownership, and integration with incident management. Provider-native records may be useful, but the organization needs evidence access and retention appropriate to its needs.

Assess how incident response works across the customer and provider boundary. Contracts or operating procedures should clarify notifications, evidence access, containment authority, and communication. Test whether teams can identify the affected account or region and determine which party can take action. Provider status pages alone may not answer whether a specific customer workload is compromised.

Review backup and recovery across regions and providers where relevant. Replication, snapshots, and provider durability claims do not replace restore validation. Determine whether recovery credentials, network paths, capacity, and application dependencies are available if the primary account or control plane is affected. Check portability and exit arrangements for material services.

| Cloud assurance area | Evidence | Audit question |
| --- | --- | --- |
| Responsibility | Contract, service model, control matrix | Who configures and operates each safeguard? |
| Inventory | Provider records and owner register | Are unknown and dormant resources detected? |
| Identity | Roles, approvals, access logs | Can privileged changes be attributed and reviewed? |
| Configuration | Templates and deployed state | Are public exposure and drift detected? |
| Resilience | Restore evidence and exit plan | Can the organization recover outside normal operations? |

## Test the exposed storage case

Identify the storage resource, data classification, public access setting, access history, and owner. Determine whether the exposure resulted from a default, change, inherited role, or misunderstanding of responsibility. Review the timeline of configuration and any alerts. Establish whether the provider or customer had the ability and duty to change the relevant setting.

Sample comparable storage resources to determine whether the issue is isolated. Compare policy with deployed configuration and verify that exceptions are current. Evaluate whether data was accessed, but distinguish confirmed access from exposure without evidence of access. Preserve relevant records according to incident procedures.

A strong audit conclusion explains the responsibility gap, the configuration weakness, and the risk to customer information. Recommendations may clarify ownership, enforce approved templates, detect public exposure, review administrator privileges, and test response. Follow-up should verify the actual provider configuration and monitoring evidence.

## Reconcile identity and configuration evidence

Select a high-privilege cloud identity and trace its owner, source, permissions, approval, recent activity, and review. Compare provider role assignments with the organization's directory group and access workflow. Check whether temporary grants expire as intended and whether emergency changes are visible to the security team. A role label can hide permissions inherited through nested groups or policies, so evaluate effective access.

For infrastructure templates, compare repository versions with a sample of deployed resources. Review drift alerts and exceptions. Determine whether teams remediate drift, update the template, or accept a documented variance. If an emergency console change was necessary, verify that it received a retrospective review and that future deployments will not silently undo an essential fix.

## Review tenant isolation and account recovery

Determine whether administrative boundaries separate development, test, and production resources and whether a compromised workload could access unrelated projects. Review cross-account roles, shared images, deployment pipelines, and management networks. Test representative restrictions with approved evidence. For a provider-managed service, establish which isolation claims can be verified and what independent assurance is available.

Examine how the organization recovers a cloud account after administrator compromise. Account recovery may depend on email, identity federation, billing contacts, or provider support. Confirm that emergency contacts are current, protected, and known to responders. Exercise the path without changing production so teams can establish authority and provider communication under pressure.

:::exam-lens Test configured controls across the service boundary
Evaluate responsibility, inventory, identity, data, workload, monitoring, and recovery. Provider assurance and customer configuration must be considered together for the specific cloud service.
:::
