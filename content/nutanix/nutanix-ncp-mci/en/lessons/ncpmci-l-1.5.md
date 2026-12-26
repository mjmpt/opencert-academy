---
id: ncpmci-l-1.5
exam: nutanix-ncp-mci
exam_version: "NCP-MCI 7.5"
objective_ids: [ncpmci-1.5]
lang: en
title: "Manage cluster security"
summary: "Harden Nutanix clusters using RBAC, directory authentication, key-based SSH, TLS certificates, data-at-rest encryption, and security compliance baselines."
scenario: "An annual security audit flags shared local admin logins, self-signed web certificates, unencrypted storage containers, and unrestricted SSH access on a production Nutanix cluster. You must remediate each finding without interrupting active workloads."
origin: ai-draft
sources:
  - url: https://www.nutanix.com/products/prism
    title: "Nutanix Prism"
    checked: 2026-12-18
    expect: ["native encryption", "rbac", "single console"]
  - url: https://www.nutanix.com/products/data-lens
    title: "Nutanix Data Lens"
    checked: 2026-12-18
    expect: ["ransomware", "data exfiltration", "data lens"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
Following an internal compliance audit, your team receives four remediation items for a production Nutanix cluster: replace default self-signed SSL certificates on Prism, enforce centralized authentication with Role-Based Access Control (RBAC), enable cluster lockdown with SSH key authentication, and prepare data-at-rest encryption for regulated customer records. Because production VMs run around the clock, each security hardening step must be tested and sequenced carefully to avoid locking out operators or breaking cluster services.
:::

## What you need to know

### Authentication, RBAC, and least privilege

Security begins with knowing who performs every administrative action. Replace shared local credentials with directory-backed authentication such as Active Directory (LDAPS) or SAML single sign-on. Use RBAC to assign least-privilege roles to security groups rather than granting full cluster admin access to every engineer.

Separate daily duties cleanly: viewers and monitoring accounts receive read-only permissions; VM operators manage power actions and console access; network and security engineers manage subnets and Flow policies; and only a small, audited group holds cluster administrator rights. Review role assignments regularly when staff change teams or leave the organization. Maintain one break-glass local administrator account stored securely in a vault for identity-provider outage scenarios.

### Cluster lockdown and SSH access control

Direct SSH access to AHV hosts and CVMs should be tightly restricted. Nutanix cluster lockdown mode disables password-based SSH access and requires key-based authentication using approved public keys uploaded through Prism. Keep lockdown mode enabled in production clusters so automated brute-force attempts or leaked passwords cannot compromise host shells.

Combine key-based SSH with strict network segmentation: place out-of-band management (IPMI), host management, and CVM management interfaces on dedicated administrative VLANs reachable only from hardened jump hosts or bastion servers. Enable remote syslog forwarding so authentication attempts, privilege changes, and administrative tasks are preserved off-cluster in your SIEM.

### TLS certificates and encrypted management traffic

By default, Prism Element and Prism Central ship with self-signed TLS certificates, which trigger browser warnings and prevent strict automated certificate validation. Replace self-signed certificates with CA-signed certificates issued by your internal PKI or an approved public certificate authority. Track certificate expiration dates in your monitoring tool and schedule renewals before expiry to prevent broken API integrations or blocked Prism Central communication.

### Data-at-rest encryption (DARE)

For regulated workloads requiring encryption of stored data, Nutanix supports native data-at-rest encryption using either self-encrypting drives (SEDs) or software-based encryption, paired with an external Key Management Server (KMS) or the native Local Key Manager (LKM). Native software encryption removes the dependency on specialized SED hardware, making it broadly usable across supported clusters and cloud deployments.

When planning encryption, verify key-management redundancy first. If an external KMS is used, deploy at least two highly available KMS nodes and test key backup and restore procedures before enabling encryption on production data. Losing encryption keys renders encrypted data unrecoverable during a cluster restart or drive replacement.

### Security Central, SCMA, and audit readiness

Nutanix provides automated security hardening checks through Security Configuration Management Automation (SCMA) and supports broader posture visibility through security governance tools. SCMA checks the cluster against documented STIG-aligned baselines on a scheduled cadence (such as daily or weekly) and can report or revert drift depending on the selected policy. Verify whether any legacy integration depends on a setting before enabling strict automatic remediation.

For unstructured file and object data, tools like Nutanix Data Lens add active ransomware detection, anomaly monitoring, and data exfiltration protection on top of cluster-level controls. Defense in depth pairs cluster hardening with workload microsegmentation and immutable recovery points.

| Security control | Layer protected | Key operational requirement |
|---|---|---|
| LDAPS / SAML + RBAC | Management identity and access | Group mappings, least privilege, and break-glass account |
| Cluster lockdown (SSH keys) | AHV hosts and CVMs | Distribute approved SSH keys before disabling password login |
| CA-signed TLS certificates | Prism web UI and APIs | Track expiration and validate SAN entries for VIPs |
| Data-at-rest encryption | Persistent storage media | Highly available KMS or validated LKM key backups |
| SCMA baseline checks | AOS and AHV OS settings | Test schedules and exceptions before auto-remediation |
| Remote syslog forwarding | Audit and incident records | Send logs off-cluster to a centralized SIEM |

## How it works in practice

Sequence cluster security hardening carefully during a planned maintenance window:

1. Verify current cluster health and confirm you have a working local break-glass admin credential stored safely in the password vault.
2. Integrate Prism Central and Prism Element with LDAPS or SAML, configure least-privilege RBAC group mappings, and verify logins using a non-privileged test user.
3. Generate a Certificate Signing Request (CSR) including the cluster VIP and host FQDNs as Subject Alternative Names, obtain the CA-signed certificate, and install it on Prism. Confirm browsers and API clients trust it.
4. Upload approved administrative SSH public keys in Prism, test key-based SSH access from the bastion host, and then enable cluster lockdown mode to disable password-based SSH.
5. Configure remote syslog forwarding to the SIEM and confirm test events arrive with accurate NTP timestamps.
6. Validate KMS availability and key backup procedures before enabling data-at-rest encryption on the cluster.
7. Run SCMA baseline reporting to identify remaining configuration drift and document approved exceptions in the compliance ticket.

After completing all steps, verify Prism Central registration, backup schedules, and alert delivery remain healthy before closing the change record.

### Resolve the audit findings by dependency, not by appearance

The audit lists four visible problems, but they do not have equal dependencies. A browser warning is easy to reproduce, so it may attract attention first. The more serious operational risk is enabling encryption or lockdown before confirming recovery and administrator access. Treat the findings as separate control objectives and establish a baseline for each: who can authenticate, which role is granted, whether the certificate name matches the address operators use, how host access is constrained, and how encryption keys remain available.

Suppose the ticket records three named engineers using one local administrator account, a certificate warning at the Prism Central virtual address, and password SSH from a management subnet. A reviewer might initially blame the warning on an expired certificate. Check the certificate dates and subject alternative names before concluding that. If it is valid but names only a node address, the mismatch with the virtual address explains the browser result. Renewing a valid certificate without correcting names would not resolve it. Likewise, a successful directory login does not prove least privilege. Test with a mapped non-admin group and inspect which administrative pages and actions it can reach.

Use staged evidence. Record current cluster health, identity-provider reachability, certificate details, SSH access path, key ownership, and encryption state. Then change one control family at a time and repeat the same checks. If a directory outage occurs during the change, the vaulted break-glass account should provide controlled recovery. If a certificate replacement disrupts an API client, the recorded endpoint and trust chain help identify whether the issue is hostname validation or missing CA trust. If SSH key login fails, do not enable lockdown; correct key placement and permissions first.

A compliant result is not simply four green settings. It is an operating state where approved staff can perform assigned tasks, emergency access is documented, management traffic is trusted, shell access is restricted, and encryption key recovery has been rehearsed. Record exceptions with an owner and review date. This evidence lets the next shift distinguish an intentional compatibility exception from unnoticed drift, while minimizing changes to running workloads.

:::predict The Prism Central certificate is within its validity dates, but users connecting to the cluster virtual address receive a name mismatch. The certificate lists only a node FQDN. What should the administrator verify and correct?
Check that the certificate subject alternative names include the exact virtual address operators use, then issue and install a CA-signed certificate with that name and a trusted chain. The valid dates rule out expiry, while the node-only name explains hostname validation failure. Recheck browser and API trust after installation.
:::

```oca-lab
{
  "id": "nutanix-ncpmci-15-audit-triage",
  "title": "Sequence cluster security remediation",
  "type": "branch",
  "start": "identity",
  "nodes": {
    "identity": {
      "prompt": "The audit ticket names three engineers sharing a local admin account. Directory login works for a test user, but that user has not been assigned a role. What is the next review action?",
      "choices": [
        {
          "label": "Give the test user cluster administrator rights and remove every local account immediately.",
          "verdict": "avoid",
          "outcome": "Privilege expands without a recovery check.",
          "explain": "This grants more access than the ticket requires and removes the documented fallback before directory role behavior has been validated."
        },
        {
          "label": "Map a least-privilege group, test permitted tasks, and retain a vaulted break-glass account.",
          "verdict": "best",
          "outcome": "Identity and recovery are both testable.",
          "explain": "A successful login proves authentication only. Group mapping and task checks establish authorization, while the break-glass credential covers an identity-provider outage.",
          "next": "lockdown"
        }
      ]
    },
    "lockdown": {
      "prompt": "Approved SSH keys have been uploaded, but the change record contains no successful bastion login test. What should happen before lockdown is enabled?",
      "choices": [
        {
          "label": "Test key-based access from the approved bastion, record the result, then enable lockdown.",
          "verdict": "best",
          "outcome": "The access change has a verified recovery path.",
          "explain": "A successful test validates the actual route and credentials before password access is disabled. The evidence supports a controlled change."
        },
        {
          "label": "Enable lockdown now because key upload confirms the host can use the key.",
          "verdict": "avoid",
          "outcome": "Operator access remains unproven.",
          "explain": "Key presence does not prove the intended operator, path, and key combination works. Enabling lockdown now could block the maintenance team."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Enabling cluster lockdown before testing SSH keys.** Disabling password login without a working key locks operators out of host and CVM shells during emergencies.
- **Forgetting to back up encryption keys.** Losing access to KMS or LKM keys can make encrypted cluster data unrecoverable after hardware maintenance or power loss.
- **Using a single certificate without the cluster VIP SAN.** Certificate hostname mismatches break automated scripts and trigger persistent browser warnings.
- **Granting cluster admin rights to every operator.** Over-privileged accounts increase both insider risk and accidental destructive changes.
- **Keeping audit logs only on the cluster.** If a cluster is compromised or offline, local logs may be lost; forward events to an external SIEM.
:::

:::exam-lens Exam focus
- Know how RBAC, LDAPS/SAML, and break-glass accounts work together to secure Prism access.
- Understand what cluster lockdown mode does and why SSH public keys must be verified first.
- Distinguish between self-encrypting drives (SEDs) and software-based data-at-rest encryption, and explain the role of KMS and LKM.
- Recognize the purpose of CA-signed TLS certificates, remote syslog forwarding, and SCMA baseline enforcement.
:::

## Summary

- Replace shared accounts with directory authentication and least-privilege RBAC roles across Prism.
- Enable cluster lockdown mode after validating key-based SSH access from approved bastion hosts.
- Install CA-signed TLS certificates with proper SAN entries and monitor expiration dates actively.
- Deploy data-at-rest encryption only after confirming redundant KMS nodes or tested LKM key backups.
- Forward logs to an external SIEM and run regular baseline checks to detect and remediate security drift.
