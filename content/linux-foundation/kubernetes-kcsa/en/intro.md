---
exam: kubernetes-kcsa
lang: en
level: Beginner
summary: Prepare across all six KCSA domains, from cloud native security foundations and cluster components to threats,
  platform controls, and compliance.
audience: Learners preparing for the Kubernetes and Cloud Native Security Associate certification who want a structured
  introduction to Kubernetes security.
goal: Analyze Kubernetes and cloud native security risks across the stack, explain relevant controls, and relate
  them to threat models and compliance requirements.
topics:
- Cloud native security foundations, isolation, artifacts, workloads, and security frameworks
- Security of Kubernetes API server, control plane, nodes, runtime, Pods, networking, clients, and storage
- Pod Security Standards and Admission, authentication, authorization, Secrets, NetworkPolicy, and audit logging
- Trust boundaries and threats involving persistence, denial of service, code execution, networks, sensitive data, and privilege escalation
- Platform supply chain, image repositories, observability, service mesh, PKI, secure connectivity, and admission control
- Compliance and threat modeling frameworks, supply chain compliance, and security automation
origin: ai-draft
status: draft
sources:
- url: https://training.linuxfoundation.org/certification/kubernetes-and-cloud-native-security-associate-kcsa/
  title: Kubernetes and Cloud Native Security Associate (Linux Foundation)
  checked: '2026-12-13'
  expect:
  - Kubernetes and Cloud Native Security Associate
- url: https://kubernetes.io/docs/concepts/security/
  title: Security (Kubernetes)
  checked: '2026-12-13'
  expect:
  - security concepts for keeping your cloud-native workload secure
---

A compromised workload can expose more than application data. Its impact depends on cloud identity, Kubernetes permissions, container isolation, and application behavior. This course follows all six KCSA domains: cloud native security foundations, Kubernetes component security, security fundamentals, threat modeling, platform security, and compliance. Scenarios examine controls from cloud and infrastructure boundaries through the control plane, workloads, network, supply chain, and application code. Use the examples to decide which team owns each control and what evidence can confirm that it works.
