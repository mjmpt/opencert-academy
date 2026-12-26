---
id: sx-l-2.5
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-2.5]
lang: en
title: "Enterprise cloud security architecture and multi-cloud governance"
summary: "Apply the shared responsibility model, service model boundaries, cloud landing zones, and multi-cloud governance controls to keep enterprise environments auditable and resilient."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/145/final
    title: "NIST SP 800-145, The NIST Definition of Cloud Computing"
    checked: 2026-12-22
    expect: ["The NIST Definition of Cloud Computing"]
  - url: https://learn.microsoft.com/en-us/azure/security/fundamentals/shared-responsibility
    title: "Microsoft Learn, Shared responsibility in the cloud"
    checked: 2026-12-22
    expect: ["Shared responsibility in the cloud"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/welcome.html
    title: "AWS Well-Architected Framework, Security Pillar"
    checked: 2026-12-22
    expect: ["Security Pillar"]
  - url: https://cloud.google.com/architecture/framework/security
    title: "Google Cloud Architecture Framework, Security"
    checked: 2026-12-22
    expect: ["Security"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A manufacturing enterprise operates payroll in a SaaS suite, analytics in one public cloud provider, and customer-facing APIs in another. After an acquisition, a newly absorbed subsidiary connects a third cloud account straight to the corporate directory without baseline logging or egress controls. During an internal audit, the compliance team cannot confirm who owns encryption keys, which accounts permit public storage, or how incidents are escalated across providers. The security architect must define a unified cloud security architecture that clarifies provider duties, enforces guardrails across accounts, and scales without slowing delivery teams.
:::

## What you need to know

### Service models and the shared responsibility model

NIST SP 800-145 defines three core service models: Infrastructure as a Service (IaaS), Platform as a Service (PaaS), and Software as a Service (SaaS). It also defines four deployment models: public, private, community, and hybrid cloud. Each combination shifts operational control between the cloud service provider (CSP) and the customer. Security ownership follows control, though accountability for organizational data and regulatory compliance always remains with the customer.

In every model, the CSP secures the physical facilities, host hardware, and underlying virtualization infrastructure. In IaaS, you configure and maintain the guest operating system, network controls, patching, runtime libraries, application code, identities, and data. In PaaS, the provider manages the operating system and runtime maintenance, while you own application configuration, identity bindings, API exposure, and data protection. In SaaS, the provider operates the application and infrastructure, while you manage tenant settings, user lifecycle, conditional access, integrations, and data classification.

Ambiguity creates gaps during audits and outages. For example, a team using a managed database (PaaS) often assumes encryption at rest includes customer-managed key rotation and column-level access controls. It usually does not unless you explicitly enable and configure them. Record a responsibility matrix per workload before production launch, and include third-party managed service providers when they hold administrative access.

### Landing zones and account hierarchy

A landing zone is a pre-configured, multi-account or multi-subscription baseline that establishes identity, logging, networking, and policy guardrails before application teams deploy workloads. Separating environments into distinct accounts, subscriptions, or projects limits the blast radius of a misconfiguration or compromised credential. It also simplifies cost attribution, quota management, and regulatory scoping.

Typical enterprise landing zones group resources into structured organizational units or folders:

- Management or root account: reserved strictly for organizational billing, root identity protection, and top-level policy governance. Application workloads never run here.
- Security and audit accounts: centralize immutable log storage, alert routing, and read-only compliance inspection. Separating log storage from workload accounts prevents workload administrators from altering or deleting their own audit trails.
- Shared services and network hub: host centralized DNS forwarding, egress inspection, private connectivity, and transit routing so spoke workloads avoid inconsistent perimeter rules.
- Workload accounts: isolated by environment (development, staging, production) and data sensitivity (for example, regulated payment data versus internal reporting).

Apply preventive guardrails at the hierarchy level using organization policies, service control policies (SCPs), or Azure Policy assignments. Preventive controls block prohibited actions before a resource exists, such as creating public object storage or disabling centralized audit logging. Pair them with detective controls that monitor configuration drift and alert security operations when an approved exception expires.

### Multi-cloud governance and control normalization

Multi-cloud architectures address acquisition realities, vendor-specific strengths, or resilience requirements, yet they multiply operational complexity. Native tools differ in naming, policy syntax, and log schemas. A rule that blocks public inbound SSH in one provider does not automatically protect a project in another.

Governance starts with provider-neutral control objectives mapped to native implementations. For instance, an enterprise objective requiring encrypted data at rest with approved key rotation maps to specific key management services, default encryption settings, and policy checks in each cloud. Normalize identity by federating all cloud consoles and APIs to one authoritative enterprise identity provider rather than maintaining local cloud user directories.

Network architecture also benefits from consistent patterns. Avoid overlapping private IPv4 address spaces across providers and on-premises sites. Use private service endpoints or dedicated interconnects for sensitive east-west and hybrid traffic so internal data flows avoid the public internet. Centralize telemetry collection into a single security analytics pipeline using a normalized schema so analysts can correlate events across providers during an investigation.

### Shared responsibility and governance comparison

| Dimension | IaaS | PaaS | SaaS | Multi-cloud governance focus |
|---|---|---|---|---|
| Physical and host security | CSP | CSP | CSP | Verify vendor attestations and regional commitments |
| Guest OS and patching | Customer | CSP | CSP | Standardize golden images and patch SLAs for IaaS |
| Network segmentation | Customer | Shared | CSP (tenant controls) | Enforce hub-and-spoke baselines and private endpoints |
| Identity and access | Customer | Customer | Customer | Federate all providers to one enterprise IdP |
| Data classification and keys | Customer | Customer | Customer | Define key ownership, rotation, and export procedures |
| Configuration auditing | Customer | Customer | Customer | Normalize policy checks into central compliance reports |

### Data residency, sovereignty, and exit planning

Cloud governance must account for legal boundaries alongside technical controls. Data residency defines where data is stored and processed geographically. Data sovereignty goes further by determining which jurisdiction's laws govern access to that data, including metadata, backups, and support access logs. Configure region restrictions at the organizational policy level so teams cannot accidentally replicate backups or analytics snapshots into unapproved jurisdictions.

Vendor lock-in and exit readiness belong in architecture reviews. Favor open data formats, portable container or API interfaces, and documented cryptographic key export or re-encryption procedures. Verify how audit logs, identity records, and object archives will be exported before committing critical business processes to a single provider.

## How it works in practice

During the acquisition integration, the cloud architecture team establishes preventive guardrails in the new subsidiary's AWS organization before migrating workloads. First, they draft a service control policy that denies disabling audit logging, blocks leaving the organization, and restricts resource deployment to two approved regions.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyDisablingAuditTrail",
      "Effect": "Deny",
      "Action": [
        "cloudtrail:StopLogging",
        "cloudtrail:DeleteTrail",
        "cloudtrail:UpdateTrail"
      ],
      "Resource": "*"
    },
    {
      "Sid": "RestrictApprovedRegions",
      "Effect": "Deny",
      "NotAction": [
        "iam:*",
        "sts:*",
        "organizations:*",
        "support:*"
      ],
      "Resource": "*",
      "Condition": {
        "StringNotEquals": {
          "aws:RequestedRegion": [
            "eu-central-1",
            "eu-west-1"
          ]
        }
      }
    }
  ]
}
```

Next, they validate the account baseline and check organization-wide policy attachments with read-only CLI commands during the change window:

```sh
aws organizations list-accounts \
  --query "Accounts[].{Id:Id,Name:Name,Status:Status}" \
  --output table

aws organizations list-policies \
  --filter SERVICE_CONTROL_POLICY \
  --query "Policies[].{Id:Id,Name:Name,AwsManaged:AwsManaged}"

aws cloudtrail describe-trails \
  --query "trailList[].{Name:Name,MultiRegion:IsMultiRegionTrail,LogValidation:LogFileValidationEnabled}"
```

The team pairs this AWS guardrail with equivalent Azure Policy assignments and Google Cloud organization policy constraints. All three providers send management plane logs to the isolated security account, where retention and immutability policies prevent tampering. Finally, the team documents exception handling: any workload requiring a non-standard region or direct public ingress submits a time-bound request approved by both the business owner and the security governance board.

:::predict A cloud review finds that the provider patches the managed database engine, while the customer still owns database roles, data classification, and private endpoint policy. A team says the provider owns every database security task because the service is managed. Which responsibility should the customer retain?
The customer must retain responsibility for database identities, data classification, and network exposure. Managed service operation can shift infrastructure maintenance to the provider, but it does not transfer customer data governance or access decisions. Record the service boundary and test those customer controls in the landing zone.
:::

:::warning Common pitfalls
- Treating the shared responsibility model as a reason to skip SaaS security configuration. You still own user lifecycle, conditional access, OAuth integrations, and sensitive data settings.
- Running production workloads inside the management or root account. Compromise or misconfiguration of that account jeopardizes governance controls across every child account.
- Relying on separate local cloud IAM users in each provider instead of federating through a central identity provider. Offboarding becomes slow and error-prone across acquisitions.
- Using region policies without accounting for global control plane services. Blocking every action outside a region breaks IAM, billing, and certificate operations unless global actions are exempted.
- Measuring multi-cloud security purely by tool count. Deploying duplicate scanners without normalized control objectives and clear ownership creates alert noise without closing gaps.
- Ignoring backups, snapshots, and support logs when verifying data residency. A compliant primary database still violates policy if disaster recovery replicas sit in an unapproved region.
:::

:::exam-lens Exam focus
- Determine whether the CSP or customer owns OS patching, runtime security, tenant settings, and data protection across IaaS, PaaS, and SaaS scenarios.
- Design multi-account landing zone structures that isolate security logs, shared networking, management governance, and workload environments.
- Combine preventive organization-level guardrails with detective drift monitoring and documented, time-bound exception workflows.
- Address multi-cloud risks by normalizing control objectives, federating identity, preventing overlapping network ranges, and centralizing telemetry.
- Evaluate data residency, data sovereignty, encryption key ownership, and exit portability requirements before approving a cloud deployment.
:::

## Summary

- Security ownership follows operational control across IaaS, PaaS, and SaaS, while compliance accountability remains with the customer.
- Landing zones separate management, security logging, shared networking, and application workloads to shrink blast radius and protect audit trails.
- Preventive organization policies stop unsafe defaults before deployment, and detective checks track drift over time.
- Multi-cloud governance relies on provider-neutral control objectives, federated identity, consistent networking, and normalized logging.
- Region restrictions, key ownership, and tested export paths address legal sovereignty and long-term exit risk.
