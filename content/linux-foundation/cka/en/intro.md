---
exam: cka
lang: en
level: Associate
summary: "Cluster architecture with kubeadm, HA and lifecycle, workloads and scheduling, services and networking including Gateway API, storage, and troubleshooting for the performance based CKA exam on Kubernetes v1.37."
audience: "Cluster administrators preparing for the performance based CKA exam who need to practise live kubectl tasks against a real cluster mindset, not multiple choice theory alone."
goal: "Install and manage kubeadm clusters at high availability, run deployments with rolling updates, configure RBAC, ConfigMaps, Secrets, autoscaling and scheduling, wire services, Gateway API, ingress, CoreDNS and storage classes, and troubleshoot clusters, components, resources, logs, services and networking under time pressure."
topics: ["Cluster Architecture, Installation & Configuration", "Workloads & Scheduling", "Services & Networking", "Storage", "Troubleshooting"]
origin: ai-draft
status: draft
sources:
  - url: https://www.cncf.io/certification/expert/cka
    title: "CKA (CNCF)"
    checked: 2026-12-13
    expect: ["Cluster Architecture, Installation & Configuration", "Troubleshooting"]
  - url: https://docs.linuxfoundation.org/tc-docs/certification/faq-cka-ckad-cks
    title: "CKA FAQ (Linux Foundation)"
    checked: 2026-12-13
    expect: ["66%", "2 hours"]
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/install-kubeadm/
    title: "Installing kubeadm (Kubernetes)"
    checked: 2026-12-13
    expect: ["the command to bootstrap the cluster"]
---
35 lessons cover CKA v1.37 objectives across the five domains: cluster architecture, installation and configuration; workloads and scheduling; services and networking; storage; and troubleshooting. The course follows the curriculum domain weights shown by the CNCF overview. Every lesson is built around a live cluster task with kubectl commands you can run, because the CKA is a performance based exam. The Linux Foundation FAQ currently identifies Kubernetes v1.37 and a two hour exam duration. Practice questions simulate task decisions and typed commands. Work each lesson against a real cluster: read the scenario, run the practice steps, verify end state with read only checks, then attempt the questions.
