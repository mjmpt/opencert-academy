---
exam: kcna
lang: en
level: Associate
summary: "Study Kubernetes core concepts and administration through practical explanations of objects, architecture, namespaces, kubectl, and cluster resource controls."
audience: "Learners preparing for the Kubernetes and Cloud Native Associate exam who need a clear foundation in how Kubernetes objects, components, and administrative boundaries work."
goal: "Explain Kubernetes desired state and reconciliation, identify core control plane and node responsibilities, select common workload and configuration resources, inspect cluster scope safely, and distinguish quota, scheduling, and runtime constraints."
topics: ["Kubernetes objects and reconciliation", "Control plane and node components", "Workloads, Services, and configuration", "Namespaces and kubectl administration", "ResourceQuota and LimitRange"]
origin: ai-draft
status: draft
sources:
  - url: https://training.linuxfoundation.org/certification/kubernetes-cloud-native-associate/
    title: "Kubernetes and Cloud Native Associate (Linux Foundation)"
    checked: 2026-12-12
    expect: ["Kubernetes and Cloud Native Associate", "90 minutes"]
  - url: https://kubernetes.io/docs/concepts/overview/what-is-kubernetes/
    title: "What is Kubernetes?"
    checked: 2026-12-12
    expect: ["Kubernetes is a", "open source platform"]
---

This course prepares learners for all four KCNA domains. Kubernetes Fundamentals covers core concepts, administration, scheduling, and containers. Container Orchestration covers networking, security, troubleshooting, and storage. Cloud Native Application Delivery covers release workflows and debugging. Cloud Native Architecture covers observability, ecosystem principles, and community collaboration. The registry weights these domains at 44%, 28%, 16%, and 12%, respectively.

The Linux Foundation describes a 90-minute multiple-choice exam but does not publish an item count or passing score in the current materials. This course uses an estimated 60-question, 90-minute practice format with a 70% practice target. Those practice values are estimates, not official exam specifications. Questions are original scenarios and knowledge checks mapped to the registered objectives. They ask you to interpret evidence, distinguish component responsibilities, select an appropriate next step, or compare cloud native tools and practices. They are not recalled exam items.

Lessons use administrative situations such as a rollout, scheduling delay, network failure, storage issue, telemetry gap, or upstream contribution. Treat command examples as read-only inspection or representative manifests, then connect each change to observed status and events. Use the domain weights to guide review time while studying every listed competency.
