---
id: vaultadv-l-024
exam: vault-advanced
exam_version: Vault 1.16
objective_ids:
- vault-advanced-3b
lang: en
title: Assess Vault security boundaries in Kubernetes
summary: Evaluate how pod tenancy, TLS, process privileges, memory handling, and shared cluster services affect
  Vault's threat model.
origin: ai-draft
sources:
- url: https://developer.hashicorp.com/vault/tutorials/kubernetes/kubernetes-security-concerns
  title: Vault on Kubernetes security considerations (HashiCorp)
  checked: '2026-12-13'
  expect:
  - End-to-End TLS
  - Turn Off Core Dumps
  - Don't Run as Root
- url: https://developer.hashicorp.com/vault/docs/concepts/production-hardening
  title: Production hardening (HashiCorp)
  checked: '2026-12-13'
  expect:
  - Disable core dumps
  - Disable swap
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
A healthcare provider runs Vault servers as pods on a shared Kubernetes cluster. A security review finds that a mesh sidecar terminates TLS before traffic reaches Vault, the container entrypoint is overridden in one Helm values file, and several teams can schedule workloads on the same worker nodes. The platform owner must decide whether the deployment still meets Vault's security assumptions and which controls need to change before storing production credentials.
:::

## What you need to know

### Kubernetes changes the host boundary

Vault protects sensitive data and its process memory contains material that could expose encryption keys. HashiCorp's production hardening guidance assumes a VM-style deployment in which Vault is the main process on a machine. In Kubernetes, the node is shared infrastructure and the pod is not the whole security boundary. A privileged or compromised neighbor, node administrator, container escape, or debugging feature can weaken isolation. Treat cluster administrators and node access as highly trusted roles.

Multi-tenancy therefore needs an explicit design. Separate namespaces organize Kubernetes objects, but they do not by themselves create dedicated nodes or eliminate all shared kernel and control-plane risks. A cluster with unrelated tenant workloads can increase the consequences of a node-level compromise. Use dedicated clusters or node pools where the risk model requires stronger separation, then restrict who can schedule on those nodes. Also review storage dependencies. A shared Consul server cluster accessible to unrelated tenants can undermine the expectation that Vault's storage is isolated.

### Preserve TLS end to end

Vault should use TLS in production. If a load balancer, service mesh, or reverse proxy sits in front of Vault, terminating TLS there and forwarding plaintext to Vault creates an unencrypted segment inside the cluster. Network locality is not a security guarantee. Configure TLS on the Vault listener and ensure intermediaries preserve encrypted transport, or use a mutually authenticated design that protects each hop. Clients must validate the server certificate and name so they do not send credentials to an impostor endpoint.

TLS does not replace authorization or network controls. A valid certificate protects the connection endpoint, while Vault policies determine the client's permitted operations. Limit network paths to the API ports and administrative interfaces actually required. Restrict access to pod exec, ephemeral debug containers, node shells, and secret-bearing volumes because these can expose runtime data.

### Process privileges and memory exposure

Vault should run as an unprivileged user. The container supervisor and the Vault process both matter. If the startup command is overridden so Vault starts as root, or the supervisor runs with unnecessary privileges, an escape can carry root-level access onto the worker node. Set security context controls to prevent root execution and avoid adding Linux capabilities without a documented need. Confirm the effective UID in the running container, not just the image metadata.

Core dumps can contain process memory. If an operator or attacker can force a dump and read its file, they may recover sensitive data. Disable core dumps and protect any crash artifacts. Swap can write memory pages to disk, so protect Vault memory from swap according to the deployment model. Kubernetes settings cannot compensate for a node configuration that permits sensitive memory to be written to an inadequately protected device.

Some container platforms restrict capabilities required by a particular Vault storage or memory-locking configuration. Do not silently add privilege to make a chart install. Confirm the chosen Vault storage backend and platform constraints. If the platform rejects `IPC_LOCK`, HashiCorp's Kubernetes guidance notes that the resulting image cannot be used with integrated storage or those platform restrictions as configured. Choose a supported deployment design and document its tradeoffs.

### Comparison

| Risk area | Weak deployment pattern | Control to verify |
|---|---|---|
| Tenant isolation | Vault shares nodes with arbitrary tenant pods | Dedicated cluster or restricted node placement based on threat model |
| Traffic protection | Proxy decrypts TLS and forwards plaintext | TLS remains protected to the Vault listener |
| Process identity | Entrypoint override starts process as root | Non-root security context and verified runtime UID |
| Memory artifacts | Core dumps or swap expose process pages | Disable dumps and protect memory from swap |
| Storage boundary | Shared backend reachable by unrelated tenants | Restrict backend access and review tenant isolation |

## How it works in practice

The provider pauses the production rollout and reviews the rendered pod specification, not only the Helm values. It checks the Vault container's command, user, capabilities, mounted volumes, service account, host namespace flags, and node selection. The review also inspects the proxy configuration and the Vault listener. A chart value that appears secure can be overridden by a later values file or admission controller, so the resulting pod is the evidence.

A minimal security context pattern includes non-root enforcement:

```yaml
spec:
  securityContext:
    runAsNonRoot: true
  containers:
    - name: vault
      securityContext:
        runAsNonRoot: true
        allowPrivilegeEscalation: false
        capabilities:
          drop: ["ALL"]
```

This fragment is illustrative and must be reconciled with the supported image, chart, storage configuration, and cluster policy. The team must confirm the image can run under the selected user and that required capabilities have not been removed inadvertently. The operational test checks the actual process UID and that Vault can start, unseal, access its backend, and serve TLS without unnecessary privileges.

Next, the network team verifies TLS from a client through every intermediary to the Vault listener. It checks certificate validation and confirms there is no plaintext backend hop. A packet capture in a controlled test environment or a configuration review can establish whether the proxy re-encrypts traffic. The operator then tests a client login and a denied request, because transport encryption does not prove that the policy is narrow.

For node placement, use taints, tolerations, node selectors, and admission controls appropriate to the cluster design. Ensure only the Vault workload and approved operational components can land on the protected nodes. Restrict node shell access and Kubernetes permissions that allow `exec`, pod mutation, or creation of privileged workloads. Back up the Vault data using its supported process, but protect backup access independently from live cluster access.

Finally, verify host-level memory controls, crash-dump handling, and storage isolation with the infrastructure team. Document who can access nodes, persistent volumes, snapshots, and recovery material. A pod-level policy cannot answer these host questions on its own. Record the evidence and schedule a retest after chart, Kubernetes, kernel, or storage changes.

### Case evidence and decision

:::predict The review confirms plaintext between a TLS-terminating sidecar and Vault, a root entrypoint override in one values file, and shared worker nodes. What blocks production approval and what evidence closes the review?
Keep the deployment out of production until TLS is protected through the Vault listener and every intermediary hop, and the running process is verified to use the intended unprivileged identity. The plaintext segment exposes traffic internally, while the entrypoint override invalidates the image-level assumption. Shared nodes remain a separate boundary risk requiring an explicit tenancy decision. Evidence includes rendered deployment configuration, observed process identity in a running pod, client certificate validation, and confirmation that no hop forwards plaintext. Review who can use node shells, pod exec, debug containers, and secret-bearing volumes. Namespace separation alone does not close shared-node risk. The decision record should state remediations, accepted risks, and ownership of node and cluster administration before production credentials are loaded.
:::

```oca-lab
{
  "id": "vault-advanced-l-024-decision",
  "type": "branch",
  "title": "Evidence based operations decision",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "TLS terminates before Vault and an override runs Vault as root. What should block approval?",
      "choices": [
        {
          "label": "Require end-to-end TLS protection and verify effective runtime identity before approval.",
          "verdict": "best",
          "outcome": "Two approval blockers remain visible.",
          "explain": "Check the connection from the proxy to Vault and the process identity after overrides are applied.",
          "next": "second"
        },
        {
          "label": "Approve because TLS exists at the mesh and the image defaults to an unprivileged user.",
          "verdict": "avoid",
          "outcome": "The review misses a clear network segment and a privileged process.",
          "explain": "The image default cannot establish how the deployed process runs."
        }
      ]
    },
    "second": {
      "prompt": "Those gaps are fixed, but workloads still share worker nodes. What closes the remaining review?",
      "choices": [
        {
          "label": "Assume namespace separation proves node risks are isolated.",
          "verdict": "avoid",
          "outcome": "The shared host remains unexamined.",
          "explain": "Namespaces separate resources logically. They do not establish dedicated worker nodes."
        },
        {
          "label": "Document shared-node risk, restrict scheduling and access, and record an explicit isolation decision.",
          "verdict": "best",
          "outcome": "The owner makes an explicit node isolation decision.",
          "explain": "Scheduling controls and access restrictions address the shared host boundary directly."
        }
      ]
    }
  },
  "trademark": "Illustrative Vault operations exercise. HashiCorp and Vault are trademarks of HashiCorp, Inc. OpenCert Academy is not affiliated with or endorsed by HashiCorp."
}
```

:::warning Common pitfalls
- **Treating a namespace as a complete tenant boundary.** Assess shared nodes, cluster administrators, kernel exposure, and storage services.
- **Terminating TLS at an internal proxy.** Confirm encryption continues to the Vault listener.
- **Assuming the container's configured user is effective.** Inspect the rendered workload and running process after all overrides.
- **Allowing core dumps for easier diagnosis.** Disable dumps or protect them as sensitive memory artifacts.
- **Adding privilege to satisfy a platform limitation.** Validate compatible storage and deployment options before relaxing controls.
- **Reviewing only Kubernetes manifests.** Check node access, swap, storage, backups, and debug permissions with their owners.
:::

:::exam-lens Exam focus
- Identify which VM-oriented hardening assumptions need review in a container platform.
- Explain why TLS should remain protected across intermediary hops.
- Assess risks from root processes, core dumps, swap, and shared nodes.
- Recognize that namespaces alone do not guarantee isolation from cluster or node administrators.
- Connect platform constraints such as `IPC_LOCK` with storage and deployment choices.
:::

## Summary

- Kubernetes introduces shared control-plane, node, and runtime boundaries around Vault.
- Preserve TLS to the Vault listener and validate the server identity.
- Run Vault without root privileges and check the effective runtime configuration.
- Core dumps, swap, debug access, and shared storage can expose sensitive material.
- Match cluster and node isolation to the production threat model and verify after changes.
