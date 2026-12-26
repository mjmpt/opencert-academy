---
id: vaultadv-l-004
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-1b
lang: en
title: Make memory and configuration choices safely
summary: Apply hardening controls without creating memory, configuration, or recovery failures.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/docs/concepts/production-hardening
  title: Production hardening (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Consider memory usage when configuring disable_mlock with integrated storage
  - Consider using a separate partition for integrated storage
- url: https://developer.hashicorp.com/vault/docs/configuration
  title: Vault configuration parameters (HashiCorp)
  checked: '2026-12-13'
  expect:
  - You must set an explicit value for disable_mlock if you use integrated storage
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
A media company is moving Vault from a small pilot to a production cluster using Integrated Storage. A rehearsal filled the host's data volume and caused writes to fail, while a separate sizing test showed memory pressure when the Raft dataset grew. The operations lead must correct the storage and memory plan without weakening protection for sensitive memory or allowing operators to start Vault with ambiguous configuration.
:::

## What you need to know

### Understand the mlock and Integrated Storage tradeoff

Vault uses memory to handle sensitive material. On supported UNIX-like systems, `mlock` prevents the operating system from swapping locked pages to disk. That reduces one exposure path, but it affects how memory-mapped files behave. Vault's Integrated Storage uses BoltDB to track Raft state. The configuration documentation says mlock does not interact well with memory-mapped files in this arrangement. Locked mappings can cause the dataset to load into resident memory, which can create out-of-memory conditions as the dataset grows.

For this reason, Vault requires an explicit `disable_mlock` value when Integrated Storage is configured, and the documentation strongly recommends disabling mlock with Integrated Storage. This is a storage-specific operational choice, not a general rule to turn off memory locking everywhere. Disabling mlock allows the operating system to swap sensitive pages. The production hardening guidance recommends disabling swap; when swap cannot be eliminated, encrypted swap limits exposure if pages reach disk. Make the two decisions together and document the host control that enforces the selected posture.

For a deployment without Integrated Storage, do not assume that disabling mlock is beneficial. HashiCorp does not recommend disabling it for deployments that do not use Integrated Storage, unless the system uses encrypted swap or no swap. If mlock is enabled, the Vault executable and plugin executables need permission to invoke the syscall. On Linux, capabilities can grant that permission without running Vault as root. The same consideration applies to each separate plugin process.

### Protect the storage volume and configuration inputs

Integrated Storage data needs a predictable filesystem and capacity boundary. HashiCorp recommends considering a separate partition for Integrated Storage so that Vault consumption cannot exhaust unrelated system storage. A separate volume also makes the capacity alert and recovery plan easier to reason about. It does not replace backups, replication, or tested recovery procedures. Monitor free space and growth, and define thresholds that trigger action before writes fail.

Vault configuration can be supplied through multiple files, but conflicting values across merged files create risk because merging is non-deterministic. A process may start with a value that differs from an operator's assumption. Keep effective settings consistent, use an explicit startup configuration path, and review the complete set of files as one change. Configuration management should render predictable permissions before Vault starts. Protect private keys, credentials, and files containing sensitive settings from unrelated users.

A production change should separate runtime permissions from deployment permissions. Vault needs write access to its storage and any file audit destinations it uses. It should not be able to modify its own executable or security configuration. The deployment system can own and update those files under a reviewed release process. This reduces the chance that a compromised Vault process can alter the controls meant to contain it.

### Plan for observable, controlled operation

A hardening decision is complete only when it has an observable verification step. For memory, capture the configured `disable_mlock` value, swap posture, resident-memory behavior, and capacity assumptions. For storage, capture the mount point, ownership, available space, and alert threshold. For configuration, record the startup argument and the intended effective values. Avoid placing secret values in change records. The record should contain paths, settings, and verification outputs, not tokens or private key contents.

Use a maintenance window when changes require restart or affect the storage path. Before the window, confirm the cluster has the expected peer state and that the team has a tested recovery route. During the window, change one class of control at a time where practical. After restart, check Vault health, peer status, storage access, and a representative authorized read. A process that starts successfully can still have insufficient memory reserve or a storage mount that is nearing exhaustion.

## How it works in practice

For the media company, begin by calculating expected Raft data growth from observed retention and workload, then compare it with the dedicated filesystem capacity and available headroom. The number should come from the deployment's own storage observations and retention requirements, not a generic limit. Place the Raft path on the dedicated mount, ensure the Vault service account owns only the runtime data directory, and ensure the deployment administrator owns the executable and configuration.

An illustrative configuration fragment is:

```hcl
storage "raft" {
  path    = "/srv/vault-raft"
  node_id = "media-vault-1"
}

disable_mlock = true
```

This fragment demonstrates only the storage path and explicit memory-locking choice. A real HA configuration also needs appropriate listener and cluster settings. Confirm `/srv/vault-raft` is mounted before Vault starts. If the mount is absent, a service could otherwise create a directory on the root filesystem and consume space in the wrong location. The systemd unit or deployment tooling can express a mount dependency, but validate the exact mechanism on the host distribution.

For the host, verify swap is disabled as the baseline hardening recommendation. If policy requires swap, verify that it is encrypted and that the key lifecycle is managed independently of the Vault data it protects. Set the core dump limit to zero through the service manager. Confirm the service account does not have permission to change these host controls. Use production-like data volume in the rehearsal and observe memory usage over time; an empty Raft store does not represent the steady state.

Next, make configuration loading deterministic. Keep the listener, storage, and seal-related files in a documented configuration set. Search for duplicate settings before a deployment, and ensure the files agree. The service startup command should identify the intended configuration location. Have the deployment pipeline validate file ownership and mode before restart. Do not copy credential-bearing configuration into a broadly readable log or ticket.

During the change window, drain or coordinate client traffic according to the cluster procedure. Restart one node at a time only if the cluster's documented maintenance process allows it. After each node returns, inspect health and peer status before continuing. Check the filesystem mount and free-space alert, memory pressure, and audit device availability. If any node fails to rejoin, stop the rollout and follow the tested recovery procedure rather than repeating restarts blindly.

Close the change with the observed values and follow-up owner. Include the mount path and capacity alert, effective memory-lock setting, host swap and core-dump posture, service identity, and successful health check. State what was tested and what remains a monitored risk. Do not report only that the configuration file was edited; operational evidence is what demonstrates that the running service matches the approved design.

## Comparison

| Choice | Benefit | Cost or risk | Suitable control |
|---|---|---|---|
| mlock enabled without Integrated Storage | Reduces paging of locked sensitive pages | Requires syscall permission for Vault and plugins | Grant narrowly and test service startup |
| mlock disabled with Integrated Storage | Avoids locking memory-mapped Raft data into RAM | Other sensitive pages may be swapped | Disable swap or encrypt it |
| Shared filesystem for Raft and host | Simple initial layout | Vault growth can consume system space | Separate partition and alert on capacity |
| Multiple conflicting config files | Allows file-based composition | Non-deterministic merge results | Keep settings consistent and review together |

## Worked case review

A node restarts after the operating system reports memory pressure. The change record shows `disable_mlock` was enabled during an earlier deployment, and integrated storage data shares the same filesystem as routine logs. The application team argues for adding RAM immediately; the storage owner worries that a full disk could affect service recovery. Both explanations are plausible, so establish the failure mode from host metrics and service logs before selecting a remedy. Compare peak resident memory, configured limits, swap behavior, filesystem free space, and the timing of the restart. If memory pressure is real, estimate the working set and test a resource adjustment under expected load. If storage is the limiting factor, separate the storage capacity and monitoring concern from memory tuning. Disabling memory locking has operational implications and must be considered with the platform’s memory and storage behavior, not copied from another host. Keep a configuration backup and make one controlled change at a time. Validate restart behavior, service health, and disk monitoring after the change. The ticket should explain which evidence ruled out the competing cause and include a rollback trigger.

:::predict The node restarted during a period of reported memory pressure, and storage shares a filesystem with logs. What should the operator establish before changing memory settings?

Correlate the restart with memory and filesystem metrics and service logs. The operator must identify whether memory pressure, storage exhaustion, or another event caused the restart before changing `disable_mlock` or resource limits.
:::

:::warning Common pitfalls
- **Treating `disable_mlock` as a universal hardening toggle.** Make the choice based on storage mode and swap controls.
- **Disabling mlock but leaving unencrypted swap enabled.** That can expose sensitive pages on disk.
- **Putting Raft data on the root filesystem without a capacity boundary.** Use a dedicated partition and monitor it.
- **Assuming the last configuration file wins.** Conflicting merged settings may not resolve in a predictable order.
- **Checking configuration without checking the running host.** Verify mount, permissions, memory, and effective service settings after deployment.
:::

:::exam-lens Exam focus
- Explain why Integrated Storage changes the mlock decision.
- Pair disabled mlock with an explicit swap protection plan.
- Use a separate storage partition to reduce the impact of Vault filling a filesystem.
- Identify non-deterministic configuration merging as a deployment risk.
:::

## Summary

- Integrated Storage and memory-mapped files make mlock a special case.
- Explicitly configure `disable_mlock` when using Integrated Storage.
- Protect swap and core dumps because sensitive data exists in process memory.
- Separate Raft capacity from general host storage and monitor growth.
- Review merged configuration as one consistent deployment input.
