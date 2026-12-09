---
id: ccst-l-1.4
exam: ccst-net
exam_version: "objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)"
objective_ids: [ccst-1.4]
lang: en
title: "Cloud and on premises services"
summary: "Compare cloud and on premises applications and services including public, private, hybrid cloud plus SaaS PaaS and IaaS."
origin: ai-draft
sources:
  - url: https://www.kernel.org/doc/html/latest/networking/index.html
    title: "Networking (Linux Kernel Documentation)"
    checked: 2026-12-09
    expect: ["Networking", "Ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc8446.txt
    title: "Transport Layer Security Protocol Version 1.3 (RFC 8446)"
    checked: 2026-12-09
    expect: ["Transport Layer Security", "TLS 1.3"]
  - url: https://www.rfc-editor.org/rfc/rfc4251.txt
    title: "SSH Protocol Architecture (RFC 4251)"
    checked: 2026-12-09
    expect: ["Secure Shell", "transport layer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scenario

A school runs its email through a provider, keeps pupil records on a server in a cupboard, and lets teachers work from home through a VPN. During a storm the broadband line fails. Email still arrives on phones over cellular data, the cupboard server works for staff in the building, yet home teachers lose access to records. A technician who only knows the word network cannot explain the split. Deployment model explains it. Responsibility for hardware, operating systems, updates, and backups moves between the school and providers depending on whether a service is on premises, software as a service, platform as a service, or infrastructure as a service.

## What you need to know

### Public, private, and hybrid cloud

Public cloud services run in provider data centres and are shared by many customers through a network. The provider owns buildings, power, hardware, and much of the platform. The customer rents capacity and configures tenants, identities, and applications. Private cloud is dedicated to one organisation. It may sit in the organisation data centre or in a hosted facility, but tenancy is exclusive. Hybrid cloud mixes public and private parts under one operational design, connecting them so data and identities move between them in a planned way.

On premises means equipment located and operated by the organisation itself. The school cupboard server is on premises even if its software licence came from a vendor. Control is maximal and responsibility is also maximal. Staff must patch, back up, secure, and replace hardware. Public cloud shifts many physical duties to the provider, but the customer still owns data classification, account credentials, firewall rules, and application configuration. Shared responsibility is the exam phrase to remember: provider secures the cloud itself, customer secures what the customer places in the cloud.

Hybrid work is a working pattern, not a cloud model. Staff split time between office, home, and travel. Hybrid cloud describes infrastructure mixing. Exam wording exploits the similar names. A question about staff working from home and office on different days describes hybrid work. A question about virtual machines in a provider data centre connected to a private data centre over a private link describes hybrid cloud.

### SaaS, PaaS, and IaaS responsibility lines

Software as a service, or SaaS, delivers a finished application over the network, such as hosted email or a booking system. The provider runs the application, patches it, and operates its database. The customer manages users, permissions, and data entry. Platform as a service, or PaaS, provides a managed runtime for customer code, such as an application host with database services included. The customer writes and deploys code and data. The provider patches the runtime, operating system layer beneath it, and physical platform.

Infrastructure as a service, or IaaS, rents virtualised hardware: virtual machines, networks, and storage. The customer chooses and patches the guest operating system and applications. The provider operates the facilities, hypervisors, and physical network. The responsibility line moves downward as services become more basic. For troubleshooting, the line tells whose console holds the evidence. SaaS faults are usually provider status and tenant settings. IaaS faults may sit in the customer virtual machine, its security group, or its route table.

Examples fix the layers. Webmail in a browser is SaaS. A managed database offered to developers is PaaS. A rented virtual server where staff install the operating system is IaaS. A leased physical server hosted in a provider building but administered fully by the customer resembles IaaS in responsibility even though no hypervisor is involved. Exam items match the duty described to the service layer rather than to marketing names.

### Connectivity, identity, and failure behaviour

On premises applications fail with building power, local network, or the server itself. A LAN user reaches neighbouring devices without internet, provided switching and addressing still work. Internet delivered SaaS fails for a site when the broadband path or DNS fails, although phone users on cellular data may keep working. IaaS and PaaS depend on provider control planes for provisioning and often on the data path through provider networks. Status pages and tenant health checks become part of help desk evidence for cloud faults.

Identity follows the service. SaaS tenants authenticate to the provider identity store. Hybrid designs may federate sign in so one directory serves office and cloud systems. Private cloud often reuses the same corporate directory. Lost passwords, expired multifactor enrolment, and conditional access rules can look like network outages. Before reopening cables, check sign in logs and service status. The help desk skill is scope control: separate network reachability tests from identity and application health tests.

Remote and hybrid work adds endpoint variety. Home routers perform NAT. Home Wi-Fi varies. Corporate VPN or zero trust access brokers mediate paths to private resources. Support questions must capture location, connection type, and whether other staff at the same site see the same fault. A fault that follows one home user is likely endpoint or home network scope. A fault that hits every office user points at site LAN, WAN, or shared identity scope.

## How it works in practice

Record the school estate with phone style reachability notes. Each line states where the service runs and who patches each layer.

```
Email SaaS: browser mail works on cellular data, fails in school during broadband outage
Records server on premises: works in building, home VPN path down during outage
Rented virtual server IaaS: provider console reachable, guest patching owned by school
Managed app platform PaaS: runtime patched by provider, school code owned by school
```

The split behaviour matches deployment scope. Cellular phones bypass the failed school broadband line and reach the SaaS provider directly, so email continuity says little about the school LAN. The on premises records server works locally because LAN switching and addressing survive an internet outage. Home teachers fail because their path crosses the school broadband line and VPN. Evidence stays clean when each test names the path: cellular to SaaS, LAN to local server, and home internet through broadband to VPN.

| Model | Who runs the application | Who patches the guest OS | Typical example |
| --- | --- | --- | --- |
| SaaS | Provider | Provider | Hosted email |
| PaaS | Provider runtime, customer code | Provider platform layer | Managed app host |
| IaaS | Customer on rented resources | Customer | Rented virtual server |
| On premises | Customer | Customer | Cupboard server |
| Hybrid cloud | Mix under one design | Depends on each part | Private server plus public backup |

## Common pitfalls

- Assuming the customer patches SaaS application servers because the customer holds an admin account.
- Confusing hybrid work patterns with hybrid cloud infrastructure.
- Declaring the LAN down because a SaaS site is unreachable during a broadband outage.
- Forgetting identity faults that imitate network faults in cloud sign in.
- Blaming the provider for an unpatched guest operating system on IaaS.

## Exam focus

- Public cloud is shared provider tenancy, private cloud is dedicated, hybrid mixes both.
- SaaS moves application duty to the provider, PaaS moves runtime duty, IaaS leaves guest duties with the customer.
- Shared responsibility splits platform security from data and configuration security.
- Cloud path tests must name broadband, cellular, VPN, and LAN scope separately.
- Hybrid work describes people, hybrid cloud describes infrastructure.

## Summary

- Responsibility lines are the core of SaaS PaaS IaaS comparisons.
- On premises control brings patching, backup, and hardware duty.
- Failure scope follows deployment: LAN, broadband path, provider, or identity store.
- Status pages and sign in logs are network support evidence for cloud services.
