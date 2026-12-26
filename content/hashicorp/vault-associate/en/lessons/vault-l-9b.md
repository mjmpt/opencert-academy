---
id: vault-l-9b
exam: vault-associate
exam_version: Vault Associate 003; Vault 1.19
objective_ids:
- vault-9b
title: Explain Vault Secrets Operator capabilities
summary: Use VSO custom resources to synchronize Vault secrets into Kubernetes Secrets,
  and plan access, refresh, and workload rotation.
origin: ai-draft
lang: en
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
sources:
- url: https://developer.hashicorp.com/vault/docs/deploy/kubernetes/vso
  title: Vault Secrets Operator | HashiCorp Developer
  checked: '2026-12-12'
  expect:
  - The Vault Secrets Operator operates by watching for changes to its supported set
    of Custom Resource Definitions (CRD).
  - The operator writes the source secret data directly to the destination Kubernetes
    Secret
  - Automatic secret drift and remediation
- url: https://developer.hashicorp.com/vault/docs/deploy/kubernetes/comparisons
  title: Kubernetes integrations comparison | HashiCorp Developer
  checked: '2026-12-12'
  expect:
  - Vault Secrets Operator synchronizes secrets from Vault to native Kubernetes Secrets
  - Vault Agent Injector
  - Vault Secrets Store CSI provider
- url: https://developer.hashicorp.com/vault/docs/deploy/kubernetes/vso/api-reference
  title: Vault Secrets Operator API Reference | HashiCorp Developer
  checked: '2026-12-12'
  expect:
  - By default, the Operator resyncs the secret on a schedule based on the lease duration
    or RefreshAfter.
  - RolloutRestartTarget provides the configuration required to perform a rollout-restart
    of the supported resources upon Vault Secret rotation.
---

:::brief Scenario
A payments team is moving a service from virtual machines to Kubernetes. The application already reads credentials from a Kubernetes Secret mounted as a file, and the platform team wants Vault to remain the source of truth. A database password rotates in Vault, but the application cannot reload its configuration without a pod restart. During a pilot, an engineer edits the destination Kubernetes Secret by hand to recover a failed deployment. The cluster now has a value that does not match Vault, and nobody knows whether the application has the old password or the new one.

The platform team can use Vault Secrets Operator (VSO) to watch a declared secret resource, retrieve the configured value from Vault, and reconcile a destination Kubernetes Secret. The design must account for the full path: workload authentication, Vault policy, operator reconciliation, Kubernetes API access, Secret storage and access, and application reload. VSO automates synchronization. It does not erase the security and lifecycle decisions at either end.
:::

## What you need to know

### VSO connects Vault data to Kubernetes workflows

VSO is a Kubernetes operator. An operator watches Kubernetes API objects and repeatedly works to make actual state match declared state. VSO watches its supported custom resource definitions (CRDs). A CRD gives the operator the details needed to connect to a secret source and describe a destination. For Vault-backed resources, VSO reads from Vault and writes the source data into a Kubernetes Secret. An application can then use ordinary Kubernetes Secret consumption mechanisms, such as a Secret volume or environment variable reference.

The important distinction is where the application gets its value. With VSO synchronization, the application reads a Kubernetes Secret, not a Vault API response. That can suit teams with existing Kubernetes deployment patterns and applications that should not implement Vault authentication. It also means the secret value is present in Kubernetes as a Secret object. Kubernetes Secret access controls, API audit, encryption-at-rest configuration, namespace boundaries, backup handling, and pod permissions remain relevant. The word “Secret” is a resource type, not a guarantee that every cluster has encrypted storage or least-privilege access configured.

VSO needs an authentication arrangement to access Vault. The operator or a configured Vault connection authenticates using a supported method, and Vault policies decide which paths that identity can read. Kubernetes RBAC controls who can create or change the VSO custom resources and who can read the resulting Kubernetes Secret. These are separate authorization planes. A Vault policy cannot restrict a Kubernetes user who can read the synchronized Secret, and Kubernetes RBAC does not grant the operator access to arbitrary Vault paths.

### Reconciliation, drift, and rotation

The custom resource expresses the desired source and destination relationship. VSO reconciles it over time. If the source value changes or the destination drifts from the desired state, the operator can update the destination Secret. Reconciliation is the key reliability property: an ad hoc manual edit is not the lasting fix when the declared source remains different. The controller may restore the Vault-derived value on a later sync.

Refresh behavior depends on the secret type and its lease information. The API reference describes a schedule based on lease duration or `refreshAfter`; a configured `refreshAfter` is relevant when the engine response does not provide a lease TTL. A source lease duration greater than zero takes precedence over that setting. Some Vault Enterprise configurations can enable instant updates through Vault event notifications. Events can reduce update delay, but HashiCorp still recommends a refresh interval because event delivery is not guaranteed. Avoid promising a fixed propagation time unless the source type, operator configuration, and failure behavior support that promise.

Updating a Kubernetes Secret does not prove that the running process has adopted the new value. A process that reads a mounted file may need to reopen it, and an application that reads credentials only at startup may need a restart. VSO supports rollout restart targets for supported workload kinds when an application cannot dynamically reload a rotated value. That restart is part of the application lifecycle design. It does not make an invalid credential valid, guarantee readiness, or replace health checks and rollout controls.

### Choose the integration by the delivery boundary

VSO is one of several Kubernetes integrations for Vault. The comparison depends on what the workload should see and where the value should exist. VSO commonly fits teams that prefer a Kubernetes Secret and native Secret consumption. The Vault Secrets Store CSI provider is useful when the design calls for a volume mount and avoiding a synchronized Kubernetes Secret object. Vault Agent Injector adds an Agent container to a pod and can render secrets into files, which is useful when a workload needs that file-oriented pattern. These tools have different deployment, storage, and operational characteristics, so choose based on the required delivery model rather than treating them as interchangeable names for the same feature.

| Integration | Application receives | Main design consideration |
|---|---|---|
| Vault Secrets Operator | A Kubernetes Secret, consumed through Kubernetes patterns | The value exists as a Kubernetes Secret and its access must be governed |
| Vault Secrets Store CSI provider | A mounted volume populated through the CSI integration | Evaluate the mount lifecycle and whether the application reads the mounted file |
| Vault Agent Injector | Agent-rendered files in the pod | Manage Agent configuration, authentication, template output, and file permissions |

VSO can also support a CSI driver mode in documented configurations, which changes the delivery path and feature requirements. The exam distinction to retain is the ordinary VSO synchronization behavior: reconcile custom resources and copy secret data into Kubernetes Secret objects. A question that explicitly requires avoiding Kubernetes Secret objects may point toward a CSI-based delivery choice rather than the standard Secret sync flow. Check the relevant product version and feature prerequisites before relying on a particular deployment mode.

### Separate source, destination, and workload responsibilities

The Vault administrator owns the source path, policy, auth method, and secret engine behavior. The Kubernetes platform team owns the operator installation, CRDs, deployment permissions, and cluster-side controls. The application team owns correct consumption and reload behavior. A working integration requires all of them. A successful Vault read by the operator is not proof that the application can read the Kubernetes object, and successful Secret creation is not proof that the application has refreshed its database connections.

Treat the destination as another copy of sensitive data. Limit Secret read access to the workload namespace and the identities that need it. Avoid broad permissions such as allowing every developer or every pod in a cluster to read all Secrets. Consider how backups, support bundles, debugging commands, CI logs, and environment-variable inspection may expose values. When the data is mounted as files, use a read-only mount where appropriate and avoid copying it into an image or a shared writable volume. When an application uses environment variables, account for process and diagnostic visibility.

## How it works in practice

Suppose Vault stores the application’s static configuration in KV version 2 at `kv/data/payments/prod`. The operator has a Vault connection and an identity with read access to the intended path. The following example illustrates the shape of a `VaultStaticSecret` resource. Exact API versions and fields depend on the installed VSO release, so use the documentation matching the cluster’s deployed version before applying a manifest.

```yaml
apiVersion: secrets.hashicorp.com/v1beta1
kind: VaultStaticSecret
metadata:
  name: payments-db
  namespace: payments
spec:
  vaultAuthRef: payments-vault-auth
  mount: kv
  type: kv-v2
  path: payments/prod
  destination:
    name: payments-db
    create: true
```

The resource identifies the Vault auth configuration, the mount and secret path, and the Kubernetes Secret destination. It does not embed the password. Keep the Vault credential material and connection configuration in the approved auth resources, not in an application manifest or source repository. Limit the operator identity’s Vault policy to the required path. The example is illustrative, and field requirements can vary across VSO releases and configuration choices.

Use a simple flow review before rollout:

1. Confirm the operator can reach the intended Vault address with TLS verification configured for the environment.
2. Confirm its authentication method resolves to the intended Vault identity and that the policy grants read access only to the required source.
3. Apply the custom resource in the application namespace and inspect its status and Kubernetes events for reconciliation errors.
4. Verify that the destination Secret exists and contains only the intended keys. Do not print secret values into a terminal transcript or CI log.
5. Confirm the Deployment references that Secret and that the pod receives the expected key names.
6. Rotate a test value in Vault, wait for the configured refresh behavior, and confirm the Kubernetes Secret changes.
7. Verify the application adopts the new credential. Configure a rollout restart target if the app cannot reload it, then check readiness and the application’s database connection.

For example, the source may initially contain a username and password. A later Vault update changes only the password. VSO reconciles the Kubernetes Secret from the source. If the pod consumes the Secret through environment variables, a running process generally does not receive a changed environment just because the Secret object changed; a new pod is needed. A Secret volume can update through Kubernetes behavior, but the process still needs to notice and reopen the changed file. This is why the operator’s synchronization success and application rotation success should be separate acceptance checks.

During an outage, inspect operator status, its logs with secret values redacted, Vault authentication and policy errors, source path correctness, Kubernetes events, and destination Secret metadata. If a human edits the destination Secret, treat the edit as temporary troubleshooting state and restore the declared source relationship. Otherwise, reconciliation may overwrite the edit, and the team can lose track of which value is authoritative. Record the observed source version or update time without recording the secret itself.

### Worked diagnostic: the source changed but the Kubernetes object did not

A Vault administrator confirms that a source secret was updated through the approved change. A workload still sees the previous Kubernetes Secret version. The VSO custom resource status reports a synchronization error, while the destination object remains present. Do not copy secret values manually or assume the source update automatically proves the controller can authenticate and reconcile. Review the resource's Vault source reference, authentication configuration, Kubernetes namespace and destination mapping, and the controller's redacted status conditions. Check the relevant permissions and supported refresh behavior for the deployed VSO version. After a narrow correction, verify the resource condition and the destination object's update metadata without logging its data. Then confirm that the consuming workload has adopted the new object according to its own reload behavior.

:::predict The Vault source update is confirmed, but the VSO resource reports a sync error and the Kubernetes object has not advanced. What evidence should guide the next check?
Inspect the resource's source reference, auth configuration, namespace/destination mapping, and redacted controller condition, then check documented permission and refresh behavior. Do not copy values manually. Verify reconciliation and workload adoption separately after correcting the identified layer.
:::


:::warning Common pitfalls
- Assuming VSO removes secrets from Kubernetes. Standard synchronization writes the source data into a Kubernetes Secret, so secure Kubernetes API access and cluster storage.
- Treating Vault ACLs as the only access boundary. Kubernetes RBAC and workload namespace access govern who can read the destination object.
- Assuming a Secret update rotates an application’s live connections. Verify file reload or environment refresh behavior, and use supported rollout restart targets when needed.
- Treating event notifications as guaranteed delivery. Keep a scheduled refresh strategy appropriate to the secret engine and lease behavior.
- Setting `refreshAfter` without checking the source lease. A positive lease duration takes precedence according to the API reference, and static engines may need an explicit refresh interval.
- Fixing drift by hand in the destination. Correct the Vault source or resource configuration, then let reconciliation restore the declared state.
:::

:::exam-lens Exam focus
- Explain that VSO watches custom resources and synchronizes Vault secret data into Kubernetes Secrets.
- Trace authentication and Vault policy separately from Kubernetes RBAC and workload access.
- Distinguish VSO synchronization from CSI volume delivery and Agent-rendered file delivery.
- Reason about refresh schedules, leases, event-based updates, drift remediation, and application reload.
- Identify the Kubernetes Secret as an additional sensitive copy that requires access and storage controls.
:::

## Summary

- VSO is a Kubernetes operator that reconciles supported custom resources describing secret synchronization.
- In its standard flow, VSO reads from Vault and writes the data to a Kubernetes Secret for the workload.
- Vault authentication and policy control source access; Kubernetes RBAC controls access to the destination.
- Refresh and rotation depend on lease data, configured refresh behavior, and supported event options.
- Updating a Secret does not by itself prove a process has adopted the new value.
- Compare VSO, CSI delivery, and Agent injection by the required application interface and secret storage boundary.
- Test the entire path from Vault source through reconciliation to application readiness without logging secret values.
