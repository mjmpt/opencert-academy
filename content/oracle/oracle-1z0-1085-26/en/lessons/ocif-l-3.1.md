---
id: ocif-l-3.1
exam: oracle-1z0-1085-26
exam_version: "validated against Oracle Cloud Infrastructure 2026"
objective_ids: [ocif-3.1]
lang: en
title: "Shared security responsibility model across Oracle and customer"
summary: "Understand how OCI divides security obligations between Oracle and the customer across physical facilities, infrastructure, workloads, IAM, and data."
origin: ai-draft
sources:
  - url: https://docs.oracle.com/iaas/Content/Security/Concepts/security_overview.htm
    title: "Security Overview (Oracle)"
    checked: 2026-12-30
    expect: ["Security Overview"]
  - url: https://docs.oracle.com/iaas/Content/Security/Concepts/security.htm
    title: "Security (Oracle)"
    checked: 2026-12-30
    expect: ["Security"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Post-incident security audit
Following an unpatched web application vulnerability on an OCI Compute VM, an internal stakeholder asks why Oracle did not block the exploit or patch the Linux server automatically. Meanwhile, a compliance auditor wants confirmation of who handles physical datacenter access badges, hypervisor firmware updates, and Object Storage bucket access policies. Clarifying the **OCI Shared Security Responsibility Model** prevents dangerous security gaps.
:::

## How Oracle and customers divide security duties

Cloud security is a partnership, not a complete handoff. Under the **OCI Shared Security Responsibility Model**, Oracle secures the cloud platform itself ("security **of** the cloud"), while the customer secures everything deployed, configured, and stored inside their tenancy ("security **in** the cloud").

Exactly where the dividing line sits depends on which cloud service model you consume:

- **Infrastructure as a Service (IaaS)** (such as OCI Compute VMs, VCNs, and Block Volumes): The customer retains broad control and responsibility over the guest OS, patches, application code, host firewalls, IAM policies, and data.
- **Platform as a Service (PaaS)** (such as OCI Autonomous Database, OCI Functions, or managed OKE control planes): Oracle assumes responsibility for OS patching, runtime maintenance, and underlying database patching, while the customer remains responsible for data classification, schema/app access, IAM permissions, and network configuration.
- **Software as a Service (SaaS)** (such as Oracle Fusion Cloud Applications): Oracle manages the entire application stack, infrastructure, and underlying OS/database layers, while the customer manages user identities, role assignments, endpoint hygiene, and business data governance.

Notice one rule that **never transfers to Oracle** regardless of service model: **you always own your data, your user access governance (IAM), and your endpoint/client classification**.

## What Oracle secures (security of the cloud)

Oracle is responsible for protecting the global infrastructure and cloud software fabric that delivers OCI services across every realm and region:

1. **Physical security and facilities**: Datacenter perimeter fencing, biometric and badge access controls, 24/7 security guards, environmental monitoring, redundant power/cooling, and secure media destruction when drives retire.
2. **Physical hardware and host isolation**: Compute server hardware, network switches, storage arrays, and custom hardware roots of trust (such as hardware-based firmware verification) that isolate tenants on multi-tenant hosts.
3. **Hypervisor and cloud virtualization layer**: Patching, hardening, and isolating the OCI hypervisor on standard VM and DVMH hosts, as well as software-defined network virtualization (so one customer's VCN traffic cannot sniff another customer's packets).
4. **Managed service planes**: Securing the OCI API endpoints, control-plane databases, and managed runtime layers for PaaS services like Autonomous Database, Load Balancer, and Object Storage service internals.

For **OCI Dedicated Region** and **Cloud@Customer**, the customer provides the physical building, power, and cooling perimeter, while Oracle still operates, patches, and secures the OCI hardware racks and cloud control software inside.

## What you secure (security in the cloud)

Even in a hardened OCI region, misconfigured permissions or unpatched guest servers leave workloads exposed. As the customer, you remain accountable for:

1. **Identity and Access Management (IAM)**: Creating compartments, managing users and groups, enforcing Multi-Factor Authentication (MFA), writing least-privilege IAM policies, and rotating API keys or auth tokens.
2. **Data classification and encryption key choices**: Deciding which data requires customer-managed encryption keys (in **OCI Vault**) versus Oracle-managed keys, managing Object Storage bucket visibility (private vs public), and configuring Retention Rules or Pre-Authenticated Requests safely.
3. **Network and workload configuration**: Designing VCN public/private subnets, configuring Security Lists and Network Security Groups (NSGs), deploying Web Application Firewall (WAF) policies, and disabling direct public SSH/RDP access in favor of OCI Bastion or VPN.
4. **Operating system and application security**: Patching guest OS packages and libraries on Compute VMs (which **OS Management Hub** helps automate), hardening host firewalls, managing container images in OCIR, and fixing vulnerabilities in your custom application code.

| Security layer | IaaS (Compute VM) | PaaS (Autonomous Database / Functions) | SaaS (Oracle Cloud Apps) |
|---|---|---|---|
| **Data, classification, and endpoints** | Customer | Customer | Customer |
| **User accounts, IAM policies, and MFA** | Customer | Customer | Customer |
| **Application code and configurations** | Customer | Customer (app/SQL logic) | Oracle (app platform); Customer (config/roles) |
| **Guest OS patching and runtime** | Customer | Oracle | Oracle |
| **Virtualization, hypervisor, and physical network** | Oracle | Oracle | Oracle |
| **Physical datacenters and host hardware** | Oracle | Oracle | Oracle |

:::exam-lens Shared responsibility boundary triggers on 1Z0-1085-26
Exam scenarios test whether you recognize which tasks belong to **Oracle** versus the **Customer**:
- Patching the **OCI hypervisor** or securing datacenter cages -> **Oracle**.
- Patching the **Linux or Windows guest OS** on an OCI Compute VM -> **Customer**.
- Making an **Object Storage bucket public** by mistake or leaving port 22 open to `0.0.0.0/0` in a Security List -> **Customer**.
- Patching the underlying database OS and storage engine on **Autonomous Database** -> **Oracle** (while the customer secures database user privileges, VCN access, and data).
:::

## Evaluating Bare Metal and Dedicated VM Hosts under shared responsibility

When an enterprise chooses **Bare Metal** compute instead of a standard VM, the responsibility boundary shifts slightly deeper toward the customer:

- **Oracle** still secures the physical datacenter, physical hardware replacement, and VCN network virtualization boundary (implemented on SmartNICs outside the customer-accessible server CPU).
- **The Customer** manages the bare metal OS directly and, if they install their own hypervisor (such as KVM or VMware), assumes complete responsibility for patching and securing that customer-managed hypervisor as well.

Conversely, on a **Dedicated Virtual Machine Host (DVMH)**, Oracle still manages and patches the underlying OCI hypervisor on the single-tenant server while the customer retains responsibility for each guest VM's OS and apps.

## Practical mapping for common cloud operations

To make the shared responsibility split concrete during daily operations, compare who executes routine tasks across an OCI deployment:

- **Creating and rotating database user passwords**: Customer responsibility in both IaaS databases on Compute VMs and PaaS Autonomous Database.
- **Applying critical OS security updates to Oracle Linux Compute VMs**: Customer responsibility (automated optionally using OCI OS Management Hub).
- **Replacing failed physical NVMe drives or faulty network switches in an AD**: Oracle responsibility across all service models.
- **Configuring Security Lists, Network Security Groups, and Web Application Firewall policies**: Customer responsibility, because only you know which ports, source CIDRs, and HTTP rules your application expects.
- **Securing the OCI Console control-plane endpoints and physical datacenter perimeters**: Oracle responsibility across every commercial, sovereign, and government region.

:::predict A company deploys a customer-facing web application on OCI Compute VMs running Ubuntu Linux, backed by Oracle Autonomous Database. During a quarterly security review, an attacker compromises the web tier through an unpatched OpenSSL library inside Ubuntu. Who is responsible for patching OpenSSL on the Compute VM?
The **customer** is responsible. Because OCI Compute VMs are an Infrastructure as a Service (IaaS) offering, the customer owns guest operating system patching, runtime libraries, and application security, whereas Oracle secures the underlying hypervisor and Autonomous Database platform software.
:::

:::warning Common misconceptions about OCI shared responsibility
- **Assuming Oracle automatically patches every Compute VM**: Oracle provides **Platform Images** with recent patches at launch time and offers **OS Management Hub** to help automate patching, yet applying OS updates to running IaaS VMs remains the customer's responsibility.
- **Confusing encryption availability with IAM protection**: OCI encrypts Block Volumes and Object Storage at rest by default, but if an administrator misconfigures a bucket as public or writes an overly broad IAM policy (`Allow group Everyone to manage all-resources in tenancy`), data is still exposed.
- **Forgetting client-side and endpoint security**: Even in SaaS or PaaS deployments, compromised employee laptops or stolen MFA/API credentials remain a customer responsibility.
:::

Returning to the post-incident audit: Oracle secures physical datacenters, host hardware, and the OCI hypervisor, while the customer must patch Linux packages on Compute VMs, tighten Security Lists/NSGs, and review IAM policies across every compartment.
