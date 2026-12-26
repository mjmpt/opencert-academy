---
id: vault-l-5a
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-5a
lang: en
title: Choose a secrets engine by the credential job
summary: Choose a secrets engine by the credential job. Covers the operational decision,
  lifecycle, and access boundary.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/secrets
  title: Secrets Engines | Vault
  checked: '2026-12-12'
  expect:
  - Secrets engines
  - KV secrets engine
- url: https://developer.hashicorp.com/vault/docs/secrets/kv/kv-v2
  title: Key/Value v2 secrets engine
  checked: '2026-12-12'
  expect:
    - The key/value ( kv ) secrets engine stores and versions arbitrary static secrets stored in Vault physical storage.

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
A software group asks for one Vault mount for three requests: store a deployment setting, issue database logins, and encrypt customer identifiers. The change ticket says “secrets” for all three, but operations differ. The reviewer must select an engine by its API behavior and name the system that owns each lifecycle.
:::

## What you need to know

### Start with the requested operation

Vault secrets engines expose different API behaviors under mount paths. A mount path is a namespace for requests. It is not a permission grant. Policies decide which caller can perform which operations on paths. Therefore, selecting an engine and authorizing its use are separate design decisions.

KV is appropriate when a client needs to write or read values that an operator or another system supplies. It does not create an account in a database or encrypt a record on behalf of an application. The team still decides who changes the value, how clients receive the update, and when old copies are removed. A KV v2 mount can keep versions, subject to its configuration and retention behavior. That history supports recovery, but it does not rotate a password in an external service.

The database secrets engine is for interactions with a supported database system. An operator configures a connection and roles. A client requests credentials for a role, and Vault uses the configured database statements to manage user creation and cleanup. The useful outcome is a database identity associated with a lease. The database must allow the management operations, and the configured role determines the resulting database privileges.

Transit presents cryptographic operations through Vault. The caller submits data to encrypt or asks to decrypt ciphertext. The application stores its own records and ciphertext. Vault manages the named key and enforces the request policy. This keeps key material from being embedded in the application, while plaintext still passes between the service and Vault during operations.

### Include response wrapping in the decision

Response wrapping is a handoff pattern, rather than a replacement for KV, database, or Transit. A caller asks Vault to wrap a response. The recipient receives a single-use token that can be unwrapped to obtain the response. This supports delivery of sensitive material between processes without putting the payload directly in a queue or ticket. The wrapper token is itself a bearer credential. Protect it, deliver it only to the intended recipient, and account for its limited lifetime.

The engine decision should state four things: what action the client needs, where the resulting value lives, which identity calls Vault, and what ends the value's useful life. “Store a password” is incomplete. “A deploy controller reads a maintained registry token from KV, and the service owner rotates it after vendor-side replacement” gives a testable design. “A worker requests a temporary database identity for a reporting role and disposes of it at lease expiry” identifies an engine and operational consequence.

### Compare ownership and dependency

Each option creates a different dependency chain. KV retrieval depends on Vault and on a valid policy path, while the secret's external validity depends on the system that issued it. Database credential generation depends on Vault, database network access, and management grants. Transit encrypt and decrypt requests depend on Vault availability and an authorized key operation. Wrapping depends on token delivery and successful unwrapping before expiry.

These are not interchangeable outage behaviors. An application may cache a KV value, but that is an application decision with a stale-data risk. A database client may continue using a currently valid login but fail to obtain a replacement. A Transit client usually needs a request to Vault whenever it performs the operation. A wrapped response cannot be recovered by treating its wrapper token as ordinary application data.

| Requirement | Engine or pattern | What the application must own |
|---|---|---|
| Read a maintained value | KV | Update coordination and external rotation |
| Obtain a database identity | Database | Lease-aware connection refresh and safe retry |
| Encrypt or decrypt supplied data | Transit | Record mapping, plaintext handling, and restore design |
| Deliver a protected response | Response wrapping | Recipient validation and timely unwrap |

## How it works in practice

For the ticket, separate the three acceptance tests before choosing mounts. The deployment setting passes if the designated workload can read the expected KV path and cannot list unrelated paths. The database requirement passes if a test client receives a role-constrained identity, can perform only the needed query, and sees that identity revoked after the test lease ends. The identifier requirement passes if the application can encrypt a synthetic identifier, persist ciphertext, and decrypt it under a distinct authorized request.

An operator can inventory existing mounts with:

```sh
vault secrets list -detailed
```

The output helps distinguish mount type, path, and options. It does not prove a workload has access. For a new test mount, the team could enable KV v2 with:

```sh
vault secrets enable -path=release-kv kv-v2
```

This changes Vault state, so use a nonproduction namespace or instance and follow the change procedure. Before writing any values, define the policy path and the identity that will authenticate. The database engine needs its own database configuration and role statements. Transit needs a key and operation-specific capabilities. Reusing the KV mount name cannot supply either behavior.

The reviewer records evidence without recording secrets. For KV, save the mount path, policy name, and a successful read of a disposable value. For database issuance, save the role name, lease metadata, and confirmation that cleanup occurred. For Transit, retain request identifiers and success status, not payload bodies or plaintext. The evidence should show that the workflow works while remaining safe to attach to a ticket.

If one test fails, isolate its boundary. A permission denial points first to identity, policy, and path. A database connection error points to engine configuration, network reachability, or database grants. A Transit failure may involve key selection, request encoding, or operation authorization. A timeout does not justify broadening a policy without evidence. Preserve the failing request shape with synthetic input and compare it with the API documentation.

### Diagnostic follow-up

The change request groups three failures under one label, “Vault secrets.” The deployment setting is stored data, the database login is a generated lease, and the identifier operation is a cryptographic transform. Separate the observed API route and expected lifecycle for each request before selecting a mount. Confirm that the KV caller can read its one test value, the database role issues only the reviewed grant and cleans up its test account, and the Transit client handles synthetic ciphertext without exposing plaintext. Do not select one engine merely because all inputs are sensitive. Record the engine owner, consumer identity, and a safe acceptance result for each distinct workflow.

:::predict The ticket asks for a stored deployment setting, a short-lived database login, and identifier encryption. Which evidence should guide engine selection?
Match each observed operation and lifecycle: KV for storing/retrieving a value, database engine for role-based leased credentials with cleanup, and Transit for encryption/decryption while the application stores ciphertext. Validate each separately with synthetic data and a least-privilege identity.
:::

```oca-lab
{
  "id": "vault-l-5a-choose-an-engine-from-",
  "type": "branch",
  "title": "Choose an engine from its lifecycle evidence",
  "prompt": "Separate storage, credential issuance, and cryptographic operations.",
  "trademark": "Illustrative Vault administration exercise based on HashiCorp Vault documentation. OpenCert Academy is independent of HashiCorp.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The ticket requests a stored deployment setting, a generated database identity, and encryption of identifiers. What should be established first?",
      "choices": [
        {
          "label": "Put all three requests on one KV mount because each involves sensitive information.",
          "verdict": "avoid",
          "outcome": "KV cannot provide database account lifecycle or Transit operations by itself.",
          "explain": "Choose from requested operations and ownership."
        },
        {
          "label": "Give one shared application identity access to every mounted engine.",
          "verdict": "avoid",
          "outcome": "Shared broad access obscures duties and increases blast radius.",
          "explain": "Define a narrow identity per consumer workflow."
        },
        {
          "label": "For each request, identify the API operation, data owner, consumer identity, and lifecycle outcome required.",
          "verdict": "best",
          "outcome": "The review separates three different contracts before choosing mounts.",
          "explain": "Sensitive data does not imply the same engine behavior.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The tests confirm KV read, database lease cleanup, and Transit synthetic round-trip are each required. How should the design proceed?",
      "choices": [
        {
          "label": "Select separate KV, database, and Transit contracts, assign least-privilege identities, and record safe acceptance evidence for each.",
          "verdict": "best",
          "outcome": "Each engine matches its operation and lifecycle.",
          "explain": "Keep secrets and plaintext out of the evidence record."
        },
        {
          "label": "Use Transit to store the deployment setting and the database password.",
          "verdict": "avoid",
          "outcome": "Transit performs cryptographic operations; it is not the storage lifecycle for these values.",
          "explain": "Keep value storage and credential issuance distinct."
        },
        {
          "label": "Enable all engines before confirming owners or policy paths.",
          "verdict": "avoid",
          "outcome": "Mount creation alone does not define authorization or lifecycle ownership.",
          "explain": "Document mount, owner, identity, and required paths first."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- Choosing an engine because its name sounds familiar. Translate the request into an API action and match that action to an engine.
- Treating a mount path as an access control. Check the caller's policy separately.
- Assuming KV history changes the source system. A previous version in Vault does not update a remote database password.
- Granting broad database management statements to make issuance work. Restrict statements to the user lifecycle and privileges the application needs.
- Letting the service decrypt merely because it can encrypt. Separate operation permissions where the threat model requires it.
- Putting a wrapping token into a general queue. The token can authorize access to the wrapped response until it is consumed or expires.
:::

:::exam-lens Exam focus
- Map a stated need to stored values, generated credentials, cryptographic operations, or a protected handoff.
- Distinguish mount routing from policy authorization.
- Identify external dependencies that affect issuance, rotation, or recovery.
- Explain which system owns the data and which component manages its lifecycle.
:::

## Summary

- Choose an engine from the operation the client must perform.
- KV stores supplied values, while database engines manage database identities.
- Transit performs cryptographic requests on caller data.
- Response wrapping protects a handoff and requires token protection.
- A mount organizes API paths; policies authorize callers.
- Document lifecycle ownership and test failure behavior with synthetic data.
