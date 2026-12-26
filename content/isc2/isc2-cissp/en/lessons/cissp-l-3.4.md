---
id: cissp-l-3.4
exam: isc2-cissp
exam_version: "Exam outline effective 2024-04-15"
objective_ids: [cissp-3.4]
lang: en
title: "Security capabilities of information systems"
summary: "Memory protection, TPM, HSM, encryption, secure boot and the trusted computing base."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/trusted_platform_module
    title: "Trusted Platform Module (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["trusted platform module"]
  - url: https://csrc.nist.gov/pubs/sp/800/193/final
    title: "SP 800-193, Platform Firmware Resiliency Guidelines (NIST)"
    checked: 2026-11-23
    expect: ["firmware"]
  - url: https://csrc.nist.gov/glossary/term/trusted_computing_base
    title: "Trusted computing base (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["trusted computing base"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
An engineering firm issues new laptops to staff who handle design files for a defense customer. The customer requires that devices can prove they booted trusted software, that disks are encrypted with keys that cannot be copied off the machine, and that a malicious program cannot read the memory of other programs. The security architect must explain to the endpoint team which hardware and operating system features deliver these properties, and how they work together. At the same time, a server team asks whether virtual machines on shared hosts are separate enough for different customers' workloads.
:::

## What you need to know

### The hardware and firmware base

Systems security starts below the operating system. Features in processors, firmware and dedicated chips give a root of trust that software alone cannot provide.

### Processor and memory protection

- **Privilege rings and modes**: the processor separates privileged kernel code from user code. Ring 0 (kernel) can do things ring 3 (user) cannot. System calls cross the boundary under control.
- **Virtual memory and process isolation**: each process has its own address space, and the memory management unit (MMU) enforces it. One process cannot read another's memory without permission.
- **Memory protection features**: no-execute (NX or DEP) marks data pages as non-executable, address space layout randomization (ASLR) makes addresses harder to predict, stack canaries detect overflows, and control-flow integrity makes hijacking harder.
- **Hardware-assisted virtualization**: processor extensions let a hypervisor run guests with isolation.
- **Trusted execution environments (TEE)** and secure enclaves: an isolated region where code and data are protected even from the operating system. Used for key handling and confidential computing in the cloud.

### Trusted Platform Module (TPM)

A TPM is a dedicated security chip or firmware module that provides:

- Secure generation and storage of cryptographic keys that never leave the chip in the clear.
- **Platform configuration registers (PCRs)** that store measurements (hashes) of boot components, supporting measured boot and remote attestation.
- **Sealing**: keys released only if the platform is in an expected state, which allows disk encryption keys to be bound to a trusted boot.
- Random number generation and device identity.

Disk encryption products use a TPM to store the volume key so that the disk cannot be read if removed and placed in another machine, and a modified boot loader changes the measurements and blocks key release.

### Secure boot and root of trust

| Mechanism | Idea |
|---|---|
| Hardware root of trust | An immutable starting point, such as boot ROM, that verifies the next stage |
| Secure boot | Each stage verifies the signature of the next before running it |
| Measured boot | Each stage records a hash in the TPM, allowing later checking |
| Remote attestation | A system proves its measured state to a verifier |
| Firmware protection | NIST SP 800-193 describes platform firmware resiliency: protect, detect and recover firmware |

### Hardware security modules (HSM)

An HSM is a tamper-resistant device that generates, stores and uses cryptographic keys, performing operations inside the device. Used for certificate authorities, payment systems and key management services. Compared with a TPM, an HSM is shared, higher-throughput and centrally managed.

### Virtualization and containers

| Technology | Isolation | Notes |
|---|---|---|
| Virtual machine (VM) | Hypervisor separates guests with their own kernels | Strong isolation, escape flaws are rare but serious |
| Container | Processes share the host kernel, separated by namespaces and control groups | Lighter weight, weaker isolation, so host hardening and least privilege matter |
| Microkernel and unikernel | Minimal kernels | Smaller TCB |

Type 1 hypervisors run directly on hardware. Type 2 run on a host operating system. Hardening the hypervisor and management plane is critical.

### Cryptographic capabilities

Hardware acceleration of encryption allows full-disk and network encryption at low cost. Self-encrypting drives encrypt in the drive controller. Check implementation quality, because some self-encrypting drives have had weaknesses.

### Fault tolerance and integrity features

Error-correcting memory (ECC) detects and fixes bit errors. Watchdog timers reset hung systems. Secure update mechanisms verify signed firmware. Hardware tamper sensors respond to physical opening.

### Limits and attacks

Hardware features reduce risk but do not remove it. Side-channel attacks measure timing, power or cache behavior to infer secrets. Speculative execution flaws leaked data across privilege boundaries on some processors. Mitigations include microcode updates, operating system changes and, for sensitive workloads, dedicated hosts.

## How it works in practice

### Meeting the customer's requirements

| Requirement | Feature | Configuration |
|---|---|---|
| Prove trusted boot | Secure boot and measured boot with TPM | Enable secure boot in firmware, lock firmware settings with a password, collect attestation to the endpoint management system |
| Keys not copyable | TPM-sealed disk encryption | Full-disk encryption with TPM and PIN, recovery key escrowed in a protected vault |
| Memory isolation | Operating system features | Enable DEP, ASLR and virtualization-based security features where supported |
| Detect modified firmware | Firmware integrity checking | Vendor tools check signatures, alert on mismatch |
| Update safety | Signed firmware updates | Only vendor-signed packages are accepted |

### A conceptual measured boot chain

```
Boot ROM (immutable)       -> verifies firmware signature
Firmware                   -> measures boot loader into PCR 0-4
Boot loader                -> measures kernel into PCR 4-8
Operating system           -> measures drivers and policy into PCR 7-11
Disk key unsealed only if the PCR values match the expected state
Attestation service compares reported PCRs with approved values
```

If an attacker changes the boot loader, the PCR values differ, the TPM refuses to release the disk key and the endpoint manager flags the device.

### Answering the virtualization question

For different customers' workloads, the team decides: VM-level isolation on separate hypervisor clusters, with dedicated hosts for the most sensitive tenants, plus network segmentation and separate management accounts. Containers are allowed inside a tenant but not as the isolation boundary between customers.

### Hardening a hypervisor host

Keep the management network separate, use MFA and role-based access for administrators, patch promptly, remove unused services, enable logging to a central system and restrict VM escape paths such as unneeded shared devices.

:::predict Evidence: A laptop’s disk key is sealed to expected boot measurements, but a firmware update changes those measurements and the user cannot start the device. What should endpoint operations verify?
Verify the firmware update is approved and compare the device’s measured boot state with the expected baseline. Use the authorized recovery-key process to restore access, then confirm the boot chain and encryption status. Keep secure boot enabled; if trust cannot be established, isolate the laptop from sensitive work and escalate through endpoint support.
:::

### Worked example: Applying the decision

Check the approved update record and device recovery procedure before changing boot settings. The TPM protects key release according to configured platform state; it does not determine whether an update is authorized. Confirm the device identity, current firmware version, expected measured boot state, and whether the update was signed and approved. Use the organization’s escrowed recovery process to restore access, then verify the device’s boot chain and encryption status. Do not disable secure boot as a routine shortcut. If recovery succeeds, compare measurements with the approved baseline and collect attestation evidence. If it fails, isolate the laptop from sensitive work until support can establish a trusted state. The incident record should connect the update, affected device, recovery action, and final verification. A separate service test should confirm that the recovery key is available to authorized support staff and that access is logged. This scenario separates three duties: firmware integrity, key protection, and business continuity. Each needs its own evidence. A TPM can help enforce the expected state, while endpoint management and documented recovery procedures provide operational control around it.



:::warning Common pitfalls
- **Assuming a TPM alone encrypts data.** It protects keys. Encryption software uses it.
- **Treating containers as equivalent to VMs.** They share a kernel.
- **Ignoring firmware.** Compromised firmware survives operating system reinstalls.
- **Trusting hardware features without patching.** Microcode and firmware need updates.
- **Forgetting recovery keys.** Lost recovery keys can destroy access to data.
- **Believing hardware ends side channels.** They require layered mitigation.
:::

:::exam-lens Exam focus
- Describe what a TPM, HSM, secure boot, measured boot and attestation provide.
- Explain memory protection techniques such as DEP, ASLR and process isolation.
- Compare VM and container isolation.
- Understand the role of a trusted execution environment.
- Choose the hardware feature that fits a requirement such as key protection or boot integrity.
:::

## Summary

- Hardware roots of trust give a base that software cannot supply.
- TPMs protect keys and record boot measurements for sealing and attestation.
- HSMs perform cryptographic operations in tamper-resistant devices for shared services.
- Memory protection and privilege separation limit the damage of flawed code.
- VMs isolate more strongly than containers, which share a kernel.
- Hardware features need patching, good configuration and layered defenses.
