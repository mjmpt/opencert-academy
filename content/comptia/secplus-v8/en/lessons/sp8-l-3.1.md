---
id: sp8-l-3.1
exam: secplus-v8
exam_version: "V8, launched 2026-11-17, retirement estimated 3 years after launch"
objective_ids: [sp8-3.1]
lang: en
title: "\"Architecture models and their security implications: cloud, on-premises, OT, air gaps, microservices and segmentation\""
summary: "How the choice of architecture changes responsibility, attack surface and recovery, and the technical and business factors to weigh."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/53/r5/upd1/final
    title: "SP 800-53 Rev. 5, Security and Privacy Controls (NIST)"
    checked: 2026-11-24
    expect: ["controls"]
  - url: https://www.cisa.gov/topics/industrial-control-systems
    title: "Industrial Control Systems (CISA)"
    checked: 2026-11-24
    expect: ["industrial control systems"]
  - url: https://csrc.nist.gov/pubs/sp/800/207/final
    title: "SP 800-207, Zero Trust Architecture (NIST)"
    checked: 2026-11-24
    expect: ["zero trust"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A food manufacturer is planning its next five years of IT. It runs an on-premises ERP system, a cluster of virtual machines in a server room, and a packaging line controlled by a SCADA system that has not been patched since installation. The CIO wants to move the ERP to a cloud provider, the developers want to rebuild the online ordering site as containers and serverless functions, and the plant manager refuses to let anyone "connect the line to the internet". The security architect must write one page per option that explains who is responsible for what, how the attack surface changes, and what happens to recovery and patching.

## What you need to know

### Why architecture is a security decision

Every architecture moves risk around. Moving to the cloud shifts some duties to the provider but adds identity and configuration risk. Splitting an application into microservices limits the blast radius of a flaw but adds many more network paths. Keeping a system isolated protects it from remote attacks but makes patching slow. The security team's job is to make these trade-offs visible before the decision is made.

### Cloud models and the responsibility matrix

In any cloud service, the provider and the customer share security duties. The split depends on the model:

| Layer | On-premises | IaaS | PaaS | SaaS |
|---|---|---|---|---|
| Physical datacenter, hardware | Customer | Provider | Provider | Provider |
| Hypervisor, host OS | Customer | Provider | Provider | Provider |
| Guest OS, middleware | Customer | Customer | Provider | Provider |
| Application | Customer | Customer | Customer or shared | Provider |
| Data, identities, access | Customer | Customer | Customer | Customer |

The last row never moves. Customers always own their data, their accounts and who gets access. A **hybrid** design mixes on-premises and cloud, which adds the connection between them as a risk. **Third-party vendors** in the chain add their own duties, which contracts must define.

### Infrastructure as code, serverless and microservices

- **Infrastructure as code (IaC)**: servers, networks and policies defined in files and deployed by tools. It makes builds repeatable and reviewable, and a misconfiguration in a template repeats everywhere it is used.
- **Serverless**: the provider runs code on demand. There is no OS to patch, but function permissions and event inputs become the attack surface.
- **Microservices**: an application split into small services that talk over APIs. A flaw in one service affects less, but service-to-service authentication and API security become critical.
- **Containers**: lightweight, isolated packages that share the host kernel. Image scanning and minimal base images matter. A kernel flaw can affect all containers on a host.
- **Virtualization**: full virtual machines with their own OS on a hypervisor. Stronger isolation than containers, with VM escape as the main specific risk.

### Network infrastructure

- **Physical isolation (air gap)**: no network connection to other networks. Strong protection from remote attacks, but data still moves by removable media, which becomes the vector.
- **Logical segmentation**: VLANs, subnets and firewall rules separate traffic on shared hardware.
- **Software-defined networking (SDN)**: a central controller programs the network. It allows fast, consistent changes, and the controller becomes a high-value target.

### Centralized and decentralized

Centralized designs are easier to manage and monitor but create single points of failure. Decentralized designs spread risk but are harder to keep consistent.

### Special-purpose systems

- **Industrial control systems (ICS) and SCADA**: control physical processes. Availability and safety come first. CISA publishes ICS advisories and guidance because these systems often run old software and cannot be patched quickly.
- **Internet of Things (IoT)**: cameras, sensors and smart devices, often with weak defaults and short support lives.
- **Real-time operating systems (RTOS)** and **embedded systems**: run fixed functions with tight timing. Updates may need the vendor and a production stop.

### Considerations that drive the choice

Availability, resilience, cost, responsiveness, scalability, ease of deployment, risk transference, ease of recovery, patch availability, inability to patch, power and compute. A choice that scores well on one often scores poorly on another. A SaaS ERP is easy to deploy and recover, but you cannot control its patch schedule.

## How it works in practice

The architect summarizes each option on one page. Extracts:

```text
Option A: ERP to SaaS
  Provider: hosting, patching, platform availability
  Us: user accounts, MFA, roles, data exports, integration keys
  New risk: identity attacks, misconfigured sharing, vendor outage
  Recovery: provider SLA + our own export of critical data weekly

Option B: Ordering site as containers + serverless
  Benefit: small services, fast rollback, no OS patching for functions
  New risk: many APIs, IaC template errors, overly broad function roles
  Controls: image scanning in pipeline, policy checks on IaC, least privilege roles

Option C: Packaging line (SCADA)
  Keep isolated from internet. Replace "air gap" claims with a real design:
  ICS zone -> firewall -> DMZ with historian copy -> corporate network
  No direct path from internet or corporate LAN to controllers.
  USB use only through a scanning kiosk. Vendor access by escorted session.
```

### Why "air gap" is checked, not assumed

The plant manager says the line is air-gapped. The architect walks the floor and finds a 4G router that the integrator installed for remote support. The line was never truly isolated. The new design keeps controllers in their own zone and routes all access through a monitored conduit, in line with the zone approach common in ICS guidance.

### Weighing the business factors

For the ERP, risk transference and ease of recovery favor SaaS. For the packaging line, inability to patch and safety favor isolation with strict segmentation. For the ordering site, scalability and responsiveness favor containers and serverless. One company ends up with three architectures, each chosen for its own reasons.

## Common pitfalls

- **Thinking the cloud provider secures your data.** Data, identities and access stay with the customer in every model.
- **Copying an IaC template with a weak setting.** It spreads the flaw to every deployment. Scan templates before use.
- **Trusting an air gap without checking it.** Look for modems, wireless links and USB transfers.
- **Treating containers as strong as VMs.** Containers share the host kernel.
- **Patching ICS like office PCs.** Test with the vendor and plan around production and safety.

## Exam focus

- Compare cloud, hybrid, on-premises, serverless, microservices, container and virtualized designs by security impact.
- Use the shared responsibility matrix to say who secures each layer.
- Explain the strengths and limits of air gaps, logical segmentation and SDN.
- Recognize the constraints of ICS, SCADA, IoT, RTOS and embedded systems.
- Weigh considerations such as availability, cost, patch availability and ease of recovery.

## Summary

- Each architecture moves risk rather than removing it.
- In every cloud model the customer keeps data, identity and access.
- IaC and serverless shift risk to templates and permissions.
- Air gaps must be verified. Segmentation limits the reach of a breach.
- ICS and embedded systems value availability and safety, and patch slowly.
