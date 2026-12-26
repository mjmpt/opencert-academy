---
id: vaultadv-l-028
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-5a
lang: en
title: Use an HSM for Vault auto-unseal
summary: Explain how an HSM-backed PKCS#11 seal protects the root key and what operational dependencies it creates.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/configuration/seal/pkcs11
  title: HSM PKCS11 seal configuration
  checked: '2026-12-13'
  expect:
  - Auto-unseal and seal wrapping for PKCS11 require Vault Enterprise
  - Vault marks the key as non-exportable
- url: https://developer.hashicorp.com/vault/docs/concepts/seal
  title: Seal and unseal
  checked: '2026-12-13'
  expect:
  - Auto unseal aids in reducing the operational complexity
  - Recovery keys cannot decrypt the root key
- url: https://developer.hashicorp.com/vault/docs/configuration/seal/seal-best-practices
  title: Seal best practices
  checked: '2026-12-13'
  expect:
  - If you have access to an HSM, Vault provides a way to store and retrieve the root key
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
A healthcare platform runs Vault Enterprise in two data centers. After maintenance restarts several nodes, operators must not manually reconstruct Shamir shares on every server. The security team requires root-key operations to use an HSM and asks what resilience that design provides, and which failure modes it introduces.
:::

## What you need to know

### The seal protects the path to encrypted data

Vault stores encrypted data in its backend. The keyring encryption key is protected by the root key, which is protected by the seal mechanism. A sealed server can read physical storage but cannot decrypt data until it has the necessary key material. Unsealing restores that path.

With the default Shamir seal, Vault divides the unseal key into shares. Operators must provide enough shares to reach the configured threshold. This distributes authority, but it makes restarts operationally demanding. Each node that uses Shamir must be unsealed; a cluster does not distribute partial unseal progress among nodes.

Auto-unseal delegates root-key protection to a trusted device or service. At startup, Vault contacts that mechanism to decrypt the stored root key. An HSM can perform this role through its PKCS#11 interface. Vault Enterprise supports the PKCS#11 seal; this capability is not available in the Community edition. It reduces manual unseal work, but the HSM, library, network path, credentials, and key lifecycle become part of Vault's availability design.

### HSM security benefits and limits

The HSM can keep cryptographic keys within a controlled device boundary. Vault uses it for unseal and, with Enterprise seal wrapping, to protect selected values. Security depends on hardware access controls, audit, backup procedures, and authorized hosts.
Vault's PKCS#11 configuration includes a shared library path, slot or token label, PIN, and key labels. The HSM vendor's library and Vault must be compatible. HashiCorp recommends supplying the PIN through an environment variable rather than directly in configuration. Protect the service environment and deployment logs as well.

When Vault generates the HSM key, the documented generated key is marked non-exportable. This can simplify initial setup, but it may conflict with an organization's HSM backup model if that model requires key export. Decide whether Vault or the HSM operator creates the key before initializing production. Ensure that the HSM backup plan can recover the key inside the HSM service boundary. A Vault storage snapshot alone cannot recreate a deleted HSM key.

### Recovery keys are not unseal keys

Auto-unseal changes the role of operator key shares. Initialization yields recovery keys, not Shamir unseal keys. Recovery keys authorize certain quorum operations, such as generating a root token, but they cannot decrypt the Vault root key and cannot unseal a server when the HSM mechanism is unavailable. The HSM remains a hard dependency for restoring service.

Reflect this distinction in the recovery runbook. Store recovery shares using quorum controls. Separately protect HSM PINs, key backup, device recovery, library deployment, and connectivity. Recovery keys are not a workaround for an unreachable HSM.

If the HSM or its key is permanently lost before a seal migration, Vault cannot recover from storage backups alone. If a temporary outage occurs, Vault may be unable to unseal until HSM access returns. An organization should test HSM failover and recovery under controlled conditions and use the supported seal high availability design where appropriate.

### Availability design and independent failure domains

Hardware alone does not make an HSM highly available. Consider redundant devices, supported clustering, network paths, power, firmware maintenance, library installation, and PIN rotation. Separate failure domains; two paths sharing one appliance, switch, or credential store may not provide real redundancy.

Vault Enterprise seal high availability can configure multiple auto-seal mechanisms. Vault supports two or three auto seals in this design, and can start with one configured seal available while operating in a degraded state. Shamir is not an auto seal and cannot be mixed into seal HA. Seal configuration changes trigger rewrapping of seal-wrapped values and cryptographic service providers. Wait for rewrap completion before another seal change, and ensure the required seals are healthy for key rotation.

| Design | Startup behavior | Main operational dependency |
| --- | --- | --- |
| Shamir seal | Operators submit threshold shares to each node | Custody and timely availability of share holders |
| Single HSM auto-unseal | Vault calls the configured PKCS#11 service | HSM, key, library, PIN, and connectivity |
| Multiple auto seals with Enterprise seal HA | Vault can tolerate temporary loss of a configured seal within documented limits | Independent seal services and completed rewraps |

Choose according to threat model and service objectives. Auto-unseal removes routine manual shares from restarts, not recovery key custody. A single HSM can improve key handling while concentrating availability risk. Multiple seals address some risks but add configuration and rewrap work.

### Rotation and migration need planning

The HSM seal supports key rotation with labels that identify key versions. The old keys must remain available to decrypt data protected with them until the relevant seal rewrap completes. Do not delete an old key simply because the configuration now points to a new label. Confirm that backups and replication designs preserve access to the keys required to recover historical ciphertext.

Changing a seal is a maintenance operation. Traditional migration requires downtime, a backup, and both old and new seals. Vault Enterprise seal HA supports online migration among most auto-seal types, but not from Shamir. Follow the procedure for the exact Vault version and seal combination.

## How it works in practice

For a PKCS#11 deployment, the configuration references the HSM library and selected slot or token. This example uses placeholders and must be adapted to the HSM vendor's supported values. Never place a real PIN in source control.

```hcl
seal "pkcs11" {
  lib            = "/opt/hsm/lib/libCryptoki.so"
  slot           = "4"
  pin            = "use-a-protected-reference"
  key_label      = "vault-barrier-key"
  hmac_key_label = "vault-hmac-key"
}
```

In production, provide the PIN through the protected service environment or an approved indirect value mechanism. Verify the library exists on every Vault node, including standby nodes and disaster recovery sites. Confirm the slot value format with the HSM tools; Vault expects its configured slot as a string, and the HSM may display it in a different numeric format. Validate the token labels and key permissions before initialization.

Before enabling the seal, agree on the sequence with the security and platform teams:

1. Provision the HSM and test its recovery or redundancy procedure.
2. Install a compatible PKCS#11 library on every Vault node and test access with a non-production identity.
3. Decide who creates the key, whether its exportability matches backup policy, and how the HSM recovers it.
4. Configure the seal, protect the PIN, and verify each node reaches the intended key.
5. Initialize Vault, distribute recovery shares through approved custody, and test a controlled restart.
6. Confirm auto-unseal and verify recovery shares cannot replace HSM access.
7. Test an HSM outage and restoration outside production. Record alerts and restoration authority.

Each node needs a working seal integration. A successful active-node test does not prove the standby has the library, network path, PIN, or slot. Validate rolling maintenance one node at a time. Assess a DR secondary independently; it can use a different seal configuration, while local mounts and other unreplicated items still need attention.

### Case evidence and decision

:::predict After restart, HSM-backed Vault nodes cannot complete seal operations; storage is healthy and the HSM device reports unavailable on one site. What does the evidence prioritize?
Prioritize the seal and HSM dependency path, not storage. Healthy storage does not let a sealed node complete operations that depend on the configured seal. Compare device reachability, client library and configuration health, and status from the other site. Determine whether failure is isolated to one network path or shared by the device service. Do not repeatedly restart every node or assume Shamir shares are the recovery method for an HSM-sealed deployment. Follow the supported integration procedure and preserve device and Vault logs. The incident record should distinguish inability to access the seal from data-store failure. After service returns, validate seal behavior and intended root-key operations in the approved test scope. HSM-backed sealing improves key handling but makes the HSM, client, credentials, and network part of availability design.
:::

:::warning Common pitfalls
- Treating recovery keys as a replacement HSM. They authorize selected operations but cannot decrypt the root key for unseal.
- Assuming HSM use removes all key custody work. PIN protection, HSM backups, key labels, and device recovery remain operational responsibilities.
- Deleting an old HSM key immediately after changing its label. Older ciphertext may still depend on that key until rewrap completes.
- Copying a production PIN into a Vault configuration repository. Use a protected runtime mechanism and limit who can inspect the service environment.
- Testing only the active node. Standbys and DR clusters need their own library, identity, network, and key validation.
- Calling a single HSM highly available. Analyze device, network, power, credential, and maintenance failure domains.
:::

:::exam-lens Exam focus
- Explain that HSM auto-unseal delegates root-key decryption to a trusted cryptographic device.
- Recognize PKCS#11 auto-unseal as a Vault Enterprise capability with deployment dependencies.
- Distinguish recovery keys from Shamir unseal keys and understand their limits.
- Identify HSM key backup and availability as part of Vault disaster recovery planning.
- Explain why seal changes and key rotation require old key availability and rewrap monitoring.
:::

## Summary

- Vault encrypts stored data through a keyring, root key, and seal mechanism.
- PKCS#11 HSM auto-unseal reduces manual unseal work but makes HSM access a startup dependency.
- Recovery keys authorize selected operations; they cannot unseal Vault without the seal mechanism.
- Decide how HSM keys are created, backed up, and recovered before production initialization.
- Validate every node and secondary cluster, not only the active node.
- Keep old keys available until rewrapping proves that ciphertext no longer needs them.
