---
id: ccsp-l-1.2
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-1.2]
lang: en
title: "Cloud reference architecture: activities, service categories and deployment models"
summary: "How cloud services are organized: cloud computing activities by role, capability types, IaaS, PaaS and SaaS, public, private, hybrid, community and multi-cloud deployments, and the shared considerations such as portability, interoperability and reversibility."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/145/final
    title: "NIST SP 800-145, The NIST Definition of Cloud Computing"
    checked: 2026-11-24
    expect: ["cloud computing"]
  - url: https://www.iso.org/standard/82758.html
    title: "ISO/IEC 22123-1:2023, Cloud computing: Vocabulary (replaces ISO/IEC 17788:2014)"
    checked: 2026-11-27
    expect: ["22123"]
  - url: https://cloudsecurityalliance.org/research/guidance
    title: "CSA Security Guidance for Critical Areas of Focus in Cloud Computing"
    checked: 2026-11-24
    expect: ["security guidance"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A logistics company wants to move its customer portal, its warehouse system and its email. The CIO's slide says "everything to public cloud SaaS", but the warehouse system is custom code, the portal handles regulated customs data that must stay in the country, and a competitor in the same industry association offers to share a "community cloud" for customs processing. The cloud security architect must explain which service categories and deployment models fit each workload, and what security considerations come with each choice.
:::

## What you need to know

### Cloud computing activities

Reference architectures describe what each role does. The **customer** uses services, administers its tenancy (users, configuration, data) and manages business relationships with providers. The **provider** prepares, operates and supports the service, including security of the layers it controls. **Partners** develop, integrate or audit. Seeing activities this way clarifies who does what in contracts and incident response.

### Capability types and service categories

ISO/IEC 17788 describes three **capability types**: application capabilities (use the provider's applications), platform capabilities (deploy and run your own applications on provider platforms), and infrastructure capabilities (provision processing, storage and networking). These map to the familiar **service categories**: ISO/IEC 17788:2014 was withdrawn and replaced by ISO/IEC 22123-1:2023 (vocabulary) and ISO/IEC 22123-2:2023 (concepts); older study material still cites 17788.

| Category | Customer manages | Provider manages | Example |
|---|---|---|---|
| IaaS | OS, runtime, applications, data, identities, network configuration | Hardware, facilities, virtualization | Virtual machines and virtual networks |
| PaaS | Applications, data, identities, configuration | OS, runtime, middleware, infrastructure | Managed databases, serverless functions |
| SaaS | Data, users, configuration of the application | Everything else | Email, CRM, payroll |

The higher the category, the less the customer controls and the more it depends on the provider's controls and assurance.

### Deployment models

- **Public cloud**: services offered to the general public on shared infrastructure.
- **Private cloud**: used by one organization, on-premises or hosted.
- **Community cloud**: shared by organizations with common concerns (regulation, mission), operated by members or a third party.
- **Hybrid cloud**: two or more models connected so data and applications can move between them.
- **Multi-cloud**: services from more than one public provider.

### Shared considerations

The outline lists considerations that apply to every cloud decision. The most tested ones:

- **Interoperability**: services and systems can work together and exchange data.
- **Portability**: applications and data can move to another provider or back on-premises.
- **Reversibility**: data can be retrieved and removed from the provider at the end of the contract, with deletion confirmed.
- **Availability, resiliency and performance**: service levels and how they are measured in SLAs.
- **Security and privacy**: controls, data location and access.
- **Governance and auditability**: the customer's ability to oversee and verify.
- **Regulatory and outsourcing**: obligations that follow the data.
- **Maintenance and versioning**: who controls upgrades and how changes are announced.

### Related technologies

The outline expects awareness of how data science, AI and machine learning, blockchain, IoT, containers, quantum computing, edge computing and confidential computing affect cloud security. For example, **confidential computing** protects data in use with hardware-based trusted execution environments, which reduces trust needed in the provider's administrators; **edge computing** moves processing closer to devices, increasing the number of locations to secure.

### Choosing a deployment model with governance in mind

The deployment model also decides who can make security decisions. In a public cloud, the provider sets the platform rules and the customer configures within them. In a private cloud, the organization controls everything and carries all the operational burden. In a community cloud, members must agree on shared governance: change control, incident handling, cost sharing and admission of new members. In hybrid and multi-cloud designs, the hardest part is often keeping identity, logging and policy consistent across environments. Before choosing, ask who will approve changes, who will investigate incidents across boundaries, and how evidence will be collected for audits in each model.

## How it works in practice

The architect's recommendation:

| Workload | Category | Deployment | Key considerations |
|---|---|---|---|
| Email | SaaS | Public | Data location, retention, eDiscovery, account security |
| Custom warehouse system | IaaS or PaaS (containers and managed database) | Public, in-country region | Portability (containers), customer-managed hardening |
| Customs portal with regulated data | PaaS | Community cloud for the customs industry, if contract and assurance meet requirements; otherwise public in-country region | Shared governance with other members, data segregation, exit terms |
| Connection back to the data center | n/a | Hybrid | Secure connectivity, consistent identity |

For the community cloud, the architect lists questions for the association: who operates it, how tenants are separated, who can audit, how a member leaves with its data, and how incidents are communicated to all members. Reversibility is written into every contract: data export formats, a time window to retrieve data, and certified deletion afterward.

### Lock-in and exit planning

Every deployment choice creates some dependency. Measure it: how much code uses provider-specific services, how much data would need to move, and how long an exit would take. Reduce unnecessary lock-in with open formats, containers and infrastructure as code, but accept it where a managed service brings clear security or cost benefits. Document an exit plan for critical services, even if it is never used, because regulators and auditors increasingly ask for one.

:::predict Customs records must remain in-country, and the warehouse app is custom code; which design should the architect evaluate first?

Evaluate an in-country IaaS or PaaS deployment for the warehouse application, then validate the location and service terms for the customs records. A community cloud is an option only if its members share the relevant regulatory concerns and its governance, tenant separation, audit rights, incident process, and exit terms are acceptable. SaaS is not a fit merely because it is convenient. The team must also test interoperability with the portal and email, define how records will be exported at contract end, and identify any provider-specific dependencies. The decision record should connect each workload to its category, deployment model, data location, and accountable owner.
:::

```oca-lab
{
  "id": "ccsp-121-branch",
  "type": "branch",
  "title": "Select a service boundary",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "The customs application is custom code and records must stay in-country. What do you check before choosing a service?",
      "choices": [
        {
          "label": "Map data location, customer tasks, and provider controls.",
          "verdict": "best",
          "outcome": "The category and region can be evaluated against requirements.",
          "explain": "IaaS, PaaS, and SaaS divide customer and provider responsibilities differently.",
          "next": "second"
        },
        {
          "label": "Choose SaaS because it is the fastest move.",
          "verdict": "avoid",
          "outcome": "Location and custom application needs may not be met.",
          "explain": "Convenience does not establish fit or compliance."
        }
      ]
    },
    "second": {
      "prompt": "The association offers a community cloud. What evidence should determine whether it is acceptable?",
      "choices": [
        {
          "label": "Review tenant separation, audit rights, incident duties, and exit terms.",
          "verdict": "best",
          "outcome": "The team can compare evidence with its regulatory needs.",
          "explain": "Shared governance, assurance, and reversibility must be explicit."
        },
        {
          "label": "Accept the association label as sufficient assurance.",
          "verdict": "avoid",
          "outcome": "Shared governance and tenant protections remain unknown.",
          "explain": "A community model needs defined controls and oversight."
        }
      ]
    }
  }
}
```

:::warning Common pitfalls
- **Choosing SaaS for custom applications.** SaaS is the provider's application; custom code needs IaaS or PaaS.
- **Treating a community cloud as private.** Other members share it; governance and segregation must be agreed.
- **No reversibility clause.** Leaving a provider becomes slow and expensive. Define exit terms before signing.
- **Ignoring portability in design.** Heavy use of proprietary services increases lock-in. Decide deliberately.
- **Assuming the same controls for every category.** Responsibilities shift by category; adjust the control set.
- **Forgetting related technologies.** IoT, edge and AI workloads add new data flows and attack surfaces.
:::

:::exam-lens Exam focus
- Map workloads to IaaS, PaaS and SaaS and to public, private, community, hybrid and multi-cloud models.
- Explain customer and provider activities and control boundaries per category.
- Apply shared considerations: interoperability, portability, reversibility, SLAs, auditability and regulation.
- Recognize the security impact of related technologies such as confidential computing, edge and containers.
:::

## Summary

- Capability types map to IaaS, PaaS and SaaS, with control shifting to the provider as you move up.
- Deployment models differ by who shares the infrastructure and how it is governed.
- Interoperability, portability and reversibility protect the customer's freedom to change.
- Contracts and SLAs must reflect availability, security, privacy and audit needs.
- New technologies change the attack surface and the controls required.
