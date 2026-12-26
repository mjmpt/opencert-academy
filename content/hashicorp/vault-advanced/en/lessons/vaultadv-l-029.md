---
id: vaultadv-l-029
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-5b
lang: en
title: Protect selected Vault values with PKCS#11 seal wrap
summary: Evaluate where Enterprise seal wrap adds protection, how the seal participates at runtime, and how to prepare
  an HSM-backed deployment.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/enterprise/sealwrap
  title: Wrap seals with encryption
  checked: '2026-12-13'
  expect:
  - extra layer of encryption
  - enabled by default on supporting seals
- url: https://developer.hashicorp.com/vault/docs/enterprise/hsm
  title: HSM support
  checked: '2026-12-13'
  expect:
  - PKCS#11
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
A regional healthcare provider is preparing a Vault Enterprise deployment for credentials that fall under a strict key-handling audit. The auditor asks how selected Vault values receive an additional encryption layer tied to the organization’s PKCS#11 hardware security module (HSM). During a tabletop exercise, the HSM network path is briefly interrupted, and the operations team also needs to understand the consequence for Vault availability.
:::

## What you need to know

### Seal wrap adds protection to supported values

Vault Enterprise seal wrap is a feature that applies an extra layer of encryption to supported values. It is intended for deployments with requirements around key storage and key transport, including environments that use FIPS validated cryptographic modules. It is a property of Vault Enterprise and supported seal integrations. It does not mean that every byte in the storage backend is independently encrypted by the HSM, nor does it replace Vault’s normal encryption of stored data.

The distinction matters in a review. Vault encrypts its data before writing it to its storage backend. Seal wrap adds another layer to values that Vault designates as seal-wrapped, using the configured seal mechanism. An auditor may require evidence that a specific class of sensitive values receives that treatment. The operator should identify which values and components are covered by the feature and confirm the deployment’s exact configuration against the supported version and seal documentation.

The feature is associated with supported seals and is enabled by default on those seals. The documentation describes an Enterprise Plus license or trial as a prerequisite for the HSM seal-wrap capability. Check the entitlement and the relevant Vault release documentation before a rollout. Do not infer the feature’s licensing or behavior from the presence of a PKCS#11 library alone.

### Relationship to PKCS#11 and the HSM

PKCS#11 is an interface used by Vault to integrate with supported HSMs. The HSM protects cryptographic key material and performs operations according to its configured security controls. Seal wrap relies on a supported seal being available to Vault. In a hardware-backed deployment, this means the HSM, its client library, credentials, network route, and device policy become part of the Vault runtime dependency chain.

The normal Vault encryption barrier remains important. An attacker who only obtains the storage backend does not thereby receive plaintext. Seal wrap provides another control for selected values, while Vault’s policies, authentication, audit devices, host security, and backup controls address other threats. It does not prevent an authorized Vault identity from reading data allowed by policy, and it does not repair an overly broad policy.

### Availability is part of the design

Because the seal must remain available during Vault runtime, HSM availability affects the operations that depend on the seal. If a non-high-availability HSM connection is interrupted, Vault functionality can be affected. Teams should design and test the HSM’s redundancy, client failover behavior, network paths, capacity, monitoring, and recovery procedures together with the Vault cluster.

This changes the normal tradeoff analysis. A security control that increases dependence on a single HSM endpoint can create an outage risk. High availability at the Vault layer does not remove a shared HSM bottleneck. If every Vault node depends on one network path or one device, multiple Vault nodes may fail to make progress at the same time. Redundancy must cover the failure domains that matter, and the exact supported HSM configuration must be checked with the vendor and the Vault integration guidance.

Before enabling the feature in production, run a controlled test in a representative environment. Confirm Vault starts, unseals, reads and writes the intended paths, records relevant events, and recovers after a planned HSM connectivity interruption. Verify what remains available during the interruption instead of assuming that cached keys remove the dependency. Keep the test data non-sensitive and ensure the test does not disconnect a production HSM.

### Scope and operational ownership

Document how the organization will handle device replacement, credential rotation, software upgrades, backup or replication of HSM-protected material where applicable, and restoration testing. These are design questions, not assumptions that can be solved by toggling a Vault setting. Use the supported integration procedures and the HSM vendor’s documentation for each device-specific operation.

## How it works in practice

Suppose the provider has a test cluster with Vault Enterprise and a supported PKCS#11 HSM. The change ticket names the compliance objective, the values in scope, the required Vault version, the license entitlement, and the device model. The change owner checks the Vault HSM documentation for supported libraries and configuration requirements, then checks the seal-wrap page for the feature’s scope and runtime dependency.

The implementation sequence is deliberately conservative:

1. Build a non-production cluster with the intended Vault release and HSM integration.
2. Verify device connectivity, authentication, and the seal configuration using the vendor’s supported setup procedure.
3. Confirm seal wrap is enabled for the supported seal and verify the exact behavior in a test deployment.
4. Exercise reads and writes for representative paths, then test monitoring and recovery after a controlled connectivity interruption.
5. Record the observed scope, HSM health signals, ownership, and rollback steps in the change record.

Do not treat the list as a universal configuration recipe. The PKCS#11 settings vary by HSM model and deployment. Use the exact configuration and prerequisites in the current Vault and HSM documentation. Keep HSM credentials out of shell history and ordinary configuration repositories, and grant the Vault process only the access it requires.

For example, the design review might record: “Seal wrap protects supported Vault values through the configured Enterprise seal. The HSM is a runtime dependency. The cluster has tested redundant device connectivity, and the operations team has a documented response for device loss.” This statement is specific and testable. It avoids claiming that the HSM encrypts all storage contents or that the architecture is automatically compliant.

| Review question | Useful evidence | What it does not prove |
|---|---|---|
| Is the seal integration supported? | Vault release and HSM integration documentation | That every device model or library version is supported |
| Is the required feature available? | Enterprise entitlement and tested configuration | That a license alone enables correct operations |
| What is protected? | Documented seal-wrap scope and test results | That all backend bytes are HSM-encrypted |
| What happens during device loss? | Failover test and operational runbook | That Vault HA alone removes the HSM dependency |
| What supports the audit claim? | Module validation evidence and control mapping | That the entire application is certified |

:::exam-lens Exam focus
The objective asks you to describe the benefits and use cases of Enterprise seal wrap with PKCS#11. Recognize the additional encryption layer for supported values, the connection to key storage and transport requirements, and the fact that the seal must remain available during Vault runtime. Separate the security benefit from claims about total storage encryption or blanket compliance.

In a scenario, identify whether the requirement concerns additional protection for Vault values, HSM-managed key operations, or availability during device failure. A design that satisfies a key-handling requirement still needs a reliable HSM architecture and a tested recovery plan. Do not confuse seal wrap with auto-unseal: both involve seal integrations, but this objective concerns the extra encryption layer and its use cases.
:::

### Case evidence and decision

:::predict An auditor asks whether every byte in storage is encrypted by the HSM; seal wrap is enabled for supported values, but an HSM route failure affected Vault operations. What statement is supported?
State that seal wrap adds an encryption layer to supported values through the configured seal, while Vault's normal storage protection remains distinct. The evidence does not support a claim that every backend byte is HSM-encrypted. The route failure also shows the seal is an operational dependency, so include tested availability and recovery evidence. Identify covered values from the deployed version's documentation and configuration. Separate technical scope from broader compliance conclusions, which require relevant validation and organizational controls. Do not infer success from a license or PKCS#11 library being present. Record the outage window, affected operations, and recovery behavior, then verify redundancy assumptions with a controlled test.
:::

:::warning Common pitfalls
- **Treating seal wrap as encryption of every storage byte.** Describe it as an additional layer for supported values, and verify the documented scope.
- **Assuming the HSM is optional after startup.** Plan for HSM availability throughout Vault runtime and test interruption behavior.
- **Claiming automatic compliance.** Tie the control to validated module evidence, deployment settings, procedures, and the actual audit requirement.
- **Ignoring shared failure domains.** Check whether Vault nodes share a device, client, network path, or credential dependency.
- **Assuming any PKCS#11 device works.** Confirm the supported Vault version, HSM model, library, and configuration.
- **Confusing seal wrap with ordinary storage encryption.** Explain the extra layer separately from Vault’s normal protection of stored data.
:::

## Summary

- Vault Enterprise seal wrap adds an encryption layer to supported values.
- PKCS#11 provides an integration interface for supported HSM configurations.
- The feature can support key storage and transport requirements in regulated environments.
- The configured seal must remain available during Vault runtime.
- HSM redundancy, monitoring, ownership, and recovery need explicit testing.
- Seal wrap does not encrypt every storage byte or certify an entire deployment by itself.

## Sources

- [Wrap seals with encryption](https://developer.hashicorp.com/vault/docs/enterprise/sealwrap), checked 2026-12-13.
- [HSM support](https://developer.hashicorp.com/vault/docs/enterprise/hsm), checked 2026-12-13.
