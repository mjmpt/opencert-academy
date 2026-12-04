---
id: cdl-l-1.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-1.2]
lang: en
title: "\"Cloud models and service models: private, hybrid, multicloud, IaaS, PaaS and SaaS\""
summary: "When an organization picks private cloud, hybrid cloud or multicloud, and how IaaS, PaaS and SaaS split the work between customer and provider."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-hybrid-cloud
    title: "What is hybrid cloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["hybrid cloud"]
  - url: https://cloud.google.com/learn/what-is-multicloud
    title: "What is multicloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["multicloud"]
  - url: https://cloud.google.com/learn/paas-vs-iaas-vs-saas
    title: "PaaS vs IaaS vs SaaS vs CaaS (Google Cloud)"
    checked: 2026-11-24
    expect: ["Infrastructure as a service", "Platform as a service", "Software as a service"]
  - url: https://cloud.google.com/learn/what-is-cloud-computing
    title: "What is cloud computing? (Google Cloud)"
    checked: 2026-11-24
    expect: ["cloud computing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A hospital group has three problems on the IT director's desk. First, patient records must stay in its own datacenter for now, because a regulator review is still open. Second, the analytics team wants to use BigQuery and Google's AI models. Third, the group just bought a smaller clinic chain that runs everything on another cloud provider. A ticket from the CIO asks: "Which cloud model are we really running, and which service model should each new system use?"

Answering needs two sets of words. **Cloud models** (also called deployment models or architectures) describe *where* workloads run. **Service models** describe *how much* of the stack the provider manages.

## What you need to know

### Private cloud

A **private cloud** is cloud-style infrastructure used by one organization only. It may run in the organization's own datacenter or be hosted by a provider. It offers self-service and automation, but the organization owns the capacity planning and often the hardware.

Use cases: strict regulatory or data residency needs, very predictable workloads, or systems that cannot move yet. The tradeoff is cost and speed: you still buy for peak, and you do not get the provider's breadth of managed services.

### Hybrid cloud

A **hybrid cloud** combines on-premises or private infrastructure with public cloud, and connects them so workloads and data can work together. The hospital's records stay on premises while analytics runs in Google Cloud. That is hybrid.

Benefits: move at your own pace, keep sensitive systems local, burst to the cloud for peaks, and use cloud analytics and AI on data that is partly on premises. The tradeoff is complexity: two environments to secure, connect and operate.

### Multicloud

**Multicloud** means using services from more than one public cloud provider. The clinic chain on another provider plus the group's Google Cloud projects make the hospital multicloud.

Reasons organizations choose it: use the best service from each provider, meet regional or regulatory needs, avoid dependence on one vendor, or simply because of mergers. The tradeoff again is complexity. Open standards and portable tools such as Kubernetes reduce it.

| Model | Where workloads run | Typical reason | Main tradeoff |
|---|---|---|---|
| Private cloud | Dedicated to one organization | Control, regulation, predictable load | Capacity and hardware cost stay with you |
| Hybrid cloud | On premises plus public cloud, connected | Gradual move, data that must stay local | Two environments to run and connect |
| Multicloud | Two or more public clouds | Best-of-breed, mergers, avoid lock-in | More skills and tools, harder governance |

Hybrid and multicloud are not exclusive. Many large organizations are both.

### The service models

The service models describe who manages each layer of the stack: networking, storage, servers, virtualization, operating system, runtime, data and the application itself.

- **Infrastructure as a service (IaaS)**: the provider runs the physical infrastructure and virtualization. You manage the operating system, runtime, application and data. Compute Engine virtual machines are IaaS. Benefit: maximum control and compatibility with existing software. Tradeoff: you patch and operate more.
- **Platform as a service (PaaS)**: the provider also runs the operating system and runtime. You bring code and data. Cloud Run and App Engine are examples. Benefit: developers focus on code; scaling is handled for them. Tradeoff: less control over the underlying platform.
- **Software as a service (SaaS)**: the provider delivers a complete application. You configure it and manage your data and users. Google Workspace and Looker are examples of software delivered as a service. Benefit: fastest to adopt, no infrastructure work. Tradeoff: least customization.

| Layer | On premises | IaaS | PaaS | SaaS |
|---|---|---|---|---|
| Application and data | You | You | You | Provider runs the app; you own data and settings |
| Runtime and OS | You | You | Provider | Provider |
| Virtualization and servers | You | Provider | Provider | Provider |
| Facilities and network | You | Provider | Provider | Provider |

The general rule: as you move from IaaS toward SaaS, you give up control and gain speed and less operational work.

### Shared responsibility follows the model

Security duties follow the same split. In every model, the customer stays responsible for its data, its users and who has access. In IaaS the customer also patches the guest operating system. In SaaS, the provider does almost everything else.

## How it works in practice

The IT director maps each new system to a cloud model and a service model.

```text
System                       Cloud model    Service model   Why
Patient records (EHR)        private/on-prem none (stays)   regulator review open
Records analytics            hybrid         PaaS (BigQuery) query copies of data in the cloud
Clinic chain booking app     multicloud     SaaS (vendor)   came with the acquisition
New patient portal           public cloud   PaaS (Cloud Run) small team, needs to scale
Legacy imaging server        public cloud   IaaS (VMs)      vendor supports only its own OS image
Staff email and documents    public cloud   SaaS            no reason to run it ourselves
```

### Reading the result

The hospital is both hybrid (on premises plus Google Cloud) and multicloud (Google Cloud plus another provider). Each new system gets the most managed service model that still meets its needs. The legacy imaging server needs IaaS because its vendor certifies only a specific operating system image. The patient portal gets PaaS, so the two developers do not patch servers.

### When to revisit

The choice is not permanent. When the regulator review closes, the records system may move to Google Cloud. A rehosted VM may later be rebuilt as a containerized PaaS service. Leaders should expect the mix to change over time.

## Common pitfalls

- **Calling any use of two environments multicloud.** On premises plus one public cloud is hybrid. Multicloud means two or more public clouds.
- **Picking IaaS by habit.** Teams used to servers often choose VMs when a managed platform would remove patching and scaling work.
- **Assuming SaaS removes all customer responsibility.** You still manage users, access and your data.
- **Ignoring connection and governance costs.** Hybrid and multicloud need networking, identity and monitoring that span environments.
- **Treating private cloud as automatically more secure.** Security depends on controls and operations, not on location alone.

## Exam focus

- Match a business situation to private cloud, hybrid cloud or multicloud, and give the benefit and tradeoff.
- Explain who manages what in IaaS, PaaS and SaaS.
- Choose the service model that balances control against speed and operational effort.
- Recognize that responsibility for data and access stays with the customer in every model.

## Summary

- Private cloud: dedicated to one organization, more control, more cost.
- Hybrid cloud: on premises plus public cloud, connected.
- Multicloud: two or more public cloud providers.
- IaaS gives the most control; SaaS gives the least work; PaaS sits between.
- Moving toward SaaS trades control for speed and less operations.
- The customer always owns its data, users and access decisions.
