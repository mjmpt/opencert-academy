---
id: vcfadm-l-4.2c
exam: vmware-vcf-admin
exam_version: "2V0-17.25 Exam Guide, November 2026"
lang: en
objective_ids: [vmware-vcf-admin-4.2]
title: "Maintain fleet certificates and passwords"
summary: "Use centralized certificate and password views to plan changes with trust, dependency, and recovery checks."
scenario: "An audit finds certificates approaching expiration on several VCF components and a service account password nearing its rotation date. The administrator must coordinate updates without breaking component communication or losing management access."
sources:
  - url: https://blogs.vmware.com/cloud-foundation/2025/06/17/modern-infrastructure-operations-vcf-9-0/
    title: "Operations in VMware Cloud Foundation 9.0: The Modern Way to Build and Manage Your Private Cloud"
    checked: 2026-12-18
    expect: ["automatic renewals with multiple certificate authorities", "import externally signed certificates", "password status and management functionalities"]
  - url: https://blogs.vmware.com/cloud-foundation/2025/09/18/10-vmware-cloud-foundation-9-enhancements-simplifying-your-day-2-operations/
    title: "10 VMware Cloud Foundation 9.0 Enhancements: Simplifying Your Day 2 Operations"
    checked: 2026-12-18
    expect: ["including new auto-renewal functionality", "in vcf 9.0, password management occurs in vcf operations"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
origin: ai-draft
---

:::brief Scenario
An audit finds certificates approaching expiration on several VCF components and a service account password nearing its rotation date. The administrator must coordinate updates without breaking component communication or losing management access.

VCF 9 consolidates certificate and password management in VCF Operations. Central visibility helps administrators identify status and plan maintenance, but it does not remove dependencies between components. An update can affect authentication, API calls, integrations, and trust relationships. Inventory the affected services and verify the replacement material before changing a production component.
:::

## What you need to know

### Certificate management and trust

VCF Operations certificate management provides a centralized view and supports certificate updates, automatic renewal with multiple Certificate Authorities, and import of externally signed certificates, as described in the VCF 9 operations article. The exact menu and workflow depend on release and component. Use the supported process for the installed version and verify that the intended CA is trusted by every relevant client and component.

A certificate update has multiple inputs: subject names, SAN entries, expiration, signing chain, private key association, and trust stores that consume the certificate. Confirm the FQDN and endpoint inventory. A certificate can be valid by date yet unusable because its name does not match the endpoint or its issuer is not trusted. Check the chain from the client or peer perspective, not only the management UI summary.

Before a rotation, identify dependencies such as vCenter, NSX, VCF Operations, automation, identity, and integrations. Confirm the sequence required by the release documentation. Schedule work so a dependent service does not attempt to authenticate to a component with an untrusted replacement certificate. Record the current expiration, new expiration, CA, component, and validation result. Do not copy private keys into an unsecured change record.

### Plan password rotation and service dependencies

VCF Operations provides centralized password status and management functions, including updates, rotations, and expiration notifications as described in the operations article. A password rotation can affect services that use the credential: API integrations, backup jobs, monitoring accounts, scripts, or linked components. Identify those dependencies before rotating. Use the approved password workflow and verify that dependent integrations have updated credentials through their supported mechanism.

Never place actual passwords or tokens in a lesson, ticket attachment, shell history, or general change record. Store credentials in the organization's approved secret system. Change records should capture the account identifier, owner, rotation time, result, and dependent systems, without recording the secret value.

Distinguish a local component account from an identity-provider user and from an integration credential. They have separate owners, policy, and recovery procedures. Rotating the wrong account can interrupt management access or fail to address the expiring credential. Confirm the target component, account type, account purpose, and permission scope before acting.

### Use status views as an operational queue

Review certificate and password status on a regular schedule. Prioritize objects by expiry date, business impact, exposure, and maintenance lead time. A certificate expiring soon on a central identity endpoint may affect many operators. A service credential for an isolated test system may have a smaller scope. Escalate issues early enough to obtain CA changes, application owner coordination, and approved maintenance windows.

| Change item | Before the change | After the change |
|---|---|---|
| Component certificate | Verify FQDN/SAN, CA chain, expiry, consuming peers, supported workflow | Confirm new chain is trusted and component/API health is normal |
| External certificate import | Validate signed certificate and key association through approved process | Test endpoint from a client and verify no trust warning |
| Automatic renewal | Confirm CA integration, ownership, monitoring, and renewal scope | Verify renewal event and resulting expiry on target components |
| Component password | Identify account type, owner, consumers, and recovery path | Confirm supported login and dependent jobs/integrations |
| Service credential | Find scripts, backup, monitoring, and automation dependencies | Test each consumer and remove obsolete credential references |

### Preserve service and administrative access

Before a certificate or password change, confirm that at least one approved administrator has a valid access route. Keep a second authorized operator available for the maintenance window. Avoid rotating credentials and identity-provider settings simultaneously unless the release procedure explicitly requires it. Changing multiple trust dependencies at once makes failures harder to isolate.

If the management UI becomes unavailable after a certificate change, use the documented component health and certificate recovery procedures. Do not disable certificate validation globally to restore access. If a password rotation fails, verify the account lock or expiration state and the credential consumer before repeating the change. Repeated retries can lock accounts or increase the outage.

## How it works in practice

VCF Operations reports a management component certificate expiring in 21 days and a backup integration password expiring in 10 days.

1. Export the status report and identify the component owner, FQDN, certificate subject/SAN, issuer, expiration, and peer dependencies.
2. Confirm the replacement certificate and trust chain with the approved CA. Check that the FQDN matches the management endpoint and each consuming client trusts the issuer.
3. Use the documented certificate workflow for the installed release. Update the certificate, then verify the component state, API access, and peer communication.
4. For the backup account, list every backup job or integration that uses it and confirm the secret system contains the approved rotation procedure.
5. Rotate the credential in the supported workflow, update each dependent consumer, and run a test backup or connection check.
6. Record the new expiration and rotation dates, service owners, test results, and any remaining warnings. Do not record secret values.
7. Keep the second administrator available until central access and the integration tests pass.

If the certificate update succeeds on the component but a peer rejects it, inspect the peer's trusted CA chain and name validation. If the backup job fails after password rotation, determine whether the consumer still has the old credential before rotating again. Repair the specific dependency and rerun the test.

:::predict A certificate status view flags an endpoint nearing expiry, while a service password rotation is also scheduled for tonight. What evidence should determine whether these changes share one window?
Map certificate trust and password dependencies separately, then confirm service ownership, replacement readiness, and recovery access for each change. A common maintenance window is convenient but does not prove dependency or compatibility. Status views identify work; they do not establish a safe combined sequence.
:::

:::warning Common pitfalls
- Treating centralized management as proof that all consuming components trust the replacement certificate.
- Importing a valid certificate whose FQDN or SAN does not match the service endpoint.
- Rotating a password without locating scripts, integrations, backup jobs, or monitors that use it.
- Placing secrets in change records, tickets, or shell history.
- Changing certificate, password, and identity settings at the same time without isolated validation.
- Repeating failed credential attempts without checking account lockout or the consumer configuration.
- Waiting until expiration to request CA, owner, or maintenance support.
:::

:::exam-lens Exam focus
- Explain centralized certificate and password management through VCF Operations.
- Identify CA, trust, names, consumer, and supported workflow checks before certificate rotation.
- Plan password changes around dependent services and approved secret storage.
- Verify component health and dependent integrations after a change.
:::

## Summary

- VCF Operations centralizes status and management of certificates and passwords.
- Certificate trust, names, and peer dependencies must be verified before and after renewal.
- Password rotation requires an inventory of every consumer of the credential.
- Store secrets only in approved secret systems and keep them out of change records.
- Use a staged change plan with independent tests and a recovery path.
