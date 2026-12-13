---
exam: cks
lang: en
level: Specialist
summary: Prepare to secure Kubernetes from cluster setup and host hardening through workload protection,
  artifact verification, and runtime investigation.
audience: Kubernetes administrators preparing for CKS who can operate kubectl and understand Pod networking.
goal: Configure and verify controls that reduce unauthorized access to Kubernetes workloads and infrastructure.
topics:
- Secure cluster setup with NetworkPolicy, CIS reviews, Ingress TLS, metadata protection, and verified
  platform binaries
- Harden cluster access with scoped RBAC, dedicated service accounts, API controls, and security upgrades
- Reduce node and workload exposure with least privilege, egress controls, AppArmor, and seccomp
- Protect workloads with Pod Security Standards, Secret controls, tenant isolation, and encrypted Pod
  traffic
- Secure the software supply chain with smaller images, SBOMs, trusted registries, signatures, and static
  analysis
- Detect and investigate runtime behavior with Falco, durable logs, audit records, and incident evidence
origin: ai-draft
status: draft
sources:
- url: https://training.linuxfoundation.org/certification/certified-kubernetes-security-specialist/
  title: CKS domains and competencies
  checked: '2026-12-13'
  expect:
  - Domains & Competencies
- url: https://kubernetes.io/docs/concepts/services-networking/network-policies/
  title: Network Policies (Kubernetes)
  checked: '2026-12-13'
  expect:
  - NetworkPolicies are an application-centric construct
---

A Kubernetes security review spans the cluster, its hosts, workloads, software supply chain, and runtime operations. This course follows all six CKS domains, from network boundaries, CIS reviews, Ingress TLS, metadata protection, and verified binaries through access control, node hardening, Pod security, Secrets, tenant isolation, and encrypted traffic. It also covers smaller and verified artifacts, software inventories, workload analysis, runtime detection, audit logging, and incident investigation.

Use a disposable cluster or an approved test environment for configuration exercises. Tie each control to a documented requirement, verify both the intended behavior and its failure modes, and preserve evidence that supports maintenance and incident response. The lessons map to the published CKS objectives and use public Kubernetes, Linux Foundation, and tool documentation.
