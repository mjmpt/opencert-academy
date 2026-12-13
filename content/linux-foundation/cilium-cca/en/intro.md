---
exam: cilium-cca
lang: en
level: Associate
summary: Explain Cilium's role in Kubernetes networking, policy enforcement, and observability.
audience: Kubernetes administrators and platform engineers with basic networking knowledge.
goal: Understand where Cilium fits in a Kubernetes environment and how it provides connectivity and network control.
topics:
- Kubernetes networking and the CNI role
- Cilium components and eBPF datapath
- Identity-aware policy and service connectivity
- Hubble network visibility
origin: ai-draft
status: draft
sources:
- url: https://training.linuxfoundation.org/certification/cilium-certified-associate-cca/
  title: Cilium Certified Associate (Linux Foundation)
  checked: '2026-12-13'
  expect:
  - Domains & Competencies
---

When a Kubernetes application cannot reach a dependency, the cause may sit in pod networking, service forwarding, or policy. This course covers the full CCA outline: Cilium architecture, components, IPAM, and datapath; network policy and identity-based enforcement; ingress and service mesh; Hubble observability; installation and configuration with the Cilium CLI; Cluster Mesh; eBPF; and BGP and external connectivity. Scenarios connect these topics to Kubernetes responsibilities and help distinguish Cilium's networking implementation from the surrounding platform.
