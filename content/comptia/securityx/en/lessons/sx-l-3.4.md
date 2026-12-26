---
id: sx-l-3.4
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-3.4]
lang: en
title: "Hardware roots of trust: HSM, TPM, UEFI Secure Boot, and measured boot"
summary: "Anchor platform integrity and high-value key protection in validated hardware modules, firmware verification, and cryptographic boot measurements."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/193/final
    title: "NIST SP 800-193, Platform Firmware Resiliency Guidelines"
    checked: 2026-12-22
    expect: ["firmware"]
  - url: https://csrc.nist.gov/pubs/fips/140-3/final
    title: "FIPS 140-3, Security Requirements for Cryptographic Modules"
    checked: 2026-12-22
    expect: ["cryptographic module"]
  - url: https://docs.aws.amazon.com/cloudhsm/latest/userguide/overview.html
    title: "AWS CloudHSM overview"
    checked: 2026-12-22
    expect: ["CloudHSM"]
  - url: https://learn.microsoft.com/en-us/windows/security/hardware-security/tpm/trusted-platform-module-overview
    title: "Trusted Platform Module overview (Microsoft Learn)"
    checked: 2026-12-22
    expect: ["trusted platform module"]
  - url: https://learn.microsoft.com/en-us/windows-hardware/design/device-experiences/oem-secure-boot
    title: "Secure Boot (Microsoft Learn)"
    checked: 2026-12-22
    expect: ["secure boot"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A financial services infrastructure team is preparing for a hardware refresh across 400 branch workstations and two regional payment-processing clusters. During a recent internal audit, reviewers found that a root certificate authority (CA) private key resided on a general-purpose virtual machine file system. They also found workstations configured in legacy BIOS compatibility mode without boot integrity enforcement. You must design a hardware-backed trust architecture that separates signing key custody from operating system administrators, verifies every boot stage before the OS loads, and gives remote policy engines tamper-evident evidence of platform state.
:::

## What you need to know

### Roots of trust and FIPS 140-3 validation

A hardware root of trust (RoT) is a dedicated, tamper-resistant component whose correctness cannot be bypassed by software running on the main processor. NIST SP 800-193 organizes platform firmware resiliency around three pillars: protection, detection, and recovery. Protection prevents unauthorized firmware modifications, typically through cryptographic signature verification and write-protected storage. Detection measures firmware and boot components so that unauthorized changes become visible to local or remote verifiers. Recovery restores compromised or corrupted firmware to a known authentic image without relying on a potentially untrusted operating system.

When evaluating hardware cryptographic appliances, architects reference FIPS 140-3 (which succeeded FIPS 140-2). FIPS 140-3 defines four security levels for cryptographic modules: Level 1 covers basic algorithmic requirements in software or hardware; Level 2 adds tamper-evident coatings or seals and role-based authentication; Level 3 introduces tamper detection and response mechanisms that zeroize critical security parameters on physical intrusion, along with identity-based authentication; and Level 4 adds an environmental failure protection envelope addressing voltage and temperature attacks. Selecting the appropriate level depends on regulatory obligations, physical exposure, and the sensitivity of the protected keys.

### Hardware security modules (HSMs)

A hardware security module (HSM) is a dedicated physical appliance or cloud-managed single-tenant module designed to generate, store, use, and zeroize cryptographic keys inside a validated physical boundary. Private keys marked non-exportable never leave the HSM in plaintext. Applications submit cryptographic operations such as signing, key wrapping, or decryption over authenticated interfaces such as PKCS #11, JCE, CNG, or KSP. Because keys remain isolated inside the hardware module, even a compromised application server cannot extract a CA signing key to clone it elsewhere.

Enterprise HSM deployments require operational governance alongside physical security. Dual control and split knowledge prevent a single administrator from taking custody of the entire module or reconstructing a master backup key alone. Using M-of-N quorum cards (for example, 3 of 5 security officers required to authorize firmware upgrades or key backups) enforces separation of duties. Administrators also plan for high availability by clustering HSMs across failure domains so that maintenance or hardware replacement does not interrupt TLS handshakes or code-signing pipelines.

In cloud environments, single-tenant managed HSM services provide FIPS-validated hardware isolated from other tenants. The cloud provider maintains power, physical security, and rack replacement, while the customer retains exclusive control over cryptographic officers, partitions, and key material. Verify whether the chosen service meets your required validation level and whether key migration requires wrapped export between validated modules only.

### Trusted Platform Modules (TPMs) and self-encrypting drives

A Trusted Platform Module (TPM) 2.0 is a discrete chip, integrated firmware component (fTPM), or virtualized instance (vTPM) bound to an individual endpoint or server. Unlike a network-attached HSM engineered for high-throughput multi-application signing, a TPM focuses on platform identity and local secret protection. Inside the TPM sit several core primitives: an Endorsement Key (EK) burned in or provisioned by the manufacturer to prove the TPM is genuine, a Storage Root Key (SRK) that anchors local key hierarchies, and Platform Configuration Registers (PCRs) that store cumulative SHA-256 measurements of boot events.

PCRs cannot be arbitrarily overwritten by software. They update only through an extend operation: `PCR_new = Hash(PCR_old || measurement)`. That one-way chain ensures that if any early firmware or loader component changes, every subsequent digest changes unpredictably. Sealing binds a secret, such as a full-disk encryption key, to specific PCR values. During boot, the TPM releases the disk key only when the current PCR state matches the authorized policy. If an unauthorized boot loader starts, the measurement differs and the secret remains locked until recovery credentials are supplied.

TPMs are also paired with self-encrypting drives (SEDs) that perform inline hardware encryption inside the storage controller. An SED uses a Media Encryption Key (MEK) stored on the drive, wrapped by an Authentication Key (AK). Hardware encryption avoids CPU overhead on the host, yet it requires careful management of decryption credentials, pre-boot authentication policies, and validation of the vendor implementation. For high-assurance environments, software-based encryption validated under FIPS 140-3 combined with TPM key protection is often easier to audit and patch across fleet updates.

### UEFI Secure Boot and measured boot

UEFI Secure Boot enforces cryptographic verification at every handoff before the operating system kernel gains control. The platform relies on four signature databases stored in protected non-volatile RAM (NVRAM):

- The Platform Key (PK) establishes the single root of trust between the platform owner and the firmware.
- The Key Exchange Key (KEK) database contains keys authorized to update the signature databases.
- The Signature Database (`db`) lists approved signing certificates and file hashes for UEFI drivers, option ROMs, and boot loaders.
- The Forbidden Signature Database (`dbx`) stores revoked certificates and hashes that firmware must refuse to execute even if signed by an otherwise trusted issuer.

Secure Boot acts as an enforcement gate: if a boot loader lacks a valid `db` signature or appears in `dbx`, the firmware halts execution before loading it. Measured boot takes a complementary role by recording hashes of each boot component into TPM PCRs and writing an event log without blocking startup on its own. Combining both mechanisms gives defense in depth. Secure Boot prevents unsigned code from launching, while measured boot lets remote attestation servers verify exact firmware versions, kernel parameters, and `dbx` revocation levels before releasing network access or secrets.

Hardware security also extends to device provisioning and supply-chain verification. Organizations inspect firmware signatures during receiving, maintain an accurate inventory of Baseboard Management Controller (BMC) versions, restrict physical debug ports such as JTAG or UART, and disable legacy boot modes so that attackers cannot bypass UEFI policy enforcement. On endpoints that move outside corporate premises, hardware tamper alerts and chassis intrusion sensors provide additional signals for enterprise monitoring.

### Comparison of hardware security components

| Component | Primary scope | Key strength | Typical operational use |
|---|---|---|---|
| HSM (on-premises or cloud) | Shared enterprise services | FIPS 140-3 Level 3 boundary, high throughput, M-of-N quorum control | Root and issuing CA keys, code signing, payment processing, KEK wrapping |
| TPM 2.0 (discrete or fTPM) | Individual endpoint or server | Bound platform identity, PCR extend chain, local key sealing | Full-disk encryption key release, device certificates, measured boot attestation |
| UEFI Secure Boot | Pre-OS boot chain | Blocks unsigned or revoked boot loaders before kernel load | Preventing boot-level persistence across laptops and bare-metal servers |
| Measured boot with PCRs | Pre-OS and early OS integrity | Records tamper-evident digest log for remote verification | Conditional access posture checks and automated fleet drift detection |
| Self-encrypting drive (SED) | Storage controller | Inline media encryption with minimal host CPU overhead | Fast decommissioning via cryptographic erase and endpoint data-at-rest protection |

## How it works in practice

An administrator validating a Linux server platform before joining it to a production cluster checks Secure Boot state, confirms TPM 2.0 presence, inspects PCR measurements, and reviews key-policy alignment in a single read-only verification workflow.

```bash
# 1. Confirm UEFI Secure Boot enforcement state on Linux
mokutil --sb-state
# Expected output: SecureBoot enabled

# 2. Verify TPM 2.0 device availability and firmware version
tpm2_getcap properties-fixed | grep -E "TPM2_PT_MANUFACTURER|TPM2_PT_FIRMWARE_VERSION"

# 3. Read current SHA-256 PCR values used for firmware and boot policy
# PCR 0: UEFI firmware code, PCR 4: boot manager, PCR 7: Secure Boot policy
tpm2_pcrread sha256:0,4,7

# 4. Create an HSM-isolated CA key policy baseline (illustrative JSON metadata)
cat <<'EOF'
{
  "module_standard": "FIPS 140-3 Level 3",
  "key_exportable": false,
  "quorum_policy": { "required_officers": 3, "total_officers": 5 },
  "allowed_mechanisms": ["ECDSA_SHA384", "RSA_PSS_SHA384"],
  "backup_method": "wrapped_to_paired_hsm_only"
}
EOF
```

In a planned firmware update window, administrators avoid breaking TPM-sealed disk keys by updating the authorized PCR policy or suspending PCR-bound automatic key release strictly for the scheduled reboot, applying the vendor-signed firmware update and latest `dbx` revocation list, capturing the new baseline PCR digests from a trusted reference host, and re-sealing the encryption key against the updated policy. For HSM-backed CAs, key generation occurs during a documented key ceremony attended by multiple security officers, recorded with signed audit logs, and verified with test signatures before placing the CA in production.

:::predict The audit found a CA private key on a general-purpose VM, and branch workstations still allow legacy BIOS mode. Which control should the team prioritize first for key custody, and what boot evidence should remote policy verify?
Move the CA key into an appropriately validated HSM with split administrative control, enforce UEFI Secure Boot, and have remote attestation verify measured boot state from TPM PCRs.
:::

:::warning Common pitfalls
- Storing CA or code-signing private keys in software keystores because an HSM budget request was delayed. Place high-value root and issuing keys inside validated hardware modules with non-exportable attributes.
- Enabling UEFI Secure Boot while neglecting `dbx` revocation updates. Track and deploy vendor revocation lists promptly so known-bad boot loaders cannot execute.
- Sealing disk encryption keys solely to volatile PCRs that change after routine minor updates without an automated resealing workflow. Plan patch orchestration so users are not repeatedly locked into recovery mode.
- Relying on single-administrator HSM credentials without quorum enforcement or tested backup recovery. Enforce dual control and rehearse key restoration onto a standby module in an isolated environment.
- Assuming a cloud-managed HSM means the provider owns key lifecycle governance. The tenant remains accountable for key creation, rotation, crypto-officer permissions, and partition backups.
- Leaving legacy BIOS compatibility mode or unauthenticated BMC interfaces active on bare-metal servers. Disable legacy boot paths and isolate out-of-band management interfaces on dedicated networks.
:::

:::exam-lens Exam focus
- Distinguish between an HSM (centralized, high-throughput, multi-tenant key protection) and a TPM (local platform identity, sealing, and boot measurement).
- Apply NIST SP 800-193 resiliency concepts (protect, detect, recover) when evaluating firmware and BMC controls.
- Explain how UEFI Secure Boot databases (PK, KEK, `db`, `dbx`) enforce boot integrity and how measured boot extends PCRs for attestation.
- Match FIPS 140-3 security levels and quorum controls (dual control, split knowledge, M-of-N) to regulatory and separation-of-duties requirements.
- Identify operational tradeoffs when combining SEDs, TPM-sealed disk encryption, and scheduled firmware updates.
:::

## Summary

- Hardware roots of trust anchor security below the operating system where privileged software compromises cannot easily disable them.
- NIST SP 800-193 frames firmware resiliency across protection, detection, and recovery.
- HSMs safeguard shared, high-value private keys inside validated boundaries governed by quorum controls and non-exportable key policies.
- TPM 2.0 chips protect device-bound secrets and record immutable SHA-256 PCR extend chains during measured boot.
- UEFI Secure Boot uses PK, KEK, `db`, and `dbx` to block unauthorized or revoked boot loaders before the OS starts.
- Combine hardware protection with disciplined update processes for firmware, `dbx` revocations, BMC hardening, and tested backup recovery.
