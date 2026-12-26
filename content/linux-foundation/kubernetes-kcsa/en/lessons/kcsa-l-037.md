---
id: kcsa-l-037
exam: kubernetes-kcsa
exam_version: Current public CNCF KCSA Curriculum (unversioned)
objective_ids:
- kubernetes-kcsa-5.5
lang: en
title: Build trust with Kubernetes public key infrastructure
summary: Trace how certificate authorities, certificates, and private keys establish
  trust for Kubernetes API and workload connections.
origin: ai-draft
sources:
- url: https://kubernetes.io/docs/concepts/security/controlling-access/
  title: Controlling Access to the Kubernetes API (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Transport security
- url: https://kubernetes.io/docs/tasks/tls/managing-tls-in-a-cluster/
  title: Manage TLS Certificates in a Cluster (Kubernetes)
  checked: '2026-12-13'
  expect:
  - Generate a private key and certificate signing request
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
A regional health network operates three Kubernetes clusters for internal applications. A security review finds that one operations laptop trusts an old API endpoint certificate, while a newly deployed service presents a certificate that clients reject. The platform team needs to explain which components establish trust and how to renew credentials without distributing signing keys.
:::

## What you need to know

Public key infrastructure (PKI) connects identities to cryptographic public keys through certificates and trusted signers. A certificate binds a public key to names or other identity information and is signed by a certificate authority (CA). A client that trusts the CA can validate the signature and then check that the presented certificate is suitable for the peer and connection. The matching private key proves possession of the public key. It must remain controlled by the system or workload that needs it.

Kubernetes uses certificates in several different roles. The API server presents a serving certificate to clients. A client can also present a client certificate as one configured authentication method. Kubelets and control plane components may use certificates for their own connections. Workload services can use TLS certificates for service-to-service traffic. These uses share PKI concepts, but a certificate for one identity is not interchangeable with another. A client certificate does not automatically grant broad permissions. Authentication identifies a caller, while authorization decides which API actions that identity may perform.

A certificate chain usually starts at a root CA trusted by the verifier. A subordinate CA may sign end-entity certificates and chain back to that root. This arrangement limits where a powerful root key is used and allows teams to divide signing responsibility. Kubernetes clusters can use a private CA or a PKI connected to a generally recognized CA. With a private CA, clients must receive the CA certificate through a trusted configuration path. If an attacker can replace that trust anchor or steal a signing key, the attacker may issue certificates that clients accept.

The certificate and the private key have different handling requirements. Certificates are normally public and can be distributed to verifiers. Private keys are secret credentials. Protect them with access controls, restricted mounts, limited backups, and a defined rotation process. A CA private key has a larger impact than a single service key because it can sign identities for many peers. Keep CA signing authority offline or in a carefully controlled service when the architecture allows it. Kubernetes documentation describes generating a private key and a certificate signing request (CSR), then using a signer to issue a certificate. A CSR contains a requested public key and identity details; it is not itself a trusted certificate.

Names and intended use matter. A server certificate must identify the DNS name or address clients actually use. A certificate that is valid for `api.internal.example` does not validate for `api-backup.internal.example` unless that name is also covered. Clients also need the correct CA trust bundle. Trusting a CA does not make every name valid, and matching a name does not help if the signer is untrusted. Validity dates and usage constraints also affect whether a client accepts the certificate.

For Kubernetes API access, the API server presents a certificate during TLS setup. If the cluster uses a private CA, a client needs a copy of that CA certificate in its kubeconfig so it can validate the server. A client may present a TLS certificate at that stage too. TLS protects transport and peer authentication; subsequent API authentication and authorization remain separate request-processing steps. Do not treat successful TLS as proof that an identity has permission to read Secrets or change Deployments.

## How it works in practice

A service owner opens a change for `billing-api.finance.svc`. The owner generates a private key in the approved secret-management environment and creates a CSR containing the service DNS identity. A designated signer checks the request against the service inventory and signs it with an appropriate CA. The resulting certificate and chain are delivered to the service, while the private key stays in the controlled secret store. The client trust bundle contains the issuing CA certificate or an approved chain to a trusted root.

For a cluster API client, inspect the kubeconfig context, cluster endpoint, and CA data or CA file reference. Avoid setting `insecure-skip-tls-verify` to work around a trust error. That disables meaningful server identity verification and can expose credentials to an intercepted connection. Instead verify the endpoint name, the server certificate chain, the trust bundle, and certificate validity. If the endpoint changed, update the trusted configuration through the cluster’s documented distribution process.

A CertificateSigningRequest object provides a Kubernetes API workflow for requesting certain certificates. Submission is not equivalent to approval. An authorized reviewer must assess requester identity and requested usages before approval, and the configured signer must be appropriate. Cluster administrators should understand which signers are available and what policy governs them. Never approve a request solely because a Pod or node can create it. A compromised identity could request credentials that outlive the original compromise if approval and expiry are careless.

Rotation should be planned as a coordinated trust change. First identify every server, client, controller, and external system that relies on the current certificate or CA. Deploy new trust material to verifiers before switching the presented leaf certificate when a CA transition is required. Then rotate the certificate and verify both new and remaining clients. Remove old trust only after dependencies have moved. If the CA itself changes, replacing one certificate alone may break all clients that still trust only the old CA.

| Item | Purpose | Typical distribution | Main risk if mishandled |
|---|---|---|---|
| CA certificate | Lets verifiers validate certificates signed by that CA | Trust bundle or kubeconfig | Wrong trust anchor can accept an attacker’s identity |
| CA private key | Signs certificates in that authority | Highly restricted signing system | Theft enables unauthorized certificate issuance |
| Leaf certificate | Presents a workload or component identity | Service secret or component configuration | Wrong name, usage, or expiry causes failed verification |
| Leaf private key | Proves possession of the leaf public key | Restricted secret mount or credential store | Exposure permits impersonation until revocation or expiry |
| CSR | Requests a certificate with a public key and identity details | Approval workflow | Unreviewed requests may receive inappropriate identity |

### Scope of a namespace binding

An operator cannot read a Pod in `reports`, while a teammate can. The first operator is authenticated, and the ticket shows a RoleBinding in `operations` but none in `reports`. A cluster administrator suggests changing authentication because the request is denied. The audit entry identifies the authenticated user and the denied resource and namespace. This evidence separates identity establishment from authorization scope. Confirm the intended user or group and the required least-privilege permission, then add a narrowly scoped binding in the target namespace if approved. Do not grant a cluster-wide role merely to resolve one namespace request. Recheck the exact read action after the binding change.

:::predict Does the denial evidence point to authentication failure or missing authorization in the target namespace?
It points to missing authorization: the audit entry identifies the authenticated user, and the shown binding exists only in another namespace. If access is approved, add a scoped binding in `reports` for the required action, then verify that action specifically.
:::

:::warning Common pitfalls
- **Confusing encryption with identity.** TLS encryption alone does not establish that the peer is the intended server. Validate the chain and the name.
- **Treating a CSR as an issued credential.** A request has no trusted signature until an authorized signer issues a certificate.
- **Sharing private keys to simplify deployment.** Generate or provision distinct keys for distinct identities and keep signing keys especially restricted.
- **Using a client certificate as authorization.** Authentication establishes an identity. RBAC or another authorization policy still governs allowed actions.
- **Replacing a CA without checking dependencies.** Inventory trust bundles and rollout order before changing the trust anchor.
- **Suppressing validation errors.** Bypassing TLS checks hides broken trust and permits interception. Correct the name, chain, or configuration instead.
:::

:::exam-lens Exam focus
- Explain how a CA signature, certificate, public key, and private key work together to establish trust.
- Distinguish the API server’s serving certificate from a client certificate used for authentication.
- Describe why a private CA certificate must be distributed to clients that validate the API server.
- Recognize that CSR creation, approval, signing, and authorization are separate steps.
- Identify the operational effects of key exposure, incorrect names, expiry, and CA rotation.
:::

## Summary

- PKI binds public keys to identities through certificates signed by trusted authorities.
- Kubernetes API clients validate the API server certificate using an appropriate trust anchor.
- Private keys require stronger controls than certificates and should not be broadly copied.
- A CSR is a request that needs policy review and signing before it becomes a trusted certificate.
- Safe rotation includes both the identity presenting the certificate and all systems that trust it.
