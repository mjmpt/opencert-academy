---
id: ccsp-l-5.1
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-5.1]
lang: en
title: "Building physical and logical infrastructure for the cloud"
summary: "How to build cloud infrastructure securely: hardware-specific security such as TPMs and HSMs, installing and configuring management tools, virtual hardware and guest OS hardening, and secure network and storage configuration from the start."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/125/final
    title: "NIST SP 800-125, Guide to Security for Full Virtualization Technologies"
    checked: 2026-11-24
    expect: ["virtualization"]
  - url: https://csrc.nist.gov/pubs/fips/140-3/final
    title: "FIPS 140-3"
    checked: 2026-11-24
    expect: ["cryptographic module"]
  - url: https://www.cisecurity.org/controls
    title: "CIS Critical Security Controls"
    checked: 2026-11-24
    expect: ["cis controls"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A national bank builds a private cloud for core banking and also lands new workloads in a public cloud. The infrastructure team has to rack servers, install the virtualization platform, set up management tools and create the first virtual machine images, while the public cloud team creates landing zones. The CISO wants security built in from the first server and the first account, not added after go-live. The cloud security architect writes the build standards.
:::

## What you need to know

### Hardware-specific security

- **Trusted Platform Module (TPM)**: a hardware chip that stores keys and measures the boot process, supporting **secure boot** and **measured boot** so tampered firmware or bootloaders can be detected. Virtual TPMs (vTPM) provide the same for VMs.
- **Hardware security modules (HSMs)**: tamper-resistant devices for key generation and storage, validated under FIPS 140; used for root keys, signing and payment cryptography.
- **Firmware and BIOS/UEFI**: keep updated, protect with passwords, enable secure boot, disable unused interfaces.
- **Supply chain of hardware**: buy from trusted channels, verify integrity on delivery.

### Installing and configuring management tools

Management tools (hypervisor managers, orchestration platforms, configuration management, monitoring) are high-value targets:

- Install from verified sources; verify signatures.
- Place management interfaces on isolated management networks.
- Integrate with central identity, MFA and role-based access; remove default accounts.
- Log all management actions to a central, protected store.
- Patch management tools as a priority.

### Virtual hardware and guest OS security

- **Virtual hardware**: give VMs only the virtual devices they need (no unnecessary USB, serial or CD devices), enable vTPM and secure boot, limit resource sharing features that increase side-channel risk where needed.
- **Guest OS hardening**: start from hardened baseline images (for example aligned with CIS Benchmarks), remove unused packages and services, configure host firewalls, enable logging and endpoint protection, apply patches, and use configuration management to keep them consistent.
- **Golden images**: build images through an automated pipeline, scan them, sign them, and rebuild regularly so new VMs start patched.

### Secure network and storage from the start

- **Network**: separate management, storage, tenant and public networks; default-deny firewall rules; encrypted links; DNS and time services secured.
- **Storage**: encryption at rest with managed keys; separate storage for backups with immutability; access restricted to the systems that need it.

### Public cloud landing zones

In public clouds, "building infrastructure" means creating accounts and subscriptions with guardrails: organization structure, central identity, logging to a separate account, network baselines, policy-as-code (allowed regions, required encryption, blocked public access), and security tooling enabled by default. A **landing zone** delivers these to every new account automatically.

### Hardening standards and baselines

Hardening is easier and more consistent with published baselines. **CIS Benchmarks** give configuration recommendations for operating systems, hypervisors, containers and cloud accounts; **CIS Controls** prioritize safeguards across the organization; vendor security guides cover specific products. Adopt a baseline, document deviations with reasons, and measure compliance automatically with configuration scanning. Update baselines when new versions are released, and rebuild images against the new baseline rather than patching old images by hand.

### Separation between build and operate

Use separate identities and pipelines for building infrastructure (creating images, templates and landing zones) and for operating it (deploying applications, day-to-day changes). This limits the damage if an operations account is compromised and makes changes to the foundation visible and reviewable. Store infrastructure definitions in version control with review requirements for changes to guardrails and network foundations.

## How it works in practice

The architect's build standards:

1. **Servers**: procured through approved vendors; on delivery, firmware updated, UEFI secure boot enabled, TPM enabled, BMC (out-of-band management) on an isolated network with unique credentials.
2. **Virtualization platform**: installed from signed media; management servers in a dedicated management network reachable only through a PAM jump host; integration with the bank's directory and MFA; default accounts disabled; logs to SIEM.
3. **HSMs**: two FIPS 140-3 Level 3 HSMs in a cluster for core banking keys, administered with dual control.
4. **Golden images**: built weekly by a pipeline from CIS-aligned baselines, scanned, signed; VMs created only from signed images; configuration management enforces settings.
5. **Public cloud**: landing zone with mandatory guardrails for every new account:

```
Guardrails applied to every new account:
- SSO only; no local IAM users; MFA enforced
- Audit logs streamed to central log account (write-once)
- Default VPC removed; baseline network with private subnets
- Policy: deny public storage, require encryption with approved keys, allowed regions = 2
- Security services enabled: posture management, threat detection, vulnerability scanning
```

### Verification before production

Before infrastructure goes live, verify the build: scan for missing patches and misconfigurations, confirm secure boot and TPM attestation, test that management interfaces are unreachable from tenant networks, and check that logs arrive centrally. Record the results as part of the change approval.

### Documentation

Keep build documentation current: hardware inventory with firmware versions, network diagrams, image versions and baselines. It speeds up incident response and audits.

:::predict A new account has SSO and encryption policies, but its audit logs stay in the same account and management interfaces are reachable from tenant networks. Can the landing zone pass the build review?
No. The guardrails cover useful controls, but the evidence shows two foundational gaps. Logs stored beside the workloads may be changed or lost by the same account administrators, and tenant network reachability exposes the management plane to systems that should not administer infrastructure. Route audit events to a separately controlled central account and verify arrival and retention. Restrict management interfaces to the isolated management network and test reachability from tenant networks before production. Also record the review results, the baseline version and any approved deviations. A checklist is not proof by itself: each control needs an observable configuration or test result. Keep the account out of production until the gaps are fixed or an authorized risk decision documents a justified exception.
:::

:::warning Common pitfalls
- **Default credentials on management interfaces.** Attackers find them. Change or disable all defaults.
- **Management networks reachable from tenant networks.** Compromise spreads to the control layer. Isolate them.
- **Unsigned or outdated images.** VMs start vulnerable. Build, scan, sign and rebuild regularly.
- **Secure boot and TPM disabled.** Boot-level tampering goes undetected. Enable them.
- **Accounts created without guardrails.** Insecure configurations appear quickly. Use landing zones.
- **No verification before go-live.** Gaps stay hidden. Verify and document.

- **Same accounts build and operate infrastructure.** A compromised operator account can change guardrails. Separate build and operate identities and pipelines.
- **Baselines never updated.** New versions bring new settings. Review baselines with each major release.
- **Hardware received without checks.** Tampered or counterfeit devices enter the data center. Verify on delivery.
:::

:::exam-lens Exam focus
- Use hardware security features: TPM, secure and measured boot, HSMs, firmware security.
- Install and configure management tools securely.
- Harden virtual hardware and guest operating systems with baselines and golden images.
- Build secure network, storage and public cloud landing zones from the start.
:::

## Summary

- Security starts at hardware with TPMs, secure boot and HSMs.
- Management tools need isolation, strong identity and logging.
- Hardened, signed golden images give every VM a secure start.
- Networks and storage are segmented and encrypted from day one.
- Landing zones apply guardrails to every new cloud account automatically.
- Adopt published baselines such as CIS Benchmarks, measure compliance automatically, and separate build and operate identities.
- Verify every build before go-live and keep build documentation current for audits and incident response.
