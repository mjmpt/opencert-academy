---
id: ccsp-l-1.1
exam: isc2-ccsp
exam_version: "Exam outline effective 2026-08-01"
objective_ids: [ccsp-1.1]
lang: en
title: "Cloud computing concepts: definitions, roles and essential characteristics"
summary: "The vocabulary of cloud security: the NIST and ISO/IEC definitions of cloud computing, the roles of customer, provider, partner, broker and regulator, the essential characteristics, and the building block technologies underneath."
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
  - url: https://csrc.nist.gov/pubs/sp/800/146/final
    title: "NIST SP 800-146, Cloud Computing Synopsis and Recommendations"
    checked: 2026-11-24
    expect: ["cloud computing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenario
A hospital group's board approves "a move to the cloud" and asks the new cloud security manager to brief them. In the first meeting, the CFO calls the colocation contract "our private cloud", the CIO says the payroll SaaS is "not really cloud" because HR manages it, and the legal counsel asks who is responsible when a cloud provider is breached. The security manager realizes the board needs a shared vocabulary before any risk discussion makes sense. CCSP questions assume this vocabulary, usually from NIST SP 800-145 and ISO/IEC 17788, and test whether you can apply it to situations like this one. ISO/IEC 17788:2014 was withdrawn and replaced by ISO/IEC 22123-1:2023 (vocabulary) and ISO/IEC 22123-2:2023 (concepts); older study material still cites 17788.
:::

## What you need to know

### Definitions

**NIST SP 800-145** defines cloud computing as a model for enabling ubiquitous, convenient, on-demand network access to a shared pool of configurable computing resources that can be rapidly provisioned and released with minimal management effort or service provider interaction. **ISO/IEC 17788** gives an international vocabulary with a similar meaning and adds terms used across the ISO/IEC cloud standards. A colocation contract where the company buys racks and runs its own servers is hosting, not cloud: it lacks on-demand self-service, pooling and measured service.

### Essential characteristics

| Characteristic | Meaning | Security implication |
|---|---|---|
| On-demand self-service | Customers provision resources without human interaction with the provider | Anyone with credentials can create resources: identity and guardrails matter |
| Broad network access | Services reached over the network from many device types | Strong authentication and encryption in transit |
| Resource pooling and multi-tenancy | Provider resources serve many customers | Isolation between tenants must be trusted and verified |
| Rapid elasticity and scalability | Capacity grows and shrinks quickly | Security controls must scale too; inventory changes constantly |
| Measured service | Usage is metered and billed | Billing data can reveal abuse; cost is a risk signal |

ISO/IEC 17788 lists **multi-tenancy** explicitly as a characteristic, which is why CCSP material treats it as essential.

### Roles

- **Cloud service customer (CSC)**: the organization that uses cloud services and remains accountable for its data.
- **Cloud service provider (CSP)**: makes services available.
- **Cloud service partner**: supports either party, for example an auditor, a systems integrator or a cloud developer.
- **Cloud service broker**: intermediates between customers and providers, aggregating or customizing services.
- **Regulator**: sets and enforces rules that apply to how data and services are handled.

Accountability for data protection stays with the customer (often as data controller), even when the provider processes the data.

### Building block technologies

Cloud services are built from **virtualization** (hypervisors and containers that share hardware), **storage** (object, block and file systems spread across hardware), **networking** (software-defined networks that isolate tenants), **databases** offered as services, and **orchestration** (automated provisioning and management through APIs). Each block has its own attack surface: hypervisor escape, misconfigured storage, weak network isolation, exposed management APIs.

### The manager's perspective

CCSP questions are often written from the point of view of a security manager advising the business. When a question asks what to do "first" or "best", prefer the answer that establishes understanding and accountability (definitions, roles, ownership, requirements) before the answer that deploys a specific tool. A board that does not understand who is accountable will not fund the right controls.

## How it works in practice

The security manager prepares a one-page glossary for the board and applies it to the current estate:

| System | Cloud? | Service category | Why |
|---|---|---|---|
| Colocation racks | No | Hosting | No self-service, no pooling of provider resources, fixed capacity |
| Payroll SaaS | Yes | SaaS | Provider runs the application; HR configures it |
| New analytics platform on a hyperscaler | Yes | IaaS and PaaS | Self-service, elastic, metered |
| Internal VMware cluster with a self-service portal | Partly | Private cloud if it offers self-service and metering | Characteristics decide, not the label |

For each cloud service, the brief names the roles: the hospital is the customer and data controller, the SaaS vendor is a provider, the integrator configuring the analytics platform is a partner, and the national health data authority is a regulator. Legal's question gets a clear answer: the provider is responsible for the controls it operates, but the hospital remains accountable to patients and regulators for protecting the data, which is why contracts, assurance reports and the hospital's own controls all matter.

### Why vocabulary matters for security

Security requirements attach to these terms. A contract that calls a hosting deal "cloud" may omit controls that real multi-tenant services need, such as tenant isolation assurances, while a SaaS service treated as "not cloud" may escape vendor risk review. Clear definitions also make audits easier: auditors map controls to roles, and a misnamed role leads to gaps nobody owns.

### Characteristics as risk prompts

Each essential characteristic suggests questions for a risk review. Self-service: who can create resources, and what stops them from creating insecure ones? Broad access: from which networks and devices can the service be used? Pooling: what evidence shows tenants are isolated? Elasticity: does monitoring keep up when the estate doubles in a day? Measured service: would anyone notice if an attacker used the account to mine cryptocurrency? Using the characteristics this way turns a definition into a checklist the board can understand.

:::predict The hospital labels its fixed colocation racks a private cloud; what evidence would change that classification?

The label alone does not. Ask whether users can provision pooled resources on demand, whether capacity scales rapidly, and whether usage is measured. If the hospital only leases fixed racks and staff install each server through a manual request, classify it as hosting. If an internal platform adds self-service, pooling, elasticity, and metering, assess that service against the cloud definition. This answer also keeps the role discussion precise: the hospital remains the customer and accountable for its information, while the facility operator is responsible for controls it operates. Record the evidence and the service boundary before applying cloud-specific assurance questions.
:::

:::warning Common pitfalls
- **Calling hosting or virtualization "cloud".** Without the essential characteristics, cloud-specific controls and benefits do not apply.
- **Treating SaaS as outside security's scope.** SaaS holds company data; it needs vendor review and configuration controls.
- **Assuming the provider is accountable for customer data.** The customer remains accountable to regulators and data subjects.
- **Ignoring the partner and broker roles.** Integrators and brokers may have privileged access and need contracts and oversight.
- **Overlooking multi-tenancy risk.** Shared infrastructure requires trust in isolation, backed by assurance evidence.
- **Forgetting the building blocks.** Each layer (hypervisor, storage, network, orchestration) has its own threats.
:::

:::exam-lens Exam focus
- Apply the NIST SP 800-145 and ISO/IEC 17788 definitions to decide whether a service is cloud.
- Identify cloud roles and who remains accountable for data.
- Explain each essential characteristic and its security implications.
- Recognize the building block technologies and their attack surfaces.
:::

## Summary

- Cloud computing means on-demand, network-accessed, pooled, elastic and metered resources.
- Customers, providers, partners, brokers and regulators have distinct roles; customers stay accountable for their data.
- Multi-tenancy is central to cloud and central to its risks.
- Virtualization, storage, networking, databases and orchestration are the building blocks to secure.
- Shared definitions make risk discussions and contracts precise.
