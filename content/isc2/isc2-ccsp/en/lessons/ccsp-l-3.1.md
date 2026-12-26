---
id: ccsp-l-3.1
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-3.1]
lang: en
title: "Cloud infrastructure and platform components"
summary: "The components of cloud infrastructure and their security: physical environment, network and communications, compute, virtualization, storage and the management plane, and how responsibility for each is split."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/146/final
    title: "NIST SP 800-146, Cloud Computing Synopsis and Recommendations"
    checked: 2026-11-24
    expect: ["cloud computing"]
  - url: https://csrc.nist.gov/pubs/sp/800/125/final
    title: "NIST SP 800-125, Guide to Security for Full Virtualization Technologies"
    checked: 2026-11-24
    expect: ["virtualization"]
  - url: https://cloudsecurityalliance.org/research/guidance
    title: "CSA Security Guidance"
    checked: 2026-11-24
    expect: ["security guidance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A regional bank's internal audit asks the cloud team to describe the infrastructure behind its new cloud core banking platform: where the physical servers are, how networks are separated, what runs the workloads, who controls the hypervisors, where data is stored and how the cloud console and APIs are protected. The team has deep knowledge of the services they use but has never described the layers end to end. The cloud security lead prepares a layer-by-layer description with security controls and responsibilities.
:::

## What you need to know

### Physical environment

Data centers, power, cooling, physical access and hardware are operated by the provider in public cloud. Customers rely on provider assurance (SOC 2, ISO/IEC 27001) and contracts for physical security, location and media disposal. In private clouds, the organization runs these itself.

### Network and communications

Cloud networks are software-defined on top of the provider's physical network. Components: virtual networks and subnets, routing, gateways to the internet and to on-premises, load balancers, firewalls and security groups, DNS, and private connectivity. Security controls include segmentation, filtering, encryption in transit, DDoS protection at the provider edge, and logging of flows. The provider isolates tenants at the network layer; the customer configures its own virtual networks.

### Compute

Compute includes virtual machines, containers, serverless functions and specialized hardware (GPUs). Security concerns: hardened images, patching (customer for IaaS, provider for PaaS and serverless platforms), secure boot and integrity measurement, workload identity, and runtime protection.

### Virtualization

The **hypervisor** (type 1, running on bare metal, in public clouds) separates tenants. Risks include hypervisor vulnerabilities, VM escape and side channels. Providers harden hypervisors, minimize their attack surface, and use hardware isolation features; customers rely on assurance and, for highly sensitive workloads, may choose dedicated hosts or confidential computing. Containers add another layer, sharing a host kernel, so container isolation is weaker than VM isolation unless additional sandboxing is used.

### Storage

Storage services (block, object, file, databases) store data across many devices with replication and dispersion. Security controls: encryption at rest, access control, logging, versioning and backups, and location settings. Providers handle physical media and secure disposal.

### Management plane

The **management plane** is the set of consoles, APIs and tools used to create and configure cloud resources. It is the most powerful attack surface in the cloud: anyone with management plane access can create, change or delete everything. Controls: strong authentication with MFA, least-privilege roles, separate administrative accounts, restricted API access (conditional access, network restrictions), logging of all management actions, alerting on sensitive changes, and break-glass procedures.

### Responsibility by layer

| Layer | IaaS | PaaS | SaaS |
|---|---|---|---|
| Physical | Provider | Provider | Provider |
| Network (underlying) | Provider | Provider | Provider |
| Virtual network configuration | Customer | Shared | Provider |
| Compute OS | Customer | Provider | Provider |
| Virtualization | Provider | Provider | Provider |
| Storage service | Provider | Provider | Provider |
| Storage configuration and data | Customer | Customer | Customer (data and settings) |
| Management plane access | Customer (its accounts) | Customer | Customer (admin accounts) |

### Questions for each layer

When reviewing a cloud service, ask the same questions at each layer: who operates it, what evidence shows it is secure, what the customer must configure, how changes are announced, how incidents are detected and reported, and what logs the customer can see. For the physical and virtualization layers, answers come mostly from the provider's assurance reports and contract. For network, compute, storage and the management plane, the customer usually owns configuration and must prove it with its own evidence. Keeping this structure for every service makes the overall picture consistent and helps auditors follow it.

### Infrastructure as code across layers

Defining networks, compute, storage settings and access policies in code (Terraform, provider templates) gives repeatable configurations, peer review of changes and a clear history, which supports both security and audit. Policy-as-code checks in pipelines then catch insecure settings before they reach production.

## How it works in practice

The lead's layer description for audit:

1. **Physical**: provider regions A and B in the same country; provider's ISO/IEC 27001 and SOC 2 Type II reports cover both regions; contract states data location and media destruction.
2. **Network**: hub-and-spoke virtual networks; core banking subnets reachable only from the application tier; private connectivity to the bank's data center; internet exposure only through a web application firewall and load balancer; flow logs retained one year.
3. **Compute**: managed Kubernetes with hardened node images replaced weekly; secure boot enabled; workload identities for pods.
4. **Virtualization**: provider-managed hypervisors; for the card HSM integration, dedicated hardware from the provider's HSM service.
5. **Storage**: managed database with customer-managed keys; object storage for statements with versioning and object lock; backups in a separate account.
6. **Management plane**: SSO with phishing-resistant MFA, just-in-time admin roles with approval, conditional access limiting admin sign-ins to managed devices, all management API calls logged to the central log account, alerts on IAM and network policy changes.

The audit committee receives a one-page diagram and a responsibility table, with links to provider reports for the provider layers.

### Why the management plane deserves special focus

Many cloud breaches start not with an exploit of infrastructure but with stolen credentials used against the management plane. A single compromised administrator account can disable logging, copy data and delete backups. Treat management plane access like the keys to the data center: few holders, strong authentication, time-limited elevation and complete logging.

### Worked example: virtualization boundary

A team plans to move a sensitive application from dedicated servers to a shared virtual platform. The architect identifies which controls move to the provider and which remain with the customer. Provider responsibility for the physical host does not remove customer responsibility for guest configuration, identities, data, and network policy. The design review should examine isolation assumptions, administrative access paths, image provenance, patch responsibilities, and recovery dependencies. A workload inventory links each virtual machine to its owner and information classification. Standard images reduce drift, while a controlled exception process handles software that cannot use the baseline. Capacity and availability decisions should include the effects of host maintenance and provider service limits. The team validates recovery using the actual deployment and data dependencies, not only a successful backup job. This shared responsibility map helps prevent gaps where each party expects the other to configure a control.

:::predict A shared virtualization provider maintains the hypervisor. The application owner assumes this also covers guest patching. What evidence should settle the handoff?
Check the service agreement and responsibility matrix for the specific virtual machine offering. Name an owner for each guest image and running instance, then compare the deployed version with patch evidence. Keep the provider assurance report for the underlying platform as a separate record.
:::

```oca-lab
{
  "id": "ccsp-3-1-review",
  "type": "branch",
  "title": "Verify guest maintenance",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "A managed hypervisor report is current. The guest operating system has no recent patch record. What should the team review?",
      "choices": [
        {
          "label": "Treat the hypervisor report as proof that all guests are current.",
          "verdict": "avoid",
          "outcome": "The guest versions remain unknown.",
          "explain": "Host maintenance and installed guest packages have separate evidence."
        },
        {
          "label": "Check the guest maintenance assignment and inventory of running images.",
          "verdict": "best",
          "outcome": "The missing responsibility can be assigned.",
          "explain": "The platform assurance report covers the hypervisor layer. Guest maintenance depends on the selected service.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "The customer owns guest updates. A replacement image is approved. How should the owner verify completion?",
      "choices": [
        {
          "label": "Compare the running fleet with the approved version and investigate older instances.",
          "verdict": "best",
          "outcome": "The review covers deployed workloads.",
          "explain": "Updating a template does not update every existing guest."
        },
        {
          "label": "Close the ticket when the new template appears in the catalog.",
          "verdict": "avoid",
          "outcome": "Old instances could remain in service.",
          "explain": "Catalog publication proves availability of the replacement only."
        }
      ]
    }
  },
  "prompt": "A shared virtualization provider maintains the hypervisor. The application owner assumes this also covers guest patching. What evidence should settle the handoff?"
}
```

:::warning Common pitfalls
- **Assuming the provider secures your virtual network configuration.** Customers configure their own networks in IaaS.
- **Weak protection of the management plane.** One stolen admin credential compromises everything. Use MFA, JIT and logging.
- **Treating containers as strong isolation.** They share a kernel. Harden and sandbox where needed.
- **Ignoring provider assurance for physical layers.** Request and read the reports covering your regions.
- **Unpatched IaaS images.** The customer patches the OS in IaaS. Automate image updates.
- **No layer diagram.** Auditors and responders cannot see dependencies. Document the stack.
:::

:::exam-lens Exam focus
- Describe physical, network, compute, virtualization, storage and management plane components.
- Identify security controls and threats for each component.
- Assign responsibility per layer for IaaS, PaaS and SaaS.
- Explain why the management plane needs the strongest protection.
:::

## Summary

- Cloud infrastructure has physical, network, compute, virtualization, storage and management layers.
- Providers secure the lower layers; customers rely on assurance and configure upper layers.
- Hypervisors isolate tenants; containers isolate less.
- The management plane controls everything and is a prime target.
- Document layers and responsibilities for audits and incident response.
