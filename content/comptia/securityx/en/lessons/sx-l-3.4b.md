---
id: sx-l-3.4b
exam: securityx
exam_version: "V5 (CAS-005), exam objectives version 3.0"
objective_ids: [securityx-3.4]
lang: en
title: "Confidential computing, trusted execution environments, and hardware attestation"
summary: "Protect sensitive data while it is actively processed in memory using TEEs, confidential VMs, and cryptographically verified remote attestation."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/enclaves/latest/user/nitro-enclave.html
    title: "What is AWS Nitro Enclaves?"
    checked: 2026-12-22
    expect: ["Nitro Enclaves"]
  - url: https://cloud.google.com/confidential-computing/docs/confidential-computing-overview
    title: "Confidential Computing overview (Google Cloud documentation)"
    checked: 2026-12-22
    expect: ["in use"]
  - url: https://csrc.nist.gov/pubs/sp/800/193/final
    title: "NIST SP 800-193, Platform Firmware Resiliency Guidelines"
    checked: 2026-12-22
    expect: ["firmware"]
  - url: https://spiffe.io/docs/latest/spiffe-about/overview/
    title: "SPIFFE overview"
    checked: 2026-12-22
    expect: ["SPIFFE"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A healthcare consortium wants two hospitals and a genomics lab to run joint analytics on patient records inside a public cloud. Encryption at rest protects stored datasets and TLS 1.3 protects network transfers, but compliance officers point out that decrypted records still appear in host RAM during computation. They ask for an architecture that reduces trust in the cloud hypervisor, prevents host administrators from inspecting active memory, and requires cryptographic proof of the exact software running inside each compute node before the key management service releases decryption keys.
:::

## What you need to know

### Protecting data in use with confidential computing

Traditional data security controls focus on two states: encryption at rest (storage devices and databases) and encryption in transit (network connections). Confidential computing addresses the third state: data in use. When an application processes sensitive records, CPU registers and system RAM normally hold plaintext values. A privileged actor controlling the host operating system, hypervisor, or physical memory bus could inspect those values if no hardware boundary separates the workload from the platform.

Confidential computing places code and data inside a hardware-enforced trusted execution environment (TEE). Dedicated silicon encrypts memory pages belonging to the protected workload using ephemeral keys generated inside the CPU package, and enforces access checks so that the hypervisor, host OS, and neighboring workloads cannot read or tamper with enclave memory. Even if a cloud operator collects a hypervisor crash dump, the protected workload pages appear as ciphertext. Confidential computing complements rather than replaces least privilege, patching, and network segmentation.

### Process enclaves versus confidential virtual machines

Architects generally choose between two TEE deployment models depending on application architecture and migration effort:

1. **Process-level enclaves** isolate a specific sensitive function inside an application. A small portion of the application, such as a key-release broker or payment tokenization engine, runs inside the enclave while untrusted orchestration code stays outside. This model minimizes the trusted computing base (TCB) because fewer lines of code handle plaintext secrets. However, it typically requires refactoring applications to separate trusted and untrusted boundaries and to restrict system calls inside the enclave.
2. **Confidential virtual machines (CVMs) and isolated VM enclaves** wrap an entire virtual machine and its operating system inside hardware-encrypted memory. Unmodified legacy workloads or containers can lift and shift into a confidential VM with minimal code changes. The tradeoff is a larger TCB, because the guest OS kernel, drivers, and libraries all run inside the protected boundary and must be maintained rigorously against software vulnerabilities.

Isolated VM-based enclaves such as AWS Nitro Enclaves take a middle path. They carve dedicated CPU cores and memory from a parent EC2 instance to run an isolated, stripped-down VM with no persistent storage, no interactive shell, and no external networking. All communication passes through a strictly controlled local socket channel (`vsock`) between the parent instance and the enclave, keeping the enclave's attack surface narrow.

### Remote attestation architecture

Memory isolation alone does not answer a critical question for a key owner: is the code currently running inside that TEE genuinely the approved software? Remote attestation solves this problem by producing a signed evidence statement tied directly to hardware keys.

A typical remote attestation workflow follows four roles:

1. **Attester (the TEE workload)** collects hardware measurements of its initial code, configuration, firmware level, and an ephemeral public key or nonce supplied by the relying party. The CPU or root of trust signs these measurements into an attestation report (or quote) using a hardware-bound signing key.
2. **Relying party (for example, a KMS or partner API)** receives the attestation report from the workload and refuses to release sensitive data until the report is verified.
3. **Verifier (an attestation service)** checks the report's cryptographic signature chain back to the silicon vendor's root certificate, validates the nonce to prevent replay attacks, and evaluates measurements against policy-approved reference values (firmware patch level, debug flags disabled, expected code digest).
4. **Policy engine and key release** authorizes short-lived secrets or workload identities only when verification succeeds. If the enclave is compiled with debugging enabled or runs an outdated microcode version, key release fails closed.

Combining attestation with workload identity standards such as SPIFFE allows microservices to obtain short-lived X.509 or JWT identity documents only after proving both platform integrity and runtime identity. That pairing eliminates static long-lived secrets on disk.

### Threat model boundaries and residual risks

Security architects must avoid overselling TEEs as absolute protection. Hardware isolation reduces exposure to hypervisor compromise and casual physical inspection, yet important boundaries remain:

- **Application logic flaws inside the enclave**: If trusted code validates inputs poorly, leaks secrets through logs, or trusts caller-supplied pointers, hardware memory encryption will not save it.
- **Implementation and platform limits**: A TEE does not correct application defects or unsupported firmware. Keep the trusted code small, follow provider patch guidance, protect build and configuration changes, and use an approved review process for cryptographic components.
- **Supply-chain integrity of enclave images**: Because remote attestation verifies a digest, the build pipeline itself must be reproducible and signed. Otherwise, a compromised build server could generate an approved digest containing unauthorized logic.
- **Availability and denial of service**: A malicious host hypervisor can still terminate, starve, or refuse to schedule a confidential VM. Confidential computing protects confidentiality and integrity of memory, not host availability.

### Comparison of TEE deployment models

| Deployment model | Isolation boundary | Trusted computing base | Typical change required | Primary tradeoff |
|---|---|---|---|---|
| Process enclave | Selected code and memory region inside a process | Smallest (sensitive logic only) | High (code refactoring and IPC split) | Harder to build and debug, smallest exposure |
| Confidential VM (CVM) | Full guest OS and encrypted VM memory | Larger (entire guest kernel and libraries) | Low (lift and shift existing workloads) | Easy migration, larger patching responsibility |
| Isolated companion enclave (e.g., Nitro Enclave) | Dedicated CPU and RAM sliced from parent VM | Moderate (minimal Linux image, no shell or disk) | Moderate (split secret handler over local channel) | Strong boundary with explicit message interface |
| HSM (comparison baseline) | Dedicated external cryptographic appliance | Very small, FIPS-validated firmware | Standard API integration (PKCS #11, KMS) | Best for key custody, not general compute logic |

## How it works in practice

In a confidential workload key-release architecture, a KMS accepts decryption requests only when accompanied by a signed attestation document whose expected image measurements and debug status satisfy policy. The policy condition below illustrates how a key owner binds decryption strictly to an approved enclave build measurement (`PCR0` for image digest, `PCR1` for kernel and boot, `PCR2` for application):

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "AllowApprovedEnclaveDecrypt",
      "Effect": "Allow",
      "Principal": { "AWS": "arn:aws:iam::111122223333:role/analytics-parent-role" },
      "Action": "kms:Decrypt",
      "Resource": "*",
      "Condition": {
        "StringEqualsIgnoreCase": {
          "kms:RecipientAttestation:ImageSha384": "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08112233445566778899aabbccddeeff",
          "kms:RecipientAttestation:PCR0": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
        }
      }
    }
  ]
}
```

When deploying a new enclave image version, the engineering workflow follows four controlled steps:

1. Build the enclave image inside a hardened, reproducible CI/CD pipeline so independent reviewers can verify the expected measurement digest (`PCR0` or launch measurement).
2. Store the signed image digest and artifact provenance in the release registry, ensuring debug mode is explicitly turned off.
3. Update the KMS or attestation policy through change control to allow the new approved measurement while staging a rollback window and decommissioning retired digests once all instances rotate.
4. During runtime, the enclave generates an ephemeral RSA key pair inside protected memory, includes the public key in the attestation request, and submits it to KMS. KMS encrypts the returned data key to that ephemeral public key so the parent host only sees ciphertext passing over the local channel.

:::predict The cloud host must not inspect active patient data, and the KMS requires proof of the compute software before releasing keys. What should the consortium require?
Use confidential computing with remote attestation bound to the approved workload measurement, and release keys only after the attestation policy passes.
:::

```oca-lab
{
  "id": "sx-l-3-4b-branch",
  "type": "branch",
  "title": "Attest before releasing analytics keys",
  "prompt": "Choose a safe administrative action from the supplied evidence.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "The consortium has confidential VMs enabled. A node reports a measurement outside the approved set, while the application requests a patient-data key. Which action should the team take first?",
      "choices": [
        {
          "label": "Grant access based on the cloud account alone.",
          "verdict": "avoid",
          "outcome": "The node receives a key despite the mismatch.",
          "explain": "The account identifies the requester but cannot confirm the software state."
        },
        {
          "label": "Reject key release and quarantine the node for review.",
          "verdict": "best",
          "next": "verify",
          "outcome": "The failed measurement blocks access.",
          "explain": "The policy requires evidence about the running workload."
        }
      ]
    },
    "verify": {
      "prompt": "A replacement boots from an approved image. What must precede key release?",
      "choices": [
        {
          "label": "Reuse the previous node's last successful report.",
          "verdict": "avoid",
          "outcome": "The report refers to a different machine.",
          "explain": "An old result cannot establish what the replacement is running."
        },
        {
          "label": "Verify fresh attestation and bind release to that workload.",
          "verdict": "best",
          "outcome": "The replacement must satisfy the same measurement checks.",
          "explain": "The replacement has its own execution state, so it needs current evidence."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Treating confidential computing as a substitute for application patching or input validation. A software flaw inside a TEE exposes plaintext inside the very boundary you tried to protect.
- Leaving debug flags enabled in production attestation policies. A debug-enabled enclave permits memory inspection and violates the entire confidentiality guarantee.
- Accepting attestation quotes without verifying freshness (a caller-supplied nonce). Without a fresh nonce, an attacker can replay an older valid quote from a compliant instance.
- Building enclave images on unverified developer workstations rather than reproducible pipelines. If you cannot trust the build digest, remote attestation only proves you are running an unverified binary reliably.
- Forgetting to rotate allowed measurement hashes after emergency patches. Stale policy values either block legitimate rollouts or keep older vulnerable enclave versions authorized for key release.
- Assuming TEEs prevent host-level denial of service. Keep multi-region failover and resilient recovery objectives in your availability design.
:::

:::exam-lens Exam focus
- Explain how confidential computing protects data in use compared to encryption at rest and in transit.
- Select between process enclaves, confidential VMs, and isolated companion enclaves by balancing trusted computing base size against refactoring effort.
- Walk through remote attestation roles (attester, verifier, relying party) and explain why nonces, vendor certificate chains, and reproducible measurements are mandatory.
- Identify residual risks in TEE deployments, including application flaws, unsupported platform components, debug configuration, and host availability limits.
- Connect attestation policies to automated key release and short-lived workload identities.
:::

## Summary

- Confidential computing uses hardware-enforced TEEs to encrypt memory and isolate active data in use from host OS and hypervisor administrators.
- Process enclaves shrink the trusted computing base at the cost of application changes, while confidential VMs minimize refactoring with a larger TCB.
- Remote attestation cryptographically proves firmware state, debug status, and exact running code digests before a KMS releases decryption keys.
- Fresh nonces prevent replay attacks against attestation quotes, and reproducible builds establish trustworthy reference measurements.
- TEEs do not fix vulnerable code inside the enclave or eliminate host-level availability risks, so defense in depth remains required.
