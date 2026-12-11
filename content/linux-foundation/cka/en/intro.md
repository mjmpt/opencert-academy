---
exam: cka
lang: en
level: Associate
summary: "Cluster architecture with kubeadm, HA and lifecycle, workloads and scheduling, services and networking including Gateway API, storage, and troubleshooting for the performance based CKA exam on Kubernetes v1.37."
audience: "Cluster administrators preparing for the performance based CKA exam who need to practise live kubectl tasks against a real cluster mindset, not multiple choice theory alone."
goal: "Install and manage kubeadm clusters at high availability, run deployments with rolling updates, configure RBAC, ConfigMaps, Secrets, autoscaling and scheduling, wire services, Gateway API, ingress, CoreDNS and storage classes, and troubleshoot clusters, components, resources, logs, services and networking under time pressure."
topics: ["Understand and Use Essential Tools", "Manage Software", "Operate Running Systems", "Configure Local Storage", "Deploy, Configure and Maintain Systems", "Manage Basic Networking", "Manage Users and Groups", "Manage Security"]
origin: ai-draft
status: draft
sources:
  - url: https://www.cncf.io/certification/expert/cka
    title: "CKA (CNCF)"
    checked: 2026-12-11
    expect: ["Cluster Architecture, Installation & Configuration", "Troubleshooting"]
  - url: https://docs.linuxfoundation.org/tc-docs/certification/faq-cka-ckad-cks
    title: "CKA FAQ (Linux Foundation)"
    checked: 2026-12-11
    expect: ["66%", "2 hours"]
  - url: https://kubernetes.io/docs/setup/production-environment/tools/kubeadm/install-kubeadm/
    title: "Installing kubeadm (Kubernetes)"
    checked: 2026-12-11
    expect: ["the command to bootstrap the cluster"]
---
35 lessons cover all 25 CKA v1.37 objectives across five domains: cluster architecture, installation and configuration at 25 percent, workloads and scheduling at 15 percent, servicing and networking at 20 percent, storage at 10 percent, and troubleshooting at 30 percent. Every lesson is built around a live cluster task with kubectl commands you can run, because CKA is a performance based exam on Kubernetes v1.37 with fifteen to twenty tasks in two hours. Practice questions simulate task decisions and typed commands. Work each lesson against a real cluster: read the scenario, run the practice steps, verify end state with read only checks, then attempt the questions.
