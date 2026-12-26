---
id: vaultadv-l-003
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-1b
lang: en
title: Harden the Vault host and service boundary
summary: Reduce exposure by controlling the Vault process, host resources, and network paths.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/production-hardening
  title: Production hardening (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Use a dedicated, unprivileged service account
  - Use end-to-end TLS
- url: https://developer.hashicorp.com/vault/docs/configuration/listener/tcp
  title: TCP listener configuration (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Specifies if TLS will be disabled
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
A regional healthcare provider is preparing a production Vault cluster after an internal review found that its service runs as root and its load balancer terminates TLS before forwarding requests over plain HTTP. The change ticket also shows that the Vault account can edit its own binary and configuration. The platform team needs a hardening plan that preserves the approved API path while reducing host and transit exposure.
:::

## What you need to know

### Treat the process as a security boundary

Vault should run under a dedicated unprivileged service account. This limits the damage available to a compromised process and avoids granting the Vault daemon general host administration rights. The account needs access to its data directories and any file audit logs it writes. It should not be able to replace its executable or modify the configuration that defines its own security posture. Keep package ownership and configuration deployment in a separate administrative path, such as a controlled system package or configuration-management process.

Least privilege applies to directories as well as users. A service account that cannot edit the binary but can write into its parent directory may still replace it. Review ownership, group membership, directory permissions, service unit settings, and plugin paths together. Grant write access only where runtime behavior requires it. An operator should be able to explain why each writable path exists.

### Protect memory and host resources

Vault processes sensitive material in memory. Swap can move memory pages to disk, creating another place where sensitive data may persist. HashiCorp recommends disabling swap for production, with extra emphasis for Integrated Storage. Core dumps can also expose encryption keys. On Linux, a service manager can set `LimitCORE=0` to prevent core dumps for the Vault service. Host-specific controls should be confirmed against the operating system and service manager used in the deployment.

Resource limits are operational controls, not merely security decorations. A file descriptor ceiling that is too low can prevent Vault from accepting connections or opening storage and audit files under load. Review the host's process limits before production, then monitor errors that indicate exhaustion. Avoid applying arbitrary high values without checking operating-system limits and workload behavior.

Memory locking requires a deliberate choice. `mlock` prevents sensitive pages from being swapped, but Integrated Storage uses memory-mapped files. Vault documentation explains that locking those mappings can cause the dataset to occupy resident memory and lead to out-of-memory conditions as data grows. For Integrated Storage, `disable_mlock` must be explicitly configured, and the documentation strongly recommends disabling mlock for this storage mode. That does not make swap harmless: disable swap or use encrypted swap to reduce exposure of other sensitive memory. For non-Raft storage, do not disable mlock casually. Consider available memory, platform support, and the consequence of a host-level swap event.

### Keep every network segment protected

Production Vault traffic should use TLS end to end. If a load balancer or reverse proxy sits in front, encrypt the client-to-proxy path and the proxy-to-Vault path. Also protect connections to external storage and other services. A single TLS connection that ends at a proxy does not protect the next network segment. Certificate identity, trust roots, renewal, and health checks must match the path that clients actually use.

The TCP listener assumes TLS unless `tls_disable` is explicitly set. Keep that setting false or omit it according to the chosen configuration format and version. Do not copy a development listener stanza into production without checking its address, certificate paths, and TLS settings. Bind addresses should expose the API only on intended interfaces. Firewall rules should limit inbound sources to client networks and required infrastructure. Egress should be limited to services Vault must reach, such as its storage backend or seal provider.

Configuration files deserve review as a set. Vault configuration merging can be non-deterministic when conflicting values are distributed across files. Keep merged settings consistent and make the service startup configuration explicit. File permissions must be correct before Vault starts, especially for files containing key material or credentials. Prefer standard input for sensitive CLI values because command-line arguments can enter shell history or be visible to local users.

## How it works in practice

For the healthcare provider, record a change plan before touching the cluster. First, identify the service account, Vault executable, configuration directories, data path, audit path, and plugin directory. Check which identity owns each path and whether the Vault account can write to executable or configuration locations. Remove unnecessary write permissions through the team's host configuration process, then confirm Vault can still write its intended storage and audit destinations.

Next, update the service definition under change control. The following is an illustrative systemd hardening fragment. Merge it with the unit's existing settings rather than replacing required service directives:

```ini
[Service]
User=vault
Group=vault
LimitCORE=0
```

The account name must match the host's provisioned service identity. Validate that the data and audit directories are accessible to it, and that the binary remains owned by the deployment administrator. Restart only during the approved window. After restart, check the service status and Vault health endpoint, then confirm an authenticated test client can make its normal request.

For Integrated Storage, review the memory decision against the documented behavior and actual host capacity. An illustrative HCL fragment might include:

```hcl
storage "raft" {
  path    = "/var/lib/vault"
  node_id = "vault-a"
}

disable_mlock = true
```

This fragment is not a full cluster configuration. The path, node ID, cluster addresses, and listener must fit the deployment. Ensure swap is disabled or encrypted under the host standard. Confirm memory headroom using production-like data volume, not just an empty test server. Track resident memory and storage growth during the rollout.

Then inspect the listener. A production listener should use the approved certificate and private key, and its network route should remain encrypted through any proxy tier. Confirm the proxy validates Vault's certificate and Vault trusts only the intended upstream clients where mutual TLS is part of the design. Test from an authorized client network and an unauthorized network. The latter should fail at the network boundary, not receive a successful plaintext API response.

Close the ticket with evidence: effective service identity, file ownership, core-dump setting, swap posture, effective listener configuration, certificate chain test, and firewall rule review. Redact tokens and key material from logs and attachments. A successful process start alone does not demonstrate that the full boundary is hardened.

## Comparison

| Control | Main exposure reduced | Operational check |
|---|---|---|
| Unprivileged service account | Host privilege escalation | Confirm binary and config are not writable by the service |
| End-to-end TLS | Interception on any network segment | Verify each hop, including proxy-to-Vault |
| Disabled swap and core dumps | Sensitive memory copied to disk | Check host and service settings after deployment |
| Restricted firewall paths | Unneeded reachability | Test from approved and unapproved source networks |

```oca-lab
{
  "id": "vault-advanced-l-003-boundary-diagnosis",
  "type": "branch",
  "title": "Diagnose a client path failure",
  "prompt": "Use the source subnet and listener evidence to isolate the failed layer.",
  "start": "path",
  "nodes": {
    "path": {
      "prompt": "Vault health succeeds locally. Clients from subnet B fail TLS validation; DNS resolves to the configured endpoint, and the listener certificate name does not match that endpoint. What should be checked first?",
      "choices": [
        {
          "label": "Compare the endpoint name with the listener certificate identity and correct the specific mismatch.",
          "next": "confirm",
          "verdict": "best",
          "outcome": "The observed TLS failure is addressed at its source",
          "explain": "The evidence identifies a certificate name mismatch. Local health does not validate the client TLS path, and a broad firewall rule cannot fix certificate identity."
        },
        {
          "label": "Allow every source network through the firewall and disable client certificate checks.",
          "verdict": "avoid",
          "outcome": "The boundary is widened while TLS validation is bypassed",
          "explain": "Neither action resolves the name mismatch. It also removes a useful security check and obscures the actual cause."
        }
      ]
    },
    "confirm": {
      "prompt": "After correcting the certificate name, clients still cannot reach the listener. Route testing from subnet B shows the destination port is blocked by one scoped firewall rule. What is the next action?",
      "choices": [
        {
          "label": "Replace the certificate again without changing network policy.",
          "verdict": "avoid",
          "outcome": "The remaining reachability failure persists",
          "explain": "TLS identity now matches, but route evidence identifies a separate network block."
        },
        {
          "label": "Allow only the required client source to the Vault listener, then repeat TLS and health checks from subnet B.",
          "verdict": "best",
          "outcome": "Reachability is restored with a narrow rule",
          "explain": "A scoped rule addresses the measured block while retaining TLS validation and the intended service boundary."
        }
      ]
    }
  }
}
```

## Worked case review

A host hardening change is followed by intermittent client failures. The service runs under a dedicated unprivileged account, Vault listens with TLS, and the reverse proxy health check succeeds locally but fails from the application subnet. One engineer proposes loosening the firewall for every source; another suspects the listener certificate or an incorrect advertised address. Compare evidence before changing the boundary. Confirm the configured listener address and TLS settings, then test name resolution, route, and certificate trust from the affected client segment. Review host firewall and proxy rules for the specific destination and source. If the certificate name does not match the endpoint used by clients, broadening ingress cannot repair certificate validation. If the route is blocked, replacing the certificate cannot repair reachability. Keep diagnostics free of tokens and avoid disabling TLS checks as a workaround. Resolve the specific mismatch, then rerun the same health and application request from the user’s network path. Record which layer failed and the narrow change made. The goal is to preserve end-to-end TLS and a deliberate service boundary while restoring the exact required path.

:::predict Clients in one subnet cannot connect, while a local health check succeeds. What evidence should be compared before expanding firewall access?

Compare the client route and name resolution, listener address, TLS certificate name and trust, and the scoped firewall or proxy rule from that subnet. Local success does not establish client reachability, and an all-source rule would conceal the failing layer.
:::

:::warning Common pitfalls
- **Leaving the process as root for convenience.** Provision a service identity and grant only the runtime paths it needs.
- **Protecting only client-to-proxy traffic.** Keep TLS on the proxy-to-Vault segment and other Vault connections.
- **Assuming the account cannot replace a binary because the file is read-only.** Review parent directory ownership and write permissions too.
- **Disabling mlock without considering swap.** For Integrated Storage, assess memory-mapped file behavior and separately protect swap.
- **Treating a healthy status as proof of hardening.** Verify effective permissions, listener behavior, and network policy independently.
:::

:::exam-lens Exam focus
- Choose a dedicated unprivileged service account and limit its writable paths.
- Trace TLS across every proxy and storage segment.
- Evaluate mlock, Integrated Storage, memory pressure, and swap as related decisions.
- Recognize core dumps, host limits, and firewall rules as production controls.
:::

## Summary

- Run Vault as a dedicated unprivileged identity.
- Keep the executable and configuration outside the service account's write access.
- Use TLS on every network segment that carries Vault traffic.
- Control swap and core dumps because sensitive material exists in memory.
- Validate effective host and network settings after a controlled restart.
