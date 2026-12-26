---
id: jsec-l-038
exam: juniper-jncis-sec
exam_version: Junos OS 24.4
objective_ids:
- jsec-sd-1
lang: en
title: Select a Security Director deployment model
summary: Compare the Junos Space on-premises Security Director installation path with Security Director Cloud, then
  validate platform, hosting, and operational dependencies before selecting a model.
origin: ai-draft
sources:
- url: https://www.juniper.net/documentation/us/en/software/nm-apps26.1/junos-space-sd-installing-upgrading/topics/concept/junos-space-sd-overview-installing.html
  title: Security Director Installation Overview
  checked: '2026-12-13'
  expect:
  - Before you install Security Director, you must configure the Junos Space Appliance as a Junos Space node.
  - VMware ESX server, VMware ESXi server, or a KVM server
- url: https://www.juniper.net/documentation/us/en/software/sd-cloud/sd-cloud-user-guide/index.html
  title: Juniper Security Director Cloud User Guide
  checked: '2026-12-13'
  expect:
  - cloud-based portal
  - manages on-premise security, cloud-based security, and cloud-delivered security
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
A managed services provider is consolidating firewall policy operations for three customer regions. One region requires its management application and data to remain in its own virtualized data center. Another has a distributed operations team and wants a cloud portal to manage a mixture of on-premises and cloud-delivered security. The security architect must explain the Security Director deployment choices and identify dependencies before a migration plan is approved.
:::

## What you need to know

### Identify which product model the requirement describes

Security Director is used for centralized security policy management. The name appears in Juniper documentation for more than one operating model, so begin by clarifying the product and release in the requirement. Junos Space Security Director is an application installed on the Junos Space Network Management Platform. Its installation guide describes deployment on a Junos Space virtual appliance, which includes the management platform software and an application stack. The virtual appliance runs on VMware ESX, VMware ESXi, or KVM infrastructure.

Security Director Cloud is a cloud-based portal. Its guide describes managing on-premises security, cloud-based security, and cloud-delivered security. This means the management plane is accessed as a service rather than by installing the Junos Space Security Director application into the organization's virtualization cluster. The word “cloud” in a project request can refer to where the managed firewalls run, where the management interface runs, or both. Ask which one the requester means.

The two models should not be collapsed into a claim that one is simply the newer installation package for the other. They have separate documentation, setup workflows, and operational dependencies. Confirm the precise product name, release train, entitlement, supported devices, and management functions before making a design commitment. Product capabilities and supported deployment modes change over time, so use the documentation matching the planned release and platform.

### On-premises installation dependencies

For Junos Space Security Director, the installation overview states that the Junos Space appliance must first be configured as a Junos Space node. The supported virtual appliance is deployed on a VMware ESX, VMware ESXi, or KVM server. The host provides compute, storage, memory, and network connectivity for the appliance. The management application is then installed on a supported Junos Space Network Management Platform version.

This sequence creates a dependency chain: validate the virtualization host, deploy and configure the Junos Space appliance, confirm the platform version, then install the application. An upgrade also needs version planning across the platform, Security Director, and associated log collection components. The installation guide presents separate installation and upgrade flows. Treat each component as a planned dependency, rather than assuming that upgrading the application alone is sufficient.

Management reachability matters after installation. Security Director must communicate with devices and supporting services according to the intended design. Device compatibility and the appropriate schema are operational concerns. The Security Director overview warns that a mismatch between device software and the schema version used to manage the device can cause unexpected behavior. Inventory the devices and confirm their compatibility before moving policy ownership to a new management system.

### Cloud portal deployment considerations

Security Director Cloud reduces the need to host the management portal as a local virtual appliance, but it does not eliminate network design or device onboarding work. Determine how managed devices or sites connect to the cloud service, how administrators authenticate, and which teams can change policies. Separate responsibilities for account administration, device operations, and policy approval. Validate connectivity and security requirements in the current cloud guide for the specific deployment.

Deployment selection should reflect control boundaries, operating model, and supported capabilities. An organization that cannot use a cloud-based management portal may prefer the on-premises Junos Space application if its infrastructure and support requirements are met. An organization that needs a centrally available portal across distributed environments may evaluate Security Director Cloud. Do not infer that a particular deployment meets data residency, compliance, or availability requirements without evidence from the product documentation and the organization's own controls.

| Decision area | Junos Space Security Director | Security Director Cloud |
|---|---|---|
| Management placement | Application on Junos Space Network Management Platform | Cloud-based portal |
| Hosting dependency | Junos Space virtual appliance on VMware ESX, ESXi, or KVM | Cloud service access and supported device connectivity |
| First validation | Platform node and supported platform version | Organization account, access, and onboarding requirements |
| Appropriate question | Can the team operate the local virtualization and platform stack? | Can policy operations use the cloud portal and its connectivity model? |

## How it works in practice

For the region requiring local hosting, the architect documents a deployment sequence before requesting a maintenance window. The infrastructure team reserves the VM resources and network placement. The Junos Space administrator deploys the virtual appliance on the chosen supported hypervisor and configures it as a node. The team checks the version compatibility matrix and confirms the platform release before uploading and installing the Security Director application image. The exact image, sizing, and supported versions must come from the guide for the selected release.

```text
1. Select the Junos Space deployment release and supported hypervisor.
2. Deploy and configure the Junos Space virtual appliance as a node.
3. Verify the supported Network Management Platform version.
4. Install the matching Security Director application release.
5. Confirm access, device reachability, and device schema compatibility.
6. Pilot inventory and policy workflows with a limited device group.
```

The pilot should prove that administrators can log in with the intended roles, discover or manage the selected devices, and review the proposed policy changes. If devices are already managed elsewhere, define which system owns policy publication during transition. Avoid parallel writers that can overwrite each other's changes. Schedule a rollback path that restores the prior management workflow if the pilot exposes version or connectivity problems.

For the distributed region, the architect evaluates Security Director Cloud through its own guide and organizational onboarding process. The review identifies which security estates are in scope: physical SRX devices, virtual or containerized firewalls, cloud security controls, or cloud-delivered services. The team verifies network paths from sites to the portal and confirms account roles before moving a low-risk site into the pilot. Centralized visibility does not itself prove that every device is connected or that policies have been published.

Document operational ownership for both models. Name who approves rule changes, who performs device onboarding, who checks deployment status, and who investigates failed publication. Keep the product and release identifiers in the change record. For on-premises deployment, include hypervisor and Junos Space dependencies. For the cloud portal, include account ownership and connectivity dependencies. If a capability is essential, verify it in the current guide for the exact release instead of relying on a product-family name.

:::predict One region asks for “Security Director in our cloud,” but the requirements also say the management application and data must remain in its own virtualized data center. What clarification resolves the apparent conflict?
Ask whether “cloud” describes where managed security devices run or where the management plane is hosted. The stated placement requirement points toward evaluating Junos Space Security Director on a prepared Junos Space platform hosted on a supported VMware ESX, VMware ESXi, or KVM server. Security Director Cloud is a cloud-based portal and has a different operating model. Confirm release, entitlement, device compatibility, and data handling before selecting either model. A device being in a cloud environment does not by itself mean the management application is cloud hosted, so resolve the meaning before sizing or migration work.
:::

:::warning Common pitfalls
- **Treating all Security Director products as one installable package.** Verify whether the requirement names Junos Space Security Director or Security Director Cloud.
- **Installing the application before preparing Junos Space.** The on-premises guide requires a configured Junos Space node and a supported platform version.
- **Assuming “on-premises firewalls” means an on-premises management plane.** Security Director Cloud can manage on-premises security; distinguish device location from portal location.
- **Skipping version and schema checks.** A device software and management schema mismatch can cause unexpected behavior.
- **Choosing a model solely from where the operations team sits.** Check hosting controls, supported capabilities, connectivity, access management, and operational ownership.
- **Migrating every device at once.** Pilot a small group and verify reachability, permissions, policy preview, and publication before expanding scope.
:::

:::exam-lens Exam focus
- Distinguish an installed Junos Space application from a cloud-based management portal.
- Recognize the hypervisor options documented for the Junos Space virtual appliance.
- Explain why the Junos Space platform version must be supported before installing Security Director.
- Identify device version and schema compatibility as deployment dependencies.
- Evaluate deployment requirements using management placement and operating constraints, not only device location.
:::

## Summary

- Junos Space Security Director is installed as an application on a prepared Junos Space Network Management Platform.
- The documented virtual appliance hosting choices include VMware ESX, VMware ESXi, and KVM.
- Security Director Cloud is a cloud-based portal that can manage multiple security environments.
- Confirm product identity, release compatibility, connectivity, device schemas, and operating ownership before deployment.
- Use a limited pilot to validate access and policy workflows before expanding management scope.
