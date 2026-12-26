---
id: kcsa-l-014
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-2.8
lang: en
title: Protecting the etcd control-plane datastore
summary: Reduce direct etcd exposure, secure API server connections, protect stored
  API data, and plan recoverable backup operations.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/tasks/administer-cluster/securing-a-cluster/
  title: Securing a Cluster (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Restrict access to etcd
- url: https://kubernetes.io/docs/tasks/administer-cluster/configure-upgrade-etcd/
  title: Operating etcd clusters for Kubernetes (Kubernetes)
  checked: '2026-12-13'
  expect:
  - restrict the access of the etcd cluster to only the Kubernetes API servers
  - Before you start an upgrade, back up your etcd cluster first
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
A healthcare software provider receives an audit finding after a firewall change exposes the etcd client port to a shared operations subnet. The control plane still uses TLS, but several support hosts can reach the endpoint. The cluster team must narrow the network path, verify client authentication, and ensure backup recovery does not expose patient-related configuration data.
:::

## What you need to know

### Why etcd needs a narrow trust boundary

Kubernetes stores API objects in its backing datastore, commonly etcd. That state includes workload definitions, service configuration, and Secret objects. A principal that can write broadly to the Kubernetes etcd keyspace can undermine the control plane. Read access can reveal sensitive state and may support escalation through information available in the datastore. Treat direct datastore access as highly privileged, even when a host is described as an internal administration system.

Ordinary users and controllers should interact through the Kubernetes API server, where authentication, authorization, admission, and audit mechanisms apply. They should not connect directly to etcd for routine cluster operations. Keep etcd on a private network and configure network controls so only the API server hosts can reach its client endpoint. Peer traffic between etcd members should also stay within the intended cluster network. A firewall rule is a meaningful layer, but it does not replace cryptographic client authentication.

### Authenticate and encrypt transport

TLS protects data in transit and lets peers verify certificates. For API server to etcd communication, configure client credentials and a trusted CA. On etcd, client certificate authentication requires clients to present a certificate trusted by the configured CA. The Kubernetes documentation identifies API server flags for its client certificate, key, and CA. Protect private keys, limit file access on control-plane hosts, and manage certificate renewal as an operational task.

Do not confuse encrypted transport with authorization to read or write arbitrary keys. TLS establishes protected communication and authenticated peers. Network isolation reduces which systems can attempt a connection. etcd access control and separate instances or keyspace restrictions may further limit non-control-plane integrations. Each control answers a different question: can a host connect, can it prove its identity, and which operations can it perform?

### Protect data at rest and backups

Encryption at rest for Kubernetes API resources is configured by the API server. When configured for a resource kind, the API server writes encrypted representations to etcd. This protection is separate from TLS, which protects network traffic, and from disk encryption, which protects storage media. It also differs from application-level encryption for files mounted into a container. Confirm which resource types are covered and how keys are held and rotated.

A change to encryption configuration must be coordinated across control-plane API servers. Nodes need compatible configuration so that each server can decrypt data written by another. During key or provider changes, preserve a readable configuration throughout the rollout. After enabling a provider, older stored objects may need to be rewritten through the API to acquire the new encrypted representation, according to the documented procedure. Verify results using the supported method rather than assuming that a successful API-server restart transformed all existing records.

Backups are a separate copy of the datastore and can contain the same sensitive data. Encrypt backups, restrict access to backup storage, and test restoration in a controlled environment. A backup that cannot be restored is not a recovery plan. A restore procedure should identify the etcd version and cluster topology requirements, the snapshot source, certificates, and the point at which API servers are brought back. Keep operational recovery instructions separate from the backup artifact and limit who can read both.

### Availability and change management

etcd is part of the control plane's availability path. An unsafe restore, incompatible upgrade, or exhausted storage can affect API operations. Before maintenance, take and validate a backup according to the documented release-specific procedure. Coordinate with the cluster distribution owner because managed Kubernetes services may operate the datastore on your behalf and may not permit direct access or manual restore.

For self-managed etcd, monitor health and disk capacity, protect peer and client endpoints, and follow supported upgrade steps. Use a maintenance window with a tested recovery plan. Do not run ad hoc key deletion or member changes to clear an application problem. Direct edits bypass API validation and can corrupt the cluster's view.

### Compare the protection layers

| Layer | What it protects | Example control |
|---|---|---|
| Network reachability | Limits which systems can contact etcd | Private subnet and firewall allowlist for API servers |
| Transport identity | Verifies clients and encrypts traffic | TLS client certificates and trusted CA |
| API data at rest | Protects selected resource values stored in etcd | API server encryption configuration |
| Storage media | Reduces exposure from stolen disks or volumes | Host or provider disk encryption |
| Backup copy | Reduces disclosure and supports recovery | Encrypted snapshots, restricted access, restore exercises |

These controls are complementary. For example, encrypting Secret values in the API datastore does not make an exposed etcd endpoint acceptable. Likewise, TLS to etcd does not protect a copied snapshot stored without encryption.

## How it works in practice

The team inventories routes to the etcd client port and identifies API server nodes. It removes the support subnet from the firewall rule, keeps peer traffic on the member network, and confirms that an unapproved host cannot connect. It checks API server certificate ownership and permissions, then performs a controlled health check.

An etcd client command used by an authorized operator should specify the intended endpoint and certificate material rather than disabling verification:

```sh
ETCDCTL_API=3 etcdctl \
  --endpoints=https://10.2.0.9:2379 \
  --cacert=/etc/kubernetes/pki/etcd/ca.crt \
  --cert=/etc/kubernetes/pki/etcd/server.crt \
  --key=/etc/kubernetes/pki/etcd/server.key \
  endpoint health
```

Endpoint and certificate paths depend on the installation. Keep production keys on protected control-plane hosts. Use the distribution's documented, auditable access process. This example shows TLS verification, not a universal snapshot procedure.

For the audit, the team inspects API server arguments and etcd service configuration through its host-management channel. It verifies the trusted CA, client credential, and certificate identities. It confirms etcd requires client certificates and removes stale test credentials. Network tests run from permitted and denied locations.

The data protection owner reviews the API server's encryption configuration and confirms whether Secret resources use an encryption provider rather than only the identity provider. The owner checks that all control-plane nodes use a consistent configuration and that key material is readable only by the API server process. A change plan includes staged rollout, verification of newly written objects, treatment of existing data, and a rollback path that preserves decryption ability.

Finally, the team tests a recent etcd snapshot in an isolated recovery environment. The test records the snapshot timestamp, software version, required certificates, restore steps, and validation checks for API availability and representative objects. The team stores the evidence in its protected operations system, not in a public repository. It repeats the exercise after significant changes to etcd, Kubernetes, encryption providers, or backup storage.

## Worked incident: evidence before change

At 02:10 a control-plane maintenance ticket reports intermittent API timeouts. The database team notes that etcd data is encrypted at rest, and the cluster operator confirms that client-to-server TLS is active. A third observation is more concerning: a recent backup restore test used a snapshot whose access record is incomplete. The competing explanations include network latency, a failed etcd member, and an unsafe backup handling path. The operator checks API server and etcd health evidence, member status, request latency, and the maintenance timeline before changing cluster settings. The members are healthy and latency returns to normal after a separate network interruption. This resolves the immediate timeout without treating encryption as proof that backups are controlled. In a separate follow-up, the team verifies who can read snapshot storage, how backup encryption keys are protected, and whether a restore can be performed using the approved process. It restricts snapshot access to the backup role, records retention and restore ownership, and repeats a restore test in an isolated environment. The team does not rotate etcd certificates during the availability incident because transport trust was not implicated and a certificate change could introduce another failure mode. The result is two actions with separate evidence: network recovery for the outage, and an auditable backup control improvement. This distinction matters because encryption in transit and at rest protects different paths, while neither guarantees that a copied snapshot is available only to authorized recovery staff.

:::predict API timeouts coincide with a network interruption; etcd members are healthy and latency returns to normal after the network recovers. TLS is active, but the latest restore test has incomplete snapshot access records. Which action addresses the remaining security evidence?
Restrict and document snapshot storage access, protect the backup key under the approved process, and repeat an isolated restore test. The network event explains the timeout, while healthy etcd and active TLS do not establish who can access a copied backup.
:::

:::warning Common pitfalls
- **Relying only on a private subnet.** Internal hosts can be compromised or misrouted. Require TLS client identity as well as network restriction.
- **Assuming TLS means least privilege.** TLS authenticates the connection and protects transport. It does not by itself narrow the datastore permissions of a trusted client.
- **Treating API encryption as disk encryption.** API resource encryption, storage-media encryption, and backup encryption cover different copies and boundaries.
- **Encrypting new writes but ignoring existing records.** Follow the documented migration and verification steps for previously stored data.
- **Using a shared client certificate.** Shared credentials make attribution and revocation difficult. Issue and protect credentials for the intended API server clients.
- **Taking backups without restoration tests.** Verify that the snapshot and required recovery material work in an isolated environment before relying on them.
:::

:::exam-lens Exam focus
- Explain why direct etcd read or write access presents a control-plane risk.
- Select network isolation and mutual TLS controls for API server to etcd traffic.
- Distinguish transport encryption, API data encryption at rest, disk encryption, and backup encryption.
- Recognize the operational need for consistent encryption configuration and protected key material across API servers.
- Describe why backup validation and supported upgrade procedures are part of etcd security.
:::

## Summary

- etcd contains cluster API state and must have a tightly controlled trust boundary.
- Restrict client network access and require authenticated TLS for intended API server clients.
- Encryption at rest, disk encryption, and backup encryption protect different data copies.
- Coordinate configuration and key changes across control-plane hosts so stored data remains readable.
- Test backups and recovery procedures in an isolated environment before an incident.
