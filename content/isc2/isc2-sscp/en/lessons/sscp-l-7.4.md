---
id: sscp-l-7.4
exam: isc2-sscp
exam_version: "exam outline effective October 1, 2025 (English PDF labeled MAR-EXAMS-SSCP-Exam_Outline-English---10012025---FINAL)"
objective_ids: [sscp-7.4]
lang: en
title: "Cloud security configuration and shared responsibility"
summary: "Cloud responsibility splits by service model, with providers securing the platform and customers securing data and configuration. Identity, network and storage configuration are the usual customer side failure points. Native logs and posture tools must feed monitoring because cloud actions leave no local traces. Encryption, key custody and network isolation choices differ by provider service. Exit and recovery plans need exportable data, tested restores and account recovery design."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/146/final
    title: "NIST SP 800-146, Cloud Computing Synopsis and Recommendations (NIST)"
    checked: 2026-12-10
    expect: ["Cloud Computing Synopsis and Recommendations"]
  - url: https://csrc.nist.gov/pubs/sp/800/144/final
    title: "NIST SP 800-144, Guidelines on Security and Privacy in Public Cloud Computing (NIST)"
    checked: 2026-12-10
    expect: ["Guidelines on Security and Privacy in Public Cloud Computing"]
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "NIST SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-12-10
    expect: ["Security and Privacy Controls for Information Systems and Organizations"]
  - url: https://www.cisecurity.org/controls/v8
    title: "CIS Critical Security Controls Version 8 (CIS)"
    checked: 2026-12-10
    expect: ["CIS Critical Security Controls Version 8"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario
A training company moves its booking system to a cloud service and assumes the provider now handles backups, password policy and monitoring. The first audit finds public storage buckets, administrator keys in spreadsheets, and no alerting on new firewall rules. The provider support desk correctly says the platform is sound and the configuration belongs to the customer. This lesson explains shared responsibility by service model and the customer configuration duties that determine real cloud security.
:::

## What you need to know

### Shared responsibility by service model

Cloud security divides duties by service model. In infrastructure services, the provider secures facilities, hardware and the virtualisation platform, while the customer secures operating systems, applications, data, identities and network rules built on top. In platform services, the provider adds runtime and middleware patching, while the customer still owns data, identity, application configuration and access rules. In software services, the provider operates the application itself, while the customer manages tenant configuration, user lifecycle, data classification and integrations. Marketing phrases about secure cloud blur these lines. Practitioners must map each control to an owner per service, using provider responsibility documents as evidence. Exam stems signal model misunderstandings when customers blame providers for public buckets or provider settings for customer passwords. Name the model, then assign the duty. Most cloud breaches attributed to the cloud are configuration and identity failures in the customer share.

### Identity and network configuration

Cloud identity concentrates power. Root and organisation management accounts need hardware backed factors, vaulted break glass procedures and alerts on use. Workloads should use scoped roles instead of long lived access keys copied into code or spreadsheets. Permission policies follow least privilege with reviews for unused grants and wildcards created during setup haste. Network configuration mirrors on premises zones: private subnets for data services, security groups as distributed firewalls, controlled egress through inspected paths, and management access from known sources only. Public storage, snapshot sharing and overly broad service roles are recurring audit findings. Infrastructure as code brings reviewable change control to these settings, with scans before deployment. Exam answers should inventory identities and network paths in cloud terms, then apply the same least privilege and lifecycle discipline used locally. Control planes are attack surfaces with APIs, and every standing key is a credential awaiting theft.

### Data protection, logging and monitoring

Cloud data duties stay with the customer in every model. Classification drives encryption at rest with provider or customer managed keys, encrypted transport, backup and snapshot policies, retention and deletion evidence, and residency choices where law requires them. Key custody decisions trade provider convenience against separation duties and revocation speed. Logging uses provider control plane and data plane trails forwarded to a security account the workload administrators cannot silently alter. Posture tools continuously compare configuration with baselines for public exposure, encryption and logging gaps. Alerts trigger on identity changes, firewall openings, snapshot sharing and unusual data volumes. Exam stems asking where logs live in cloud incidents expect control plane forwarding, not host files on ephemeral instances. Design monitoring from the provider APIs first, then application telemetry. Cloud deletes local evidence by default unless the customer arranges otherwise.

### Resilience, exit and account recovery

Cloud resilience plans deserve the same RTO and RPO rigour as buildings disaster planning. Multi zone designs survive facility faults, backups in separate accounts survive credential compromise, and immutable copies survive ransomware that reaches production roles. Exit planning asks whether data can be exported in usable formats, licenses and DNS dependencies understood, and services rebuilt elsewhere within tolerable time. Account recovery design prevents lockout disasters: break glass root access vaulted under dual control, organisation contacts current, and recovery drills tested without relying on one employee inbox. Provider outages still happen, so essential functions need graceful degradation messages and manual bridges like continuity plans elsewhere. Exam answers should match architecture to recovery objectives, protect backups from the same compromised identity, and rehearse account recovery. Renting infrastructure renters still own the configuration, data and recovery duties that decide survival.

## How it works in practice

The training company fixes cloud configuration with provider native controls. The extract below shows a least privilege policy pattern and the audit checks recorded.

```text
Cloud hardening extract, booking system
Identity decisions:
  Root account hardware factor enrolled, break glass procedure vaulted and alarmed
  Application roles scoped to required buckets and queues, long lived user keys retired
Network decisions:
  Application in private subnet, public entry through controlled load balancer only
  Storage buckets block public access by account level setting, verified by posture scan
Data and monitoring:
  Backups copied to separate account with immutable retention for 30 days
  Control plane logs forwarded to security account, new firewall rule alerts on duty phone
Shared responsibility recorded per service with customer owner named for each row
```

The fixes sit squarely in the customer share. Provider platform soundness never addressed public buckets, spreadsheet keys or silent networking changes, because those were tenant configuration all along. Separate account backups and forwarded logs protect recovery and evidence from the same administrators who run production. For the exam, split duties by service model before assigning blame or buying tools. Identity scope, network exposure, data encryption and custody, log forwarding and tested recovery are customer configuration work in every model. Cloud changes where controls run, not who owns the outcomes.

### Comparison

| Service model | Provider share | Customer share that decides audits |
| --- | --- | --- |
| Infrastructure service | Facilities, hardware and virtualisation platform | Guest systems, identities, networks and data |
| Platform service | Runtime platform and underlying infrastructure | Application configuration, data and access rules |
| Software service | Application operation and platform beneath it | Tenant settings, users, data and integrations |
| All models | Physical and host platform resilience | Classification, encryption choices, logging and recovery tests |

Responsibility follows the service model row by row. Customers always own data, identities and configuration consequences in the services they deploy.

:::predict A managed database provider confirms that infrastructure patches are current. An audit still finds a customer-managed reporting role with write access. Who should address the finding?
The customer team responsible for access policy should review and correct the role under the service agreement. Verify effective permissions with an approved test identity and preserve evidence that reporting still works. Provider patch records cover another part of the shared responsibility model.
:::

:::warning Common pitfalls
- Assuming provider security includes tenant buckets, passwords and firewall rules.
- Storing long lived administrator keys in code, spreadsheets or shared drives.
- Leaving storage public by default settings nobody verified after creation.
- Keeping logs and backups in the same account workload administrators control.
- Skipping export, restore and root account recovery drills until lockout strikes.
:::

:::exam-lens Exam focus
- Assign cloud duties by infrastructure, platform and software service models.
- Scope cloud identities with least privilege roles and protected root recovery.
- Configure private networks, controlled entry and egress for workloads.
- Encrypt and classify data with explicit key custody and retention duties.
- Forward control plane logs off account and prove backup and exit recovery.
:::

## Summary

- Cloud responsibility splits by service model, with providers securing the platform and customers securing data and configuration.
- Identity, network and storage configuration are the usual customer side failure points.
- Native logs and posture tools must feed monitoring because cloud actions leave no local traces.
- Encryption, key custody and network isolation choices differ by provider service.
- Exit and recovery plans need exportable data, tested restores and account recovery design.
