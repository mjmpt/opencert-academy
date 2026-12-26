---
id: vaultadv-l-005
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-1c
lang: en
title: Configure an external seal for automatic startup
summary: Configure Vault to use a protected cloud key management service for automatic unsealing, and
  validate the dependency before deployment.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/configuration/seal
  title: seal stanza configuration (HashiCorp)
  checked: '2026-12-13'
  expect:
  - configures the seal type to use for additional data protection
  - The environment variable will take precedence
- url: https://developer.hashicorp.com/vault/docs/configuration/seal/awskms
  title: AWS KMS seal configuration (HashiCorp)
  checked: '2026-12-13'
  expect:
  - All Vault versions support auto-unseal for AWS
  - kms:Encrypt
  - kms:Decrypt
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
A healthcare provider runs Vault Enterprise on three cloud virtual machines in one region. After maintenance, operators must not coordinate manual unseal shares on every node. The security team approves a cloud KMS key, but requires a least-privilege machine identity and a tested recovery process before the seal configuration reaches production.
:::

## What you need to know

### The seal protects the root key

Vault encrypts stored data with an encryption key held in its keyring. The root key protects access to that keyring, and the seal mechanism protects the root key while it is stored. At startup, Vault can read its storage backend while sealed, but it cannot decrypt the stored data until it obtains access to the root key. With the default Shamir seal, operators supply enough key shares to reconstruct the unseal key. With auto-unseal, Vault asks a configured trusted service, such as a cloud KMS, to decrypt the stored root key.

The seal is a security boundary and an availability dependency. If the KMS endpoint is unreachable, the cloud identity is denied, or the key is disabled, Vault may be unable to start unsealed. This is different from a routine secrets-engine outage. Requests that need Vault data remain unavailable until the seal dependency works again. Plan its permissions, network path, key lifecycle, and incident ownership as part of the Vault service.

### Configuration and identity

The `seal` stanza names a supported seal type and its provider-specific values. For AWS KMS, the stanza type is `awskms`, and `kms_key_id` identifies the KMS key or alias. The region can come from the stanza or AWS environment configuration. Authentication can use environment credentials, shared credentials when explicitly configured, or machine role credentials supported by the AWS SDK. Prefer a workload identity or instance role over long-lived access keys in a file. Vault’s configuration reference strongly recommends providing AWS authentication values through environment variables rather than embedding them in the seal stanza.

Vault needs permission to encrypt and decrypt with the selected key, and to describe it. Grant only the actions needed to the identity actually used by the Vault service. Validate both sides of authorization: the identity policy and the KMS key policy or grant. Likewise, successful encryption during a one-time test does not prove the service can use that identity after a restart or credential rotation.

### Recovery keys are not unseal keys

Initialization with auto-unseal produces recovery key shares. They authorize certain quorum operations, such as root token generation or recovery-key rekeying. They do not decrypt the Vault root key and cannot substitute for an unavailable KMS key. Protect the recovery shares separately from the cloud identity and from each other. Treat them as privileged authorization material, but do not describe them as the mechanism that starts Vault.

The KMS key must remain available for the lifetime of the Vault data encrypted under it. A backup does not remove this dependency. If the seal key is permanently deleted or the service cannot recover it, restoring Vault storage alone does not make the encrypted data readable. Protect key deletion and disable operations through approval controls, alerts, and a documented ownership path. Where a provider supports key rotation, follow its documented lifecycle and retain the old key material needed to decrypt existing ciphertext.

### Community and Enterprise distinctions

Auto-unseal with supported cloud KMS providers is available across Vault editions. Some adjacent seal capabilities differ by edition. In particular, seal wrapping is an Enterprise feature and can require the configured KMS service during runtime, beyond the initial unseal. Do not infer that a KMS configuration gives Community Edition Enterprise seal wrapping. The objective asks you to configure auto-unseal, so identify the seal type, service identity, key, and recovery implications separately from edition-specific wrapping features.

| Decision | Shamir seal | External KMS auto-unseal |
|---|---|---|
| Startup action | Operators provide threshold shares to each node | Vault contacts the configured seal service |
| Key dependency | Custody and availability of unseal shares | Availability and authorization of the external key service |
| Quorum material | Unseal shares also authorize certain operations | Recovery shares authorize certain operations |
| Main operational risk | Share coordination and custody failures | KMS, identity, network, or key lifecycle failure |

## How it works in practice

The platform team first creates a dedicated KMS key in the same planned region as the Vault deployment and assigns a service role to the Vault instances. They confirm that role can call the required key actions and that the KMS endpoint is reachable from every node. In a real deployment, secret credentials should be injected through the platform’s identity mechanism. The example uses an alias and a region, not embedded credentials:

```hcl
seal "awskms" {
  region     = "us-east-1"
  kms_key_id = "alias/vault-prod-seal"
}
```

The team keeps the role assignment outside this file and checks the effective AWS identity on the host. A deployment review verifies that the alias points to the intended key in the intended account. It also checks that the key policy permits the Vault role and that organization controls prevent accidental deletion. If Vault runs outside AWS, the team must supply an appropriate supported AWS credential chain rather than assuming instance metadata exists.

Before initializing production, the team uses a non-production Vault cluster and a separate test key. They validate configuration parsing, identity resolution, network access, and an actual restart. They confirm the node returns to an unsealed state without an operator submitting Shamir shares. They also verify that initialization yields recovery shares, store them in the approved custody system, and conduct a controlled quorum operation in the test environment.

For a cluster, each node that starts must be able to use the configured seal. A healthy active node does not prove that a newly replaced standby has the correct role or network route. Test a rolling restart in a maintenance window, observing service health and seal status per node. A standby that cannot access KMS may remain sealed while the active node continues to serve requests, creating a latent failover problem. Keep the seal configuration, role assignment, key identifier, and deployment revision linked in the change record without copying credentials into it.

The incident runbook should distinguish a KMS outage from lost recovery shares. If KMS is temporarily unavailable, restore service access to the configured key and allow Vault to retry or restart according to the operational procedure. If recovery shares are lost, that does not prevent automatic startup, but it can block quorum-authorized operations. If the KMS key is disabled, deleted, or inaccessible permanently, recovery shares cannot reconstruct the root key. Escalate through the cloud key owners and preserve storage and backups while resolving the key problem. Do not attempt an improvised seal migration during an incident.

A change to the seal backend is a migration, not merely a harmless configuration edit. HashiCorp documents migration procedures and backup requirements. Plan downtime where required, verify that both old and new seal mechanisms are available during the supported migration, and follow the procedure for the specific Vault version and edition. The operator should not remove the old key or permissions until migration is verified and all nodes use the target seal.

## Worked case review

After a planned restart, Vault remains sealed even though the seal stanza names the expected cloud key service. The deployment environment also contains a seal-related environment variable, and the service identity recently changed. The team has two competing theories: the configuration file is malformed, or the effective seal settings and external permissions differ from the operator’s assumption. Inspect the effective configuration source first because the environment variable can take precedence. Then verify the Vault host’s identity, access to the configured key, network and TLS path, and the external service response using the supported operational diagnostics. Do not print key material or credentials into the ticket. A configuration that parses does not prove that the service identity can use the key. Conversely, changing cloud permissions without confirming which seal configuration is active may modify the wrong resource. Restore the intended configuration source or narrowly correct the service identity permissions, then conduct a controlled restart in the approved window. Confirm automatic unseal and record the observed dependency and owner. Keep the seal key protected and ensure recovery material is documented separately.

:::predict The seal stanza appears correct, but an environment variable is also set and the service identity changed. What should be checked first?

Determine the effective seal configuration, including the environment variable precedence, then verify the active service identity can use the configured key. A correct-looking file alone does not establish the running configuration or authorization.
:::

:::warning Common pitfalls
- **Treating recovery shares as KMS replacements.** They authorize quorum operations but cannot decrypt the root key when the seal service is unavailable.
- **Embedding static cloud keys in HCL.** Use the platform identity or a protected credential mechanism and check which identity Vault actually resolves.
- **Granting permissions only in one policy layer.** Check the principal policy and the KMS key policy or grant that governs the key.
- **Testing only the active node.** Validate startup access on every cluster member, especially newly provisioned standbys.
- **Deleting an old key after changing an alias.** Retain key material needed for existing encrypted data and follow the provider rotation procedure.
- **Assuming backups remove the dependency.** A storage snapshot still contains data protected by the seal key.
:::

:::exam-lens Exam focus
- Explain how an external seal permits Vault to decrypt its root key at startup.
- Identify the provider key, region, credentials, permissions, and network path required for auto-unseal.
- Distinguish recovery-key quorum authorization from Shamir unseal shares.
- Recognize that loss of the external key can make Vault data unrecoverable even when storage backups exist.
:::

## Summary

- Auto-unseal delegates root-key decryption to a trusted external service.
- The seal stanza, provider identity, key policy, and network access all need validation.
- Recovery keys do not replace the external seal key and cannot unseal Vault by themselves.
- Protect the external key against disablement and deletion for the lifetime of Vault data.
- Test restarts on every node before relying on automatic startup in production.
