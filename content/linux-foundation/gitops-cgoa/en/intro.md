---
exam: gitops-cgoa
lang: en
level: Associate
summary: Learn how teams declare, review, reconcile, deliver, and observe Kubernetes and infrastructure changes through GitOps.
audience: Administrators and developers preparing for the Certified GitOps Associate exam who can read Kubernetes
  configuration and use a command line.
goal: Explain how GitOps systems declare desired state, observe managed systems, and respond to differences.
topics:
- Declarative desired state and versioned configuration
- Continuous reconciliation, drift, and feedback loops
- GitOps relationships with CI, CD, DevOps, and security
- Deployment, release, and progressive delivery patterns
- Reconciliation tools, state stores, and observability
origin: ai-draft
status: draft
sources:
- url: https://training.linuxfoundation.org/certification/certified-gitops-associate-cgoa/
  title: Certified GitOps Associate, Linux Foundation
  checked: '2026-12-13'
  expect:
  - GitOps Terminology
- url: https://fluxcd.io/flux/concepts/
  title: Core Concepts, Flux
  checked: '2026-12-13'
  expect:
  - Reconciliation refers to ensuring that a given state
---

GitOps uses versioned, declarative configuration to describe a system's intended state. Controllers observe that configuration and the running system, then report or act on differences according to their policy. This course covers GitOps terminology and principles, including desired state, versioning, pull based delivery, reconciliation, drift, and rollback. It also relates configuration and infrastructure as code to DevOps, DevSecOps, and the division between CI and CD. Later lessons compare deployment and release patterns, progressive delivery, pull and event driven approaches, reconciler placement, state store choices, manifest packaging, and tools such as Argo CD and Flux. You will also connect reconciliation systems to notifications, observability, and CI. Use a disposable cluster for command examples and verify each tool's configured behavior before changing a managed resource.
